package providerconfig

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// LoadDirectory loads each providers/<id>/provider.yaml in deterministic order.
func LoadDirectory(configDir string) ([]Config, error) {
	root:=filepath.Join(configDir,"providers")
	entries,err:=os.ReadDir(root)
	if err!=nil { return nil,fmt.Errorf("read provider directory: %w",err) }
	configs:=make([]Config,0,len(entries))
	for _,entry:=range entries {
		if !entry.IsDir() { continue }
		filename:=filepath.Join(root,entry.Name(),"provider.yaml")
		if _,err:=os.Stat(filename); err!=nil {
			if os.IsNotExist(err) { continue }
			return nil,err
		}
		cfg,err:=LoadFile(filename)
		if err!=nil { return nil,fmt.Errorf("load provider %s: %w",entry.Name(),err) }
		if cfg.Provider.ID!=entry.Name() { return nil,fmt.Errorf("provider directory %q does not match provider.id %q",entry.Name(),cfg.Provider.ID) }
		configs=append(configs,cfg)
	}
	sort.Slice(configs,func(i,j int)bool{return configs[i].Provider.ID<configs[j].Provider.ID})
	return configs,nil
}
