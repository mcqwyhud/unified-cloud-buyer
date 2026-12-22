package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Product struct {
	ID string `yaml:"id"`
	Category string `yaml:"category"`
	Name string `yaml:"name"`
	Capabilities []ProductCapability `yaml:"capabilities"`
	Attributes map[string]any `yaml:"attributes,omitempty"`
}

type ProductCapability struct {
	ID string `yaml:"id"`
	Version string `yaml:"version"`
	Attributes map[string]any `yaml:"attributes"`
}

type ProductFile struct {
	SchemaVersion string `yaml:"schema_version"`
	Products []Product `yaml:"products"`
}

func LoadProducts(providerDir string, registry *Registry) (ProductFile, error) {
	filename := filepath.Join(providerDir, "products.yaml")
	data, err := os.ReadFile(filename)
	if err != nil { return ProductFile{}, err }
	if len(data) > maxFileBytes { return ProductFile{}, errors.New("products.yaml exceeds 1 MiB") }
	var file ProductFile
	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true)
	if err := decoder.Decode(&file); err != nil { return ProductFile{}, err }
	if file.SchemaVersion != "1" { return ProductFile{}, fmt.Errorf("unsupported products schema_version %q", file.SchemaVersion) }
	if len(file.Products)==0 { return ProductFile{}, errors.New("products.yaml must define at least one product") }
	seen := map[string]struct{}{}
	for _, product := range file.Products {
		if product.ID == "" || product.Category == "" || product.Name == "" { return ProductFile{}, errors.New("product id, category, and name are required") }
		if _, exists := seen[product.ID]; exists { return ProductFile{}, fmt.Errorf("duplicate product id %q", product.ID) }
		seen[product.ID] = struct{}{}
		if len(product.Capabilities) == 0 { return ProductFile{}, fmt.Errorf("product %s has no capabilities", product.ID) }
		for _, capability := range product.Capabilities {
			if err := registry.Validate(capability.ID, capability.Version, capability.Attributes); err != nil { return ProductFile{}, fmt.Errorf("product %s: %w", product.ID, err) }
		}
	}
	return file, nil
}

func (p Product) JSONAttributes() (map[string]json.RawMessage, error) {
	out := make(map[string]json.RawMessage, len(p.Attributes))
	for key, value := range p.Attributes { encoded, err := json.Marshal(value); if err != nil { return nil, err }; out[key] = encoded }
	return out, nil
}
