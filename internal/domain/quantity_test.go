package domain

import (
	"encoding/json"
	"testing"
)

func TestNewQuantity(t *testing.T) {
	tests := []struct {
		name, value, unit string
		ok                bool
	}{
		{"integer", "4", "instance", true},
		{"fraction", "1.2500", "GiB", true},
		{"small fraction", "0.01", "requests", true},
		{"zero", "0", "instance", false},
		{"negative", "-1", "GiB", false},
		{"leading zero", "01", "GiB", false},
		{"missing unit", "1", "", false},
		{"unit whitespace", "1", " GiB", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewQuantity(tt.value, tt.unit)
			if (err == nil) != tt.ok {
				t.Fatalf("NewQuantity() error = %v, want success %v", err, tt.ok)
			}
			if err == nil && got.Unit() != tt.unit {
				t.Fatalf("unit = %q, want %q", got.Unit(), tt.unit)
			}
		})
	}
}

func TestQuantityJSONRoundTrip(t *testing.T) {
	want, _ := NewQuantity("2.000", "license")
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Quantity
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Value() != "2" || got.Unit() != "license" {
		t.Fatalf("unexpected round trip: %#v", got)
	}
}
