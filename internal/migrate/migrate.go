// Package migrate converts the leftovers of claude-switch (SPEC 8.13).
package migrate

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/profile"
)

const (
	blockBegin = "# >>> claude-switch >>>"
	blockEnd   = "# <<< claude-switch <<<"
)

// Plan is what Apply would change.
type Plan struct {
	Markers  []string // profile folders with the old marker
	Bindings []string // old binding files
	Default  string   // old default file, "" when there is nothing to copy
	RCs      []string // startup files with a claude-switch block
}

// Total is the number of changes.
func (p Plan) Total() int {
	n := len(p.Markers) + len(p.Bindings) + len(p.RCs)
	if p.Default != "" {
		n++
	}
	return n
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// Find looks for leftovers; bindings are searched under root.
func Find(s profile.Store, root string) Plan {
	var p Plan
	for _, dir := range s.Homes()[1:] {
		if isFile(filepath.Join(dir, profile.LegacyMarker)) && !isFile(filepath.Join(dir, profile.Marker)) {
			p.Markers = append(p.Markers, dir)
		}
	}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if rel != "." && (d.Name() == "node_modules" || d.Name() == ".git" || len(strings.Split(rel, string(os.PathSeparator))) >= 6) {
				return fs.SkipDir
			}
		} else if d.Name() == profile.LegacyBinding {
			p.Bindings = append(p.Bindings, path)
		}
		return nil
	})
	xdg := s.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(s.Home, ".config")
	}
	if old := filepath.Join(xdg, "claude-switch", "default"); isFile(old) && !isFile(s.DefaultFile()) {
		p.Default = old
	}
	for _, name := range []string{".bashrc", ".zshrc"} {
		rc := filepath.Join(s.Home, name)
		if data, err := os.ReadFile(rc); err == nil && slices.Contains(strings.Split(string(data), "\n"), blockBegin) { //nolint:gosec // startup file
			p.RCs = append(p.RCs, rc)
		}
	}
	return p
}

func withoutBlock(content string) string {
	var out []string
	skip := false
	for _, line := range strings.Split(content, "\n") {
		switch {
		case line == blockBegin:
			skip = true
		case line == blockEnd:
			skip = false
		case !skip:
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// Apply makes the changes of the plan.
func Apply(s profile.Store, p Plan) error {
	for _, dir := range p.Markers {
		if err := os.Rename(filepath.Join(dir, profile.LegacyMarker), filepath.Join(dir, profile.Marker)); err != nil {
			return err
		}
	}
	for _, old := range p.Bindings {
		to := filepath.Join(filepath.Dir(old), profile.BindFile)
		var err error
		if isFile(to) {
			err = os.Remove(old) // the new file already wins
		} else {
			err = os.Rename(old, to)
		}
		if err != nil {
			return err
		}
	}
	if p.Default != "" {
		data, err := os.ReadFile(p.Default)
		if err != nil {
			return err
		}
		out := s.DefaultFile()
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil { //nolint:gosec // as the bash edition
			return err
		}
		if err := profile.WriteFile(out, string(data)); err != nil {
			return err
		}
	}
	for _, rc := range p.RCs {
		data, err := os.ReadFile(rc) //nolint:gosec // startup file
		if err != nil {
			return err
		}
		backup := rc + "." + buildinfo.Name + ".bak"
		if !isFile(backup) {
			if err := os.WriteFile(backup, data, 0o600); err != nil { //nolint:gosec // next to the startup file
				return err
			}
		}
		if err := profile.WriteFile(rc, withoutBlock(string(data))); err != nil {
			return err
		}
	}
	return nil
}
