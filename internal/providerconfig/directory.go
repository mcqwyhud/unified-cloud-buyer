package providerconfig

import (
    "fmt"
    "io"
	"encoding/json"
    "os"
    "path/filepath"
    "sort"
    "strings"

    "gopkg.in/yaml.v3"
)

// LoadDirectory loads provider metadata and discovers one workflow YAML per
// supported operation. Missing workflow files mean the operation is unsupported.
func LoadDirectory(configDir string) ([]Config, error) {
    root := filepath.Join(configDir, "providers")
    entries, err := os.ReadDir(root)
    if err != nil { return nil, fmt.Errorf("read provider directory: %w", err) }
    credentials, err := loadCredentials(filepath.Join(configDir, "credentials.yaml"))
    if err != nil { return nil, err }
    configs := make([]Config, 0, len(entries))
    for _, entry := range entries {
        if !entry.IsDir() { continue }
        providerDir := filepath.Join(root, entry.Name())
        filename := filepath.Join(providerDir, "provider.yaml")
        if _, err := os.Stat(filename); err != nil {
            if os.IsNotExist(err) { continue }
            return nil, err
        }
        cfg, err := LoadFile(filename)
        if err != nil { return nil, fmt.Errorf("load provider %s: %w", entry.Name(), err) }
        if cfg.Provider.ID != entry.Name() && cfg.Provider.Name != entry.Name() { return nil, fmt.Errorf("provider directory %q must match provider.id %q or provider.name %q", entry.Name(), cfg.Provider.ID, cfg.Provider.Name) }
        cfg.ProviderDir = providerDir
        cfg.API.DefaultBaseURL = cfg.API.BaseURL
        if override := credentials.APIOverrides[cfg.Provider.ID]; strings.TrimSpace(override) != "" {
            cfg.API.BaseURL = override
        }
        providerCredentials, hasProviderCredentials := credentials.Providers[cfg.Provider.ID]
        usedCredentials := map[string]bool{}
        for profileName, auth := range cfg.AuthProfiles {
            credential, ok := providerCredentials[auth.CredentialRef]
            if !ok { continue }
            usedCredentials[auth.CredentialRef] = true
            switch auth.Type {
            case "bearer": auth.Token = credential.Token
            case "api_key": auth.APIKey = credential.APIKey
            case "basic": auth.Username, auth.Password = credential.Username, credential.Password
            case "alibaba_rpc": auth.AccessKeyID, auth.AccessKeySecret = credential.AccessKeyID, credential.AccessKeySecret
            case "headers": auth.Headers = credential.Headers
            }
            cfg.AuthProfiles[profileName] = auth
        }
        if hasProviderCredentials {
            for ref := range providerCredentials {
                if !usedCredentials[ref] { return nil, fmt.Errorf("provider %s: credentials contain an unknown auth profile reference %q", cfg.Provider.ID, ref) }
            }
        }
        if cfg.Operations == nil { cfg.Operations = make(map[string]Operation) }
        workflowsDir := filepath.Join(providerDir, "workflows")
        workflows, err := os.ReadDir(workflowsDir)
        if err != nil && !os.IsNotExist(err) { return nil, fmt.Errorf("read workflows for %s: %w", entry.Name(), err) }
        for _, workflow := range workflows {
            if workflow.IsDir() || !strings.HasSuffix(workflow.Name(), ".yaml") { continue }
            name := strings.TrimSuffix(workflow.Name(), ".yaml")
            if !operationPattern.MatchString(name) { return nil, fmt.Errorf("provider %s: invalid workflow filename %q", entry.Name(), workflow.Name()) }
            if _, exists := cfg.Operations[name]; exists { return nil, fmt.Errorf("provider %s: duplicate operation %q", entry.Name(), name) }
            data, err := os.ReadFile(filepath.Join(workflowsDir, workflow.Name()))
            if err != nil { return nil, err }
            decoder := yaml.NewDecoder(strings.NewReader(string(data)))
            decoder.KnownFields(true)
            var operation Operation
            if err := decoder.Decode(&operation); err != nil { return nil, fmt.Errorf("provider %s workflow %s: %w", entry.Name(), name, err) }
            cfg.Operations[name] = operation
        }
        if len(cfg.Operations) == 0 { return nil, fmt.Errorf("provider %s has no workflow files", entry.Name()) }
        if err := cfg.Validate(); err != nil { return nil, fmt.Errorf("validate provider %s workflows: %w", entry.Name(), err) }
        for name, operation := range cfg.Operations {
            if operation.BodyFile == "" { continue }
            bodyPath := filepath.Join(providerDir, filepath.Clean(operation.BodyFile))
            body, err := os.ReadFile(bodyPath)
            if err != nil { return nil, fmt.Errorf("provider %s workflow %s body_file: %w", entry.Name(), name, err) }
            if !json.Valid(body) { return nil, fmt.Errorf("provider %s workflow %s body_file is not valid JSON", entry.Name(), name) }
        }
        configs = append(configs, cfg)
    }
    sort.Slice(configs, func(i,j int) bool { return configs[i].Provider.ID < configs[j].Provider.ID })
    return configs, nil
}


func loadCredentials(filename string) (CredentialsFile, error) {
	result := CredentialsFile{SchemaVersion: "1", Providers: map[string]map[string]Credential{}}
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) { return result, nil }
		return CredentialsFile{}, fmt.Errorf("open credentials file: %w", err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxConfigBytes+1))
	if err != nil { return CredentialsFile{}, fmt.Errorf("read credentials file: %w", err) }
	if len(data) > MaxConfigBytes { return CredentialsFile{}, fmt.Errorf("credentials file exceeds 1 MiB") }
	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true)
	if err := decoder.Decode(&result); err != nil { return CredentialsFile{}, fmt.Errorf("decode credentials file: %w", err) }
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF { return CredentialsFile{}, fmt.Errorf("credentials file must contain exactly one YAML document") }
	if result.SchemaVersion != "1" { return CredentialsFile{}, fmt.Errorf("unsupported credentials schema_version %q", result.SchemaVersion) }
	if result.Providers == nil { result.Providers = map[string]map[string]Credential{} }
	if result.APIOverrides == nil { result.APIOverrides = map[string]string{} }
	return result, nil
}
