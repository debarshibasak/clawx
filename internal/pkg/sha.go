package pkg

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
)

// Sum returns the lowercase hex SHA256 of b.
func Sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Verify returns an error if Sum(b) != expected (case-insensitive).
// If expected is empty, Verify is a no-op (trust-on-first-use path).
func Verify(b []byte, expected string) error {
	if expected == "" {
		return nil
	}
	actual := Sum(b)
	if subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) != 1 {
		return fmt.Errorf("SHA256 mismatch: expected %s, got %s", expected, actual)
	}
	return nil
}
