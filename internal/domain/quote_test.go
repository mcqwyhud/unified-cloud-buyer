package domain

import (
	"testing"
	"time"
)

func TestQuoteValidation(t *testing.T) {
	now := time.Date(2026, 12, 22, 8, 0, 0, 0, time.UTC)
	expiry := now.Add(time.Hour)
	amount, _ := NewMoney("12.50", "USD")

	tests := []struct {
		name string
		quote Quote
		ok   bool
	}{
		{"one time", Quote{ID: "q1", OfferID: "o1", PricingModel: PricingOneTime, Amount: &amount, QuotedAt: now}, true},
		{"recurring", Quote{ID: "q2", OfferID: "o1", PricingModel: PricingRecurring, Amount: &amount, BillingPeriod: "month", QuotedAt: now}, true},
		{"usage", Quote{ID: "q3", OfferID: "o1", PricingModel: PricingUsageBased, Amount: &amount, UsageUnit: "GiB", QuotedAt: now}, true},
		{"custom", Quote{ID: "q4", OfferID: "o1", PricingModel: PricingCustom, QuotedAt: now, ProviderQuoteRef: "provider-q4"}, true},
		{"missing amount", Quote{ID: "q5", OfferID: "o1", PricingModel: PricingOneTime, QuotedAt: now}, false},
		{"missing period", Quote{ID: "q6", OfferID: "o1", PricingModel: PricingRecurring, Amount: &amount, QuotedAt: now}, false},
		{"missing usage unit", Quote{ID: "q7", OfferID: "o1", PricingModel: PricingUsageBased, Amount: &amount, QuotedAt: now}, false},
		{"unknown model", Quote{ID: "q8", OfferID: "o1", PricingModel: "hourly-ish", Amount: &amount, QuotedAt: now}, false},
		{"expiry not after quote", Quote{ID: "q9", OfferID: "o1", PricingModel: PricingOneTime, Amount: &amount, QuotedAt: now, ExpiresAt: &now}, false},
		{"valid expiry", Quote{ID: "q10", OfferID: "o1", PricingModel: PricingOneTime, Amount: &amount, QuotedAt: now, ExpiresAt: &expiry}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.quote.Validate()
			if (err == nil) != tt.ok {
				t.Fatalf("Validate() error = %v, want success %v", err, tt.ok)
			}
		})
	}
}
