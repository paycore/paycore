// Package providers defines the payment-provider port.
//
// The business domain depends on PaymentProvider, never on a concrete provider
// (DOCUMENTATION section 34). Provider-specific types, error codes and payload
// shapes stay inside the adapter: nothing outside internal/providers/lipila
// may mention Lipila.
package providers

import (
	"context"
	"errors"
	"time"
)

// Status is the provider-neutral state of a transaction.
type Status string

const (
	StatusPending    Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusSucceeded  Status = "SUCCEEDED"
	StatusFailed     Status = "FAILED"
	StatusCanceled   Status = "CANCELED"
	StatusExpired    Status = "EXPIRED"
	// StatusUnknown means the provider could not tell us. It is never treated
	// as a failure: reconciliation asks again later (DOCUMENTATION section 21).
	StatusUnknown Status = "UNKNOWN"
)

// IsTerminal reports whether the status can still change.
func (s Status) IsTerminal() bool {
	switch s {
	case StatusSucceeded, StatusFailed, StatusCanceled, StatusExpired:
		return true
	default:
		return false
	}
}

// FailureClass drives the retry policy (DOCUMENTATION section 19).
type FailureClass string

const (
	// FailureTransient is worth retrying: timeouts, provider outages, network
	// failures.
	FailureTransient FailureClass = "TRANSIENT"
	// FailurePermanent will never succeed on retry: invalid customer details,
	// unsupported operations, rejected requests.
	FailurePermanent FailureClass = "PERMANENT"
	// FailureUnknown is retried a bounded number of times.
	FailureUnknown FailureClass = "UNKNOWN"
)

// ErrUnsupported is returned by providers that do not implement an operation.
var ErrUnsupported = errors.New("providers: operation not supported by this provider")

// Error is a provider failure classified for the retry policy.
type Error struct {
	// Provider is the adapter that produced the error, e.g. "lipila".
	Provider string
	// Code is the provider's own error code, preserved verbatim for support.
	Code    string
	Message string
	Class   FailureClass
	// HTTPStatus is the transport status, when there was one.
	HTTPStatus int
	err        error
}

func (e *Error) Error() string {
	return e.Provider + ": " + e.Code + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.err }

// Retryable reports whether the operation should be retried.
func (e *Error) Retryable() bool { return e.Class != FailurePermanent }

// NewError builds a classified provider error.
func NewError(provider, code, message string, class FailureClass, httpStatus int, cause error) *Error {
	return &Error{
		Provider:   provider,
		Code:       code,
		Message:    message,
		Class:      class,
		HTTPStatus: httpStatus,
		err:        cause,
	}
}

// CollectionRequest asks a provider to collect money from a customer.
type CollectionRequest struct {
	// Reference is our own payment identifier, passed to the provider so its
	// records and ours can be reconciled.
	Reference string
	// AmountMinor is an integer amount in minor units. Never a float.
	AmountMinor int64
	Currency    string
	// CustomerPhone is the mobile-money account to collect from.
	CustomerPhone string
	CustomerEmail string
	CustomerName  string
	Description   string
	// CallbackURL is where the provider posts the webhook for this collection.
	CallbackURL string
	Metadata    map[string]string
}

// CollectionResponse is the provider's acknowledgement of a collection.
type CollectionResponse struct {
	// ProviderReference is the provider's identifier. It is persisted and
	// never discarded (DOCUMENTATION section 40, rule 7).
	ProviderReference string
	Status            Status
	// RedirectURL is set when the customer must complete the payment
	// somewhere else (a hosted page, a USSD prompt).
	RedirectURL string
	Raw         map[string]any
}

// Transaction is the provider's view of a payment.
type Transaction struct {
	ProviderReference string
	// Reference is our identifier as the provider recorded it.
	Reference      string
	Status         Status
	AmountMinor    int64
	Currency       string
	FailureCode    string
	FailureMessage string
	CompletedAt    *time.Time
	Raw            map[string]any
}

// WebhookEvent is a provider callback parsed into neutral terms.
type WebhookEvent struct {
	// ProviderEventID is the provider's own event identifier, used to
	// deduplicate deliveries (DOCUMENTATION section 13).
	ProviderEventID string
	EventType       string
	// ProviderReference identifies the transaction the event is about.
	ProviderReference string
	// Reference is our payment identifier, when the provider echoes it.
	Reference      string
	Status         Status
	AmountMinor    int64
	Currency       string
	FailureCode    string
	FailureMessage string
	OccurredAt     time.Time
	// Raw is the original payload, persisted for auditing.
	Raw []byte
}

// PaymentProvider is the port every payment provider implements.
type PaymentProvider interface {
	// Name identifies the adapter, e.g. "lipila".
	Name() string

	// CreateCollection asks the provider to collect money.
	CreateCollection(ctx context.Context, request CollectionRequest) (CollectionResponse, error)

	// GetTransaction reads the provider's current view of a transaction. It is
	// the authority reconciliation consults; webhooks are never the only
	// source of truth.
	GetTransaction(ctx context.Context, reference string) (Transaction, error)

	// VerifyWebhook authenticates a callback. It must fail closed.
	VerifyWebhook(ctx context.Context, payload []byte, signature string) error

	// ParseWebhook turns a verified payload into a neutral event.
	ParseWebhook(ctx context.Context, payload []byte) (WebhookEvent, error)
}

// Registry resolves a provider by name, so a payment recorded against one
// provider is always reconciled against that same provider.
type Registry struct {
	providers map[string]PaymentProvider
	// defaultName is the provider new payments are routed to.
	defaultName string
}

// NewRegistry builds a registry with defaultProvider as the routing target.
func NewRegistry(defaultProvider PaymentProvider, others ...PaymentProvider) *Registry {
	r := &Registry{providers: map[string]PaymentProvider{}}
	if defaultProvider != nil {
		r.providers[defaultProvider.Name()] = defaultProvider
		r.defaultName = defaultProvider.Name()
	}
	for _, p := range others {
		r.providers[p.Name()] = p
	}
	return r
}

// Default returns the provider new payments are routed to.
func (r *Registry) Default() PaymentProvider { return r.providers[r.defaultName] }

// Get returns the named provider.
func (r *Registry) Get(name string) (PaymentProvider, error) {
	p, ok := r.providers[name]
	if !ok {
		return nil, errors.New("providers: unknown provider " + name)
	}
	return p, nil
}

// Names lists the registered providers.
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.providers))
	for name := range r.providers {
		out = append(out, name)
	}
	return out
}
