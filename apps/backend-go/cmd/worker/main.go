// Command worker runs the background jobs: subscription renewals, payment
// retries, grace-period expiry, reconciliation, the outbox drain and the
// periodic scheduler.
//
// It shares its codebase with the API and is deployed as a separate process so
// the two scale independently (DOCUMENTATION section 29).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"golang.org/x/sync/errgroup"

	"github.com/paycore/paycore/apps/backend-go/internal/app"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/config"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
	"github.com/paycore/paycore/apps/backend-go/internal/jobs"
)

const serviceName = "paycore-worker"

func main() {
	if err := run(); err != nil {
		slog.Error("worker exited with an error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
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

	worker, err := jobs.NewServer(container.WorkerConfig())
	if err != nil {
		return err
	}
	scheduler, err := jobs.NewScheduler(container.SchedulerConfig())
	if err != nil {
		return err
	}

	group, ctx := errgroup.WithContext(ctx)

	// The outbox drain lives with the worker in production: publishing must
	// keep running even when no API replica is serving traffic.
	group.Go(func() error { return container.OutboxWorker.Run(ctx) })
	group.Go(func() error { return worker.Run(ctx) })
	group.Go(func() error { return scheduler.Run(ctx) })
	group.Go(func() error { return serveProbes(ctx, container) })

	container.Logger.Info("starting worker",
		slog.Int("concurrency", cfg.Jobs.Concurrency),
		slog.Int("probe_port", cfg.Observability.MetricsPort),
	)

	if err := group.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

// serveProbes exposes liveness and readiness for the worker, so an
// orchestrator can restart a worker whose datastores have gone away.
func serveProbes(ctx context.Context, container *app.Container) error {
	live, ready := httpx.Health(container.HealthChecks())

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", live)
	mux.HandleFunc("/readyz", ready)

	port := container.Config.Observability.MetricsPort
	server := &http.Server{Addr: ":" + strconv.Itoa(port), Handler: mux}

	return httpx.Serve(ctx, server, container.Config.HTTP.ShutdownTimeout, container.Logger)
}
