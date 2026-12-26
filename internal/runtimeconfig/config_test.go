package runtimeconfig

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDefaultAndResolve(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, DefaultFilename)
	cfg := Default()
	if err := Write(path, cfg); err != nil { t.Fatal(err) }
	loaded, resolved, err := LoadResolved(path)
	if err != nil { t.Fatal(err) }
	if loaded.SchemaVersion != 1 { t.Fatalf("schema version = %d", loaded.SchemaVersion) }
	if resolved.ProviderConfigDir != filepath.Join(dir, "config") { t.Fatalf("provider dir = %q", resolved.ProviderConfigDir) }
	if !filepath.IsAbs(resolved.Database) { t.Fatalf("database path is not absolute: %q", resolved.Database) }
	info, err := os.Stat(path); if err != nil { t.Fatal(err) }
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 { t.Fatalf("config permissions = %o", info.Mode().Perm()) }
	loaded.Paths.Database = "replacement.db"
	if err := Write(path, loaded); err != nil { t.Fatalf("replace existing config: %v", err) }
	replaced, err := Load(path)
	if err != nil { t.Fatal(err) }
	if replaced.Paths.Database != "replacement.db" { t.Fatalf("replacement was not persisted: %+v", replaced.Paths) }
}

func TestRejectUnknownFieldsAndUnsupportedVersion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, DefaultFilename)
	if err := os.WriteFile(path, []byte("schema_version: 1\npaths:\n  provider_config_dir: config\n  database: state.db\n  unexpected: true\n"), 0600); err != nil { t.Fatal(err) }
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "field unexpected") { t.Fatalf("expected unknown field error, got %v", err) }
	if err := os.WriteFile(path, []byte("schema_version: 2\npaths:\n  provider_config_dir: config\n  database: state.db\n"), 0600); err != nil { t.Fatal(err) }
	if _, err := Load(path); err == nil { t.Fatal("expected unsupported schema error") }
}
