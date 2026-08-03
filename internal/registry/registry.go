package registry

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/pkg"
	"gopkg.in/yaml.v3"
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

const maxIndexSize = 10 * 1024 * 1024 // 10 MB

// Fetch downloads and parses a registry index from the given URL (bypasses cache).
func Fetch(registryURL string) (*pkg.RegistryIndex, error) {
	indexURL := IndexURL(registryURL)
	resp, err := httpClient.Get(indexURL)
	if err != nil {
		return nil, fmt.Errorf("fetching index from %s: %w", indexURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching index from %s: HTTP %d", indexURL, resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxIndexSize))
	if err != nil {
		return nil, fmt.Errorf("reading index from %s: %w", indexURL, err)
	}

	var index pkg.RegistryIndex
	if err := yaml.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("parsing index from %s: %w", indexURL, err)
	}

	return &index, nil
}

// isUnreachable reports whether err is a transport-level failure reaching a
// registry (connection refused, DNS failure, timeout) rather than a bad
// response. Unreachable registries are skipped silently by FetchAll.
func isUnreachable(err error) bool {
	var urlErr *url.Error
	return errors.As(err, &urlErr)
}

// FetchResult bundles an index result from a single registry.
type FetchResult struct {
	RegistryURL string
	Index       *pkg.RegistryIndex
	Err         error
}

// FetchAll fetches (or loads from cache) indexes for all configured registries.
// Fetches are performed concurrently. Returns a map keyed by registry URL.
// Non-fatal errors (e.g. a bad response or unparsable index) are returned in
// the results; registries that are simply unreachable are skipped silently.
func FetchAll(cfg *config.Config, forceRefresh bool) (map[string]*pkg.RegistryIndex, []error) {
	results := make(map[string]*pkg.RegistryIndex)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errs []error
	var errMu sync.Mutex

	for _, reg := range cfg.Registries {
		wg.Add(1)
		go func(reg config.RegistryConfig) {
			defer wg.Done()

			var (
				index *pkg.RegistryIndex
				err   error
			)

			switch reg.EffectiveType() {
			case config.RegistryTypeGit:
				var dir string
				dir, err = CloneOrUpdate(reg.URL, reg.Ref, forceRefresh)
				if err != nil {
					errMu.Lock()
					errs = append(errs, fmt.Errorf("registry %s: %w", reg.Name, err))
					errMu.Unlock()
					return
				}
				index, err = BuildIndexFromDir(dir)
				if err != nil {
					errMu.Lock()
					errs = append(errs, fmt.Errorf("registry %s: %w", reg.Name, err))
					errMu.Unlock()
					return
				}
			default: // server
				if !forceRefresh {
					ci, _ := LoadCache(reg.URL)
					if ci != nil && !IsExpired(ci) {
						mu.Lock()
						results[reg.URL] = &ci.Index
						mu.Unlock()
						return
					}
				}
				index, err = Fetch(reg.URL)
				if err != nil {
					if !isUnreachable(err) {
						errMu.Lock()
						errs = append(errs, fmt.Errorf("registry %s: %w", reg.Name, err))
						errMu.Unlock()
					}
					return
				}
				_ = SaveCache(&pkg.CachedIndex{
					RegistryURL: reg.URL,
					FetchedAt:   time.Now().UTC(),
					TTLSeconds:  cfg.DefaultTTL,
					Index:       *index,
				})
			}

			mu.Lock()
			results[reg.URL] = index
			mu.Unlock()
		}(reg)
	}

	wg.Wait()
	return results, errs
}

// FindPackage searches loaded indexes for a package by name and optional version.
// version="" means "any version". Returns the entry and registry URL, or error if not found.
func FindPackage(indexes map[string]*pkg.RegistryIndex, name, version string) (pkg.RegistryEntry, string, error) {
	nameLower := strings.ToLower(name)
	for registryURL, index := range indexes {
		for _, entry := range index.Packages {
			if strings.ToLower(entry.Name) != nameLower {
				continue
			}
			if version != "" && entry.Version != version {
				continue
			}
			return entry, registryURL, nil
		}
	}
	if version != "" {
		return pkg.RegistryEntry{}, "", fmt.Errorf("package %q version %q not found in any registry", name, version)
	}
	return pkg.RegistryEntry{}, "", fmt.Errorf("package %q not found in any registry", name)
}
