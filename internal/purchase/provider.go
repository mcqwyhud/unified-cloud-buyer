package purchase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

type Provider interface {
	ID() string
	Discover(ctx context.Context, req Request) ([]Offer, error)
	Purchase(ctx context.Context, req Request, offer Offer) (Order, error)
}

var ErrProviderRejected = errors.New("provider definitively rejected the operation")

type OrderStatus string

const (
	OrderAccepted OrderStatus = "accepted"
	OrderProvisioning OrderStatus = "provisioning"
	OrderFulfilled OrderStatus = "fulfilled"
	OrderRejected OrderStatus = "rejected"
	OrderResultUnknown OrderStatus = "result_unknown"
)

type Order struct {
	ID string `json:"id"`
	ProviderID string `json:"provider_id"`
	ProviderOrderID string `json:"provider_order_id,omitempty"`
	Status OrderStatus `json:"status"`
	Resources []Resource `json:"resources,omitempty"`
}

type Resource struct {
	ID string `json:"id"`
	ProviderID string `json:"provider_id"`
	Category string `json:"category"`
	Status string `json:"status,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
	Renewable bool `json:"renewable"`
	Attributes map[string]json.RawMessage `json:"attributes,omitempty"`
}

type RenewalRequest struct {
	ProviderID string `json:"provider_id"`
	ResourceID string `json:"resource_id"`
	Period RenewalPeriod `json:"period"`
	IdempotencyKey string `json:"idempotency_key"`
}
type RenewalPeriod struct { Unit string `json:"unit"`; Count int `json:"count"` }
type Renewal struct {
	ID string `json:"id"`
	ProviderID string `json:"provider_id"`
	ProviderOrderID string `json:"provider_order_id,omitempty"`
	Status OrderStatus `json:"status"`
	Resource Resource `json:"resource"`
	PreviousExpiresAt string `json:"previous_expires_at,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

type ReleaseRequest struct {
	ProviderID string `json:"provider_id"`
	ResourceID string `json:"resource_id"`
	IdempotencyKey string `json:"idempotency_key"`
}
type Release struct {
	ID string `json:"id"`
	ProviderID string `json:"provider_id"`
	ResourceID string `json:"resource_id"`
	Status OrderStatus `json:"status"`
}

type ResourceLifecycleProvider interface {
	GetResource(ctx context.Context, resourceID string) (Resource, error)
	Renew(ctx context.Context, request RenewalRequest, resource Resource) (Renewal, error)
}
type WorkflowCaller interface {
	CallWorkflow(ctx context.Context, operationName string, input json.RawMessage) (json.RawMessage, error)
}

// WorkflowExecutor exposes explicitly configured, non-destructive write workflows.
// Calls are made through Service.ExecuteWorkflow so their outcomes are idempotently recorded.
type WorkflowExecutor interface {
	ValidateWorkflow(operationName string, input json.RawMessage) error
	ExecuteWorkflow(ctx context.Context, operationName string, input json.RawMessage) (json.RawMessage, error)
}

type ResourceReleaser interface {
	Release(ctx context.Context, request ReleaseRequest, resource Resource) (Release, error)
}

func (r RenewalRequest) Validate() error {
	if strings.TrimSpace(r.ProviderID)=="" || strings.TrimSpace(r.ResourceID)=="" { return errors.New("provider_id and resource_id are required") }
	if strings.TrimSpace(r.IdempotencyKey)=="" { return errors.New("idempotency_key is required") }
	switch r.Period.Unit { case "day","month","year": default: return errors.New("period.unit must be day, month, or year") }
	if r.Period.Count<1 || r.Period.Count>120 { return errors.New("period.count must be between 1 and 120") }
	return nil
}
func (r ReleaseRequest) Validate() error {
	if strings.TrimSpace(r.ProviderID)=="" || strings.TrimSpace(r.ResourceID)=="" { return errors.New("provider_id and resource_id are required") }
	if strings.TrimSpace(r.IdempotencyKey)=="" { return errors.New("idempotency_key is required") }
	return nil
}
