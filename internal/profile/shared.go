package profile

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/repair"
)

// EntriesFile lists the items of a profile that are linked entry by entry.
const EntriesFile = "." + buildinfo.Name + "-entries"

// perAccount are entries that belong to one account and are never shared (SPEC 6.6).
var perAccount = []string{"skills/synced"}

// Error is a failure the user can act on. Key is a message key of msg.
type Error struct {
	Key   string
	Args  []any
	Usage bool // exit code 2
}

func (e *Error) Error() string { return e.Key }

func fail(key string, args ...any) error { return &Error{Key: key, Args: args} }

// State is what happened to a shared item.
type State int

// The states of a shared item.
const (
	Linked  State = iota
	Missing       // base does not have it
	PerEntry
	Own // the profile's own copy, untouched
)

// Link says what happened to a shared item.
type Link struct {
	Item  string
	State State
}

// PerAccount are the items/entries that are never shared.
func PerAccount() []string { return perAccount }

// SharedItems are the items shared with base.
func (s Store) SharedItems() []string {
	v := s.Getenv(buildinfo.EnvPrefix() + "SHARED")
	if v == "" {
		v = "CLAUDE.md skills rules agents commands"
	}
	return strings.Fields(v)
}

func isLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// there follows links: a dangling link is not there.
func there(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func entryItems(dir string) []string {
	data, err := os.ReadFile(filepath.Join(dir, EntriesFile)) //nolint:gosec // in a profile folder
	if err != nil {
		return nil
	}
	return strings.Fields(string(data))
}

func recordEntries(dir, item string) error {
	items := entryItems(dir)
	if slices.Contains(items, item) {
		return nil
	}
	return os.WriteFile(filepath.Join(dir, EntriesFile), []byte(strings.Join(append(items, item), "\n")+"\n"), 0o600)
}

// SyncEntries links the base entries a per-entry item lacks and drops dangling
// links into base. Entries of the profile's own are never touched (SPEC 6.4).
func (s Store) SyncEntries(dir string) (added, removed int, err error) {
	for _, item := range entryItems(dir) {
		d, base := filepath.Join(dir, item), filepath.Join(s.Claude(), item)
		if !isDir(d) || isLink(d) {
			continue
		}
		own, err := os.ReadDir(d)
		if err != nil {
			return added, removed, err
		}
		for _, e := range own {
			l := filepath.Join(d, e.Name())
			target, err := os.Readlink(l)
			if err != nil || !strings.HasPrefix(target, base+string(os.PathSeparator)) {
				continue
			}
			if !there(l) || slices.Contains(perAccount, item+"/"+e.Name()) {
				if err := os.Remove(l); err != nil {
					return added, removed, err
				}
				removed++
			}
		}
		shared, err := os.ReadDir(base)
		if err != nil {
			continue // base does not have the item
		}
		for _, e := range shared {
			name := e.Name()
			src, dst := filepath.Join(base, name), filepath.Join(d, name)
			if strings.HasPrefix(name, ".") || slices.Contains(perAccount, item+"/"+name) || !there(src) || Exists(dst) {
				continue
			}
			if err := os.Symlink(src, dst); err != nil {
				return added, removed, err
			}
			added++
		}
	}
	return added, removed, nil
}

// LinkShared links the shared layer into a profile, keeping its own copies.
func (s Store) LinkShared(dir string) ([]Link, error) {
	perEntryDefault := strings.Fields(s.Getenv(buildinfo.EnvPrefix() + "ENTRIES"))
	var links []Link
	for _, item := range s.SharedItems() {
		src, dst := filepath.Join(s.Claude(), item), filepath.Join(dir, item)
		state := Missing
		var err error
		switch {
		case isLink(dst):
			if there(src) {
				state = Linked
				if err = os.Remove(dst); err == nil {
					err = os.Symlink(src, dst)
				}
			}
		case isDir(dst) && slices.Contains(entryItems(dir), item):
			state = PerEntry
		case Exists(dst):
			state = Own
		case isDir(src) && slices.Contains(perEntryDefault, item):
			state = PerEntry
			if err = os.MkdirAll(dst, 0o700); err == nil {
				err = recordEntries(dir, item)
			}
		case there(src):
			state = Linked
			err = os.Symlink(src, dst)
		}
		if err != nil {
			return links, err
		}
		links = append(links, Link{item, state})
	}
	return links, nil
}

// Entries switches an item of a profile to per-entry mode.
func (s Store) Entries(name, item string) (added, removed int, err error) {
	dir := s.Dir(name)
	switch {
	case name == Base:
		return 0, 0, fail("shared.base_source")
	case !s.Exists(name):
		return 0, 0, fail("profile.absent", name)
	case item == "" || item == "." || item == ".." || strings.ContainsAny(item, `/\`):
		return 0, 0, &Error{Key: "entries.invalid", Args: []any{item}, Usage: true}
	}
	src, dst := filepath.Join(s.Claude(), item), filepath.Join(dir, item)
	if there(src) && !isDir(src) {
		return 0, 0, fail("entries.not_dir_base", item)
	}
	if isLink(dst) {
		a, errA := filepath.EvalSymlinks(dst)
		b, errB := filepath.EvalSymlinks(src)
		if errA != nil || errB != nil || a != b {
			return 0, 0, fail("entries.other_link", dst)
		}
		if err := os.Remove(dst); err != nil {
			return 0, 0, err
		}
	} else if there(dst) && !isDir(dst) {
		return 0, 0, fail("entries.not_dir", dst)
	}
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return 0, 0, err
	}
	if err := recordEntries(dir, item); err != nil {
		return 0, 0, err
	}
	return s.SyncEntries(dir)
}

// Claimed is one step of Claim: a moved entry, or one skipped and why.
type Claimed struct {
	Key   string
	Args  []any
	Moved bool
}

// Claim moves base entries matching "<item>/<pattern>" into one profile (SPEC 6.5).
func (s Store) Claim(name string, specs []string) (steps []Claimed, moved int, err error) {
	switch {
	case name == Base:
		return nil, 0, fail("claim.base")
	case !s.Exists(name):
		return nil, 0, fail("profile.absent", name)
	}
	dir := s.Dir(name)
	for _, spec := range specs {
		item, pat, ok := strings.Cut(spec, "/")
		if !ok || pat == "" || strings.Contains(pat, "/") {
			return steps, moved, &Error{Key: "claim.invalid", Args: []any{spec}, Usage: true}
		}
		if !slices.Contains(entryItems(dir), item) {
			if _, _, err := s.Entries(name, item); err != nil {
				return steps, moved, err
			}
		}
		base := filepath.Join(s.Claude(), item)
		entries, _ := os.ReadDir(base)
		for _, e := range entries {
			n := e.Name()
			match, err := filepath.Match(pat, n)
			if err != nil {
				return steps, moved, &Error{Key: "claim.invalid", Args: []any{spec}, Usage: true}
			}
			// As in a shell, a wildcard does not match hidden entries.
			src := filepath.Join(base, n)
			if !match || strings.HasPrefix(n, ".") && !strings.HasPrefix(pat, ".") || !there(src) {
				continue
			}
			if isLink(src) {
				steps = append(steps, Claimed{Key: "claim.skip_link", Args: []any{src}})
				continue
			}
			if slices.Contains(perAccount, item+"/"+n) {
				steps = append(steps, Claimed{Key: "claim.skip_account", Args: []any{item + "/" + n}})
				continue
			}
			dst := filepath.Join(dir, item, n)
			if isLink(dst) {
				if err := os.Remove(dst); err != nil {
					return steps, moved, err
				}
			} else if there(dst) {
				steps = append(steps, Claimed{Key: "claim.skip_own", Args: []any{n, name}})
				continue
			}
			if err := os.Rename(src, dst); err != nil {
				return steps, moved, err
			}
			moved++
			steps = append(steps, Claimed{Key: "claim.moved", Args: []any{item + "/" + n, name}, Moved: true})
		}
	}
	if moved == 0 {
		return steps, 0, fail("claim.nothing", s.Claude())
	}
	for _, p := range s.List() {
		if _, _, err := s.SyncEntries(s.Dir(p)); err != nil {
			return steps, moved, err
		}
	}
	return steps, moved, nil
}

// Homes are base and every folder next to it that looks like a profile.
func (s Store) Homes() []string {
	homes := []string{s.Claude()}
	entries, _ := os.ReadDir(s.Home)
	for _, e := range entries {
		if p := filepath.Join(s.Home, e.Name()); strings.HasPrefix(e.Name(), ".claude-") && isDir(p) {
			homes = append(homes, p)
		}
	}
	return homes
}

// Unshare replaces a shared link with the profile's own copy and rewrites the
// paths recorded in its JSON files. It returns how many files changed.
func (s Store) Unshare(name, item string) (int, error) {
	switch {
	case name == Base:
		return 0, fail("shared.base_source")
	case !s.Exists(name):
		return 0, fail("profile.absent", name)
	}
	dir := s.Dir(name)
	dst := filepath.Join(dir, item)
	raw, err := os.Readlink(dst)
	if err != nil {
		return 0, fail("unshare.not_link", dst)
	}
	src, err := filepath.EvalSymlinks(dst)
	if err != nil {
		return 0, fail("unshare.broken", dst)
	}
	if !filepath.IsAbs(raw) {
		raw = filepath.Join(dir, raw)
	}
	tmp := dst + "." + buildinfo.Name + "-tmp"
	if err := os.RemoveAll(tmp); err != nil {
		return 0, err
	}
	if err := copyTree(src, tmp); err != nil {
		_ = os.RemoveAll(tmp)
		return 0, fail("unshare.copy_failed", err)
	}
	if err := os.Remove(dst); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return 0, err
	}
	if !isDir(dst) {
		return 0, nil
	}
	// While shared, Claude Code may have recorded the path under any profile.
	olds := []string{filepath.Clean(raw), src}
	for _, h := range s.Homes() {
		if o := filepath.Join(h, item); o != dst {
			olds = append(olds, o)
		}
	}
	return repair.Rewrite(dst, olds, dst)
}

// copyTree copies like "cp -a": links stay links, modes and times are kept.
func copyTree(src, dst string) error {
	var dirs []func() error // modes and times of folders, set once they are filled
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		keep := func() error {
			if err := os.Chmod(to, info.Mode().Perm()); err != nil {
				return err
			}
			return os.Chtimes(to, info.ModTime(), info.ModTime())
		}
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(target, to) //nolint:gosec // copying the user's own shared item
		case d.IsDir():
			dirs = append(dirs, keep)
			return os.Mkdir(to, 0o700)
		case !d.Type().IsRegular():
			return nil // sockets and pipes are not content
		}
		in, err := os.Open(path) //nolint:gosec // inside the shared item
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) //nolint:gosec // inside the new copy
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		return keep()
	})
	for i := len(dirs) - 1; i >= 0 && err == nil; i-- {
		err = dirs[i]()
	}
	return err
}
