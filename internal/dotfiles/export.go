package dotfiles

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.letkode.cl/selves/internal/fsx"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/profile"
)

// ErrNotExport means the folder has content that an export would delete.
var ErrNotExport = errors.New("not an export folder")

const bindingsFile = "bindings.txt"

// Export writes the setup to d.
func (e Env) Export(d string) error {
	s := e.Store
	// base/ and profiles/ are rebuilt: never delete ones that are not ours.
	if !there(filepath.Join(d, bindingsFile)) && (there(filepath.Join(d, "base")) || there(filepath.Join(d, "profiles"))) {
		return ErrNotExport
	}
	if err := os.MkdirAll(filepath.Join(d, "bin"), 0o755); err != nil { //nolint:gosec // a repository folder
		return err
	}
	if err := os.WriteFile(filepath.Join(d, bindingsFile), nil, 0o600); err != nil {
		return err
	}
	if err := copyFile(e.Self, filepath.Join(d, "bin", buildinfo.Name+exeSuffix()), 0o755); err != nil {
		return err
	}
	e.Log(OK, "dotfiles.wrote", "bin/"+buildinfo.Name)

	base := filepath.Join(d, "base")
	for _, p := range []string{base, filepath.Join(d, "profiles")} {
		if err := os.RemoveAll(p); err != nil {
			return err
		}
		if err := os.MkdirAll(p, 0o755); err != nil { //nolint:gosec // a repository folder
			return err
		}
	}
	shared := filepath.Join(base, "shared")
	if err := os.Mkdir(shared, 0o755); err != nil { //nolint:gosec // a repository folder
		return err
	}
	for _, item := range s.SharedItems() {
		src := filepath.Join(s.Claude(), item)
		if !there(src) {
			continue
		}
		if err := e.copyInto(src, filepath.Join(shared, item), 0); err != nil {
			return err
		}
		if err := removeAll(perAccountPaths(filepath.Join(shared, item), item)); err != nil {
			return err
		}
		e.Log(OK, "dotfiles.wrote", "base/shared/"+item)
	}
	login := there(filepath.Join(s.Claude(), ".credentials.json"))
	if login {
		if err := os.WriteFile(filepath.Join(base, "account"), nil, 0o600); err != nil {
			return err
		}
		e.Log(Info, "dotfiles.base_login")
	}
	// Without CLAUDE_CONFIG_DIR, Claude Code keeps base's settings in ~/.claude.json.
	config := filepath.Join(s.Home, ".claude.json")
	if !there(config) {
		config = filepath.Join(s.Claude(), ".claude.json")
	}
	if !login {
		config = ""
	}
	if err := e.exportAccount(s.Claude(), config, base); err != nil {
		return err
	}
	for _, name := range s.List() {
		if err := e.exportProfile(name, filepath.Join(d, "profiles", name)); err != nil {
			return err
		}
	}
	if name, _ := s.Default(); name != profile.Base {
		if err := os.WriteFile(filepath.Join(d, "default"), []byte(name+"\n"), 0o600); err != nil {
			return err
		}
	} else if err := removeAll([]string{filepath.Join(d, "default")}); err != nil {
		return err
	}
	if err := e.exportBindings(filepath.Join(d, bindingsFile)); err != nil {
		return err
	}
	if ignore := filepath.Join(d, ".gitignore"); !there(ignore) {
		if err := os.WriteFile(ignore, []byte("*.tgz\n.env\n"), 0o600); err != nil {
			return err
		}
	}
	return e.review(d)
}

func removeAll(paths []string) error {
	for _, p := range paths {
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}
	return nil
}

func (e Env) exportProfile(name, out string) error {
	s := e.Store
	dir := s.Dir(name)
	if err := os.MkdirAll(out, 0o755); err != nil { //nolint:gosec // a repository folder
		return err
	}
	bare := s.IsBare(name)
	if bare {
		if err := os.WriteFile(filepath.Join(out, "bare"), nil, 0o600); err != nil {
			return err
		}
	}
	recorded := strings.Fields(readOptional(filepath.Join(dir, profile.EntriesFile)))
	var modes strings.Builder
	for _, item := range s.SharedItems() {
		src, own := filepath.Join(dir, item), filepath.Join(out, "own", item)
		switch {
		case fsx.IsLink(src):
			fmt.Fprintf(&modes, "%s shared\n", item)
		case isDir(src):
			entries, err := os.ReadDir(src)
			if err != nil {
				return err
			}
			mode := "own"
			if slices.Contains(recorded, item) || slices.ContainsFunc(entries, func(entry fs.DirEntry) bool {
				return e.linksIntoBase(filepath.Join(src, entry.Name()), item)
			}) {
				mode = "entries"
			}
			fmt.Fprintf(&modes, "%s %s\n", item, mode)
			if err := os.MkdirAll(own, 0o755); err != nil { //nolint:gosec // a repository folder
				return err
			}
			for _, entry := range entries {
				f := filepath.Join(src, entry.Name())
				if e.linksIntoBase(f, item) || !there(f) {
					continue
				}
				if err := e.copyInto(f, filepath.Join(own, entry.Name()), 0); err != nil {
					return err
				}
			}
		case there(src):
			fmt.Fprintf(&modes, "%s own\n", item)
			if err := os.MkdirAll(filepath.Dir(own), 0o755); err != nil { //nolint:gosec // a repository folder
				return err
			}
			if err := e.copyInto(src, own, 0); err != nil {
				return err
			}
		}
		if err := removeAll(perAccountPaths(own, item)); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(out, "modes"), []byte(modes.String()), 0o600); err != nil {
		return err
	}
	if err := e.exportAccount(dir, filepath.Join(dir, ".claude.json"), out); err != nil {
		return err
	}
	label := "profiles/" + name
	if bare {
		label += " (bare)"
	}
	e.Log(OK, "dotfiles.wrote", label)
	return nil
}

func readOptional(path string) string {
	data, err := os.ReadFile(path) //nolint:gosec // part of the setup of the user
	if err != nil {
		return ""
	}
	return string(data)
}

func readObject(path string) map[string]json.RawMessage {
	var doc map[string]json.RawMessage
	if json.Unmarshal([]byte(readOptional(path)), &doc) != nil {
		return nil
	}
	return doc
}

func writeJSON(path string, v any) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o600)
}

// exportAccount writes settings, marketplaces and, when config is given, the
// user MCP servers of one configuration folder.
func (e Env) exportAccount(dir, config, out string) error {
	if src := filepath.Join(dir, "settings.json"); there(src) {
		if err := copyFile(src, filepath.Join(out, "settings.json"), 0o600); err != nil {
			return err
		}
	}
	if config != "" {
		var servers map[string]json.RawMessage
		if raw, ok := readObject(config)["mcpServers"]; ok && json.Unmarshal(raw, &servers) == nil && len(servers) > 0 {
			if err := writeJSON(filepath.Join(out, "mcp.json"), servers); err != nil {
				return err
			}
		}
	}
	known := readObject(filepath.Join(dir, "plugins", "known_marketplaces.json"))
	if len(known) == 0 {
		return nil
	}
	sources := map[string]json.RawMessage{}
	for name, raw := range known {
		var m struct {
			Source json.RawMessage `json:"source"`
		}
		if json.Unmarshal(raw, &m) == nil && m.Source != nil {
			sources[name] = m.Source
		} else {
			sources[name] = raw
		}
	}
	return writeJSON(filepath.Join(out, "marketplaces.json"), sources)
}

func (e Env) roots() []string {
	v := strings.Fields(e.Store.Getenv(buildinfo.EnvPrefix() + "DOTFILES_ROOTS"))
	if len(v) == 0 {
		return []string{e.Store.Home}
	}
	return v
}

// find lists the files called name under root, at most depth levels down.
func find(root, name string, depth int) []string {
	var found []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // unreadable folders are not ours
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		level := len(strings.Split(rel, string(os.PathSeparator)))
		if d.IsDir() {
			if rel != "." && (d.Name() == "node_modules" || d.Name() == ".git" || level >= depth) {
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() == name && d.Type().IsRegular() {
			found = append(found, path)
		}
		return nil
	})
	return found
}

func (e Env) exportBindings(out string) error {
	depth, err := strconv.Atoi(e.Store.Getenv(buildinfo.EnvPrefix() + "DOTFILES_DEPTH"))
	if err != nil {
		depth = 6
	}
	var lines strings.Builder
	seen := map[string]bool{}
	for _, name := range []string{profile.BindFile, profile.LegacyBinding} { // the new name wins
		for _, root := range e.roots() {
			if !isDir(root) {
				e.Log(Warn, "dotfiles.bad_root", buildinfo.EnvPrefix()+"DOTFILES_ROOTS", root)
				continue
			}
			for _, f := range find(root, name, depth) {
				value, err := profile.ReadValue(f)
				dir := filepath.Dir(f)
				if rel, ok := strings.CutPrefix(dir, e.Store.Home+string(os.PathSeparator)); ok {
					dir = rel
				}
				if err != nil || value == "" || seen[dir] {
					continue
				}
				seen[dir] = true
				fmt.Fprintf(&lines, "%s\t%s\n", dir, value)
			}
		}
	}
	if err := os.WriteFile(out, []byte(lines.String()), 0o600); err != nil {
		return err
	}
	e.Log(OK, "dotfiles.bindings", len(seen), strings.Join(e.roots(), " "))
	return nil
}

// The key is captured; the value is matched but never printed.
var secretRe = regexp.MustCompile(`(?i)"([^"]*(?:key|token|secret|password|authorization)[^"]*)"\s*:\s*"[^"$]{8,}`)

// review warns about likely secrets and about files owned by a profile.
func (e Env) review(d string) error {
	var hits []string
	owners := map[string]bool{}
	err := filepath.WalkDir(d, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(d, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if parts := strings.Split(rel, "/"); len(parts) > 3 && parts[0] == "profiles" && parts[2] == "own" {
			owners[parts[1]] = true
		}
		if !strings.HasSuffix(rel, ".json") {
			return nil
		}
		for i, line := range strings.Split(readOptional(path), "\n") {
			for _, m := range secretRe.FindAllStringSubmatch(line, -1) {
				hits = append(hits, fmt.Sprintf("%s:%d: %s", rel, i+1, m[1]))
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(hits) == 0 {
		e.Log(OK, "dotfiles.no_secrets")
	} else {
		e.Log(Warn, "dotfiles.secrets")
		for _, h := range hits {
			e.Log(Line, "dotfiles.hit", h)
		}
	}
	for _, name := range e.Store.List() {
		if owners[name] {
			e.Log(Warn, "dotfiles.own_files", name, name)
		}
	}
	return nil
}
