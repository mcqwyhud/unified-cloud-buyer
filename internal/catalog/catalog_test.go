package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRegistryAndValidate(t *testing.T) {
	dir:=t.TempDir()
	content:=`schema_version: "1"
id: compute.virtualization
version: "1.0.0"
properties:
  vcpu: {type: integer, unit: count}
  memory_mib: {type: integer, unit: MiB}
  region: {type: string}
required: [vcpu, memory_mib, region]
`
	if err:=os.WriteFile(filepath.Join(dir,"vm.yaml"),[]byte(content),0600); err!=nil { t.Fatal(err) }
	registry,err:=LoadRegistry(dir); if err!=nil { t.Fatal(err) }
	if err:=registry.Validate("compute.virtualization","1.0.0",map[string]any{"vcpu":2,"memory_mib":4096,"region":"us"}); err!=nil { t.Fatal(err) }
	if err:=registry.Validate("compute.virtualization","1.0.0",map[string]any{"vcpu":"2"}); err==nil { t.Fatal("expected required/type validation error") }
}\n
func TestLoadRegistryAllowsMissingDirectory(t *testing.T) {
	registry,err:=LoadRegistry(filepath.Join(t.TempDir(),"not-created"))
	if err!=nil { t.Fatal(err) }
	if got:=registry.List(); len(got)!=0 { t.Fatalf("expected empty registry, got %+v",got) }
}
