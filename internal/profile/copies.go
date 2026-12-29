package profile

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/fsx"
)

// CopiesFile records the files copied where a link was not possible (SPEC 6.2),
// one "item<TAB>hash" per line.
const CopiesFile = "." + buildinfo.Name + "-copies"

// linkFunc is replaced by tests to force a copy.
var linkFunc = fsx.Link

func hashOf(path string) string {
	data, err := os.ReadFile(path) //nolint:gosec // a shared file
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func copies(dir string) map[string]string {
	m := map[string]string{}
	data, err := os.ReadFile(filepath.Join(dir, CopiesFile)) //nolint:gosec // in a profile folder
	if err != nil {
		return m
	}
	for _, line := range strings.Split(string(data), "\n") {
		if item, hash, ok := strings.Cut(line, "\t"); ok {
			m[item] = hash
		}
	}
	return m
}

func saveCopies(dir string, m map[string]string) error {
	path := filepath.Join(dir, CopiesFile)
	if len(m) == 0 {
		if Exists(path) {
			return os.Remove(path)
		}
		return nil
	}
	var lines []string
	for item, hash := range m {
		lines = append(lines, item+"\t"+hash+"\n")
	}
	slices.Sort(lines)
	return os.WriteFile(path, []byte(strings.Join(lines, "")), 0o600)
}

// share links src at dir/item, and copies a file that cannot be linked.
func share(src, dir, item string) error {
	dst := filepath.Join(dir, filepath.FromSlash(item))
	err := linkFunc(src, dst)
	if err == nil || isDir(src) {
		return err
	}
	data, rerr := os.ReadFile(src) //nolint:gosec // a shared file
	if rerr != nil {
		return err
	}
	if werr := os.WriteFile(dst, data, 0o600); werr != nil { //nolint:gosec // inside a profile folder
		return werr
	}
	m := copies(dir)
	m[item] = hashOf(dst)
	return saveCopies(dir, m)
}

// untouchedCopy reports whether dir/item is a copy the user did not edit.
func untouchedCopy(dir, item string) bool {
	hash, ok := copies(dir)[item]
	return ok && hash == hashOf(filepath.Join(dir, filepath.FromSlash(item)))
}

func forgetCopy(dir, item string) error {
	m := copies(dir)
	delete(m, item)
	return saveCopies(dir, m)
}

// Drifted lists the copies that no longer match base.
func (s Store) Drifted(name string) []string {
	dir := s.Dir(name)
	var out []string
	for item := range copies(dir) {
		src := filepath.Join(s.Claude(), filepath.FromSlash(item))
		if there(src) && hashOf(src) != hashOf(filepath.Join(dir, filepath.FromSlash(item))) {
			out = append(out, item)
		}
	}
	slices.Sort(out)
	return out
}
