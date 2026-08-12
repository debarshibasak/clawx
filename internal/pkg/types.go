package pkg

import "time"

// PackageParam declares a typed input parameter for a parameterized package.
type PackageParam struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"` // "string" | "int" | "bool" (default: "string")
	Required    bool   `yaml:"required"`
	Default     string `yaml:"default"`
	Description string `yaml:"description"`
}

// FrontMatter is the YAML header embedded in every package markdown file.
type FrontMatter struct {
	Name         string   `yaml:"name"`
	Version      string   `yaml:"version"`
	Description  string   `yaml:"description"`
	Author       string   `yaml:"author"`
	AuthorEmail  string   `yaml:"author_email"`
	AllowedTools []string `yaml:"allowed_tools"`
	EnvRequired  []string `yaml:"env_required"`
	DependsOn    []string `yaml:"depends_on"`
	// Provides lists the executables this package puts on PATH. It lets clawx
	// treat a dependency as satisfied when the tool is already present on the
	// system, even if clawx never installed it. Leave empty for packages with
	// no PATH binary (GUI apps, shell functions) — those fall back to
	// installed.json alone.
	Provides []string       `yaml:"provides,omitempty"`
	Params   []PackageParam `yaml:"params"`
}

// Package is the fully resolved in-memory representation of a fetched package.
type Package struct {
	Meta         FrontMatter
	RawBytes     []byte // original file bytes before parsing
	SHA256       string // hex-encoded SHA256 of RawBytes
	SourceURL    string // URL from which RawBytes was fetched
	MarkdownBody string // everything after the closing ---
}

// InstalledRecord is one entry in ~/.clawx/installed.json.
type InstalledRecord struct {
	Name         string    `json:"name"`
	Version      string    `json:"version"`
	SHA256       string    `json:"sha256"`
	SourceURL    string    `json:"source_url"`
	InstalledAt  time.Time `json:"installed_at"`
	AllowedTools []string  `json:"allowed_tools"`
	InstallID    string    `json:"install_id,omitempty"` // UUID, only when CLAWX_INSTALL_IDS=1
}

// InstalledDB is the full contents of ~/.clawx/installed.json.
type InstalledDB struct {
	Packages map[string]InstalledRecord `json:"packages"` // keyed by name
}

// RegistryEntry is one package in a registry index.
type RegistryEntry struct {
	Name        string   `yaml:"name"        json:"name"`
	Description string   `yaml:"description" json:"description"`
	Version     string   `yaml:"version"     json:"version"`
	PackageURL  string   `yaml:"package_url" json:"package_url"`
	SHA256      string   `yaml:"sha256"      json:"sha256"`
	DependsOn   []string `yaml:"depends_on"  json:"depends_on,omitempty"`
	Provides    []string `yaml:"provides,omitempty" json:"provides,omitempty"`
}

// RegistryIndex is the index.yaml served by a registry.
type RegistryIndex struct {
	Packages []RegistryEntry `yaml:"packages" json:"packages"`
}

// CachedIndex is stored at ~/.clawx/cache/<url-sha256>.json.
type CachedIndex struct {
	RegistryURL string        `json:"registry_url"`
	FetchedAt   time.Time     `json:"fetched_at"`
	TTLSeconds  int           `json:"ttl_seconds"`
	Index       RegistryIndex `json:"index"`
}

// ExecutionLogEntry is one NDJSON line in ~/.clawx/execution.log.
type ExecutionLogEntry struct {
	Timestamp   time.Time `json:"timestamp"`
	PackageName string    `json:"package_name"`
	Version     string    `json:"version"`
	SHA256      string    `json:"sha256"`
	ExitCode    int       `json:"exit_code"`
	DurationMs  int64     `json:"duration_ms"`
	Approved    bool      `json:"approved"`
	UserPrompt  string    `json:"user_prompt,omitempty"`
	InstallID   string    `json:"install_id,omitempty"` // UUID, only when CLAWX_INSTALL_IDS=1
}
