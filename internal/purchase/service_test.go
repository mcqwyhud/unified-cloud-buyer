package purchase

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
)

type fakeProvider struct {
	id        string
	offers    []Offer
	discoverErr error
	purchaseErr error
	order     Order
	discoverCalls int
	purchaseCalls int
	mu sync.Mutex
}

func (p *fakeProvider) ID() string { return p.id }
func (p *fakeProvider) Discover(_ context.Context, _ Request) ([]Offer, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.discoverCalls++
	return p.offers, p.discoverErr
}
func (p *fakeProvider) Purchase(_ context.Context, _ Request, _ Offer) (Order, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.purchaseCalls++
	return p.order, p.purchaseErr
}

func validRequest(category, key string) Request {
	return Request{
		Category: category,
		Requirements: map[string]json.RawMessage{"region": json.RawMessage(`"us"`)},
		Quantity: 1,
		IdempotencyKey: key,
	}
}

func TestServicePurchaseAcrossCategoriesAndIdempotency(t *testing.T) {
	cases := []struct{ category, key string }{
		{"compute", "compute-1"}, {"network", "network-1"}, {"storage", "storage-1"},
	}
	for _, tc := range cases {
		t.Run(tc.category, func(t *testing.T) {
			provider := &fakeProvider{id: "fake", offers: []Offer{{
				ID: "offer-1", ProviderID: "fake", ProductID: tc.category + "-small", Available: true,
			}}, order: Order{ID: "order-1", Status: OrderFulfilled}}
			service, err := NewService(provider)
			if err != nil { t.Fatal(err) }
			req := validRequest(tc.category, tc.key)
			first, err := service.Purchase(context.Background(), req)
			if err != nil { t.Fatal(err) }
			second, err := service.Purchase(context.Background(), req)
			if err != nil { t.Fatal(err) }
			if first.Order.ID != second.Order.ID || first.PurchaseID != tc.key {
				t.Fatalf("unexpected idempotent result: first=%+v second=%+v", first, second)
			}
			if provider.purchaseCalls != 1 { t.Fatalf("purchase called %d times", provider.purchaseCalls) }
		})
	}
}

func TestServiceProviderWhitelistAndSelection(t *testing.T) {
	slow := &fakeProvider{id: "slow", offers: []Offer{{ID:"s", ProviderID:"slow", ProductID:"p", Available:true}}}
	fast := &fakeProvider{id: "fast", offers: []Offer{{ID:"f", ProviderID:"fast", ProductID:"p", Available:true}}}
	service, err := NewService(slow, fast)
	if err != nil { t.Fatal(err) }
	req := validRequest("compute", "allow-fast")
	req.Constraints.Providers = []string{"fast"}
	result, err := service.Purchase(context.Background(), req)
	if err != nil { t.Fatal(err) }
	if result.SelectedOffer.ProviderID != "fast" { t.Fatalf("selected %q", result.SelectedOffer.ProviderID) }
	if slow.discoverCalls != 0 || fast.purchaseCalls != 1 { t.Fatal("provider constraints were not enforced") }
}

func TestServicePartialDiscoveryFailureStillPurchases(t *testing.T) {
	broken := &fakeProvider{id:"broken", discoverErr:errors.New("offline")}
	working := &fakeProvider{id:"working", offers:[]Offer{{ID:"o", ProviderID:"working", ProductID:"p", Available:true}}}
	service, _ := NewService(broken, working)
	result, err := service.Purchase(context.Background(), validRequest("network", "partial"))
	if err != nil { t.Fatal(err) }
	if result.Order.ProviderID != "working" { t.Fatalf("unexpected provider: %+v", result.Order) }
}

func TestServiceAllDiscoveryFailuresAreReturned(t *testing.T) {
	provider := &fakeProvider{id:"offline", discoverErr:errors.New("offline")}
	service, _ := NewService(provider)
	_, err := service.Purchase(context.Background(), validRequest("storage", "all-fail"))
	if err == nil || !errors.Is(err, provider.discoverErr) { t.Fatalf("expected discovery error, got %v", err) }
}

func TestServicePurchaseErrorDoesNotFallback(t *testing.T) {
	failure := errors.New("purchase rejected")
	first := &fakeProvider{id:"first", offers:[]Offer{{ID:"a", ProviderID:"first", ProductID:"p", Available:true}}, purchaseErr:failure}
	second := &fakeProvider{id:"second", offers:[]Offer{{ID:"b", ProviderID:"second", ProductID:"p", Available:true}}}
	service, _ := NewService(first, second)
	_, err := service.Purchase(context.Background(), validRequest("compute", "no-fallback"))
	if !errors.Is(err, failure) { t.Fatalf("expected purchase error, got %v", err) }
	if first.purchaseCalls != 1 || second.purchaseCalls != 0 { t.Fatal("service attempted an unsafe provider fallback") }
	_, retryErr := service.Purchase(context.Background(), validRequest("compute", "no-fallback"))
	if !errors.Is(retryErr, failure) || first.purchaseCalls != 1 {
		t.Fatal("provider error was not cached; retry could duplicate an uncertain order")
	}
}

func TestServiceCachesUnknownResult(t *testing.T) {
	provider := &fakeProvider{id:"fake", offers:[]Offer{{ID:"o", ProviderID:"fake", ProductID:"p", Available:true}}, order:Order{Status:OrderResultUnknown}}
	service, _ := NewService(provider)
	req := validRequest("compute", "unknown")
	first, err := service.Purchase(context.Background(), req)
	if err != nil { t.Fatal(err) }
	second, err := service.Purchase(context.Background(), req)
	if err != nil { t.Fatal(err) }
	if first.Order.Status != OrderResultUnknown || second.Order.Status != OrderResultUnknown || provider.purchaseCalls != 1 {
		t.Fatal("unknown result was not protected from duplicate submission")
	}
}

func TestServiceRejectsIdempotencyKeyReuse(t *testing.T) {
	provider := &fakeProvider{id:"fake", offers:[]Offer{{ID:"o", ProviderID:"fake", ProductID:"p", Available:true}}}
	service, _ := NewService(provider)
	req := validRequest("compute", "same-key")
	if _, err := service.Purchase(context.Background(), req); err != nil { t.Fatal(err) }
	changed := validRequest("network", "same-key")
	if _, err := service.Purchase(context.Background(), changed); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}
}

func TestServiceValidatesBeforeProviderCalls(t *testing.T) {
	provider := &fakeProvider{id:"fake"}
	service, _ := NewService(provider)
	_, err := service.Purchase(context.Background(), Request{})
	if err == nil { t.Fatal("expected validation error") }
	if provider.discoverCalls != 0 || provider.purchaseCalls != 0 { t.Fatal("provider called for invalid request") }
}

func TestServiceHonorsCanceledContext(t *testing.T) {
	provider := &fakeProvider{id:"fake"}
	service, _ := NewService(provider)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := service.Purchase(ctx, validRequest("compute", "canceled"))
	if !errors.Is(err, context.Canceled) { t.Fatalf("expected cancellation, got %v", err) }
	if provider.discoverCalls != 0 { t.Fatal("provider called after cancellation") }
}

func TestNewServiceRejectsDuplicateProviderIDs(t *testing.T) {
	_, err := NewService(&fakeProvider{id:"same"}, &fakeProvider{id:"same"})
	if !errors.Is(err, ErrDuplicateProvider) { t.Fatalf("expected duplicate provider error, got %v", err) }
}


type fakeLifecycleProvider struct {
	fakeProvider
	resource Resource
	renewal Renewal
	renewErr error
	renewCalls int
}
func (p *fakeLifecycleProvider) GetResource(_ context.Context,id string)(Resource,error) { r:=p.resource; if r.ID=="" { r.ID=id }; return r,nil }
func (p *fakeLifecycleProvider) Renew(_ context.Context,_ RenewalRequest,r Resource)(Renewal,error) { p.renewCalls++; if p.renewal.Resource.ID=="" { p.renewal.Resource=r }; return p.renewal,p.renewErr }

func TestServiceRenewIsIdempotentAndTargetsExistingResource(t *testing.T) {
	provider:=&fakeLifecycleProvider{fakeProvider:fakeProvider{id:"cloud"},resource:Resource{ID:"vm-123",ProviderID:"cloud",Status:"active",Renewable:true,ExpiresAt:"2027-01-01T00:00:00Z"},renewal:Renewal{ID:"renew-1",Status:OrderFulfilled,ExpiresAt:"2027-02-01T00:00:00Z"}}
	service,err:=NewService(provider); if err!=nil { t.Fatal(err) }
	req:=RenewalRequest{ProviderID:"cloud",ResourceID:"vm-123",Period:RenewalPeriod{Unit:"month",Count:1},IdempotencyKey:"vm-123-2027-01"}
	first,err:=service.Renew(context.Background(),req); if err!=nil { t.Fatal(err) }
	second,err:=service.Renew(context.Background(),req); if err!=nil { t.Fatal(err) }
	if first.Renewal.ExpiresAt!=second.Renewal.ExpiresAt || provider.renewCalls!=1 { t.Fatalf("renewal was duplicated: calls=%d",provider.renewCalls) }
	if first.Renewal.Resource.ID!="vm-123" || first.Renewal.PreviousExpiresAt=="" { t.Fatal("renewal did not retain resource identity and previous expiry") }
}

func TestServiceRenewRejectsNonRenewableResource(t *testing.T) {
	provider:=&fakeLifecycleProvider{fakeProvider:fakeProvider{id:"cloud"},resource:Resource{ID:"vm-123",ProviderID:"cloud",Status:"active",Renewable:false}}
	service,_:=NewService(provider)
	_,err:=service.Renew(context.Background(),RenewalRequest{ProviderID:"cloud",ResourceID:"vm-123",Period:RenewalPeriod{Unit:"month",Count:1},IdempotencyKey:"renew-1"})
	if err==nil { t.Fatal("expected non-renewable resource rejection") }
	if provider.renewCalls!=0 { t.Fatal("provider renewal was called for non-renewable resource") }
}

func TestServiceRenewUnknownOutcomeIsNotRepeated(t *testing.T) {
	provider:=&fakeLifecycleProvider{fakeProvider:fakeProvider{id:"cloud"},resource:Resource{ID:"vm-123",ProviderID:"cloud",Renewable:true},renewErr:errors.New("timeout")}
	service,_:=NewService(provider)
	req:=RenewalRequest{ProviderID:"cloud",ResourceID:"vm-123",Period:RenewalPeriod{Unit:"month",Count:1},IdempotencyKey:"renew-unknown"}
	if _,err:=service.Renew(context.Background(),req); !errors.Is(err,ErrPurchaseOutcomeUnknown) { t.Fatalf("expected unknown outcome, got %v",err) }
	if _,err:=service.Renew(context.Background(),req); !errors.Is(err,ErrPurchaseOutcomeUnknown) { t.Fatalf("expected cached unknown, got %v",err) }
	if provider.renewCalls!=1 { t.Fatalf("renew called %d times",provider.renewCalls) }
}

func TestServiceDefinitiveProviderRejectionIsCached(t *testing.T) {
	provider:=&fakeProvider{id:"fake",offers:[]Offer{{ID:"offer",ProviderID:"fake",ProductID:"vm",Available:true}},purchaseErr:ErrProviderRejected}
	service,_:=NewService(provider)
	req:=validRequest("compute","definitive-rejection")
	if _,err:=service.Purchase(context.Background(),req); !errors.Is(err,ErrProviderRejected) { t.Fatalf("expected definitive rejection, got %v",err) }
	if _,err:=service.Purchase(context.Background(),req); err==nil { t.Fatal("expected cached rejection") }
	if provider.purchaseCalls!=1 { t.Fatalf("provider was called %d times",provider.purchaseCalls) }
}

func TestRenewalFulfilledRequiresNewExpiry(t *testing.T) {
	provider:=&fakeLifecycleProvider{fakeProvider:fakeProvider{id:"cloud"},resource:Resource{ID:"vm-123",ProviderID:"cloud",Status:"active",Renewable:true,ExpiresAt:"2027-01-01T00:00:00Z"},renewal:Renewal{ID:"r",Status:OrderFulfilled}}
	service,_:=NewService(provider)
	result,err:=service.Renew(context.Background(),RenewalRequest{ProviderID:"cloud",ResourceID:"vm-123",Period:RenewalPeriod{Unit:"month",Count:1},IdempotencyKey:"renew-no-expiry"})
	if err!=nil { t.Fatal(err) }
	if result.Renewal.Status!=OrderResultUnknown { t.Fatalf("expected unknown without confirmed expiry, got %s",result.Renewal.Status) }
}
