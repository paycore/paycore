// Package domain holds the payment entity, its attempts and its state machine.
package domain

import (
	"fmt"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
)

// Status is the lifecycle state of a payment (DOCUMENTATION section 8).
type Status string

const (
	StatusPending           Status = "PENDING"
	StatusProcessing        Status = "PROCESSING"
	StatusSucceeded         Status = "SUCCEEDED"
	StatusFailed            Status = "FAILED"
	StatusCanceled          Status = "CANCELED"
	StatusExpired           Status = "EXPIRED"
	StatusRefunded          Status = "REFUNDED"
	StatusPartiallyRefunded Status = "PARTIALLY_REFUNDED"
)

// transitions is the payment state machine.
//
// SUCCEEDED is deliberately not reachable from FAILED: a payment that failed
// and later succeeds is a new attempt on the same payment, or a new payment —
// never a silent rewrite of a terminal financial record (DOCUMENTATION
// section 40, rule 11).
var transitions = map[Status][]Status{
	StatusPending:    {StatusProcessing, StatusSucceeded, StatusFailed, StatusCanceled, StatusExpired},
	StatusProcessing: {StatusSucceeded, StatusFailed, StatusCanceled, StatusExpired},
	StatusSucceeded:  {StatusRefunded, StatusPartiallyRefunded},

	// Terminal.
	StatusFailed:            {},
	StatusCanceled:          {},
	StatusExpired:           {},
	StatusRefunded:          {},
	StatusPartiallyRefunded: {StatusRefunded},
}

// Valid reports whether s is a known status.
func (s Status) Valid() bool {
	_, ok := transitions[s]
	return ok
}

// IsTerminal reports whether the payment can no longer change state.
func (s Status) IsTerminal() bool { return len(transitions[s]) == 0 }

// IsSettled reports whether money actually moved.
func (s Status) IsSettled() bool {
	return s == StatusSucceeded || s == StatusRefunded || s == StatusPartiallyRefunded
}

// InFlight reports whether the provider still owes us an answer.
func (s Status) InFlight() bool { return s == StatusPending || s == StatusProcessing }

// CanTransitionTo reports whether s may become target.
func (s Status) CanTransitionTo(target Status) bool {
	for _, allowed := range transitions[s] {
		if allowed == target {
			return true
		}
	}
	return false
}

// ErrInvalidTransition describes a rejected state change.
func ErrInvalidTransition(from, to Status) error {
	return apperr.Conflict("payment_invalid_transition",
		fmt.Sprintf("A payment cannot move from %s to %s.", from, to)).
		WithDetails(map[string]any{"from": string(from), "to": string(to)})
}

// Type is why a payment exists (DOCUMENTATION section 8).
type Type string

const (
	TypeInitialSubscription Type = "INITIAL_SUBSCRIPTION"
	TypeRenewal             Type = "RENEWAL"
	TypeOneTime             Type = "ONE_TIME"
	TypeUpgrade             Type = "UPGRADE"
	TypeDowngrade           Type = "DOWNGRADE"
	TypeManual              Type = "MANUAL"
)

// Valid reports whether t is a known payment type.
func (t Type) Valid() bool {
	switch t {
	case TypeInitialSubscription, TypeRenewal, TypeOneTime, TypeUpgrade, TypeDowngrade, TypeManual:
		return true
	default:
		return false
	}
}

// IsSubscriptionPayment reports whether the payment belongs to a subscription
// lifecycle.
func (t Type) IsSubscriptionPayment() bool {
	switch t {
	case TypeInitialSubscription, TypeRenewal, TypeUpgrade, TypeDowngrade:
		return true
	default:
		return false
	}
}
