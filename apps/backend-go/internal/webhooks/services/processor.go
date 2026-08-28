// Package services processes inbound provider webhooks.
//
// The pipeline is fixed (DOCUMENTATION section 11): verify the signature,
// parse the payload, check idempotency, apply the outcome inside one
// transaction, then publish. A webhook never triggers a non-idempotent
// operation just because it arrived.
package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/clock"
	"github.com/paycore/paycore/apps/backend-go/internal/webhooks/ports"
)

// Result describes what processing a webhook did.
type Result struct {
	// Duplicate is true when the event had already been processed. The
	// endpoint still answers 200: the provider must stop redelivering.
	Duplicate bool
	// ProviderEventID identifies the event that was processed.
	ProviderEventID string
	EventType       string
}

// Processor verifies and applies provider webhooks.
type Processor struct {
	registry *providers.Registry
	store    ports.EventStore
	payments ports.PaymentOutcomeApplier
	tx       ports.TxManager
	clock    clock.Clock
	logger   *slog.Logger

	onReceived  func(ctx context.Context, provider string)
	onDuplicate func(ctx context.Context, provider string)
	onFailed    func(ctx context.Context, provider string)
}

// Config configures a Processor.
type Config struct {
	Registry     *providers.Registry
	EventStore   ports.EventStore
	PaymentsPort ports.PaymentOutcomeApplier
	TxManager    ports.TxManager
	Clock        clock.Clock
	Logger       *slog.Logger
}

// NewProcessor builds the webhook processor.
func NewProcessor(cfg Config) *Processor {
	if cfg.Clock == nil {
		cfg.Clock = clock.System{}
	}
	return &Processor{
		registry: cfg.Registry,
		store:    cfg.EventStore,
		payments: cfg.PaymentsPort,
		tx:       cfg.TxManager,
		clock:    cfg.Clock,
		logger:   cfg.Logger,
	}
}

// OnReceived, OnDuplicate and OnFailed register metric callbacks.
func (p *Processor) OnReceived(fn func(ctx context.Context, provider string))  { p.onReceived = fn }
func (p *Processor) OnDuplicate(fn func(ctx context.Context, provider string)) { p.onDuplicate = fn }
func (p *Processor) OnFailed(fn func(ctx context.Context, provider string))    { p.onFailed = fn }

// Process handles one inbound webhook.
func (p *Processor) Process(ctx context.Context, providerName string, payload []byte, signature string) (Result, error) {
	if p.onReceived != nil {
		p.onReceived(ctx, providerName)
	}

	provider, err := p.registry.Get(providerName)
	if err != nil {
		return Result{}, apperr.NotFound("webhook_provider_unknown", "Unknown webhook provider.")
	}

	// Verification comes first: nothing is stored or acted on until the
	// callback is proven to have come from the provider.
	if err := provider.VerifyWebhook(ctx, payload, signature); err != nil {
		if p.onFailed != nil {
			p.onFailed(ctx, providerName)
		}
		p.logger.WarnContext(ctx, "rejected an unverified webhook",
			slog.String("provider", providerName),
			slog.String("error", err.Error()),
		)
		return Result{}, apperr.Unauthorized("webhook_signature_invalid",
			"The webhook signature could not be verified.")
	}

	event, err := provider.ParseWebhook(ctx, payload)
	if err != nil {
		if p.onFailed != nil {
			p.onFailed(ctx, providerName)
		}
		return Result{}, apperr.Invalid("webhook_payload_invalid", "The webhook payload could not be parsed.")
	}

	result := Result{ProviderEventID: event.ProviderEventID, EventType: event.EventType}

	err = p.tx.InTx(ctx, func(ctx context.Context) error {
		already, err := p.store.Insert(ctx, ports.ProviderEvent{
			Provider:        providerName,
			ProviderEventID: event.ProviderEventID,
			EventType:       event.EventType,
			Payload:         payload,
			ReceivedAt:      p.clock.Now(),
		})
		if err != nil {
			return err
		}
		if already {
			// Already processed: return success so the provider stops
			// redelivering, without applying anything a second time.
			result.Duplicate = true
			return nil
		}

		if err := p.payments.ApplyProviderOutcome(ctx, providerName, event); err != nil {
			return err
		}
		return p.store.MarkProcessed(ctx, providerName, event.ProviderEventID, p.clock.Now())
	})
	if err != nil {
		if p.onFailed != nil {
			p.onFailed(ctx, providerName)
		}
		// Record the failure outside the rolled-back transaction so the event
		// can be inspected and replayed.
		if markErr := p.store.MarkFailed(context.WithoutCancel(ctx), providerName, event.ProviderEventID, err.Error()); markErr != nil {
			p.logger.ErrorContext(ctx, "could not record webhook failure",
				slog.String("provider", providerName),
				slog.String("provider_event_id", event.ProviderEventID),
				slog.String("error", markErr.Error()),
			)
		}
		return result, err
	}

	if result.Duplicate {
		if p.onDuplicate != nil {
			p.onDuplicate(ctx, providerName)
		}
		p.logger.InfoContext(ctx, "ignored a duplicate webhook",
			slog.String("provider", providerName),
			slog.String("provider_event_id", event.ProviderEventID),
		)
		return result, nil
	}

	p.logger.InfoContext(ctx, "processed webhook",
		slog.String("provider", providerName),
		slog.String("provider_event_id", event.ProviderEventID),
		slog.String("event_type", event.EventType),
		slog.String("status", string(event.Status)),
	)
	return result, nil
}

// Replay reprocesses a stored event, for operator-driven recovery after a bug
// or an outage.
func (p *Processor) Replay(ctx context.Context, providerName, providerEventID string) error {
	stored, err := p.store.Get(ctx, providerName, providerEventID)
	if err != nil {
		return err
	}
	if stored == nil {
		return apperr.NotFound("webhook_event_not_found", "That provider event was not received.")
	}

	provider, err := p.registry.Get(providerName)
	if err != nil {
		return apperr.NotFound("webhook_provider_unknown", "Unknown webhook provider.")
	}

	event, err := provider.ParseWebhook(ctx, stored.Payload)
	if err != nil {
		return err
	}

	return p.tx.InTx(ctx, func(ctx context.Context) error {
		if err := p.payments.ApplyProviderOutcome(ctx, providerName, event); err != nil {
			return err
		}
		return p.store.MarkProcessed(ctx, providerName, providerEventID, p.clock.Now())
	})
}

// ErrNotFound reports whether err means the stored event does not exist.
func ErrNotFound(err error) bool {
	var appErr *apperr.Error
	return errors.As(err, &appErr) && appErr.Kind == apperr.KindNotFound
}

// StaleAfter is how long a webhook may sit unprocessed before it is worth
// alerting on.
const StaleAfter = 15 * time.Minute
