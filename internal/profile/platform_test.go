package profile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.letkode.cl/selves/internal/fsx"
)

// T32: on Windows the shared folder is a junction, made without admin rights.
func TestSharedFolderIsALinkAndDeleteKeepsBase(t *testing.T) {
	s := store(t)
	skill := filepath.Join(s.Claude(), "skills", "a", "SKILL.md")
	write(t, skill, "x")
	if _, err := s.Create("work", false); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(s.Dir("work"), "skills")
	if !fsx.IsLink(shared) {
		t.Fatal("skills is not a link")
	}
	if got, err := fsx.Resolve(shared); err != nil || !fsx.Same(got, filepath.Join(s.Claude(), "skills")) {
		t.Fatal(got, err)
	}
	if _, err := s.LinkShared(s.Dir("work")); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("work"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(skill); err != nil {
		t.Fatal("delete removed base content:", err)
	}
}

func TestCopyWhenAFileCannotBeLinked(t *testing.T) {
	old := linkFunc
	linkFunc = func(string, string) error { return errors.New("no privilege") }
	t.Cleanup(func() { linkFunc = old })
	s := store(t)
	src := filepath.Join(s.Claude(), "CLAUDE.md")
	write(t, src, "one")
	if _, err := s.Create("work", false); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(s.Dir("work"), "CLAUDE.md")
	read := func() string {
		data, err := os.ReadFile(dst) //nolint:gosec // test file
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	write(t, src, "two")
	if d := s.Drifted("work"); len(d) != 1 {
		t.Fatal("drift:", d)
	}
	if _, err := s.LinkShared(s.Dir("work")); err != nil || read() != "two" {
		t.Fatal(read(), err)
	}
	write(t, dst, "mine")
	links, err := s.LinkShared(s.Dir("work"))
	if err != nil || read() != "mine" || links[0].State != Own {
		t.Fatal("an edited copy was overwritten:", read(), links, err)
	}
}

func TestKeychainService(t *testing.T) {
	s := store(t)
	if got := s.KeychainService(s.Claude()); got != "Claude Code-credentials" {
		t.Error(got)
	}
	if got := s.KeychainService(s.Dir("work")); len(got) != len("Claude Code-credentials-")+8 {
		t.Error(got)
	}
}
