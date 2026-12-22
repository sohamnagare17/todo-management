package platform

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Route is one instrumented HTTP route, e.g. "GET /healthz".
type Route struct {
	Pattern string
	Handler http.Handler
}

// NewMux builds the router with the operational endpoints plus the service's routes.
func NewMux(log *slog.Logger, reg *prometheus.Registry, health *Health, routes []Route) *http.ServeMux {
	m := NewMetrics(reg)
	mux := http.NewServeMux()
	all := append([]Route{
		{"GET /healthz", http.HandlerFunc(health.Live)},
		{"GET /readyz", http.HandlerFunc(health.Ready)},
		{"GET /metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{})},
	}, routes...)
	for _, rt := range all {
		mux.Handle(rt.Pattern, Instrument(log, m, rt.Pattern, rt.Handler))
	}
	return mux
}

// Serve runs the HTTP server until ctx is cancelled, then shuts down gracefully.
func Serve(ctx context.Context, log *slog.Logger, port int, handler http.Handler, shutdownTimeout time.Duration) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "port", port)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	sctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
