package outbox

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/logging"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
)

// Publisher hands one event to the broker.
type Publisher interface {
	Publish(ctx context.Context, envelope events.Envelope) error
}

// WorkerConfig tunes the drain loop.
type WorkerConfig struct {
	// PollInterval is how long to wait after an empty drain.
	PollInterval time.Duration
	// BatchSize bounds one drain.
	BatchSize int
	// MaxAttempts is how often an event is retried before being parked as
	// FAILED for manual replay.
	MaxAttempts int
	// BaseBackoff is the first retry delay; it doubles per attempt.
	BaseBackoff time.Duration
}

func (c WorkerConfig) withDefaults() WorkerConfig {
	if c.PollInterval <= 0 {
		c.PollInterval = 2 * time.Second
	}
	if c.BatchSize <= 0 {
		c.BatchSize = 100
	}
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 10
	}
	if c.BaseBackoff <= 0 {
		c.BaseBackoff = 5 * time.Second
	}
	return c
}

// Worker drains the outbox into the broker.
//
// Delivery is at least once: if the broker confirms a publish but the
// transaction that marks the row published then fails, the event is published
// again after restart. Every consumer therefore deduplicates on event_id.
type Worker struct {
	store     *Store
	publisher Publisher
	tx        *postgres.TxManager
	cfg       WorkerConfig
	logger    *slog.Logger

	onPublished func(ctx context.Context, envelope events.Envelope)
	onFailed    func(ctx context.Context, envelope events.Envelope, err error)
}

// NewWorker builds an outbox worker.
func NewWorker(store *Store, publisher Publisher, tx *postgres.TxManager, cfg WorkerConfig, logger *slog.Logger) *Worker {
	return &Worker{
		store:     store,
		publisher: publisher,
		tx:        tx,
		cfg:       cfg.withDefaults(),
		logger:    logger,
	}
}

// OnPublished registers a callback invoked after each successful publish, used
// for metrics.
func (w *Worker) OnPublished(fn func(ctx context.Context, envelope events.Envelope)) {
	w.onPublished = fn
}

// OnFailed registers a callback invoked after each failed publish.
func (w *Worker) OnFailed(fn func(ctx context.Context, envelope events.Envelope, err error)) {
	w.onFailed = fn
}

// Run drains the outbox until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	w.logger.Info("outbox worker started",
		slog.Duration("poll_interval", w.cfg.PollInterval),
		slog.Int("batch_size", w.cfg.BatchSize),
	)

	ticker := time.NewTicker(w.cfg.PollInterval)
	defer ticker.Stop()

	for {
		published, err := w.drainOnce(ctx)
		switch {
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			w.logger.Info("outbox worker stopped")
			return nil
		case err != nil:
			w.logger.ErrorContext(ctx, "outbox drain failed", slog.String("error", err.Error()))
		}

		// A full batch means there is more waiting; drain again immediately.
		if published >= w.cfg.BatchSize && err == nil {
			continue
		}

		select {
		case <-ctx.Done():
			w.logger.Info("outbox worker stopped")
			return nil
		case <-ticker.C:
		}
	}
}

// drainOnce claims and publishes a single batch. It returns the number of rows
// processed.
func (w *Worker) drainOnce(ctx context.Context) (int, error) {
	processed := 0

	err := w.tx.InTx(ctx, func(ctx context.Context) error {
		records, err := w.store.ClaimPending(ctx, w.cfg.BatchSize)
		if err != nil {
			return err
		}
		processed = len(records)

		for _, record := range records {
			envelope, err := events.UnmarshalEnvelope(record.Payload)
			if err != nil {
				// A payload that cannot be parsed will never publish; park it
				// rather than blocking the queue behind it.
				w.logger.ErrorContext(ctx, "outbox payload is corrupt, parking event",
					slog.String("event_id", record.EventID),
					slog.String("error", err.Error()),
				)
				if err := w.store.MarkFailed(ctx, record.ID, err, 0, 1); err != nil {
					return err
				}
				continue
			}

			publishCtx := logging.WithCorrelationID(ctx, envelope.CorrelationID)
			if err := w.publisher.Publish(publishCtx, envelope); err != nil {
				w.logger.WarnContext(ctx, "publishing outbox event failed",
					slog.String("event_id", envelope.EventID),
					slog.String("event_type", envelope.EventType.String()),
					slog.Int("attempts", record.Attempts+1),
					slog.String("error", err.Error()),
				)
				if w.onFailed != nil {
					w.onFailed(ctx, envelope, err)
				}
				if err := w.store.MarkFailed(ctx, record.ID, err, w.backoffFor(record.Attempts), w.cfg.MaxAttempts); err != nil {
					return err
				}
				continue
			}

			if err := w.store.MarkPublished(ctx, record.ID); err != nil {
				return err
			}
			if w.onPublished != nil {
				w.onPublished(ctx, envelope)
			}
			w.logger.DebugContext(ctx, "published outbox event",
				slog.String("event_id", envelope.EventID),
				slog.String("event_type", envelope.EventType.String()),
			)
		}
		return nil
	})

	return processed, err
}

// backoffFor doubles the delay per attempt, capped at an hour.
func (w *Worker) backoffFor(attempts int) time.Duration {
	const maxBackoff = time.Hour

	backoff := w.cfg.BaseBackoff
	for i := 0; i < attempts && backoff < maxBackoff; i++ {
		backoff *= 2
	}
	if backoff > maxBackoff {
		return maxBackoff
	}
	return backoff
}
