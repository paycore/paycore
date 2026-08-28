package app

import (
	"context"

	"go.opentelemetry.io/otel/attribute"

	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/observability"
	"github.com/paycore/paycore/apps/backend-go/internal/providers"
)

// instrument connects the components' callbacks to the metric catalog, so the
// dashboards in DOCUMENTATION section 26 have data to draw.
func (c *Container) instrument() {
	metrics := c.Telemetry.Metrics
	if metrics == nil {
		return
	}

	c.OutboxWorker.OnPublished(func(ctx context.Context, envelope events.Envelope) {
		metrics.OutboxPublished.Add(ctx, 1, observability.Attrs(
			attribute.String("event_type", envelope.EventType.String()),
		))
		switch envelope.EventType {
		case events.PaymentCreated:
			metrics.PaymentsCreated.Add(ctx, 1)
		case events.PaymentSucceeded:
			metrics.PaymentsSucceeded.Add(ctx, 1)
		case events.PaymentFailed:
			metrics.PaymentsFailed.Add(ctx, 1)
		case events.SubscriptionRenewed:
			metrics.SubscriptionRenewals.Add(ctx, 1)
		case events.SubscriptionPaymentFailed:
			metrics.SubscriptionRenewalsFailed.Add(ctx, 1)
		}
	})

	c.OutboxWorker.OnFailed(func(ctx context.Context, envelope events.Envelope, _ error) {
		metrics.OutboxPending.Add(ctx, 1, observability.Attrs(
			attribute.String("event_type", envelope.EventType.String()),
		))
	})

	c.Webhooks.OnReceived(func(ctx context.Context, provider string) {
		metrics.WebhooksReceived.Add(ctx, 1, observability.Attrs(attribute.String("provider", provider)))
	})
	c.Webhooks.OnDuplicate(func(ctx context.Context, provider string) {
		metrics.WebhooksDuplicate.Add(ctx, 1, observability.Attrs(attribute.String("provider", provider)))
	})
	c.Webhooks.OnFailed(func(ctx context.Context, provider string) {
		metrics.WebhooksFailed.Add(ctx, 1, observability.Attrs(attribute.String("provider", provider)))
	})

	c.Reconciler.OnDiscrepancy(func(ctx context.Context, _ string, from, to providers.Status) {
		metrics.ReconciliationDiscrepancies.Add(ctx, 1, observability.Attrs(
			attribute.String("internal_status", string(from)),
			attribute.String("provider_status", string(to)),
		))
	})
}
