package registry

import (
	"fmt"
	"net/url"
	"strings"
)

// NormalizeURL rewrites github.com/org/repo → https://raw.githubusercontent.com/org/repo/main
// and leaves already-raw or http URLs unchanged.
func NormalizeURL(rawURL string) (string, error) {
	if rawURL == "" {
		return "", fmt.Errorf("empty URL")
	}

	// Add scheme if missing
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", rawURL, err)
	}

	if strings.EqualFold(u.Host, "github.com") {
		// github.com/owner/repo → https://raw.githubusercontent.com/owner/repo/main
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) < 2 {
			return "", fmt.Errorf("GitHub URL must be github.com/owner/repo, got: %s", rawURL)
		}
		owner, repo := parts[0], parts[1]
		branch := "main"
		if len(parts) >= 4 && parts[2] == "tree" {
			branch = parts[3]
		}
		return fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", owner, repo, branch), nil
	}

	// Already a raw URL or local server — strip trailing slash
	return strings.TrimRight(rawURL, "/"), nil
}

// IndexURL returns the index endpoint for a registry base URL.
func IndexURL(baseURL string) string {
	return strings.TrimRight(baseURL, "/") + "/index.yaml"
}

// DeriveName returns a short human-readable name for a registry URL.
func DeriveName(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return rawURL
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case strings.Contains(u.Host, "raw.githubusercontent.com") && len(parts) >= 2:
		return parts[0] + "/" + parts[1]
	case len(parts) >= 1 && parts[0] != "":
		return u.Host + "/" + parts[0]
	default:
		return u.Host
	}
}
