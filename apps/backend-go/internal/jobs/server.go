package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/logging"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/ids"
)

// SubscriptionRunner is the subscription work the worker performs.
type SubscriptionRunner interface {
	DueForRenewalIDs(ctx context.Context, limit int) ([]string, error)
	ProcessRenewal(ctx context.Context, subscriptionID string) error
	GraceExpiredIDs(ctx context.Context, limit int) ([]string, error)
	ExpireGrace(ctx context.Context, subscriptionID string) error
}

// PaymentRunner is the payment work the worker performs.
type PaymentRunner interface {
	DueForRetryIDs(ctx context.Context, limit int) ([]string, error)
	RetryPayment(ctx context.Context, paymentID string) error
}

// ReconcileRunner reconciles in-flight payments against the provider.
type ReconcileRunner interface {
	Reconcile(ctx context.Context) error
}

// MaintenanceRunner performs housekeeping.
type MaintenanceRunner interface {
	CleanExpiredIdempotencyKeys(ctx context.Context) (int64, error)
}

// Locker serialises work on one aggregate across worker replicas.
type Locker interface {
	WithLock(ctx context.Context, name string, ttl time.Duration, fn func(context.Context) error) error
}

// ServerConfig configures the worker.
type ServerConfig struct {
	RedisURL    string
	Concurrency int
	Queues      map[string]int
	// BatchSize bounds how many items one scan enqueues.
	BatchSize int
	// LockTTL bounds how long a crashed worker holds a per-aggregate lock.
	LockTTL time.Duration

	Client        *Client
	Subscriptions SubscriptionRunner
	Payments      PaymentRunner
	Reconciler    ReconcileRunner
	Maintenance   MaintenanceRunner
	Locker        Locker
	Logger        *slog.Logger

	// OnFailure is called for every failed job execution, for metrics.
	OnFailure func(ctx context.Context, taskType string, err error)
}

// Server runs background jobs.
type Server struct {
	cfg    ServerConfig
	server *asynq.Server
}

// ErrLockNotAcquired is returned when another worker holds the lock for an
// aggregate. It is not a failure: the other worker is doing the work.
var ErrLockNotAcquired = errors.New("jobs: another worker holds the lock")

// NewServer builds the job server.
func NewServer(cfg ServerConfig) (*Server, error) {
	opt, err := asynq.ParseRedisURI(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("jobs: parse REDIS_URL: %w", err)
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 10
	}
	if len(cfg.Queues) == 0 {
		cfg.Queues = map[string]int{QueueCritical: 6, QueueDefault: 3, QueueLow: 1}
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 100
	}
	if cfg.LockTTL <= 0 {
		cfg.LockTTL = 5 * time.Minute
	}

	logger := cfg.Logger

	server := asynq.NewServer(opt, asynq.Config{
		Concurrency: cfg.Concurrency,
		Queues:      cfg.Queues,
		// Retries use the same exponential shape as payment retries, so a
		// provider outage does not turn into a thundering herd.
		RetryDelayFunc: asynq.RetryDelayFunc(func(n int, _ error, _ *asynq.Task) time.Duration {
			backoff := time.Duration(1<<uint(n)) * time.Second
			if backoff > time.Hour {
				return time.Hour
			}
			return backoff
		}),
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			if errors.Is(err, ErrLockNotAcquired) {
				return
			}
			logger.ErrorContext(ctx, "job failed",
				slog.String("task_type", task.Type()),
				slog.String("error", err.Error()),
			)
			if cfg.OnFailure != nil {
				cfg.OnFailure(ctx, task.Type(), err)
			}
		}),
		Logger: &asynqLogger{logger: logger},
	})

	return &Server{cfg: cfg, server: server}, nil
}

// Run starts the worker and blocks until ctx is cancelled.
func (s *Server) Run(ctx context.Context) error {
	mux := asynq.NewServeMux()
	mux.Use(s.correlate)

	mux.HandleFunc(TypeScanRenewals, s.handleScanRenewals)
	mux.HandleFunc(TypeRenewSubscription, s.handleRenewSubscription)
	mux.HandleFunc(TypeExpireGracePeriods, s.handleExpireGrace)
	mux.HandleFunc(TypeRetryPayments, s.handleScanRetries)
	mux.HandleFunc(TypeRetryPayment, s.handleRetryPayment)
	mux.HandleFunc(TypeReconcilePayments, s.handleReconcile)
	mux.HandleFunc(TypeCleanIdempotency, s.handleCleanIdempotency)

	if err := s.server.Start(mux); err != nil {
		return fmt.Errorf("jobs: start worker: %w", err)
	}

	<-ctx.Done()
	s.cfg.Logger.Info("job worker shutting down")
	// Shutdown waits for in-flight jobs: a job that has already called the
	// provider must be allowed to record what happened.
	s.server.Shutdown()
	return nil
}

// correlate gives every job execution its own correlation id, so the events it
// publishes can be traced back to it.
func (s *Server) correlate(next asynq.Handler) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
		ctx = logging.WithCorrelationID(ctx, ids.New(ids.Job))
		ctx = logging.WithRequestID(ctx, ids.New(ids.Job))
		return next.ProcessTask(ctx, task)
	})
}

// handleScanRenewals finds due subscriptions and queues one task each, so a
// slow renewal cannot block the rest of the batch.
func (s *Server) handleScanRenewals(ctx context.Context, _ *asynq.Task) error {
	subscriptionIDs, err := s.cfg.Subscriptions.DueForRenewalIDs(ctx, s.cfg.BatchSize)
	if err != nil {
		return err
	}
	for _, id := range subscriptionIDs {
		if err := s.cfg.Client.EnqueueRenewal(ctx, id); err != nil {
			s.cfg.Logger.ErrorContext(ctx, "could not queue a renewal",
				slog.String("subscription_id", id),
				slog.String("error", err.Error()),
			)
		}
	}
	s.cfg.Logger.InfoContext(ctx, "queued renewals", slog.Int("count", len(subscriptionIDs)))
	return nil
}

// handleRenewSubscription renews one subscription under a distributed lock.
func (s *Server) handleRenewSubscription(ctx context.Context, task *asynq.Task) error {
	var payload RenewSubscriptionPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		// A payload we cannot parse will never parse; do not retry it.
		return fmt.Errorf("jobs: %w: %v", asynq.SkipRetry, err)
	}

	return s.withLock(ctx, "subscription-renewal:"+payload.SubscriptionID, func(ctx context.Context) error {
		return s.cfg.Subscriptions.ProcessRenewal(ctx, payload.SubscriptionID)
	})
}

// handleExpireGrace ends subscriptions whose grace period ran out.
func (s *Server) handleExpireGrace(ctx context.Context, _ *asynq.Task) error {
	subscriptionIDs, err := s.cfg.Subscriptions.GraceExpiredIDs(ctx, s.cfg.BatchSize)
	if err != nil {
		return err
	}
	for _, id := range subscriptionIDs {
		err := s.withLock(ctx, "subscription-expiry:"+id, func(ctx context.Context) error {
			return s.cfg.Subscriptions.ExpireGrace(ctx, id)
		})
		if err != nil && !errors.Is(err, ErrLockNotAcquired) {
			s.cfg.Logger.ErrorContext(ctx, "could not expire a subscription",
				slog.String("subscription_id", id),
				slog.String("error", err.Error()),
			)
		}
	}
	return nil
}

// handleScanRetries queues retries for failed payments that are due.
func (s *Server) handleScanRetries(ctx context.Context, _ *asynq.Task) error {
	paymentIDs, err := s.cfg.Payments.DueForRetryIDs(ctx, s.cfg.BatchSize)
	if err != nil {
		return err
	}
	for _, id := range paymentIDs {
		if err := s.cfg.Client.EnqueuePaymentRetry(ctx, id); err != nil {
			s.cfg.Logger.ErrorContext(ctx, "could not queue a payment retry",
				slog.String("payment_id", id),
				slog.String("error", err.Error()),
			)
		}
	}
	s.cfg.Logger.InfoContext(ctx, "queued payment retries", slog.Int("count", len(paymentIDs)))
	return nil
}

// handleRetryPayment retries one payment under a distributed lock.
func (s *Server) handleRetryPayment(ctx context.Context, task *asynq.Task) error {
	var payload RetryPaymentPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("jobs: %w: %v", asynq.SkipRetry, err)
	}

	return s.withLock(ctx, "payment-retry:"+payload.PaymentID, func(ctx context.Context) error {
		return s.cfg.Payments.RetryPayment(ctx, payload.PaymentID)
	})
}

// handleReconcile compares in-flight payments against the provider.
func (s *Server) handleReconcile(ctx context.Context, _ *asynq.Task) error {
	if s.cfg.Reconciler == nil {
		return nil
	}
	return s.cfg.Reconciler.Reconcile(ctx)
}

// handleCleanIdempotency removes expired idempotency keys.
func (s *Server) handleCleanIdempotency(ctx context.Context, _ *asynq.Task) error {
	if s.cfg.Maintenance == nil {
		return nil
	}
	removed, err := s.cfg.Maintenance.CleanExpiredIdempotencyKeys(ctx)
	if err != nil {
		return err
	}
	s.cfg.Logger.InfoContext(ctx, "removed expired idempotency keys", slog.Int64("count", removed))
	return nil
}

// withLock runs fn while holding the named lock, treating a lost race as a
// success: the worker that holds the lock is already doing the work.
func (s *Server) withLock(ctx context.Context, name string, fn func(context.Context) error) error {
	if s.cfg.Locker == nil {
		return fn(ctx)
	}

	err := s.cfg.Locker.WithLock(ctx, name, s.cfg.LockTTL, fn)
	if errors.Is(err, ErrLockNotAcquired) {
		s.cfg.Logger.DebugContext(ctx, "another worker holds the lock", slog.String("lock", name))
		return nil
	}
	return err
}

// asynqLogger adapts slog to asynq's logger interface.
type asynqLogger struct{ logger *slog.Logger }

func (l *asynqLogger) Debug(args ...any) { l.logger.Debug(fmt.Sprint(args...)) }
func (l *asynqLogger) Info(args ...any)  { l.logger.Info(fmt.Sprint(args...)) }
func (l *asynqLogger) Warn(args ...any)  { l.logger.Warn(fmt.Sprint(args...)) }
func (l *asynqLogger) Error(args ...any) { l.logger.Error(fmt.Sprint(args...)) }
func (l *asynqLogger) Fatal(args ...any) { l.logger.Error(fmt.Sprint(args...)) }
