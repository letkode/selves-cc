// Package launch finds Claude Code and starts it with the environment of a
// profile (SPEC 5).
package launch

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"go.letkode.cl/selves/internal/buildinfo"
)

const shimMark = "# " + buildinfo.Name + "-shim"

// The ways Claude Code can be impossible to start.
var (
	ErrNotFound      = errors.New("claude not found")
	ErrNotExecutable = errors.New("not executable")
	ErrRecursion     = errors.New("recursion")
)

// Binary is the claude to start: override, else the first one in path that is
// neither a shim nor this program (self). With an error it returns the file
// that was rejected.
func Binary(override, path, self string) (string, error) {
	if override != "" {
		switch {
		case !executable(override):
			return override, ErrNotExecutable
		case sameFile(override, self):
			return override, ErrRecursion
		}
		return override, nil
	}
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		for _, name := range claudeNames {
			c := filepath.Join(dir, name)
			if executable(c) && !isShim(c) && !sameFile(c, self) {
				return c, nil
			}
		}
	}
	return "", ErrNotFound
}

func sameFile(a, b string) bool {
	ia, errA := os.Stat(a)
	ib, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}

// isShim looks for the mark in the first three lines.
func isShim(path string) bool {
	f, err := os.Open(path) //nolint:gosec // a candidate in PATH
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	s := bufio.NewScanner(f)
	for i := 0; i < 3 && s.Scan(); i++ {
		if s.Text() == shimMark {
			return true
		}
	}
	return false
}

// Env is environ for a profile; an empty configDir means base, which must not
// inherit CLAUDE_CONFIG_DIR.
func Env(environ []string, profile, configDir string) []string {
	active := buildinfo.EnvPrefix() + "ACTIVE_PROFILE"
	env := make([]string, 0, len(environ)+2)
	for _, kv := range environ {
		key, _, _ := strings.Cut(kv, "=")
		if key != "CLAUDE_CONFIG_DIR" && key != active {
			env = append(env, kv)
		}
	}
	if configDir != "" {
		env = append(env, "CLAUDE_CONFIG_DIR="+configDir)
	}
	return append(env, active+"="+profile)
}
