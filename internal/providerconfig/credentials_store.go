package providerconfig

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// CredentialRequirements returns the authentication type and the exact input
// fields required by a provider profile. It never reads or returns credential values.
func CredentialRequirements(configDir, providerID, profileName string) (string, []string, error) {
	if !idPattern.MatchString(providerID) || !idPattern.MatchString(profileName) {
		return "", nil, errors.New("invalid provider or auth profile identifier")
	}
	cfg, err := LoadFile(filepath.Join(configDir, "providers", providerID, "provider.yaml"))
	if err != nil {
		return "", nil, errors.New("provider configuration could not be loaded")
	}
	if cfg.Provider.ID != providerID {
		return "", nil, errors.New("provider identifier does not match provider configuration")
	}
	auth, ok := cfg.AuthProfiles[profileName]
	if !ok {
		return "", nil, errors.New("auth profile does not exist for this provider")
	}
	var fields []string
	switch auth.Type {
	case "bearer":
		fields = []string{"token"}
	case "api_key":
		fields = []string{"api_key"}
	case "basic":
		fields = []string{"username", "password"}
	case "alibaba_rpc":
		fields = []string{"access_key_id", "access_key_secret"}
	case "headers":
		fields = []string{"headers"}
	default:
		return "", nil, errors.New("unsupported provider authentication type")
	}
	return auth.Type, fields, nil
}

// SaveCredentials merges the supplied values into the selected profile and
// atomically writes credentials.yaml. Secret values are never returned.
func SaveCredentials(configDir, providerID, profileName string, values map[string]any) ([]string, error) {
	authType, required, err := CredentialRequirements(configDir, providerID, profileName)
	if err != nil {
		return nil, err
	}
	allowed := make(map[string]bool, len(required)+1)
	for _, key := range required {
		allowed[key] = true
	}
	allowed["api_base_url"] = true
	for key := range values {
		if !allowed[key] {
			return nil, fmt.Errorf("unexpected credential field %q for %s authentication", key, authType)
		}
	}
	credentialPath := filepath.Join(configDir, "credentials.yaml")
	if info, statErr := os.Lstat(credentialPath); statErr == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("credentials file must not be a symbolic link")
	} else if statErr != nil && !os.IsNotExist(statErr) {
		return nil, errors.New("credentials file cannot be accessed")
	}
	credentials, err := loadCredentials(credentialPath)
	if err != nil {
		return nil, errors.New("existing credentials file is invalid; no changes were made")
	}
	if len(values) == 0 {
		return nil, errors.New("at least one credential or api_base_url value is required")
	}
	if rawURL, ok := values["api_base_url"]; ok {
		endpoint, valueErr := credentialString(rawURL, "api_base_url")
		if valueErr != nil { return nil, valueErr }
		providerConfig, loadErr := LoadFile(filepath.Join(configDir, "providers", providerID, "provider.yaml"))
		if loadErr != nil || providerConfig.Provider.ID != providerID {
			return nil, errors.New("provider API configuration could not be loaded")
		}
		parsed, parseErr := url.Parse(endpoint)
		if parseErr != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, errors.New("api_base_url must be an absolute URL without credentials, query, or fragment")
		}
		if parsed.Scheme != "https" && !(parsed.Scheme == "http" && isLoopbackHost(parsed.Hostname())) {
			return nil, errors.New("api_base_url must use HTTPS (HTTP is allowed only for loopback testing)")
		}
		allowedHost := false
		for _, host := range providerConfig.API.AllowedHosts {
			if strings.EqualFold(strings.TrimSpace(host), parsed.Hostname()) { allowedHost = true; break }
		}
		if !allowedHost { return nil, errors.New("api_base_url host is not in the provider's allowed_hosts list") }
		if credentials.APIOverrides == nil { credentials.APIOverrides = map[string]string{} }
		credentials.APIOverrides[providerID] = endpoint
	}
	hasAuthInput := false
	for key := range values { if key != "api_base_url" { hasAuthInput = true } }
	if hasAuthInput && credentials.Providers[providerID] == nil {
		credentials.Providers[providerID] = map[string]Credential{}
	}
	current := credentials.Providers[providerID][profileName]
	switch authType {
	case "bearer":
		value, ok := values["token"]
		if ok {
			current.Token, err = credentialString(value, "token")
		}
	case "api_key":
		value, ok := values["api_key"]
		if ok {
			current.APIKey, err = credentialString(value, "api_key")
		}
	case "basic":
		if value, ok := values["username"]; ok {
			current.Username, err = credentialString(value, "username")
			if err != nil { break }
		}
		if value, ok := values["password"]; ok {
			current.Password, err = credentialString(value, "password")
		}
	case "alibaba_rpc":
		if value, ok := values["access_key_id"]; ok {
			current.AccessKeyID, err = credentialString(value, "access_key_id")
			if err != nil { break }
		}
		if value, ok := values["access_key_secret"]; ok {
			current.AccessKeySecret, err = credentialString(value, "access_key_secret")
		}
	case "headers":
		if value, ok := values["headers"]; ok {
			headers, valid := value.(map[string]any)
			if !valid || len(headers) == 0 {
				return nil, errors.New("headers must be a non-empty object of header names and values")
			}
			merged := make(map[string]string, len(current.Headers)+len(headers))
			for name, oldValue := range current.Headers { merged[name] = oldValue }
			for name, raw := range headers {
				if !validHeaderName(name) {
					return nil, errors.New("headers contains an invalid header name")
				}
				text, convErr := credentialString(raw, "header value")
				if convErr != nil { return nil, convErr }
				merged[name] = text
			}
			current.Headers = merged
		}
	}
	if err != nil {
		return nil, err
	}
	if hasAuthInput {
		switch authType {
		case "bearer":
			if strings.TrimSpace(current.Token) == "" { return nil, errors.New("token is required") }
		case "api_key":
			if strings.TrimSpace(current.APIKey) == "" { return nil, errors.New("api_key is required") }
		case "basic":
			if strings.TrimSpace(current.Username) == "" || strings.TrimSpace(current.Password) == "" { return nil, errors.New("username and password are required") }
		case "alibaba_rpc":
			if strings.TrimSpace(current.AccessKeyID) == "" || strings.TrimSpace(current.AccessKeySecret) == "" { return nil, errors.New("access_key_id and access_key_secret are required") }
		case "headers":
			if len(current.Headers) == 0 { return nil, errors.New("at least one authentication header is required") }
			for _, value := range current.Headers { if strings.TrimSpace(value) == "" { return nil, errors.New("authentication header values must not be empty") } }
		}
		credentials.Providers[providerID][profileName] = current
	}
	data, err := yaml.Marshal(credentials)
	if err != nil { return nil, errors.New("credentials could not be serialized") }
	if len(data) > MaxConfigBytes { return nil, errors.New("credentials file exceeds 1 MiB") }
	if err := os.MkdirAll(configDir, 0700); err != nil { return nil, errors.New("credentials directory is not writable") }
	tmp, err := os.CreateTemp(configDir, ".credentials-*.yaml")
	if err != nil { return nil, errors.New("temporary credentials file could not be created") }
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0600); err != nil { tmp.Close(); return nil, errors.New("credentials file permissions could not be secured") }
	if _, err := tmp.Write(data); err != nil { tmp.Close(); return nil, errors.New("credentials could not be written") }
	if err := tmp.Sync(); err != nil { tmp.Close(); return nil, errors.New("credentials could not be flushed to disk") }
	if err := tmp.Close(); err != nil { return nil, errors.New("credentials file could not be closed") }
	if err := replaceCredentialFile(tmpName, credentialPath); err != nil {
		return nil, errors.New("credentials file could not be atomically replaced")
	}
	if err := os.Chmod(credentialPath, 0600); err != nil {
		return nil, errors.New("credentials were saved but file permissions could not be verified")
	}
	saved := make([]string, 0, len(values))
	for key := range values { saved = append(saved, key) }
	sort.Strings(saved)
	return saved, nil
}

func credentialString(value any, field string) (string, error) {
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("%s must be a non-empty string", field)
	}
	if strings.ContainsAny(text, "\r\n\x00") {
		return "", fmt.Errorf("%s contains invalid control characters", field)
	}
	return text, nil
}
