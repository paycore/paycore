//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	billingservices "github.com/paycore/paycore/apps/backend-go/internal/billing/services"
	customerservices "github.com/paycore/paycore/apps/backend-go/internal/customers/services"
	paymentdomain "github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	subscriptiondomain "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/domain"
	subscriptionservices "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/services"
)

// TestSubscriptionLifecycle walks the end-to-end flow from DOCUMENTATION
// section 35: create customer, create subscription, collect, receive the
// webhook, activate, then renew.
func TestSubscriptionLifecycle(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	customer, err := e.customers.CreateCustomer(ctx, customerservices.CreateCustomerInput{
		ExternalUserID: "user_1",
		Email:          "subscriber@example.com",
		Phone:          "+260970000000",
		Country:        "ZM",
		Currency:       "ZMW",
	})
	if err != nil {
		t.Fatalf("create customer: %v", err)
	}

	plan, err := e.plans.CreatePlan(ctx, billingservices.CreatePlanInput{
		Name:          "Standard",
		AmountMinor:   25000, // K250.00
		Currency:      "ZMW",
		Interval:      "MONTH",
		IntervalCount: 1,
		Active:        true,
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}

	created, err := e.subscriptions.Create(ctx, subscriptionservices.CreateInput{
		CustomerID: customer.ID,
		PlanID:     plan.ID,
	})
	if err != nil {
		t.Fatalf("create subscription: %v", err)
	}

	// Nothing is entitled until the provider confirms payment.
	if created.Subscription.Status != subscriptiondomain.StatusIncomplete {
		t.Fatalf("status = %s, want INCOMPLETE before payment confirmation", created.Subscription.Status)
	}
	if created.PaymentID == "" {
		t.Fatal("creating a subscription must start a payment")
	}

	payment, err := e.payments.Get(ctx, created.PaymentID)
	if err != nil {
		t.Fatalf("get payment: %v", err)
	}
	if payment.Status != paymentdomain.StatusProcessing {
		t.Fatalf("payment status = %s, want PROCESSING", payment.Status)
	}

	// The provider confirms by webhook.
	result, err := e.webhooks.Process(ctx, e.provider.Name(),
		webhookPayload("evt_1", payment.ID, e.provider.Reference(payment.ID), "SUCCEEDED"),
		"test-signature")
	if err != nil {
		t.Fatalf("process webhook: %v", err)
	}
	if result.Duplicate {
		t.Fatal("the first delivery of an event must not be reported as a duplicate")
	}

	payment, err = e.payments.Get(ctx, payment.ID)
	if err != nil {
		t.Fatalf("get payment: %v", err)
	}
	if payment.Status != paymentdomain.StatusSucceeded {
		t.Fatalf("payment status = %s, want SUCCEEDED", payment.Status)
	}

	subscription, err := e.subscriptions.Get(ctx, created.Subscription.ID)
	if err != nil {
		t.Fatalf("get subscription: %v", err)
	}
	if subscription.Status != subscriptiondomain.StatusActive {
		t.Fatalf("status = %s, want ACTIVE after a confirmed payment", subscription.Status)
	}
	if subscription.CurrentPeriodEnd == nil {
		t.Fatal("an active subscription must have a billing period")
	}
	if want := e.clock.Now().AddDate(0, 1, 0); !subscription.CurrentPeriodEnd.Equal(want) {
		t.Fatalf("current_period_end = %s, want %s", subscription.CurrentPeriodEnd, want)
	}
}

// TestDuplicateWebhookIsIgnored is the guarantee from DOCUMENTATION section 36:
// a redelivered event must not apply its effects twice.
func TestDuplicateWebhookIsIgnored(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	_, paymentID := activeSubscription(t, e)

	// Redelivery means the *same* provider event id arriving twice; a new id
	// would be a new event.
	payload := webhookPayload(activationEventID(paymentID), paymentID,
		e.provider.Reference(paymentID), "SUCCEEDED")

	before, err := e.payments.Get(ctx, paymentID)
	if err != nil {
		t.Fatalf("get payment: %v", err)
	}

	result, err := e.webhooks.Process(ctx, e.provider.Name(), payload, "test-signature")
	if err != nil {
		t.Fatalf("redeliver webhook: %v", err)
	}
	if !result.Duplicate {
		t.Fatal("a redelivered event must be reported as a duplicate")
	}

	after, err := e.payments.Get(ctx, paymentID)
	if err != nil {
		t.Fatalf("get payment: %v", err)
	}
	if !after.CompletedAt.Equal(*before.CompletedAt) {
		t.Fatal("a duplicate webhook must not rewrite the settlement time")
	}
	if after.AttemptCount != before.AttemptCount {
		t.Fatal("a duplicate webhook must not add an attempt")
	}
}

// TestUnverifiedWebhookIsRejected checks that the endpoint fails closed.
func TestUnverifiedWebhookIsRejected(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	_, paymentID := activeSubscription(t, e)
	payload := webhookPayload("evt_forged", paymentID, e.provider.Reference(paymentID), "SUCCEEDED")

	if _, err := e.webhooks.Process(ctx, e.provider.Name(), payload, "wrong-signature"); err == nil {
		t.Fatal("an unverified webhook must be rejected")
	}
}

// TestFailedPaymentMovesSubscriptionToPastDue covers the failure branch of the
// billing lifecycle.
func TestFailedPaymentMovesSubscriptionToPastDue(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	subscriptionID, paymentID := activeSubscription(t, e)

	// Advance to the renewal date and run the renewal.
	e.clock.Advance(31 * 24 * time.Hour)
	if err := e.subscriptions.ProcessRenewal(ctx, subscriptionID); err != nil {
		t.Fatalf("process renewal: %v", err)
	}

	renewal := latestPaymentOtherThan(t, e, subscriptionID, paymentID)
	_, err := e.webhooks.Process(ctx, e.provider.Name(),
		webhookPayload("evt_fail", renewal, e.provider.Reference(renewal), "FAILED"),
		"test-signature")
	if err != nil {
		t.Fatalf("process webhook: %v", err)
	}

	subscription, err := e.subscriptions.Get(ctx, subscriptionID)
	if err != nil {
		t.Fatalf("get subscription: %v", err)
	}
	if subscription.Status != subscriptiondomain.StatusPastDue {
		t.Fatalf("status = %s, want PAST_DUE after a failed renewal", subscription.Status)
	}
	// The customer keeps their entitlements while the grace period runs.
	if !subscription.Status.IsEntitled() {
		t.Fatal("a PAST_DUE subscription must stay entitled inside its grace period")
	}
	if subscription.GraceEndsAt == nil {
		t.Fatal("a failed renewal must open a grace period")
	}
}

// TestEventsReachTheOutbox checks that state changes and their events commit
// together (DOCUMENTATION section 16).
func TestEventsReachTheOutbox(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	activeSubscription(t, e)

	if count := e.pendingOutboxCount(ctx); count == 0 {
		t.Fatal("the lifecycle must have written events to the outbox")
	}
}

// activeSubscription drives a subscription to ACTIVE and returns its id and
// the id of the payment that activated it.
func activeSubscription(t *testing.T, e *env) (subscriptionID, paymentID string) {
	t.Helper()
	ctx := context.Background()

	customer, err := e.customers.CreateCustomer(ctx, customerservices.CreateCustomerInput{
		ExternalUserID: "user_" + t.Name(),
		Phone:          "+260970000000",
		Country:        "ZM",
		Currency:       "ZMW",
	})
	if err != nil {
		t.Fatalf("create customer: %v", err)
	}

	plan, err := e.plans.CreatePlan(ctx, billingservices.CreatePlanInput{
		Name:          "Standard " + t.Name(),
		AmountMinor:   25000,
		Currency:      "ZMW",
		Interval:      "MONTH",
		IntervalCount: 1,
		Active:        true,
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}

	created, err := e.subscriptions.Create(ctx, subscriptionservices.CreateInput{
		CustomerID: customer.ID,
		PlanID:     plan.ID,
	})
	if err != nil {
		t.Fatalf("create subscription: %v", err)
	}

	if _, err := e.webhooks.Process(ctx, e.provider.Name(),
		webhookPayload(activationEventID(created.PaymentID), created.PaymentID,
			e.provider.Reference(created.PaymentID), "SUCCEEDED"),
		"test-signature"); err != nil {
		t.Fatalf("process webhook: %v", err)
	}

	return created.Subscription.ID, created.PaymentID
}

// activationEventID is the provider event id used to activate a payment, so a
// test can redeliver exactly that event.
func activationEventID(paymentID string) string { return "evt_" + paymentID }

// latestPaymentOtherThan returns the newest payment on a subscription that is
// not the given one.
func latestPaymentOtherThan(t *testing.T, e *env, subscriptionID, excluded string) string {
	t.Helper()

	var id string
	err := e.pool.QueryRow(context.Background(),
		`SELECT id FROM payments WHERE subscription_id = $1 AND id <> $2
		 ORDER BY created_at DESC LIMIT 1`, subscriptionID, excluded).Scan(&id)
	if err != nil {
		t.Fatalf("find renewal payment: %v", err)
	}
	return id
}

// webhookPayload builds a provider callback in the fake provider's format.
func webhookPayload(eventID, paymentID, providerReference string, status providers.Status) []byte {
	payload, _ := json.Marshal(map[string]string{
		"event_id":       eventID,
		"reference":      paymentID,
		"transaction_id": providerReference,
		"status":         string(status),
	})
	return payload
}

// TestFailedInitialPaymentLeavesSubscriptionIncomplete covers the branch the
// state machine forbids: a subscription that was never active must not become
// PAST_DUE, because PAST_DUE carries entitlements the customer never had.
func TestFailedInitialPaymentLeavesSubscriptionIncomplete(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	customer, err := e.customers.CreateCustomer(ctx, customerservices.CreateCustomerInput{
		ExternalUserID: "user_initial_failure",
		Phone:          "+260970000002",
		Country:        "ZM",
		Currency:       "ZMW",
	})
	if err != nil {
		t.Fatalf("create customer: %v", err)
	}

	plan, err := e.plans.CreatePlan(ctx, billingservices.CreatePlanInput{
		Name:          "Standard initial failure",
		AmountMinor:   25000,
		Currency:      "ZMW",
		Interval:      "MONTH",
		IntervalCount: 1,
		Active:        true,
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}

	// The provider is unreachable, as it would be during an outage.
	e.provider.FailNext(providers.NewError("fake", "network_error", "connection refused",
		providers.FailureTransient, 0, nil))

	created, err := e.subscriptions.Create(ctx, subscriptionservices.CreateInput{
		CustomerID: customer.ID,
		PlanID:     plan.ID,
	})
	// The provider failure is reported to the caller, but the records must
	// still be consistent.
	if err == nil {
		t.Fatal("a failed collection must be reported to the caller")
	}
	if created == nil || created.Subscription == nil {
		t.Fatal("the subscription must still be returned so it can be retried")
	}

	subscription, err := e.subscriptions.Get(ctx, created.Subscription.ID)
	if err != nil {
		t.Fatalf("get subscription: %v", err)
	}
	if subscription.Status != subscriptiondomain.StatusIncomplete {
		t.Fatalf("status = %s, want INCOMPLETE after a failed first payment", subscription.Status)
	}
	if subscription.Status.IsEntitled() {
		t.Fatal("a subscription whose first payment failed must not be entitled")
	}

	// The payment must have recorded the failure rather than being left in
	// flight: a stuck PENDING payment would be picked up by reconciliation
	// forever.
	var status, failureCode string
	err = e.pool.QueryRow(ctx,
		`SELECT status, COALESCE(failure_code, '') FROM payments WHERE subscription_id = $1`,
		created.Subscription.ID).Scan(&status, &failureCode)
	if err != nil {
		t.Fatalf("read payment: %v", err)
	}
	if status != string(paymentdomain.StatusFailed) {
		t.Fatalf("payment status = %s, want FAILED", status)
	}
	if failureCode != "network_error" {
		t.Fatalf("failure_code = %q, want the provider's own code", failureCode)
	}
}

// TestRetryingACreateReturnsTheSameSubscription is the guarantee that makes a
// provider outage safe to retry: the client repeats the request with the same
// idempotency key and gets the subscription it already has, not a second one.
func TestRetryingACreateReturnsTheSameSubscription(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	customer, err := e.customers.CreateCustomer(ctx, customerservices.CreateCustomerInput{
		ExternalUserID: "user_retry",
		Phone:          "+260970000003",
		Country:        "ZM",
		Currency:       "ZMW",
	})
	if err != nil {
		t.Fatalf("create customer: %v", err)
	}

	plan, err := e.plans.CreatePlan(ctx, billingservices.CreatePlanInput{
		Name:          "Standard retry",
		AmountMinor:   25000,
		Currency:      "ZMW",
		Interval:      "MONTH",
		IntervalCount: 1,
		Active:        true,
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}

	input := subscriptionservices.CreateInput{
		CustomerID:     customer.ID,
		PlanID:         plan.ID,
		IdempotencyKey: "idem_retry_1",
	}

	// The first attempt fails at the provider, exactly as it would during an
	// outage, after the subscription has been committed.
	e.provider.FailNext(providers.NewError("fake", "network_error", "connection refused",
		providers.FailureTransient, 0, nil))

	first, err := e.subscriptions.Create(ctx, input)
	if err == nil {
		t.Fatal("the first attempt was expected to fail at the provider")
	}

	// The client retries with the same key.
	second, err := e.subscriptions.Create(ctx, input)
	if err != nil {
		t.Fatalf("retry with the same idempotency key: %v", err)
	}

	if second.Subscription.ID != first.Subscription.ID {
		t.Fatalf("retry created a second subscription: %s then %s",
			first.Subscription.ID, second.Subscription.ID)
	}

	var count int
	if err := e.pool.QueryRow(ctx,
		`SELECT count(*) FROM subscriptions WHERE customer_id = $1`, customer.ID).Scan(&count); err != nil {
		t.Fatalf("count subscriptions: %v", err)
	}
	if count != 1 {
		t.Fatalf("the customer has %d subscriptions, want exactly 1", count)
	}
}

// TestOneTimePackageNeverComesDue covers the package case: a plan bought once
// grants its entitlement outright and must never be picked up by the renewal
// worker.
func TestOneTimePackageNeverComesDue(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	customer, err := e.customers.CreateCustomer(ctx, customerservices.CreateCustomerInput{
		ExternalUserID: "user_one_time",
		Phone:          "+260970000004",
		Country:        "ZM",
		Currency:       "ZMW",
	})
	if err != nil {
		t.Fatalf("create customer: %v", err)
	}

	plan, err := e.plans.CreatePlan(ctx, billingservices.CreatePlanInput{
		Name:        "Day pass",
		AmountMinor: 5000,
		Currency:    "ZMW",
		Interval:    "ONE_TIME",
		Active:      true,
	})
	if err != nil {
		t.Fatalf("create one-time plan: %v", err)
	}
	if plan.IsRecurring() {
		t.Fatal("a ONE_TIME plan must not be recurring")
	}

	created, err := e.subscriptions.Create(ctx, subscriptionservices.CreateInput{
		CustomerID: customer.ID,
		PlanID:     plan.ID,
	})
	if err != nil {
		t.Fatalf("buy the package: %v", err)
	}

	// The payment is a one-off, not the first instalment of anything.
	payment, err := e.payments.Get(ctx, created.PaymentID)
	if err != nil {
		t.Fatalf("get payment: %v", err)
	}
	if payment.Type != paymentdomain.TypeOneTime {
		t.Fatalf("payment type = %s, want ONE_TIME", payment.Type)
	}

	if _, err := e.webhooks.Process(ctx, e.provider.Name(),
		webhookPayload(activationEventID(created.PaymentID), created.PaymentID,
			e.provider.Reference(created.PaymentID), "SUCCEEDED"),
		"test-signature"); err != nil {
		t.Fatalf("process webhook: %v", err)
	}

	subscription, err := e.subscriptions.Get(ctx, created.Subscription.ID)
	if err != nil {
		t.Fatalf("get subscription: %v", err)
	}

	if subscription.Status != subscriptiondomain.StatusActive {
		t.Fatalf("status = %s, want ACTIVE", subscription.Status)
	}
	if !subscription.Status.IsEntitled() {
		t.Fatal("a purchased package must be entitled")
	}
	if subscription.NextBillingAt != nil {
		t.Fatalf("next_billing_at = %v, want none for a one-time package", subscription.NextBillingAt)
	}
	if subscription.CurrentPeriodEnd != nil {
		t.Fatalf("current_period_end = %v, want none for a one-time package", subscription.CurrentPeriodEnd)
	}

	// The renewal worker must not see it, now or ever.
	due, err := e.subscriptions.DueForRenewal(ctx, 100)
	if err != nil {
		t.Fatalf("due for renewal: %v", err)
	}
	for _, s := range due {
		if s.ID == subscription.ID {
			t.Fatal("a one-time package was queued for renewal")
		}
	}
}
