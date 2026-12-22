package domain

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Quantity is a positive exact decimal paired with a unit.
type Quantity struct {
	value string
	unit  string
}

// NewQuantity validates and creates a quantity. Unit names are intentionally
// open-ended; cross-product conversion and comparison belong to capability
// definitions, not this value object.
func NewQuantity(value, unit string) (Quantity, error) {
	normalized, err := normalizeDecimal(value, false)
	if err != nil {
		return Quantity{}, fmt.Errorf("invalid quantity value: %w", err)
	}
	if unit == "" || len(unit) > 64 || strings.TrimSpace(unit) != unit {
		return Quantity{}, fmt.Errorf("unit must contain 1 to 64 characters without surrounding whitespace")
	}
	for _, r := range unit {
		if r < 0x21 || r == 0x7f {
			return Quantity{}, fmt.Errorf("unit must not contain whitespace or control characters")
		}
	}
	return Quantity{value: normalized, unit: unit}, nil
}

func (q Quantity) Value() string { return q.value }
func (q Quantity) Unit() string  { return q.unit }

func (q Quantity) Validate() error {
	_, err := NewQuantity(q.value, q.unit)
	return err
}

func (q Quantity) MarshalJSON() ([]byte, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Value string `json:"value"`
		Unit  string `json:"unit"`
	}{q.value, q.unit})
}

func (q *Quantity) UnmarshalJSON(data []byte) error {
	var value struct {
		Value string `json:"value"`
		Unit  string `json:"unit"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	parsed, err := NewQuantity(value.Value, value.Unit)
	if err != nil {
		return err
	}
	*q = parsed
	return nil
}
