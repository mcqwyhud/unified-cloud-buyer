package toolhandler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/mcqwyhud/unified-service-tool/internal/catalog"
	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
)

type Handler struct { purchases *purchase.Service; registry *catalog.Registry }

func New(purchases *purchase.Service, registries ...*catalog.Registry) (*Handler,error) {
	if purchases==nil { return nil,errors.New("purchase service is required") }
	handler:=&Handler{purchases:purchases}
	if len(registries)>0 { handler.registry=registries[0] }
	return handler,nil
}


// ToolIDs returns the stable tool identifiers supported by this handler.
func (h *Handler) ToolIDs() []string { return RegisteredToolIDs() }

// Call is the protocol-neutral entry point used by CLI and future MCP adapters.
func (h *Handler) Call(ctx context.Context,name string,input json.RawMessage)(any,error) {
	switch name {
	case ToolPurchase:
		var request purchase.Request
		if err:=decode(input,&request); err!=nil { return nil,err }
		if request.CapabilityID!="" {
			if h.registry==nil { return nil,errors.New("capability registry is not configured") }
			attributes:=map[string]any{}
			for key,raw:=range request.Requirements { var value any; if err:=json.Unmarshal(raw,&value); err!=nil{return nil,fmt.Errorf("decode requirement %s: %w",key,err)}; attributes[key]=value }
			if err:=h.registry.Validate(request.CapabilityID,request.CapabilityVersion,attributes); err!=nil{return nil,fmt.Errorf("validate purchase requirements: %w",err)}
		}
		return h.purchases.Purchase(ctx,request)
	case ToolPurchaseGet:
		var request struct { IdempotencyKey string `json:"idempotency_key"` }
		if err:=decode(input,&request); err!=nil{return nil,err}
		return h.purchases.GetPurchase(ctx,request.IdempotencyKey)
	case ToolResourceRenewGet:
		var request struct { IdempotencyKey string `json:"idempotency_key"` }
		if err:=decode(input,&request); err!=nil{return nil,err}
		return h.purchases.GetRenewal(ctx,request.IdempotencyKey)
	case ToolResourceReleaseGet:
		var request struct { IdempotencyKey string `json:"idempotency_key"` }
		if err:=decode(input,&request); err!=nil{return nil,err}
		return h.purchases.GetRelease(ctx,request.IdempotencyKey)
	case ToolProviderSchema:
		var request struct {
			ProviderID string `json:"provider_id"`
			Operation string `json:"operation"`
		}
		if err := decode(input, &request); err != nil { return nil, err }
		schema, err := h.purchases.WorkflowSchema(request.ProviderID, request.Operation)
		if err != nil { return nil, err }
		available := len(schema) > 0 && string(schema) != "null"
		return map[string]any{
			"provider_id": request.ProviderID,
			"operation": request.Operation,
			"schema_version": "1.0",
			"schema_available": available,
			"input_schema": schema,
		}, nil
	case ToolProviderCall:
		var request struct {
			ProviderID string          `json:"provider_id"`
			Operation  string          `json:"operation"`
			Input      json.RawMessage `json:"input,omitempty"`
		}
		if err := decode(input, &request); err != nil { return nil, err }
		return h.purchases.CallWorkflow(ctx, request.ProviderID, request.Operation, request.Input)
	case ToolProviderExecute:
		var request struct {
			ProviderID string          `json:"provider_id"`
			Operation string           `json:"operation"`
			IdempotencyKey string      `json:"idempotency_key"`
			Input json.RawMessage      `json:"input,omitempty"`
		}
		if err := decode(input, &request); err != nil { return nil, err }
		return h.purchases.ExecuteWorkflow(ctx, request.ProviderID, request.Operation, request.IdempotencyKey, request.Input)
	case ToolResourceGet:
		var request struct { ProviderID string `json:"provider_id"`; ResourceID string `json:"resource_id"` }
		if err:=decode(input,&request); err!=nil{return nil,err}
		return h.purchases.GetResource(ctx,request.ProviderID,request.ResourceID)
	case ToolResourceRenew:
		var request purchase.RenewalRequest
		if err:=decode(input,&request); err!=nil { return nil,err }
		return h.purchases.Renew(ctx,request)
	case ToolResourceRenewBatch:
		var request purchase.BatchRenewalRequest
		if err:=decode(input,&request); err!=nil { return nil,err }
		return h.purchases.RenewBatch(ctx,request)
	case ToolResourceRelease:
		var request purchase.ReleaseRequest
		if err:=decode(input,&request); err!=nil { return nil,err }
		return h.purchases.Release(ctx,request)
	default:
		return nil,fmt.Errorf("unknown tool %q",name)
	}
}

func decode(input []byte,target any) error {
	if len(input)==0 { return errors.New("tool input is required") }
	decoder:=json.NewDecoder(bytes.NewReader(input))
	decoder.DisallowUnknownFields()
	if err:=decoder.Decode(target); err!=nil { return fmt.Errorf("decode tool input: %w",err) }
	var extra any
	if err:=decoder.Decode(&extra); err!=io.EOF { if err==nil { return errors.New("tool input must contain one JSON value") }; return fmt.Errorf("decode trailing tool input: %w",err) }
	return nil
}
