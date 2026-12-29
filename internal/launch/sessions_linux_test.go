//go:build !darwin && !windows

package launch

import (
	"os"
	"path/filepath"
	"testing"
)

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
