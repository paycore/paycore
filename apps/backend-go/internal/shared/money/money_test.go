package money_test

import (
	"errors"
	"testing"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/money"
)

func TestNewRejectsInvalidCurrency(t *testing.T) {
	for _, c := range []string{"", "Z", "ZMWX", "zm1"} {
		if _, err := money.New(100, c); !errors.Is(err, money.ErrInvalidCurrency) {
			t.Fatalf("New(100, %q) error = %v, want ErrInvalidCurrency", c, err)
		}
	}
}

func TestNewNormalizesCurrency(t *testing.T) {
	m, err := money.New(25000, " zmw ")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if m.Currency != "ZMW" || m.Amount != 25000 {
		t.Fatalf("got %+v, want {25000 ZMW}", m)
	}
}

func TestArithmeticRefusesMixedCurrencies(t *testing.T) {
	zmw := money.MustNew(25000, "ZMW")
	usd := money.MustNew(25000, "USD")

	if _, err := zmw.Add(usd); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("Add across currencies error = %v, want ErrCurrencyMismatch", err)
	}
	if _, err := zmw.Sub(usd); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("Sub across currencies error = %v, want ErrCurrencyMismatch", err)
	}
	if _, err := zmw.Compare(usd); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("Compare across currencies error = %v, want ErrCurrencyMismatch", err)
	}
}

func TestAddIsExact(t *testing.T) {
	// The classic float failure: 0.1 + 0.2 != 0.3. Minor units make it exact.
	a := money.MustNew(10, "ZMW")
	b := money.MustNew(20, "ZMW")
	sum, err := a.Add(b)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if want := money.MustNew(30, "ZMW"); !sum.Equal(want) {
		t.Fatalf("got %v, want %v", sum, want)
	}
}

func TestValidateRejectsNegative(t *testing.T) {
	if err := (money.Money{Amount: -1, Currency: "ZMW"}).Validate(); !errors.Is(err, money.ErrNegativeAmount) {
		t.Fatalf("Validate(-1) error = %v, want ErrNegativeAmount", err)
	}
}
