package purchase

import (
	"context"
	"testing"
)

type releaseTestProvider struct{ releases int }
func (*releaseTestProvider) ID() string { return "test" }
func (*releaseTestProvider) Discover(context.Context, Request) ([]Offer,error) { return nil,nil }
func (*releaseTestProvider) Purchase(context.Context, Request, Offer) (Order,error) { return Order{},nil }
func (*releaseTestProvider) GetResource(_ context.Context,id string)(Resource,error) { return Resource{ID:id,ProviderID:"test",Status:"active"},nil }
func (*releaseTestProvider) Renew(context.Context,RenewalRequest,Resource)(Renewal,error) { return Renewal{},nil }
func (p *releaseTestProvider) Release(_ context.Context,req ReleaseRequest,res Resource)(Release,error) {
	p.releases++
	return Release{ID:req.IdempotencyKey,ProviderID:"test",ResourceID:res.ID,Status:OrderFulfilled},nil
}

func TestReleaseUsesIdempotencyAndExactResource(t *testing.T) {
	provider:=&releaseTestProvider{}
	service,err:=NewService(provider); if err!=nil { t.Fatal(err) }
	req:=ReleaseRequest{ProviderID:"test",ResourceID:"resource-1",IdempotencyKey:"release-once"}
	first,err:=service.Release(context.Background(),req); if err!=nil { t.Fatal(err) }
	second,err:=service.Release(context.Background(),req); if err!=nil { t.Fatal(err) }
	if provider.releases!=1 { t.Fatalf("release called %d times, want 1",provider.releases) }
	if first.Release.ResourceID!="resource-1" || second.Release.ResourceID!="resource-1" { t.Fatalf("unexpected results: %+v %+v",first,second) }
	status,err:=service.GetRelease(context.Background(),req.IdempotencyKey); if err!=nil { t.Fatal(err) }
	if status.Status!="fulfilled" || status.Result==nil { t.Fatalf("unexpected release status: %+v",status) }
}

func TestReleaseRejectsInactiveResourceBeforeWrite(t *testing.T) {
	provider:=&releaseTestProvider{}
	service,_:=NewService(provider)
	providerResourceStatus := "deleted"
	_ = providerResourceStatus
	// A dedicated provider below returns an inactive resource.
	inactive:=inactiveReleaseProvider{releaseTestProvider:provider}
	service,_=NewService(inactive)
	_,err:=service.Release(context.Background(),ReleaseRequest{ProviderID:"test",ResourceID:"resource-2",IdempotencyKey:"release-inactive"})
	if err==nil { t.Fatal("expected inactive resource rejection") }
	if provider.releases!=0 { t.Fatal("release must not be called for inactive resources") }
}

type inactiveReleaseProvider struct{ *releaseTestProvider }
func (*inactiveReleaseProvider) GetResource(_ context.Context,id string)(Resource,error) { return Resource{ID:id,ProviderID:"test",Status:"deleted"},nil }
