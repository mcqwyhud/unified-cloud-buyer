package domain

import (
	"fmt"
	"strings"
	"time"
)

type PricingModel string

const (
	PricingOneTime    PricingModel = "one_time"
	PricingRecurring  PricingModel = "recurring"
	PricingUsageBased PricingModel = "usage_based"
	PricingCustom     PricingModel = "custom_quote"
)

// Quote is a validated snapshot returned for one provider offer.
// Amount is the quoted amount or unit price. Custom quotes may omit it.
type Quote struct {
	ID              string       `json:"id"`
	OfferID          string       `json:"offer_id"`
	PricingModel     PricingModel `json:"pricing_model"`
	Amount           *Money       `json:"amount,omitempty"`
	Quantity         *Quantity    `json:"quantity,omitempty"`
	BillingPeriod    string       `json:"billing_period,omitempty"`
	UsageUnit        string       `json:"usage_unit,omitempty"`
	QuotedAt         time.Time    `json:"quoted_at"`
	ExpiresAt        *time.Time   `json:"expires_at,omitempty"`
	ProviderQuoteRef string       `json:"provider_quote_ref,omitempty"`
}

// Validate enforces the minimum pricing contract without trying to calculate
// complex supplier pricing or infer a total.
func (q Quote) Validate() error {
	if q.ID == "" {
		return fmt.Errorf("quote id is required")
	}
	if q.OfferID == "" {
		return fmt.Errorf("offer id is required")
	}
	if q.QuotedAt.IsZero() {
		return fmt.Errorf("quoted_at is required")
	}
	if q.ExpiresAt != nil && !q.ExpiresAt.After(q.QuotedAt) {
		return fmt.Errorf("expires_at must be after quoted_at")
	}
	if q.Quantity != nil {
		if err := q.Quantity.Validate(); err != nil {
			return fmt.Errorf("invalid quote quantity: %w", err)
		}
	}

	switch q.PricingModel {
	case PricingOneTime:
		if err := q.requireAmount(); err != nil {
			return err
		}
		if q.BillingPeriod != "" || q.UsageUnit != "" {
			return fmt.Errorf("one_time quote must not define billing_period or usage_unit")
		}
	case PricingRecurring:
		if err := q.requireAmount(); err != nil {
			return err
		}
		if !validLabel(q.BillingPeriod) {
			return fmt.Errorf("recurring quote requires billing_period")
		}
		if q.UsageUnit != "" {
			return fmt.Errorf("recurring quote must not define usage_unit")
		}
	case PricingUsageBased:
		if err := q.requireAmount(); err != nil {
			return err
		}
		if !validLabel(q.UsageUnit) {
			return fmt.Errorf("usage_based quote requires usage_unit")
		}
		if q.BillingPeriod != "" {
			return fmt.Errorf("usage_based quote must not define billing_period")
		}
	case PricingCustom:
		if q.Amount != nil || q.BillingPeriod != "" || q.UsageUnit != "" {
			return fmt.Errorf("custom_quote must not claim a normalized amount, billing_period, or usage_unit")
		}
		if strings.TrimSpace(q.ProviderQuoteRef) == "" {
			return fmt.Errorf("custom_quote requires provider_quote_ref")
		}
	default:
		return fmt.Errorf("unsupported pricing model %q", q.PricingModel)
	}
	return nil
}

func validLabel(value string) bool {
	return value != "" && len(value) <= 64 && strings.TrimSpace(value) == value
}

func (q Quote) requireAmount() error {
	if q.Amount == nil {
		return fmt.Errorf("%s quote requires amount", q.PricingModel)
	}
	if err := q.Amount.Validate(); err != nil {
		return fmt.Errorf("invalid quote amount: %w", err)
	}
	return nil
}
