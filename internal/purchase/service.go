package purchase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrDuplicateProvider = errors.New("duplicate provider id")
	ErrIdempotencyConflict = errors.New("idempotency key reused with a different request")
)

type Result struct {
	PurchaseID    string `json:"purchase_id"`
	SelectedOffer Offer  `json:"selected_offer"`
	Order         Order  `json:"order"`
}

// Service is the shared application service behind CLI and future tool adapters.
type Service struct {
	providers []Provider
	store IdempotencyStore
}

// NewService uses an in-memory store and is intended for tests and ephemeral development.
// Production callers must use NewServiceWithStore with a shared SQLiteStore.
func NewService(providers ...Provider) (*Service, error) {
	return NewServiceWithStore(newMemoryStore(), providers...)
}

func NewServiceWithStore(store IdempotencyStore, providers ...Provider) (*Service, error) {
	if store == nil { return nil, errors.New("idempotency store is required") }
	seen := make(map[string]struct{}, len(providers))
	for _, provider := range providers {
		if provider == nil || strings.TrimSpace(provider.ID()) == "" {
			return nil, errors.New("provider and provider id are required")
		}
		if _, exists := seen[provider.ID()]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateProvider, provider.ID())
		}
		seen[provider.ID()] = struct{}{}
	}
	return &Service{providers:append([]Provider(nil),providers...),store:store},nil
}

func (s *Service) Purchase(ctx context.Context, req Request) (Result, error) {
	if err := req.Validate(); err != nil { return Result{}, err }
	encoded, err := json.Marshal(req)
	if err != nil { return Result{}, fmt.Errorf("encode purchase request: %w", err) }
	sum := sha256.Sum256(encoded)
	hash := hex.EncodeToString(sum[:])
	record, claimed, err := s.store.Claim(ctx, req.IdempotencyKey, hash)
	if err != nil { return Result{}, err }
	if !claimed {
		switch record.Status {
		case "reserved","submitting": return Result{}, ErrPurchaseInProgress
		default:
			if record.CachedError != nil { return Result{}, record.CachedError }
			return decodeStoredResult(record)
		}
	}
	release := true
	defer func(){ if release { _ = s.store.Release(context.Background(), req.IdempotencyKey, record.OwnerToken) } }()
	if err := ctx.Err(); err != nil { return Result{}, err }

	allowed := make(map[string]struct{},len(req.Constraints.Providers))
	excluded := make(map[string]struct{},len(req.Constraints.ExcludedProviders))
	for _,id := range req.Constraints.Providers { allowed[id]=struct{}{} }
	for _,id := range req.Constraints.ExcludedProviders { excluded[id]=struct{}{} }
	var offers []Offer
	var discoveryErrors []error
	eligibleProviders := make(map[string]Provider)
	for _,provider := range s.providers {
		id:=provider.ID()
		if len(allowed)>0 { if _,ok:=allowed[id]; !ok { continue } }
		if _,ok:=excluded[id]; ok { continue }
		if err:=ctx.Err(); err!=nil { return Result{},err }
		found,discoverErr:=provider.Discover(ctx,req)
		if discoverErr!=nil { discoveryErrors=append(discoveryErrors,fmt.Errorf("discover provider %s: %w",id,discoverErr)); continue }
		eligibleProviders[id]=provider
		offers=append(offers,found...)
	}
	if len(offers)==0 && len(discoveryErrors)>0 { return Result{},errors.Join(discoveryErrors...) }
	selected,err:=SelectOffer(req,offers)
	if err!=nil {
		if len(discoveryErrors)>0 { return Result{},errors.Join(append(discoveryErrors,err)...)}
		return Result{},err
	}
	provider,ok:=eligibleProviders[selected.ProviderID]
	if !ok { return Result{},fmt.Errorf("selected offer references undiscovered provider %q",selected.ProviderID) }
	if err:=ctx.Err(); err!=nil { return Result{},err }

	// Persist submitting before the external side effect. A crash from this point
	// onward is treated as uncertain and can never trigger an automatic replay.
	if err:=s.store.MarkSubmitting(ctx,req.IdempotencyKey,record.OwnerToken); err!=nil { return Result{},err }
	release=false
	order,err:=provider.Purchase(ctx,req,selected)
	if err!=nil {
		wrapped:=fmt.Errorf("%w: provider %s: %w",ErrPurchaseOutcomeUnknown,provider.ID(),err)
		if c,ok:=s.store.(interface{ CompleteError(context.Context,string,string,string,error) error }); ok {
			_ = c.CompleteError(context.Background(),req.IdempotencyKey,record.OwnerToken,"result_unknown",wrapped)
		} else {
			_ = s.store.Complete(context.Background(),req.IdempotencyKey,record.OwnerToken,"result_unknown",nil,wrapped.Error())
		}
		return Result{},wrapped
	}
	if order.ProviderID=="" { order.ProviderID=provider.ID() }
	if order.Status=="" { order.Status=OrderResultUnknown }
	result:=Result{PurchaseID:req.IdempotencyKey,SelectedOffer:selected,Order:order}
	payload,err:=json.Marshal(result)
	if err!=nil {
		_ = s.store.Complete(context.Background(),req.IdempotencyKey,record.OwnerToken,"result_unknown",nil,"provider returned an order that could not be persisted")
		return Result{},fmt.Errorf("%w: unable to persist provider result",ErrPurchaseOutcomeUnknown)
	}
	status:=string(order.Status)
	switch status {
	case "accepted","provisioning","fulfilled","rejected","result_unknown":
	default: status="result_unknown"
	}
	if err:=s.store.Complete(context.Background(),req.IdempotencyKey,record.OwnerToken,status,payload,""); err!=nil {
		return Result{},fmt.Errorf("%w: persist purchase result: %v",ErrPurchaseOutcomeUnknown,err)
	}
	return result,nil
}
