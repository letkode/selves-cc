package launch

import (
	"os"

	"golang.org/x/sys/unix"
)

// configDirs is the configuration folder of each Claude Code process.
func configDirs(_, base string) []string {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.uid", os.Getuid())
	if err != nil {
		return nil
	}
	var found []string
	for _, p := range procs {
		pid := int(p.Proc.P_pid)
		if pid == os.Getpid() {
			continue
		}
		raw, err := unix.SysctlRaw("kern.procargs2", pid)
		if err != nil {
			continue
		}
		if dir, ok := parseProcargs(raw, base); ok {
			found = append(found, dir)
		}
	}
	return found
}
