package domain

import (
	"encoding/json"
	"fmt"
)

// Money is an exact, non-negative monetary amount. Amount is stored as a
// normalized decimal string; floating-point values are never used.
type Money struct {
	amount   string
	currency string
}

// NewMoney validates and creates a monetary value.
// Currency validation checks the ISO 4217 three-letter uppercase shape;
// it deliberately does not embed a currency registry.
func NewMoney(amount, currency string) (Money, error) {
	normalized, err := normalizeDecimal(amount, true)
	if err != nil {
		return Money{}, fmt.Errorf("invalid money amount: %w", err)
	}
	if len(currency) != 3 {
		return Money{}, fmt.Errorf("currency must be a three-letter uppercase code")
	}
	for _, r := range currency {
		if r < 'A' || r > 'Z' {
			return Money{}, fmt.Errorf("currency must be a three-letter uppercase code")
		}
	}
	return Money{amount: normalized, currency: currency}, nil
}

func (m Money) Amount() string   { return m.amount }
func (m Money) Currency() string { return m.currency }

// IsZero reports whether the amount is exactly zero.
func (m Money) IsZero() bool { return m.amount == "0" }

func (m Money) Validate() error {
	_, err := NewMoney(m.amount, m.currency)
	return err
}

func (m Money) MarshalJSON() ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	}{m.amount, m.currency})
}

func (m *Money) UnmarshalJSON(data []byte) error {
	var value struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	parsed, err := NewMoney(value.Amount, value.Currency)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}
