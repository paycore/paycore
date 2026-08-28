//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	billingservices "github.com/paycore/paycore/apps/backend-go/internal/billing/services"
	customerservices "github.com/paycore/paycore/apps/backend-go/internal/customers/services"
	paymentdomain "github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
	paymentports "github.com/paycore/paycore/apps/backend-go/internal/payments/ports"
	paymentservices "github.com/paycore/paycore/apps/backend-go/internal/payments/services"
	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	subscriptionports "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/ports"
	subscriptionservices "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/services"
)

// fakeProvider stands in for Lipila. It records the collections it was asked
// for and lets a test drive the outcome, which is how the webhook and
// reconciliation paths are exercised deterministically.
type fakeProvider struct {
	mu sync.Mutex
	// collections maps our payment id to the provider reference issued.
	collections map[string]string
	// status is what GetTransaction reports, keyed by provider reference.
	status map[string]providers.Status
	// failNext makes the next CreateCollection fail with this error.
	failNext error
	// acceptStatus is what CreateCollection reports; PROCESSING by default,
	// so the outcome arrives by webhook.
	acceptStatus providers.Status
}

func newFakeProvider() *fakeProvider {
	return &fakeProvider{
		collections:  map[string]string{},
		status:       map[string]providers.Status{},
		acceptStatus: providers.StatusProcessing,
	}
}

var _ providers.PaymentProvider = (*fakeProvider)(nil)

func (p *fakeProvider) Name() string { return "fake" }

func (p *fakeProvider) CreateCollection(_ context.Context, req providers.CollectionRequest) (providers.CollectionResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.failNext != nil {
		err := p.failNext
		p.failNext = nil
		return providers.CollectionResponse{}, err
	}

	reference := "fake_tx_" + req.Reference
	p.collections[req.Reference] = reference
	p.status[reference] = p.acceptStatus

	return providers.CollectionResponse{ProviderReference: reference, Status: p.acceptStatus}, nil
}

func (p *fakeProvider) GetTransaction(_ context.Context, reference string) (providers.Transaction, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	status, ok := p.status[reference]
	if !ok {
		status = providers.StatusUnknown
	}
	return providers.Transaction{ProviderReference: reference, Status: status}, nil
}

// VerifyWebhook accepts the fixed test signature and nothing else, so a test
// cannot accidentally pass an unverified payload.
func (p *fakeProvider) VerifyWebhook(_ context.Context, _ []byte, signature string) error {
	if signature != "test-signature" {
		return providers.NewError(p.Name(), "webhook_signature_invalid",
			"bad signature", providers.FailurePermanent, 0, nil)
	}
	return nil
}

func (p *fakeProvider) ParseWebhook(_ context.Context, payload []byte) (providers.WebhookEvent, error) {
	var body struct {
		EventID     string `json:"event_id"`
		Reference   string `json:"reference"`
		Transaction string `json:"transaction_id"`
		Status      string `json:"status"`
		FailureCode string `json:"failure_code"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return providers.WebhookEvent{}, err
	}

	status := providers.Status(body.Status)
	p.mu.Lock()
	p.status[body.Transaction] = status
	p.mu.Unlock()

	return providers.WebhookEvent{
		ProviderEventID:   body.EventID,
		EventType:         "payment." + body.Status,
		ProviderReference: body.Transaction,
		Reference:         body.Reference,
		Status:            status,
		FailureCode:       body.FailureCode,
		OccurredAt:        time.Now().UTC(),
		Raw:               payload,
	}, nil
}

// FailNext makes the next CreateCollection fail with err.
func (p *fakeProvider) FailNext(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failNext = err
}

// SetOutcome makes the provider report status for a payment's transaction.
func (p *fakeProvider) SetOutcome(paymentID string, status providers.Status) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if reference, ok := p.collections[paymentID]; ok {
		p.status[reference] = status
	}
}

// Reference returns the provider reference issued for a payment.
func (p *fakeProvider) Reference(paymentID string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.collections[paymentID]
}

// ---------------------------------------------------------------------------
// Cross-context adapters, mirroring the production wiring in internal/app.
// ---------------------------------------------------------------------------

type planReader struct{ plans *billingservices.PlanService }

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

func (r *planReader) PeriodEnd(ctx context.Context, planID string, from time.Time) (time.Time, error) {
	plan, err := r.plans.GetPlan(ctx, planID)
	if err != nil {
		return time.Time{}, err
	}
	return plan.PeriodEnd(from), nil
}

type customerGate struct{ customers *customerservices.Service }

func (g *customerGate) CanTransact(ctx context.Context, customerID string) (bool, error) {
	customer, err := g.customers.GetCustomer(ctx, customerID)
	if err != nil {
		return false, err
	}
	return customer.Status.CanTransact(), nil
}

type customerReader struct{ customers *customerservices.Service }

func (r *customerReader) GetCustomer(ctx context.Context, customerID string) (paymentports.CustomerSnapshot, error) {
	customer, err := r.customers.GetCustomer(ctx, customerID)
	if err != nil {
		return paymentports.CustomerSnapshot{}, err
	}
	return paymentports.CustomerSnapshot{
		ID:          customer.ID,
		Phone:       customer.Phone,
		Email:       customer.Email,
		CanTransact: customer.Status.CanTransact(),
	}, nil
}

type paymentInitiator struct{ payments *paymentservices.Service }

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

type subscriptionNotifier struct{ subscriptions *subscriptionservices.Service }

func (n *subscriptionNotifier) PaymentSucceeded(ctx context.Context, subscriptionID, paymentID, paymentType string) error {
	return n.subscriptions.HandlePaymentSucceeded(ctx, subscriptionID, paymentID, paymentType)
}

func (n *subscriptionNotifier) PaymentFailed(ctx context.Context, subscriptionID, paymentID, failureCode string) error {
	return n.subscriptions.HandlePaymentFailed(ctx, subscriptionID, paymentID, failureCode)
}

type outcomeApplier struct{ payments *paymentservices.Service }

func (a *outcomeApplier) ApplyProviderOutcome(ctx context.Context, provider string, event providers.WebhookEvent) error {
	return a.payments.ApplyOutcome(ctx, paymentservices.ApplyOutcomeInput{
		PaymentID:         event.Reference,
		Provider:          provider,
		ProviderReference: event.ProviderReference,
		Status:            event.Status,
		FailureCode:       event.FailureCode,
		Source:            "webhook",
	})
}
