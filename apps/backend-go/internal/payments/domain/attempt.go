package domain

import (
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/ids"
)

// Attempt is one try at collecting a payment.
//
// Attempts are append-only. A payment that failed twice and succeeded on the
// third try keeps all three rows: this is what makes retries auditable and
// refunds explicable (DOCUMENTATION section 9).
type Attempt struct {
	ID            string
	PaymentID     string
	AttemptNumber int
	Provider      string
	// ProviderReference is the provider's identifier for this attempt.
	ProviderReference string
	Status            Status
	FailureCode       string
	FailureMessage    string
	RequestedAt       time.Time
	CompletedAt       *time.Time
}

// NewAttempt starts a new attempt on a payment.
func NewAttempt(payment *Payment, attemptNumber int, now time.Time) *Attempt {
	return &Attempt{
		ID:            ids.New(ids.Attempt),
		PaymentID:     payment.ID,
		AttemptNumber: attemptNumber,
		Provider:      payment.Provider,
		Status:        StatusPending,
		RequestedAt:   now,
	}
}

// MarkAccepted records that the provider took the request.
func (a *Attempt) MarkAccepted(providerReference string) {
	a.Status = StatusProcessing
	if providerReference != "" {
		a.ProviderReference = providerReference
	}
}

// MarkSucceeded closes the attempt as successful.
func (a *Attempt) MarkSucceeded(providerReference string, now time.Time) {
	completedAt := now.UTC()
	a.Status = StatusSucceeded
	if providerReference != "" {
		a.ProviderReference = providerReference
	}
	a.CompletedAt = &completedAt
}

// MarkFailed closes the attempt as failed, preserving the provider's own codes.
func (a *Attempt) MarkFailed(failureCode, failureMessage string, now time.Time) {
	completedAt := now.UTC()
	a.Status = StatusFailed
	a.FailureCode = failureCode
	a.FailureMessage = failureMessage
	a.CompletedAt = &completedAt
}
