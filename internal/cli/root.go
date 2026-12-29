// Package cli wires the commands: it parses options and calls the other
// packages. It is the only package, with ui, that writes to the terminal.
package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	kit "go.letkode.cl/cli-kit/update"
	"go.letkode.cl/cli-kit/userconfig"
	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/msg"
	"go.letkode.cl/selves/internal/platform"
	"go.letkode.cl/selves/internal/profile"
	"go.letkode.cl/selves/internal/ui"
)

// app carries the process streams and the environment. Tests replace getenv.
type app struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	getenv func(string) string
	out    ui.Printer
	store  profile.Store

	releases   func() (kit.Client, error) // nil: GitHub
	executable func() (string, error)     // nil: os.Executable
}

// Execute runs the command line and returns the process exit code.
func Execute(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	a := &app{stdin: stdin, stdout: stdout, stderr: stderr, getenv: os.Getenv}
	return a.run(args)
}

func (a *app) run(args []string) int {
	a.initLanguage()
	home, err := os.UserHomeDir()
	if err != nil {
		ui.PrintError(a.stderr, err)
		return ui.ExitError
	}
	a.store = profile.Store{Home: home, Getenv: a.getenv}
	a.out = ui.Printer{Out: a.stdout, Err: a.stderr, NoColor: a.getenv("NO_COLOR") != ""}
	root := newRootCmd(a)
	root.SetArgs(args)
	// "<profile> [args...]" never reaches cobra, which would read Claude's options.
	if len(args) > 0 && !profile.Reserved(args[0]) && profile.ValidName(args[0]) && a.store.Exists(args[0]) {
		err = a.launch(args[0], args[1:])
	} else {
		err = root.Execute()
	}
	ui.PrintError(a.stderr, err)
	return ui.ExitCode(err)
}

// initLanguage sets the language of every text before the commands (and their
// help) are built. An unreadable configuration file does not stop anything.
func (a *app) initLanguage() {
	home, _ := os.UserHomeDir()
	saved := ""
	path := filepath.Join(platform.ConfigDir(runtime.GOOS, a.getenv, home), "config.toml")
	if s, err := userconfig.Load(path); err == nil {
		saved = s.Language
	}
	msg.Init(msg.Resolve(a.getenv, saved))
}

func newRootCmd(a *app) *cobra.Command {
	root := &cobra.Command{
		Use:           buildinfo.Name,
		Short:         msg.T("root.short"),
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if v, _ := cmd.Flags().GetBool("version"); v {
				return a.printVersion()
			}
			return a.status()
		},
	}
	root.SetOut(a.stdout)
	root.SetErr(a.stderr)
	root.Flags().BoolP("version", "v", false, msg.T("version.short"))
	localize(root)
	root.SetIn(a.stdin)
	root.AddCommand(newStatusCmd(a), newCreateCmd(a), newAdoptCmd(a), newListCmd(a), newDeleteCmd(a),
		newBindCmd(a), newUnbindCmd(a), newWhichCmd(a), newDefaultCmd(a), newRunCmd(a), newAutoCmd(a), newVersionCmd(a),
		newRelinkCmd(a), newUnshareCmd(a), newEntriesCmd(a), newClaimCmd(a), newRepairCmd(a),
		newDoctorCmd(a), newInitCmd(a), newShimCmd(a),
		newMigrateCmd(a), newDotfilesCmd(a),
		newSetupCmd(a), newUpdateCmd(a), newUninstallCmd(a))
	return root
}

// noArgs rejects positional arguments, which also covers unknown commands.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	if cmd.HasSubCommands() {
		return ui.UsageError(helpHint(cmd), msg.T("root.unknown_command_q"), args[0])
	}
	return ui.UsageError(helpHint(cmd), msg.T("root.s_takes_no_arguments_got"), cmd.CommandPath(), args[0])
}

func helpHint(cmd *cobra.Command) string {
	return fmt.Sprintf(msg.T("root.run_s_help"), cmd.CommandPath())
}

// localize translates cobra's built-in help texts and turns option parsing
// errors into usage errors.
func localize(root *cobra.Command) {
	cobra.AddTemplateFunc("useLine", func(c *cobra.Command) string {
		return strings.Replace(c.UseLine(), "[flags]", msg.T("root.options_placeholder"), 1)
	})
	root.SetUsageTemplate(msg.T("root.usage_if_runnable_useline_end"))
	root.PersistentFlags().BoolP("help", "h", false, msg.T("root.shows_the_help"))
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetHelpCommand(&cobra.Command{
		Use:    msg.T("root.help_command"),
		Short:  msg.T("root.shows_the_help_of_a"),
		Hidden: true,
		RunE: func(c *cobra.Command, args []string) error {
			target, rest, err := c.Root().Find(args)
			if err != nil || target == nil || len(rest) > 0 {
				return ui.UsageError(helpHint(c.Root()), msg.T("root.unknown_command_q"), strings.Join(args, " "))
			}
			return target.Help()
		},
	})
	root.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return ui.UsageError(helpHint(c), msg.T("root.invalid_option_v"), err)
	})
}
