package profile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func store(t *testing.T) Store {
	t.Helper()
	return Store{Home: t.TempDir(), Getenv: func(string) string { return "" }}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestResolve(t *testing.T) {
	s := store(t)
	write(t, filepath.Join(s.Dir("work"), Marker), "work\n")
	proj := filepath.Join(s.Home, "proj")
	sub := filepath.Join(proj, "sub")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	check := func(label, want string, source Source, wantErr error) {
		t.Helper()
		r, err := s.Resolve(sub)
		if r.Name != want || r.Source != source || !errors.Is(err, wantErr) {
			t.Errorf("%s: got %+v, %v", label, r, err)
		}
	}
	check("nothing", Base, Fallback, nil)
	write(t, s.DefaultFile(), "work\n")
	check("default", "work", FromDefault, nil)
	write(t, filepath.Join(proj, BindFile), "# team\n\n  base \r\n")
	check("binding wins", Base, FromBinding, nil)
	write(t, filepath.Join(proj, BindFile), "../etc\n")
	check("invalid", "../etc", FromBinding, ErrInvalidName)
	write(t, filepath.Join(proj, BindFile), "ghost\n")
	check("missing", "ghost", FromBinding, ErrMissing)
}

func TestNames(t *testing.T) {
	for name, want := range map[string]bool{"work": true, "a-b_1": true, "9x": false, "a b": false, "": false, "../x": false} {
		if ValidName(name) != want {
			t.Errorf("%q: want %v", name, want)
		}
	}
	if !Reserved("list") || Reserved("work") {
		t.Error("reserved names")
	}
}
