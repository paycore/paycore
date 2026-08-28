// Command api serves the public REST API and the provider webhook endpoints.
//
// It runs the outbox drain alongside the HTTP server so a single-process
// development environment publishes events without a separate worker. In
// production the worker owns the drain; see cmd/worker.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/paycore/paycore/apps/backend-go/internal/app"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/config"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
)

const serviceName = "paycore-api"

func main() {
	if err := run(); err != nil {
		slog.Error("api exited with an error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	// Cancel on SIGINT/SIGTERM so in-flight requests and the outbox drain get
	// a chance to finish (DOCUMENTATION section 36).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	container, err := app.New(ctx, cfg, serviceName)
	if err != nil {
		return err
	}
	defer func() {
		if err := container.Close(context.WithoutCancel(ctx)); err != nil {
			container.Logger.Error("shutdown incomplete", slog.String("error", err.Error()))
		}
	}()

	router, err := container.Router()
	if err != nil {
		return err
	}

	// The outbox drain runs here too, so events are published even when only
	// the API is deployed.
	outboxErr := make(chan error, 1)
	go func() { outboxErr <- container.OutboxWorker.Run(ctx) }()

	server := httpx.NewServer(httpx.ServerConfig{
		Port:            cfg.HTTP.Port,
		ReadTimeout:     cfg.HTTP.ReadTimeout,
		WriteTimeout:    cfg.HTTP.WriteTimeout,
		IdleTimeout:     cfg.HTTP.IdleTimeout,
		ShutdownTimeout: cfg.HTTP.ShutdownTimeout,
	}, router)

	container.Logger.Info("starting api",
		slog.Int("port", cfg.HTTP.Port),
		slog.String("api_version", app.APIVersion),
	)

	if err := httpx.Serve(ctx, server, cfg.HTTP.ShutdownTimeout, container.Logger); err != nil {
		return err
	}

	if err := <-outboxErr; err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
