package providerconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDirectory(t *testing.T) {
	root:=t.TempDir()
	dir:=filepath.Join(root,"providers","example")
	if err:=os.MkdirAll(dir,0700); err!=nil { t.Fatal(err) }
	data:=`schema_version: "1"
provider: {id: example, name: Example}
api:
  base_url: https://api.example.invalid
  allowed_hosts: [api.example.invalid]
  timeout: 5s
operations:
  discover: {effect: read, method: GET, path: /catalog}
`
	if err:=os.WriteFile(filepath.Join(dir,"provider.yaml"),[]byte(data),0600); err!=nil { t.Fatal(err) }
	configs,err:=LoadDirectory(root); if err!=nil { t.Fatal(err) }
	if len(configs)!=1 || configs[0].Provider.ID!="example" { t.Fatalf("unexpected configs: %+v",configs) }
}


func TestLoadDirectoryDiscoversOnlyPresentWorkflowFiles(t *testing.T) {
    root := t.TempDir()
    dir := filepath.Join(root, "providers", "sample")
    workflows := filepath.Join(dir, "workflows")
    if err := os.MkdirAll(workflows, 0700); err != nil { t.Fatal(err) }
    provider := "schema_version: \"1\"\nprovider: {id: sample, name: Sample}\napi:\n  base_url: https://api.sample.invalid\n  allowed_hosts: [api.sample.invalid]\n  timeout: 5s\nauth_profiles: {}\n"
    if err := os.WriteFile(filepath.Join(dir, "provider.yaml"), []byte(provider), 0600); err != nil { t.Fatal(err) }
    workflow := "effect: read\nmethod: GET\npath: /resource\n"
    if err := os.WriteFile(filepath.Join(workflows, "resource_get.yaml"), []byte(workflow), 0600); err != nil { t.Fatal(err) }
    configs, err := LoadDirectory(root)
    if err != nil { t.Fatal(err) }
    if _, ok := configs[0].Operations["resource_get"]; !ok { t.Fatal("resource_get workflow was not discovered") }
    if _, ok := configs[0].Operations["release"]; ok { t.Fatal("missing release.yaml must mean unsupported") }
}


func TestLoadDirectoryInjectsCredentialsFromFile(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "providers", "sample")
	workflows := filepath.Join(dir, "workflows")
	if err := os.MkdirAll(workflows, 0700); err != nil { t.Fatal(err) }
	provider := `schema_version: "1"
provider: {id: sample, name: Sample}
api:
  base_url: https://api.sample.invalid
  allowed_hosts: [api.sample.invalid]
  timeout: 5s
auth_profiles:
  main: {type: bearer, credential_ref: main}
`
	if err := os.WriteFile(filepath.Join(dir, "provider.yaml"), []byte(provider), 0600); err != nil { t.Fatal(err) }
	workflow := "effect: read\nmethod: GET\npath: /resource\nauth_profile: main\n"
	if err := os.WriteFile(filepath.Join(workflows, "discover.yaml"), []byte(workflow), 0600); err != nil { t.Fatal(err) }
	credentials := `schema_version: "1"
providers:
  sample:
    main:
      token: "test-token"
`
	if err := os.WriteFile(filepath.Join(root, "credentials.yaml"), []byte(credentials), 0600); err != nil { t.Fatal(err) }
	configs, err := LoadDirectory(root)
	if err != nil { t.Fatal(err) }
	if got := configs[0].AuthProfiles["main"].Token; got != "test-token" { t.Fatalf("credential was not injected: %q", got) }
}


func TestOnesProxyDiscoverPricesAreExplicitPurchaseCosts(t *testing.T) {
	configs, err := LoadDirectory(filepath.Join("..", "..", "config"))
	if err != nil { t.Fatal(err) }
	byID := map[string]Config{}
	for _, cfg := range configs { byID[cfg.Provider.ID] = cfg }
	for _, id := range []string{"onesproxy-static", "onesproxy-dynamic"} {
		cfg, ok := byID[id]
		if !ok { t.Fatalf("provider %s was not loaded", id) }
		op, ok := cfg.Operations["discover"]
		if !ok { t.Fatalf("provider %s has no discover workflow", id) }
		if got := op.ResponseItemMapping["attributes.purchase_price"]; got != "per_proxy_price" { t.Errorf("%s purchase_price mapping = %q", id, got) }
		if op.ResponseItemDefaults["attributes.purchase_currency"] != "USD" { t.Errorf("%s purchase currency default is not USD", id) }
		if op.ResponseItemDefaults["attributes.price_role"] != "supplier_purchase_cost" { t.Errorf("%s price role is not marked as supplier purchase cost", id) }
	}
	if got := byID["onesproxy-static"].Operations["discover"].ResponseItemDefaults["attributes.purchase_unit"]; got != "per_proxy_per_selected_term" { t.Errorf("static purchase unit = %v", got) }
	if got := byID["onesproxy-dynamic"].Operations["discover"].ResponseItemDefaults["attributes.purchase_unit"]; got != "package" { t.Errorf("dynamic purchase unit = %v", got) }
}
