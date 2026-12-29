package profile

import (
	"crypto/sha256"
	"encoding/hex"
	"os/exec"
	"runtime"
)

// KeychainService is the macOS keychain item of a profile. Claude Code adds a
// hash of the folder when CLAUDE_CONFIG_DIR points away from the default.
// shortcut: taken from third-party sources, not documented by Claude Code; a
// miss is reported as "unknown", never as "no login".
func (s Store) KeychainService(dir string) string {
	const service = "Claude Code-credentials"
	if dir == s.Claude() {
		return service
	}
	sum := sha256.Sum256([]byte(dir))
	return service + "-" + hex.EncodeToString(sum[:])[:8]
}

// HasKeychainItem asks only whether the item exists: the secret is never read
// ("-w" is not passed).
func (s Store) HasKeychainItem(dir string) bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	return exec.Command("security", "find-generic-password", "-s", s.KeychainService(dir)).Run() == nil //nolint:gosec // fixed command
}

// DeleteKeychainItem removes the item of a profile; never the one of base.
func (s Store) DeleteKeychainItem(dir string) error {
	if dir == s.Claude() {
		return nil
	}
	return exec.Command("security", "delete-generic-password", "-s", s.KeychainService(dir)).Run() //nolint:gosec // fixed command
}
