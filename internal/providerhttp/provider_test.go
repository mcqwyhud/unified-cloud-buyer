package providerhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"os"
	"path/filepath"

	"github.com/mcqwyhud/unified-service-tool/internal/catalog"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
	"github.com/mcqwyhud/unified-service-tool/internal/providerruntime"
)

func TestProviderDiscoverAndPurchase(t *testing.T) {
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		if r.URL.Path=="/catalog" { _=json.NewEncoder(w).Encode(map[string]any{"offers":[]purchase.Offer{{ID:"o1",ProductID:"vm",Available:true,Attributes:map[string]json.RawMessage{"region":json.RawMessage(`["test"]`)}}}}); return }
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

func TestProviderValidatesLiveOfferAttributesAgainstCapability(t *testing.T) {
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		_ = json.NewEncoder(w).Encode(map[string]any{"offers":[]purchase.Offer{{
			ID:"o",ProductID:"live-product-id",Available:true,
			Attributes:map[string]json.RawMessage{"region":json.RawMessage(`"us"`),"vcpu":json.RawMessage(`2`)},
		}}})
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
	cfg:=providerconfig.Config{SchemaVersion:"1",Provider:providerconfig.Provider{ID:"demo",Name:"Demo"},API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(5e9)},Operations:map[string]providerconfig.Operation{"discover":{Effect:"read",Method:"GET",Path:"/catalog",QueryParameter:"request"}}}
	provider,err:=New(cfg,providerruntime.New(server.Client()),Options{Registry:registry}); if err!=nil { t.Fatal(err) }
	req:=purchase.Request{Category:"compute.virtual-machine",CapabilityID:"compute.virtualization",CapabilityVersion:"1.0.0",Requirements:map[string]json.RawMessage{"region":json.RawMessage(`"us"`)},Quantity:1,IdempotencyKey:"k"}
	offers,err:=provider.Discover(context.Background(),req); if err!=nil { t.Fatal(err) }
	if len(offers)!=1 || offers[0].ProductID!="live-product-id" { t.Fatalf("unexpected live offers: %+v",offers) }
	req.Requirements["region"]=json.RawMessage(`"eu"`)
	offers,err=provider.Discover(context.Background(),req); if err!=nil { t.Fatal(err) }
	if len(offers)!=0 { t.Fatalf("expected no matching offer, got %+v",offers) }
}

func TestProviderDiscoverMergesConfiguredOfferEnrichment(t *testing.T) {
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		switch r.URL.Path {
		case "/plans":
			_ = json.NewEncoder(w).Encode(map[string]any{"offers":[]purchase.Offer{
				{ID:"1xCPU-2GB",ProductID:"1xCPU-2GB",Available:true,Attributes:map[string]json.RawMessage{"region":json.RawMessage(`"fi-hel1"`)}},
				{ID:"2xCPU-4GB",ProductID:"2xCPU-4GB",Available:true,Attributes:map[string]json.RawMessage{"region":json.RawMessage(`"fi-hel1"`)}},
			}})
		case "/prices":
			if r.URL.Query().Get("zone")!="fi-hel1" { t.Errorf("unexpected price zone: %q",r.URL.Query().Get("zone")) }
			_ = json.NewEncoder(w).Encode(map[string]any{"prices":map[string]any{
				"currency":"EUR",
				"zone":[]any{map[string]any{
					"name":"fi-hel1",
					"server_plan_1xCPU-2GB":map[string]any{"amount":1,"price":2.2321},
					"server_plan_2xCPU-4GB":map[string]any{"amount":1,"price":4.4642},
				}},
			}})
		default: http.NotFound(w,r)
		}
	}))
	defer server.Close()
	cfg:=providerconfig.Config{
		SchemaVersion:"1",
		Provider:providerconfig.Provider{ID:"demo",Name:"Demo"},
		API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(5e9)},
		Operations:map[string]providerconfig.Operation{
			"discover":{
				Effect:"read",Method:"GET",Path:"/plans",
				OfferEnrichments:[]providerconfig.OfferEnrichment{{
					Method:"GET",Path:"/prices",
					QueryTemplates:map[string]string{"zone":"{{request.parameters.zone}}"},
					ResponseMapping:map[string]string{
						"attributes.region":"request.parameters.zone",
						"price.amount":"response.prices.zone.0.server_plan_{{offer.product_id}}.price",
						"price.currency":"response.prices.currency",
					},
					ResponseDefaults:map[string]any{"price.period":"hour"},
				}},
			},
		},
	}
	provider,err:=New(cfg,providerruntime.New(server.Client())); if err!=nil { t.Fatal(err) }
	req:=purchase.Request{
		Category:"compute.virtual-machine",
		Requirements:map[string]json.RawMessage{"region":json.RawMessage(`"fi-hel1"`)},
		Parameters:map[string]json.RawMessage{"zone":json.RawMessage(`"fi-hel1"`)},
		Quantity:1,IdempotencyKey:"discover-price",
	}
	offers,err:=provider.Discover(context.Background(),req); if err!=nil { t.Fatal(err) }
	if len(offers)!=2 { t.Fatalf("expected two offers, got %+v",offers) }
	if offers[0].Price==nil || offers[0].Price.Amount!="2.2321" || offers[0].Price.Currency!="EUR" || offers[0].Price.Period!="hour" {
		t.Fatalf("unexpected first offer price: %+v",offers[0].Price)
	}
	if string(offers[0].Attributes["region"])!=`"fi-hel1"` { t.Fatalf("unexpected enriched region: %s",offers[0].Attributes["region"]) }
	if offers[1].Price==nil || offers[1].Price.Amount!="4.4642" { t.Fatalf("unexpected second offer price: %+v",offers[1].Price) }
}

func TestProviderResourceLookupAndRenewal(t *testing.T) {
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		switch r.URL.Path {
		case "/resources":
			_ = json.NewEncoder(w).Encode(map[string]any{"item":map[string]any{"resource_id":"vm-1","state":"active","renewable":true,"expires":"2027-01-01T00:00:00Z"}})
		case "/renewals":
			_ = json.NewEncoder(w).Encode(map[string]any{"renewal_id":"rn-1","state":"accepted","expires":"2027-02-01T00:00:00Z"})
		default: http.NotFound(w,r)
		}
	}))
	defer server.Close()
	cfg:=providerconfig.Config{SchemaVersion:"1",Provider:providerconfig.Provider{ID:"demo",Name:"Demo"},API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(5e9)},Operations:map[string]providerconfig.Operation{
		"resource_get":{Effect:"read",Method:"GET",Path:"/resources",QueryMapping:map[string]string{"id":"resource_id"},ResponseMapping:map[string]string{"id":"item.resource_id","status":"item.state","renewable":"item.renewable","expires_at":"item.expires"}},
		"renew":{Effect:"write",Method:"POST",Path:"/renewals",RequestMapping:map[string]string{"resource_id":"resource.id","period_unit":"request.period.unit","period_count":"request.period.count"},ResponseMapping:map[string]string{"id":"renewal_id","status":"state","expires_at":"expires"}},
	}}
	provider,err:=New(cfg,providerruntime.New(server.Client())); if err!=nil { t.Fatal(err) }
	resource,err:=provider.GetResource(context.Background(),"vm-1"); if err!=nil { t.Fatal(err) }
	if resource.ID!="vm-1" || !resource.Renewable { t.Fatalf("unexpected resource: %+v",resource) }
	renewal,err:=provider.Renew(context.Background(),purchase.RenewalRequest{ProviderID:"demo",ResourceID:"vm-1",Period:purchase.RenewalPeriod{Unit:"month",Count:1},IdempotencyKey:"renew-1"},resource)
	if err!=nil { t.Fatal(err) }
	if renewal.ID!="rn-1" || renewal.ExpiresAt!="2027-02-01T00:00:00Z" { t.Fatalf("unexpected renewal: %+v",renewal) }
}


func TestProviderResourceEnrichmentMergesConfiguredCollection(t *testing.T) {
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		switch r.URL.Path {
		case "/resources":
			_ = json.NewEncoder(w).Encode(map[string]any{"id":"vm-1","status":"Running","attributes":map[string]any{"region":"cn-test"}})
		case "/disks":
			if r.URL.Query().Get("region")!="cn-test" || r.URL.Query().Get("instance")!="vm-1" || r.URL.Query().Get("instance_ids")!=`["vm-1"]` { t.Errorf("unexpected enrichment query: %s",r.URL.RawQuery) }
			_ = json.NewEncoder(w).Encode(map[string]any{"data":map[string]any{"items":[]any{map[string]any{"disk_id":"d-1","size":40,"kind":"system"},map[string]any{"disk_id":"d-2","size":100,"kind":"data"}}}})
		default: http.NotFound(w,r)
		}
	}))
	defer server.Close()
	cfg:=providerconfig.Config{SchemaVersion:"1",Provider:providerconfig.Provider{ID:"demo",Name:"Demo"},API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(5e9)},Operations:map[string]providerconfig.Operation{
		"resource_get":{Effect:"read",Method:"GET",Path:"/resources",ResponseMapping:map[string]string{"id":"id","status":"status","attributes.region":"attributes.region"},Enrichments:[]providerconfig.Enrichment{{Method:"GET",Path:"/disks",QueryMapping:map[string]string{"region":"resource.attributes.region","instance":"resource_id"},QueryTemplates:map[string]string{"instance_ids":`["{{resource_id}}"]`},ResponseCollectionPath:"data.items",ResponseItemMapping:map[string]string{"id":"disk_id","attributes.size_gib":"size","attributes.type":"kind"},TargetPath:"attributes.disks"}}},
	}}
	provider,err:=New(cfg,providerruntime.New(server.Client())); if err!=nil { t.Fatal(err) }
	resource,err:=provider.GetResource(context.Background(),"vm-1"); if err!=nil { t.Fatal(err) }
	var attributes map[string]any
	if err:=json.Unmarshal(resource.Attributes["disks"],&attributes); err==nil { t.Fatal("expected disks to be an array") }
	var disks []map[string]any
	if err:=json.Unmarshal(resource.Attributes["disks"],&disks); err!=nil { t.Fatal(err) }
	if len(disks)!=2 || disks[0]["id"]!="d-1" || disks[1]["attributes"].(map[string]any)["size_gib"]!=float64(100) { t.Fatalf("unexpected enriched resource: %+v",disks) }
}

func TestProviderExecutesConfiguredWriteWorkflowByName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/subaccounts" { t.Errorf("unexpected request: %s %s", r.Method, r.URL.String()) }
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil { t.Fatal(err) }
		if body["user_ref"] != "user-42" || body["traffic_gb"] != float64(5) { t.Errorf("unexpected write payload: %#v", body) }
		_ = json.NewEncoder(w).Encode(map[string]any{"code":200,"data":map[string]any{"subaccount_id":1234}})
	}))
	defer server.Close()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "workflows", "templates"), 0700); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(dir, "workflows", "templates", "subaccount_create.json"), []byte(`{"user_ref":"{{input.parameters.user_ref}}","traffic_gb":"{{input.parameters.traffic_gb}}"}`), 0600); err != nil { t.Fatal(err) }
	cfg := providerconfig.Config{
		SchemaVersion:"1", Provider:providerconfig.Provider{ID:"demo",Name:"Demo"}, ProviderDir:dir,
		API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(5e9)},
		Operations:map[string]providerconfig.Operation{"subaccount_create":{
			Effect:"write",Method:"POST",Path:"/subaccounts",RequestFormat:"json",
			BodyFile:"workflows/templates/subaccount_create.json",
			ResponseMapping:map[string]string{"subaccount_id":"data.subaccount_id"},
			SuccessStatus:[]int{200},
		}},
	}
	provider, err := New(cfg, providerruntime.New(server.Client()))
	if err != nil { t.Fatal(err) }
	got, err := provider.ExecuteWorkflow(context.Background(), "subaccount_create", json.RawMessage(`{"parameters":{"user_ref":"user-42","traffic_gb":5}}`))
	if err != nil { t.Fatal(err) }
	if string(got) != `{"subaccount_id":1234}` { t.Fatalf("unexpected mapped result: %s", got) }
	if _, err := provider.ExecuteWorkflow(context.Background(), "missing", json.RawMessage(`{}`)); err == nil { t.Fatal("expected missing workflow to be rejected") }
}

func TestProviderExecutesConfiguredReadWorkflowByName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/instances" || r.URL.Query().Get("page") != "2" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"instances": []any{
			map[string]any{"id": "i-1", "state": "active"},
		}})
	}))
	defer server.Close()
	cfg := providerconfig.Config{
		SchemaVersion: "1",
		Provider: providerconfig.Provider{ID: "demo", Name: "Demo"},
		API: providerconfig.API{BaseURL: server.URL, AllowedHosts: []string{"127.0.0.1"}, Timeout: providerconfig.Duration(5e9)},
		Operations: map[string]providerconfig.Operation{
			"list": {
				Effect: "read", Method: "GET", Path: "/instances",
				QueryMapping: map[string]string{"page": "input.page"},
				ResponseCollectionPath: "instances",
				ResponseCollectionName: "resources",
				ResponseItemMapping: map[string]string{"id": "id", "status": "state"},
			},
		},
	}
	provider, err := New(cfg, providerruntime.New(server.Client()))
	if err != nil { t.Fatal(err) }
	got, err := provider.CallWorkflow(context.Background(), "list", json.RawMessage(`{"page":2}`))
	if err != nil { t.Fatal(err) }
	var result map[string][]map[string]any
	if err := json.Unmarshal(got, &result); err != nil { t.Fatal(err) }
	if len(result["resources"]) != 1 || result["resources"][0]["id"] != "i-1" {
		t.Fatalf("unexpected workflow result: %s", got)
	}
	if _, ok := result["offers"]; ok { t.Fatalf("unexpected hard-coded offers key: %s", got) }
}

func TestCallWorkflowAllowsReadOnlyDiscoverWithRequestParameters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil { t.Fatal(err) }
		if body["proxy_format"] != "StaticNativeISPIP" || body["days"] != float64(30) {
			t.Fatalf("unexpected discover request body: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"results": []any{
			map[string]any{"country_code":"US","country_name":"United States","per_proxy_price":1.25},
		}}})
	}))
	defer server.Close()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "workflows", "templates"), 0700); err != nil { t.Fatal(err) }
	template := `{"proxy_format":"{{request.parameters.proxy_format}}","days":"{{request.parameters.days}}"}`
	if err := os.WriteFile(filepath.Join(dir, "workflows", "templates", "discover.json"), []byte(template), 0600); err != nil { t.Fatal(err) }
	cfg := providerconfig.Config{
		SchemaVersion:"1", Provider:providerconfig.Provider{ID:"demo",Name:"Demo"},
		ProviderDir:dir,
		API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(5e9)},
		Operations:map[string]providerconfig.Operation{"discover":{
			Effect:"read",Method:"POST",Path:"/catalog",RequestFormat:"json",
			BodyFile:"workflows/templates/discover.json",
			InputSchema:map[string]any{
				"type":"object",
				"properties":map[string]any{"parameters":map[string]any{
					"type":"object",
					"properties":map[string]any{
						"proxy_format":map[string]any{"type":"string","enum":[]any{"StaticNativeISPIP","StaticBroadcastISPIP"}},
						"days":map[string]any{"type":"integer","enum":[]any{30,90,180,360}},
					},
					"required":[]any{"proxy_format","days"},
					"additionalProperties":false,
				}},
				"required":[]any{"parameters"},
				"additionalProperties":false,
			},
			ResponseCollectionPath:"data.results",
			ResponseItemMapping:map[string]string{"id":"country_code","attributes.purchase_price":"per_proxy_price"},
		}},
	}
	provider, err := New(cfg, providerruntime.New(server.Client()))
	if err != nil { t.Fatal(err) }
	invalidInput := json.RawMessage(`{"parameters":{"proxy_format":"UNKNOWN","days":30}}`)
	if _, err := provider.CallWorkflow(context.Background(), "discover", invalidInput); err == nil {
		t.Fatal("expected declared discover input schema to reject invalid enum")
	}
	input := json.RawMessage(`{"parameters":{"proxy_format":"StaticNativeISPIP","days":30}}`)
	result, err := provider.CallWorkflow(context.Background(), "discover", input)
	if err != nil { t.Fatal(err) }
	var decoded map[string][]map[string]any
	if err := json.Unmarshal(result, &decoded); err != nil { t.Fatal(err) }
	if len(decoded["offers"]) != 1 || decoded["offers"][0]["id"] != "US" {
		t.Fatalf("unexpected discover result: %s", result)
	}
}
