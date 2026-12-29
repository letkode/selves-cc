// Package profile finds, creates and resolves profiles (SPEC 3, 4 and 6).
package profile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/platform"
)

// Base is the profile of ~/.claude.
const Base = "base"

// Files of a profile and of a bound folder, shared with the bash edition.
const (
	Marker        = "." + buildinfo.Name + "-profile"
	LegacyMarker  = ".profile-name"
	BindFile      = "." + buildinfo.Name
	LegacyBinding = ".claude-profile"
)

var nameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,31}$`)

var reserved = strings.Fields("base default create adopt list ls delete rm remove run launch auto bind unbind which " +
	"relink unshare repair doctor init migrate status version help dotfiles entries claim shim setup update uninstall")

// Store is where profiles and settings live on this machine.
type Store struct {
	Home   string
	Getenv func(string) string
}

// Claude is the folder of the base profile.
func (s Store) Claude() string { return filepath.Join(s.Home, ".claude") }

// Dir is the folder of a profile.
func (s Store) Dir(name string) string {
	if name == Base {
		return s.Claude()
	}
	return s.Claude() + "-" + name
}

// ValidName reports whether name has the syntax of a profile name.
func ValidName(name string) bool { return nameRe.MatchString(name) }

// Reserved reports whether name is taken by a command.
func Reserved(name string) bool { return slices.Contains(reserved, name) }

// Collision is an existing profile that differs from name only in case, on
// systems where both folders would be the same.
func (s Store) Collision(name string) string {
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		return ""
	}
	for _, p := range s.List() {
		if p != name && strings.EqualFold(p, name) {
			return p
		}
	}
	return ""
}

// MarkerOf is the marker file of a profile folder, or "".
func MarkerOf(dir string) string {
	for _, name := range []string{Marker, LegacyMarker} {
		if p := filepath.Join(dir, name); isFile(p) {
			return p
		}
	}
	return ""
}

// Exists reports whether name is a profile.
func (s Store) Exists(name string) bool {
	return name == Base || ValidName(name) && MarkerOf(s.Dir(name)) != ""
}

// IsBare reports whether the profile was created without the shared layer.
func (s Store) IsBare(name string) bool {
	data, err := os.ReadFile(MarkerOf(s.Dir(name)))
	if err != nil {
		return false
	}
	lines := strings.Split(string(data), "\n")
	return len(lines) > 1 && lines[1] == "bare"
}

// List is the named profiles, sorted.
func (s Store) List() []string {
	entries, err := os.ReadDir(s.Home)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		name, ok := strings.CutPrefix(e.Name(), ".claude-")
		if ok && MarkerOf(filepath.Join(s.Home, e.Name())) != "" {
			names = append(names, name)
		}
	}
	return names
}

// Login is "yes", "no" or "keychain". Only the existence of the file is checked.
func (s Store) Login(dir string) string {
	switch {
	case isFile(filepath.Join(dir, ".credentials.json")):
		return "yes"
	case runtime.GOOS == "darwin":
		if s.HasKeychainItem(dir) {
			return "yes"
		}
		return "keychain"
	}
	return "no"
}

// ReadValue is the first line of a file that is not empty nor a comment.
func ReadValue(path string) (string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // binding and default files
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if v := strings.TrimSpace(line); v != "" && !strings.HasPrefix(v, "#") {
			return v, nil
		}
	}
	return "", nil
}

// FindBinding is the nearest binding file from dir upwards, or "".
func FindBinding(dir string) string {
	for {
		for _, name := range []string{BindFile, LegacyBinding} {
			if p := filepath.Join(dir, name); isFile(p) {
				return p
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// DefaultFile is where the default profile is stored.
func (s Store) DefaultFile() string {
	return filepath.Join(platform.ConfigDir(runtime.GOOS, s.Getenv, s.Home), "default")
}

func (s Store) legacyDefaultFile() string {
	xdg := s.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(s.Home, ".config")
	}
	return filepath.Join(xdg, "claude-switch", "default")
}

// Default is the default profile and whether a file sets it.
func (s Store) Default() (string, bool) {
	for _, f := range []string{s.DefaultFile(), s.legacyDefaultFile()} {
		if !isFile(f) {
			continue
		}
		if v, err := ReadValue(f); err == nil && v != "" && s.Exists(v) {
			return v, true
		}
		return Base, true
	}
	return Base, false
}

// Source says how a profile was resolved.
type Source int

// The sources of SPEC 4.
const (
	Fallback Source = iota
	FromDefault
	FromBinding
)

// Resolution is the profile of a folder.
type Resolution struct {
	Name   string
	Source Source
	File   string // the binding file, with FromBinding
}

// The ways a binding can be wrong.
var (
	ErrInvalidName = errors.New("invalid profile name")
	ErrMissing     = errors.New("missing profile")
)

// Resolve applies binding, default and base. With an error, Name and File say
// what was wrong.
func (s Store) Resolve(dir string) (Resolution, error) {
	if f := FindBinding(dir); f != "" {
		name, err := ReadValue(f)
		r := Resolution{Name: name, Source: FromBinding, File: f}
		switch {
		case err != nil:
			return r, err
		case name != Base && !ValidName(name):
			return r, ErrInvalidName
		case !s.Exists(name):
			return r, ErrMissing
		}
		return r, nil
	}
	name, set := s.Default()
	if name == Base && !set {
		return Resolution{Name: name, Source: Fallback}, nil
	}
	return Resolution{Name: name, Source: FromDefault}, nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// Exists reports whether there is anything at path, even a dangling link.
func Exists(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}
