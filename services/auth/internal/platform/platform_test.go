package platform

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestInstrumentRequestIDAndLog(t *testing.T) {
	var logs bytes.Buffer
	m := NewMetrics(prometheus.NewRegistry())
	var seen string
	h := Instrument(NewLogger(&logs, "test", slog.LevelInfo), m, "/x", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = RequestID(r.Context())
		w.WriteHeader(http.StatusTeapot)
	}))

	req := httptest.NewRequest(http.MethodGet, "/x?token=secret", nil)
	req.Header.Set(RequestIDHeader, "abc-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if seen != "abc-123" || rec.Header().Get(RequestIDHeader) != "abc-123" {
		t.Fatalf("client request ID not propagated: ctx=%q header=%q", seen, rec.Header().Get(RequestIDHeader))
	}
	out := logs.String()
	for _, want := range []string{`"request_id":"abc-123"`, `"status":418`, `"route":"/x"`, `"service":"test"`} {
		if !strings.Contains(out, want) {
			t.Errorf("log missing %s: %s", want, out)
		}
	}
	if strings.Contains(out, "secret") {
		t.Errorf("query string leaked into logs: %s", out)
	}
	if got := testutil.ToFloat64(m.requests.WithLabelValues("/x", "GET", "418")); got != 1 {
		t.Errorf("request counter = %v, want 1", got)
	}
}

func TestInstrumentReplacesInvalidRequestID(t *testing.T) {
	h := Instrument(NewLogger(&bytes.Buffer{}, "t", slog.LevelInfo), NewMetrics(prometheus.NewRegistry()), "/",
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(RequestIDHeader, "bad id\nwith newline")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if id := rec.Header().Get(RequestIDHeader); len(id) != 32 {
		t.Fatalf("expected a generated 32-char ID, got %q", id)
	}
}

func TestReady(t *testing.T) {
	ok := func(context.Context) error { return nil }
	bad := func(context.Context) error { return errors.New("down") }

	rec := httptest.NewRecorder()
	NewHealth(map[string]Check{"a": ok}).Ready(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ready = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	NewHealth(map[string]Check{"a": ok, "valkey": bad}).Ready(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "valkey") || strings.Contains(rec.Body.String(), "down") {
		t.Fatalf("not-ready response wrong: %d %s", rec.Code, rec.Body.String())
	}
}
