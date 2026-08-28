// Package ports declares the interfaces webhook processing depends on.
package ports

import (
	"context"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/providers"
)

// ProviderEvent is a received provider callback, persisted for auditing and
// deduplication (DOCUMENTATION section 13).
type ProviderEvent struct {
	ID              int64
	Provider        string
	ProviderEventID string
	EventType       string
	Payload         []byte
	ReceivedAt      time.Time
	ProcessedAt     *time.Time
	Error           string
}

// EventStore persists provider events. (provider, provider_event_id) is
// unique, which is what makes duplicate deliveries harmless.
type EventStore interface {
	// Insert records a newly received event. It reports already=true when the
	// event has been seen before, in which case nothing is written.
	Insert(ctx context.Context, event ProviderEvent) (already bool, err error)
	// MarkProcessed records that the event was applied successfully.
	MarkProcessed(ctx context.Context, provider, providerEventID string, at time.Time) error
	// MarkFailed records why processing failed, so it can be replayed.
	MarkFailed(ctx context.Context, provider, providerEventID, reason string) error
	// Get returns a stored event.
	Get(ctx context.Context, provider, providerEventID string) (*ProviderEvent, error)
}

// PaymentOutcomeApplier hands a provider outcome to the payment context.
type PaymentOutcomeApplier interface {
	ApplyProviderOutcome(ctx context.Context, provider string, event providers.WebhookEvent) error
}

// TxManager runs a unit of work atomically.
type TxManager interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}
