package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
)

// SchedulerConfig configures the periodic task scheduler.
type SchedulerConfig struct {
	RedisURL string
	// RenewalInterval is how often due subscriptions are scanned.
	RenewalInterval time.Duration
	// RetryInterval is how often due payment retries are scanned.
	RetryInterval time.Duration
	// ReconcileInterval is how often in-flight payments are reconciled.
	ReconcileInterval time.Duration
	// CleanupInterval is how often expired idempotency keys are removed.
	CleanupInterval time.Duration
	Logger          *slog.Logger
}

// Scheduler enqueues the recurring scans.
//
// It runs as its own process (or one replica of the worker): several
// schedulers would simply enqueue the same scans, which the per-aggregate
// locks and idempotency keys already make harmless.
type Scheduler struct {
	scheduler *asynq.Scheduler
	cfg       SchedulerConfig
}

// NewScheduler builds the periodic scheduler.
func NewScheduler(cfg SchedulerConfig) (*Scheduler, error) {
	opt, err := asynq.ParseRedisURI(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("jobs: parse REDIS_URL: %w", err)
	}
	if cfg.RenewalInterval <= 0 {
		cfg.RenewalInterval = time.Minute
	}
	if cfg.RetryInterval <= 0 {
		cfg.RetryInterval = time.Minute
	}
	if cfg.ReconcileInterval <= 0 {
		cfg.ReconcileInterval = 5 * time.Minute
	}
	if cfg.CleanupInterval <= 0 {
		cfg.CleanupInterval = time.Hour
	}

	scheduler := asynq.NewScheduler(opt, &asynq.SchedulerOpts{
		Location: time.UTC,
		Logger:   &asynqLogger{logger: cfg.Logger},
	})

	return &Scheduler{scheduler: scheduler, cfg: cfg}, nil
}

// Run registers the periodic tasks and blocks until ctx is cancelled.
func (s *Scheduler) Run(ctx context.Context) error {
	entries := []struct {
		spec     string
		taskType string
		queue    string
	}{
		{"@every " + s.cfg.RenewalInterval.String(), TypeScanRenewals, QueueCritical},
		{"@every " + s.cfg.RetryInterval.String(), TypeRetryPayments, QueueDefault},
		{"@every " + s.cfg.ReconcileInterval.String(), TypeReconcilePayments, QueueDefault},
		{"@every " + s.cfg.ReconcileInterval.String(), TypeExpireGracePeriods, QueueDefault},
		{"@every " + s.cfg.CleanupInterval.String(), TypeCleanIdempotency, QueueLow},
	}

	for _, entry := range entries {
		if _, err := s.scheduler.Register(entry.spec, asynq.NewTask(entry.taskType, nil),
			asynq.Queue(entry.queue)); err != nil {
			return fmt.Errorf("jobs: register %s: %w", entry.taskType, err)
		}
	}

	if err := s.scheduler.Start(); err != nil {
		return fmt.Errorf("jobs: start scheduler: %w", err)
	}

	<-ctx.Done()
	s.cfg.Logger.Info("job scheduler shutting down")
	s.scheduler.Shutdown()
	return nil
}
