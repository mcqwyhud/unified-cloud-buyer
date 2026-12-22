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
}

func TestLoadProductsValidatesCapabilityReferences(t *testing.T) {
	root:=t.TempDir()
	capDir:=filepath.Join(root,"capabilities"); if err:=os.MkdirAll(capDir,0700); err!=nil { t.Fatal(err) }
	if err:=os.WriteFile(filepath.Join(capDir,"vm.yaml"),[]byte(`schema_version: "1"
id: compute.virtualization
version: "1.0.0"
properties: {vcpu: {type: integer}}
required: [vcpu]
`),0600); err!=nil { t.Fatal(err) }
	registry,err:=LoadRegistry(capDir); if err!=nil { t.Fatal(err) }
	providerDir:=filepath.Join(root,"provider"); if err:=os.MkdirAll(providerDir,0700); err!=nil { t.Fatal(err) }
	products:=`schema_version: "1"
products:
  - id: vm-small
    category: compute.virtual-machine
    name: Small VM
    capabilities:
      - id: compute.virtualization
        version: "1.0.0"
        attributes: {vcpu: 2}
`
	if err:=os.WriteFile(filepath.Join(providerDir,"products.yaml"),[]byte(products),0600); err!=nil { t.Fatal(err) }
	if _,err:=LoadProducts(providerDir,registry); err!=nil { t.Fatal(err) }
}

func TestRepositoryExampleCatalogLoads(t *testing.T) {
	registry,err:=LoadRegistry(filepath.Join("..","..","config","capabilities"))
	if err!=nil { t.Fatal(err) }
	products,err:=LoadProducts(filepath.Join("..","..","config","providers","example"),registry)
	if err!=nil { t.Fatal(err) }
	if len(products.Products)!=1 || products.Products[0].ID!="example-vm-small" { t.Fatalf("unexpected products: %+v",products) }
}
