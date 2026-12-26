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

type BatchRenewalRequest struct {
	ProviderID string `json:"provider_id"`
	ResourceIDs []string `json:"resource_ids"`
	Period RenewalPeriod `json:"period"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (r BatchRenewalRequest) Validate() error {
	if strings.TrimSpace(r.ProviderID) == "" || strings.TrimSpace(r.IdempotencyKey) == "" {
		return errors.New("provider_id and idempotency_key are required")
	}
	if len(r.ResourceIDs) == 0 || len(r.ResourceIDs) > 20 {
		return errors.New("resource_ids must contain between 1 and 20 resources")
	}
	seen := make(map[string]struct{}, len(r.ResourceIDs))
	for _, id := range r.ResourceIDs {
		if strings.TrimSpace(id) == "" || strings.TrimSpace(id) != id {
			return errors.New("resource_ids must contain non-empty trimmed values")
		}
		if _, exists := seen[id]; exists {
			return errors.New("resource_ids must not contain duplicates")
		}
		seen[id] = struct{}{}
	}
	if r.Period.Unit != "day" || r.Period.Count < 1 || r.Period.Count > 360 {
		return errors.New("period must specify between 1 and 360 days")
	}
	return nil
}

type BatchRenewalResult struct {
	RenewalID string `json:"renewal_id"`
	ProviderOrderID string `json:"provider_order_id"`
	Amount json.RawMessage `json:"amount,omitempty"`
	TotalCount int `json:"total_count"`
	SuccessCount int `json:"success_count"`
	FailCount int `json:"fail_count"`
	Results []json.RawMessage `json:"results,omitempty"`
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

type WorkflowSchemaProvider interface {
	WorkflowSchema(operationName string) (json.RawMessage, error)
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
