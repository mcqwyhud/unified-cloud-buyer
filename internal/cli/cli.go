package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sort"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/catalog"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerconfig"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerhttp"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerruntime"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/purchase"
	"github.com/mcqwyhud/unified-cloud-buyer/internal/toolhandler"
)

const version = "0.2.0-dev"

func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args)==0 { printUsage(stdout); return nil }
	switch args[0] {
	case "version": _,err:=fmt.Fprintln(stdout,version); return err
	case "help","-h","--help": printUsage(stdout); return nil
	case "providers":
		if len(args)<2 || (args[1]!="list" && args[1]!="validate") { return errors.New("usage: buyer providers list|validate") }
		configDir,err:=resolveConfigDir(); if err!=nil{return err}
		configs,err:=providerconfig.LoadDirectory(configDir); if err!=nil{return err}
		if args[1]=="validate" {
			registry,regErr:=catalog.LoadRegistry(filepath.Join(configDir,"capabilities"))
			if regErr!=nil && !os.IsNotExist(regErr) { return regErr }
			for _,cfg:=range configs {
				productPath:=filepath.Join(configDir,"providers",cfg.Provider.ID,"products.yaml")
				if _,statErr:=os.Stat(productPath); os.IsNotExist(statErr) { continue } else if statErr!=nil { return statErr }
				if registry==nil { return errors.New("capability registry is required to validate products.yaml") }
				if _,err:=catalog.LoadProducts(filepath.Dir(productPath),registry); err!=nil{return fmt.Errorf("provider %s products: %w",cfg.Provider.ID,err)}
			}
			_,err=fmt.Fprintf(stdout,"validated %d provider configuration(s)\n",len(configs)); return err
		}
		return writeJSON(stdout,configsSummary(configs))
	case "capabilities":
		if len(args)!=2 || args[1]!="list" { return errors.New("usage: buyer capabilities list") }
		configDir,err:=resolveConfigDir(); if err!=nil{return err}
		registry,err:=catalog.LoadRegistry(filepath.Join(configDir,"capabilities")); if err!=nil{return err}
		return writeJSON(stdout,registry.List())
	case "purchase","renew","tool":
		toolName:=args[0]
		var fileArg string
		if args[0]=="tool" {
			if len(args)<3 { return errors.New("usage: buyer tool <tool-id> <json-file|->") }
			toolName,fileArg=args[1],args[2]
		} else {
			if len(args)<2 { return fmt.Errorf("usage: buyer %s <json-file|->",args[0]) }
			fileArg=args[1]
			if toolName=="renew" { toolName="resource.renew" }
		}
		input,err:=readInput(stdin,fileArg); if err!=nil{return err}
		handler,closeStore,err:=newHandler(); if err!=nil{return err}; defer closeStore()
		result,err:=handler.Call(ctx,toolName,input); if err!=nil{return err}
		return writeJSON(stdout,result)
	default:
		return fmt.Errorf("unknown command %q; run 'buyer help'",args[0])
	}
}

type providerSummary struct { ID string `json:"id"`; Name string `json:"name"`; Operations []string `json:"operations"` }
func configsSummary(configs []providerconfig.Config) []providerSummary {
	out:=make([]providerSummary,0,len(configs))
	for _,cfg:=range configs { operations:=make([]string,0,len(cfg.Operations)); for name:=range cfg.Operations { operations=append(operations,name) }; sort.Strings(operations); out=append(out,providerSummary{ID:cfg.Provider.ID,Name:cfg.Provider.Name,Operations:operations}) }
	return out
}

func newHandler() (*toolhandler.Handler,func(),error) {
	configDir,err:=resolveConfigDir(); if err!=nil{return nil,func(){},err}
	configs,err:=providerconfig.LoadDirectory(configDir); if err!=nil{return nil,func(){},err}
	if len(configs)==0 { return nil,func(){},errors.New("no provider configurations are installed") }
	registry,err:=catalog.LoadRegistry(filepath.Join(configDir,"capabilities"))
	if err!=nil { return nil,func(){},fmt.Errorf("load capability registry: %w",err) }
	providers:=make([]purchase.Provider,0,len(configs))
	for _,cfg:=range configs {
		options:=providerhttp.Options{Registry:registry}
		productPath:=filepath.Join(configDir,"providers",cfg.Provider.ID,"products.yaml")
		if _,statErr:=os.Stat(productPath); statErr==nil {
			productFile,loadErr:=catalog.LoadProducts(filepath.Dir(productPath),registry)
			if loadErr!=nil { return nil,func(){},fmt.Errorf("load provider %s products: %w",cfg.Provider.ID,loadErr) }
			options.Products=&productFile
		} else if !os.IsNotExist(statErr) { return nil,func(){},statErr }
		provider,err:=providerhttp.New(cfg,providerruntime.New(nil),options)
		if err!=nil{return nil,func(){},err}
		providers=append(providers,provider)
	}
	dbPath,err:=resolveDatabasePath(); if err!=nil{return nil,func(){},err}
	if err:=os.MkdirAll(filepath.Dir(dbPath),0700); err!=nil{return nil,func(){},err}
	store,err:=purchase.OpenSQLiteStore(dbPath); if err!=nil{return nil,func(){},err}
	service,err:=purchase.NewServiceWithStore(store,providers...)
	if err!=nil { store.Close(); return nil,func(){},err }
	handler,err:=toolhandler.New(service,registry)
	if err!=nil { store.Close(); return nil,func(){},err }
	return handler,func(){_ = store.Close()},nil
}

func resolveConfigDir() (string,error) {
	if value:=strings.TrimSpace(os.Getenv("BUYER_CONFIG_DIR")); value!="" { return value,nil }
	candidates:=[]string{"config","/usr/local/share/unified-cloud-buyer/config"}
	if executable,err:=os.Executable(); err==nil { candidates=append(candidates,filepath.Join(filepath.Dir(executable),"..","share","unified-cloud-buyer","config")) }
	for _,candidate:=range candidates { if info,err:=os.Stat(filepath.Join(candidate,"providers")); err==nil && info.IsDir() { absolute,err:=filepath.Abs(candidate); if err!=nil{return "",err}; return absolute,nil } }
	return "",errors.New("configuration directory not found; set BUYER_CONFIG_DIR")
}

func resolveDatabasePath()(string,error) {
	if value:=strings.TrimSpace(os.Getenv("BUYER_DB_PATH")); value!="" { return value,nil }
	home,err:=os.UserHomeDir(); if err!=nil{return "",err}
	return filepath.Join(home,".local","state","unified-cloud-buyer","state.db"),nil
}

func readInput(stdin io.Reader,filename string)(json.RawMessage,error) {
	var data []byte; var err error
	if filename=="-" { data,err=io.ReadAll(io.LimitReader(stdin,(1<<20)+1)) } else { data,err=os.ReadFile(filename) }
	if err!=nil{return nil,err}
	if len(data)==0 || len(data)>1<<20 { return nil,errors.New("input must be between 1 byte and 1 MiB") }
	if !json.Valid(data) { return nil,errors.New("input is not valid JSON") }
	return json.RawMessage(data),nil
}

func writeJSON(w io.Writer,value any)error {
	encoder:=json.NewEncoder(w); encoder.SetIndent("","  "); return encoder.Encode(value)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w,"统一云商（Unified Cloud Buyer）")
	fmt.Fprintln(w,"")
	fmt.Fprintln(w,"用法:")
	fmt.Fprintln(w,"  buyer version")
	fmt.Fprintln(w,"  buyer providers list|validate")
	fmt.Fprintln(w,"  buyer capabilities list")
	fmt.Fprintln(w,"  buyer purchase <request.json|->")
	fmt.Fprintln(w,"  buyer renew <request.json|->")
	fmt.Fprintln(w,"  buyer tool <tool-id> <input.json|->")
	fmt.Fprintln(w,"")
	fmt.Fprintln(w,"环境变量: BUYER_CONFIG_DIR, BUYER_DB_PATH")
}
