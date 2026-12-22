package domain

import (
	"encoding/json"
	"testing"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name, amount, currency, want string
		ok                           bool
	}{
		{"integer", "12", "USD", "12", true},
		{"fraction", "12.3400", "USD", "12.34", true},
		{"zero", "0.00", "EUR", "0", true},
		{"leading zero", "01", "USD", "", false},
		{"negative", "-1", "USD", "", false},
		{"exponent", "1e3", "USD", "", false},
		{"empty fraction", "1.", "USD", "", false},
		{"whitespace", " 1", "USD", "", false},
		{"lowercase currency", "1", "usd", "", false},
		{"bad currency length", "1", "US", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewMoney(tt.amount, tt.currency)
			if (err == nil) != tt.ok {
				t.Fatalf("NewMoney() error = %v, want success %v", err, tt.ok)
			}
			if err == nil && got.Amount() != tt.want {
				t.Fatalf("amount = %q, want %q", got.Amount(), tt.want)
			}
		})
	}
}

func TestMoneyJSONRoundTrip(t *testing.T) {
	want, _ := NewMoney("10.500", "USD")
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Money
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Amount() != "10.5" || got.Currency() != "USD" {
		t.Fatalf("unexpected round trip: %#v", got)
	}
	if err := json.Unmarshal([]byte(`{"amount":"-1","currency":"USD"}`), &got); err == nil {
		t.Fatal("expected invalid JSON money to fail")
	}
}
