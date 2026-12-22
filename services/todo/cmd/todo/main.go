// Command todo runs the TODO service.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"

	"github.com/sohamnagare17/todo-management/services/todo/internal/config"
	"github.com/sohamnagare17/todo-management/services/todo/internal/internalapi"
	"github.com/sohamnagare17/todo-management/services/todo/internal/platform"
)

const service = "todo"

func main() {
	cfg, err := config.Load(os.Getenv, true) // SERVICE_SECRET is required: Auth calls /internal (ARC-4)
	if err != nil {
		platform.NewLogger(os.Stderr, service, 0).Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	log := platform.NewLogger(os.Stdout, service, cfg.LogLevel)

	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	// Readiness checks for SQLite (M0-03) and Valkey (M0-04) are added here.
	health := platform.NewHealth(nil)
	mux := platform.NewMux(log, reg, health, []platform.Route{
		{Pattern: internalapi.Route, Handler: internalapi.NewOwnsTeamHandler(internalapi.NoTeams{}, cfg.ServiceSecret)},
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := platform.Serve(ctx, log, cfg.Port, mux, cfg.ShutdownTimeout); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
