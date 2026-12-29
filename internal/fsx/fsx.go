// Package fsx hides how links work on each system: symlinks everywhere, and on
// Windows junctions for folders, since they need no special permission.
package fsx

import (
	"os"
	"path/filepath"
)

// IsLink reports whether path is a symlink or a junction.
func IsLink(path string) bool {
	_, err := os.Readlink(path)
	return err == nil
}

// Resolve follows links, junctions included, which filepath.EvalSymlinks does
// not. The target must exist.
func Resolve(path string) (string, error) {
	for range 40 {
		target, err := os.Readlink(path)
		if err != nil {
			return filepath.EvalSymlinks(path)
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(path), target)
		}
		path = target
	}
	return filepath.EvalSymlinks(path) // a loop: let the system report it
}

// Same reports whether a and b lead to the same file or folder.
func Same(a, b string) bool {
	ia, errA := os.Stat(a)
	ib, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}
