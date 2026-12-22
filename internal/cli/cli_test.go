package cli

import (
	"bytes"
	"context"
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
	t.Setenv("BUYER_CONFIG_DIR",configDir)
	var stdout,stderr bytes.Buffer
	if err:=Run(context.Background(),[]string{"providers","validate"},strings.NewReader(""),&stdout,&stderr); err!=nil { t.Fatal(err) }
	if !strings.Contains(stdout.String(),"validated ") || !strings.Contains(stdout.String()," provider configuration(s)") { t.Fatalf("unexpected output: %q",stdout.String()) }
}
