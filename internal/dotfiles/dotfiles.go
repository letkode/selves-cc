// Package dotfiles exports the setup to a folder and rebuilds it (SPEC 8.14).
// The layout is shared with the bash edition. Credentials, .claude.json,
// history, caches and sessions are never exported.
package dotfiles

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"go.letkode.cl/selves/internal/fsx"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/profile"
)

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// Kind of a line of output.
type Kind int

// The kinds of output.
const (
	OK Kind = iota
	Info
	Warn
	Line // plain text, already formatted by the key
)

// Env is what the operations work with. Log receives message keys of msg.
type Env struct {
	Store profile.Store
	Self  string // this program
	Log   func(k Kind, key string, args ...any)
}

func perAccountPaths(root, item string) []string {
	var out []string
	for _, pa := range profile.PerAccount() {
		if rest, ok := strings.CutPrefix(pa, item); ok && (rest == "" || rest[0] == '/') {
			out = append(out, filepath.Join(root, filepath.FromSlash(rest)))
		}
	}
	return out
}

func there(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// copyInto copies src onto dst following links, merging folders (cp -RL).
// A link found at the destination is replaced, never written through.
func (e Env) copyInto(src, dst string, depth int) error {
	info, err := os.Stat(src)
	if err != nil || depth > 40 {
		e.Log(Warn, "dotfiles.skipped", src) // dangling link or a loop
		return nil
	}
	if fsx.IsLink(dst) {
		if err := os.Remove(dst); err != nil {
			return err
		}
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode().Perm()|0o700); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := e.copyInto(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name()), depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	return copyFile(src, dst, info.Mode().Perm())
}

// copyFile replaces dst in one step.
func copyFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src) //nolint:gosec // part of the setup of the user
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+buildinfo.Name+"-tmp.*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = io.Copy(tmp, in)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), mode)
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

// linksIntoBase reports whether path is a link whose own target sits directly
// in base's item folder. Only the first hop counts: base entries may be links.
func (e Env) linksIntoBase(path, item string) bool {
	raw, err := os.Readlink(path)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(raw) {
		raw = filepath.Join(filepath.Dir(path), raw)
	}
	parent, errA := fsx.Resolve(filepath.Dir(raw))
	base, errB := fsx.Resolve(filepath.Join(e.Store.Claude(), item))
	return errA == nil && errB == nil && parent == base
}
