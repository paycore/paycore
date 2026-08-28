// Package http is the REST adapter for the payment context.
package http

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
	"github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/payments/services"
)

const timeFormat = "2006-01-02T15:04:05Z07:00"

// Handler exposes the payment endpoints.
type Handler struct {
	svc         *services.Service
	logger      *slog.Logger
	idempotency *idempotency.Middleware
}

// NewHandler builds the payment HTTP adapter.
func NewHandler(svc *services.Service, idem *idempotency.Middleware, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger, idempotency: idem}
}

// Routes mounts the payment endpoints under /payments.
func (h *Handler) Routes(r chi.Router) {
	r.Route("/payments", func(r chi.Router) {
		// Creating a payment always requires an idempotency key: a retried
		// request must never collect twice.
		r.With(h.idempotency.For(idempotency.ScopePaymentCreate)).
			With(httpx.RequireScope("payments:write")).
			Post("/", h.create)

		r.With(httpx.RequireScope("payments:read")).Get("/{paymentID}", h.get)
		r.With(httpx.RequireScope("payments:read")).Get("/{paymentID}/attempts", h.listAttempts)
	})
}

type createRequest struct {
	CustomerID     string `json:"customer_id"`
	SubscriptionID string `json:"subscription_id"`
	// Amount is in minor units, e.g. 25000 for K250.00.
	Amount      int64             `json:"amount"`
	Currency    string            `json:"currency"`
	PaymentType string            `json:"payment_type"`
	Description string            `json:"description"`
	Provider    string            `json:"provider"`
	Metadata    map[string]string `json:"metadata"`
}

type paymentResponse struct {
	ID                string            `json:"id"`
	CustomerID        string            `json:"customer_id"`
	SubscriptionID    string            `json:"subscription_id,omitempty"`
	Amount            int64             `json:"amount"`
	Currency          string            `json:"currency"`
	Status            string            `json:"status"`
	PaymentType       string            `json:"payment_type"`
	Provider          string            `json:"provider"`
	ProviderReference string            `json:"provider_reference,omitempty"`
	Description       string            `json:"description,omitempty"`
	FailureCode       string            `json:"failure_code,omitempty"`
	FailureMessage    string            `json:"failure_message,omitempty"`
	AttemptCount      int               `json:"attempt_count"`
	NextRetryAt       *string           `json:"next_retry_at,omitempty"`
	Metadata          map[string]string `json:"metadata,omitempty"`
	CreatedAt         string            `json:"created_at"`
	CompletedAt       *string           `json:"completed_at,omitempty"`
	FailedAt          *string           `json:"failed_at,omitempty"`
}

type attemptResponse struct {
	ID                string  `json:"id"`
	PaymentID         string  `json:"payment_id"`
	AttemptNumber     int     `json:"attempt_number"`
	Provider          string  `json:"provider"`
	ProviderReference string  `json:"provider_reference,omitempty"`
	Status            string  `json:"status"`
	FailureCode       string  `json:"failure_code,omitempty"`
	FailureMessage    string  `json:"failure_message,omitempty"`
	RequestedAt       string  `json:"requested_at"`
	CompletedAt       *string `json:"completed_at,omitempty"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	paymentType := domain.Type(req.PaymentType)
	if req.PaymentType == "" {
		paymentType = domain.TypeOneTime
	}

	payment, err := h.svc.Create(r.Context(), services.CreateInput{
		CustomerID:     req.CustomerID,
		SubscriptionID: req.SubscriptionID,
		AmountMinor:    req.Amount,
		Currency:       req.Currency,
		Type:           paymentType,
		Description:    req.Description,
		Provider:       req.Provider,
		Metadata:       req.Metadata,
		IdempotencyKey: r.Header.Get(httpx.HeaderIdempotency),
	})
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	httpx.JSON(w, r, http.StatusCreated, toPaymentResponse(payment))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	payment, err := h.svc.Get(r.Context(), chi.URLParam(r, "paymentID"))
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPaymentResponse(payment))
}

func (h *Handler) listAttempts(w http.ResponseWriter, r *http.Request) {
	attempts, err := h.svc.ListAttempts(r.Context(), chi.URLParam(r, "paymentID"))
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	items := make([]attemptResponse, 0, len(attempts))
	for _, a := range attempts {
		items = append(items, attemptResponse{
			ID:                a.ID,
			PaymentID:         a.PaymentID,
			AttemptNumber:     a.AttemptNumber,
			Provider:          a.Provider,
			ProviderReference: a.ProviderReference,
			Status:            string(a.Status),
			FailureCode:       a.FailureCode,
			FailureMessage:    a.FailureMessage,
			RequestedAt:       a.RequestedAt.UTC().Format(timeFormat),
			CompletedAt:       formatTime(a.CompletedAt),
		})
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"data": items})
}

// ListByCustomer is mounted by the API router under /customers/{id}/payments.
func (h *Handler) ListByCustomer(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	payments, err := h.svc.ListByCustomer(r.Context(), chi.URLParam(r, "customerID"), limit, offset)
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	items := make([]paymentResponse, 0, len(payments))
	for _, p := range payments {
		items = append(items, toPaymentResponse(p))
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"data": items})
}

func toPaymentResponse(p *domain.Payment) paymentResponse {
	return paymentResponse{
		ID:                p.ID,
		CustomerID:        p.CustomerID,
		SubscriptionID:    p.SubscriptionID,
		Amount:            p.Amount.Amount,
		Currency:          p.Amount.Currency,
		Status:            string(p.Status),
		PaymentType:       string(p.Type),
		Provider:          p.Provider,
		ProviderReference: p.ProviderReference,
		Description:       p.Description,
		FailureCode:       p.FailureCode,
		FailureMessage:    p.FailureMessage,
		AttemptCount:      p.AttemptCount,
		NextRetryAt:       formatTime(p.NextRetryAt),
		Metadata:          p.Metadata,
		CreatedAt:         p.CreatedAt.UTC().Format(timeFormat),
		CompletedAt:       formatTime(p.CompletedAt),
		FailedAt:          formatTime(p.FailedAt),
	}
}

func formatTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	formatted := t.UTC().Format(timeFormat)
	return &formatted
}
