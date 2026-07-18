package pkg

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

const maxPackageSize = 5 * 1024 * 1024 // 5 MB

// Parse splits raw bytes into FrontMatter + markdown body.
// Returns an error if no valid YAML front matter block is found.
func Parse(raw []byte) (*Package, error) {
	content := string(raw)

	const delimiter = "---"

	// Must start with ---
	if !strings.HasPrefix(strings.TrimSpace(content), delimiter) {
		return nil, fmt.Errorf("package missing YAML front matter (must begin with ---)")
	}

	// Find the opening ---
	first := strings.Index(content, delimiter)
	if first == -1 {
		return nil, fmt.Errorf("package missing opening --- delimiter")
	}

	// Find the closing --- (after the opening one)
	rest := content[first+len(delimiter):]
	second := strings.Index(rest, delimiter)
	if second == -1 {
		return nil, fmt.Errorf("package missing closing --- delimiter")
	}

	yamlContent := rest[:second]
	body := rest[second+len(delimiter):]

	var fm FrontMatter
	if err := yaml.Unmarshal([]byte(yamlContent), &fm); err != nil {
		return nil, fmt.Errorf("invalid YAML front matter: %w", err)
	}

	if fm.Name == "" {
		return nil, fmt.Errorf("package front matter missing required field: name")
	}

	return &Package{
		Meta:         fm,
		RawBytes:     raw,
		SHA256:       Sum(raw),
		MarkdownBody: strings.TrimSpace(body),
	}, nil
}

// FetchRaw downloads raw bytes from a URL without any parsing. Supports
// http(s):// and file:// schemes.
func FetchRaw(rawURL string) ([]byte, error) {
	if strings.HasPrefix(rawURL, "file://") {
		u, err := url.Parse(rawURL)
		if err != nil {
			return nil, fmt.Errorf("invalid file URL %q: %w", rawURL, err)
		}
		return ReadFileNormalized(u.Path)
	}

	resp, err := httpClient.Get(rawURL)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: HTTP %d", rawURL, resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPackageSize))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", rawURL, err)
	}

	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	return data, nil
}

// ReadFileNormalized reads a file from disk and normalizes CRLF → LF so the
// SHA matches what the HTTP path would compute.
func ReadFileNormalized(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxPackageSize {
		return nil, fmt.Errorf("package %s exceeds max size", path)
	}
	return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")), nil
}
