package purchase

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Request struct {
	Category       string                     `json:"category"`
	CapabilityID string `json:"capability_id,omitempty"`
	CapabilityVersion string `json:"capability_version,omitempty"`
	Requirements   map[string]json.RawMessage `json:"requirements"`
	Parameters     map[string]json.RawMessage `json:"parameters,omitempty"`
	Constraints    Constraints                `json:"constraints,omitempty"`
	Selection      Selection                  `json:"selection,omitempty"`
	Quantity       int                         `json:"quantity"`
	IdempotencyKey string                      `json:"idempotency_key"`
}

type Constraints struct {
	Providers         []string    `json:"providers,omitempty"`
	ExcludedProviders []string    `json:"excluded_providers,omitempty"`
	MaxPrice          *PriceLimit `json:"max_price,omitempty"`
}

type Selection struct {
	Strategy string `json:"strategy,omitempty"`
}

type PriceLimit struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
}

type Price struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
}

// UnmarshalJSON accepts provider price amounts encoded as either JSON strings
// or JSON numbers, then stores them as decimal strings for exact comparisons.
func (p *Price) UnmarshalJSON(data []byte) error {
	var raw struct {
		Amount   json.RawMessage `json:"amount"`
		Currency string          `json:"currency"`
		Period   string          `json:"period"`
	}
	if err := json.Unmarshal(data, &raw); err != nil { return err }
	if len(raw.Amount) == 0 || bytes.Equal(bytes.TrimSpace(raw.Amount), []byte("null")) {
		return errors.New("price amount is required")
	}
	var amount string
	amountJSON := bytes.TrimSpace(raw.Amount)
	if amountJSON[0] == '"' {
		if err := json.Unmarshal(amountJSON, &amount); err != nil { return err }
	} else {
		decoder := json.NewDecoder(bytes.NewReader(amountJSON))
		decoder.UseNumber()
		var number json.Number
		if err := decoder.Decode(&number); err != nil { return fmt.Errorf("price amount must be a string or number: %w", err) }
		amount = number.String()
	}
	p.Amount, p.Currency, p.Period = amount, raw.Currency, raw.Period
	return nil
}

type Offer struct {
	ID          string                     `json:"id"`
	ProviderID  string                     `json:"provider_id"`
	ProductID   string                     `json:"product_id"`
	Available   bool                       `json:"available"`
	Attributes  map[string]json.RawMessage `json:"attributes,omitempty"`
	Price       *Price                     `json:"price,omitempty"`
}

const (
	StrategyBestMatch   = "best_match"
	StrategyLowestPrice = "lowest_price"
)

var (
	ErrNoEligibleOffers = errors.New("no eligible offers")
	ErrUncomparablePrice = errors.New("offer prices are not comparable")
)

func (r Request) Validate() error {
	if (r.CapabilityID=="") != (r.CapabilityVersion=="") { return errors.New("capability_id and capability_version must be provided together") }
	if strings.TrimSpace(r.Category) == "" {
		return errors.New("category is required")
	}
	if len(r.Requirements) == 0 {
		return errors.New("requirements must not be empty")
	}
	if r.Quantity < 1 {
		return errors.New("quantity must be greater than zero")
	}
	if strings.TrimSpace(r.IdempotencyKey) == "" {
		return errors.New("idempotency_key is required")
	}
	strategy := r.Selection.Strategy
	if strategy != "" && strategy != StrategyBestMatch && strategy != StrategyLowestPrice {
		return fmt.Errorf("unsupported selection strategy %q", strategy)
	}
	if r.Constraints.MaxPrice != nil {
		if err := validatePrice(*r.Constraints.MaxPrice); err != nil {
			return fmt.Errorf("max_price: %w", err)
		}
	}
	allowed := make(map[string]struct{}, len(r.Constraints.Providers))
	for _, id := range r.Constraints.Providers {
		if strings.TrimSpace(id) == "" {
			return errors.New("providers must not contain empty values")
		}
		allowed[id] = struct{}{}
	}
	for _, id := range r.Constraints.ExcludedProviders {
		if strings.TrimSpace(id) == "" {
			return errors.New("excluded_providers must not contain empty values")
		}
		if _, ok := allowed[id]; ok {
			return fmt.Errorf("provider %q is both allowed and excluded", id)
		}
	}
	return nil
}

func validatePrice(p PriceLimit) error {
	if !validDecimal(p.Amount) {
		return errors.New("amount must be a non-negative decimal string")
	}
	if len(p.Currency) != 3 || p.Currency != strings.ToUpper(p.Currency) {
		return errors.New("currency must be a three-letter uppercase code")
	}
	if strings.TrimSpace(p.Period) == "" {
		return errors.New("period is required")
	}
	return nil
}

func validDecimal(s string) bool {
	if s == "" || strings.TrimSpace(s) != s || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		return false
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 || parts[0] == "" {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return len(parts[0]) == 1 || parts[0][0] != '0'
}
