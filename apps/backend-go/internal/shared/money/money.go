// Package money is the shared kernel representation of monetary amounts.
//
// Financial safety rule #1 (DOCUMENTATION section 40): money is never a
// floating point value. An amount is an integer count of minor units and is
// meaningless without its currency, so the two always travel together.
package money

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrCurrencyMismatch = errors.New("money: currency mismatch")
	ErrInvalidCurrency  = errors.New("money: invalid currency code")
	ErrNegativeAmount   = errors.New("money: amount must not be negative")
)

// Money is an exact monetary amount in minor units of Currency.
//
// Money{Amount: 25000, Currency: "ZMW"} is K250.00.
type Money struct {
	// Amount in minor units (ngwee, cents, ...).
	Amount int64 `json:"amount"`
	// Currency is an ISO 4217 alphabetic code, uppercase.
	Currency string `json:"currency"`
}

// New returns a Money value, validating the currency code.
func New(amountMinor int64, currency string) (Money, error) {
	c := strings.ToUpper(strings.TrimSpace(currency))
	if len(c) != 3 {
		return Money{}, fmt.Errorf("%w: %q", ErrInvalidCurrency, currency)
	}
	for _, r := range c {
		if r < 'A' || r > 'Z' {
			return Money{}, fmt.Errorf("%w: %q", ErrInvalidCurrency, currency)
		}
	}
	return Money{Amount: amountMinor, Currency: c}, nil
}

// MustNew is New for constants known to be valid; it panics otherwise.
func MustNew(amountMinor int64, currency string) Money {
	m, err := New(amountMinor, currency)
	if err != nil {
		panic(err)
	}
	return m
}

// Zero returns a zero amount in the given currency.
func Zero(currency string) Money { return Money{Amount: 0, Currency: strings.ToUpper(currency)} }

func (m Money) IsZero() bool     { return m.Amount == 0 }
func (m Money) IsPositive() bool { return m.Amount > 0 }
func (m Money) IsNegative() bool { return m.Amount < 0 }

// Add returns m+other, refusing to mix currencies.
func (m Money) Add(other Money) (Money, error) {
	if err := m.assertSameCurrency(other); err != nil {
		return Money{}, err
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

// Sub returns m-other, refusing to mix currencies.
func (m Money) Sub(other Money) (Money, error) {
	if err := m.assertSameCurrency(other); err != nil {
		return Money{}, err
	}
	return Money{Amount: m.Amount - other.Amount, Currency: m.Currency}, nil
}

// Equal reports whether both the amount and the currency match.
func (m Money) Equal(other Money) bool {
	return m.Amount == other.Amount && m.Currency == other.Currency
}

// Compare returns -1, 0 or +1. Comparing different currencies is an error.
func (m Money) Compare(other Money) (int, error) {
	if err := m.assertSameCurrency(other); err != nil {
		return 0, err
	}
	switch {
	case m.Amount < other.Amount:
		return -1, nil
	case m.Amount > other.Amount:
		return 1, nil
	default:
		return 0, nil
	}
}

// Validate reports whether the value is usable as a chargeable amount.
func (m Money) Validate() error {
	if _, err := New(m.Amount, m.Currency); err != nil {
		return err
	}
	if m.Amount < 0 {
		return ErrNegativeAmount
	}
	return nil
}

func (m Money) assertSameCurrency(other Money) error {
	if m.Currency != other.Currency {
		return fmt.Errorf("%w: %s vs %s", ErrCurrencyMismatch, m.Currency, other.Currency)
	}
	return nil
}

// String renders the amount for logs and receipts assuming a two-decimal
// currency. It is a display helper only — never parse it back.
func (m Money) String() string {
	sign := ""
	amount := m.Amount
	if amount < 0 {
		sign = "-"
		amount = -amount
	}
	return fmt.Sprintf("%s%s %s%d.%02d", m.Currency, "", sign, amount/100, amount%100)
}
