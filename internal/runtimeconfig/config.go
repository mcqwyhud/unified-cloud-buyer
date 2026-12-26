package runtimeconfig

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const DefaultFilename = "ust.yaml"

type Config struct {
	SchemaVersion int   `yaml:"schema_version" json:"schema_version"`
	Paths         Paths `yaml:"paths" json:"paths"`
}

type Paths struct {
	ProviderConfigDir string `yaml:"provider_config_dir" json:"provider_config_dir"`
	Database          string `yaml:"database" json:"database"`
}

type Resolved struct {
	ConfigPath        string `json:"config_path"`
	ProviderConfigDir string `json:"provider_config_dir"`
	Database          string `json:"database"`
}

func DefaultPath() (string, error) {
	wd, err := os.Getwd()
	if err != nil { return "", err }
	return filepath.Join(wd, DefaultFilename), nil
}

func Default() Config {
	return Config{SchemaVersion: 1, Paths: Paths{ProviderConfigDir: "config", Database: defaultDatabasePath()}}
}

func Load(filename string) (Config, error) {
	if strings.TrimSpace(filename) == "" { return Config{}, errors.New("config file path is required") }
	data, err := os.ReadFile(filename)
	if err != nil { return Config{}, fmt.Errorf("read config file: %w", err) }
	if len(data) == 0 || len(data) > 1<<20 { return Config{}, errors.New("config file must be between 1 byte and 1 MiB") }
	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true)
	cfg := Default()
	if err := decoder.Decode(&cfg); err != nil { return Config{}, fmt.Errorf("decode config file: %w", err) }
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF { if err == nil { return Config{}, errors.New("config file must contain exactly one YAML document") }; return Config{}, fmt.Errorf("decode trailing YAML: %w", err) }
	if cfg.SchemaVersion != 1 { return Config{}, fmt.Errorf("unsupported schema_version %d", cfg.SchemaVersion) }
	if strings.TrimSpace(cfg.Paths.ProviderConfigDir) == "" { return Config{}, errors.New("paths.provider_config_dir is required") }
	if strings.TrimSpace(cfg.Paths.Database) == "" { return Config{}, errors.New("paths.database is required") }
	return cfg, nil
}

func Resolve(filename string, cfg Config) (Resolved, error) {
	absoluteConfig, err := filepath.Abs(filename)
	if err != nil { return Resolved{}, err }
	base := filepath.Dir(absoluteConfig)
	providerDir := expandHome(cfg.Paths.ProviderConfigDir)
	if !filepath.IsAbs(providerDir) { providerDir = filepath.Join(base, providerDir) }
	dbPath := expandHome(cfg.Paths.Database)
	if !filepath.IsAbs(dbPath) { dbPath = filepath.Join(base, dbPath) }
	providerDir, err = filepath.Abs(filepath.Clean(providerDir)); if err != nil { return Resolved{}, err }
	dbPath, err = filepath.Abs(filepath.Clean(dbPath)); if err != nil { return Resolved{}, err }
	return Resolved{ConfigPath:absoluteConfig, ProviderConfigDir:providerDir, Database:dbPath}, nil
}

func LoadResolved(filename string) (Config, Resolved, error) {
	cfg, err := Load(filename); if err != nil { return Config{}, Resolved{}, err }
	resolved, err := Resolve(filename, cfg)
	return cfg, resolved, err
}

func Write(filename string, cfg Config) error {
	if cfg.SchemaVersion == 0 { cfg.SchemaVersion = 1 }
	if cfg.SchemaVersion != 1 || strings.TrimSpace(cfg.Paths.ProviderConfigDir) == "" || strings.TrimSpace(cfg.Paths.Database) == "" {
		return errors.New("invalid UST configuration")
	}
	data, err := yaml.Marshal(cfg); if err != nil { return err }
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0700); err != nil { return err }
	tmp, err := os.CreateTemp(dir, ".ust-config-*.yaml"); if err != nil { return err }
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0600); err != nil { tmp.Close(); return err }
	if _, err := tmp.Write(data); err != nil { tmp.Close(); return err }
	if err := tmp.Sync(); err != nil { tmp.Close(); return err }
	if err := tmp.Close(); err != nil { return err }
	return replaceFile(tmpName, filename)
}

func defaultDatabasePath() string {
	if value := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); value != "" && filepath.Separator == '\\' {
		return filepath.Join(value, "ust", "state.db")
	}
	if value := strings.TrimSpace(os.Getenv("XDG_STATE_HOME")); value != "" {
		return filepath.Join(value, "ust", "state.db")
	}
	home, err := os.UserHomeDir()
	if err != nil { return filepath.Join(".local", "state", "ust", "state.db") }
	return filepath.Join(home, ".local", "state", "ust", "state.db")
}

func expandHome(value string) string {
	if value == "~" {
		if home, err := os.UserHomeDir(); err == nil { return home }
	}
	if strings.HasPrefix(value, "~/") || strings.HasPrefix(value, "~\\") {
		if home, err := os.UserHomeDir(); err == nil {
			rest := strings.TrimLeft(value[2:], "/\\")
			return filepath.Join(home, filepath.FromSlash(rest))
		}
	}
	return value
}
