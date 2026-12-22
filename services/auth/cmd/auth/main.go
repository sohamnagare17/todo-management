// Command auth runs the Auth service.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"

	"github.com/sohamnagare17/todo-management/services/auth/internal/config"
	"github.com/sohamnagare17/todo-management/services/auth/internal/platform"
)

const service = "auth"

func main() {
	cfg, err := config.Load(os.Getenv, false)
	if err != nil {
		platform.NewLogger(os.Stderr, service, 0).Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	log := platform.NewLogger(os.Stdout, service, cfg.LogLevel)

	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	// Readiness checks for SQLite (M0-03) and Valkey (M0-04) are added here.
	health := platform.NewHealth(nil)
	mux := platform.NewMux(log, reg, health, nil)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := platform.Serve(ctx, log, cfg.Port, mux, cfg.ShutdownTimeout); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
