package providerhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"os"
	"path/filepath"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/catalog"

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

func TestProviderFiltersOffersAgainstProductCapability(t *testing.T) {
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		_ = json.NewEncoder(w).Encode(map[string]any{"offers":[]purchase.Offer{{ID:"o",ProductID:"vm-small",Available:true}}})
	}))
	defer server.Close()
	dir:=t.TempDir()
	if err:=os.WriteFile(filepath.Join(dir,"vm.yaml"),[]byte(`schema_version: "1"
id: compute.virtualization
version: "1.0.0"
properties: {region: {type: string}, vcpu: {type: integer}}
required: [region, vcpu]
`),0600); err!=nil { t.Fatal(err) }
	registry,err:=catalog.LoadRegistry(dir); if err!=nil { t.Fatal(err) }
	products:=catalog.ProductFile{SchemaVersion:"1",Products:[]catalog.Product{{ID:"vm-small",Category:"compute.virtual-machine",Name:"Small",Capabilities:[]catalog.ProductCapability{{ID:"compute.virtualization",Version:"1.0.0",Attributes:map[string]any{"region":"us","vcpu":2}}}}}}
	cfg:=providerconfig.Config{SchemaVersion:"1",Provider:providerconfig.Provider{ID:"demo",Name:"Demo"},API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(5e9)},Operations:map[string]providerconfig.Operation{"discover":{Effect:"read",Method:"GET",Path:"/catalog",QueryParameter:"request"}}}
	provider,err:=New(cfg,providerruntime.New(server.Client()),Options{Products:&products,Registry:registry}); if err!=nil { t.Fatal(err) }
	req:=purchase.Request{Category:"compute.virtual-machine",CapabilityID:"compute.virtualization",CapabilityVersion:"1.0.0",Requirements:map[string]json.RawMessage{"region":json.RawMessage(`"us"`)},Quantity:1,IdempotencyKey:"k"}
	offers,err:=provider.Discover(context.Background(),req); if err!=nil { t.Fatal(err) }
	if len(offers)!=1 || len(offers[0].Attributes)!=2 { t.Fatalf("unexpected offers: %+v",offers) }
	req.Requirements["region"]=json.RawMessage(`"eu"`)
	offers,err=provider.Discover(context.Background(),req); if err!=nil { t.Fatal(err) }
	if len(offers)!=0 { t.Fatalf("expected no matching offer, got %+v",offers) }
}
