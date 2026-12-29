package dotfiles

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.letkode.cl/selves/internal/profile"
)

func TestRestoreRefusesEscapes(t *testing.T) {
	for label, headers := range map[string][]tar.Header{
		"outside":      {{Name: "evil", Typeflag: tar.TypeReg}},
		"dot dot":      {{Name: ".claude/../evil", Typeflag: tar.TypeReg}},
		"through link": {{Name: ".claude/x", Typeflag: tar.TypeSymlink, Linkname: ".."}, {Name: ".claude/x/evil", Typeflag: tar.TypeReg}},
		"hard link":    {{Name: ".claude/x", Typeflag: tar.TypeLink, Linkname: ".ssh"}},
	} {
		home := t.TempDir()
		file := filepath.Join(t.TempDir(), "a.tgz")
		f, err := os.Create(file) //nolint:gosec // test file
		if err != nil {
			t.Fatal(err)
		}
		zw := gzip.NewWriter(f)
		tw := tar.NewWriter(zw)
		for i := range headers {
			if err := tw.WriteHeader(&headers[i]); err != nil {
				t.Fatal(err)
			}
		}
		if err := errors.Join(tw.Close(), zw.Close(), f.Close()); err != nil {
			t.Fatal(err)
		}
		e := Env{Store: profile.Store{Home: home, Getenv: os.Getenv}}
		if _, err := e.Restore(file); !errors.Is(err, ErrBadArchive) {
			t.Errorf("%s: %v", label, err)
		}
		if entries, _ := os.ReadDir(home); len(entries) != 0 {
			t.Errorf("%s: something was written", label)
		}
	}
}

func TestExportKeepsForeignFolders(t *testing.T) {
	d := t.TempDir()
	if err := os.Mkdir(filepath.Join(d, "profiles"), 0o700); err != nil {
		t.Fatal(err)
	}
	e := Env{Store: profile.Store{Home: t.TempDir(), Getenv: os.Getenv}}
	if err := e.Export(d); !errors.Is(err, ErrNotExport) {
		t.Fatal(err)
	}
}
