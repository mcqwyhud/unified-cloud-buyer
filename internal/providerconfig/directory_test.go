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
	workflow := "effect: read\\nmethod: GET\\npath: /resource\\nauth_profile: main\\n"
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
