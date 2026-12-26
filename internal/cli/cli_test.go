package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
)

func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	err := Run(context.Background(), args, strings.NewReader(""), &stdout, &stderr)
	return stdout.String(), err
}

func TestVersion(t *testing.T) {
	output, err := runCLI(t, "version")
	if err != nil { t.Fatal(err) }
	if !strings.Contains(output, version) { t.Fatalf("unexpected version output: %q", output) }
}

func TestUnknownCommand(t *testing.T) {
	if _, err := runCLI(t, "not-a-command"); err == nil { t.Fatal("expected unknown command error") }
}

func TestProvidersValidateShippedConfigurationAndIgnoresLegacyEnvironment(t *testing.T) {
	configDir, err := filepath.Abs(filepath.Join("..", "..", "config"))
	if err != nil { t.Fatal(err) }
	configPath := filepath.Join(t.TempDir(), "ust.yaml")
	data := "schema_version: 1\npaths:\n  provider_config_dir: " + configDir + "\n  database: state.db\n"
	if err := os.WriteFile(configPath, []byte(data), 0600); err != nil { t.Fatal(err) }
	t.Setenv("UST_CONFIG_DIR", filepath.Join(t.TempDir(), "must-be-ignored"))
	t.Setenv("UST_DB_PATH", filepath.Join(t.TempDir(), "must-be-ignored.db"))
	output, err := runCLI(t, "--config", configPath, "providers", "validate")
	if err != nil { t.Fatal(err) }
	if !strings.Contains(output, "validated ") || !strings.Contains(output, " provider configuration(s)") { t.Fatalf("unexpected output: %q", output) }
}

func TestToolsListPrintsManifestWithoutRuntimeConfig(t *testing.T) {
	t.Setenv("UST_CONFIG_DIR", filepath.Join(t.TempDir(), "does-not-exist"))
	t.Setenv("UST_DB_PATH", filepath.Join(t.TempDir(), "does-not-exist.db"))
	output, err := runCLI(t, "tools", "list")
	if err != nil { t.Fatal(err) }
	var manifest struct {
		SchemaVersion int `json:"schemaVersion"`
		Tools []struct { ID string `json:"id"`; Effect string `json:"effect"` } `json:"tools"`
	}
	if err := json.Unmarshal([]byte(output), &manifest); err != nil { t.Fatalf("manifest is not valid JSON: %v", err) }
	if manifest.SchemaVersion != 1 || len(manifest.Tools) == 0 { t.Fatalf("unexpected manifest: %+v", manifest) }
	foundPurchase := false
	for _, tool := range manifest.Tools {
		if tool.ID == "purchase" && tool.Effect == "write" { foundPurchase = true }
		if tool.ID == "" || tool.Effect == "" { t.Fatalf("manifest tool is missing required fields: %+v", tool) }
	}
	if !foundPurchase { t.Fatal("manifest does not expose the stable purchase tool") }
}

func TestToolsListRejectsExtraArguments(t *testing.T) {
	_, err := runCLI(t, "tools", "list", "extra")
	if err == nil || !strings.Contains(err.Error(), "usage: ust tools list") { t.Fatalf("expected tools usage error, got %v", err) }
}

func TestInitAndConfigSet(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd(); if err != nil { t.Fatal(err) }
	if err := os.Chdir(dir); err != nil { t.Fatal(err) }
	defer os.Chdir(old)
	if _, err := runCLI(t, "init"); err != nil { t.Fatal(err) }
	configPath := filepath.Join(dir, "ust.yaml")
	if _, err := os.Stat(configPath); err != nil { t.Fatal(err) }
	if _, err := runCLI(t, "config", "set", "paths.provider_config_dir", "runtime-config"); err != nil { t.Fatal(err) }
	output, err := runCLI(t, "config", "show", "--json")
	if err != nil { t.Fatal(err) }
	var result struct { Paths map[string]string `json:"paths"` }
	if err := json.Unmarshal([]byte(output), &result); err != nil { t.Fatal(err) }
	if result.Paths["provider_config_dir"] != filepath.Join(dir, "runtime-config") { t.Fatalf("unexpected resolved provider directory: %+v", result.Paths) }
}

func TestProvidersConfigureWritesCredentialsWithoutEchoingSecret(t *testing.T) {
	dir := t.TempDir()
	configDir := filepath.Join(dir, "config")
	providerDir := filepath.Join(configDir, "providers", "vultr")
	if err := os.MkdirAll(providerDir, 0700); err != nil { t.Fatal(err) }
	provider := "schema_version: \"1\"\nprovider:\n  id: vultr\n  name: Vultr\napi:\n  base_url: https://api.vultr.com/v2\n  allowed_hosts: [api.vultr.com]\n  timeout: 30s\nauth_profiles:\n  main:\n    type: bearer\n    credential_ref: main\n"
	if err := os.WriteFile(filepath.Join(providerDir, "provider.yaml"), []byte(provider), 0600); err != nil { t.Fatal(err) }
	configPath := filepath.Join(dir, "ust.yaml")
	config := "schema_version: 1\npaths:\n  provider_config_dir: " + configDir + "\n  database: state.db\n"
	if err := os.WriteFile(configPath, []byte(config), 0600); err != nil { t.Fatal(err) }
	secret := "local-test-secret"
	var stdout, stderr bytes.Buffer
	err := Run(context.Background(), []string{"--config", configPath, "providers", "configure", "vultr", "main", "-"},
		strings.NewReader("{\"token\":\"" + secret + "\"}"), &stdout, &stderr)
	if err != nil { t.Fatal(err) }
	if strings.Contains(stdout.String(), secret) { t.Fatal("CLI echoed credential value") }
	if !strings.Contains(stdout.String(), "saved_fields") { t.Fatalf("unexpected response: %s", stdout.String()) }
	contents, err := os.ReadFile(filepath.Join(configDir, "credentials.yaml"))
	if err != nil { t.Fatal(err) }
	if !strings.Contains(string(contents), secret) { t.Fatal("credential was not saved") }
}

func TestConfigFlagCanFollowCommand(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "ust.yaml")
	if err := os.WriteFile(configPath, []byte("schema_version: 1\npaths:\n  provider_config_dir: config\n  database: state.db\n"), 0600); err != nil { t.Fatal(err) }
	output, err := runCLI(t, "info", "--config", configPath, "--json")
	if err != nil { t.Fatal(err) }
	if !strings.Contains(output, "ust.yaml") { t.Fatalf("config path missing from info: %s", output) }
}

func TestConfigsSummaryReportsDefaultAndEffectiveAPIEndpoint(t *testing.T) {
    configs := []providerconfig.Config{{
        Provider: providerconfig.Provider{ID: "vultr", Name: "Vultr"},
        API: providerconfig.API{
            DefaultBaseURL: "https://api.vultr.com/v2",
            BaseURL: "https://api.vultr.com/custom",
        },
        AuthProfiles: map[string]providerconfig.Auth{},
        Operations: map[string]providerconfig.Operation{"discover": {Effect: "read", Method: "GET", Path: "/os"}},
    }}
    summaries := configsSummary(configs)
    if len(summaries) != 1 { t.Fatalf("expected one provider summary, got %d", len(summaries)) }
    got := summaries[0]
    if got.DefaultAPIBaseURL != "https://api.vultr.com/v2" { t.Fatalf("unexpected default API URL: %q", got.DefaultAPIBaseURL) }
    if got.APIBaseURL != "https://api.vultr.com/custom" { t.Fatalf("unexpected effective API URL: %q", got.APIBaseURL) }
    if !got.APIBaseURLOverridden { t.Fatal("expected API endpoint override to be reported") }
}
