package app

import (
	"context"
	"errors"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	redisinfra "github.com/paycore/paycore/apps/backend-go/internal/infrastructure/redis"
	"github.com/paycore/paycore/apps/backend-go/internal/jobs"
)

// SubscriptionRunner adapts the subscription service onto the worker's port.
type SubscriptionRunner struct{ c *Container }

var _ jobs.SubscriptionRunner = (*SubscriptionRunner)(nil)

// DueForRenewalIDs lists subscriptions the renewal worker should process.
func (r *SubscriptionRunner) DueForRenewalIDs(ctx context.Context, limit int) ([]string, error) {
	subs, err := r.c.Subscriptions.DueForRenewal(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(subs))
	for _, s := range subs {
		out = append(out, s.ID)
	}
	return out, nil
}

// ProcessRenewal creates the renewal payment for one subscription.
func (r *SubscriptionRunner) ProcessRenewal(ctx context.Context, subscriptionID string) error {
	return r.c.Subscriptions.ProcessRenewal(ctx, subscriptionID)
}

// GraceExpiredIDs lists subscriptions whose grace period ran out.
func (r *SubscriptionRunner) GraceExpiredIDs(ctx context.Context, limit int) ([]string, error) {
	subs, err := r.c.Subscriptions.GraceExpired(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(subs))
	for _, s := range subs {
		out = append(out, s.ID)
	}
	return out, nil
}

// ExpireGrace ends one subscription whose grace period ran out.
func (r *SubscriptionRunner) ExpireGrace(ctx context.Context, subscriptionID string) error {
	return r.c.Subscriptions.ExpireGrace(ctx, subscriptionID)
}

// PaymentRunner adapts the payment service onto the worker's port.
type PaymentRunner struct{ c *Container }

var _ jobs.PaymentRunner = (*PaymentRunner)(nil)

// DueForRetryIDs lists failed payments whose retry time has arrived.
func (r *PaymentRunner) DueForRetryIDs(ctx context.Context, limit int) ([]string, error) {
	payments, err := r.c.Payments.DueForRetry(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(payments))
	for _, p := range payments {
		out = append(out, p.ID)
	}
	return out, nil
}

// RetryPayment starts a new attempt on a failed payment.
func (r *PaymentRunner) RetryPayment(ctx context.Context, paymentID string) error {
	return r.c.Payments.RetryPayment(ctx, paymentID)
}

// ReconcileRunner adapts the reconciler onto the worker's port.
type ReconcileRunner struct{ c *Container }

var _ jobs.ReconcileRunner = (*ReconcileRunner)(nil)

// Reconcile compares in-flight payments against the provider.
func (r *ReconcileRunner) Reconcile(ctx context.Context) error {
	_, err := r.c.Reconciler.RunOnce(ctx)
	return err
}

// MaintenanceRunner performs housekeeping.
type MaintenanceRunner struct{ c *Container }

var _ jobs.MaintenanceRunner = (*MaintenanceRunner)(nil)

// CleanExpiredIdempotencyKeys removes keys past their expiry.
//
// This deletes idempotency keys only. Financial records are never deleted by
// a job (DOCUMENTATION section 40, rule 2).
func (r *MaintenanceRunner) CleanExpiredIdempotencyKeys(ctx context.Context) (int64, error) {
	var removed int64
	err := r.c.TxManager.InTx(ctx, func(ctx context.Context) error {
		n, err := r.c.Idempotency.DeleteExpired(ctx, r.c.Clock.Now().Add(-idempotency.DefaultTTL))
		removed = n
		return err
	})
	return removed, err
}

// workerLocker adapts the Redis lock onto the worker's port, translating a
// lost race into the worker's own sentinel error.
type workerLocker struct{ locker *redisinfra.Locker }

var _ jobs.Locker = (*workerLocker)(nil)

func (l *workerLocker) WithLock(ctx context.Context, name string, ttl time.Duration, fn func(context.Context) error) error {
	err := l.locker.WithLock(ctx, name, ttl, fn)
	if errors.Is(err, redisinfra.ErrNotAcquired) {
		return jobs.ErrLockNotAcquired
	}
	return err
}

// WorkerConfig builds the job server configuration for this container.
func (c *Container) WorkerConfig() jobs.ServerConfig {
	return jobs.ServerConfig{
		RedisURL:      c.Config.Redis.URL,
		Concurrency:   c.Config.Jobs.Concurrency,
		Queues:        c.Config.Jobs.Queues,
		BatchSize:     c.Config.Jobs.OutboxBatchSize,
		LockTTL:       c.Config.Redis.LockTTL,
		Client:        c.Jobs,
		Subscriptions: &SubscriptionRunner{c: c},
		Payments:      &PaymentRunner{c: c},
		Reconciler:    &ReconcileRunner{c: c},
		Maintenance:   &MaintenanceRunner{c: c},
		Locker:        &workerLocker{locker: c.Locker},
		Logger:        c.Logger,
		OnFailure: func(ctx context.Context, taskType string, _ error) {
			if c.Telemetry.Metrics != nil {
				c.Telemetry.Metrics.JobFailures.Add(ctx, 1)
			}
		},
	}
}

// SchedulerConfig builds the periodic scheduler configuration.
func (c *Container) SchedulerConfig() jobs.SchedulerConfig {
	return jobs.SchedulerConfig{
		RedisURL:          c.Config.Redis.URL,
		ReconcileInterval: c.Config.Jobs.ReconcileInterval,
		Logger:            c.Logger,
	}
}
