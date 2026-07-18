package log

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/pkg"
)

var mu sync.Mutex

// LogPath returns ~/.clawx/execution.log.
func LogPath() string {
	return filepath.Join(config.ConfigDir(), "execution.log")
}

// Append writes one ExecutionLogEntry as a single NDJSON line.
func Append(entry *pkg.ExecutionLogEntry) error {
	mu.Lock()
	defer mu.Unlock()

	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	f, err := os.OpenFile(LogPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(append(data, '\n'))
	return err
}

// ReadAll reads all entries from the log file in chronological order.
func ReadAll() ([]pkg.ExecutionLogEntry, error) {
	f, err := os.Open(LogPath())
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var entries []pkg.ExecutionLogEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var e pkg.ExecutionLogEntry
		if err := json.Unmarshal(line, &e); err != nil {
			continue // skip malformed lines
		}
		entries = append(entries, e)
	}
	return entries, scanner.Err()
}
