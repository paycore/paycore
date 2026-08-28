// Package reconciliation compares our payment records against the provider's.
//
// Webhooks are never the only source of truth: they get lost, arrive out of
// order, or land while the service is down. This job asks the provider what
// actually happened to every payment we still believe is in flight
// (DOCUMENTATION section 21).
package reconciliation

import (
	"context"
	"log/slog"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/providers"
)

// PaymentReader lists payments that need reconciling.
type PaymentReader interface {
	StuckInFlight(ctx context.Context, minAge time.Duration, limit int) ([]*domain.Payment, error)
	Provider(name string) (providers.PaymentProvider, error)
}

// OutcomeApplier applies a provider-reported outcome to a payment.
type OutcomeApplier interface {
	ApplyReconciledOutcome(ctx context.Context, paymentID string, tx providers.Transaction) error
}

// Config configures the reconciler.
type Config struct {
	Payments PaymentReader
	Applier  OutcomeApplier
	Logger   *slog.Logger
	// MinAge skips payments too fresh to be considered stuck; a collection
	// the customer is still confirming is not a discrepancy.
	MinAge time.Duration
	// BatchSize bounds one pass.
	BatchSize int
}

// Reconciler compares internal payment state with the provider's.
type Reconciler struct {
	cfg Config

	onDiscrepancy func(ctx context.Context, paymentID string, from, to providers.Status)
}

// New builds a Reconciler.
func New(cfg Config) *Reconciler {
	if cfg.MinAge <= 0 {
		cfg.MinAge = 2 * time.Minute
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 100
	}
	return &Reconciler{cfg: cfg}
}

// OnDiscrepancy registers a callback for payments whose provider state
// disagreed with ours, used for the discrepancy metric.
func (r *Reconciler) OnDiscrepancy(fn func(ctx context.Context, paymentID string, from, to providers.Status)) {
	r.onDiscrepancy = fn
}

// Report summarises one reconciliation pass.
type Report struct {
	Checked      int
	Resolved     int
	StillPending int
	Errors       int
}

// RunOnce reconciles one batch of in-flight payments.
func (r *Reconciler) RunOnce(ctx context.Context) (Report, error) {
	var report Report

	payments, err := r.cfg.Payments.StuckInFlight(ctx, r.cfg.MinAge, r.cfg.BatchSize)
	if err != nil {
		return report, err
	}

	for _, payment := range payments {
		report.Checked++

		provider, err := r.cfg.Payments.Provider(payment.Provider)
		if err != nil {
			report.Errors++
			r.cfg.Logger.ErrorContext(ctx, "cannot reconcile against an unconfigured provider",
				slog.String("payment_id", payment.ID),
				slog.String("provider", payment.Provider),
			)
			continue
		}

		// Prefer the provider's own reference; fall back to ours, which the
		// provider echoes when it has not issued one yet.
		reference := payment.ProviderReference
		if reference == "" {
			reference = payment.ID
		}

		tx, err := provider.GetTransaction(ctx, reference)
		if err != nil {
			report.Errors++
			r.cfg.Logger.WarnContext(ctx, "provider lookup failed during reconciliation",
				slog.String("payment_id", payment.ID),
				slog.String("provider", payment.Provider),
				slog.String("error", err.Error()),
			)
			continue
		}

		if !tx.Status.IsTerminal() {
			report.StillPending++
			continue
		}

		r.cfg.Logger.InfoContext(ctx, "reconciliation resolved a stuck payment",
			slog.String("payment_id", payment.ID),
			slog.String("internal_status", string(payment.Status)),
			slog.String("provider_status", string(tx.Status)),
		)
		if r.onDiscrepancy != nil {
			r.onDiscrepancy(ctx, payment.ID, providers.Status(payment.Status), tx.Status)
		}

		if err := r.cfg.Applier.ApplyReconciledOutcome(ctx, payment.ID, tx); err != nil {
			report.Errors++
			r.cfg.Logger.ErrorContext(ctx, "could not apply a reconciled outcome",
				slog.String("payment_id", payment.ID),
				slog.String("error", err.Error()),
			)
			continue
		}
		report.Resolved++
	}

	return report, nil
}
