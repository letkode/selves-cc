package launch

import "path/filepath"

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

// Running reports whether this user has any Claude Code process.
func Running(proc string) bool { return len(configDirs(proc, "")) > 0 }

// unknownDir is the folder of a process whose environment cannot be read.
const unknownDir = "?"
