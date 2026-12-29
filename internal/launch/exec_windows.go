package launch

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
)

var claudeNames = []string{"claude.exe", "claude.cmd"}

func executable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// Exec runs bin on the same console and returns its exit code. Ctrl+C reaches
// the child from the console; this process only has to survive it.
func Exec(bin string, args, env []string) (int, error) {
	signal.Ignore(os.Interrupt)
	cmd := exec.Command(bin, args...) //nolint:gosec // starting claude is the purpose
	cmd.Stdin, cmd.Stdout, cmd.Stderr, cmd.Env = os.Stdin, os.Stdout, os.Stderr, env
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}
