// Package services holds the billing use cases.
package services

import (
	"log/slog"

	"context"

	"github.com/paycore/paycore/apps/backend-go/internal/billing/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/billing/ports"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/clock"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/money"
)

// PlanService implements the plan use cases.
type PlanService struct {
	repo   ports.PlanRepository
	tx     ports.TxManager
	clock  clock.Clock
	logger *slog.Logger
}

// PlanServiceConfig configures a PlanService.
type PlanServiceConfig struct {
	Repository ports.PlanRepository
	TxManager  ports.TxManager
	Clock      clock.Clock
	Logger     *slog.Logger
}

// NewPlanService builds the plan service.
func NewPlanService(cfg PlanServiceConfig) *PlanService {
	if cfg.Clock == nil {
		cfg.Clock = clock.System{}
	}
	return &PlanService{repo: cfg.Repository, tx: cfg.TxManager, clock: cfg.Clock, logger: cfg.Logger}
}

// CreatePlanInput is the input to CreatePlan.
type CreatePlanInput struct {
	Name          string
	Description   string
	AmountMinor   int64
	Currency      string
	Interval      string
	IntervalCount int
	TrialDays     int
	Active        bool
	Metadata      map[string]string
}

// CreatePlan registers a new plan.
func (s *PlanService) CreatePlan(ctx context.Context, in CreatePlanInput) (*domain.Plan, error) {
	price, err := money.New(in.AmountMinor, in.Currency)
	if err != nil {
		return nil, err
	}

	plan, err := domain.NewPlan(domain.NewPlanParams{
		Name:          in.Name,
		Description:   in.Description,
		Price:         price,
		Interval:      domain.Interval(in.Interval),
		IntervalCount: in.IntervalCount,
		TrialDays:     in.TrialDays,
		Active:        in.Active,
		Metadata:      in.Metadata,
	}, s.clock.Now())
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, plan); err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "plan created",
		slog.String("plan_id", plan.ID),
		slog.String("name", plan.Name),
		slog.String("price", plan.Price.String()),
	)
	return plan, nil
}

// GetPlan returns a plan by id.
func (s *PlanService) GetPlan(ctx context.Context, id string) (*domain.Plan, error) {
	return s.repo.GetByID(ctx, id)
}

// ListPlans returns a page of plans.
func (s *PlanService) ListPlans(ctx context.Context, activeOnly bool, limit, offset int) ([]*domain.Plan, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, activeOnly, limit, offset)
}

// UpdatePlan applies a partial update.
//
// Price and interval are immutable; see domain.UpdateParams.
func (s *PlanService) UpdatePlan(ctx context.Context, id string, params domain.UpdateParams) (*domain.Plan, error) {
	var updated *domain.Plan

	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		plan, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := plan.Apply(params, s.clock.Now()); err != nil {
			return err
		}
		if err := s.repo.Update(ctx, plan); err != nil {
			return err
		}
		updated = plan
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// SetActive activates or deactivates a plan.
//
// Deactivating stops new subscriptions; existing subscribers keep their terms
// and continue to renew.
func (s *PlanService) SetActive(ctx context.Context, id string, active bool) (*domain.Plan, error) {
	return s.UpdatePlan(ctx, id, domain.UpdateParams{Active: &active})
}
