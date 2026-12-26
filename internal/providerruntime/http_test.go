package providerruntime

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
)

func testConfig(serverURL string) providerconfig.Config {
	return providerconfig.Config{
		SchemaVersion: "1",
		Provider: providerconfig.Provider{ID:"test-cloud", Name:"Test Cloud"},
		API: providerconfig.API{BaseURL:serverURL, AllowedHosts:[]string{"127.0.0.1"}, Timeout:providerconfig.Duration(2*time.Second)},
		Operations: map[string]providerconfig.Operation{
			"discover": {Effect:"read", Method:"GET", Path:"/products"},
			"purchase": {Effect:"write", Method:"POST", Path:"/orders", SuccessStatus:[]int{200,201}, DefinitiveFailureStatus:[]int{400,401}},
		},
	}
}

func TestRuntimeExecutesConfiguredOperation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/products" || r.Method != http.MethodGet { t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path) }
		w.Header().Set("Content-Type","application/json")
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer server.Close()
	cfg := testConfig(server.URL)
	response, err := New(nil).Do(context.Background(), cfg, "discover", nil)
	if err != nil { t.Fatal(err) }
	if response.StatusCode != 200 || string(response.Body) != `{"items":[]}` { t.Fatalf("unexpected response: %+v", response) }
}

func TestRuntimeInjectsBearerTokenFromConfig(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret-token" { t.Errorf("unexpected authorization: %q", got) }
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	cfg := testConfig(server.URL)
	cfg.AuthProfiles = map[string]providerconfig.Auth{"default":{Type:"bearer",CredentialRef:"main",Token:"secret-token"}}
	op := cfg.Operations["discover"]; op.AuthProfile="default"; cfg.Operations["discover"]=op
	if _, err := New(nil).Do(context.Background(), cfg, "discover", nil); err != nil { t.Fatal(err) }
}

func TestRuntimeTreatsAmbiguousWriteStatusAsUnknown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusInternalServerError) }))
	defer server.Close()
	_, err := New(nil).Do(context.Background(), testConfig(server.URL), "purchase", map[string]string{"sku":"x"})
	if !errors.Is(err, ErrResultUnknown) { t.Fatalf("expected unknown result, got %v", err) }
}

func TestRuntimeRecognizesDefinitiveWriteRejection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadRequest) }))
	defer server.Close()
	_, err := New(nil).Do(context.Background(), testConfig(server.URL), "purchase", map[string]string{"sku":"x"})
	if err == nil || errors.Is(err, ErrResultUnknown) { t.Fatalf("expected definitive rejection, got %v", err) }
}

func TestRuntimeWriteTimeoutIsUnknown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(100*time.Millisecond); _, _ = w.Write([]byte(`{}`)) }))
	defer server.Close()
	cfg := testConfig(server.URL)
	cfg.API.Timeout = providerconfig.Duration(10*time.Millisecond)
	_, err := New(nil).Do(context.Background(), cfg, "purchase", map[string]string{"sku":"x"})
	if !errors.Is(err, ErrResultUnknown) { t.Fatalf("expected unknown result, got %v", err) }
}

func TestRuntimeRejectsNonJSONAndResponseTooLarge(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(strings.Repeat("x", 20))) }))
	defer server.Close()
	cfg := testConfig(server.URL)
	op := cfg.Operations["discover"]; op.MaxResponseBytes=8; cfg.Operations["discover"]=op
	if _, err := New(nil).Do(context.Background(), cfg, "discover", nil); err == nil { t.Fatal("expected response limit error") }
}

func TestRuntimeMissingFileCredentialFailsClosed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) }))
	defer server.Close()
	cfg := testConfig(server.URL)
	cfg.AuthProfiles = map[string]providerconfig.Auth{"default":{Type:"bearer",CredentialRef:"main"}}
	op := cfg.Operations["discover"]; op.AuthProfile="default"; cfg.Operations["discover"]=op
	if _, err := New(nil).Do(context.Background(), cfg, "discover", nil); err == nil { t.Fatal("expected missing credential error") }
}

func TestRuntimeRejectsReadRequestBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) }))
	defer server.Close()
	_, err := New(nil).Do(context.Background(), testConfig(server.URL), "discover", map[string]string{"filter":"x"})
	if err == nil { t.Fatal("expected read request body rejection") }
}

func TestRuntimeIncludesSanitizedProviderErrorMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"invalid token=must-not-leak","error":"API key rejected"}`))
	}))
	defer server.Close()
	_, err := New(nil).Do(context.Background(), testConfig(server.URL), "discover", nil)
	if err == nil { t.Fatal("expected unauthorized provider response") }
	if !strings.Contains(err.Error(), "HTTP status 401") { t.Fatalf("status missing from error: %v", err) }
	if !strings.Contains(err.Error(), "[redacted]") || strings.Contains(err.Error(), "must-not-leak") {
		t.Fatalf("provider error detail was not safely redacted: %v", err)
	}
	if !strings.Contains(err.Error(), "API key rejected") { t.Fatalf("provider message missing: %v", err) }
}

