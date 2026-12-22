package providerhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerconfig"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/purchase"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerruntime"
)

func TestProviderDiscoverAndPurchase(t *testing.T) {
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		if r.URL.Path=="/catalog" { _=json.NewEncoder(w).Encode(map[string]any{"offers":[]purchase.Offer{{ID:"o1",ProductID:"vm",Available:true}}}); return }
		if r.URL.Path=="/orders" { _=json.NewEncoder(w).Encode(purchase.Order{ID:"order-1",Status:purchase.OrderAccepted}); return }
		http.NotFound(w,r)
	}))
	defer server.Close()
	cfg:=providerconfig.Config{SchemaVersion:"1",Provider:providerconfig.Provider{ID:"demo",Name:"Demo"},API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(0)}}
	// httptest may bind IPv4/IPv6 loopback; use the parsed host as allow-list.
	cfg.API.AllowedHosts=[]string{"127.0.0.1"}
	cfg.API.Timeout=providerconfig.Duration(5e9)
	cfg.Operations=map[string]providerconfig.Operation{
		"discover":{Effect:"read",Method:"GET",Path:"/catalog",QueryParameter:"request"},
		"purchase":{Effect:"write",Method:"POST",Path:"/orders"},
	}
	provider,err:=New(cfg,providerruntime.New(server.Client())); if err!=nil { t.Fatal(err) }
	req:=purchase.Request{Category:"compute",Requirements:map[string]json.RawMessage{"region":json.RawMessage(`"test"`)},Quantity:1,IdempotencyKey:"k"}
	offers,err:=provider.Discover(context.Background(),req); if err!=nil { t.Fatal(err) }
	if len(offers)!=1 || offers[0].ProviderID!="demo" { t.Fatalf("unexpected offers: %+v",offers) }
	order,err:=provider.Purchase(context.Background(),req,offers[0]); if err!=nil { t.Fatal(err) }
	if order.ID!="order-1" || order.ProviderID!="demo" { t.Fatalf("unexpected order: %+v",order) }
}
