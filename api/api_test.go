package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hxadogar/procwatch/config"
	"github.com/hxadogar/procwatch/supervisor"
)

func TestStatusHandler(t *testing.T) {
	s := supervisor.New(config.Config{
		Processes: []config.ProcessConfig{
			{Name: "demo"},
		},
	})

	request := httptest.NewRequest(http.MethodGet, "/status", nil)
	recorder := httptest.NewRecorder()
	NewHandler(s).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", recorder.Code)
	}

	var payload map[string][]map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(payload["processes"]) != 1 {
		t.Fatalf("expected one process entry")
	}
}
