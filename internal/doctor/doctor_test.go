package doctor

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/launch"
	"go.letkode.cl/selves/internal/profile"
)

func TestIDEShimPath(t *testing.T) {
	home := t.TempDir()
	store := profile.Store{Home: home, Getenv: func(string) string { return "" }}
	shimDir := launch.ShimDir(store.Getenv, home)
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o700); err != nil { //nolint:gosec // a fake shim
			t.Fatal(err)
		}
	}
	found := func() bool {
		return slices.ContainsFunc(Run(Env{Store: store, Cwd: home, GOOS: "linux"}),
			func(f Finding) bool { return f.Code == "IDE_SHIM_PATH" })
	}
	write(filepath.Join(home, ".cache", "JetBrains", "x"), "")
	if found() {
		t.Error("reported without a shim")
	}
	write(filepath.Join(shimDir, "claude"), launch.ShimScript("/bin/claude", "/bin/self"))
	if !found() {
		t.Error("not reported")
	}
	write(filepath.Join(home, ".profile"), `export PATH="$HOME/.local/share/`+buildinfo.Name+`/shim:$PATH"`)
	if found() {
		t.Error("reported with the shim in .profile")
	}
}
