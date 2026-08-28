// Package domain holds the customer entity.
//
// A customer owns subscriptions and makes payments. This service is
// deliberately not the identity service: ExternalUserID references the
// identity platform that owns authentication and profile data
// (DOCUMENTATION section 5.1).
package domain

import (
	"net/mail"
	"strings"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/ids"
)

// Status is the lifecycle state of a customer.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
	StatusBlocked  Status = "BLOCKED"
)

// Valid reports whether s is a known status.
func (s Status) Valid() bool {
	switch s {
	case StatusActive, StatusInactive, StatusBlocked:
		return true
	default:
		return false
	}
}

// CanTransact reports whether the customer may be charged.
func (s Status) CanTransact() bool { return s == StatusActive }

// Customer is the aggregate root.
type Customer struct {
	ID             string
	ExternalUserID string
	Email          string
	Phone          string
	// Country is an ISO 3166-1 alpha-2 code.
	Country string
	// Currency is the customer's default billing currency (ISO 4217).
	Currency  string
	Status    Status
	Metadata  map[string]string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewCustomerParams is the input to New.
type NewCustomerParams struct {
	ExternalUserID string
	Email          string
	Phone          string
	Country        string
	Currency       string
	Metadata       map[string]string
}

// New validates the input and returns a customer in ACTIVE state.
func New(p NewCustomerParams, now time.Time) (*Customer, error) {
	email := strings.TrimSpace(strings.ToLower(p.Email))
	phone := strings.TrimSpace(p.Phone)

	// A customer must be reachable by at least one channel: payment providers
	// collect against a phone number and receipts go to an address.
	if email == "" && phone == "" {
		return nil, apperr.Invalid("customer_contact_required", "Either an email address or a phone number is required.")
	}
	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			return nil, apperr.Invalid("customer_email_invalid", "Email address is not valid.")
		}
	}
	if p.ExternalUserID == "" {
		return nil, apperr.Invalid("customer_external_user_id_required", "external_user_id is required.")
	}

	country := strings.ToUpper(strings.TrimSpace(p.Country))
	if country != "" && len(country) != 2 {
		return nil, apperr.Invalid("customer_country_invalid", "Country must be an ISO 3166-1 alpha-2 code.")
	}

	currency := strings.ToUpper(strings.TrimSpace(p.Currency))
	if currency != "" && len(currency) != 3 {
		return nil, apperr.Invalid("customer_currency_invalid", "Currency must be an ISO 4217 code.")
	}

	return &Customer{
		ID:             ids.New(ids.Customer),
		ExternalUserID: p.ExternalUserID,
		Email:          email,
		Phone:          phone,
		Country:        country,
		Currency:       currency,
		Status:         StatusActive,
		Metadata:       p.Metadata,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// UpdateParams carries the mutable fields of a customer. A nil pointer leaves
// the field unchanged.
type UpdateParams struct {
	Email    *string
	Phone    *string
	Country  *string
	Currency *string
	Status   *Status
	Metadata map[string]string
}

// Apply validates and applies an update.
func (c *Customer) Apply(p UpdateParams, now time.Time) error {
	if p.Email != nil {
		email := strings.TrimSpace(strings.ToLower(*p.Email))
		if email != "" {
			if _, err := mail.ParseAddress(email); err != nil {
				return apperr.Invalid("customer_email_invalid", "Email address is not valid.")
			}
		}
		c.Email = email
	}
	if p.Phone != nil {
		c.Phone = strings.TrimSpace(*p.Phone)
	}
	if c.Email == "" && c.Phone == "" {
		return apperr.Invalid("customer_contact_required", "Either an email address or a phone number is required.")
	}
	if p.Country != nil {
		country := strings.ToUpper(strings.TrimSpace(*p.Country))
		if country != "" && len(country) != 2 {
			return apperr.Invalid("customer_country_invalid", "Country must be an ISO 3166-1 alpha-2 code.")
		}
		c.Country = country
	}
	if p.Currency != nil {
		currency := strings.ToUpper(strings.TrimSpace(*p.Currency))
		if currency != "" && len(currency) != 3 {
			return apperr.Invalid("customer_currency_invalid", "Currency must be an ISO 4217 code.")
		}
		c.Currency = currency
	}
	if p.Status != nil {
		if !p.Status.Valid() {
			return apperr.Invalid("customer_status_invalid", "Status is not a valid customer status.")
		}
		c.Status = *p.Status
	}
	if p.Metadata != nil {
		c.Metadata = p.Metadata
	}

	c.UpdatedAt = now
	return nil
}
