package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "procwatch.yml")
	err := os.WriteFile(path, []byte(`
api_addr: 127.0.0.1:8099

process:
  name: api
  command: /bin/sh
  args: -c,sleep 1
  health: exec:true
  restart_delay: 3s
`), 0o644)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.APIAddr != "127.0.0.1:8099" {
		t.Fatalf("unexpected api addr: %s", cfg.APIAddr)
	}
	if len(cfg.Processes) != 1 {
		t.Fatalf("expected one process, got %d", len(cfg.Processes))
	}
	if cfg.Processes[0].RestartDelay != 3*time.Second {
		t.Fatalf("unexpected restart delay: %s", cfg.Processes[0].RestartDelay)
	}
}
