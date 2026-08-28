// Command migrate applies, reverses and reports on schema migrations.
//
//	migrate up      apply every pending migration (default)
//	migrate down    reverse the most recent migration
//	migrate status  show what has been applied
//
// It runs as its own container in deployment so migrations are an explicit,
// observable step rather than a side effect of a service starting.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/config"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/logging"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
	"github.com/paycore/paycore/apps/backend-go/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migrate failed", slog.String("error", err.Error()))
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

	logger := logging.New(logging.Options{
		Level:       cfg.App.LogLevel,
		JSON:        cfg.App.Env != config.EnvDevelopment,
		ServiceName: "paycore-migrate",
		Version:     cfg.App.Version,
		Environment: string(cfg.App.Env),
	})

	pool, err := postgres.Connect(ctx, postgres.Config{
		URL:             cfg.Database.URL,
		MaxConns:        2,
		MinConns:        1,
		ApplicationName: "paycore-migrate",
		// Schema changes can legitimately take longer than a request.
		StatementTimeout: 5 * time.Minute,
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {
	case "up":
		applied, err := migrations.Up(ctx, pool)
		if err != nil {
			return err
		}
		if len(applied) == 0 {
			logger.Info("database is already up to date")
			return nil
		}
		for _, m := range applied {
			logger.Info("applied migration",
				slog.Int("migration_version", m.Version),
				slog.String("migration_name", m.Name),
			)
		}
		return nil

	case "down":
		reversed, err := migrations.Down(ctx, pool)
		if err != nil {
			return err
		}
		if reversed == nil {
			logger.Info("no migration to reverse")
			return nil
		}
		logger.Warn("reversed migration",
			slog.Int("migration_version", reversed.Version),
			slog.String("migration_name", reversed.Name),
		)
		return nil

	case "status":
		applied, err := migrations.Status(ctx, pool)
		if err != nil {
			return err
		}
		all, err := migrations.Load()
		if err != nil {
			return err
		}

		done := map[int]time.Time{}
		for _, a := range applied {
			done[a.Version] = a.AppliedAt
		}
		for _, m := range all {
			if at, ok := done[m.Version]; ok {
				fmt.Printf("%04d_%-24s applied  %s\n", m.Version, m.Name, at.UTC().Format(time.RFC3339))
				continue
			}
			fmt.Printf("%04d_%-24s pending\n", m.Version, m.Name)
		}
		return nil

	default:
		return fmt.Errorf("migrate: unknown command %q; use up, down or status", command)
	}
}
