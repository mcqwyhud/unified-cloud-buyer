package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func TestConfigFlagCanFollowCommand(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "ust.yaml")
	if err := os.WriteFile(configPath, []byte("schema_version: 1\npaths:\n  provider_config_dir: config\n  database: state.db\n"), 0600); err != nil { t.Fatal(err) }
	output, err := runCLI(t, "info", "--config", configPath, "--json")
	if err != nil { t.Fatal(err) }
	if !strings.Contains(output, "ust.yaml") { t.Fatalf("config path missing from info: %s", output) }
}
