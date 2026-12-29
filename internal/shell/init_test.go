package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The generated code is run in whatever shells this system has: the wrapper
// must call the program with its arguments after "--".
func TestInitInRealShells(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "it's here")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	self := filepath.Join(dir, "prog")
	script := "#!/bin/sh\necho \"got: $*\"\n"
	if runtime.GOOS == "windows" {
		self += ".cmd"
		script = "@echo got: %*\r\n"
	}
	if err := os.WriteFile(self, []byte(script), 0o700); err != nil { //nolint:gosec // an executable
		t.Fatal(err)
	}
	for _, c := range []struct{ shell, bin, flag string }{
		{"bash", "bash", "-c"}, {"zsh", "zsh", "-c"}, {"fish", "fish", "-c"}, {"powershell", "pwsh", "-Command"},
	} {
		bin, err := exec.LookPath(c.bin)
		if err != nil || runtime.GOOS == "windows" && c.shell != "powershell" {
			continue
		}
		code := Init(Options{Shell: c.shell, Self: self, Wrapper: true, Profiles: []string{"work"}})
		out, err := exec.Command(bin, c.flag, code+"\nclaude a\nclaude-work b\n").CombinedOutput() //nolint:gosec // test
		got := strings.Join(strings.Fields(string(out)), " ")
		if err != nil || got != "got: auto -- a got: run work -- b" {
			t.Errorf("%s: %v\n%s", c.shell, err, out)
		}
	}
}
