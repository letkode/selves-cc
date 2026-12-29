package launch

import (
	"errors"
	"os"
	"path/filepath"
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
