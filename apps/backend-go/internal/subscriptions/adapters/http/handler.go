// Package http is the REST adapter for the subscription context.
package http

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
	"github.com/paycore/paycore/apps/backend-go/internal/subscriptions/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/subscriptions/services"
)

const timeFormat = "2006-01-02T15:04:05Z07:00"

// Handler exposes the subscription endpoints.
type Handler struct {
	svc         *services.Service
	logger      *slog.Logger
	idempotency *idempotency.Middleware
}

// NewHandler builds the subscription HTTP adapter.
func NewHandler(svc *services.Service, idem *idempotency.Middleware, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger, idempotency: idem}
}

// Routes mounts the subscription endpoints.
func (h *Handler) Routes(r chi.Router) {
	r.Route("/subscriptions", func(r chi.Router) {
		r.With(h.idempotency.For(idempotency.ScopeSubscriptionCreate)).
			With(httpx.RequireScope("subscriptions:write")).
			Post("/", h.create)

		r.With(httpx.RequireScope("subscriptions:read")).Get("/{subscriptionID}", h.get)
		r.With(httpx.RequireScope("subscriptions:write")).Post("/{subscriptionID}/cancel", h.cancel)
		r.With(httpx.RequireScope("subscriptions:write")).Post("/{subscriptionID}/reactivate", h.reactivate)
		r.With(httpx.RequireScope("subscriptions:write")).Post("/{subscriptionID}/change-plan", h.changePlan)
	})

	// A customer's subscriptions, per DOCUMENTATION section 22.
	r.With(httpx.RequireScope("subscriptions:read")).
		Get("/customers/{customerID}/subscriptions", h.listByCustomer)
}

type createRequest struct {
	CustomerID string            `json:"customer_id"`
	PlanID     string            `json:"plan_id"`
	Metadata   map[string]string `json:"metadata"`
}

type cancelRequest struct {
	// AtPeriodEnd keeps the customer entitled until the period they paid for
	// ends. Defaults to true: cancelling immediately forfeits paid time.
	AtPeriodEnd *bool  `json:"at_period_end"`
	Reason      string `json:"reason"`
}

type changePlanRequest struct {
	PlanID string `json:"plan_id"`
}

type subscriptionResponse struct {
	ID                 string            `json:"id"`
	CustomerID         string            `json:"customer_id"`
	PlanID             string            `json:"plan_id"`
	Status             string            `json:"status"`
	Entitled           bool              `json:"entitled"`
	StartedAt          *string           `json:"started_at,omitempty"`
	CurrentPeriodStart *string           `json:"current_period_start,omitempty"`
	CurrentPeriodEnd   *string           `json:"current_period_end,omitempty"`
	NextBillingAt      *string           `json:"next_billing_at,omitempty"`
	TrialEndAt         *string           `json:"trial_end_at,omitempty"`
	CancelAtPeriodEnd  bool              `json:"cancel_at_period_end"`
	CanceledAt         *string           `json:"canceled_at,omitempty"`
	GraceEndsAt        *string           `json:"grace_ends_at,omitempty"`
	Metadata           map[string]string `json:"metadata,omitempty"`
	CreatedAt          string            `json:"created_at"`
	UpdatedAt          string            `json:"updated_at"`
}

type createResponse struct {
	Subscription subscriptionResponse `json:"subscription"`
	PaymentID    string               `json:"payment_id,omitempty"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	result, err := h.svc.Create(r.Context(), services.CreateInput{
		CustomerID:     req.CustomerID,
		PlanID:         req.PlanID,
		Metadata:       req.Metadata,
		IdempotencyKey: r.Header.Get(httpx.HeaderIdempotency),
	})
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	httpx.JSON(w, r, http.StatusCreated, createResponse{
		Subscription: toResponse(result.Subscription),
		PaymentID:    result.PaymentID,
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	sub, err := h.svc.Get(r.Context(), chi.URLParam(r, "subscriptionID"))
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toResponse(sub))
}

func (h *Handler) listByCustomer(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	subs, err := h.svc.ListByCustomer(r.Context(), chi.URLParam(r, "customerID"), limit, offset)
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	items := make([]subscriptionResponse, 0, len(subs))
	for _, s := range subs {
		items = append(items, toResponse(s))
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	var req cancelRequest
	if r.ContentLength > 0 {
		if err := httpx.DecodeJSON(w, r, &req); err != nil {
			httpx.Error(w, r, h.logger, err)
			return
		}
	}

	atPeriodEnd := true
	if req.AtPeriodEnd != nil {
		atPeriodEnd = *req.AtPeriodEnd
	}

	sub, err := h.svc.Cancel(r.Context(), chi.URLParam(r, "subscriptionID"), atPeriodEnd, req.Reason)
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toResponse(sub))
}

func (h *Handler) reactivate(w http.ResponseWriter, r *http.Request) {
	sub, err := h.svc.Reactivate(r.Context(), chi.URLParam(r, "subscriptionID"))
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toResponse(sub))
}

func (h *Handler) changePlan(w http.ResponseWriter, r *http.Request) {
	var req changePlanRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	sub, err := h.svc.ChangePlan(r.Context(), chi.URLParam(r, "subscriptionID"), req.PlanID)
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toResponse(sub))
}

func toResponse(s *domain.Subscription) subscriptionResponse {
	return subscriptionResponse{
		ID:                 s.ID,
		CustomerID:         s.CustomerID,
		PlanID:             s.PlanID,
		Status:             string(s.Status),
		Entitled:           s.Status.IsEntitled(),
		StartedAt:          formatTime(s.StartedAt),
		CurrentPeriodStart: formatTime(s.CurrentPeriodStart),
		CurrentPeriodEnd:   formatTime(s.CurrentPeriodEnd),
		NextBillingAt:      formatTime(s.NextBillingAt),
		TrialEndAt:         formatTime(s.TrialEndAt),
		CancelAtPeriodEnd:  s.CancelAtPeriodEnd,
		CanceledAt:         formatTime(s.CanceledAt),
		GraceEndsAt:        formatTime(s.GraceEndsAt),
		Metadata:           s.Metadata,
		CreatedAt:          s.CreatedAt.UTC().Format(timeFormat),
		UpdatedAt:          s.UpdatedAt.UTC().Format(timeFormat),
	}
}

func formatTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	formatted := t.UTC().Format(timeFormat)
	return &formatted
}
