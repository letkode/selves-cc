package launch

import (
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

const sleeper = "TEST_SLEEP"

func TestMain(m *testing.M) {
	if os.Getenv(sleeper) != "" {
		_, _ = io.Copy(io.Discard, os.Stdin) // until the test closes it
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// A real process called claude is counted for its folder on every system.
func TestSessionsSeesARunningClaude(t *testing.T) {
	dir := t.TempDir()
	name := "claude"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, name)
	if err := os.WriteFile(bin, self, 0o700); err != nil { //nolint:gosec // an executable
		t.Fatal(err)
	}
	config := filepath.Join(dir, "cfg")
	cmd := exec.Command(bin) //nolint:gosec // the copy of this test
	cmd.Env = append(os.Environ(), sleeper+"=1", "CLAUDE_CONFIG_DIR="+config)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close(); _ = cmd.Wait() }()
	for range 50 {
		if Sessions("/proc", config, filepath.Join(dir, "base")) == 1 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("the session was not seen")
}

func TestParseProcargs(t *testing.T) {
	raw := func(s string) []byte {
		return append(binary.LittleEndian.AppendUint32(nil, 2), s...)
	}
	for in, want := range map[string]string{
		"/bin/claude\x00\x00\x00claude\x00-p\x00A=1\x00CLAUDE_CONFIG_DIR=/x\x00\x00": "/x",
		"/bin/node\x00claude\x00-p\x00A=1\x00\x00":                                   "/base",
		"/bin/claude\x00claude\x00-p\x00\x00":                                        unknownDir,
	} {
		if got, ok := parseProcargs(raw(in), "/base"); !ok || got != want {
			t.Errorf("%q: %q %v", in, got, ok)
		}
	}
	if _, ok := parseProcargs(raw("/bin/vim\x00vim\x00x\x00\x00"), "/base"); ok {
		t.Error("vim counted")
	}
}
