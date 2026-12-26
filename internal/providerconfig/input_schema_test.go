package providerconfig

import "testing"

func TestValidateInputSchema(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"region": map[string]any{"type": "string", "enum": []any{"cn-hangzhou", "cn-shanghai"}},
					"days": map[string]any{"type": "integer", "minimum": 1, "maximum": 90, "default": 30},
				},
				"required": []any{"region"},
				"additionalProperties": false,
			},
		},
		"required": []any{"parameters"},
		"additionalProperties": false,
	}
	if err := ValidateInputSchemaDefinition(schema); err != nil { t.Fatal(err) }
	valid := map[string]any{"parameters": map[string]any{"region": "cn-hangzhou", "days": float64(30)}}
	if err := ValidateInput(schema, valid); err != nil { t.Fatalf("valid input rejected: %v", err) }
	invalid := []struct{name string; value any}{
		{"missing required", map[string]any{"parameters": map[string]any{}}},
		{"invalid enum", map[string]any{"parameters": map[string]any{"region": "cn-beijing"}}},
		{"invalid integer", map[string]any{"parameters": map[string]any{"region": "cn-hangzhou", "days": 1.5}}},
		{"out of range", map[string]any{"parameters": map[string]any{"region": "cn-hangzhou", "days": 91}}},
		{"unknown field", map[string]any{"parameters": map[string]any{"region": "cn-hangzhou", "extra": true}}},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidateInput(schema, test.value); err == nil { t.Fatal("expected validation error") }
		})
	}
}

func TestValidateInputSchemaRejectsUnsupportedKeywords(t *testing.T) {
	if err := ValidateInputSchemaDefinition(map[string]any{"type":"object", "oneOf":[]any{}}); err == nil {
		t.Fatal("expected unsupported keyword error")
	}
}
