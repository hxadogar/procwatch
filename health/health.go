package health

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"strings"
	"time"
)

func Check(ctx context.Context, spec string) error {
	if spec == "" {
		return nil
	}
	switch {
	case strings.HasPrefix(spec, "tcp://"):
		return checkTCP(spec)
	case strings.HasPrefix(spec, "http://"), strings.HasPrefix(spec, "https://"):
		return checkHTTP(ctx, spec)
	case strings.HasPrefix(spec, "exec:"):
		return checkExec(ctx, strings.TrimPrefix(spec, "exec:"))
	default:
		return fmt.Errorf("unsupported health check: %s", spec)
	}
}

func checkTCP(spec string) error {
	conn, err := net.DialTimeout("tcp", strings.TrimPrefix(spec, "tcp://"), 2*time.Second)
	if err != nil {
		return err
	}
	return conn.Close()
}

func checkHTTP(ctx context.Context, spec string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, spec, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 2 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		return fmt.Errorf("unexpected status: %s", response.Status)
	}
	return nil
}

func checkExec(ctx context.Context, spec string) error {
	command := exec.CommandContext(ctx, "/bin/sh", "-c", spec)
	return command.Run()
}
