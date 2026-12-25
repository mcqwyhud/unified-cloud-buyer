package purchase

import (
	"encoding/json"
	"errors"
	"testing"
)

func request() Request {
	return Request{Category:"compute.virtual-machine", Requirements:map[string]json.RawMessage{"cpu_cores":json.RawMessage("4")}, Quantity:1, IdempotencyKey:"request-1"}
}

func offer(id, provider, amount, currency, period string) Offer {
	return Offer{ID:id, ProviderID:provider, ProductID:"product-"+id, Available:true, Price:&Price{Amount:amount,Currency:currency,Period:period}}
}

func TestSelectOfferBestMatchUsesFirstEligible(t *testing.T) {
	req:=request()
	got,err:=SelectOffer(req,[]Offer{{ID:"offline",ProviderID:"a",ProductID:"p0",Available:false},offer("first","a","12","USD","month"),offer("second","b","8","USD","month")})
	if err!=nil { t.Fatal(err) }
	if got.ID!="first" { t.Fatalf("got %q, want first",got.ID) }
}

func TestSelectOfferLowestPriceUsesExactDecimal(t *testing.T) {
	req:=request(); req.Selection.Strategy=StrategyLowestPrice
	got,err:=SelectOffer(req,[]Offer{offer("a","a","10.20","USD","month"),offer("b","b","10.2","USD","month"),offer("c","c","10.19","USD","month")})
	if err!=nil { t.Fatal(err) }
	if got.ID!="c" { t.Fatalf("got %q, want c",got.ID) }
}

func TestSelectOfferEnforcesProviderAndPriceConstraints(t *testing.T) {
	req:=request(); req.Constraints.Providers=[]string{"b","c"}; req.Constraints.MaxPrice=&PriceLimit{Amount:"10",Currency:"USD",Period:"month"}
	got,err:=SelectOffer(req,[]Offer{offer("too-expensive","b","10.01","USD","month"),offer("wrong-provider","a","1","USD","month"),offer("eligible","c","9.99","USD","month")})
	if err!=nil { t.Fatal(err) }
	if got.ID!="eligible" { t.Fatalf("got %q, want eligible",got.ID) }
}

func TestSelectOfferUnknownPriceDoesNotPassMaxPrice(t *testing.T) {
	req:=request(); req.Constraints.MaxPrice=&PriceLimit{Amount:"10",Currency:"USD",Period:"month"}
	_,err:=SelectOffer(req,[]Offer{{ID:"unknown",ProviderID:"a",ProductID:"p",Available:true}})
	if !errors.Is(err,ErrNoEligibleOffers) { t.Fatalf("got %v, want ErrNoEligibleOffers",err) }
}

func TestSelectOfferRejectsIncomparablePrices(t *testing.T) {
	req:=request(); req.Selection.Strategy=StrategyLowestPrice
	_,err:=SelectOffer(req,[]Offer{offer("usd","a","10","USD","month"),offer("eur","b","8","EUR","month")})
	if !errors.Is(err,ErrUncomparablePrice) { t.Fatalf("got %v, want ErrUncomparablePrice",err) }
}

func TestSelectOfferRejectsUnpricedCandidateForLowestPrice(t *testing.T) {
	req:=request(); req.Selection.Strategy=StrategyLowestPrice
	_,err:=SelectOffer(req,[]Offer{offer("priced","a","10","USD","month"),{ID:"unpriced",ProviderID:"b",ProductID:"p",Available:true}})
	if !errors.Is(err,ErrUncomparablePrice) { t.Fatalf("got %v, want ErrUncomparablePrice",err) }
}

func TestRequestValidation(t *testing.T) {
	req:=request(); req.Constraints.Providers=[]string{"a"}; req.Constraints.ExcludedProviders=[]string{"a"}
	if err:=req.Validate(); err==nil { t.Fatal("expected conflicting provider constraint") }
}
