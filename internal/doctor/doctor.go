// Package doctor runs the checks of SPEC 8.11. The codes are a public
// interface: add new ones, never rename them.
package doctor

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/launch"
	"go.letkode.cl/selves/internal/msg"
	"go.letkode.cl/selves/internal/profile"
	"go.letkode.cl/selves/internal/repair"
)

// Level of a finding.
type Level int

// The levels; Warn and Error count as problems.
const (
	Info Level = iota
	Warn
	Error
)

// Finding is one line of the report.
type Finding struct {
	Level   Level
	Code    string
	Message string
}

// Env is what the checks look at.
type Env struct {
	Store profile.Store
	Cwd   string
	Self  string // absolute path of this program
	GOOS  string
}

const legacyBlock = "# >>> claude-switch >>>"

var (
	rcConfigDir = regexp.MustCompile(`^\s*(export\s+|set\s+-gx\s+)CLAUDE_CONFIG_DIR`)
	rcAlias     = regexp.MustCompile(`^\s*alias\s+claude(-[A-Za-z0-9_-]+)?=`)
	rcInitPath  = regexp.MustCompile(`\$\(\s*` + buildinfo.Name + `\s+init`)
)

var rcFiles = []string{
	".bashrc", ".bash_aliases", ".bash_profile", ".profile",
	".zshrc", ".zprofile", ".zshenv", ".config/fish/config.fish",
}

type report struct {
	env      Env
	findings []Finding
}

// add reports a finding; the text is the message "doctor.<code>", or key when given.
func (r *report) add(level Level, code, key string, args ...any) {
	if key == "" {
		key = "doctor." + code
	}
	r.findings = append(r.findings, Finding{level, code, fmt.Sprintf(msg.T(key), args...)})
}

func (r *report) warn(code string, args ...any) { r.add(Warn, code, "", args...) }

// Run is every finding.
func Run(e Env) []Finding {
	r := &report{env: e}
	r.environment()
	r.startupFiles()
	for _, name := range e.Store.List() {
		r.profile(name)
	}
	r.shim()
	r.general()
	return r.findings
}

func (r *report) environment() {
	s := r.env.Store
	if s.Getenv(buildinfo.EnvPrefix()+"CLAUDE_BIN") == "" {
		if _, err := launch.Binary("", s.Getenv("PATH"), r.env.Self); err != nil {
			r.add(Error, "CLAUDE_NOT_FOUND", "launch.not_found")
		}
	}
	if v := s.Getenv("CLAUDE_CONFIG_DIR"); v != "" {
		r.warn("ENV_CONFIG_DIR_SET", v)
	}
	for _, v := range []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"} {
		if s.Getenv(v) != "" {
			r.warn("ENV_API_KEY", v)
		}
	}
}

func lines(path string) []string {
	f, err := os.Open(path) //nolint:gosec // a startup file of the user
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		out = append(out, sc.Text())
	}
	return out
}

func (r *report) short(path string) string {
	if rest, ok := strings.CutPrefix(path, r.env.Store.Home); ok && (rest == "" || rest[0] == os.PathSeparator) {
		return "~" + rest
	}
	return path
}

func (r *report) startupFiles() {
	initLine := fmt.Sprintf(`[ -x "$HOME/.local/bin/%[1]s" ] && eval "$("$HOME/.local/bin/%[1]s" init bash)"`, buildinfo.Name)
	for _, name := range rcFiles {
		path := filepath.Join(r.env.Store.Home, filepath.FromSlash(name))
		content := lines(path)
		legacy := slices.Contains(content, legacyBlock)
		if legacy {
			r.warn("LEGACY_RC_BLOCK", r.short(path))
		}
		for i, line := range content {
			at := fmt.Sprintf("%s:%d", r.short(path), i+1)
			if rcConfigDir.MatchString(line) {
				r.warn("RC_CONFIG_DIR_EXPORT", at)
			}
			if !legacy && rcAlias.MatchString(line) {
				r.warn("RC_CLAUDE_ALIAS", at)
			}
			if rcInitPath.MatchString(line) {
				r.warn("RC_INIT_PATH", at, initLine)
			}
		}
	}
}

func (r *report) mode(path, name, code string, want fs.FileMode) {
	info, err := os.Stat(path)
	if err == nil && r.env.GOOS != "windows" && info.Mode().Perm() != want {
		r.warn(code, name, fmt.Sprintf("%o", info.Mode().Perm()), path)
	}
}

func isLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

func there(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func sameTarget(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

func (r *report) profile(name string) {
	s := r.env.Store
	dir, bin := s.Dir(name), buildinfo.Name
	if profile.MarkerOf(dir) == filepath.Join(dir, profile.LegacyMarker) {
		r.warn("LEGACY_MARKER", name, profile.LegacyMarker, bin)
	}
	r.mode(dir, name, "PROFILE_PERMS", 0o700)
	r.mode(filepath.Join(dir, ".credentials.json"), name, "CREDS_PERMS", 0o600)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if p := filepath.Join(dir, e.Name()); isLink(p) && !there(p) {
			r.warn("BROKEN_LINK", name, e.Name(), bin)
		}
	}
	if !s.IsBare(name) {
		for _, item := range s.SharedItems() {
			if there(filepath.Join(s.Claude(), item)) && !profile.Exists(filepath.Join(dir, item)) {
				r.warn("MISSING_SHARED", name, item, bin)
			}
		}
	}
	for _, pa := range profile.PerAccount() {
		item, _, _ := strings.Cut(pa, "/")
		if !there(filepath.Join(s.Claude(), pa)) {
			continue
		}
		if d := filepath.Join(dir, item); isLink(d) && sameTarget(d, filepath.Join(s.Claude(), item)) {
			r.add(Warn, "SHARED_SYNCED", "doctor.SHARED_SYNCED_DIR", name, pa, item, bin, name, item)
		} else if isLink(filepath.Join(dir, pa)) {
			r.add(Warn, "SHARED_SYNCED", "doctor.SHARED_SYNCED_ENTRY", name, pa, bin)
		}
	}
	if isLink(filepath.Join(dir, "settings.json")) {
		r.warn("SHARED_SETTINGS", name)
	}
	plugins := filepath.Join(dir, "plugins")
	if isLink(plugins) {
		r.warn("SHARED_PLUGINS", name, bin, name)
	} else if there(plugins) {
		for _, h := range s.Homes() {
			if h == dir {
				continue
			}
			if f := repair.Mentions(plugins, []string{filepath.Join(h, "plugins")}); f != "" {
				r.warn("FOREIGN_PATHS", name, r.short(f), r.short(h), bin, name)
			}
		}
	}
	if data, err := os.ReadFile(filepath.Join(dir, ".claude.json")); err == nil && !json.Valid(data) { //nolint:gosec // in a profile
		r.warn("CORRUPT_JSON", name, bin, name)
	}
}

func (r *report) shim() {
	s := r.env.Store
	dir := launch.ShimDir(s.Getenv, s.Home)
	shim := filepath.Join(dir, "claude")
	if !launch.IsShim(shim) {
		return // optional: invisible until installed
	}
	bin := buildinfo.Name
	if target := launch.ShimTarget(shim); !launch.Executable(target) {
		r.warn("SHIM_STALE", target, bin)
	}
	if first := launch.First(s.Getenv("PATH")); first != shim {
		if first == "" {
			first = "-"
		}
		r.warn("SHIM_NOT_FIRST", first, r.short(dir), bin)
	}
	r.ide(dir)
}

// ide warns when a JetBrains IDE would start Claude Code around the shim: its
// backend reads the login files, not .bashrc past the interactive check.
// shortcut: Linux and these files only; extend if another system needs it.
func (r *report) ide(shimDir string) {
	home := r.env.Store.Home
	if r.env.GOOS != "linux" || !there(filepath.Join(home, ".cache", "JetBrains")) {
		return
	}
	rel := filepath.ToSlash(strings.TrimPrefix(shimDir, home))
	for _, name := range []string{".profile", ".bash_profile", ".zprofile", ".zshenv"} {
		for _, line := range lines(filepath.Join(home, name)) {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") && strings.Contains(filepath.ToSlash(line), rel) {
				return
			}
		}
	}
	r.warn("IDE_SHIM_PATH", r.short(shimDir))
}

func (r *report) general() {
	s := r.env.Store
	xdg := s.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(s.Home, ".config")
	}
	if there(filepath.Join(xdg, "claude-switch", "default")) && !there(s.DefaultFile()) {
		r.warn("LEGACY_CONFIG", buildinfo.Name)
	}
	if f := profile.FindBinding(r.env.Cwd); f != "" {
		if filepath.Base(f) == profile.LegacyBinding {
			r.warn("LEGACY_BINDING", f, buildinfo.Name)
		}
		v, _ := profile.ReadValue(f)
		r.add(Info, "BINDING", "", v, f)
	}
	if there(filepath.Join(s.Claude(), ".credentials.json")) {
		r.add(Info, "BASE_HAS_LOGIN", "", s.Claude())
	}
	def, _ := s.Default()
	r.add(Info, "DEFAULT_PROFILE", "", def)
}
