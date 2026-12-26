package providerconfig

import (
	"fmt"
	"math"
	"reflect"
		"unicode/utf8"
)

// ValidateInputSchemaDefinition validates the deliberately bounded JSON Schema
// subset supported by UST. Unsupported keywords fail closed instead of being
// silently ignored by callers that may build forms from this metadata.
func ValidateInputSchemaDefinition(schema map[string]any) error {
	if schema == nil {
		return nil
	}
	return validateSchemaNode(schema, "$")
}

func validateSchemaNode(schema map[string]any, path string) error {
	allowed := map[string]bool{
		"type": true, "title": true, "description": true, "default": true,
		"enum": true, "properties": true, "required": true,
		"additionalProperties": true, "minimum": true, "maximum": true,
		"minLength": true, "maxLength": true, "minItems": true, "maxItems": true,
		"items": true, "advanced": true,
	}
	for key := range schema {
		if !allowed[key] {
			return fmt.Errorf("%s: unsupported input_schema keyword %q", path, key)
		}
	}
	if title, ok := schema["title"]; ok {
		if _, ok := title.(string); !ok { return fmt.Errorf("%s.title must be a string", path) }
	}
	if description, ok := schema["description"]; ok {
		if _, ok := description.(string); !ok { return fmt.Errorf("%s.description must be a string", path) }
	}
	if advanced, ok := schema["advanced"]; ok {
		if _, ok := advanced.(bool); !ok { return fmt.Errorf("%s.advanced must be a boolean", path) }
	}
	typeName, _ := schema["type"].(string)
	switch typeName {
	case "object", "array", "string", "integer", "number", "boolean":
	default:
		return fmt.Errorf("%s.type must be object, array, string, integer, number, or boolean", path)
	}
	if propertiesValue, ok := schema["properties"]; ok {
		properties, ok := asObject(propertiesValue)
		if !ok { return fmt.Errorf("%s.properties must be an object", path) }
		if typeName != "object" { return fmt.Errorf("%s.properties requires type object", path) }
		for name, childValue := range properties {
			child, ok := asObject(childValue)
			if !ok { return fmt.Errorf("%s.properties.%s must be an object", path, name) }
			if err := validateSchemaNode(child, path+".properties."+name); err != nil { return err }
		}
	}
	if requiredValue, ok := schema["required"]; ok {
		required, ok := asStringSlice(requiredValue)
		if !ok { return fmt.Errorf("%s.required must be an array of strings", path) }
		properties, _ := asObject(schema["properties"])
		seen := map[string]bool{}
		for _, name := range required {
			if name == "" || seen[name] { return fmt.Errorf("%s.required contains an empty or duplicate name", path) }
			seen[name] = true
			if _, exists := properties[name]; !exists { return fmt.Errorf("%s.required references undefined property %q", path, name) }
		}
		if typeName != "object" { return fmt.Errorf("%s.required requires type object", path) }
	}
	if additional, ok := schema["additionalProperties"]; ok {
		if _, ok := additional.(bool); !ok { return fmt.Errorf("%s.additionalProperties must be a boolean", path) }
		if typeName != "object" { return fmt.Errorf("%s.additionalProperties requires type object", path) }
	}
	if itemsValue, ok := schema["items"]; ok {
		items, ok := asObject(itemsValue)
		if !ok { return fmt.Errorf("%s.items must be an object", path) }
		if typeName != "array" { return fmt.Errorf("%s.items requires type array", path) }
		if err := validateSchemaNode(items, path+".items"); err != nil { return err }
	}
	for _, key := range []string{"minimum", "maximum"} {
		if value, ok := schema[key]; ok {
			if _, ok := asNumber(value); !ok { return fmt.Errorf("%s.%s must be numeric", path, key) }
		}
	}
	for _, key := range []string{"minLength", "maxLength", "minItems", "maxItems"} {
		if value, ok := schema[key]; ok {
			number, ok := asNumber(value)
			if !ok || number < 0 || math.Trunc(number) != number { return fmt.Errorf("%s.%s must be a non-negative integer", path, key) }
		}
	}
	if minimum, ok := asNumber(schema["minimum"]); ok {
		if maximum, exists := asNumber(schema["maximum"]); exists && minimum > maximum {
			return fmt.Errorf("%s.minimum must not exceed maximum", path)
		}
	}
	if minimum, ok := asNumber(schema["minLength"]); ok {
		if maximum, exists := asNumber(schema["maxLength"]); exists && minimum > maximum {
			return fmt.Errorf("%s.minLength must not exceed maxLength", path)
		}
	}
	if minimum, ok := asNumber(schema["minItems"]); ok {
		if maximum, exists := asNumber(schema["maxItems"]); exists && minimum > maximum {
			return fmt.Errorf("%s.minItems must not exceed maxItems", path)
		}
	}
	if values, ok := schema["enum"]; ok {
		list, ok := asSlice(values)
		if !ok || len(list) == 0 { return fmt.Errorf("%s.enum must be a non-empty array", path) }
		for _, value := range list {
			if err := validateValueType(typeName, value, path+".enum"); err != nil { return err }
		}
	}
	if defaultValue, ok := schema["default"]; ok {
		if err := validateValueAgainstSchema(schema, defaultValue, path+".default"); err != nil { return err }
	}
	return nil
}

// ValidateInput checks a JSON-decoded value against a configured input schema.
func ValidateInput(schema map[string]any, input any) error {
	if schema == nil { return nil }
	if err := ValidateInputSchemaDefinition(schema); err != nil { return err }
	return validateValueAgainstSchema(schema, input, "input")
}

func validateValueAgainstSchema(schema map[string]any, value any, path string) error {
	typeName, _ := schema["type"].(string)
	if err := validateValueType(typeName, value, path); err != nil { return err }
	if enumValue, ok := schema["enum"]; ok {
		values, _ := asSlice(enumValue)
		matched := false
		for _, candidate := range values {
			if equalJSONValue(candidate, value) { matched = true; break }
		}
		if !matched { return fmt.Errorf("%s must be one of the declared enum values", path) }
	}
	switch typeName {
	case "object":
		object, _ := asObject(value)
		properties, _ := asObject(schema["properties"])
		required, _ := asStringSlice(schema["required"])
		for _, name := range required {
			if _, exists := object[name]; !exists { return fmt.Errorf("%s.%s is required", path, name) }
		}
		for name, childValue := range object {
			childSchema, exists := properties[name]
			if !exists {
				if additional, declared := schema["additionalProperties"].(bool); declared && !additional {
					return fmt.Errorf("%s.%s is not allowed", path, name)
				}
				continue
			}
			child, _ := asObject(childSchema)
			if err := validateValueAgainstSchema(child, childValue, path+"."+name); err != nil { return err }
		}
	case "string":
		text, _ := value.(string)
		length := utf8.RuneCountInString(text)
		if minimum, ok := asNumber(schema["minLength"]); ok && float64(length) < minimum { return fmt.Errorf("%s is shorter than minLength", path) }
		if maximum, ok := asNumber(schema["maxLength"]); ok && float64(length) > maximum { return fmt.Errorf("%s is longer than maxLength", path) }
	case "integer", "number":
		number, _ := asNumber(value)
		if minimum, ok := asNumber(schema["minimum"]); ok && number < minimum { return fmt.Errorf("%s must be at least %v", path, minimum) }
		if maximum, ok := asNumber(schema["maximum"]); ok && number > maximum { return fmt.Errorf("%s must be at most %v", path, maximum) }
	case "array":
		items, _ := asSlice(value)
		if minimum, ok := asNumber(schema["minItems"]); ok && float64(len(items)) < minimum { return fmt.Errorf("%s has fewer than minItems", path) }
		if maximum, ok := asNumber(schema["maxItems"]); ok && float64(len(items)) > maximum { return fmt.Errorf("%s has more than maxItems", path) }
		if itemSchema, ok := asObject(schema["items"]); ok {
			for index, item := range items {
				if err := validateValueAgainstSchema(itemSchema, item, fmt.Sprintf("%s[%d]", path, index)); err != nil { return err }
			}
		}
	}
	return nil
}

func validateValueType(typeName string, value any, path string) error {
	valid := false
	switch typeName {
	case "object": _, valid = asObject(value)
	case "array": _, valid = asSlice(value)
	case "string": _, valid = value.(string)
	case "boolean": _, valid = value.(bool)
	case "integer":
		if number, ok := asNumber(value); ok && math.Trunc(number) == number { valid = true }
	case "number": _, valid = asNumber(value)
	}
	if !valid { return fmt.Errorf("%s must be %s", path, typeName) }
	return nil
}

func asObject(value any) (map[string]any, bool) {
	switch object := value.(type) {
	case map[string]any: return object, true
	default: return nil, false
	}
}

func asSlice(value any) ([]any, bool) {
	switch list := value.(type) {
	case []any: return list, true
	default: return nil, false
	}
}

func asStringSlice(value any) ([]string, bool) {
	list, ok := asSlice(value)
	if !ok { return nil, false }
	result := make([]string, 0, len(list))
	for _, item := range list { text, ok := item.(string); if !ok { return nil, false }; result = append(result, text) }
	return result, true
}

func asNumber(value any) (float64, bool) {
	switch number := value.(type) {
	case int: return float64(number), true
	case int32: return float64(number), true
	case int64: return float64(number), true
	case uint: return float64(number), true
	case uint64: return float64(number), true
	case float32: return float64(number), true
	case float64: return number, !math.IsNaN(number) && !math.IsInf(number, 0)
	default: return 0, false
	}
}

func equalJSONValue(left, right any) bool {
	leftNumber, leftOK := asNumber(left)
	rightNumber, rightOK := asNumber(right)
	if leftOK && rightOK { return leftNumber == rightNumber }
	return reflect.DeepEqual(left, right)
}
