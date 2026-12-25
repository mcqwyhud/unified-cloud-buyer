package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"path/filepath"
	"testing"
)

func TestVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := Run(context.Background(), []string{"version"}, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "0.2.0-dev") {
		t.Fatalf("unexpected version output: %q", stdout.String())
	}
}

func TestUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := Run(context.Background(), []string{"not-a-command"}, strings.NewReader(""), &stdout, &stderr)
	if err == nil {
		t.Fatal("expected unknown command error")
	}
}

func TestProvidersValidateShippedConfiguration(t *testing.T) {
	configDir:=filepath.Join("..","..","config")
	t.Setenv("UST_CONFIG_DIR",configDir)
	var stdout,stderr bytes.Buffer
	if err:=Run(context.Background(),[]string{"providers","validate"},strings.NewReader(""),&stdout,&stderr); err!=nil { t.Fatal(err) }
	if !strings.Contains(stdout.String(),"validated ") || !strings.Contains(stdout.String()," provider configuration(s)") { t.Fatalf("unexpected output: %q",stdout.String()) }
}

func TestToolsListPrintsManifestWithoutLoadingProviderConfig(t *testing.T) {
	t.Setenv("UST_CONFIG_DIR", filepath.Join(t.TempDir(), "does-not-exist"))
	var stdout, stderr bytes.Buffer
	if err := Run(context.Background(), []string{"tools", "list"}, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		SchemaVersion int `json:"schemaVersion"`
		Tools []struct {
			ID string `json:"id"`
			Effect string `json:"effect"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &manifest); err != nil {
		t.Fatalf("manifest is not valid JSON: %v", err)
	}
	if manifest.SchemaVersion != 1 {
		t.Fatalf("unexpected manifest schema version: %d", manifest.SchemaVersion)
	}
	if len(manifest.Tools) != 10 {
		t.Fatalf("expected 10 manifest tools, got %d", len(manifest.Tools))
	}
	if manifest.Tools[0].ID == "" || manifest.Tools[0].Effect == "" {
		t.Fatalf("manifest tool is missing required fields: %+v", manifest.Tools[0])
	}
}

func TestToolsListRejectsExtraArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := Run(context.Background(), []string{"tools", "list", "extra"}, strings.NewReader(""), &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "usage: ust tools list") {
		t.Fatalf("expected tools usage error, got %v", err)
	}
}
