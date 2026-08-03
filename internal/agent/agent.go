package agent

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// Provider is a backend CLI (claude, codex, opencode, ...) that can execute
// a package's markdown body as an agent prompt and summarize it without tools.
type Provider interface {
	// Name returns the provider identifier as used in CLAWX_PROVIDER.
	Name() string

	// Run executes the package. Stdio is inherited so the provider's TUI renders.
	// params are resolved package parameters prepended to the prompt body.
	// Returns the child process exit code, wall-clock duration in ms, and any exec error.
	Run(p *pkg.Package, params map[string]string, userPrompt string) (int, int64, error)

	// Summarize asks the provider to describe what the package would do,
	// with no tools granted. Output is written to stdout.
	Summarize(p *pkg.Package) error

	// Recommend asks the provider which packages the user should install next,
	// given a briefing built by internal/recommend. Like Summarize, this is a
	// read-only invocation with no tools granted. Output is written to stdout.
	Recommend(briefing string) error
}

// Get returns the provider selected by CLAWX_PROVIDER (default: "claude").
func Get() (Provider, error) {
	name := strings.ToLower(strings.TrimSpace(os.Getenv("CLAWX_PROVIDER")))
	if name == "" {
		name = "claude"
	}
	switch name {
	case "claude":
		return &claudeProvider{}, nil
	case "codex":
		return &codexProvider{}, nil
	case "opencode":
		return &opencodeProvider{}, nil
	case "gemini":
		return &geminiProvider{}, nil
	case "agy", "antigravity":
		return &agyProvider{}, nil
	default:
		return nil, fmt.Errorf("unknown CLAWX_PROVIDER %q (supported: claude, codex, opencode, gemini, agy)", name)
	}
}

// findBinary returns the path to a CLI binary. If CLAWX_PROVIDER_BIN is set
// and non-empty, it overrides PATH lookup. Otherwise PATH is searched, then
// a small set of common install locations.
func findBinary(name string) (string, error) {
	if override := strings.TrimSpace(os.Getenv("CLAWX_PROVIDER_BIN")); override != "" {
		if _, err := os.Stat(override); err == nil {
			return override, nil
		}
		return "", fmt.Errorf("CLAWX_PROVIDER_BIN=%s does not exist", override)
	}
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	for _, c := range []string{
		os.ExpandEnv("$HOME/.local/bin/" + name),
		"/usr/local/bin/" + name,
		"/opt/homebrew/bin/" + name,
	} {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("%s CLI not found in PATH or common locations", name)
}
