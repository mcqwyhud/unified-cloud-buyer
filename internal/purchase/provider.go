package purchase

import (
	"context"
	"encoding/json"
)

// Provider exposes the same discovery and purchase contract for every product category.
// Category-specific fields remain data in Request.Requirements and Offer.Attributes.
type Provider interface {
	ID() string
	Discover(ctx context.Context, req Request) ([]Offer, error)
	Purchase(ctx context.Context, req Request, offer Offer) (Order, error)
}

type OrderStatus string

const (
	OrderAccepted       OrderStatus = "accepted"
	OrderProvisioning   OrderStatus = "provisioning"
	OrderFulfilled      OrderStatus = "fulfilled"
	OrderRejected       OrderStatus = "rejected"
	OrderResultUnknown  OrderStatus = "result_unknown"
)

type Order struct {
	ID              string     `json:"id"`
	ProviderID      string     `json:"provider_id"`
	ProviderOrderID string     `json:"provider_order_id,omitempty"`
	Status          OrderStatus `json:"status"`
	Resources       []Resource `json:"resources,omitempty"`
}

type Resource struct {
	ID         string                     `json:"id"`
	Category   string                     `json:"category"`
	Attributes map[string]json.RawMessage `json:"attributes,omitempty"`
}
