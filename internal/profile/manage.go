package profile

import (
	"os"
	"path/filepath"

	"go.letkode.cl/selves/internal/buildinfo"
)

// Create makes a new profile, whose folder must not exist, and links the
// shared layer unless bare.
func (s Store) Create(name string, bare bool) ([]Link, error) {
	dir := s.Dir(name)
	if err := os.Mkdir(dir, 0o700); err != nil {
		return nil, err
	}
	if err := writeMarker(dir, name, bare); err != nil || bare {
		return nil, err
	}
	links, err := s.LinkShared(dir)
	if err == nil {
		_, _, err = s.SyncEntries(dir) // fills the per-entry items
	}
	return links, err
}

// Adopt turns an existing folder into a profile.
func (s Store) Adopt(name string) error {
	return writeMarker(s.Dir(name), name, false)
}

func writeMarker(dir, name string, bare bool) error {
	content := name + "\n"
	if bare {
		content += "bare\n"
	}
	if err := os.WriteFile(filepath.Join(dir, Marker), []byte(content), 0o600); err != nil {
		return err
	}
	return os.Chmod(dir, 0o700) //nolint:gosec // a directory needs the x bit
}

// Delete removes a profile. Links into base are removed, never followed.
func (s Store) Delete(name string) error { return os.RemoveAll(s.Dir(name)) }

// WriteFile replaces a file in one step, keeping its mode and following a link.
func WriteFile(path, content string) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+buildinfo.Name+"-tmp.*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.WriteString(content)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), mode)
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
