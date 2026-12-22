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
