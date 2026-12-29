package launch

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"go.letkode.cl/selves/internal/buildinfo"
)

func script(t *testing.T, dir, content string) string {
	t.Helper()
	p := filepath.Join(dir, claudeNames[0])
	if err := os.WriteFile(p, []byte(content), 0o700); err != nil { //nolint:gosec // a fake binary
		t.Fatal(err)
	}
	return p
}

func TestBinarySkipsShimsAndItself(t *testing.T) {
	shim := script(t, t.TempDir(), "#!/bin/sh\n"+shimMark+"\n")
	self := script(t, t.TempDir(), "self")
	real := script(t, t.TempDir(), "real")
	path := filepath.Dir(shim) + string(os.PathListSeparator) + filepath.Dir(self) + string(os.PathListSeparator) + filepath.Dir(real)
	if got, err := Binary("", path, self); got != real || err != nil {
		t.Errorf("got %s, %v", got, err)
	}
	if _, err := Binary(self, path, self); !errors.Is(err, ErrRecursion) {
		t.Errorf("recursion: %v", err)
	}
	if _, err := Binary("", "", self); !errors.Is(err, ErrNotFound) {
		t.Errorf("not found: %v", err)
	}
}

func TestEnvBaseDropsTheLeakedConfigDir(t *testing.T) {
	active := buildinfo.EnvPrefix() + "ACTIVE_PROFILE="
	got := Env([]string{"A=1", "CLAUDE_CONFIG_DIR=/x", active + "old"}, "base", "")
	if !slices.Equal(got, []string{"A=1", active + "base"}) {
		t.Errorf("%v", got)
	}
}

func TestSessionsFindsAVersionedBinaryByItsArgv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("/proc is Linux")
	}
	proc := t.TempDir()
	add := func(pid, argv0, environ string) {
		dir := filepath.Join(proc, pid)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for name, data := range map[string]string{"cmdline": argv0 + "\x00", "environ": environ} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("1", "/h/.local/bin/claude", "CLAUDE_CONFIG_DIR=/h/.claude-work\x00")
	add("2", "claude", "A=1\x00")
	add("3", "/usr/bin/vim", "CLAUDE_CONFIG_DIR=/h/.claude-work\x00")
	if n := Sessions(proc, "/h/.claude-work", "/h/.claude"); n != 1 {
		t.Errorf("work: %d", n)
	}
	if n := Sessions(proc, "/h/.claude", "/h/.claude"); n != 1 {
		t.Errorf("base: %d", n)
	}
}
