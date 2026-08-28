// Package outbox implements the transactional outbox.
//
// Writing to the database and publishing to RabbitMQ cannot be made atomic, so
// events are written to outbox_events inside the same transaction as the state
// change, and a worker publishes them afterwards. A crash between the two
// leaves a recoverable row rather than a lost event (DOCUMENTATION section 16).
package outbox

import (
	"context"
	"fmt"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
)

// Status is the publication state of an outbox row.
type Status string

const (
	StatusPending   Status = "PENDING"
	StatusPublished Status = "PUBLISHED"
	// StatusFailed marks rows that exhausted their retries. They are kept for
	// inspection and manual replay; they are never deleted automatically.
	StatusFailed Status = "FAILED"
)

// Record is one row of outbox_events.
type Record struct {
	ID            int64
	EventID       string
	EventType     events.Type
	AggregateType events.AggregateType
	AggregateID   string
	CorrelationID string
	Payload       []byte
	Status        Status
	Attempts      int
	LastError     string
	CreatedAt     time.Time
	PublishedAt   *time.Time
}

// Store persists and drains outbox rows.
type Store struct {
	tx *postgres.TxManager
}

// NewStore returns a Store.
func NewStore(tx *postgres.TxManager) *Store { return &Store{tx: tx} }

// Record appends an event to the outbox, joining the caller's transaction.
//
// It is an error to call this outside a transaction: an event written on its
// own connection could commit while the state change it describes rolls back.
func (s *Store) Record(ctx context.Context, envelope events.Envelope) error {
	if !postgres.InTransaction(ctx) {
		return fmt.Errorf("outbox: Record must be called inside a transaction (event %s)", envelope.EventType)
	}

	const query = `
		INSERT INTO outbox_events (
			event_id, event_type, aggregate_type, aggregate_id,
			correlation_id, payload, status, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (event_id) DO NOTHING`

	_, err := s.tx.Querier(ctx).Exec(ctx, query,
		envelope.EventID,
		string(envelope.EventType),
		string(envelope.AggregateType),
		envelope.AggregateID,
		nullString(envelope.CorrelationID),
		marshal(envelope),
		string(StatusPending),
		envelope.OccurredAt,
	)
	if err != nil {
		return fmt.Errorf("outbox: record %s: %w", envelope.EventType, err)
	}
	return nil
}

// ClaimPending locks up to limit pending rows for this worker.
//
// SKIP LOCKED lets several outbox workers drain in parallel without any two of
// them claiming the same event.
func (s *Store) ClaimPending(ctx context.Context, limit int) ([]Record, error) {
	const query = `
		SELECT id, event_id, event_type, aggregate_type, aggregate_id,
		       COALESCE(correlation_id, ''), payload, status, attempts,
		       COALESCE(last_error, ''), created_at, published_at
		FROM outbox_events
		WHERE status = 'PENDING'
		  AND (next_attempt_at IS NULL OR next_attempt_at <= now())
		ORDER BY created_at
		LIMIT $1
		FOR UPDATE SKIP LOCKED`

	rows, err := s.tx.Querier(ctx).Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("outbox: claim pending: %w", err)
	}
	defer rows.Close()

	var out []Record
	for rows.Next() {
		var r Record
		var eventType, aggregateType, status string
		if err := rows.Scan(
			&r.ID, &r.EventID, &eventType, &aggregateType, &r.AggregateID,
			&r.CorrelationID, &r.Payload, &status, &r.Attempts,
			&r.LastError, &r.CreatedAt, &r.PublishedAt,
		); err != nil {
			return nil, fmt.Errorf("outbox: scan pending: %w", err)
		}
		r.EventType = events.Type(eventType)
		r.AggregateType = events.AggregateType(aggregateType)
		r.Status = Status(status)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("outbox: iterate pending: %w", err)
	}
	return out, nil
}

// MarkPublished records a successful publish.
func (s *Store) MarkPublished(ctx context.Context, id int64) error {
	const query = `
		UPDATE outbox_events
		SET status = 'PUBLISHED', published_at = now(), last_error = NULL
		WHERE id = $1`

	if _, err := s.tx.Querier(ctx).Exec(ctx, query, id); err != nil {
		return fmt.Errorf("outbox: mark published %d: %w", id, err)
	}
	return nil
}

// MarkFailed records a failed publish and schedules the next attempt. Once
// maxAttempts is reached the row is parked as FAILED for manual replay rather
// than retried forever.
func (s *Store) MarkFailed(ctx context.Context, id int64, cause error, backoff time.Duration, maxAttempts int) error {
	const query = `
		UPDATE outbox_events
		SET attempts = attempts + 1,
		    last_error = $2,
		    next_attempt_at = now() + $3::interval,
		    status = CASE WHEN attempts + 1 >= $4 THEN 'FAILED' ELSE 'PENDING' END
		WHERE id = $1`

	if _, err := s.tx.Querier(ctx).Exec(ctx, query, id, cause.Error(),
		fmt.Sprintf("%d milliseconds", backoff.Milliseconds()), maxAttempts); err != nil {
		return fmt.Errorf("outbox: mark failed %d: %w", id, err)
	}
	return nil
}

// PendingCount reports the outbox backlog, for the queue-depth metric.
func (s *Store) PendingCount(ctx context.Context) (int64, error) {
	const query = `SELECT count(*) FROM outbox_events WHERE status = 'PENDING'`

	var n int64
	if err := s.tx.Querier(ctx).QueryRow(ctx, query).Scan(&n); err != nil {
		return 0, fmt.Errorf("outbox: pending count: %w", err)
	}
	return n, nil
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// marshal renders the full envelope as the stored payload, so what the worker
// publishes is byte-identical to what the transaction committed.
func marshal(envelope events.Envelope) []byte {
	b, err := envelope.MarshalJSON()
	if err != nil {
		// Envelope.Data is already valid JSON by construction, so this cannot
		// fail in practice; returning an empty payload would lose the event.
		panic(fmt.Sprintf("outbox: marshal envelope %s: %v", envelope.EventID, err))
	}
	return b
}
