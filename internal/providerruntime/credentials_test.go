package providerruntime

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
)

func TestRuntimeInjectsCredentialBackedCustomHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Userid") != "user-123" || r.Header.Get("Token") != "secret-token" {
			t.Errorf("missing custom auth headers: %#v", r.Header)
		}
		_, _ = w.Write([]byte(`{"code":200,"message":"success"}`))
	}))
	defer server.Close()
	cfg := testConfig(server.URL)
	cfg.AuthProfiles = map[string]providerconfig.Auth{
		"main": {Type:"headers", CredentialRef:"main", Headers:map[string]string{"Userid":"user-123","Token":"secret-token"}},
	}
	op := cfg.Operations["discover"]
	op.AuthProfile = "main"
	op.SuccessResponse = &providerconfig.ResponseCondition{Path:"code", Equals:"200"}
	cfg.Operations["discover"] = op
	if _, err := New(nil).Do(context.Background(), cfg, "discover", nil); err != nil { t.Fatal(err) }
}

func TestRuntimeRejectsBusinessFailureWithHTTP200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":400,"message":"insufficient balance"}`))
	}))
	defer server.Close()
	cfg := testConfig(server.URL)
	cfg.AuthProfiles = map[string]providerconfig.Auth{
		"main": {Type:"headers", CredentialRef:"main", Headers:map[string]string{"Userid":"user-123","Token":"secret-token"}},
	}
	op := cfg.Operations["purchase"]
	op.AuthProfile = "main"
	op.SuccessResponse = &providerconfig.ResponseCondition{Path:"code", Equals:"200"}
	cfg.Operations["purchase"] = op
	_, err := New(nil).Do(context.Background(), cfg, "purchase", map[string]string{"plan":"x"})
	if !errors.Is(err, ErrDefinitiveRejection) { t.Fatalf("expected definitive business rejection, got %v", err) }
}
