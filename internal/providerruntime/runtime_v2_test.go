package providerruntime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerconfig"
)

func TestRuntimeFormAPIKeyAndXMLResponse(t *testing.T) {
	t.Setenv("TEST_FORM_API_KEY", "form-secret")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { t.Errorf("unexpected method: %s", r.Method) }
		if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" { t.Errorf("unexpected content type: %s", r.Header.Get("Content-Type")) }
		if err := r.ParseForm(); err != nil { t.Error(err) }
		if r.Form.Get("veid") != "123" || r.Form.Get("api_key") != "form-secret" || r.Form.Get("action") != "start" { t.Errorf("unexpected form values: %#v", r.Form) }
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<?xml version="1.0"?><response><error>0</error><message>ok</message></response>`))
	}))
	defer server.Close()
	cfg := testConfig(server.URL)
	cfg.AuthProfiles = map[string]providerconfig.Auth{"kiwivm": {Type:"api_key_env", KeyEnv:"TEST_FORM_API_KEY", KeyLocation:"form", KeyName:"api_key"}}
	cfg.Operations["purchase"] = providerconfig.Operation{Effect:"write", Method:"POST", Path:"/v1/start", AuthProfile:"kiwivm", RequestFormat:"form", ResponseFormat:"xml"}
	response, err := New(nil).Do(context.Background(), cfg, "purchase", map[string]any{"veid":"123", "action":"start"})
	if err != nil { t.Fatal(err) }
	var decoded map[string]any
	if err := json.Unmarshal(response.Body, &decoded); err != nil { t.Fatal(err) }
	if decoded["response"].(map[string]any)["error"] != "0" { t.Fatalf("unexpected XML conversion: %s", response.Body) }
}

func TestRuntimeAPIKeyHeaderAndQuery(t *testing.T) {
	for _, location := range []string{"header", "query"} {
		t.Run(location, func(t *testing.T) {
			t.Setenv("TEST_API_KEY", "secret-value")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if location == "header" && r.Header.Get("X-API-Key") != "secret-value" { t.Errorf("missing API key header") }
				if location == "query" && r.URL.Query().Get("api_key") != "secret-value" { t.Errorf("missing API key query parameter") }
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()
			cfg := testConfig(server.URL)
			cfg.AuthProfiles = map[string]providerconfig.Auth{"key": {Type:"api_key_env", KeyEnv:"TEST_API_KEY", KeyLocation:location, KeyName:map[string]string{"header":"X-API-Key","query":"api_key"}[location]}}
			op := cfg.Operations["discover"]; op.AuthProfile = "key"; cfg.Operations["discover"] = op
			if _, err := New(nil).Do(context.Background(), cfg, "discover", nil); err != nil { t.Fatal(err) }
		})
	}
}

func TestRuntimeBasicAuthFromEnvironment(t *testing.T) {
	t.Setenv("TEST_BASIC_USER", "buyer")
	t.Setenv("TEST_BASIC_PASSWORD", "secret")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "buyer" || pass != "secret" { t.Errorf("unexpected Basic auth: %q %q %v", user, pass, ok) }
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	cfg := testConfig(server.URL)
	cfg.AuthProfiles = map[string]providerconfig.Auth{"basic": {Type:"basic_env", UsernameEnv:"TEST_BASIC_USER", PasswordEnv:"TEST_BASIC_PASSWORD"}}
	op := cfg.Operations["discover"]; op.AuthProfile = "basic"; cfg.Operations["discover"] = op
	if _, err := New(nil).Do(context.Background(), cfg, "discover", nil); err != nil { t.Fatal(err) }
}

func TestFormCodecEscapesQueryCharacters(t *testing.T) {
	got, _, err := EncodeBody("form", map[string]any{"value":"a&b=c"}, "")
	if err != nil { t.Fatal(err) }
	values, err := url.ParseQuery(string(got)); if err != nil { t.Fatal(err) }
	if values.Get("value") != "a&b=c" { t.Fatalf("unexpected form encoding: %s", got) }
}

func TestRuntimeRejectsUndeclaredRequestParameters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) }))
	defer server.Close()
	cfg := testConfig(server.URL)
	_, err := New(nil).DoWithOptions(context.Background(), cfg, "discover", nil, RequestOptions{Query:map[string]string{"arbitrary":"value"}})
	if err == nil { t.Fatal("expected undeclared query parameter rejection") }
}
