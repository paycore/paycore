package domain_test

import (
	"testing"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/subscriptions/domain"
)

var now = time.Date(2026, time.August, 28, 12, 0, 0, 0, time.UTC)

func newIncomplete(t *testing.T) *domain.Subscription {
	t.Helper()
	s, err := domain.New(domain.NewParams{CustomerID: "cus_1", PlanID: "plan_1"}, now)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func TestNewStartsIncomplete(t *testing.T) {
	s := newIncomplete(t)

	if s.Status != domain.StatusIncomplete {
		t.Fatalf("status = %s, want INCOMPLETE", s.Status)
	}
	if s.Status.IsEntitled() {
		t.Fatal("an unpaid subscription must not be entitled")
	}
}

func TestNewWithTrialStartsTrialing(t *testing.T) {
	trialEnd := now.AddDate(0, 0, 14)
	s, err := domain.New(domain.NewParams{CustomerID: "cus_1", PlanID: "plan_1", TrialEnd: &trialEnd}, now)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if s.Status != domain.StatusTrialing {
		t.Fatalf("status = %s, want TRIALING", s.Status)
	}
	if s.NextBillingAt == nil || !s.NextBillingAt.Equal(trialEnd) {
		t.Fatalf("next_billing_at = %v, want the trial end %s", s.NextBillingAt, trialEnd)
	}
	if !s.Status.IsEntitled() {
		t.Fatal("a trialing subscription must be entitled")
	}
}

func TestNewWithPastTrialIgnoresIt(t *testing.T) {
	trialEnd := now.AddDate(0, 0, -1)
	s, err := domain.New(domain.NewParams{CustomerID: "cus_1", PlanID: "plan_1", TrialEnd: &trialEnd}, now)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if s.Status != domain.StatusIncomplete {
		t.Fatalf("status = %s, want INCOMPLETE for an already-expired trial", s.Status)
	}
}

func TestActivateSetsThePaidPeriod(t *testing.T) {
	s := newIncomplete(t)
	periodEnd := now.AddDate(0, 1, 0)

	transition, err := s.Activate(now, periodEnd, now)
	if err != nil {
		t.Fatalf("Activate: %v", err)
	}

	if transition.From != domain.StatusIncomplete || transition.To != domain.StatusActive {
		t.Fatalf("transition = %s -> %s, want INCOMPLETE -> ACTIVE", transition.From, transition.To)
	}
	if s.NextBillingAt == nil || !s.NextBillingAt.Equal(periodEnd) {
		t.Fatalf("next_billing_at = %v, want %s", s.NextBillingAt, periodEnd)
	}
}

func TestActivateIsIdempotent(t *testing.T) {
	// A webhook and the reconciliation job can both report the same success.
	s := newIncomplete(t)
	periodEnd := now.AddDate(0, 1, 0)

	if _, err := s.Activate(now, periodEnd, now); err != nil {
		t.Fatalf("first Activate: %v", err)
	}
	if _, err := s.Activate(now, periodEnd, now); err != nil {
		t.Fatalf("second Activate must not error: %v", err)
	}
}

func TestCanceledIsTerminal(t *testing.T) {
	s := newIncomplete(t)
	if _, err := s.Activate(now, now.AddDate(0, 1, 0), now); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if _, err := s.Cancel(false, now, "requested_by_customer"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}

	if !s.Status.IsTerminal() {
		t.Fatal("CANCELED must be terminal")
	}
	if _, err := s.Activate(now, now.AddDate(0, 2, 0), now); err == nil {
		t.Fatal("reactivating a canceled subscription must be rejected")
	}
	if s.Status.IsEntitled() {
		t.Fatal("a canceled subscription must not be entitled")
	}
}

func TestPastDueKeepsEntitlementDuringGrace(t *testing.T) {
	s := newIncomplete(t)
	if _, err := s.Activate(now, now.AddDate(0, 1, 0), now); err != nil {
		t.Fatalf("Activate: %v", err)
	}

	graceEnds := now.Add(72 * time.Hour)
	if _, err := s.MarkPastDue(graceEnds, now, "payment_failed"); err != nil {
		t.Fatalf("MarkPastDue: %v", err)
	}

	if !s.Status.IsEntitled() {
		t.Fatal("PAST_DUE must stay entitled while in grace")
	}
	if s.GraceExpired(now.Add(time.Hour)) {
		t.Fatal("grace must not be expired an hour in")
	}
	if !s.GraceExpired(graceEnds) {
		t.Fatal("grace must be expired at the grace end")
	}
}

func TestPastDueRecoversToActive(t *testing.T) {
	s := newIncomplete(t)
	if _, err := s.Activate(now, now.AddDate(0, 1, 0), now); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if _, err := s.MarkPastDue(now.Add(72*time.Hour), now, "payment_failed"); err != nil {
		t.Fatalf("MarkPastDue: %v", err)
	}

	retryAt := now.Add(24 * time.Hour)
	if _, err := s.Renew(retryAt.AddDate(0, 1, 0), retryAt); err != nil {
		t.Fatalf("Renew after a successful retry: %v", err)
	}

	if s.Status != domain.StatusActive {
		t.Fatalf("status = %s, want ACTIVE", s.Status)
	}
	if s.GraceEndsAt != nil {
		t.Fatal("recovering must clear the grace deadline")
	}
}

func TestExpireOnlyFromPastDue(t *testing.T) {
	s := newIncomplete(t)
	if _, err := s.Activate(now, now.AddDate(0, 1, 0), now); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if _, err := s.Expire(now); err == nil {
		t.Fatal("an ACTIVE subscription must not expire directly")
	}

	if _, err := s.MarkPastDue(now.Add(72*time.Hour), now, "payment_failed"); err != nil {
		t.Fatalf("MarkPastDue: %v", err)
	}
	if _, err := s.Expire(now.Add(96 * time.Hour)); err != nil {
		t.Fatalf("Expire from PAST_DUE: %v", err)
	}
	if s.Status != domain.StatusExpired {
		t.Fatalf("status = %s, want EXPIRED", s.Status)
	}
}

func TestCancelAtPeriodEndBlocksRenewal(t *testing.T) {
	s := newIncomplete(t)
	periodEnd := now.AddDate(0, 1, 0)
	if _, err := s.Activate(now, periodEnd, now); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if _, err := s.Cancel(true, now, "requested_by_customer"); err != nil {
		t.Fatalf("Cancel at period end: %v", err)
	}

	if s.Status != domain.StatusActive {
		t.Fatalf("status = %s, want the subscription to stay ACTIVE until the period ends", s.Status)
	}
	if s.IsDueForRenewal(periodEnd) {
		t.Fatal("a subscription cancelling at period end must not come due for renewal")
	}
	if _, err := s.Renew(periodEnd.AddDate(0, 1, 0), periodEnd); err == nil {
		t.Fatal("renewing a subscription scheduled to cancel must be rejected")
	}
	if s.CurrentPeriodEnd == nil || !s.CurrentPeriodEnd.Equal(periodEnd) {
		t.Fatal("a rejected renewal must not have moved the billing period")
	}
}

func TestReactivateClearsScheduledCancellation(t *testing.T) {
	s := newIncomplete(t)
	periodEnd := now.AddDate(0, 1, 0)
	if _, err := s.Activate(now, periodEnd, now); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if _, err := s.Cancel(true, now, "requested_by_customer"); err != nil {
		t.Fatalf("Cancel at period end: %v", err)
	}
	if _, err := s.Reactivate(now); err != nil {
		t.Fatalf("Reactivate: %v", err)
	}

	if s.CancelAtPeriodEnd {
		t.Fatal("reactivating must clear cancel_at_period_end")
	}
	if !s.IsDueForRenewal(periodEnd) {
		t.Fatal("a reactivated subscription must come due at its period end")
	}
}

func TestRenewAnchorsToThePreviousPeriodEnd(t *testing.T) {
	// A renewal processed late must not shift the billing anniversary.
	s := newIncomplete(t)
	periodEnd := now.AddDate(0, 1, 0)
	if _, err := s.Activate(now, periodEnd, now); err != nil {
		t.Fatalf("Activate: %v", err)
	}

	late := periodEnd.Add(36 * time.Hour)
	if _, err := s.Renew(periodEnd.AddDate(0, 1, 0), late); err != nil {
		t.Fatalf("Renew: %v", err)
	}

	if s.CurrentPeriodStart == nil || !s.CurrentPeriodStart.Equal(periodEnd) {
		t.Fatalf("current_period_start = %v, want the previous period end %s", s.CurrentPeriodStart, periodEnd)
	}
}

func TestChangePlanRejectsTheSamePlan(t *testing.T) {
	s := newIncomplete(t)
	if _, err := s.ChangePlan("plan_1", now); err == nil {
		t.Fatal("changing to the current plan must be rejected")
	}
	if _, err := s.ChangePlan("plan_2", now); err != nil {
		t.Fatalf("ChangePlan: %v", err)
	}
	if s.PlanID != "plan_2" {
		t.Fatalf("plan_id = %s, want plan_2", s.PlanID)
	}
}

func TestEveryStatusIsReachableInTheTransitionTable(t *testing.T) {
	for _, status := range []domain.Status{
		domain.StatusIncomplete, domain.StatusTrialing, domain.StatusActive,
		domain.StatusPastDue, domain.StatusCanceled, domain.StatusExpired,
		domain.StatusPaused, domain.StatusUnpaid, domain.StatusSuspended,
	} {
		if !status.Valid() {
			t.Fatalf("status %s is missing from the transition table", status)
		}
	}
}

func TestActivateOneTimeNeverComesDue(t *testing.T) {
	s := newIncomplete(t)

	transition, err := s.ActivateOneTime(now)
	if err != nil {
		t.Fatalf("ActivateOneTime: %v", err)
	}
	if transition.To != domain.StatusActive {
		t.Fatalf("transition to %s, want ACTIVE", transition.To)
	}

	if s.NextBillingAt != nil {
		t.Fatal("a package bought once must have no next billing date")
	}
	if s.CurrentPeriodEnd != nil {
		t.Fatal("a package bought once must have no period end")
	}
	if !s.Status.IsEntitled() {
		t.Fatal("a purchased package must be entitled")
	}

	// The renewal worker asks this question; it must always answer no.
	for _, when := range []time.Time{now, now.AddDate(1, 0, 0), now.AddDate(10, 0, 0)} {
		if s.IsDueForRenewal(when) {
			t.Fatalf("a one-time purchase came due at %s", when)
		}
	}
}

func TestActivateOneTimeIsIdempotent(t *testing.T) {
	s := newIncomplete(t)
	if _, err := s.ActivateOneTime(now); err != nil {
		t.Fatalf("first ActivateOneTime: %v", err)
	}
	if _, err := s.ActivateOneTime(now.Add(time.Hour)); err != nil {
		t.Fatalf("second ActivateOneTime must not error: %v", err)
	}
}
