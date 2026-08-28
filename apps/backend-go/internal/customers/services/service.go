// Package services holds the customer use cases.
package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/customers/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/customers/ports"
	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/clock"
)

// Service implements the customer use cases.
type Service struct {
	repo     ports.Repository
	tx       ports.TxManager
	recorder ports.EventRecorder
	clock    clock.Clock
	logger   *slog.Logger
	// defaultCurrency is used when the caller supplies none.
	defaultCurrency string
}

// Config configures a Service.
type Config struct {
	Repository      ports.Repository
	TxManager       ports.TxManager
	EventRecorder   ports.EventRecorder
	Clock           clock.Clock
	Logger          *slog.Logger
	DefaultCurrency string
}

// New builds the customer service.
func New(cfg Config) *Service {
	if cfg.Clock == nil {
		cfg.Clock = clock.System{}
	}
	return &Service{
		repo:            cfg.Repository,
		tx:              cfg.TxManager,
		recorder:        cfg.EventRecorder,
		clock:           cfg.Clock,
		logger:          cfg.Logger,
		defaultCurrency: cfg.DefaultCurrency,
	}
}

// CreateCustomerInput is the input to CreateCustomer.
type CreateCustomerInput struct {
	ExternalUserID string
	Email          string
	Phone          string
	Country        string
	Currency       string
	Metadata       map[string]string
}

// CreateCustomer registers a customer and publishes customer.created.
//
// Creation is idempotent on external_user_id: the identity platform may retry,
// and a second registration must not produce a second billing customer.
func (s *Service) CreateCustomer(ctx context.Context, in CreateCustomerInput) (*domain.Customer, error) {
	if existing, err := s.repo.GetByExternalUserID(ctx, in.ExternalUserID); err == nil && existing != nil {
		return existing, nil
	} else if err != nil && apperr.KindOf(err) != apperr.KindNotFound {
		return nil, err
	}

	currency := in.Currency
	if currency == "" {
		currency = s.defaultCurrency
	}

	customer, err := domain.New(domain.NewCustomerParams{
		ExternalUserID: in.ExternalUserID,
		Email:          in.Email,
		Phone:          in.Phone,
		Country:        in.Country,
		Currency:       currency,
		Metadata:       in.Metadata,
	}, s.clock.Now())
	if err != nil {
		return nil, err
	}

	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, customer); err != nil {
			return err
		}
		return s.record(ctx, events.CustomerCreated, customer)
	})
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "customer created",
		slog.String("customer_id", customer.ID),
		slog.String("external_user_id", customer.ExternalUserID),
	)
	return customer, nil
}

// GetCustomer returns a customer by id.
func (s *Service) GetCustomer(ctx context.Context, id string) (*domain.Customer, error) {
	return s.repo.GetByID(ctx, id)
}

// GetByExternalUserID returns the billing customer for an identity subject.
func (s *Service) GetByExternalUserID(ctx context.Context, externalUserID string) (*domain.Customer, error) {
	return s.repo.GetByExternalUserID(ctx, externalUserID)
}

// UpdateCustomer applies a partial update and publishes customer.updated.
func (s *Service) UpdateCustomer(ctx context.Context, id string, params domain.UpdateParams) (*domain.Customer, error) {
	var updated *domain.Customer

	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		customer, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := customer.Apply(params, s.clock.Now()); err != nil {
			return err
		}
		if err := s.repo.Update(ctx, customer); err != nil {
			return err
		}
		updated = customer
		return s.record(ctx, events.CustomerUpdated, customer)
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// ListCustomers returns a page of customers.
func (s *Service) ListCustomers(ctx context.Context, limit, offset int) ([]*domain.Customer, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) record(ctx context.Context, eventType events.Type, customer *domain.Customer) error {
	envelope, err := events.New(ctx, eventType, events.AggregateCustomer, customer.ID, map[string]any{
		"customer_id":      customer.ID,
		"external_user_id": customer.ExternalUserID,
		"status":           string(customer.Status),
		"country":          customer.Country,
		"currency":         customer.Currency,
		"updated_at":       customer.UpdatedAt.Format(time.RFC3339),
	})
	if err != nil {
		return err
	}
	return s.recorder.Record(ctx, envelope)
}
