//go:build !windows

package fsx

import "os"

// Link makes dst lead to src.
func Link(src, dst string) error { return os.Symlink(src, dst) }
