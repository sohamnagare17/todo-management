package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Check reports whether a dependency (SQLite, Valkey…) is usable.
type Check func(ctx context.Context) error

// Health serves the liveness and readiness probes (ARC-14).
type Health struct {
	checks map[string]Check
}

// NewHealth returns probes with the given named readiness checks.
func NewHealth(checks map[string]Check) *Health {
	if checks == nil {
		checks = map[string]Check{}
	}
	return &Health{checks: checks}
}

// Live answers 200 while the process is running.
func (h *Health) Live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready answers 200 when every check passes, otherwise 503 with the failing names.
// Error details are not returned, so probes never leak internals.
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	failing := []string{}
	for name, check := range h.checks {
		if err := check(ctx); err != nil {
			failing = append(failing, name)
		}
	}
	if len(failing) > 0 {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "unavailable", "failing": failing})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
