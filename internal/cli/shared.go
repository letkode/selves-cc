package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"
	kit "go.letkode.cl/cli-kit/doctor"
	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/doctor"
	"go.letkode.cl/selves/internal/launch"
	"go.letkode.cl/selves/internal/msg"
	"go.letkode.cl/selves/internal/profile"
	"go.letkode.cl/selves/internal/repair"
	"go.letkode.cl/selves/internal/shell"
	"go.letkode.cl/selves/internal/ui"
)

// shown turns an error of profile into the message the user reads.
func shown(err error) error {
	var pe *profile.Error
	if !errors.As(err, &pe) {
		return err
	}
	if pe.Usage {
		return badArgs(pe.Key, pe.Args...)
	}
	return failure(pe.Key, pe.Args...)
}

func (a *app) noSessions(name string) error {
	if launch.Sessions("/proc", a.store.Dir(name), a.store.Claude()) > 0 {
		return failure("sessions.close", name)
	}
	return nil
}

func (a *app) printLinks(links []profile.Link) {
	for _, l := range links {
		switch l.State {
		case profile.Linked:
			a.say("    → %s\n", l.Item)
		case profile.Missing:
			a.say("    ~ %s %s\n", l.Item, msg.T("create.missing"))
		case profile.PerEntry:
			a.say("    ⇉ %s %s\n", l.Item, msg.T("relink.per_entry"))
		case profile.Own:
			a.say("    = %s %s\n", l.Item, msg.T("relink.own"))
		}
	}
}

func (a *app) printSync(added, removed int) {
	if added+removed > 0 {
		a.say("    "+msg.T("relink.synced")+"\n", added, removed)
	}
}

func newRelinkCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "relink", Short: msg.T("relink.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error {
			for _, name := range a.store.List() {
				a.say("  %s\n", a.out.Paint(a.stdout, "1", name))
				if a.store.IsBare(name) {
					a.say("    %s\n", msg.T("relink.bare"))
					continue
				}
				dir := a.store.Dir(name)
				links, err := a.store.LinkShared(dir)
				a.printLinks(links)
				if err != nil {
					return err
				}
				added, removed, err := a.store.SyncEntries(dir)
				if err != nil {
					return err
				}
				a.printSync(added, removed)
			}
			return nil
		},
	}
}

func newUnshareCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "unshare <profile> <item>", Short: msg.T("unshare.short"), Args: exactly(2, "unshare <profile> <item>"),
		RunE: func(_ *cobra.Command, args []string) error {
			name, item := args[0], args[1]
			if name != profile.Base && a.store.Exists(name) {
				if err := a.noSessions(name); err != nil {
					return err
				}
			}
			n, err := a.store.Unshare(name, item)
			if err != nil {
				return shown(err)
			}
			a.out.OK(msg.T("unshare.done"), item, name, n)
			return nil
		},
	}
}

func newEntriesCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "entries <profile> <item>", Short: msg.T("entries.short"), Args: exactly(2, "entries <profile> <item>"),
		RunE: func(_ *cobra.Command, args []string) error {
			added, removed, err := a.store.Entries(args[0], args[1])
			if err != nil {
				return shown(err)
			}
			a.printSync(added, removed)
			a.out.OK(msg.T("entries.done"), args[0], args[1])
			return nil
		},
	}
}

func newClaimCmd(a *app) *cobra.Command {
	const use = "claim <profile> <item>/<entry-or-pattern>..."
	return &cobra.Command{
		Use: use, Short: msg.T("claim.short"),
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) < 2 {
				return badArgs("args.usage", buildinfo.Name+" "+use)
			}
			return nil
		},
		RunE: func(_ *cobra.Command, args []string) error {
			steps, n, err := a.store.Claim(args[0], args[1:])
			for _, s := range steps {
				if s.Moved {
					a.out.Info(msg.T(s.Key), s.Args...)
				} else {
					a.out.Warn(msg.T(s.Key), s.Args...)
				}
			}
			if err != nil {
				return shown(err)
			}
			a.out.OK(msg.T("claim.done"), n, args[0])
			return nil
		},
	}
}

func newRepairCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "repair <profile>", Short: msg.T("repair.short"), Args: exactly(1, "repair <profile>"),
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			if !a.store.Exists(name) {
				return failure("profile.absent", name)
			}
			dir := a.store.Dir(name)
			if name != profile.Base {
				if err := a.noSessions(name); err != nil {
					return err
				}
				if err := a.fixForeignPaths(dir); err != nil {
					return err
				}
			}
			file := filepath.Join(dir, ".claude.json")
			if !profile.Exists(file) {
				a.out.Info(msg.T("repair.none"), name)
				return nil
			}
			r, err := repair.JSON(dir, time.Now())
			if r.Corrupt == "" && err == nil {
				a.out.OK(msg.T("repair.valid"), file)
				return nil
			}
			a.reportRepair(dir, r)
			return err
		},
	}
}

// fixForeignPaths points the profile's own plugins back at itself (SPEC 7.1).
func (a *app) fixForeignPaths(dir string) error {
	own := filepath.Join(dir, "plugins")
	if info, err := os.Lstat(own); err != nil || !info.IsDir() {
		return nil
	}
	var olds []string
	for _, h := range a.store.Homes() {
		if h != dir {
			olds = append(olds, filepath.Join(h, "plugins"))
		}
	}
	n, err := repair.Rewrite(own, olds, own)
	if n > 0 {
		a.out.OK(msg.T("repair.foreign"), n)
	}
	return err
}

func newDoctorCmd(a *app) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use: "doctor", Short: msg.T("doctor.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			self, err := os.Executable()
			if err != nil {
				return err
			}
			findings := doctor.Run(doctor.Env{Store: a.store, Cwd: cwd, Self: self, GOOS: runtime.GOOS})
			if asJSON {
				return a.doctorJSON(findings)
			}
			a.say("\n  %s doctor\n\n", buildinfo.Name)
			problems := 0
			marks := map[doctor.Level][2]string{doctor.Info: {"36", "i"}, doctor.Warn: {"33", "!"}, doctor.Error: {"31", "✘"}}
			for _, f := range findings {
				if f.Level != doctor.Info {
					problems++
				}
				a.say("  %s  %-22s %s\n", a.out.Paint(a.stdout, marks[f.Level][0], marks[f.Level][1]), f.Code, f.Message)
			}
			a.say("\n")
			if problems == 0 {
				a.out.OK("%s", msg.T("doctor.clean"))
				return nil
			}
			a.say("  "+msg.T("doctor.count")+"\n\n", problems)
			return &ui.SilentExit{Code: ui.ExitWarnings}
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, msg.T("json.flag"))
	return cmd
}

// doctorJSON uses the shape of the other tools: check, status and message.
func (a *app) doctorJSON(findings []doctor.Finding) error {
	var report kit.Report
	status := map[doctor.Level]kit.Status{doctor.Info: kit.StatusOK, doctor.Warn: kit.StatusWarn, doctor.Error: kit.StatusError}
	problems := false
	for _, f := range findings {
		problems = problems || f.Level != doctor.Info
		report.Add(kit.Finding{Check: f.Code, Status: status[f.Level], Message: f.Message})
	}
	if err := report.WriteJSON(a.stdout); err != nil {
		return err
	}
	if problems {
		return &ui.SilentExit{Code: ui.ExitWarnings}
	}
	return nil
}

func newInitCmd(a *app) *cobra.Command {
	const use = "init <bash|zsh|fish|powershell> [--no-wrapper]"
	var noWrapper bool
	cmd := &cobra.Command{
		Use: use, Short: msg.T("init.short"), Args: exactly(1, use),
		RunE: func(_ *cobra.Command, args []string) error {
			switch args[0] {
			case "bash", "zsh", "fish", "powershell":
			default:
				return badArgs("args.usage", buildinfo.Name+" "+use)
			}
			self, err := os.Executable()
			if err != nil {
				return err
			}
			o := shell.Options{Shell: args[0], Self: self, Wrapper: !noWrapper, Profiles: a.store.List()}
			if dir := launch.ShimDir(a.getenv, a.store.Home); launch.IsShim(filepath.Join(dir, "claude")) {
				o.ShimDir = dir
			}
			_, err = fmt.Fprint(a.stdout, shell.Init(o))
			return err
		},
	}
	cmd.Flags().BoolVar(&noWrapper, "no-wrapper", false, msg.T("init.no_wrapper"))
	return cmd
}

func newShimCmd(a *app) *cobra.Command {
	const use = "shim [install|remove|status]"
	return &cobra.Command{
		Use: use, Short: msg.T("shim.short"),
		RunE: func(_ *cobra.Command, args []string) error {
			sub := "status"
			if len(args) > 0 {
				sub = args[0]
			}
			dir := launch.ShimDir(a.getenv, a.store.Home)
			shim := filepath.Join(dir, "claude")
			switch {
			case len(args) > 1:
			case sub == "install":
				return a.shimInstall(dir, shim)
			case sub == "remove":
				return a.shimRemove(dir, shim)
			case sub == "status":
				a.shimStatus(shim)
				return nil
			}
			return badArgs("args.usage", buildinfo.Name+" "+use)
		},
	}
}

func (a *app) shimInstall(dir, shim string) error {
	if runtime.GOOS == "windows" {
		return failure("shim.windows")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	real := a.getenv(buildinfo.EnvPrefix() + "CLAUDE_BIN")
	if real == "" {
		if real, err = launch.Binary("", a.getenv("PATH"), self); err != nil {
			return failure("shim.no_claude")
		}
	}
	if profile.Exists(shim) && !launch.IsShim(shim) {
		return failure("shim.foreign", shim)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // a folder of executables
		return err
	}
	if err := profile.WriteFile(shim, launch.ShimScript(real, self)); err != nil {
		return err
	}
	if err := os.Chmod(shim, 0o755); err != nil { //nolint:gosec // it is run
		return err
	}
	a.out.OK(msg.T("shim.installed"), a.tildify(shim), buildinfo.Name, a.tildify(real))
	a.out.Info(msg.T("shim.new_shell"), buildinfo.Name, a.tildify(dir))
	a.out.Info(msg.T("shim.cron"), a.tildify(shim))
	return nil
}

func (a *app) shimRemove(dir, shim string) error {
	if !profile.Exists(shim) {
		a.out.Info("%s", msg.T("shim.none"))
		return nil
	}
	if !launch.IsShim(shim) {
		return failure("shim.foreign", shim)
	}
	if err := os.Remove(shim); err != nil {
		return err
	}
	_ = os.Remove(dir) // only when empty
	a.out.OK("%s", msg.T("shim.removed"))
	return nil
}

func (a *app) shimStatus(shim string) {
	if !launch.IsShim(shim) {
		a.out.Info(msg.T("shim.not_enabled"), buildinfo.Name)
		return
	}
	target := launch.ShimTarget(shim)
	a.out.OK(msg.T("shim.status"), a.tildify(shim), a.tildify(target))
	if !launch.Executable(target) {
		a.out.Warn(msg.T("shim.no_target"), target, buildinfo.Name)
	}
	if first := launch.First(a.getenv("PATH")); first == shim {
		a.out.OK("%s", msg.T("shim.first"))
	} else {
		a.out.Warn(msg.T("shim.not_first"), first)
	}
}
