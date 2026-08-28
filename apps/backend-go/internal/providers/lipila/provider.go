package lipila

import (
	"context"
	"strings"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/providers"
)

// Provider implements providers.PaymentProvider for Lipila.
type Provider struct {
	client *Client
	cfg    Config
}

// NewProvider builds the Lipila adapter.
func NewProvider(cfg Config) *Provider {
	return &Provider{client: NewClient(cfg), cfg: cfg}
}

var _ providers.PaymentProvider = (*Provider)(nil)

// Name returns "lipila".
func (p *Provider) Name() string { return Name }

// CreateCollection asks Lipila to collect money from the customer.
func (p *Provider) CreateCollection(ctx context.Context, req providers.CollectionRequest) (providers.CollectionResponse, error) {
	callbackURL := req.CallbackURL
	if callbackURL == "" {
		callbackURL = p.cfg.CallbackURL
	}

	var resp collectionResponse
	err := p.client.post(ctx, "/v1/collections", collectionRequest{
		Amount:      req.AmountMinor,
		Currency:    req.Currency,
		PhoneNumber: req.CustomerPhone,
		Email:       req.CustomerEmail,
		FullName:    req.CustomerName,
		Reference:   req.Reference,
		Description: req.Description,
		CallbackURL: callbackURL,
		Metadata:    req.Metadata,
	}, &resp)
	if err != nil {
		return providers.CollectionResponse{}, err
	}

	return providers.CollectionResponse{
		ProviderReference: resp.TransactionID,
		Status:            mapStatus(resp.Status),
		RedirectURL:       resp.RedirectURL,
		Raw:               resp.Data,
	}, nil
}

// GetTransaction reads Lipila's current view of a transaction. This is the
// authority reconciliation consults.
func (p *Provider) GetTransaction(ctx context.Context, reference string) (providers.Transaction, error) {
	var resp transactionResponse
	if err := p.client.get(ctx, "/v1/transactions/"+reference, &resp); err != nil {
		return providers.Transaction{}, err
	}

	tx := providers.Transaction{
		ProviderReference: resp.TransactionID,
		Reference:         resp.Reference,
		Status:            mapStatus(resp.Status),
		AmountMinor:       resp.Amount,
		Currency:          resp.Currency,
		FailureCode:       resp.FailureCode,
		FailureMessage:    resp.FailureMessage,
		Raw:               resp.Data,
	}
	if resp.CompletedAt != "" {
		if completed, err := time.Parse(time.RFC3339, resp.CompletedAt); err == nil {
			tx.CompletedAt = &completed
		}
	}
	return tx, nil
}

// mapStatus translates Lipila's status vocabulary into neutral terms.
//
// An unrecognised status maps to UNKNOWN, never to FAILED: treating an
// unfamiliar status as a failure could cancel a subscription the customer has
// actually paid for.
func mapStatus(status string) providers.Status {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "PENDING", "INITIATED", "CREATED":
		return providers.StatusPending
	case "PROCESSING", "IN_PROGRESS", "AWAITING_CONFIRMATION", "SENT":
		return providers.StatusProcessing
	case "SUCCESS", "SUCCESSFUL", "SUCCEEDED", "COMPLETED", "PAID":
		return providers.StatusSucceeded
	case "FAILED", "FAILURE", "DECLINED", "REJECTED", "INSUFFICIENT_FUNDS":
		return providers.StatusFailed
	case "CANCELLED", "CANCELED", "ABORTED":
		return providers.StatusCanceled
	case "EXPIRED", "TIMEOUT", "TIMED_OUT":
		return providers.StatusExpired
	default:
		return providers.StatusUnknown
	}
}

// ClassifyFailure maps a Lipila failure code onto the retry policy.
//
// Codes describing the customer's own state (wrong number, closed wallet) are
// permanent; anything about the rails is transient.
func ClassifyFailure(code string) providers.FailureClass {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "INVALID_PHONE_NUMBER", "INVALID_ACCOUNT", "ACCOUNT_NOT_FOUND",
		"ACCOUNT_CLOSED", "CUSTOMER_NOT_FOUND", "INVALID_AMOUNT",
		"INVALID_CURRENCY", "UNSUPPORTED_OPERATION", "DUPLICATE_REFERENCE",
		"TRANSACTION_DECLINED", "LIMIT_EXCEEDED":
		return providers.FailurePermanent
	case "INSUFFICIENT_FUNDS":
		// The customer may top up before the next retry.
		return providers.FailureTransient
	case "TIMEOUT", "NETWORK_ERROR", "PROVIDER_UNAVAILABLE", "SERVICE_UNAVAILABLE",
		"TEMPORARY_FAILURE", "RATE_LIMITED", "SWITCH_ERROR":
		return providers.FailureTransient
	default:
		return providers.FailureUnknown
	}
}
