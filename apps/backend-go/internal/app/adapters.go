// Package app is the composition root: it builds every component and adapts
// the bounded contexts onto each other's ports.
//
// The adapters in this file are the anti-corruption layer. They are the only
// place where one context's types are translated into another's, which is what
// keeps the contexts independently deployable later (DOCUMENTATION section 4).
package app

import (
	"context"
	"time"

	billingservices "github.com/paycore/paycore/apps/backend-go/internal/billing/services"
	customerdomain "github.com/paycore/paycore/apps/backend-go/internal/customers/domain"
	customerservices "github.com/paycore/paycore/apps/backend-go/internal/customers/services"
	paymentdomain "github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
	paymentports "github.com/paycore/paycore/apps/backend-go/internal/payments/ports"
	paymentservices "github.com/paycore/paycore/apps/backend-go/internal/payments/services"
	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	subscriptionports "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/ports"
	subscriptionservices "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/services"
)

// planReader adapts the billing context onto the subscription context's
// PlanReader port.
type planReader struct{ plans *billingservices.PlanService }

var _ subscriptionports.PlanReader = (*planReader)(nil)

func (r *planReader) GetPlan(ctx context.Context, planID string) (subscriptionports.PlanSnapshot, error) {
	plan, err := r.plans.GetPlan(ctx, planID)
	if err != nil {
		return subscriptionports.PlanSnapshot{}, err
	}
	return subscriptionports.PlanSnapshot{
		ID:            plan.ID,
		AmountMinor:   plan.Price.Amount,
		Currency:      plan.Price.Currency,
		Interval:      string(plan.Interval),
		IntervalCount: plan.IntervalCount,
		TrialDays:     plan.TrialDays,
		Active:        plan.Active,
		Recurring:     plan.IsRecurring(),
	}, nil
}

// PeriodEnd applies the plan's own interval arithmetic, so month-end clamping
// lives in one place.
func (r *planReader) PeriodEnd(ctx context.Context, planID string, from time.Time) (time.Time, error) {
	plan, err := r.plans.GetPlan(ctx, planID)
	if err != nil {
		return time.Time{}, err
	}
	return plan.PeriodEnd(from), nil
}

// customerGate adapts the customer context onto the subscription context's
// CustomerReader port.
type customerGate struct{ customers *customerservices.Service }

var _ subscriptionports.CustomerReader = (*customerGate)(nil)

func (g *customerGate) CanTransact(ctx context.Context, customerID string) (bool, error) {
	customer, err := g.customers.GetCustomer(ctx, customerID)
	if err != nil {
		return false, err
	}
	return customer.Status.CanTransact(), nil
}

// customerSnapshots adapts the customer context onto the payment context's
// CustomerReader port.
type customerSnapshots struct{ customers *customerservices.Service }

var _ paymentports.CustomerReader = (*customerSnapshots)(nil)

func (s *customerSnapshots) GetCustomer(ctx context.Context, customerID string) (paymentports.CustomerSnapshot, error) {
	customer, err := s.customers.GetCustomer(ctx, customerID)
	if err != nil {
		return paymentports.CustomerSnapshot{}, err
	}
	return paymentports.CustomerSnapshot{
		ID:          customer.ID,
		Phone:       customer.Phone,
		Email:       customer.Email,
		Name:        displayName(customer),
		CanTransact: customer.Status.CanTransact(),
	}, nil
}

// displayName is what the provider shows the customer on their handset.
func displayName(c *customerdomain.Customer) string {
	if name, ok := c.Metadata["name"]; ok && name != "" {
		return name
	}
	return c.Email
}

// paymentInitiator adapts the payment context onto the subscription context's
// PaymentInitiator port.
type paymentInitiator struct{ payments *paymentservices.Service }

var _ subscriptionports.PaymentInitiator = (*paymentInitiator)(nil)

func (i *paymentInitiator) CreatePayment(ctx context.Context, req subscriptionports.PaymentRequest) (subscriptionports.PaymentResult, error) {
	payment, err := i.payments.Create(ctx, paymentservices.CreateInput{
		CustomerID:     req.CustomerID,
		SubscriptionID: req.SubscriptionID,
		AmountMinor:    req.AmountMinor,
		Currency:       req.Currency,
		Type:           paymentdomain.Type(req.PaymentType),
		Description:    req.Description,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return subscriptionports.PaymentResult{}, err
	}
	return subscriptionports.PaymentResult{PaymentID: payment.ID, Status: string(payment.Status)}, nil
}

// subscriptionNotifier adapts the subscription context onto the payment
// context's SubscriptionNotifier port.
type subscriptionNotifier struct{ subscriptions *subscriptionservices.Service }

var _ paymentports.SubscriptionNotifier = (*subscriptionNotifier)(nil)

func (n *subscriptionNotifier) PaymentSucceeded(ctx context.Context, subscriptionID, paymentID, paymentType string) error {
	return n.subscriptions.HandlePaymentSucceeded(ctx, subscriptionID, paymentID, paymentType)
}

func (n *subscriptionNotifier) PaymentFailed(ctx context.Context, subscriptionID, paymentID, failureCode string) error {
	return n.subscriptions.HandlePaymentFailed(ctx, subscriptionID, paymentID, failureCode)
}

// outcomeApplier adapts the payment context onto the webhook and
// reconciliation ports.
type outcomeApplier struct{ payments *paymentservices.Service }

// ApplyProviderOutcome applies an outcome reported by a webhook.
func (a *outcomeApplier) ApplyProviderOutcome(ctx context.Context, provider string, event providers.WebhookEvent) error {
	return a.payments.ApplyOutcome(ctx, paymentservices.ApplyOutcomeInput{
		// Prefer our own reference when the provider echoes it: it identifies
		// the payment directly, without a lookup.
		PaymentID:         event.Reference,
		Provider:          provider,
		ProviderReference: event.ProviderReference,
		Status:            event.Status,
		FailureCode:       event.FailureCode,
		FailureMessage:    event.FailureMessage,
		Source:            "webhook",
	})
}

// ApplyReconciledOutcome applies an outcome discovered by reconciliation.
func (a *outcomeApplier) ApplyReconciledOutcome(ctx context.Context, paymentID string, tx providers.Transaction) error {
	return a.payments.ApplyOutcome(ctx, paymentservices.ApplyOutcomeInput{
		PaymentID:         paymentID,
		ProviderReference: tx.ProviderReference,
		Status:            tx.Status,
		FailureCode:       tx.FailureCode,
		FailureMessage:    tx.FailureMessage,
		Source:            "reconciliation",
	})
}
