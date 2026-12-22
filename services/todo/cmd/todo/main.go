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
	"github.com/sohamnagare17/todo-management/services/todo/internal/kv"
	"github.com/sohamnagare17/todo-management/services/todo/internal/platform"
	"github.com/sohamnagare17/todo-management/services/todo/internal/store"
)

const (
	service       = "todo"
	defaultDBPath = "data/todo.db"
)

func main() {
	cfg, err := config.Load(os.Getenv, true) // SERVICE_SECRET is required: Auth calls /internal (ARC-4)
	if err != nil {
		platform.NewLogger(os.Stderr, service, 0).Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	log := platform.NewLogger(os.Stdout, service, cfg.LogLevel)
	if cfg.DBPath == "" {
		cfg.DBPath = defaultDBPath
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Error("open database", "error", err)
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()

	cache, err := kv.Open(kv.Options{Addr: cfg.ValkeyAddr, Password: cfg.ValkeyPassword})
	if err != nil {
		log.Error("connect to valkey", "error", err)
		_ = db.Close()
		os.Exit(1) // deferred calls do not run after os.Exit
	}
	defer cache.Close()

	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	health := platform.NewHealth(map[string]platform.Check{"sqlite": db.Ping, "valkey": cache.Ping})
	mux := platform.NewMux(log, reg, health, []platform.Route{
		{Pattern: internalapi.Route, Handler: internalapi.NewOwnsTeamHandler(internalapi.NoTeams{}, cfg.ServiceSecret)},
	})

	if err := platform.Serve(ctx, log, cfg.Port, mux, cfg.ShutdownTimeout); err != nil {
		log.Error("server stopped", "error", err)
		stop()
		_ = db.Close()
		os.Exit(1) // deferred calls do not run after os.Exit, so resources are released above
	}
}
