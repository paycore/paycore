// Package http is the REST adapter for the billing context.
package http

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/paycore/paycore/apps/backend-go/internal/billing/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/billing/services"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
)

const timeFormat = "2006-01-02T15:04:05Z07:00"

// PlanHandler exposes the plan endpoints.
type PlanHandler struct {
	svc    *services.PlanService
	logger *slog.Logger
}

// NewPlanHandler builds the plan HTTP adapter.
func NewPlanHandler(svc *services.PlanService, logger *slog.Logger) *PlanHandler {
	return &PlanHandler{svc: svc, logger: logger}
}

// Routes mounts the plan endpoints under /plans.
func (h *PlanHandler) Routes(r chi.Router) {
	r.Route("/plans", func(r chi.Router) {
		r.With(httpx.RequireScope("plans:read")).Get("/", h.list)
		r.With(httpx.RequireScope("plans:read")).Get("/{planID}", h.get)
		r.With(httpx.RequireScope("plans:write")).Post("/", h.create)
		r.With(httpx.RequireScope("plans:write")).Patch("/{planID}", h.update)
	})
}

type createPlanRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Amount is in minor units, e.g. 25000 for K250.00.
	Amount        int64             `json:"amount"`
	Currency      string            `json:"currency"`
	Interval      string            `json:"billing_interval"`
	IntervalCount int               `json:"billing_interval_count"`
	TrialDays     int               `json:"trial_days"`
	Active        *bool             `json:"active"`
	Metadata      map[string]string `json:"metadata"`
}

type updatePlanRequest struct {
	Name        *string           `json:"name"`
	Description *string           `json:"description"`
	TrialDays   *int              `json:"trial_days"`
	Active      *bool             `json:"active"`
	Metadata    map[string]string `json:"metadata"`
}

type planResponse struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Description   string            `json:"description,omitempty"`
	Amount        int64             `json:"amount"`
	Currency      string            `json:"currency"`
	Interval      string            `json:"billing_interval"`
	IntervalCount int               `json:"billing_interval_count"`
	TrialDays     int               `json:"trial_days"`
	Active        bool              `json:"active"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	CreatedAt     string            `json:"created_at"`
	UpdatedAt     string            `json:"updated_at"`
}

func (h *PlanHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createPlanRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	// A plan is inactive until explicitly published, so a half-configured
	// plan cannot be subscribed to by accident.
	active := false
	if req.Active != nil {
		active = *req.Active
	}

	plan, err := h.svc.CreatePlan(r.Context(), services.CreatePlanInput{
		Name:          req.Name,
		Description:   req.Description,
		AmountMinor:   req.Amount,
		Currency:      req.Currency,
		Interval:      req.Interval,
		IntervalCount: req.IntervalCount,
		TrialDays:     req.TrialDays,
		Active:        active,
		Metadata:      req.Metadata,
	})
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toPlanResponse(plan))
}

func (h *PlanHandler) get(w http.ResponseWriter, r *http.Request) {
	plan, err := h.svc.GetPlan(r.Context(), chi.URLParam(r, "planID"))
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPlanResponse(plan))
}

func (h *PlanHandler) list(w http.ResponseWriter, r *http.Request) {
	activeOnly, _ := strconv.ParseBool(r.URL.Query().Get("active"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	plans, err := h.svc.ListPlans(r.Context(), activeOnly, limit, offset)
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	items := make([]planResponse, 0, len(plans))
	for _, p := range plans {
		items = append(items, toPlanResponse(p))
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"data": items})
}

func (h *PlanHandler) update(w http.ResponseWriter, r *http.Request) {
	var req updatePlanRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	plan, err := h.svc.UpdatePlan(r.Context(), chi.URLParam(r, "planID"), domain.UpdateParams{
		Name:        req.Name,
		Description: req.Description,
		TrialDays:   req.TrialDays,
		Active:      req.Active,
		Metadata:    req.Metadata,
	})
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPlanResponse(plan))
}

func toPlanResponse(p *domain.Plan) planResponse {
	return planResponse{
		ID:            p.ID,
		Name:          p.Name,
		Description:   p.Description,
		Amount:        p.Price.Amount,
		Currency:      p.Price.Currency,
		Interval:      string(p.Interval),
		IntervalCount: p.IntervalCount,
		TrialDays:     p.TrialDays,
		Active:        p.Active,
		Metadata:      p.Metadata,
		CreatedAt:     p.CreatedAt.UTC().Format(timeFormat),
		UpdatedAt:     p.UpdatedAt.UTC().Format(timeFormat),
	}
}
