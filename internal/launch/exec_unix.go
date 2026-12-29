//go:build !windows

package launch

import (
	"os"
	"syscall"
)

var claudeNames = []string{"claude"}

func executable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}

// Exec replaces this process with bin. It only returns on failure.
func Exec(bin string, args, env []string) (int, error) {
	return 1, syscall.Exec(bin, append([]string{bin}, args...), env) //nolint:gosec // starting claude is the purpose
}
