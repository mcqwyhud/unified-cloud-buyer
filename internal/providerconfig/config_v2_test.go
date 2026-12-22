package providerconfig

import (
	"strings"
	"testing"
)

func TestValidateAuthenticationProfiles(t *testing.T) {
	tests := []struct{name string; auth Auth; valid bool}{
		{"bearer", Auth{Type:"bearer", CredentialRef:"main"}, true},
		{"api-key-header", Auth{Type:"api_key", CredentialRef:"main", KeyLocation:"header", KeyName:"X-API-Key"}, true},
		{"api-key-query", Auth{Type:"api_key", CredentialRef:"main", KeyLocation:"query", KeyName:"api_key"}, true},
		{"basic", Auth{Type:"basic", CredentialRef:"main"}, true},
		{"unknown", Auth{Type:"custom", CredentialRef:"main"}, false},
		{"missing-key-name", Auth{Type:"api_key", CredentialRef:"main", KeyLocation:"header"}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg, err := Load(strings.NewReader(validYAML))
			if err != nil { t.Fatal(err) }
			cfg.AuthProfiles = map[string]Auth{"main":test.auth}
			err = cfg.Validate()
			if (err == nil) != test.valid { t.Fatalf("valid=%v, error=%v", test.valid, err) }
		})
	}
}

func TestValidateBodyCodecs(t *testing.T) {
	cfg, err := Load(strings.NewReader(validYAML))
	if err != nil { t.Fatal(err) }
	op := cfg.Operations["purchase"]
	op.RequestFormat = "form"
	op.ResponseFormat = "xml"
	cfg.Operations["purchase"] = op
	if err := cfg.Validate(); err != nil { t.Fatal(err) }
	op.RequestFormat = "yaml"
	cfg.Operations["purchase"] = op
	if err := cfg.Validate(); err == nil { t.Fatal("expected unsupported codec rejection") }
}

func TestFormAPIKeyRequiresFormCodec(t *testing.T) {
	cfg, err := Load(strings.NewReader(validYAML))
	if err != nil { t.Fatal(err) }
	cfg.AuthProfiles = map[string]Auth{"form":{Type:"api_key", CredentialRef:"main", KeyLocation:"form", KeyName:"api_key"}}
	discover := cfg.Operations["discover"]; discover.AuthProfile = ""; cfg.Operations["discover"] = discover
	purchase := cfg.Operations["purchase"]; purchase.AuthProfile = "form"; cfg.Operations["purchase"] = purchase
	if err := cfg.Validate(); err == nil { t.Fatal("expected form codec requirement") }
	purchase.RequestFormat = "form"; cfg.Operations["purchase"] = purchase
	if err := cfg.Validate(); err != nil { t.Fatal(err) }
}

func TestAPIKeyMappingConflictIsRejected(t *testing.T) {
	cfg, err := Load(strings.NewReader(validYAML))
	if err != nil { t.Fatal(err) }
	cfg.AuthProfiles = map[string]Auth{"key":{Type:"api_key_env",CredentialRef:"main",KeyLocation:"query",KeyName:"api_key"}}
	op := cfg.Operations["discover"]
	op.AuthProfile = "key"
	op.QueryMapping = map[string]string{"api_key":"request.parameters.api_key"}
	cfg.Operations["discover"] = op
	if err := cfg.Validate(); err == nil { t.Fatal("expected API key/query mapping conflict") }
}
