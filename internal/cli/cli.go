package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"sort"

	"github.com/mcqwyhud/unified-service-tool/internal/authorization"
	"github.com/mcqwyhud/unified-service-tool/internal/catalog"
	"github.com/mcqwyhud/unified-service-tool/internal/authorization"
	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
	"github.com/mcqwyhud/unified-service-tool/internal/providerhttp"
	"github.com/mcqwyhud/unified-service-tool/internal/providerruntime"
	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
	"github.com/mcqwyhud/unified-service-tool/internal/toolhandler"
)

const version = "0.2.0-dev"

func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args)==0 { printUsage(stdout); return nil }
	switch args[0] {
	case "version": _,err:=fmt.Fprintln(stdout,version); return err
	case "help","-h","--help": printUsage(stdout); return nil
	case "providers":
		if len(args)<2 || (args[1]!="list" && args[1]!="validate") { return errors.New("usage: ust providers list|validate") }
		configDir,err:=resolveConfigDir(); if err!=nil{return err}
		configs,err:=providerconfig.LoadDirectory(configDir); if err!=nil{return err}
		if args[1]=="validate" {
			if _,regErr:=catalog.LoadRegistry(filepath.Join(configDir,"capabilities")); regErr!=nil { return fmt.Errorf("validate capability schemas: %w",regErr) }
			_,err=fmt.Fprintf(stdout,"validated %d provider configuration(s)\\n",len(configs)); return err
		}
		return writeJSON(stdout,configsSummary(configs))
	case "capabilities":
		if len(args)!=2 || args[1]!="list" { return errors.New("usage: ust capabilities list") }
		configDir,err:=resolveConfigDir(); if err!=nil{return err}
		registry,err:=catalog.LoadRegistry(filepath.Join(configDir,"capabilities")); if err!=nil{return err}
		return writeJSON(stdout,registry.List())
	case "purchase","renew","tool":
		if strings.EqualFold(strings.TrimSpace(os.Getenv("UST_CALLER_MODE")), "mcp") {
			return errors.New("MCP invocation requires a verified Master authorization context; local CLI administrator identity is not available to MCP subprocesses")
		}
		toolName:=args[0]
		var fileArg string
		if args[0]=="tool" {
			if len(args)<3 { return errors.New("usage: ust tool <tool-id> <json-file|->") }
			toolName,fileArg=args[1],args[2]
		} else {
			if len(args)<2 { return fmt.Errorf("usage: ust %s <json-file|->",args[0]) }
			fileArg=args[1]
			if toolName=="renew" { toolName="resource.renew" }
		}
		input,err:=readInput(stdin,fileArg); if err!=nil{return err}
		currentUser, err := user.Current()
		if err != nil { return fmt.Errorf("identify local CLI user: %w", err) }
		principal := authorization.Principal{ID:"local:"+currentUser.Uid, Type:"local_admin"}
		handler,closeStore,err:=newHandler(principal); if err!=nil{return err}; defer closeStore()
		// SSH access is the local CLI trust boundary: a user able to execute UST
		// commands on this host is treated as a local administrator. Remote MCP
		// adapters must never inherit or synthesize this local principal.
		ctx = authorization.WithPrincipal(ctx, principal)
		result,err:=handler.Call(ctx,toolName,input); if err!=nil{return err}
		return writeJSON(stdout,result)
	default:
		return fmt.Errorf("unknown command %q; run 'ust help'",args[0])
	}
}

type providerSummary struct { ID string `json:"id"`; Name string `json:"name"`; Operations []string `json:"operations"` }
func configsSummary(configs []providerconfig.Config) []providerSummary {
	out:=make([]providerSummary,0,len(configs))
	for _,cfg:=range configs { operations:=make([]string,0,len(cfg.Operations)); for name:=range cfg.Operations { operations=append(operations,name) }; sort.Strings(operations); out=append(out,providerSummary{ID:cfg.Provider.ID,Name:cfg.Provider.Name,Operations:operations}) }
	return out
}

func newHandler(principal authorization.Principal) (*toolhandler.Handler,func(),error) {
	configDir,err:=resolveConfigDir(); if err!=nil{return nil,func(){},err}
	configs,err:=providerconfig.LoadDirectory(configDir); if err!=nil{return nil,func(){},err}
	if len(configs)==0 { return nil,func(){},errors.New("no provider configurations are installed") }
	registry,err:=catalog.LoadRegistry(filepath.Join(configDir,"capabilities"))
	if err!=nil { return nil,func(){},fmt.Errorf("load capability schemas: %w",err) }
	providers:=make([]purchase.Provider,0,len(configs))
	for _,cfg:=range configs {
		options:=providerhttp.Options{Registry:registry}
		provider,err:=providerhttp.New(cfg,providerruntime.New(nil),options)
		if err!=nil{return nil,func(){},err}
		providers=append(providers,provider)
	}
	dbPath,err:=resolveDatabasePath(); if err!=nil{return nil,func(){},err}
	if err:=os.MkdirAll(filepath.Dir(dbPath),0700); err!=nil{return nil,func(){},err}
	store,err:=purchase.OpenSQLiteStore(dbPath); if err!=nil{return nil,func(){},err}
	service,err:=purchase.NewServiceWithStore(store,providers...)
	if err!=nil { store.Close(); return nil,func(){},err }
	policy := authorization.Policy{
		Version:"local-cli-admin-v1",
		Rules:[]authorization.Rule{
			{PrincipalID:principal.ID, ToolID:"*", Effect:authorization.EffectRead, Decision:authorization.DecisionAllow},
			{PrincipalID:principal.ID, ToolID:"*", Effect:authorization.EffectWrite, Decision:authorization.DecisionAllow},
			{PrincipalID:principal.ID, ToolID:"*", Effect:authorization.EffectDestructive, Decision:authorization.DecisionAllow},
		},
	}
	handler,err:=toolhandler.NewWithPolicy(service,policy,registry)
	if err!=nil { store.Close(); return nil,func(){},err }
	return handler,func(){_ = store.Close()},nil
}

func resolveConfigDir() (string,error) {
	if value:=strings.TrimSpace(os.Getenv("UST_CONFIG_DIR")); value!="" { return value,nil }
	candidates:=[]string{"config","/usr/local/share/unified-service-tool/config"}
	if executable,err:=os.Executable(); err==nil { candidates=append(candidates,filepath.Join(filepath.Dir(executable),"..","share","unified-service-tool","config")) }
	for _,candidate:=range candidates { if info,err:=os.Stat(filepath.Join(candidate,"providers")); err==nil && info.IsDir() { absolute,err:=filepath.Abs(candidate); if err!=nil{return "",err}; return absolute,nil } }
	return "",errors.New("configuration directory not found; set UST_CONFIG_DIR")
}

func resolveDatabasePath()(string,error) {
	if value:=strings.TrimSpace(os.Getenv("UST_DB_PATH")); value!="" { return value,nil }
	home,err:=os.UserHomeDir(); if err!=nil{return "",err}
	return filepath.Join(home,".local","state","unified-service-tool","state.db"),nil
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
	fmt.Fprintln(w,"  ust version")
	fmt.Fprintln(w,"  ust providers list|validate")
	fmt.Fprintln(w,"  ust capabilities list")
	fmt.Fprintln(w,"  ust purchase <request.json|->")
	fmt.Fprintln(w,"  ust renew <request.json|->")
	fmt.Fprintln(w,"  ust tool <tool-id> <input.json|->")
	fmt.Fprintln(w,"")
	fmt.Fprintln(w,"环境变量: UST_CONFIG_DIR, UST_DB_PATH")
}
