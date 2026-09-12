package domain

import (
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/ids"
)

// Subscription is the customer's agreement to receive a plan.
//
// Every state change goes through a method on this type: the payment provider
// reports what happened to a payment, and the subscription decides what that
// means for the agreement (DOCUMENTATION section 7).
type Subscription struct {
	ID         string
	CustomerID string
	PlanID     string
	Status     Status

	StartedAt          *time.Time
	CurrentPeriodStart *time.Time
	CurrentPeriodEnd   *time.Time
	NextBillingAt      *time.Time
	TrialEndAt         *time.Time

	CancelAtPeriodEnd bool
	CanceledAt        *time.Time
	// GraceEndsAt is when a PAST_DUE subscription stops being entitled.
	GraceEndsAt *time.Time

	Metadata  map[string]string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Transition is one recorded state change, appended to subscription_events so
// the lifecycle is auditable (DOCUMENTATION section 25).
type Transition struct {
	From     Status
	To       Status
	Reason   string
	Metadata map[string]any
	At       time.Time
}

// NewParams is the input to New.
type NewParams struct {
	CustomerID string
	PlanID     string
	// TrialEnd, when set, starts the subscription in TRIALING.
	TrialEnd *time.Time
	Metadata map[string]string
}

// New creates a subscription in INCOMPLETE, or TRIALING when the plan has a
// trial.
//
// A subscription is never born ACTIVE: entitlement follows a confirmed
// payment, never a client assertion (DOCUMENTATION section 40, rule 5).
func New(p NewParams, now time.Time) (*Subscription, error) {
	if p.CustomerID == "" {
		return nil, apperr.Invalid("subscription_customer_required", "customer_id is required.")
	}
	if p.PlanID == "" {
		return nil, apperr.Invalid("subscription_plan_required", "plan_id is required.")
	}

	s := &Subscription{
		ID:         ids.New(ids.Subscription),
		CustomerID: p.CustomerID,
		PlanID:     p.PlanID,
		Status:     StatusIncomplete,
		Metadata:   p.Metadata,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if p.TrialEnd != nil && p.TrialEnd.After(now) {
		trialEnd := p.TrialEnd.UTC()
		s.Status = StatusTrialing
		s.TrialEndAt = &trialEnd
		s.StartedAt = &now
		s.CurrentPeriodStart = &now
		s.CurrentPeriodEnd = &trialEnd
		// The first charge falls due when the trial ends.
		s.NextBillingAt = &trialEnd
	}

	return s, nil
}

// Activate moves the subscription to ACTIVE for the period that a successful
// payment has bought.
func (s *Subscription) Activate(periodStart, periodEnd time.Time, now time.Time) (Transition, error) {
	if s.Status == StatusActive {
		// Activating an already-active subscription is a no-op rather than an
		// error: webhooks and reconciliation both report the same success.
		return Transition{From: StatusActive, To: StatusActive, Reason: "already_active", At: now}, nil
	}
	if !s.Status.CanTransitionTo(StatusActive) {
		return Transition{}, ErrInvalidTransition(s.Status, StatusActive)
	}

	from := s.Status
	periodStart, periodEnd = periodStart.UTC(), periodEnd.UTC()

	if s.StartedAt == nil {
		s.StartedAt = &periodStart
	}
	s.Status = StatusActive
	s.CurrentPeriodStart = &periodStart
	s.CurrentPeriodEnd = &periodEnd
	s.NextBillingAt = &periodEnd
	s.GraceEndsAt = nil
	s.UpdatedAt = now

	return Transition{From: from, To: StatusActive, Reason: "payment_succeeded", At: now}, nil
}

// ActivateOneTime moves the subscription to ACTIVE for a package bought once.
//
// There is no period end and no next billing date: the entitlement is granted
// outright, so nothing will ever mark this subscription due.
func (s *Subscription) ActivateOneTime(now time.Time) (Transition, error) {
	if s.Status == StatusActive {
		return Transition{From: StatusActive, To: StatusActive, Reason: "already_active", At: now}, nil
	}
	if !s.Status.CanTransitionTo(StatusActive) {
		return Transition{}, ErrInvalidTransition(s.Status, StatusActive)
	}

	from := s.Status
	startedAt := now.UTC()

	if s.StartedAt == nil {
		s.StartedAt = &startedAt
	}
	s.Status = StatusActive
	s.CurrentPeriodStart = &startedAt
	s.CurrentPeriodEnd = nil
	s.NextBillingAt = nil
	s.GraceEndsAt = nil
	s.UpdatedAt = now

	return Transition{From: from, To: StatusActive, Reason: "one_time_payment_succeeded", At: now}, nil
}

// Renew extends the billing period after a successful renewal payment.
func (s *Subscription) Renew(periodEnd time.Time, now time.Time) (Transition, error) {
	if s.Status != StatusActive && !s.Status.CanTransitionTo(StatusActive) {
		return Transition{}, ErrInvalidTransition(s.Status, StatusActive)
	}
	// A subscription scheduled to cancel must not be renewed past its period.
	if s.CancelAtPeriodEnd {
		return Transition{}, apperr.Conflict("subscription_cancels_at_period_end",
			"This subscription is scheduled to cancel at the end of its period and cannot be renewed.")
	}

	from := s.Status
	periodStart := now.UTC()
	if s.CurrentPeriodEnd != nil {
		// Anchor the new period to the old one so a late renewal does not
		// shift the customer's billing anniversary.
		periodStart = s.CurrentPeriodEnd.UTC()
	}
	periodEnd = periodEnd.UTC()

	s.Status = StatusActive
	s.CurrentPeriodStart = &periodStart
	s.CurrentPeriodEnd = &periodEnd
	s.NextBillingAt = &periodEnd
	s.GraceEndsAt = nil
	s.UpdatedAt = now

	return Transition{From: from, To: StatusActive, Reason: "renewal_succeeded", At: now}, nil
}

// MarkPastDue records a failed payment and opens the grace period.
func (s *Subscription) MarkPastDue(graceEnds time.Time, now time.Time, reason string) (Transition, error) {
	if s.Status == StatusPastDue {
		return Transition{From: StatusPastDue, To: StatusPastDue, Reason: reason, At: now}, nil
	}
	if !s.Status.CanTransitionTo(StatusPastDue) {
		return Transition{}, ErrInvalidTransition(s.Status, StatusPastDue)
	}

	from := s.Status
	graceEnds = graceEnds.UTC()

	s.Status = StatusPastDue
	s.GraceEndsAt = &graceEnds
	s.UpdatedAt = now

	return Transition{From: from, To: StatusPastDue, Reason: reason, At: now}, nil
}

// Cancel ends the subscription, either immediately or at the end of the
// current period.
//
// Cancelling at period end keeps the customer entitled to what they already
// paid for; cancelling immediately does not refund them, which is a separate
// decision.
func (s *Subscription) Cancel(atPeriodEnd bool, now time.Time, reason string) (Transition, error) {
	if s.Status.IsTerminal() {
		return Transition{}, ErrInvalidTransition(s.Status, StatusCanceled)
	}

	if atPeriodEnd {
		if s.CurrentPeriodEnd == nil {
			return Transition{}, apperr.Conflict("subscription_no_current_period",
				"This subscription has no billing period to cancel at the end of.")
		}
		s.CancelAtPeriodEnd = true
		s.NextBillingAt = nil
		s.UpdatedAt = now
		return Transition{From: s.Status, To: s.Status, Reason: "cancel_scheduled", At: now}, nil
	}

	if !s.Status.CanTransitionTo(StatusCanceled) {
		return Transition{}, ErrInvalidTransition(s.Status, StatusCanceled)
	}

	from := s.Status
	canceledAt := now.UTC()

	s.Status = StatusCanceled
	s.CanceledAt = &canceledAt
	s.NextBillingAt = nil
	s.CancelAtPeriodEnd = false
	s.UpdatedAt = now

	return Transition{From: from, To: StatusCanceled, Reason: reason, At: now}, nil
}

// Reactivate clears a scheduled cancellation before the period ends.
func (s *Subscription) Reactivate(now time.Time) (Transition, error) {
	if s.Status.IsTerminal() {
		return Transition{}, apperr.Conflict("subscription_terminal",
			"A canceled or expired subscription cannot be reactivated; create a new one.")
	}
	if !s.CancelAtPeriodEnd {
		return Transition{}, apperr.Conflict("subscription_not_scheduled_for_cancellation",
			"This subscription is not scheduled to cancel.")
	}

	s.CancelAtPeriodEnd = false
	s.NextBillingAt = s.CurrentPeriodEnd
	s.UpdatedAt = now

	return Transition{From: s.Status, To: s.Status, Reason: "cancel_scheduled_cleared", At: now}, nil
}

// Expire ends a subscription whose grace period ran out.
func (s *Subscription) Expire(now time.Time) (Transition, error) {
	if !s.Status.CanTransitionTo(StatusExpired) {
		return Transition{}, ErrInvalidTransition(s.Status, StatusExpired)
	}

	from := s.Status
	s.Status = StatusExpired
	s.NextBillingAt = nil
	s.UpdatedAt = now

	return Transition{From: from, To: StatusExpired, Reason: "grace_period_exhausted", At: now}, nil
}

// ChangePlan moves the subscription to a different plan.
//
// The new terms take effect from the next period: the customer keeps what the
// current period already paid for, and no proration is attempted here.
func (s *Subscription) ChangePlan(planID string, now time.Time) (Transition, error) {
	if planID == "" {
		return Transition{}, apperr.Invalid("subscription_plan_required", "plan_id is required.")
	}
	if s.Status.IsTerminal() {
		return Transition{}, apperr.Conflict("subscription_terminal",
			"A canceled or expired subscription cannot change plan.")
	}
	if s.PlanID == planID {
		return Transition{}, apperr.Invalid("subscription_plan_unchanged",
			"This subscription is already on that plan.")
	}

	previous := s.PlanID
	s.PlanID = planID
	s.UpdatedAt = now

	return Transition{
		From:     s.Status,
		To:       s.Status,
		Reason:   "plan_changed",
		Metadata: map[string]any{"previous_plan_id": previous, "new_plan_id": planID},
		At:       now,
	}, nil
}

// IsDueForRenewal reports whether the subscription should be billed by now.
func (s *Subscription) IsDueForRenewal(now time.Time) bool {
	if s.CancelAtPeriodEnd || s.Status.IsTerminal() || s.NextBillingAt == nil {
		return false
	}
	return !s.NextBillingAt.After(now.UTC())
}

// GraceExpired reports whether a PAST_DUE subscription has run out of grace.
func (s *Subscription) GraceExpired(now time.Time) bool {
	return s.Status == StatusPastDue && s.GraceEndsAt != nil && !s.GraceEndsAt.After(now.UTC())
}
