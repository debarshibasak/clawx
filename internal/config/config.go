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

// Load reads ~/.clawx/config.json. Returns an empty config if the file doesn't exist.
func Load() (*Config, error) {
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
	cfg, err := Load()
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
