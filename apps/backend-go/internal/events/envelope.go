package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/logging"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/ids"
)

// Envelope wraps every published domain event.
//
// Field names are part of the contract; changing them is a breaking change for
// every consumer.
type Envelope struct {
	EventID       string          `json:"event_id"`
	EventType     Type            `json:"event_type"`
	Version       int             `json:"version"`
	OccurredAt    time.Time       `json:"occurred_at"`
	CorrelationID string          `json:"correlation_id,omitempty"`
	AggregateType AggregateType   `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	Data          json.RawMessage `json:"data"`
}

// New builds an envelope, marshalling data as the payload and taking the
// correlation id from ctx so the event can be traced back to its cause.
func New(ctx context.Context, eventType Type, aggregate AggregateType, aggregateID string, data any) (Envelope, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return Envelope{}, fmt.Errorf("events: marshal %s payload: %w", eventType, err)
	}

	return Envelope{
		EventID:       ids.New(ids.Event),
		EventType:     eventType,
		Version:       CurrentVersion,
		OccurredAt:    time.Now().UTC(),
		CorrelationID: logging.CorrelationID(ctx),
		AggregateType: aggregate,
		AggregateID:   aggregateID,
		Data:          payload,
	}, nil
}

// Recorder appends an event to the transactional outbox.
//
// It joins the transaction carried by ctx, so the event and the state change
// that produced it commit together or not at all. Nothing in the domain
// publishes to the broker directly (DOCUMENTATION section 16).
type Recorder interface {
	Record(ctx context.Context, envelope Envelope) error
}

// Publisher hands an event to the message broker. Only the outbox worker
// implements or calls this.
type Publisher interface {
	Publish(ctx context.Context, envelope Envelope) error
}

// MarshalJSON renders the envelope in its wire format.
func (e Envelope) MarshalJSON() ([]byte, error) {
	type alias Envelope
	return json.Marshal(alias(e))
}

// UnmarshalEnvelope parses a stored or received envelope.
func UnmarshalEnvelope(b []byte) (Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(b, &e); err != nil {
		return Envelope{}, fmt.Errorf("events: unmarshal envelope: %w", err)
	}
	return e, nil
}
