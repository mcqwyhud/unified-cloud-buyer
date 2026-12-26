package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mcqwyhud/unified-service-tool/internal/catalog"
	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
	"github.com/mcqwyhud/unified-service-tool/internal/providerhttp"
	"github.com/mcqwyhud/unified-service-tool/internal/providerruntime"
	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
	"github.com/mcqwyhud/unified-service-tool/internal/runtimeconfig"
	"github.com/mcqwyhud/unified-service-tool/internal/toolhandler"
)

var version = "dev"

func SetVersion(value string) {
	if strings.TrimSpace(value) != "" { version = value }
}

type runtimePaths = runtimeconfig.Resolved

func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	configPath, commandArgs, err := extractConfigPath(args)
	if err != nil { return err }
	if len(commandArgs) == 0 { printUsage(stdout); return nil }

	switch commandArgs[0] {
	case "version":
		_, err := fmt.Fprintln(stdout, version); return err
	case "help", "-h", "--help":
		printUsage(stdout); return nil
	case "tools":
		if len(commandArgs) != 2 || commandArgs[1] != "list" { return errors.New("usage: ust tools list") }
		_, err := stdout.Write(append(toolhandler.Manifest(), '\n')); return err
	case "init":
		if len(commandArgs) != 1 { return errors.New("usage: ust [--config <path>] init") }
		return initialize(configPath, stdout)
	case "config":
		return runConfigCommand(configPath, commandArgs[1:], stdout)
	case "info":
		return runInfo(configPath, commandArgs[1:], stdout)
	case "doctor":
		return runDoctor(configPath, commandArgs[1:], stdout)
	case "providers":
		if len(commandArgs) < 2 { return errors.New("usage: ust providers list|validate|configure <provider-id> <profile> -") }
		paths, err := resolvePaths(configPath); if err != nil { return err }
		if commandArgs[1] == "configure" {
			if len(commandArgs) != 5 || commandArgs[4] != "-" {
				return errors.New("usage: ust providers configure <provider-id> <profile> -")
			}
			input, err := readInput(stdin, "-"); if err != nil { return errors.New("credential input is invalid") }
			var values map[string]any
			if err := json.Unmarshal(input, &values); err != nil || values == nil {
				return errors.New("credential input must be a JSON object")
			}
			saved, err := providerconfig.SaveCredentials(paths.ProviderConfigDir, commandArgs[2], commandArgs[3], values)
			if err != nil { return err }
			return writeJSON(stdout, map[string]any{"provider_id":commandArgs[2], "profile":commandArgs[3], "saved_fields":saved, "config_status":"saved"})
		}
		if commandArgs[1] != "list" && commandArgs[1] != "validate" { return errors.New("usage: ust providers list|validate|configure <provider-id> <profile> -") }
		if commandArgs[1] == "validate" && len(commandArgs) != 2 { return errors.New("usage: ust providers validate") }
		if commandArgs[1] == "list" && len(commandArgs) != 2 { return errors.New("usage: ust providers list") }
		configs, err := providerconfig.LoadDirectory(paths.ProviderConfigDir); if err != nil { return err }
		if commandArgs[1] == "validate" {
			if _, err := catalog.LoadRegistry(filepath.Join(paths.ProviderConfigDir, "capabilities")); err != nil { return fmt.Errorf("validate capability schemas: %w", err) }
			_, err = fmt.Fprintf(stdout, "validated %d provider configuration(s)\n", len(configs)); return err
		}
		return writeJSON(stdout, configsSummary(configs))
	case "capabilities":
		if len(commandArgs) != 2 || commandArgs[1] != "list" { return errors.New("usage: ust capabilities list") }
		paths, err := resolvePaths(configPath); if err != nil { return err }
		registry, err := catalog.LoadRegistry(filepath.Join(paths.ProviderConfigDir, "capabilities")); if err != nil { return err }
		return writeJSON(stdout, registry.List())
	case "purchase", "renew", "tool":
		toolName := commandArgs[0]
		var fileArg string
		if commandArgs[0] == "tool" {
			if len(commandArgs) < 3 { return errors.New("usage: ust tool <tool-id> <json-file|->") }
			toolName, fileArg = commandArgs[1], commandArgs[2]
		} else {
			if len(commandArgs) < 2 { return fmt.Errorf("usage: ust %s <json-file|->", commandArgs[0]) }
			fileArg = commandArgs[1]
			if toolName == "renew" { toolName = "resource.renew" }
		}
		input, err := readInput(stdin, fileArg); if err != nil { return err }
		handler, closeStore, err := newHandler(configPath); if err != nil { return err }
		defer closeStore()
		result, err := handler.Call(ctx, toolName, input); if err != nil { return err }
		return writeJSON(stdout, result)
	default:
		return fmt.Errorf("unknown command %q; run 'ust help'", commandArgs[0])
	}
}

func extractConfigPath(args []string) (string, []string, error) {
	path := ""
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--config" {
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" { return "", nil, errors.New("--config requires a file path") }
			if path != "" { return "", nil, errors.New("--config may be specified only once") }
			path = args[i+1]; i++; continue
		}
		if strings.HasPrefix(arg, "--config=") {
			if path != "" || strings.TrimSpace(strings.TrimPrefix(arg, "--config=")) == "" { return "", nil, errors.New("--config requires one file path") }
			path = strings.TrimPrefix(arg, "--config="); continue
		}
		out = append(out, arg)
	}
	if path == "" { var err error; path, err = runtimeconfig.DefaultPath(); if err != nil { return "", nil, err } }
	path, err := filepath.Abs(path); if err != nil { return "", nil, err }
	return path, out, nil
}

func initialize(configPath string, stdout io.Writer) error {
	if _, err := os.Stat(configPath); err == nil { return fmt.Errorf("configuration already exists: %s", configPath) } else if !os.IsNotExist(err) { return err }
	cfg := runtimeconfig.Default()
	if err := runtimeconfig.Write(configPath, cfg); err != nil { return err }
	paths, err := runtimeconfig.Resolve(configPath, cfg); if err != nil { return err }
	if err := os.MkdirAll(filepath.Join(paths.ProviderConfigDir, "providers"), 0700); err != nil { return err }
	if err := os.MkdirAll(filepath.Join(paths.ProviderConfigDir, "capabilities"), 0700); err != nil { return err }
	_, err = fmt.Fprintf(stdout, "Initialized UST configuration: %s\nProvider configuration directory: %s\n", configPath, paths.ProviderConfigDir)
	return err
}

func loadRuntimeConfig(configPath string) (runtimeconfig.Config, runtimePaths, error) {
	cfg, paths, err := runtimeconfig.LoadResolved(configPath)
	if err != nil { return runtimeconfig.Config{}, runtimePaths{}, fmt.Errorf("%w (run 'ust init' or specify --config)", err) }
	return cfg, paths, nil
}

func resolvePaths(configPath string) (runtimePaths, error) {
	_, paths, err := loadRuntimeConfig(configPath); return paths, err
}

func runConfigCommand(configPath string, args []string, stdout io.Writer) error {
	if len(args) == 0 { return errors.New("usage: ust config show [--json] | set <key> <value>") }
	switch args[0] {
	case "show":
		if len(args) > 2 || (len(args) == 2 && args[1] != "--json") { return errors.New("usage: ust config show [--json]") }
		cfg, paths, err := loadRuntimeConfig(configPath); if err != nil { return err }
		if len(args) == 2 { return writeJSON(stdout, map[string]any{"schema_version":cfg.SchemaVersion,"paths":map[string]string{"provider_config_dir":paths.ProviderConfigDir,"database":paths.Database}}) }
		_, err = fmt.Fprintf(stdout, "配置文件: %s\n供应商配置目录: %s\nSQLite 数据库: %s\n", paths.ConfigPath, paths.ProviderConfigDir, paths.Database)
		return err
	case "set":
		if len(args) != 3 { return errors.New("usage: ust config set <paths.provider_config_dir|paths.database> <value>") }
		cfg, _, err := loadRuntimeConfig(configPath); if err != nil { return err }
		value := strings.TrimSpace(args[2]); if value == "" { return errors.New("configuration value must not be empty") }
		switch args[1] {
		case "paths.provider_config_dir": cfg.Paths.ProviderConfigDir = value
		case "paths.database": cfg.Paths.Database = value
		default: return fmt.Errorf("configuration key %q is not editable", args[1])
		}
		if err := runtimeconfig.Write(configPath, cfg); err != nil { return err }
		_, err = fmt.Fprintf(stdout, "Updated %s\n", args[1]); return err
	default:
		return errors.New("usage: ust config show [--json] | set <key> <value>")
	}
}

func runInfo(configPath string, args []string, stdout io.Writer) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "--json") { return errors.New("usage: ust info [--json]") }
	_, paths, err := loadRuntimeConfig(configPath); if err != nil { return err }
	if len(args) == 1 { return writeJSON(stdout, map[string]any{"version":version,"config_path":paths.ConfigPath,"provider_config_dir":paths.ProviderConfigDir,"database":paths.Database}) }
	_, err = fmt.Fprintf(stdout, "UST version: %s\n配置文件: %s\n供应商配置目录: %s\nSQLite 数据库: %s\n", version, paths.ConfigPath, paths.ProviderConfigDir, paths.Database)
	return err
}

type doctorCheck struct { Name string `json:"name"`; Status string `json:"status"`; Detail string `json:"detail,omitempty"` }

func runDoctor(configPath string, args []string, stdout io.Writer) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "--json") { return errors.New("usage: ust doctor [--json]") }
	checks := make([]doctorCheck, 0, 5)
	cfg, paths, err := loadRuntimeConfig(configPath)
	if err != nil { return err }
	checks = append(checks, doctorCheck{"config","ok",paths.ConfigPath})
	configs, err := providerconfig.LoadDirectory(paths.ProviderConfigDir)
	if err != nil { checks = append(checks, doctorCheck{"providers","error",err.Error()}) } else { checks = append(checks, doctorCheck{"providers","ok",fmt.Sprintf("%d provider(s)",len(configs))}) }
	if _, err := catalog.LoadRegistry(filepath.Join(paths.ProviderConfigDir,"capabilities")); err != nil { checks = append(checks, doctorCheck{"capabilities","error",err.Error()}) } else { checks = append(checks, doctorCheck{"capabilities","ok","schema registry loaded"}) }
	credentialPath := filepath.Join(paths.ProviderConfigDir,"credentials.yaml")
	if info, statErr := os.Stat(credentialPath); statErr == nil {
		detail := "credentials.yaml exists"
		if info.Mode().Perm()&0077 != 0 { detail += "; warning: permissions allow group/other access" }
		checks = append(checks, doctorCheck{"credentials","ok",detail})
	} else if os.IsNotExist(statErr) { checks = append(checks, doctorCheck{"credentials","warning","credentials.yaml not found; copy credentials.example.yaml when needed"}) } else { checks = append(checks, doctorCheck{"credentials","error",statErr.Error()}) }
	dbDir := filepath.Dir(paths.Database)
	if err := os.MkdirAll(dbDir,0700); err != nil { checks = append(checks, doctorCheck{"database_directory","error",err.Error()}) } else {
		probe, probeErr := os.CreateTemp(dbDir,".ust-doctor-*")
		if probeErr != nil { checks = append(checks, doctorCheck{"database_directory","error",probeErr.Error()}) } else { probe.Close(); os.Remove(probe.Name()); checks = append(checks, doctorCheck{"database_directory","ok",dbDir}) }
	}
	if len(args) == 1 { if err := writeJSON(stdout,map[string]any{"config_path":paths.ConfigPath,"checks":checks}); err != nil { return err } } else {
		for _, check := range checks { _, _ = fmt.Fprintf(stdout,"[%s] %s: %s\n",strings.ToUpper(check.Status),check.Name,check.Detail) }
	}
	for _, check := range checks { if check.Status == "error" { return errors.New("doctor found one or more errors") } }
	_ = cfg
	return nil
}

type providerField struct {
    Name string `json:"name"`
    Configured bool `json:"configured"`
}
type providerProfile struct {
    Name string `json:"name"`
    AuthType string `json:"auth_type"`
    Fields []providerField `json:"fields"`
}
type providerSummary struct {
    ID string `json:"id"`
    Name string `json:"name"`
    DefaultAPIBaseURL string `json:"default_api_base_url"`
    APIBaseURL string `json:"api_base_url"`
    APIBaseURLOverridden bool `json:"api_base_url_overridden"`
    Operations []string `json:"operations"`
    ConfigStatus string `json:"config_status"`
    MissingCount int `json:"missing_count"`
    AuthProfiles []providerProfile `json:"auth_profiles"`
    Verification string `json:"verification"`
}

// Report local presence only; never include credential values or contact providers.
func configsSummary(configs []providerconfig.Config) []providerSummary {
    out := make([]providerSummary, 0, len(configs))
    for _, cfg := range configs {
        operations := make([]string, 0, len(cfg.Operations))
        for name := range cfg.Operations { operations = append(operations, name) }
        sort.Strings(operations)
        profiles := make([]providerProfile, 0, len(cfg.AuthProfiles))
        missing, present := 0, 0
        for name, auth := range cfg.AuthProfiles {
            fields := []providerField{}
            add := func(key, value string) {
                configured := strings.TrimSpace(value) != ""
                fields = append(fields, providerField{Name:key, Configured:configured})
                if configured { present++ } else { missing++ }
            }
            switch auth.Type {
            case "bearer": add("token", auth.Token)
            case "api_key": add("api_key", auth.APIKey)
            case "basic": add("username", auth.Username); add("password", auth.Password)
            case "alibaba_rpc": add("access_key_id", auth.AccessKeyID); add("access_key_secret", auth.AccessKeySecret)
            case "headers":
                // Header names are supplied by the provider configuration.
                // A nonempty map with nonempty values is required.
                if len(auth.Headers)==0 { add("headers", "") } else {
                    valid := true
                    for _, value := range auth.Headers { if strings.TrimSpace(value)=="" { valid=false } }
                    if valid { add("headers", "configured") } else { add("headers", "") }
                }
            }
            profiles = append(profiles, providerProfile{Name:name, AuthType:auth.Type, Fields:fields})
        }
        sort.Slice(profiles,func(i,j int) bool { return profiles[i].Name < profiles[j].Name })
        status := "configured"
        if missing > 0 { if present == 0 { status = "not_configured" } else { status = "partial" } }
        defaultURL := cfg.API.DefaultBaseURL
        if defaultURL == "" { defaultURL = cfg.API.BaseURL }
        out = append(out,providerSummary{ID:cfg.Provider.ID, Name:cfg.Provider.Name, DefaultAPIBaseURL:defaultURL, APIBaseURL:cfg.API.BaseURL, APIBaseURLOverridden:cfg.API.BaseURL != defaultURL, Operations:operations, ConfigStatus:status, MissingCount:missing, AuthProfiles:profiles, Verification:"not_checked"})
    }
    return out
}

func newHandler(configPath string) (*toolhandler.Handler,func(),error) {
	paths, err := resolvePaths(configPath); if err != nil { return nil,func(){},err }
	configs, err := providerconfig.LoadDirectory(paths.ProviderConfigDir); if err != nil { return nil,func(){},err }
	if len(configs) == 0 { return nil,func(){},errors.New("no provider configurations are installed") }
	registry, err := catalog.LoadRegistry(filepath.Join(paths.ProviderConfigDir,"capabilities")); if err != nil { return nil,func(){},fmt.Errorf("load capability schemas: %w",err) }
	providers := make([]purchase.Provider,0,len(configs))
	for _, cfg := range configs { provider, createErr := providerhttp.New(cfg,providerruntime.New(nil),providerhttp.Options{Registry:registry}); if createErr != nil { return nil,func(){},createErr }; providers = append(providers,provider) }
	if err := os.MkdirAll(filepath.Dir(paths.Database),0700); err != nil { return nil,func(){},err }
	store, err := purchase.OpenSQLiteStore(paths.Database); if err != nil { return nil,func(){},err }
	service, err := purchase.NewServiceWithStore(store,providers...); if err != nil { store.Close(); return nil,func(){},err }
	handler, err := toolhandler.New(service,registry); if err != nil { store.Close(); return nil,func(){},err }
	return handler,func(){ _ = store.Close() },nil
}

func readInput(stdin io.Reader, filename string) (json.RawMessage,error) {
	var data []byte; var err error
	if filename == "-" { data,err = io.ReadAll(io.LimitReader(stdin,(1<<20)+1)) } else { data,err = os.ReadFile(filename) }
	if err != nil { return nil,err }
	if len(data) == 0 || len(data) > 1<<20 { return nil,errors.New("input must be between 1 byte and 1 MiB") }
	if !json.Valid(data) { return nil,errors.New("input is not valid JSON") }
	return json.RawMessage(data),nil
}

func writeJSON(w io.Writer,value any) error { encoder := json.NewEncoder(w); encoder.SetIndent("","  "); return encoder.Encode(value) }

func printUsage(w io.Writer) {
	fmt.Fprintln(w,"统一云商（Unified Service Tool）")
	fmt.Fprintln(w,"")
	fmt.Fprintln(w,"用法:")
	fmt.Fprintln(w,"  ust [--config <path>] init")
	fmt.Fprintln(w,"  ust [--config <path>] config show [--json]")
	fmt.Fprintln(w,"  ust [--config <path>] config set <key> <value>")
	fmt.Fprintln(w,"  ust [--config <path>] info [--json]")
	fmt.Fprintln(w,"  ust [--config <path>] doctor [--json]")
	fmt.Fprintln(w,"  ust [--config <path>] tools list")
	fmt.Fprintln(w,"  ust [--config <path>] providers list|validate|configure <provider-id> <profile> -")
	fmt.Fprintln(w,"  ust [--config <path>] capabilities list")
	fmt.Fprintln(w,"  ust [--config <path>] purchase <request.json|->")
	fmt.Fprintln(w,"  ust [--config <path>] renew <request.json|->")
	fmt.Fprintln(w,"  ust [--config <path>] tool <tool-id> <input.json|->")
	fmt.Fprintln(w,"")
	fmt.Fprintln(w,"默认配置文件: ./ust.yaml（相对于命令当前工作目录）")
}
