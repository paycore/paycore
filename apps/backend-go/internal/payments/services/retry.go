package services

import (
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	"github.com/paycore/paycore/apps/backend-go/internal/providers/lipila"
)

// RetryPolicy decides whether and when a failed payment is tried again
// (DOCUMENTATION section 19).
type RetryPolicy struct {
	// Backoff is the delay before each attempt. Its length is the maximum
	// number of attempts, so a permanent failure never retries forever.
	Backoff []time.Duration
	// MaxUnknownAttempts bounds retries of failures we could not classify.
	MaxUnknownAttempts int
}

// DefaultRetryPolicy is the schedule from the documentation: immediately,
// then +1m, +5m, +30m, +6h, +24h.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		Backoff: []time.Duration{
			0,
			1 * time.Minute,
			5 * time.Minute,
			30 * time.Minute,
			6 * time.Hour,
			24 * time.Hour,
		},
		MaxUnknownAttempts: 3,
	}
}

// NextAttemptAt returns when attempt number attemptCount+1 should run, or nil
// when the payment must not be retried.
//
// Permanent failures are never retried: charging again after "invalid account"
// only produces another failure and another customer-visible attempt.
func (p RetryPolicy) NextAttemptAt(class providers.FailureClass, attemptCount int, now time.Time) *time.Time {
	if class == providers.FailurePermanent {
		return nil
	}
	if class == providers.FailureUnknown && attemptCount >= p.MaxUnknownAttempts {
		return nil
	}
	if attemptCount >= len(p.Backoff) {
		return nil
	}

	next := now.Add(p.Backoff[attemptCount])
	return &next
}

// MaxAttempts is the total number of attempts the policy allows.
func (p RetryPolicy) MaxAttempts() int { return len(p.Backoff) }

// classifyFor maps a provider's failure code onto the retry policy.
//
// Each adapter owns its own vocabulary, so the mapping lives behind this one
// switch rather than being scattered through the service.
func classifyFor(provider, failureCode string) providers.FailureClass {
	switch provider {
	case lipila.Name:
		return lipila.ClassifyFailure(failureCode)
	default:
		return providers.FailureUnknown
	}
}
