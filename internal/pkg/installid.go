package pkg

import (
	"crypto/rand"
	"fmt"
	"os"
)

// InstallIDEnabled reports whether installation ID tracking is active.
// Enabled only when CLAWX_INSTALL_IDS=1 is set in the environment.
func InstallIDEnabled() bool {
	return os.Getenv("CLAWX_INSTALL_IDS") == "1"
}

// NewInstallID generates a random UUID v4.
func NewInstallID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
