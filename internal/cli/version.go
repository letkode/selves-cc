package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/msg"
)

func newVersionCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: msg.T("version.short"),
		Args:  noArgs,
		RunE:  func(*cobra.Command, []string) error { return a.printVersion() },
	}
}

// printVersion writes "<name> <version>" (SPEC 8.15).
func (a *app) printVersion() error {
	_, err := fmt.Fprintf(a.stdout, "%s %s\n", buildinfo.Name, buildinfo.Version)
	return err
}
