package supervisor

import (
	"testing"

	"github.com/hxadogar/procwatch/config"
)

func TestStatusReturnsSortedProcesses(t *testing.T) {
	s := New(config.Config{
		Processes: []config.ProcessConfig{
			{Name: "worker"},
			{Name: "api"},
		},
	})

	statuses := s.Status()
	if len(statuses) != 2 {
		t.Fatalf("expected 2 statuses, got %d", len(statuses))
	}
	if statuses[0].Name != "api" || statuses[1].Name != "worker" {
		t.Fatalf("expected sorted names, got %+v", statuses)
	}
}
