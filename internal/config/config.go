package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Config is the full contents of ~/.clawx/config.json.
type Config struct {
	Registries []RegistryConfig `json:"registries"`
	DefaultTTL int              `json:"default_ttl_seconds"` // default: 3600
}

// Registry type constants.
const (
	RegistryTypeGit    = "git"
	RegistryTypeServer = "server"
)

// Default registry baked into every clawx install. It is merged into the
// loaded config unless already present, so `list`/`install` work without a
// prior `clawx add`. Set CLAWX_NO_DEFAULT_REGISTRY=1 to disable.
const (
	DefaultRegistryName = "debarshibasak/clawx"
	DefaultRegistryURL  = "https://raw.githubusercontent.com/debarshibasak/clawx/master/registry"
)

func defaultRegistry() RegistryConfig {
	return RegistryConfig{
		Name:   DefaultRegistryName,
		URL:    DefaultRegistryURL,
		RawURL: DefaultRegistryURL,
		Type:   RegistryTypeServer,
	}
}

// ensureDefaultRegistry prepends the built-in default registry unless the
// user already has it (by URL) or opted out via CLAWX_NO_DEFAULT_REGISTRY=1.
func ensureDefaultRegistry(cfg *Config) {
	if os.Getenv("CLAWX_NO_DEFAULT_REGISTRY") == "1" {
		return
	}
	for _, r := range cfg.Registries {
		if r.URL == DefaultRegistryURL {
			return
		}
	}
	cfg.Registries = append([]RegistryConfig{defaultRegistry()}, cfg.Registries...)
}

// RegistryConfig is one entry in the registries list.
type RegistryConfig struct {
	Name    string `json:"name"`
	URL     string `json:"url"`            // canonical location: git clone URL or server base URL
	RawURL  string `json:"raw_url"`        // as the user typed it
	Type    string `json:"type,omitempty"` // "git" (default) or "server"; empty == "server" for back-compat
	Ref     string `json:"ref,omitempty"`  // git branch/tag/commit (git type only)
	AddedAt string `json:"added_at"`
}

// EffectiveType returns the registry type, defaulting empty to "server" for legacy configs.
func (r RegistryConfig) EffectiveType() string {
	if r.Type == "" {
		return RegistryTypeServer
	}
	return r.Type
}

// ConfigDir returns the ~/.clawx directory path.
func ConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".clawx"
	}
	return filepath.Join(home, ".clawx")
}

// ConfigPath returns ~/.clawx/config.json.
func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config.json")
}

// EnsureDirs creates the ~/.clawx and ~/.clawx/cache directories if they don't exist.
func EnsureDirs() error {
	dirs := []string{
		ConfigDir(),
		filepath.Join(ConfigDir(), "cache"),
		filepath.Join(ConfigDir(), "cache", "repos"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}
	return nil
}

// Load reads ~/.clawx/config.json and merges in the built-in default
// registry (see ensureDefaultRegistry). Returns a config containing only the
// default registry if the file doesn't exist.
func Load() (*Config, error) {
	cfg, err := loadFromDisk()
	if err != nil {
		return nil, err
	}
	ensureDefaultRegistry(cfg)
	return cfg, nil
}

// loadFromDisk reads the config file verbatim, without injecting the default
// registry. Used by write paths so the built-in default is never persisted
// unless the user adds it explicitly.
func loadFromDisk() (*Config, error) {
	data, err := os.ReadFile(ConfigPath())
	if os.IsNotExist(err) {
		return &Config{DefaultTTL: 3600}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.DefaultTTL == 0 {
		cfg.DefaultTTL = 3600
	}
	return &cfg, nil
}

// Save atomically writes the config to ~/.clawx/config.json.
func Save(cfg *Config) error {
	return atomicWriteJSON(ConfigPath(), cfg)
}

// AddRegistry appends a new registry to the config, erroring on duplicate URL.
func AddRegistry(entry RegistryConfig) error {
	cfg, err := loadFromDisk()
	if err != nil {
		return err
	}
	for _, r := range cfg.Registries {
		if r.URL == entry.URL {
			return nil // already added, idempotent
		}
	}
	if entry.AddedAt == "" {
		entry.AddedAt = time.Now().UTC().Format(time.RFC3339)
	}
	cfg.Registries = append(cfg.Registries, entry)
	return Save(cfg)
}

func atomicWriteJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
