package api

import (
	"encoding/json"
	"net/http"

	"github.com/hxadogar/procwatch/supervisor"
)

func NewHandler(s *supervisor.Supervisor) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"processes": s.Status(),
		})
	})
	return mux
}
