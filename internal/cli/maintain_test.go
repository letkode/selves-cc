package cli

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	kit "go.letkode.cl/cli-kit/update"
	"go.letkode.cl/selves/internal/buildinfo"
)

// releases serves one signed release whose binary is content.
func releases(t *testing.T, version, content string) func() (kit.Client, error) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	asset := assetName(runtime.GOOS, runtime.GOARCH)
	sums := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(content)), asset))
	files := map[string][]byte{asset: []byte(content), checksums: sums, checksums + ".sig": kit.Sign(version, sums, priv)}
	var url string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name, ok := strings.CutPrefix(r.URL.Path, "/file/"); ok {
			_, _ = w.Write(files[name])
			return
		}
		type a struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
		var assets []a
		for name := range files {
			assets = append(assets, a{name, url + "/file/" + name})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": version, "assets": assets})
	}))
	t.Cleanup(server.Close)
	url = server.URL
	return func() (kit.Client, error) {
		return kit.Client{Repo: buildinfo.Repo, API: url, PublicKey: pub, ChecksumsFile: checksums}, nil
	}
}

func testApp(t *testing.T, home string) (*app, *bytes.Buffer) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var out bytes.Buffer
	env := map[string]string{buildinfo.EnvPrefix() + "CONFIG_DIR": filepath.Join(home, "conf"), "NO_COLOR": "1"}
	return &app{stdin: strings.NewReader(""), stdout: &out, stderr: &out, getenv: func(k string) string { return env[k] }}, &out
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil { //nolint:gosec // test files
		t.Fatal(err)
	}
}

func TestUpdateReplacesTheBinary(t *testing.T) {
	old := buildinfo.Version
	buildinfo.Version = "1.0.0"
	t.Cleanup(func() { buildinfo.Version = old })
	home := t.TempDir()
	self := filepath.Join(home, "bin")
	write(t, self, "old")
	a, out := testApp(t, home)
	a.releases = releases(t, "1.1.0", "new")
	a.executable = func() (string, error) { return self, nil }
	if code := a.run([]string{"update", "--check"}); code != 0 {
		t.Fatal(out.String())
	}
	if got, _ := os.ReadFile(self); string(got) != "old" {
		t.Fatal("--check replaced the binary")
	}
	if code := a.run([]string{"update"}); code != 0 {
		t.Fatal(out.String())
	}
	if got, _ := os.ReadFile(self); string(got) != "new" {
		t.Errorf("got %q", got)
	}
}

func TestSetupAndUninstall(t *testing.T) {
	home := t.TempDir()
	self := filepath.Join(home, ".local", "bin", "prog")
	write(t, self, "bin")
	rc := filepath.Join(home, ".bashrc")
	write(t, rc, "keep\n# "+buildinfo.Name+"\neval \"$(\"$HOME/.local/bin/"+buildinfo.Name+"\" init bash)\"\nalso\n")
	profileMarker := filepath.Join(home, ".claude-work", "."+buildinfo.Name+"-profile")
	write(t, profileMarker, "work\n")
	a, out := testApp(t, home)
	a.executable = func() (string, error) { return self, nil }
	if code := a.run([]string{"setup", "--lang", "es"}); code != 0 {
		t.Fatal(out.String())
	}
	config := filepath.Join(home, "conf", "config.toml")
	if got, _ := os.ReadFile(config); !strings.Contains(string(got), `"es"`) {
		t.Fatalf("config: %s", got)
	}
	if code := a.run([]string{"uninstall"}); code != 2 {
		t.Fatalf("without a terminal: %d %s", code, out.String())
	}
	if code := a.run([]string{"uninstall", "--yes"}); code != 0 {
		t.Fatal(out.String())
	}
	if got, _ := os.ReadFile(rc); string(got) != "keep\nalso\n" {
		t.Errorf("rc: %q", got)
	}
	for _, gone := range []string{self, config} {
		if _, err := os.Stat(gone); err == nil {
			t.Error("still there:", gone)
		}
	}
	if _, err := os.Stat(profileMarker); err != nil {
		t.Error("the profile was touched")
	}
}
