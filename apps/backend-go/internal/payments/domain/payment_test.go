package domain_test

import (
	"testing"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/money"
)

var now = time.Date(2026, time.August, 28, 12, 0, 0, 0, time.UTC)

func newPayment(t *testing.T) *domain.Payment {
	t.Helper()
	p, err := domain.New(domain.NewParams{
		CustomerID:     "cus_1",
		SubscriptionID: "sub_1",
		Amount:         money.MustNew(25000, "ZMW"),
		Type:           domain.TypeInitialSubscription,
		Provider:       "lipila",
	}, now)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return p
}

func TestNewRejectsZeroAndNegativeAmounts(t *testing.T) {
	for _, amount := range []int64{0, -1} {
		_, err := domain.New(domain.NewParams{
			CustomerID: "cus_1",
			Amount:     money.Money{Amount: amount, Currency: "ZMW"},
			Type:       domain.TypeOneTime,
			Provider:   "lipila",
		}, now)
		if err == nil {
			t.Fatalf("New with amount %d must be rejected", amount)
		}
	}
}

func TestNewRequiresASubscriptionForSubscriptionPayments(t *testing.T) {
	_, err := domain.New(domain.NewParams{
		CustomerID: "cus_1",
		Amount:     money.MustNew(25000, "ZMW"),
		Type:       domain.TypeRenewal,
		Provider:   "lipila",
	}, now)
	if err == nil {
		t.Fatal("a renewal without a subscription_id must be rejected")
	}
}

func TestSuccessIsNotReachableFromFailure(t *testing.T) {
	// A failed payment is a terminal financial record. A later success is a
	// new attempt or a new payment, never a rewrite of this one.
	p := newPayment(t)
	if err := p.MarkFailed("INSUFFICIENT_FUNDS", "no funds", nil, now); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}
	if err := p.MarkSucceeded("tx_1", now); err == nil {
		t.Fatal("FAILED -> SUCCEEDED must be rejected")
	}
	if p.Status != domain.StatusFailed {
		t.Fatalf("status = %s, want FAILED", p.Status)
	}
}

func TestMarkSucceededIsIdempotent(t *testing.T) {
	p := newPayment(t)
	if err := p.MarkProcessing("tx_1", now); err != nil {
		t.Fatalf("MarkProcessing: %v", err)
	}
	if err := p.MarkSucceeded("tx_1", now); err != nil {
		t.Fatalf("first MarkSucceeded: %v", err)
	}
	completedAt := *p.CompletedAt

	// A duplicate webhook must not move the settlement time.
	if err := p.MarkSucceeded("tx_1", now.Add(time.Hour)); err != nil {
		t.Fatalf("second MarkSucceeded: %v", err)
	}
	if !p.CompletedAt.Equal(completedAt) {
		t.Fatal("a repeated success must not rewrite completed_at")
	}
}

func TestSuccessClearsRetryScheduling(t *testing.T) {
	p := newPayment(t)
	p.ScheduleRetry(now.Add(time.Hour), now)
	if err := p.MarkSucceeded("tx_1", now); err != nil {
		t.Fatalf("MarkSucceeded: %v", err)
	}
	if p.NextRetryAt != nil {
		t.Fatal("a succeeded payment must not stay scheduled for retry")
	}
}

func TestProviderReferenceIsPreserved(t *testing.T) {
	p := newPayment(t)
	if err := p.MarkProcessing("tx_1", now); err != nil {
		t.Fatalf("MarkProcessing: %v", err)
	}
	// A later callback carrying no reference must not erase the one we have.
	if err := p.MarkSucceeded("", now); err != nil {
		t.Fatalf("MarkSucceeded: %v", err)
	}
	if p.ProviderReference != "tx_1" {
		t.Fatalf("provider_reference = %q, want it preserved as tx_1", p.ProviderReference)
	}
}

func TestRefundRules(t *testing.T) {
	p := newPayment(t)
	if err := p.MarkSucceeded("tx_1", now); err != nil {
		t.Fatalf("MarkSucceeded: %v", err)
	}

	if err := p.MarkRefunded(money.MustNew(30000, "ZMW"), now); err == nil {
		t.Fatal("refunding more than the payment must be rejected")
	}
	if err := p.MarkRefunded(money.MustNew(10000, "USD"), now); err == nil {
		t.Fatal("refunding in another currency must be rejected")
	}

	if err := p.MarkRefunded(money.MustNew(10000, "ZMW"), now); err != nil {
		t.Fatalf("partial refund: %v", err)
	}
	if p.Status != domain.StatusPartiallyRefunded {
		t.Fatalf("status = %s, want PARTIALLY_REFUNDED", p.Status)
	}

	if err := p.MarkRefunded(money.MustNew(25000, "ZMW"), now); err != nil {
		t.Fatalf("full refund: %v", err)
	}
	if p.Status != domain.StatusRefunded {
		t.Fatalf("status = %s, want REFUNDED", p.Status)
	}
}

func TestIsRetryableOnlyWhenScheduledAndDue(t *testing.T) {
	p := newPayment(t)
	retryAt := now.Add(time.Hour)
	if err := p.MarkFailed("TIMEOUT", "timed out", &retryAt, now); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}

	if p.IsRetryable(now) {
		t.Fatal("a payment must not be retryable before its retry time")
	}
	if !p.IsRetryable(retryAt) {
		t.Fatal("a payment must be retryable at its retry time")
	}
}

func TestAttemptsRecordEachTry(t *testing.T) {
	p := newPayment(t)

	first := domain.NewAttempt(p, 1, now)
	first.MarkFailed("TIMEOUT", "timed out", now)

	second := domain.NewAttempt(p, 2, now.Add(time.Minute))
	second.MarkSucceeded("tx_2", now.Add(time.Minute))

	if first.Status != domain.StatusFailed || second.Status != domain.StatusSucceeded {
		t.Fatal("each attempt must keep its own outcome")
	}
	if first.ID == second.ID {
		t.Fatal("attempts must be distinct records")
	}
}
