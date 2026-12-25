package purchase

import (
	"encoding/json"
	"testing"
)

func TestPriceUnmarshalAcceptsJSONNumberWithoutFloatRounding(t *testing.T) {
	var offer Offer
	if err := json.Unmarshal([]byte(`{"id":"p","provider_id":"vultr","product_id":"plan","available":true,"price":{"amount":0.007,"currency":"USD","period":"hour"}}`), &offer); err != nil {
		t.Fatal(err)
	}
	if offer.Price == nil || offer.Price.Amount != "0.007" || offer.Price.Currency != "USD" || offer.Price.Period != "hour" {
		t.Fatalf("unexpected decoded price: %#v", offer.Price)
	}
}

func TestPriceUnmarshalKeepsStringAmount(t *testing.T) {
	var price Price
	if err := json.Unmarshal([]byte(`{"amount":"10.25","currency":"USD","period":"month"}`), &price); err != nil {
		t.Fatal(err)
	}
	if price.Amount != "10.25" { t.Fatalf("got %q, want 10.25", price.Amount) }
}

func TestPriceUnmarshalRejectsMissingAmount(t *testing.T) {
	var price Price
	if err := json.Unmarshal([]byte(`{"currency":"USD","period":"month"}`), &price); err == nil {
		t.Fatal("expected missing price amount to fail")
	}
}
