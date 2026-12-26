package ust

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPublicSDKTypesAreAvailable(t *testing.T) {
	var request Request
	request.Category = "compute.virtual-machine"
	var release ReleaseRequest
	release.ResourceID = "resource-1"
	if request.Category == "" || release.ResourceID == "" { t.Fatal("public SDK aliases are unavailable") }
}

func TestSDKUsesExplicitPathsAndIgnoresLegacyEnvironment(t *testing.T) {
	t.Setenv("UST_CONFIG_DIR", filepath.Join(t.TempDir(), "must-be-ignored"))
	t.Setenv("UST_DB_PATH", filepath.Join(t.TempDir(), "must-be-ignored.db"))
	client, err := New(Options{ConfigDir: "config", DatabasePath: filepath.Join(t.TempDir(), "state.db")})
	if err != nil { t.Fatal(err) }
	if err := client.Close(); err != nil { t.Fatal(err) }
}

func TestSDKLoadsSharedRuntimeConfig(t *testing.T) {
	configDir, err := filepath.Abs("config")
	if err != nil { t.Fatal(err) }
	dir := t.TempDir()
	configPath := filepath.Join(dir, "ust.yaml")
	data := []byte("schema_version: 1\npaths:\n  provider_config_dir: " + configDir + "\n  database: state.db\n")
	if err := os.WriteFile(configPath, data, 0600); err != nil { t.Fatal(err) }
	client, err := New(Options{ConfigPath: configPath})
	if err != nil { t.Fatal(err) }
	if err := client.Close(); err != nil { t.Fatal(err) }
	if _, err := os.Stat(filepath.Join(dir, "state.db")); err != nil { t.Fatal(err) }
}
