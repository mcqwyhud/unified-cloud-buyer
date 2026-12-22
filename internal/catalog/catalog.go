package catalog

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const maxFileBytes = 1 << 20

type Property struct {
	Type string `yaml:"type"`
	Unit string `yaml:"unit,omitempty"`
	Enum []string `yaml:"enum,omitempty"`
}

type Capability struct {
	SchemaVersion string `yaml:"schema_version"`
	ID string `yaml:"id"`
	Version string `yaml:"version"`
	Properties map[string]Property `yaml:"properties"`
	Required []string `yaml:"required,omitempty"`
}

type Registry struct { capabilities map[string]Capability }

func LoadRegistry(dir string) (*Registry, error) {
	registry := &Registry{capabilities: make(map[string]Capability)}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil { return walkErr }
		if entry.IsDir() || (filepath.Ext(path) != ".yaml" && filepath.Ext(path) != ".yml") { return nil }
		capability, err := loadCapability(path)
		if err != nil { return fmt.Errorf("%s: %w", path, err) }
		key := capability.ID + "@" + capability.Version
		if _, exists := registry.capabilities[key]; exists { return fmt.Errorf("duplicate capability %s", key) }
		registry.capabilities[key] = capability
		return nil
	})
	if err != nil {
		if errors.Is(err, os.ErrNotExist) { return registry, nil }
		return nil, err
	}
	return registry, nil
}

func loadCapability(filename string) (Capability, error) {
	data, err := os.ReadFile(filename)
	if err != nil { return Capability{}, err }
	if len(data) > maxFileBytes { return Capability{}, errors.New("capability file exceeds 1 MiB") }
	var capability Capability
	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true)
	if err := decoder.Decode(&capability); err != nil { return Capability{}, err }
	if capability.SchemaVersion != "1" { return Capability{}, fmt.Errorf("unsupported schema_version %q", capability.SchemaVersion) }
	if capability.ID == "" || !strings.Contains(capability.ID, ".") { return Capability{}, errors.New("capability id must be namespaced") }
	if capability.Version == "" || len(capability.Properties) == 0 { return Capability{}, errors.New("capability version and properties are required") }
	for name, property := range capability.Properties {
		if name == "" { return Capability{}, errors.New("property name is empty") }
		switch property.Type { case "string", "integer", "number", "boolean", "array", "object": default: return Capability{}, fmt.Errorf("property %s has unsupported type %q", name, property.Type) }
	}
	for _, name := range capability.Required { if _, ok := capability.Properties[name]; !ok { return Capability{}, fmt.Errorf("required property %q is not defined", name) } }
	return capability, nil
}

func (r *Registry) Get(id, version string) (Capability, bool) {
	capability, ok := r.capabilities[id+"@"+version]
	return capability, ok
}

func (r *Registry) List() []Capability {
	out := make([]Capability, 0, len(r.capabilities))
	for _, capability := range r.capabilities { out = append(out, capability) }
	sort.Slice(out, func(i,j int) bool { if out[i].ID == out[j].ID { return out[i].Version < out[j].Version }; return out[i].ID < out[j].ID })
	return out
}

func (r *Registry) Validate(id, version string, attributes map[string]any) error {
	capability, ok := r.Get(id, version)
	if !ok { return fmt.Errorf("unknown capability %s@%s", id, version) }
	for _, name := range capability.Required { if _, exists := attributes[name]; !exists { return fmt.Errorf("required capability property %q is missing", name) } }
	for name, value := range attributes {
		property, exists := capability.Properties[name]
		if !exists { return fmt.Errorf("unknown capability property %q", name) }
		if !matchesType(value, property.Type) { return fmt.Errorf("capability property %q must be %s", name, property.Type) }
		if len(property.Enum) > 0 {
			text, ok := value.(string); if !ok { return fmt.Errorf("enum property %q must be a string", name) }
			found := false; for _, option := range property.Enum { if option == text { found = true; break } }
			if !found { return fmt.Errorf("capability property %q has unsupported value %q", name, text) }
		}
	}
	return nil
}

func matchesType(value any, expected string) bool {
	switch expected {
	case "string": _, ok := value.(string); return ok
	case "boolean": _, ok := value.(bool); return ok
	case "object": _, ok := value.(map[string]any); return ok
	case "array": _, ok := value.([]any); return ok
	case "integer": switch number := value.(type) { case int: return true; case int64: return true; case float64: return number == float64(int64(number)); default: return false }
	case "number": _, ok := value.(float64); return ok
	}
	return false
}
