// Package domain holds the subscription entity and its state machine.
package domain

import (
	"fmt"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
)

// Status is a subscription lifecycle state (DOCUMENTATION section 6).
type Status string

const (
	// StatusIncomplete is a subscription awaiting its first successful payment.
	StatusIncomplete Status = "INCOMPLETE"
	// StatusTrialing is inside a trial and not yet charged.
	StatusTrialing Status = "TRIALING"
	// StatusActive is paid and entitled.
	StatusActive Status = "ACTIVE"
	// StatusPastDue has a failed renewal and is inside its grace period.
	StatusPastDue Status = "PAST_DUE"
	// StatusCanceled is terminal.
	StatusCanceled Status = "CANCELED"
	// StatusExpired is terminal: the grace period ran out.
	StatusExpired Status = "EXPIRED"

	// Reserved for later lifecycle work; no transition targets them yet.
	StatusPaused    Status = "PAUSED"
	StatusUnpaid    Status = "UNPAID"
	StatusSuspended Status = "SUSPENDED"
)

// transitions is the whole state machine. A transition that is not listed here
// cannot happen: status is never assigned directly, only through Transition.
//
// This is what stops `UPDATE subscriptions SET status = 'ACTIVE'` from being
// expressible in the domain (DOCUMENTATION section 6).
var transitions = map[Status][]Status{
	StatusIncomplete: {StatusActive, StatusTrialing, StatusCanceled, StatusExpired},
	StatusTrialing:   {StatusActive, StatusPastDue, StatusCanceled},
	StatusActive:     {StatusPastDue, StatusCanceled, StatusPaused},
	StatusPastDue:    {StatusActive, StatusCanceled, StatusExpired, StatusUnpaid},
	StatusPaused:     {StatusActive, StatusCanceled},
	StatusUnpaid:     {StatusActive, StatusCanceled, StatusExpired},

	// Terminal states.
	StatusCanceled:  {},
	StatusExpired:   {},
	StatusSuspended: {StatusActive, StatusCanceled},
}

// Valid reports whether s is a known status.
func (s Status) Valid() bool {
	_, ok := transitions[s]
	return ok
}

// IsTerminal reports whether the subscription can no longer change state.
func (s Status) IsTerminal() bool {
	return len(transitions[s]) == 0
}

// IsEntitled reports whether the customer should currently receive the
// plan's benefits. PAST_DUE keeps entitlements while retries run inside the
// grace period (DOCUMENTATION section 20).
func (s Status) IsEntitled() bool {
	switch s {
	case StatusActive, StatusTrialing, StatusPastDue:
		return true
	default:
		return false
	}
}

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
	return apperr.Conflict("subscription_invalid_transition",
		fmt.Sprintf("A subscription cannot move from %s to %s.", from, to)).
		WithDetails(map[string]any{"from": string(from), "to": string(to)})
}
