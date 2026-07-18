package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/pkg"
)

// Slug converts a registry URL into a filesystem-safe cache filename.
func Slug(registryURL string) string {
	h := sha256.Sum256([]byte(registryURL))
	return hex.EncodeToString(h[:]) + ".json"
}

// CachePath returns the on-disk path for a given registry URL.
func CachePath(registryURL string) string {
	return filepath.Join(config.ConfigDir(), "cache", Slug(registryURL))
}

// LoadCache reads a cached index. Returns nil (not an error) on cache miss.
func LoadCache(registryURL string) (*pkg.CachedIndex, error) {
	data, err := os.ReadFile(CachePath(registryURL))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ci pkg.CachedIndex
	if err := json.Unmarshal(data, &ci); err != nil {
		return nil, nil // treat corrupt cache as a miss
	}
	return &ci, nil
}

// SaveCache writes a CachedIndex to disk atomically.
func SaveCache(ci *pkg.CachedIndex) error {
	data, err := json.MarshalIndent(ci, "", "  ")
	if err != nil {
		return err
	}
	path := CachePath(ci.RegistryURL)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// IsExpired reports whether the cached index has exceeded its TTL.
func IsExpired(ci *pkg.CachedIndex) bool {
	if ci == nil || ci.TTLSeconds <= 0 {
		return true
	}
	expiry := ci.FetchedAt.Add(time.Duration(ci.TTLSeconds) * time.Second)
	return time.Now().UTC().After(expiry)
}
