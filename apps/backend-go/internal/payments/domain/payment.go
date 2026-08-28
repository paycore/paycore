package domain

import (
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/ids"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/money"
)

// Payment is a request to move money. It is modeled independently of any
// subscription: a subscription is only one of the reasons a payment exists
// (DOCUMENTATION section 8).
type Payment struct {
	ID         string
	CustomerID string
	// SubscriptionID is empty for one-off payments.
	SubscriptionID string
	Amount         money.Money
	Status         Status
	Type           Type
	// Provider is the adapter that executes the payment, e.g. "lipila".
	Provider string
	// ProviderReference is the provider's identifier. It is preserved for the
	// life of the record (DOCUMENTATION section 40, rule 7).
	ProviderReference string
	Description       string
	FailureCode       string
	FailureMessage    string
	// AttemptCount is the number of attempts made so far.
	AttemptCount int
	// NextRetryAt is when the retry worker should try again.
	NextRetryAt *time.Time
	Metadata    map[string]string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	FailedAt    *time.Time
}

// NewParams is the input to New.
type NewParams struct {
	CustomerID     string
	SubscriptionID string
	Amount         money.Money
	Type           Type
	Provider       string
	Description    string
	Metadata       map[string]string
}

// New validates the input and returns a payment in PENDING.
func New(p NewParams, now time.Time) (*Payment, error) {
	if p.CustomerID == "" {
		return nil, apperr.Invalid("payment_customer_required", "customer_id is required.")
	}
	if err := p.Amount.Validate(); err != nil {
		return nil, apperr.Invalid("payment_amount_invalid",
			"Amount must be a non-negative integer in minor units with a valid currency.")
	}
	if !p.Amount.IsPositive() {
		return nil, apperr.Invalid("payment_amount_invalid", "Amount must be greater than zero.")
	}
	if !p.Type.Valid() {
		return nil, apperr.Invalid("payment_type_invalid", "Payment type is not recognised.")
	}
	if p.Type.IsSubscriptionPayment() && p.SubscriptionID == "" {
		return nil, apperr.Invalid("payment_subscription_required",
			"subscription_id is required for a subscription payment.")
	}
	if p.Provider == "" {
		return nil, apperr.Invalid("payment_provider_required", "provider is required.")
	}

	return &Payment{
		ID:             ids.New(ids.Payment),
		CustomerID:     p.CustomerID,
		SubscriptionID: p.SubscriptionID,
		Amount:         p.Amount,
		Status:         StatusPending,
		Type:           p.Type,
		Provider:       p.Provider,
		Description:    p.Description,
		Metadata:       p.Metadata,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// MarkProcessing records that the provider accepted the request and now owes
// us an outcome.
func (p *Payment) MarkProcessing(providerReference string, now time.Time) error {
	if p.Status == StatusProcessing {
		return nil
	}
	if !p.Status.CanTransitionTo(StatusProcessing) {
		return ErrInvalidTransition(p.Status, StatusProcessing)
	}

	p.Status = StatusProcessing
	if providerReference != "" {
		p.ProviderReference = providerReference
	}
	p.UpdatedAt = now
	return nil
}

// MarkSucceeded records a confirmed collection.
//
// Repeating this on an already-succeeded payment is a no-op, not an error: a
// webhook, the API response and reconciliation all report the same success.
func (p *Payment) MarkSucceeded(providerReference string, now time.Time) error {
	if p.Status == StatusSucceeded {
		return nil
	}
	if !p.Status.CanTransitionTo(StatusSucceeded) {
		return ErrInvalidTransition(p.Status, StatusSucceeded)
	}

	completedAt := now.UTC()
	p.Status = StatusSucceeded
	if providerReference != "" {
		p.ProviderReference = providerReference
	}
	p.CompletedAt = &completedAt
	p.NextRetryAt = nil
	p.FailureCode = ""
	p.FailureMessage = ""
	p.UpdatedAt = now
	return nil
}

// MarkFailed records a failed collection and, when the failure is worth
// retrying, when to try again.
func (p *Payment) MarkFailed(failureCode, failureMessage string, nextRetryAt *time.Time, now time.Time) error {
	if p.Status == StatusFailed {
		return nil
	}
	if !p.Status.CanTransitionTo(StatusFailed) {
		return ErrInvalidTransition(p.Status, StatusFailed)
	}

	failedAt := now.UTC()
	p.Status = StatusFailed
	p.FailureCode = failureCode
	p.FailureMessage = failureMessage
	p.FailedAt = &failedAt
	p.NextRetryAt = nextRetryAt
	p.UpdatedAt = now
	return nil
}

// MarkCanceled records a payment abandoned before settlement.
func (p *Payment) MarkCanceled(reason string, now time.Time) error {
	if p.Status == StatusCanceled {
		return nil
	}
	if !p.Status.CanTransitionTo(StatusCanceled) {
		return ErrInvalidTransition(p.Status, StatusCanceled)
	}

	p.Status = StatusCanceled
	p.FailureCode = reason
	p.NextRetryAt = nil
	p.UpdatedAt = now
	return nil
}

// MarkExpired records a collection the customer never completed.
func (p *Payment) MarkExpired(now time.Time) error {
	if p.Status == StatusExpired {
		return nil
	}
	if !p.Status.CanTransitionTo(StatusExpired) {
		return ErrInvalidTransition(p.Status, StatusExpired)
	}

	p.Status = StatusExpired
	p.NextRetryAt = nil
	p.UpdatedAt = now
	return nil
}

// MarkRefunded records a refund. A partial refund keeps the payment eligible
// for further refunds up to the original amount.
func (p *Payment) MarkRefunded(refunded money.Money, now time.Time) error {
	if refunded.Currency != p.Amount.Currency {
		return apperr.Invalid("refund_currency_mismatch", "A refund must be in the currency of the payment.")
	}
	if refunded.Amount <= 0 || refunded.Amount > p.Amount.Amount {
		return apperr.Invalid("refund_amount_invalid", "A refund must be positive and no larger than the payment.")
	}

	target := StatusPartiallyRefunded
	if refunded.Amount == p.Amount.Amount {
		target = StatusRefunded
	}
	if !p.Status.CanTransitionTo(target) {
		return ErrInvalidTransition(p.Status, target)
	}

	p.Status = target
	p.UpdatedAt = now
	return nil
}

// ScheduleRetry records the next retry time for a failed payment.
func (p *Payment) ScheduleRetry(at time.Time, now time.Time) {
	retryAt := at.UTC()
	p.NextRetryAt = &retryAt
	p.UpdatedAt = now
}

// IsRetryable reports whether the payment is waiting to be retried by now.
func (p *Payment) IsRetryable(now time.Time) bool {
	return p.Status == StatusFailed && p.NextRetryAt != nil && !p.NextRetryAt.After(now.UTC())
}
