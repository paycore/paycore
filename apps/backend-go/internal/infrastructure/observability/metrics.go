package observability

import (
	"errors"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Metrics is the platform metric catalog from DOCUMENTATION section 26.
// Instruments are created once at start-up and shared by every component.
type Metrics struct {
	PaymentsCreated   metric.Int64Counter
	PaymentsSucceeded metric.Int64Counter
	PaymentsFailed    metric.Int64Counter
	PaymentDuration   metric.Float64Histogram

	WebhooksReceived  metric.Int64Counter
	WebhooksDuplicate metric.Int64Counter
	WebhooksFailed    metric.Int64Counter

	SubscriptionRenewals       metric.Int64Counter
	SubscriptionRenewalsFailed metric.Int64Counter

	ProviderRequestDuration metric.Float64Histogram
	ProviderErrors          metric.Int64Counter

	OutboxPending   metric.Int64Counter
	OutboxPublished metric.Int64Counter
	JobFailures     metric.Int64Counter

	ReconciliationDiscrepancies metric.Int64Counter
}

// NewMetrics creates every instrument in the catalog.
func NewMetrics(meter metric.Meter) (*Metrics, error) {
	var errs []error
	counter := func(name, desc string) metric.Int64Counter {
		c, err := meter.Int64Counter(name, metric.WithDescription(desc))
		if err != nil {
			errs = append(errs, err)
		}
		return c
	}
	histogram := func(name, desc, unit string) metric.Float64Histogram {
		h, err := meter.Float64Histogram(name, metric.WithDescription(desc), metric.WithUnit(unit))
		if err != nil {
			errs = append(errs, err)
		}
		return h
	}

	m := &Metrics{
		PaymentsCreated:   counter("payments_created_total", "Payments created."),
		PaymentsSucceeded: counter("payments_succeeded_total", "Payments that reached SUCCEEDED."),
		PaymentsFailed:    counter("payments_failed_total", "Payments that reached FAILED."),
		PaymentDuration:   histogram("payment_processing_duration", "Time from payment creation to a terminal status.", "s"),

		WebhooksReceived:  counter("webhooks_received_total", "Provider webhooks received."),
		WebhooksDuplicate: counter("webhooks_duplicate_total", "Provider webhooks rejected as already processed."),
		WebhooksFailed:    counter("webhooks_failed_total", "Provider webhooks that failed processing."),

		SubscriptionRenewals:       counter("subscription_renewals_total", "Subscription renewal attempts."),
		SubscriptionRenewalsFailed: counter("subscription_renewals_failed_total", "Subscription renewals that failed."),

		ProviderRequestDuration: histogram("provider_request_duration", "Latency of outbound provider calls.", "s"),
		ProviderErrors:          counter("provider_errors_total", "Errors returned by payment providers."),

		OutboxPending:   counter("outbox_events_pending_total", "Events written to the outbox awaiting publication."),
		OutboxPublished: counter("outbox_events_published_total", "Events published from the outbox to the broker."),
		JobFailures:     counter("job_failures_total", "Background job executions that failed."),

		ReconciliationDiscrepancies: counter("reconciliation_discrepancies_total", "Payments whose provider state disagreed with ours."),
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return m, nil
}

// Attrs is shorthand for a metric attribute set.
func Attrs(kv ...attribute.KeyValue) metric.MeasurementOption {
	return metric.WithAttributes(kv...)
}
