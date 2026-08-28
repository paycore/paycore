// Package services holds the payment use cases.
package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	"github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/payments/ports"
	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/clock"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/money"
)

// Service implements the payment use cases.
type Service struct {
	repo          ports.Repository
	customers     ports.CustomerReader
	subscriptions ports.SubscriptionNotifier
	registry      *providers.Registry
	idempotency   idempotency.Store
	tx            ports.TxManager
	recorder      ports.EventRecorder
	retry         RetryPolicy
	clock         clock.Clock
	logger        *slog.Logger
	callbackURL   string
}

// Config configures a Service.
type Config struct {
	Repository           ports.Repository
	CustomerReader       ports.CustomerReader
	SubscriptionNotifier ports.SubscriptionNotifier
	Registry             *providers.Registry
	IdempotencyStore     idempotency.Store
	TxManager            ports.TxManager
	EventRecorder        ports.EventRecorder
	RetryPolicy          RetryPolicy
	Clock                clock.Clock
	Logger               *slog.Logger
	// CallbackURL is where providers post webhooks for payments we create.
	CallbackURL string
}

// New builds the payment service.
func New(cfg Config) *Service {
	if cfg.Clock == nil {
		cfg.Clock = clock.System{}
	}
	if len(cfg.RetryPolicy.Backoff) == 0 {
		cfg.RetryPolicy = DefaultRetryPolicy()
	}
	return &Service{
		repo:          cfg.Repository,
		customers:     cfg.CustomerReader,
		subscriptions: cfg.SubscriptionNotifier,
		registry:      cfg.Registry,
		idempotency:   cfg.IdempotencyStore,
		tx:            cfg.TxManager,
		recorder:      cfg.EventRecorder,
		retry:         cfg.RetryPolicy,
		clock:         cfg.Clock,
		logger:        cfg.Logger,
		callbackURL:   cfg.CallbackURL,
	}
}

// SetSubscriptionNotifier injects the subscription context after construction.
//
// The two services reference each other — payments report outcomes,
// subscriptions request payments — so the cycle is broken here rather than by
// merging the contexts.
func (s *Service) SetSubscriptionNotifier(n ports.SubscriptionNotifier) {
	s.subscriptions = n
}

// CreateInput is the input to Create.
type CreateInput struct {
	CustomerID     string
	SubscriptionID string
	AmountMinor    int64
	Currency       string
	Type           domain.Type
	Description    string
	Metadata       map[string]string
	// IdempotencyKey collapses retries onto one payment. Callers that omit it
	// risk charging a customer twice.
	IdempotencyKey string
	// Provider overrides the default routing target.
	Provider string
}

// Create records a payment and asks the provider to collect it.
//
// The payment row is committed before the provider is called, so a provider
// call that times out leaves a record to reconcile against rather than money
// moving with nothing to show for it (DOCUMENTATION section 36).
func (s *Service) Create(ctx context.Context, in CreateInput) (*domain.Payment, error) {
	amount, err := money.New(in.AmountMinor, in.Currency)
	if err != nil {
		return nil, apperr.Invalid("payment_amount_invalid", err.Error())
	}

	// An idempotency key that has already produced a payment returns that
	// payment instead of collecting a second time.
	if in.IdempotencyKey != "" {
		existing, err := s.existingPayment(ctx, in.IdempotencyKey)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return existing, nil
		}
	}

	customer, err := s.customers.GetCustomer(ctx, in.CustomerID)
	if err != nil {
		return nil, err
	}
	if !customer.CanTransact {
		return nil, apperr.Forbidden("customer_cannot_transact", "This customer cannot be charged.")
	}

	provider := s.registry.Default()
	if in.Provider != "" {
		provider, err = s.registry.Get(in.Provider)
		if err != nil {
			return nil, apperr.Invalid("payment_provider_unknown", err.Error())
		}
	}
	if provider == nil {
		return nil, apperr.Internal("payment_provider_unavailable", "No payment provider is configured.", nil)
	}

	now := s.clock.Now()
	payment, err := domain.New(domain.NewParams{
		CustomerID:     in.CustomerID,
		SubscriptionID: in.SubscriptionID,
		Amount:         amount,
		Type:           in.Type,
		Provider:       provider.Name(),
		Description:    in.Description,
		Metadata:       in.Metadata,
	}, now)
	if err != nil {
		return nil, err
	}

	attempt := domain.NewAttempt(payment, 1, now)
	payment.AttemptCount = 1

	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, payment); err != nil {
			return err
		}
		if err := s.repo.AppendAttempt(ctx, attempt); err != nil {
			return err
		}
		if err := s.reserveIdempotency(ctx, in.IdempotencyKey, payment.ID); err != nil {
			return err
		}
		return s.record(ctx, events.PaymentCreated, payment, nil)
	}); err != nil {
		return nil, err
	}

	return s.collect(ctx, provider, payment, attempt, customer)
}

// collect calls the provider and applies the outcome to the payment.
func (s *Service) collect(
	ctx context.Context,
	provider providers.PaymentProvider,
	payment *domain.Payment,
	attempt *domain.Attempt,
	customer ports.CustomerSnapshot,
) (*domain.Payment, error) {
	start := s.clock.Now()

	resp, err := provider.CreateCollection(ctx, providers.CollectionRequest{
		Reference:     payment.ID,
		AmountMinor:   payment.Amount.Amount,
		Currency:      payment.Amount.Currency,
		CustomerPhone: customer.Phone,
		CustomerEmail: customer.Email,
		CustomerName:  customer.Name,
		Description:   payment.Description,
		CallbackURL:   s.callbackURL,
		Metadata:      map[string]string{"payment_id": payment.ID, "customer_id": payment.CustomerID},
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "provider collection failed",
			slog.String("payment_id", payment.ID),
			slog.String("provider", provider.Name()),
			slog.Duration("duration", s.clock.Now().Sub(start)),
			slog.String("error", err.Error()),
		)
		if applyErr := s.applyFailure(ctx, payment, attempt, err); applyErr != nil {
			return nil, applyErr
		}
		return payment, translateProviderError(err, payment.ID)
	}

	// The provider has taken the request; the outcome arrives by webhook or is
	// discovered by reconciliation.
	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		now := s.clock.Now()

		attempt.MarkAccepted(resp.ProviderReference)
		if err := s.repo.UpdateAttempt(ctx, attempt); err != nil {
			return err
		}
		if err := payment.MarkProcessing(resp.ProviderReference, now); err != nil {
			return err
		}
		if err := s.repo.Update(ctx, payment); err != nil {
			return err
		}
		return s.record(ctx, events.PaymentProcessing, payment, nil)
	}); err != nil {
		return nil, err
	}

	// Some providers settle synchronously; apply that immediately rather than
	// waiting for a webhook that may never come.
	if resp.Status == providers.StatusSucceeded {
		if err := s.ApplyOutcome(ctx, ApplyOutcomeInput{
			PaymentID:         payment.ID,
			ProviderReference: resp.ProviderReference,
			Status:            resp.Status,
			Source:            "provider_response",
		}); err != nil {
			return nil, err
		}
		return s.repo.GetByID(ctx, payment.ID)
	}

	return payment, nil
}

// ApplyOutcomeInput describes a provider outcome to apply to a payment.
type ApplyOutcomeInput struct {
	// PaymentID or ProviderReference identifies the payment; at least one is
	// required.
	PaymentID         string
	Provider          string
	ProviderReference string
	Status            providers.Status
	FailureCode       string
	FailureMessage    string
	// Source records where the outcome came from: a webhook, the provider
	// response, or reconciliation.
	Source string
}

// ApplyOutcome applies a provider-reported outcome to a payment.
//
// This is the single path by which a payment reaches a terminal state, whether
// the news arrives by webhook, from the collection response or from
// reconciliation. It is safe to call repeatedly for the same outcome.
func (s *Service) ApplyOutcome(ctx context.Context, in ApplyOutcomeInput) error {
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		payment, err := s.locate(ctx, in)
		if err != nil {
			return err
		}

		// A payment that already settled is not revisited: financial records
		// are never silently overwritten.
		if payment.Status.IsTerminal() {
			s.logger.InfoContext(ctx, "ignoring outcome for a settled payment",
				slog.String("payment_id", payment.ID),
				slog.String("payment_status", string(payment.Status)),
				slog.String("reported_status", string(in.Status)),
				slog.String("source", in.Source),
			)
			return nil
		}

		now := s.clock.Now()
		attempt, err := s.repo.LatestAttempt(ctx, payment.ID)
		if err != nil && !errors.Is(err, errNoAttempt) {
			return err
		}

		switch in.Status {
		case providers.StatusSucceeded:
			if err := payment.MarkSucceeded(in.ProviderReference, now); err != nil {
				return err
			}
			if attempt != nil {
				attempt.MarkSucceeded(in.ProviderReference, now)
			}

		case providers.StatusFailed:
			class := providers.FailureUnknown
			if in.FailureCode != "" {
				class = classifyFor(payment.Provider, in.FailureCode)
			}
			nextRetry := s.retry.NextAttemptAt(class, payment.AttemptCount, now)
			if err := payment.MarkFailed(in.FailureCode, in.FailureMessage, nextRetry, now); err != nil {
				return err
			}
			if attempt != nil {
				attempt.MarkFailed(in.FailureCode, in.FailureMessage, now)
			}

		case providers.StatusCanceled:
			if err := payment.MarkCanceled(in.FailureCode, now); err != nil {
				return err
			}
			if attempt != nil {
				attempt.MarkFailed(in.FailureCode, in.FailureMessage, now)
			}

		case providers.StatusExpired:
			if err := payment.MarkExpired(now); err != nil {
				return err
			}
			if attempt != nil {
				attempt.MarkFailed("EXPIRED", "The customer did not complete the payment.", now)
			}

		case providers.StatusProcessing, providers.StatusPending:
			if err := payment.MarkProcessing(in.ProviderReference, now); err != nil {
				return err
			}

		case providers.StatusUnknown:
			// The provider could not tell us. Leave the payment in flight for
			// reconciliation rather than guessing (section 40, rule 6).
			s.logger.WarnContext(ctx, "provider reported an unknown status",
				slog.String("payment_id", payment.ID),
				slog.String("source", in.Source),
			)
			return nil
		}

		if err := s.repo.Update(ctx, payment); err != nil {
			return err
		}
		if attempt != nil {
			if err := s.repo.UpdateAttempt(ctx, attempt); err != nil {
				return err
			}
		}

		if err := s.recordOutcome(ctx, payment, in); err != nil {
			return err
		}
		return s.notifySubscription(ctx, payment)
	})
}

// RetryPayment starts a new attempt on a failed payment.
func (s *Service) RetryPayment(ctx context.Context, paymentID string) error {
	payment, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if payment.Status != domain.StatusFailed {
		return apperr.Conflict("payment_not_retryable", "Only a failed payment can be retried.")
	}
	if payment.AttemptCount >= s.retry.MaxAttempts() {
		return apperr.Conflict("payment_retries_exhausted", "This payment has used all of its attempts.")
	}

	provider, err := s.registry.Get(payment.Provider)
	if err != nil {
		return apperr.Internal("payment_provider_unavailable", "The provider for this payment is not configured.", err)
	}

	customer, err := s.customers.GetCustomer(ctx, payment.CustomerID)
	if err != nil {
		return err
	}
	if !customer.CanTransact {
		return apperr.Forbidden("customer_cannot_transact", "This customer cannot be charged.")
	}

	now := s.clock.Now()
	attempt := domain.NewAttempt(payment, payment.AttemptCount+1, now)

	// A retry is a fresh payment record: the failed one stays exactly as it
	// was, so the history of what was tried remains readable.
	retryPayment, err := domain.New(domain.NewParams{
		CustomerID:     payment.CustomerID,
		SubscriptionID: payment.SubscriptionID,
		Amount:         payment.Amount,
		Type:           payment.Type,
		Provider:       payment.Provider,
		Description:    payment.Description,
		Metadata:       payment.Metadata,
	}, now)
	if err != nil {
		return err
	}
	retryPayment.AttemptCount = payment.AttemptCount + 1
	attempt.PaymentID = retryPayment.ID

	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, retryPayment); err != nil {
			return err
		}
		if err := s.repo.AppendAttempt(ctx, attempt); err != nil {
			return err
		}
		// The original is no longer scheduled: its successor carries the work.
		payment.NextRetryAt = nil
		payment.UpdatedAt = now
		if err := s.repo.Update(ctx, payment); err != nil {
			return err
		}
		return s.record(ctx, events.PaymentCreated, retryPayment, map[string]any{"retry_of": payment.ID})
	}); err != nil {
		return err
	}

	_, err = s.collect(ctx, provider, retryPayment, attempt, customer)
	return err
}

// Get returns a payment by id.
func (s *Service) Get(ctx context.Context, id string) (*domain.Payment, error) {
	return s.repo.GetByID(ctx, id)
}

// ListAttempts returns every attempt made on a payment.
func (s *Service) ListAttempts(ctx context.Context, paymentID string) ([]*domain.Attempt, error) {
	return s.repo.ListAttempts(ctx, paymentID)
}

// ListByCustomer returns a customer's payments.
func (s *Service) ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]*domain.Payment, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListByCustomer(ctx, customerID, limit, offset)
}

// StuckInFlight returns payments the provider has not resolved, for the
// reconciliation worker.
func (s *Service) StuckInFlight(ctx context.Context, minAge time.Duration, limit int) ([]*domain.Payment, error) {
	return s.repo.StuckInFlight(ctx, s.clock.Now().Add(-minAge), limit)
}

// DueForRetry returns failed payments whose retry time has arrived.
func (s *Service) DueForRetry(ctx context.Context, limit int) ([]*domain.Payment, error) {
	return s.repo.DueForRetry(ctx, s.clock.Now(), limit)
}

// Provider returns the adapter that owns a payment, for reconciliation.
func (s *Service) Provider(name string) (providers.PaymentProvider, error) {
	return s.registry.Get(name)
}

func (s *Service) locate(ctx context.Context, in ApplyOutcomeInput) (*domain.Payment, error) {
	if in.PaymentID != "" {
		return s.repo.GetForUpdate(ctx, in.PaymentID)
	}
	if in.ProviderReference == "" {
		return nil, apperr.Invalid("payment_reference_required",
			"Either a payment id or a provider reference is required.")
	}

	payment, err := s.repo.GetByProviderReference(ctx, in.Provider, in.ProviderReference)
	if err != nil {
		return nil, err
	}
	return s.repo.GetForUpdate(ctx, payment.ID)
}

// applyFailure records a provider call that never got off the ground.
func (s *Service) applyFailure(ctx context.Context, payment *domain.Payment, attempt *domain.Attempt, cause error) error {
	var provErr *providers.Error
	code, message, class := "provider_error", cause.Error(), providers.FailureUnknown
	if errors.As(cause, &provErr) {
		code, message, class = provErr.Code, provErr.Message, provErr.Class
	}

	return s.tx.InTx(ctx, func(ctx context.Context) error {
		now := s.clock.Now()
		nextRetry := s.retry.NextAttemptAt(class, payment.AttemptCount, now)

		if err := payment.MarkFailed(code, message, nextRetry, now); err != nil {
			return err
		}
		if err := s.repo.Update(ctx, payment); err != nil {
			return err
		}
		if attempt != nil {
			attempt.MarkFailed(code, message, now)
			if err := s.repo.UpdateAttempt(ctx, attempt); err != nil {
				return err
			}
		}
		if err := s.record(ctx, events.PaymentFailed, payment, map[string]any{
			"failure_code":    code,
			"failure_message": message,
			"failure_class":   string(class),
		}); err != nil {
			return err
		}
		return s.notifySubscription(ctx, payment)
	})
}

// notifySubscription tells the subscription context what happened, if the
// payment belongs to one.
func (s *Service) notifySubscription(ctx context.Context, payment *domain.Payment) error {
	if payment.SubscriptionID == "" || s.subscriptions == nil {
		return nil
	}

	switch payment.Status {
	case domain.StatusSucceeded:
		return s.subscriptions.PaymentSucceeded(ctx, payment.SubscriptionID, payment.ID, string(payment.Type))
	case domain.StatusFailed, domain.StatusCanceled, domain.StatusExpired:
		return s.subscriptions.PaymentFailed(ctx, payment.SubscriptionID, payment.ID, payment.FailureCode)
	default:
		return nil
	}
}

func (s *Service) recordOutcome(ctx context.Context, payment *domain.Payment, in ApplyOutcomeInput) error {
	var eventType events.Type
	switch payment.Status {
	case domain.StatusSucceeded:
		eventType = events.PaymentSucceeded
	case domain.StatusFailed:
		eventType = events.PaymentFailed
	case domain.StatusCanceled, domain.StatusExpired:
		eventType = events.PaymentCanceled
	case domain.StatusProcessing:
		eventType = events.PaymentProcessing
	default:
		return nil
	}

	return s.record(ctx, eventType, payment, map[string]any{
		"source":          in.Source,
		"failure_code":    payment.FailureCode,
		"failure_message": payment.FailureMessage,
	})
}

func (s *Service) record(ctx context.Context, eventType events.Type, payment *domain.Payment, extra map[string]any) error {
	data := map[string]any{
		"payment_id":   payment.ID,
		"customer_id":  payment.CustomerID,
		"amount":       payment.Amount.Amount,
		"currency":     payment.Amount.Currency,
		"status":       string(payment.Status),
		"payment_type": string(payment.Type),
		"provider":     payment.Provider,
	}
	if payment.SubscriptionID != "" {
		data["subscription_id"] = payment.SubscriptionID
	}
	if payment.ProviderReference != "" {
		data["provider_reference"] = payment.ProviderReference
	}
	for k, v := range extra {
		if v != "" && v != nil {
			data[k] = v
		}
	}

	envelope, err := events.New(ctx, eventType, events.AggregatePayment, payment.ID, data)
	if err != nil {
		return err
	}
	return s.recorder.Record(ctx, envelope)
}

// existingPayment returns the payment a previous request with this idempotency
// key already created, if any.
func (s *Service) existingPayment(ctx context.Context, key string) (*domain.Payment, error) {
	if s.idempotency == nil {
		return nil, nil
	}

	record, err := s.idempotency.Get(ctx, idempotency.ScopePaymentCollect, key)
	if err != nil || record == nil {
		return nil, err
	}
	if record.State != idempotency.StateCompleted || len(record.ResponseBody) == 0 {
		return nil, apperr.Conflict("payment_in_progress",
			"A payment with this idempotency key is already being created.")
	}
	return s.repo.GetByID(ctx, string(record.ResponseBody))
}

// reserveIdempotency records which payment a key produced, so a retry returns
// the same one.
func (s *Service) reserveIdempotency(ctx context.Context, key, paymentID string) error {
	if s.idempotency == nil || key == "" {
		return nil
	}
	if _, err := s.idempotency.Begin(ctx, idempotency.ScopePaymentCollect, key,
		idempotency.HashRequest([]byte(key)), idempotency.DefaultTTL); err != nil {
		if errors.Is(err, idempotency.ErrInProgress) || errors.Is(err, idempotency.ErrKeyReused) {
			return apperr.Conflict("payment_duplicate",
				"A payment with this idempotency key already exists.")
		}
		return err
	}
	return s.idempotency.Complete(ctx, idempotency.ScopePaymentCollect, key, 0, []byte(paymentID))
}

// translateProviderError turns a provider failure into the platform's error
// vocabulary, so the caller gets a status code that says what to do next
// rather than a blanket 500.
//
// The payment id travels with it: the payment record exists and is retryable,
// and the caller needs to be able to follow it.
func translateProviderError(err error, paymentID string) error {
	var provErr *providers.Error
	if !errors.As(err, &provErr) {
		return apperr.Internal("payment_failed", "The payment could not be created.", err)
	}

	details := map[string]any{
		"payment_id":   paymentID,
		"provider":     provErr.Provider,
		"failure_code": provErr.Code,
	}

	switch provErr.Class {
	case providers.FailurePermanent:
		// The provider rejected the request itself; retrying it unchanged
		// cannot help, so this is the caller's problem to fix.
		return apperr.Invalid("payment_rejected",
			"The payment provider rejected this payment.").WithDetails(details)
	default:
		// Transient or unclassified: the payment is scheduled for retry and
		// the caller may safely retry with the same idempotency key.
		return apperr.Unavailable("payment_provider_unavailable",
			"The payment provider is currently unavailable; the payment will be retried.",
			err).WithDetails(details)
	}
}

// errNoAttempt is returned by repositories when a payment has no attempt rows.
var errNoAttempt = errors.New("payments: no attempt recorded")

// ErrNoAttempt lets adapters signal "this payment has no attempts yet".
func ErrNoAttempt() error { return errNoAttempt }
