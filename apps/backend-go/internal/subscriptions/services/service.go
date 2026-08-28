// Package services holds the subscription use cases.
//
// The rule these services encode: the payment provider decides what happened
// to a payment, and the subscription decides what that means for the customer's
// agreement (DOCUMENTATION section 7).
package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/clock"
	"github.com/paycore/paycore/apps/backend-go/internal/subscriptions/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/subscriptions/ports"
)

// Service implements the subscription use cases.
type Service struct {
	repo        ports.Repository
	plans       ports.PlanReader
	payments    ports.PaymentInitiator
	customers   ports.CustomerReader
	tx          ports.TxManager
	recorder    ports.EventRecorder
	idempotency idempotency.Store
	clock       clock.Clock
	logger      *slog.Logger

	gracePeriod time.Duration
}

// Config configures a Service.
type Config struct {
	Repository       ports.Repository
	PlanReader       ports.PlanReader
	PaymentInitiator ports.PaymentInitiator
	CustomerReader   ports.CustomerReader
	TxManager        ports.TxManager
	EventRecorder    ports.EventRecorder
	IdempotencyStore idempotency.Store
	Clock            clock.Clock
	Logger           *slog.Logger
	// GracePeriod is how long a PAST_DUE subscription stays entitled while
	// retries run.
	GracePeriod time.Duration
}

// New builds the subscription service.
func New(cfg Config) *Service {
	if cfg.Clock == nil {
		cfg.Clock = clock.System{}
	}
	if cfg.GracePeriod <= 0 {
		cfg.GracePeriod = 72 * time.Hour
	}
	return &Service{
		repo:        cfg.Repository,
		plans:       cfg.PlanReader,
		payments:    cfg.PaymentInitiator,
		customers:   cfg.CustomerReader,
		tx:          cfg.TxManager,
		recorder:    cfg.EventRecorder,
		idempotency: cfg.IdempotencyStore,
		clock:       cfg.Clock,
		logger:      cfg.Logger,
		gracePeriod: cfg.GracePeriod,
	}
}

// CreateInput is the input to Create.
type CreateInput struct {
	CustomerID string
	PlanID     string
	Metadata   map[string]string
	// IdempotencyKey is forwarded to the initial payment.
	IdempotencyKey string
}

// CreateResult is what Create returns.
type CreateResult struct {
	Subscription *domain.Subscription
	// PaymentID is the initial payment, empty when the subscription starts
	// with a trial and nothing is charged yet.
	PaymentID string
}

// Create registers a subscription and starts its first payment.
//
// The subscription is persisted before the payment is initiated: if the
// provider call fails, the record still exists in INCOMPLETE and the payment
// can be retried, rather than the customer having been charged for a
// subscription that was never written down.
func (s *Service) Create(ctx context.Context, in CreateInput) (*CreateResult, error) {
	// A client retrying after a provider outage must get the subscription it
	// already created, not a second one. The HTTP middleware cannot do this on
	// its own: it releases the key on a failed response so the caller can
	// retry at all.
	if existing, err := s.existingSubscription(ctx, in.IdempotencyKey); err != nil {
		return nil, err
	} else if existing != nil {
		return &CreateResult{Subscription: existing}, nil
	}

	plan, err := s.plans.GetPlan(ctx, in.PlanID)
	if err != nil {
		return nil, err
	}
	if !plan.Active {
		return nil, apperr.Invalid("plan_inactive", "That plan is not available for new subscriptions.")
	}

	canTransact, err := s.customers.CanTransact(ctx, in.CustomerID)
	if err != nil {
		return nil, err
	}
	if !canTransact {
		return nil, apperr.Forbidden("customer_cannot_transact", "This customer cannot start a subscription.")
	}

	now := s.clock.Now()
	params := domain.NewParams{CustomerID: in.CustomerID, PlanID: in.PlanID, Metadata: in.Metadata}
	if plan.Recurring && plan.TrialDays > 0 {
		trialEnd := now.AddDate(0, 0, plan.TrialDays)
		params.TrialEnd = &trialEnd
	}

	subscription, err := domain.New(params, now)
	if err != nil {
		return nil, err
	}

	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, subscription); err != nil {
			return err
		}
		if err := s.repo.AppendEvent(ctx, subscription.ID, domain.Transition{
			From: "", To: subscription.Status, Reason: "created", At: now,
		}); err != nil {
			return err
		}
		if err := s.reserveIdempotency(ctx, in.IdempotencyKey, subscription.ID); err != nil {
			return err
		}
		return s.record(ctx, events.SubscriptionCreated, subscription, nil)
	})
	if err != nil {
		return nil, err
	}

	result := &CreateResult{Subscription: subscription}

	// A trialing subscription is not charged now; the renewal job collects
	// when the trial ends.
	if subscription.Status == domain.StatusTrialing {
		s.logger.InfoContext(ctx, "subscription created in trial",
			slog.String("subscription_id", subscription.ID),
			slog.String("plan_id", plan.ID),
		)
		return result, nil
	}

	idempotencyKey := in.IdempotencyKey
	if idempotencyKey == "" {
		// Derived from the subscription, so a retried create cannot produce a
		// second initial charge.
		idempotencyKey = "sub-initial:" + subscription.ID
	}

	// A package bought once is charged as a one-off; only a recurring plan has
	// a first instalment.
	paymentType := "INITIAL_SUBSCRIPTION"
	description := "Subscription " + subscription.ID
	if !plan.Recurring {
		paymentType = "ONE_TIME"
		description = "Purchase " + subscription.ID
	}

	payment, err := s.payments.CreatePayment(ctx, ports.PaymentRequest{
		CustomerID:     subscription.CustomerID,
		SubscriptionID: subscription.ID,
		AmountMinor:    plan.AmountMinor,
		Currency:       plan.Currency,
		PaymentType:    paymentType,
		IdempotencyKey: idempotencyKey,
		Description:    description,
	})
	if err != nil {
		// The subscription stays INCOMPLETE and is retryable; surfacing the
		// error lets the caller decide whether to retry now.
		s.logger.ErrorContext(ctx, "initial payment could not be created",
			slog.String("subscription_id", subscription.ID),
			slog.String("error", err.Error()),
		)
		return result, err
	}

	result.PaymentID = payment.PaymentID
	return result, nil
}

// Get returns a subscription by id.
func (s *Service) Get(ctx context.Context, id string) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

// ListByCustomer returns a customer's subscriptions.
func (s *Service) ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]*domain.Subscription, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.ListByCustomer(ctx, customerID, limit, offset)
}

// Cancel ends a subscription, immediately or at the end of the period.
func (s *Service) Cancel(ctx context.Context, id string, atPeriodEnd bool, reason string) (*domain.Subscription, error) {
	if reason == "" {
		reason = "requested_by_customer"
	}
	return s.mutate(ctx, id, func(sub *domain.Subscription, now time.Time) (domain.Transition, events.Type, error) {
		transition, err := sub.Cancel(atPeriodEnd, now, reason)
		return transition, events.SubscriptionCanceled, err
	})
}

// Reactivate clears a scheduled cancellation.
func (s *Service) Reactivate(ctx context.Context, id string) (*domain.Subscription, error) {
	return s.mutate(ctx, id, func(sub *domain.Subscription, now time.Time) (domain.Transition, events.Type, error) {
		transition, err := sub.Reactivate(now)
		return transition, events.SubscriptionActivated, err
	})
}

// ChangePlan moves a subscription onto a different plan from the next period.
func (s *Service) ChangePlan(ctx context.Context, id, planID string) (*domain.Subscription, error) {
	plan, err := s.plans.GetPlan(ctx, planID)
	if err != nil {
		return nil, err
	}
	if !plan.Active {
		return nil, apperr.Invalid("plan_inactive", "That plan is not available.")
	}

	return s.mutate(ctx, id, func(sub *domain.Subscription, now time.Time) (domain.Transition, events.Type, error) {
		transition, err := sub.ChangePlan(planID, now)
		return transition, events.SubscriptionPlanChanged, err
	})
}

// HandlePaymentSucceeded applies a confirmed payment to the subscription.
//
// It is safe to call more than once for the same payment: a webhook, the API
// response and reconciliation may all report the same success.
func (s *Service) HandlePaymentSucceeded(ctx context.Context, subscriptionID, paymentID, paymentType string) error {
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		sub, err := s.repo.GetForUpdate(ctx, subscriptionID)
		if err != nil {
			return err
		}

		now := s.clock.Now()

		plan, err := s.plans.GetPlan(ctx, sub.PlanID)
		if err != nil {
			return err
		}

		var transition domain.Transition
		var eventType events.Type

		switch {
		case !plan.Recurring:
			// A package: entitlement is granted outright and nothing is ever
			// due again.
			transition, err = sub.ActivateOneTime(now)
			eventType = events.SubscriptionActivated

		default:
			periodStart := now
			if sub.CurrentPeriodEnd != nil && paymentType == "RENEWAL" {
				periodStart = *sub.CurrentPeriodEnd
			}

			periodEnd, periodErr := s.plans.PeriodEnd(ctx, sub.PlanID, periodStart)
			if periodErr != nil {
				return periodErr
			}

			if paymentType == "RENEWAL" && sub.Status != domain.StatusIncomplete {
				transition, err = sub.Renew(periodEnd, now)
				eventType = events.SubscriptionRenewed
			} else {
				transition, err = sub.Activate(periodStart, periodEnd, now)
				eventType = events.SubscriptionActivated
			}
		}
		if err != nil {
			return err
		}

		if err := s.repo.Update(ctx, sub); err != nil {
			return err
		}
		if err := s.repo.AppendEvent(ctx, sub.ID, transition); err != nil {
			return err
		}
		return s.record(ctx, eventType, sub, map[string]any{"payment_id": paymentID})
	})
}

// HandlePaymentFailed moves a subscription into PAST_DUE and opens its grace
// period.
func (s *Service) HandlePaymentFailed(ctx context.Context, subscriptionID, paymentID, failureCode string) error {
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		sub, err := s.repo.GetForUpdate(ctx, subscriptionID)
		if err != nil {
			return err
		}

		now := s.clock.Now()

		// A subscription that was never active does not become PAST_DUE:
		// PAST_DUE means an established agreement whose renewal failed, and it
		// carries entitlements with it. A failed first payment leaves the
		// subscription INCOMPLETE so the payment can be retried without the
		// customer ever having been entitled to anything.
		if sub.Status == domain.StatusIncomplete {
			if err := s.repo.AppendEvent(ctx, sub.ID, domain.Transition{
				From: sub.Status, To: sub.Status, Reason: "initial_payment_failed", At: now,
			}); err != nil {
				return err
			}
			return s.record(ctx, events.SubscriptionPaymentFailed, sub, map[string]any{
				"payment_id":   paymentID,
				"failure_code": failureCode,
			})
		}

		transition, err := sub.MarkPastDue(now.Add(s.gracePeriod), now, "payment_failed")
		if err != nil {
			return err
		}

		if err := s.repo.Update(ctx, sub); err != nil {
			return err
		}
		if err := s.repo.AppendEvent(ctx, sub.ID, transition); err != nil {
			return err
		}
		if err := s.record(ctx, events.SubscriptionPaymentFailed, sub, map[string]any{
			"payment_id":   paymentID,
			"failure_code": failureCode,
		}); err != nil {
			return err
		}
		return s.record(ctx, events.SubscriptionPastDue, sub, map[string]any{"payment_id": paymentID})
	})
}

// DueForRenewal returns subscriptions the renewal worker should process.
func (s *Service) DueForRenewal(ctx context.Context, limit int) ([]*domain.Subscription, error) {
	return s.repo.DueForRenewal(ctx, s.clock.Now(), limit)
}

// GraceExpired returns PAST_DUE subscriptions whose grace period ran out.
func (s *Service) GraceExpired(ctx context.Context, limit int) ([]*domain.Subscription, error) {
	return s.repo.GraceExpired(ctx, s.clock.Now(), limit)
}

// ProcessRenewal creates the renewal payment for a due subscription.
//
// The caller holds a distributed lock on the subscription, but that lock is an
// optimisation only: the derived idempotency key is what actually guarantees
// one charge per period (DOCUMENTATION section 18).
func (s *Service) ProcessRenewal(ctx context.Context, subscriptionID string) error {
	sub, err := s.repo.GetByID(ctx, subscriptionID)
	if err != nil {
		return err
	}
	if !sub.IsDueForRenewal(s.clock.Now()) {
		s.logger.DebugContext(ctx, "subscription is no longer due for renewal",
			slog.String("subscription_id", sub.ID))
		return nil
	}

	plan, err := s.plans.GetPlan(ctx, sub.PlanID)
	if err != nil {
		return err
	}

	canTransact, err := s.customers.CanTransact(ctx, sub.CustomerID)
	if err != nil {
		return err
	}
	if !canTransact {
		return apperr.Forbidden("customer_cannot_transact", "This customer cannot be charged.")
	}

	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		return s.record(ctx, events.SubscriptionRenewalDue, sub, map[string]any{"plan_id": plan.ID})
	}); err != nil {
		return err
	}

	// The key is derived from the period being paid for, so a renewal retried
	// by another worker or a later job collapses onto the same payment.
	periodKey := "unknown"
	if sub.CurrentPeriodEnd != nil {
		periodKey = sub.CurrentPeriodEnd.UTC().Format(time.RFC3339)
	}

	_, err = s.payments.CreatePayment(ctx, ports.PaymentRequest{
		CustomerID:     sub.CustomerID,
		SubscriptionID: sub.ID,
		AmountMinor:    plan.AmountMinor,
		Currency:       plan.Currency,
		PaymentType:    "RENEWAL",
		IdempotencyKey: fmt.Sprintf("sub-renewal:%s:%s", sub.ID, periodKey),
		Description:    "Renewal of subscription " + sub.ID,
	})
	return err
}

// ExpireGrace ends a subscription whose grace period ran out.
func (s *Service) ExpireGrace(ctx context.Context, subscriptionID string) error {
	_, err := s.mutate(ctx, subscriptionID, func(sub *domain.Subscription, now time.Time) (domain.Transition, events.Type, error) {
		if !sub.GraceExpired(now) {
			return domain.Transition{}, "", apperr.Conflict("subscription_grace_not_expired",
				"This subscription is still inside its grace period.")
		}
		transition, err := sub.Expire(now)
		return transition, events.SubscriptionExpired, err
	})
	return err
}

// existingSubscription returns the subscription a previous request with this
// idempotency key already created, if any.
func (s *Service) existingSubscription(ctx context.Context, key string) (*domain.Subscription, error) {
	if s.idempotency == nil || key == "" {
		return nil, nil
	}

	record, err := s.idempotency.Get(ctx, idempotency.ScopeSubscriptionProvision, key)
	if err != nil || record == nil {
		return nil, err
	}
	if record.State != idempotency.StateCompleted || len(record.ResponseBody) == 0 {
		return nil, apperr.Conflict("subscription_in_progress",
			"A subscription with this idempotency key is already being created.")
	}
	return s.repo.GetByID(ctx, string(record.ResponseBody))
}

// reserveIdempotency records which subscription a key produced.
func (s *Service) reserveIdempotency(ctx context.Context, key, subscriptionID string) error {
	if s.idempotency == nil || key == "" {
		return nil
	}

	if _, err := s.idempotency.Begin(ctx, idempotency.ScopeSubscriptionProvision, key,
		idempotency.HashRequest([]byte(key)), idempotency.DefaultTTL); err != nil {
		if errors.Is(err, idempotency.ErrInProgress) || errors.Is(err, idempotency.ErrKeyReused) {
			return apperr.Conflict("subscription_duplicate",
				"A subscription with this idempotency key already exists.")
		}
		return err
	}
	return s.idempotency.Complete(ctx, idempotency.ScopeSubscriptionProvision, key, 0, []byte(subscriptionID))
}

// mutate applies a domain transition inside a transaction, persisting the
// subscription, its audit row and the resulting domain event together.
func (s *Service) mutate(
	ctx context.Context,
	id string,
	apply func(sub *domain.Subscription, now time.Time) (domain.Transition, events.Type, error),
) (*domain.Subscription, error) {
	var updated *domain.Subscription

	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		sub, err := s.repo.GetForUpdate(ctx, id)
		if err != nil {
			return err
		}

		transition, eventType, err := apply(sub, s.clock.Now())
		if err != nil {
			return err
		}
		if err := s.repo.Update(ctx, sub); err != nil {
			return err
		}
		if err := s.repo.AppendEvent(ctx, sub.ID, transition); err != nil {
			return err
		}
		updated = sub
		return s.record(ctx, eventType, sub, nil)
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *Service) record(ctx context.Context, eventType events.Type, sub *domain.Subscription, extra map[string]any) error {
	data := map[string]any{
		"subscription_id": sub.ID,
		"customer_id":     sub.CustomerID,
		"plan_id":         sub.PlanID,
		"status":          string(sub.Status),
	}
	if sub.CurrentPeriodStart != nil {
		data["current_period_start"] = sub.CurrentPeriodStart.Format(time.RFC3339)
	}
	if sub.CurrentPeriodEnd != nil {
		data["current_period_end"] = sub.CurrentPeriodEnd.Format(time.RFC3339)
	}
	for k, v := range extra {
		data[k] = v
	}

	envelope, err := events.New(ctx, eventType, events.AggregateSubscription, sub.ID, data)
	if err != nil {
		return err
	}
	return s.recorder.Record(ctx, envelope)
}
