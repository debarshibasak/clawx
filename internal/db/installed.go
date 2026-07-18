package db

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/pkg"
)

// DBPath returns ~/.clawx/installed.json.
func DBPath() string {
	return filepath.Join(config.ConfigDir(), "installed.json")
}

// Load reads the installed DB. Returns an empty DB (not an error) if the file is absent.
func Load() (*pkg.InstalledDB, error) {
	data, err := os.ReadFile(DBPath())
	if os.IsNotExist(err) {
		return &pkg.InstalledDB{Packages: make(map[string]pkg.InstalledRecord)}, nil
	}
	if err != nil {
		return nil, err
	}
	var db pkg.InstalledDB
	if err := json.Unmarshal(data, &db); err != nil {
		return nil, err
	}
	if db.Packages == nil {
		db.Packages = make(map[string]pkg.InstalledRecord)
	}
	return &db, nil
}

// Save atomically writes the installed DB to disk.
func Save(db *pkg.InstalledDB) error {
	return atomicWriteJSON(DBPath(), db)
}

// Get returns the InstalledRecord for name, and whether it exists.
func Get(db *pkg.InstalledDB, name string) (pkg.InstalledRecord, bool) {
	r, ok := db.Packages[name]
	return r, ok
}

// Put inserts or replaces the record for name.
func Put(db *pkg.InstalledDB, record pkg.InstalledRecord) {
	db.Packages[record.Name] = record
}

// Remove deletes the record for name; no-op if absent.
func Remove(db *pkg.InstalledDB, name string) {
	delete(db.Packages, name)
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
