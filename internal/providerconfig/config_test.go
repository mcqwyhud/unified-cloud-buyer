package providerconfig

import (
	"strings"
	"path/filepath"
	"testing"
	"time"
)

const validYAML = `schema_version: "1"
provider:
  id: demo-cloud
  name: Demo Cloud
api:
  base_url: https://api.example.test/v1/
  allowed_hosts:
    - api.example.test
  timeout: 10s
auth_profiles:
  main:
    type: bearer
    credential_ref: main
operations:
  discover:
    effect: read
    method: GET
    path: /v1/products
    auth_profile: main
  purchase:
    effect: write
    method: POST
    path: /v1/orders
    auth_profile: main
    success_status: [200, 201, 202]
    definitive_failure_status: [400, 401, 403]
`

func TestOfferEnrichmentConfigLoadsAndValidates(t *testing.T) {
	yaml:=strings.Replace(validYAML,
		"    path: /v1/products\n    auth_profile: main",
		"    path: /v1/products\n    auth_profile: main\n    offer_enrichments:\n      - method: GET\n        path: /v1/prices\n        query_templates:\n          zone: \"{{request.parameters.zone}}\"\n        response_mapping:\n          price.amount: response.prices.zone.0.plan.price\n          price.currency: response.prices.currency\n        response_defaults:\n          price.period: hour",1)
	cfg,err:=Load(strings.NewReader(yaml))
	if err!=nil { t.Fatal(err) }
	enrichments:=cfg.Operations["discover"].OfferEnrichments
	if len(enrichments)!=1 || enrichments[0].Path!="/v1/prices" || enrichments[0].ResponseDefaults["price.period"]!="hour" {
		t.Fatalf("unexpected offer enrichment config: %+v",enrichments)
	}
	bad:=strings.Replace(yaml,"path: /v1/prices","path: /v1/../prices",1)
	if _,err:=Load(strings.NewReader(bad)); err==nil { t.Fatal("expected unsafe enrichment path rejection") }
	op:=cfg.Operations["discover"]
	op.OfferEnrichments[0].ResponseMapping["provider_id"]="response.provider"
	cfg.Operations["discover"]=op
	if err:=cfg.Validate(); err==nil { t.Fatal("expected offer identity mapping to be rejected") }
}

func TestLoadValidConfig(t *testing.T) {
	cfg, err := Load(strings.NewReader(validYAML))
	if err != nil { t.Fatal(err) }
	if cfg.Provider.ID != "demo-cloud" || time.Duration(cfg.API.Timeout) != 10*time.Second {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	_, err := Load(strings.NewReader(strings.Replace(validYAML, "name: Demo Cloud", "name: Demo Cloud\n  unexpected: true", 1)))
	if err == nil { t.Fatal("expected unknown field rejection") }
}

func TestLoadRejectsUnsafeURLAndPath(t *testing.T) {
	badURL := strings.Replace(validYAML, "https://api.example.test/v1/", "http://api.example.test/v1/", 1)
	if _, err := Load(strings.NewReader(badURL)); err == nil { t.Fatal("expected non-loopback HTTP rejection") }
	badPath := strings.Replace(validYAML, "/v1/orders", "/v1/../orders", 1)
	if _, err := Load(strings.NewReader(badPath)); err == nil { t.Fatal("expected path traversal rejection") }
}

func TestLoadRejectsUnknownAuthProfile(t *testing.T) {
	bad := strings.Replace(validYAML, "auth_profile: main\n    success_status", "auth_profile: missing\n    success_status", 1)
	if _, err := Load(strings.NewReader(bad)); err == nil { t.Fatal("expected missing auth profile rejection") }
}

func TestLoadRejectsMultipleDocuments(t *testing.T) {
	if _, err := Load(strings.NewReader(validYAML + "\n---\nother: document\n")); err == nil { t.Fatal("expected multiple document rejection") }
}

func TestRepositoryProviderDirectoryLoads(t *testing.T) {
	configs,err:=LoadDirectory(filepath.Join("..","..","config"))
	if err!=nil { t.Fatal(err) }
	seen:=make(map[string]bool,len(configs))
	for _,cfg:=range configs { seen[cfg.Provider.ID]=true }
	for _,id:=range []string{"example","upcloud","vultr","onesproxy-static","onesproxy-dynamic"} {
		if !seen[id] { t.Fatalf("provider %q was not discovered; loaded: %+v",id,configs) }
	}
}

func TestOptionalRequestMappingLoads(t *testing.T) {
	yaml:=strings.Replace(validYAML,
		"    auth_profile: main\n    success_status:",
		"    auth_profile: main\n    optional_request_mapping:\n      note: request.parameters.note\n    success_status:",1)
	cfg,err:=Load(strings.NewReader(yaml))
	if err!=nil { t.Fatal(err) }
	if cfg.Operations["purchase"].OptionalRequestMapping["note"]!="request.parameters.note" {
		t.Fatalf("optional request mapping not loaded: %+v",cfg.Operations["purchase"].OptionalRequestMapping)
	}
}

func TestResponseCollectionNameRequiresCollectionAndLoads(t *testing.T) {
	yaml := strings.Replace(validYAML,
		"    path: /v1/products\n    auth_profile: main",
		"    path: /v1/products\n    response_collection_path: data.items\n    response_collection_name: resources\n    response_item_mapping:\n      id: id\n    auth_profile: main", 1)
	cfg, err := Load(strings.NewReader(yaml))
	if err != nil { t.Fatal(err) }
	if cfg.Operations["discover"].ResponseCollectionName != "resources" {
		t.Fatalf("response collection name was not loaded: %+v", cfg.Operations["discover"])
	}
	bad := strings.Replace(validYAML,
		"    path: /v1/products\n    auth_profile: main",
		"    path: /v1/products\n    response_collection_name: resources\n    auth_profile: main", 1)
	if _, err := Load(strings.NewReader(bad)); err == nil {
		t.Fatal("expected collection name without collection path to be rejected")
	}
}
