package cli

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"
	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/launch"
	"go.letkode.cl/selves/internal/msg"
	"go.letkode.cl/selves/internal/profile"
	"go.letkode.cl/selves/internal/repair"
	"go.letkode.cl/selves/internal/ui"
)

// launch starts Claude Code with a profile (SPEC 5). args go to it untouched.
func (a *app) launch(name string, args []string) error {
	if !a.store.Exists(name) {
		return failure("profile.create", name, buildinfo.Name, name)
	}
	prefix := buildinfo.EnvPrefix()
	self, err := os.Executable()
	if err != nil {
		return err
	}
	override := a.getenv(prefix + "CLAUDE_BIN")
	bin, err := launch.Binary(override, a.getenv("PATH"), self)
	switch {
	case errors.Is(err, launch.ErrNotFound):
		return failure("launch.not_found")
	case errors.Is(err, launch.ErrNotExecutable):
		return failure("launch.not_executable", bin)
	case errors.Is(err, launch.ErrRecursion):
		return failure("launch.recursion", bin, buildinfo.Name, prefix+"CLAUDE_BIN")
	}
	quiet := a.getenv(prefix+"QUIET") != ""
	if !quiet {
		for _, v := range []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"} {
			if a.getenv(v) != "" {
				a.out.Warn(msg.T("launch.api_key"), v)
			}
		}
	}
	dir := a.store.Dir(name)
	if a.getenv(prefix+"NO_REPAIR") == "" {
		r, err := repair.JSON(dir, time.Now())
		a.reportRepair(dir, r)
		if err != nil {
			a.out.Warn("%v", err)
		}
	}
	if name != profile.Base {
		if _, _, err := a.store.SyncEntries(dir); err != nil {
			a.out.Warn("%v", err)
		}
	}
	if runtime.GOOS == "linux" && !quiet {
		if n := launch.Sessions("/proc", dir, a.store.Claude()); n > 0 {
			a.out.Note(msg.T("launch.sessions"), n, name)
		}
	}
	configDir := dir
	if name == profile.Base {
		configDir = ""
	}
	code, err := launch.Exec(bin, args, launch.Env(os.Environ(), name, configDir))
	if err != nil {
		return err
	}
	return &ui.SilentExit{Code: code}
}

// reportRepair says what happened to a corrupt .claude.json.
func (a *app) reportRepair(dir string, r repair.Result) {
	if r.Corrupt == "" {
		return
	}
	a.out.Warn(msg.T("repair.corrupt"), filepath.Join(dir, ".claude.json"), r.Corrupt)
	if r.Restored != "" {
		a.out.Note(msg.T("repair.restored"), r.Restored)
	} else {
		a.out.Warn(msg.T("repair.no_backup"), filepath.Join(dir, "backups"))
	}
}

// dropSeparator removes the "--" that separates our arguments from Claude's.
func dropSeparator(args []string) []string {
	if len(args) > 0 && args[0] == "--" {
		return args[1:]
	}
	return args
}

func newRunCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "run <name> [--] [args...]", Aliases: []string{"launch"}, Short: msg.T("run.short"),
		DisableFlagParsing: true,
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return badArgs("args.usage", buildinfo.Name+" run <name> [--] [args...]")
			}
			return a.launch(args[0], dropSeparator(args[1:]))
		},
	}
}

func newAutoCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "auto [--] [args...]", Short: msg.T("auto.short"), DisableFlagParsing: true,
		RunE: func(_ *cobra.Command, args []string) error {
			r, err := a.resolve()
			if err != nil {
				return err
			}
			return a.launch(r.Name, dropSeparator(args))
		},
	}
}
