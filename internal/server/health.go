package server

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

// healthResponse is the JSON body returned by every health endpoint.
type healthResponse struct {
	Status string `json:"status"`
}

// HealthState tracks whether the process is ready to receive traffic.
// Liveness is answered purely by the fact that the process can respond.
type HealthState struct {
	ready atomic.Bool
}

func NewHealthState() *HealthState {
	s := &HealthState{}
	s.ready.Store(true)
	return s
}

// SetReady toggles readiness, e.g. to drain traffic during shutdown.
func (s *HealthState) SetReady(ready bool) {
	s.ready.Store(ready)
}

func RegisterHealthRoutes(mux *http.ServeMux, state *HealthState) {
	mux.HandleFunc("GET /healthz", handleLiveness)
	mux.HandleFunc("GET /livez", handleLiveness)
	mux.HandleFunc("GET /readyz", state.handleReadiness)
}

// handleLiveness reports that the process is alive and serving requests.
func handleLiveness(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

// handleReadiness reports whether the process should receive traffic.
func (s *HealthState) handleReadiness(w http.ResponseWriter, _ *http.Request) {
	if !s.ready.Load() {
		writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func writeJSON(w http.ResponseWriter, status int, body healthResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
