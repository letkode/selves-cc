package profile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"go.letkode.cl/selves/internal/fsx"
)

func TestUnshareCopiesAndRewrites(t *testing.T) {
	s := store(t)
	base := filepath.Join(s.Claude(), "plugins")
	write(t, filepath.Join(base, "reg.json"), `{"a":"`+base+`/x","b":"`+filepath.Join(s.Dir("other"), "plugins")+`"}`)
	write(t, filepath.Join(s.Dir("work"), Marker), "work\n")
	dst := filepath.Join(s.Dir("work"), "plugins")
	write(t, filepath.Join(s.Dir("other"), Marker), "other\n")
	if err := fsx.Link(base, dst); err != nil {
		t.Fatal(err)
	}
	n, err := s.Unshare("work", "plugins")
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	got, _ := os.ReadFile(filepath.Join(dst, "reg.json"))
	if string(got) != `{"a":"`+dst+`/x","b":"`+dst+`"}` {
		t.Errorf("copy: %s", got)
	}
	info, _ := os.Stat(filepath.Join(dst, "reg.json"))
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("mode: %v", info.Mode().Perm())
	}
	orig, _ := os.ReadFile(filepath.Join(base, "reg.json"))
	if string(orig) == string(got) {
		t.Error("base was rewritten")
	}
}
