package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	APIAddr   string
	Processes []ProcessConfig
}

type ProcessConfig struct {
	Name         string
	Command      string
	Args         []string
	Health       string
	RestartDelay time.Duration
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	cfg := Config{APIAddr: "127.0.0.1:8091"}
	var current *ProcessConfig

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		raw := scanner.Text()
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if line == "process:" {
			if current != nil {
				if err := validateProcess(*current); err != nil {
					return Config{}, err
				}
				cfg.Processes = append(cfg.Processes, *current)
			}
			current = &ProcessConfig{RestartDelay: 2 * time.Second}
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			return Config{}, fmt.Errorf("invalid config line: %q", raw)
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), "\"'")

		if current == nil {
			if key == "api_addr" {
				cfg.APIAddr = value
				continue
			}
			return Config{}, fmt.Errorf("process fields must be inside process block")
		}

		switch key {
		case "name":
			current.Name = value
		case "command":
			current.Command = value
		case "args":
			current.Args = splitArgs(value)
		case "health":
			current.Health = value
		case "restart_delay":
			parsed, err := time.ParseDuration(value)
			if err != nil {
				return Config{}, err
			}
			current.RestartDelay = parsed
		default:
			return Config{}, fmt.Errorf("unknown key: %s", key)
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, err
	}
	if current != nil {
		if err := validateProcess(*current); err != nil {
			return Config{}, err
		}
		cfg.Processes = append(cfg.Processes, *current)
	}
	if len(cfg.Processes) == 0 {
		return Config{}, fmt.Errorf("at least one process is required")
	}

	return cfg, nil
}

func validateProcess(cfg ProcessConfig) error {
	if cfg.Name == "" || cfg.Command == "" {
		return fmt.Errorf("process name and command are required")
	}
	return nil
}

func splitArgs(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	args := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			args = append(args, item)
		}
	}
	return args
}

func MustAtoi(value string) int {
	n, _ := strconv.Atoi(value)
	return n
}
