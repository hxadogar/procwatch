package health

import (
	"context"
	"testing"
)

func TestCheckExec(t *testing.T) {
	if err := Check(context.Background(), "exec:true"); err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
}

func TestCheckRejectsUnknownSpec(t *testing.T) {
	if err := Check(context.Background(), "udp://127.0.0.1:1"); err == nil {
		t.Fatalf("expected unsupported health check error")
	}
}
