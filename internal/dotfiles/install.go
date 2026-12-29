package dotfiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.letkode.cl/selves/internal/fsx"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/profile"
)

// ErrNoBase means the folder is not an export.
var ErrNoBase = errors.New("no base folder")

// InstallOptions of Install.
type InstallOptions struct {
	Claude string // the claude binary
	Shell  string // basename of $SHELL
	NoInit bool
}

const backupSuffix = ".pre-" + buildinfo.Name

// backupOnce moves path aside the first time it is about to be replaced.
func backupOnce(path string) error {
	if !profile.Exists(path) || profile.Exists(path+backupSuffix) {
		return nil
	}
	return os.Rename(path, path+backupSuffix)
}

// Install rebuilds the setup exported in d.
func (e Env) Install(d string, o InstallOptions) error {
	s := e.Store
	base := filepath.Join(d, "base")
	if !isDir(base) {
		return ErrNoBase
	}
	bin, err := e.installSelf()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Claude(), 0o700); err != nil {
		return err
	}
	for _, item := range s.SharedItems() {
		src, dst := filepath.Join(base, "shared", item), filepath.Join(s.Claude(), item)
		if !there(src) {
			continue
		}
		if err := backupOnce(dst); err != nil {
			return err
		}
		if err := os.RemoveAll(dst); err != nil {
			return err
		}
		if err := e.copyInto(src, dst, 0); err != nil {
			return err
		}
		e.Log(OK, "dotfiles.wrote", "~/.claude/"+item)
	}
	if err := e.installSettings(base, s.Claude()); err != nil {
		return err
	}
	e.installMCP(o.Claude, filepath.Join(base, "mcp.json"), "")

	entries, err := os.ReadDir(filepath.Join(d, "profiles"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() {
			continue
		}
		if !profile.ValidName(name) || profile.Reserved(name) {
			e.Log(Warn, "name.invalid", name)
			continue
		}
		if err := e.installProfile(name, filepath.Join(d, "profiles", name), o.Claude); err != nil {
			return err
		}
		names = append(names, name)
	}
	for _, name := range s.List() {
		dir := s.Dir(name)
		if !s.IsBare(name) {
			if _, err := s.LinkShared(dir); err != nil {
				return err
			}
		}
		if _, _, err := s.SyncEntries(dir); err != nil {
			return err
		}
	}
	if err := e.installDefault(filepath.Join(d, "default")); err != nil {
		return err
	}
	pending := e.installBindings(filepath.Join(d, bindingsFile))
	if !o.NoInit {
		if err := e.installInit(o.Shell); err != nil {
			return err
		}
	}
	e.Log(Line, "dotfiles.manual")
	if there(filepath.Join(base, "account")) {
		e.manual(bin, "base", base)
	}
	for _, name := range names {
		e.manual(bin, name, filepath.Join(d, "profiles", name))
	}
	e.Log(Info, "dotfiles.check", buildinfo.Name)
	if pending > 0 {
		e.Log(Info, "dotfiles.pending_count", pending)
	}
	return nil
}

// installSelf copies this program to ~/.local/bin.
func (e Env) installSelf() (string, error) {
	dir := filepath.Join(e.Store.Home, ".local", "bin")
	dst := filepath.Join(dir, buildinfo.Name+exeSuffix())
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // a folder of executables
		return "", err
	}
	a, errA := os.Stat(e.Self)
	b, errB := os.Stat(dst)
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		if err := copyFile(e.Self, dst, 0o755); err != nil {
			return "", err
		}
	}
	e.Log(OK, "dotfiles.wrote", "~/.local/bin/"+buildinfo.Name)
	if !slices.Contains(filepath.SplitList(e.Store.Getenv("PATH")), dir) {
		e.Log(Warn, "dotfiles.not_in_path")
	}
	return dst, nil
}

func (e Env) installSettings(from, to string) error {
	src, dst := filepath.Join(from, "settings.json"), filepath.Join(to, "settings.json")
	if !there(src) {
		return nil
	}
	if err := backupOnce(dst); err != nil {
		return err
	}
	return copyFile(src, dst, 0o600)
}

// installMCP registers the servers through Claude Code. configDir "" is base.
func (e Env) installMCP(claude, file, configDir string) {
	var servers map[string]json.RawMessage
	if json.Unmarshal([]byte(readOptional(file)), &servers) != nil {
		return
	}
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "CLAUDE_CONFIG_DIR=") })
	if configDir != "" {
		env = append(env, "CLAUDE_CONFIG_DIR="+configDir)
	}
	for _, name := range slices.Sorted(maps.Keys(servers)) {
		cmd := exec.Command(claude, "mcp", "add-json", "-s", "user", name, string(servers[name])) //nolint:gosec // the export of the user
		cmd.Env = env
		if cmd.Run() != nil {
			e.Log(Warn, "dotfiles.mcp_failed", name)
		} else {
			e.Log(Info, "dotfiles.mcp", name)
		}
	}
}

func (e Env) installProfile(name, from, claude string) error {
	s := e.Store
	dir := s.Dir(name)
	bare := there(filepath.Join(from, "bare"))
	switch {
	case profile.MarkerOf(dir) != "":
		e.Log(Info, "dotfiles.profile_exists", name)
	case isDir(dir):
		if err := s.Adopt(name); err != nil {
			return err
		}
		e.Log(OK, "dotfiles.profile_adopted", name)
	default:
		if _, err := s.Create(name, bare); err != nil {
			return err
		}
		e.Log(OK, "dotfiles.profile_created", name)
	}
	if err := e.installSettings(from, dir); err != nil {
		return err
	}
	for _, line := range strings.Split(readOptional(filepath.Join(from, "modes")), "\n") {
		item, mode, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok || item == "." || item == ".." || strings.ContainsAny(item, `/\`) {
			continue
		}
		if err := e.installItem(dir, from, item, mode, bare); err != nil {
			return err
		}
	}
	e.installMCP(claude, filepath.Join(from, "mcp.json"), dir)
	return nil
}

func (e Env) installItem(dir, from, item, mode string, bare bool) error {
	dst, own := filepath.Join(dir, item), filepath.Join(from, "own", item)
	switch mode {
	case "shared":
		src := filepath.Join(e.Store.Claude(), item)
		if bare || profile.Exists(dst) || !there(src) {
			return nil
		}
		return fsx.Link(src, dst)
	case "entries", "own":
		if fsx.IsLink(dst) {
			if err := os.Remove(dst); err != nil {
				return err
			}
		}
		if mode == "entries" {
			if err := os.MkdirAll(dst, 0o700); err != nil {
				return err
			}
		}
		if there(own) {
			if err := e.copyInto(own, dst, 0); err != nil {
				return err
			}
		}
		if mode == "entries" {
			// SyncEntries adds the links to shared ones.
			file := filepath.Join(dir, profile.EntriesFile)
			items := strings.Fields(readOptional(file))
			if !slices.Contains(items, item) {
				return os.WriteFile(file, []byte(strings.Join(append(items, item), "\n")+"\n"), 0o600)
			}
		}
	}
	return nil
}

func (e Env) installDefault(file string) error {
	name, err := profile.ReadValue(file)
	if err != nil || name == "" {
		return nil
	}
	if !e.Store.Exists(name) {
		e.Log(Warn, "profile.absent", name)
		return nil
	}
	out := e.Store.DefaultFile()
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil { //nolint:gosec // as the bash edition
		return err
	}
	if err := profile.WriteFile(out, name+"\n"); err != nil {
		return err
	}
	e.Log(OK, "default.set", name)
	return nil
}

// installBindings returns how many folders are not there yet.
func (e Env) installBindings(file string) int {
	pending := 0
	for _, line := range strings.Split(readOptional(file), "\n") {
		rel, name, ok := strings.Cut(line, "\t")
		if !ok || rel == "" || name != profile.Base && !profile.ValidName(name) {
			continue
		}
		target := rel
		if !filepath.IsAbs(target) {
			target = filepath.Join(e.Store.Home, target)
		}
		if isDir(target) && profile.WriteFile(filepath.Join(target, profile.BindFile), name+"\n") == nil {
			e.Log(OK, "bind.done", target, name)
		} else {
			e.Log(Warn, "dotfiles.pending", target, name)
			pending++
		}
	}
	return pending
}

// Matches both a bare and a quoted absolute path followed by "init".
var initRe = regexp.MustCompile(regexp.QuoteMeta(buildinfo.Name) + `"?\s+init`)

// InitLine is the line a startup file needs (SPEC 8.12).
func InitLine(shell string) string {
	return fmt.Sprintf(`[ -x "$HOME/.local/bin/%[1]s" ] && eval "$("$HOME/.local/bin/%[1]s" init %[2]s)"`, buildinfo.Name, shell)
}

func (e Env) installInit(shell string) error {
	if shell != "bash" && shell != "zsh" {
		e.Log(Warn, "dotfiles.shell", shell, buildinfo.Name)
		return nil
	}
	name := "." + shell + "rc"
	rc := filepath.Join(e.Store.Home, name)
	content := readOptional(rc)
	if initRe.MatchString(content) {
		e.Log(Info, "dotfiles.init_present", "~/"+name)
		return nil
	}
	backup := rc + "." + buildinfo.Name + ".bak"
	if there(rc) && !there(backup) {
		if err := copyFile(rc, backup, 0o600); err != nil {
			return err
		}
	}
	if err := profile.WriteFile(rc, content+"\n# "+buildinfo.Name+"\n"+InitLine(shell)+"\n"); err != nil {
		return err
	}
	e.Log(OK, "dotfiles.init_added", "~/"+name)
	return nil
}

// manual prints what only the user can do for a profile: log in and plugins.
func (e Env) manual(bin, name, dir string) {
	e.Log(Line, "dotfiles.login", bin, name)
	var markets map[string]json.RawMessage
	if json.Unmarshal([]byte(readOptional(filepath.Join(dir, "marketplaces.json"))), &markets) == nil {
		for _, k := range slices.Sorted(maps.Keys(markets)) {
			var src struct{ Repo, URL, Path string }
			source := string(markets[k])
			if json.Unmarshal(markets[k], &src) == nil {
				source = src.Repo + src.URL + src.Path
			}
			e.Log(Line, "dotfiles.marketplace", source, k)
		}
	}
	var settings struct {
		Enabled map[string]any `json:"enabledPlugins"`
	}
	if json.Unmarshal([]byte(readOptional(filepath.Join(dir, "settings.json"))), &settings) == nil {
		for _, k := range slices.Sorted(maps.Keys(settings.Enabled)) {
			if settings.Enabled[k] != false {
				e.Log(Line, "dotfiles.plugin", k)
			}
		}
	}
}
