package domain

import (
	"strings"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/ids"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/money"
)

// Plan defines what a customer subscribes to (DOCUMENTATION section 5.2).
type Plan struct {
	ID          string
	Name        string
	Description string
	// Price is stored in integer minor units; never a float.
	Price    money.Money
	Interval Interval
	// IntervalCount is the number of intervals per period: 3 with MONTH is
	// quarterly billing.
	IntervalCount int
	TrialDays     int
	Active        bool
	Metadata      map[string]string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewPlanParams is the input to NewPlan.
type NewPlanParams struct {
	Name          string
	Description   string
	Price         money.Money
	Interval      Interval
	IntervalCount int
	TrialDays     int
	Active        bool
	Metadata      map[string]string
}

// NewPlan validates the input and returns a plan.
func NewPlan(p NewPlanParams, now time.Time) (*Plan, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return nil, apperr.Invalid("plan_name_required", "Plan name is required.")
	}
	if err := p.Price.Validate(); err != nil {
		return nil, apperr.Invalid("plan_price_invalid", "Plan price must be a non-negative amount with a valid currency.")
	}
	if !p.Interval.Valid() {
		return nil, apperr.Invalid("plan_interval_invalid",
			"Billing interval must be one of ONE_TIME, DAY, WEEK, MONTH, YEAR.")
	}
	if p.IntervalCount <= 0 {
		p.IntervalCount = 1
	}
	if p.TrialDays < 0 {
		return nil, apperr.Invalid("plan_trial_days_invalid", "Trial days must not be negative.")
	}
	// A trial on a package bought once has nothing to convert into.
	if !p.Interval.IsRecurring() && p.TrialDays > 0 {
		return nil, apperr.Invalid("plan_trial_not_supported",
			"A one-time plan cannot have a trial.")
	}
	if !p.Interval.IsRecurring() {
		p.IntervalCount = 1
	}

	return &Plan{
		ID:            ids.New(ids.Plan),
		Name:          name,
		Description:   strings.TrimSpace(p.Description),
		Price:         p.Price,
		Interval:      p.Interval,
		IntervalCount: p.IntervalCount,
		TrialDays:     p.TrialDays,
		Active:        p.Active,
		Metadata:      p.Metadata,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// UpdateParams carries the mutable fields of a plan. A nil pointer leaves the
// field unchanged.
//
// Price and interval are deliberately absent: changing what an existing
// subscriber is charged by editing their plan would rewrite the terms they
// agreed to. Publish a new plan and move subscribers to it instead.
type UpdateParams struct {
	Name        *string
	Description *string
	TrialDays   *int
	Active      *bool
	Metadata    map[string]string
}

// Apply validates and applies an update.
func (p *Plan) Apply(u UpdateParams, now time.Time) error {
	if u.Name != nil {
		name := strings.TrimSpace(*u.Name)
		if name == "" {
			return apperr.Invalid("plan_name_required", "Plan name is required.")
		}
		p.Name = name
	}
	if u.Description != nil {
		p.Description = strings.TrimSpace(*u.Description)
	}
	if u.TrialDays != nil {
		if *u.TrialDays < 0 {
			return apperr.Invalid("plan_trial_days_invalid", "Trial days must not be negative.")
		}
		p.TrialDays = *u.TrialDays
	}
	if u.Active != nil {
		p.Active = *u.Active
	}
	if u.Metadata != nil {
		p.Metadata = u.Metadata
	}

	p.UpdatedAt = now
	return nil
}

// IsRecurring reports whether the plan renews. A one-time plan is a package
// bought once: it grants its entitlement and never comes due again.
func (p *Plan) IsRecurring() bool { return p.Interval.IsRecurring() }

// HasTrial reports whether the plan starts with a trial.
func (p *Plan) HasTrial() bool { return p.TrialDays > 0 }

// TrialEnd returns when a trial started at from expires.
func (p *Plan) TrialEnd(from time.Time) time.Time {
	return from.UTC().AddDate(0, 0, p.TrialDays)
}

// PeriodEnd returns the end of a billing period that starts at from.
//
// Only meaningful for a recurring plan; check IsRecurring first.
func (p *Plan) PeriodEnd(from time.Time) time.Time {
	return p.Interval.Advance(from, p.IntervalCount)
}
