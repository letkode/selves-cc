// Command selves gives Claude Code folder-aware profiles.
package main

import (
	"os"

	"go.letkode.cl/selves/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
