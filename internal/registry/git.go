package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/pkg"
)

const gitFetchTTL = 3600 * time.Second

// NormalizeGitURL canonicalizes a git source URL so we can clone it.
// Accepts: github.com/owner/repo, https://github.com/owner/repo,
// git@github.com:owner/repo.git, https://gitlab.com/.../repo, file:// paths.
func NormalizeGitURL(rawURL string) (string, error) {
	if rawURL == "" {
		return "", fmt.Errorf("empty URL")
	}

	// SSH form (git@host:path) — pass through unchanged.
	if strings.HasPrefix(rawURL, "git@") {
		return rawURL, nil
	}

	// Local path or file:// URL — pass through.
	if strings.HasPrefix(rawURL, "file://") || strings.HasPrefix(rawURL, "/") || strings.HasPrefix(rawURL, "./") {
		return rawURL, nil
	}

	// Add scheme if missing.
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", rawURL, err)
	}

	// Strip "/tree/<branch>" suffixes that humans paste from browser URLs.
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) >= 4 && parts[2] == "tree" {
		parts = parts[:2]
		u.Path = "/" + strings.Join(parts, "/")
	}

	return strings.TrimRight(u.String(), "/"), nil
}

// RepoCacheDir returns the on-disk clone path for a git URL.
func RepoCacheDir(gitURL string) string {
	h := sha256.Sum256([]byte(gitURL))
	return filepath.Join(config.ConfigDir(), "cache", "repos", hex.EncodeToString(h[:])[:16])
}

// CloneOrUpdate ensures the repo is cloned locally. When refresh is true (or TTL
// has elapsed) it runs `git fetch` + fast-forward on the checked-out ref.
// Returns the working-tree path.
func CloneOrUpdate(gitURL, ref string, refresh bool) (string, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return "", fmt.Errorf("git executable not found in PATH — install git or use --server")
	}

	dir := RepoCacheDir(gitURL)
	stampPath := filepath.Join(dir, ".clawx-last-fetch")

	if _, err := os.Stat(filepath.Join(dir, ".git")); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
			return "", err
		}
		args := []string{"clone", "--depth", "1"}
		if ref != "" {
			args = append(args, "--branch", ref)
		}
		args = append(args, gitURL, dir)
		if out, err := runGit("", args...); err != nil {
			return "", fmt.Errorf("git clone failed: %w\n%s", err, out)
		}
		_ = os.WriteFile(stampPath, []byte(time.Now().UTC().Format(time.RFC3339)), 0600)
		return dir, nil
	}

	if !refresh && !stampExpired(stampPath) {
		return dir, nil
	}

	if out, err := runGit(dir, "fetch", "--depth", "1", "origin"); err != nil {
		return dir, fmt.Errorf("git fetch failed: %w\n%s", err, out)
	}
	target := "FETCH_HEAD"
	if ref != "" {
		target = "origin/" + ref
	}
	if out, err := runGit(dir, "reset", "--hard", target); err != nil {
		return dir, fmt.Errorf("git reset failed: %w\n%s", err, out)
	}
	_ = os.WriteFile(stampPath, []byte(time.Now().UTC().Format(time.RFC3339)), 0600)
	return dir, nil
}

func stampExpired(stampPath string) bool {
	data, err := os.ReadFile(stampPath)
	if err != nil {
		return true
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	if err != nil {
		return true
	}
	return time.Since(t) > gitFetchTTL
}

func runGit(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0", // never prompt; fail fast on auth
	)
	return cmd.CombinedOutput()
}

// BuildIndexFromDir scans dir for *.md files and returns a RegistryIndex whose
// PackageURL fields are absolute file:// URIs.
func BuildIndexFromDir(dir string) (*pkg.RegistryIndex, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != dir && (name == ".git" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	index := &pkg.RegistryIndex{}
	for _, path := range files {
		raw, err := pkg.ReadFileNormalized(path)
		if err != nil {
			continue
		}
		p, err := pkg.Parse(raw)
		if err != nil {
			continue // not a clawx package — skip quietly
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			abs = path
		}
		index.Packages = append(index.Packages, pkg.RegistryEntry{
			Name:        p.Meta.Name,
			Description: p.Meta.Description,
			Version:     p.Meta.Version,
			PackageURL:  "file://" + abs,
			SHA256:      pkg.Sum(raw),
			DependsOn:   p.Meta.DependsOn,
		})
	}
	return index, nil
}
