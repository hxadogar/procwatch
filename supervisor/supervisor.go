package supervisor

import (
	"context"
	"os"
	"os/exec"
	"sort"
	"sync"
	"syscall"
	"time"

	"github.com/hxadogar/procwatch/config"
	"github.com/hxadogar/procwatch/health"
)

type ProcessStatus struct {
	Name         string    `json:"name"`
	PID          int       `json:"pid"`
	Running      bool      `json:"running"`
	Restarts     int       `json:"restarts"`
	LastExit     string    `json:"last_exit,omitempty"`
	Healthy      bool      `json:"healthy"`
	LastHealth   string    `json:"last_health,omitempty"`
	StartedAt    time.Time `json:"started_at,omitempty"`
	FinishedAt   time.Time `json:"finished_at,omitempty"`
	RestartDelay string    `json:"restart_delay"`
}

type Supervisor struct {
	cfg      config.Config
	mu       sync.RWMutex
	statuses map[string]ProcessStatus
	cancel   context.CancelFunc
}

func New(cfg config.Config) *Supervisor {
	statuses := make(map[string]ProcessStatus, len(cfg.Processes))
	for _, process := range cfg.Processes {
		statuses[process.Name] = ProcessStatus{
			Name:         process.Name,
			RestartDelay: process.RestartDelay.String(),
		}
	}
	return &Supervisor{
		cfg:      cfg,
		statuses: statuses,
	}
}

func (s *Supervisor) Start(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	for _, process := range s.cfg.Processes {
		go s.runProcess(ctx, process)
	}
}

func (s *Supervisor) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *Supervisor) Status() []ProcessStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]ProcessStatus, 0, len(s.statuses))
	for _, status := range s.statuses {
		out = append(out, status)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

func (s *Supervisor) runProcess(ctx context.Context, cfg config.ProcessConfig) {
	restarts := 0
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		command := exec.CommandContext(ctx, cfg.Command, cfg.Args...)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

		if err := command.Start(); err != nil {
			s.setStatus(cfg.Name, func(status *ProcessStatus) {
				status.LastExit = err.Error()
				status.FinishedAt = time.Now().UTC()
			})
			time.Sleep(cfg.RestartDelay)
			continue
		}

		s.setStatus(cfg.Name, func(status *ProcessStatus) {
			status.PID = command.Process.Pid
			status.Running = true
			status.StartedAt = time.Now().UTC()
			status.FinishedAt = time.Time{}
		})

		healthCtx, healthCancel := context.WithCancel(ctx)
		go s.healthLoop(healthCtx, cfg)

		err := command.Wait()
		healthCancel()

		restarts++
		s.setStatus(cfg.Name, func(status *ProcessStatus) {
			status.PID = 0
			status.Running = false
			status.Restarts = restarts
			if err != nil {
				status.LastExit = err.Error()
			} else {
				status.LastExit = "clean exit"
			}
			status.FinishedAt = time.Now().UTC()
		})

		select {
		case <-ctx.Done():
			return
		case <-time.After(cfg.RestartDelay):
		}
	}
}

func (s *Supervisor) healthLoop(ctx context.Context, cfg config.ProcessConfig) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		err := health.Check(ctx, cfg.Health)
		s.setStatus(cfg.Name, func(status *ProcessStatus) {
			status.Healthy = err == nil
			if err != nil {
				status.LastHealth = err.Error()
			} else {
				status.LastHealth = ""
			}
		})

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Supervisor) setStatus(name string, update func(*ProcessStatus)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	status := s.statuses[name]
	update(&status)
	s.statuses[name] = status
}
