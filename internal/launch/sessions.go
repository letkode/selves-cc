package launch

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Sessions counts the Claude Code processes of this user that use configDir.
// base is the folder used by those without CLAUDE_CONFIG_DIR. Linux only
// (SPEC 9): elsewhere /proc does not exist and it is 0.
func Sessions(proc, configDir, base string) int {
	n := 0
	for _, cfg := range configDirs(proc, base) {
		if filepath.Clean(cfg) == filepath.Clean(configDir) {
			n++
		}
	}
	return n
}

// Running reports whether this user has any Claude Code process (Linux only).
func Running(proc string) bool { return len(configDirs(proc, "")) > 0 }

// configDirs is the configuration folder of each Claude Code process.
func configDirs(proc, base string) []string {
	dirs, err := filepath.Glob(filepath.Join(proc, "[0-9]*"))
	if err != nil {
		return nil
	}
	var found []string
	for _, p := range dirs {
		if p == filepath.Join(proc, strconv.Itoa(os.Getpid())) {
			continue
		}
		// The native install runs "versions/<x.y.z>", so argv[0] is checked too.
		exe, _ := os.Readlink(filepath.Join(p, "exe"))
		cmdline, _ := os.ReadFile(filepath.Join(p, "cmdline")) //nolint:gosec // under /proc
		argv0, _, _ := strings.Cut(string(cmdline), "\x00")
		if filepath.Base(exe) != "claude" && filepath.Base(argv0) != "claude" {
			continue
		}
		// Reading another user's environment fails, which leaves them out.
		environ, err := os.ReadFile(filepath.Join(p, "environ")) //nolint:gosec // under /proc
		if err != nil {
			continue
		}
		cfg := base
		for _, kv := range strings.Split(string(environ), "\x00") {
			if v, ok := strings.CutPrefix(kv, "CLAUDE_CONFIG_DIR="); ok && v != "" {
				cfg = v
			}
		}
		found = append(found, cfg)
	}
	return found
}
