package providerconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestSaveCredentialsBearerDoesNotReturnSecret(t *testing.T) {
	root := t.TempDir()
	providerDir := filepath.Join(root, "providers", "vultr")
	if err := os.MkdirAll(providerDir, 0700); err != nil { t.Fatal(err) }
	provider := []byte("schema_version: \"1\"\nprovider:\n  id: vultr\n  name: Vultr\napi:\n  base_url: https://api.vultr.com/v2\n  allowed_hosts: [api.vultr.com]\n  timeout: 30s\nauth_profiles:\n  main:\n    type: bearer\n    credential_ref: main\n")
	if err := os.WriteFile(filepath.Join(providerDir, "provider.yaml"), provider, 0600); err != nil { t.Fatal(err) }
	fields, err := SaveCredentials(root, "vultr", "main", map[string]any{"token":"test-secret-value"})
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(fields, []string{"token"}) { t.Fatalf("unexpected saved fields: %#v", fields) }
	if string(fields[0]) == "test-secret-value" { t.Fatal("secret was returned") }
	info, err := os.Stat(filepath.Join(root, "credentials.yaml"))
	if err != nil { t.Fatal(err) }
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 { t.Fatalf("credentials mode is %o, want 600", info.Mode().Perm()) }
	loaded, err := loadCredentials(filepath.Join(root, "credentials.yaml"))
	if err != nil { t.Fatal(err) }
	if loaded.Providers["vultr"]["main"].Token != "test-secret-value" { t.Fatal("credential was not persisted") }
}

func TestSaveCredentialsRejectsWrongFieldsAndPreservesExisting(t *testing.T) {
	root := t.TempDir()
	providerDir := filepath.Join(root, "providers", "vultr")
	if err := os.MkdirAll(providerDir, 0700); err != nil { t.Fatal(err) }
	provider := []byte("schema_version: \"1\"\nprovider:\n  id: vultr\n  name: Vultr\napi:\n  base_url: https://api.vultr.com/v2\n  allowed_hosts: [api.vultr.com]\n  timeout: 30s\nauth_profiles:\n  main:\n    type: bearer\n    credential_ref: main\n")
	if err := os.WriteFile(filepath.Join(providerDir, "provider.yaml"), provider, 0600); err != nil { t.Fatal(err) }
	if _, err := SaveCredentials(root, "vultr", "main", map[string]any{"password":"wrong"}); err == nil { t.Fatal("expected unsupported field to be rejected") }
	if _, err := os.Stat(filepath.Join(root, "credentials.yaml")); !os.IsNotExist(err) { t.Fatal("invalid input must not create credentials file") }
}

func TestSaveCredentialsAcceptsOnlyAllowlistedAPIEndpoint(t *testing.T) {
	root := t.TempDir()
	providerDir := filepath.Join(root, "providers", "vultr")
	if err := os.MkdirAll(providerDir, 0700); err != nil { t.Fatal(err) }
	provider := []byte("schema_version: \"1\"\nprovider:\n  id: vultr\n  name: Vultr\napi:\n  base_url: https://api.vultr.com/v2\n  allowed_hosts: [api.vultr.com]\n  timeout: 30s\nauth_profiles:\n  main:\n    type: bearer\n    credential_ref: main\n")
	if err := os.WriteFile(filepath.Join(providerDir, "provider.yaml"), provider, 0600); err != nil { t.Fatal(err) }
	if _, err := SaveCredentials(root, "vultr", "main", map[string]any{"api_base_url":"https://api.vultr.com/custom"}); err != nil { t.Fatal(err) }
	loaded, err := loadCredentials(filepath.Join(root, "credentials.yaml"))
	if err != nil { t.Fatal(err) }
	if loaded.APIOverrides["vultr"] != "https://api.vultr.com/custom" { t.Fatal("API endpoint override was not persisted") }
	if _, err := SaveCredentials(root, "vultr", "main", map[string]any{"api_base_url":"https://attacker.invalid/api"}); err == nil {
		t.Fatal("unapproved API endpoint host must be rejected")
	}
}
