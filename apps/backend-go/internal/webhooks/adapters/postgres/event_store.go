// Package postgres is the PostgreSQL adapter for the provider event store.
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
	"github.com/paycore/paycore/apps/backend-go/internal/webhooks/ports"
)

// EventStore records provider events in PostgreSQL.
type EventStore struct {
	tx *postgres.TxManager
}

// NewEventStore returns the PostgreSQL provider event store.
func NewEventStore(tx *postgres.TxManager) *EventStore { return &EventStore{tx: tx} }

var _ ports.EventStore = (*EventStore)(nil)

// Insert records a newly received event.
//
// The unique constraint on (provider, provider_event_id) is what makes a
// duplicate delivery a no-op: two concurrent deliveries of the same event
// cannot both win the insert.
func (s *EventStore) Insert(ctx context.Context, event ports.ProviderEvent) (bool, error) {
	const query = `
		INSERT INTO provider_events (provider, provider_event_id, event_type, payload, received_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (provider, provider_event_id) DO NOTHING
		RETURNING id`

	var id int64
	err := s.tx.Querier(ctx).QueryRow(ctx, query,
		event.Provider, event.ProviderEventID, nullable(event.EventType),
		event.Payload, event.ReceivedAt,
	).Scan(&id)
	if err != nil {
		if postgres.IsNoRows(err) {
			return true, nil // already received
		}
		return false, fmt.Errorf("webhooks: insert provider event: %w", err)
	}
	return false, nil
}

// MarkProcessed records that the event was applied successfully.
func (s *EventStore) MarkProcessed(ctx context.Context, provider, providerEventID string, at time.Time) error {
	const query = `
		UPDATE provider_events
		SET processed_at = $3, error = NULL
		WHERE provider = $1 AND provider_event_id = $2`

	if _, err := s.tx.Querier(ctx).Exec(ctx, query, provider, providerEventID, at); err != nil {
		return fmt.Errorf("webhooks: mark processed: %w", err)
	}
	return nil
}

// MarkFailed records why processing failed.
func (s *EventStore) MarkFailed(ctx context.Context, provider, providerEventID, reason string) error {
	const query = `
		UPDATE provider_events
		SET error = $3
		WHERE provider = $1 AND provider_event_id = $2`

	if _, err := s.tx.Querier(ctx).Exec(ctx, query, provider, providerEventID, reason); err != nil {
		return fmt.Errorf("webhooks: mark failed: %w", err)
	}
	return nil
}

// Get returns a stored event, or nil when it was never received.
func (s *EventStore) Get(ctx context.Context, provider, providerEventID string) (*ports.ProviderEvent, error) {
	const query = `
		SELECT id, provider, provider_event_id, COALESCE(event_type, ''), payload,
		       received_at, processed_at, COALESCE(error, '')
		FROM provider_events
		WHERE provider = $1 AND provider_event_id = $2`

	var e ports.ProviderEvent
	err := s.tx.Querier(ctx).QueryRow(ctx, query, provider, providerEventID).Scan(
		&e.ID, &e.Provider, &e.ProviderEventID, &e.EventType, &e.Payload,
		&e.ReceivedAt, &e.ProcessedAt, &e.Error,
	)
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("webhooks: get provider event: %w", err)
	}
	return &e, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
