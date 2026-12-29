package cli

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"
	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/dotfiles"
	"go.letkode.cl/selves/internal/launch"
	"go.letkode.cl/selves/internal/migrate"
	"go.letkode.cl/selves/internal/msg"
	"go.letkode.cl/selves/internal/profile"
	"go.letkode.cl/selves/internal/ui"
)

func newMigrateCmd(a *app) *cobra.Command {
	var yes bool
	var root string
	cmd := &cobra.Command{
		Use: "migrate", Short: msg.T("migrate.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error {
			if root == "" {
				root = a.store.Home
			}
			p := migrate.Find(a.store, root)
			if p.Total() == 0 {
				a.out.OK("%s", msg.T("migrate.nothing"))
				return nil
			}
			a.say("\n  %s\n\n", msg.T("migrate.plan"))
			line := func(key string, args ...any) { a.say("    "+msg.T(key)+"\n", args...) }
			for _, d := range p.Markers {
				line("migrate.marker", a.tildify(d), profile.LegacyMarker, profile.Marker)
			}
			for _, f := range p.Bindings {
				line("migrate.binding", a.tildify(f), profile.BindFile)
			}
			if p.Default != "" {
				line("migrate.default", a.tildify(p.Default), a.tildify(a.store.DefaultFile()))
			}
			for _, rc := range p.RCs {
				line("migrate.rc", a.tildify(rc), "."+buildinfo.Name+".bak")
			}
			a.say("\n")
			ok, err := ui.Confirm(a.stdin, a.stdout, msgf("migrate.confirm", p.Total()), yes)
			if err != nil {
				return err
			}
			if !ok {
				a.out.Info("%s", msg.T("delete.cancel"))
				return nil
			}
			if err := migrate.Apply(a.store, p); err != nil {
				return err
			}
			a.out.OK(msg.T("migrate.done"), p.Total())
			if len(p.RCs) > 0 {
				a.out.Info("%s", msg.T("migrate.add"))
				a.say("      %s\n", dotfiles.InitLine(a.shell()))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, msg.T("migrate.yes"))
	cmd.Flags().StringVar(&root, "root", "", msg.T("migrate.root"))
	return cmd
}

// shell is the basename of $SHELL.
func (a *app) shell() string {
	if s := a.getenv("SHELL"); s != "" {
		return filepath.Base(s)
	}
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	return "bash"
}

func (a *app) dotfilesEnv() (dotfiles.Env, error) {
	self, err := os.Executable()
	return dotfiles.Env{Store: a.store, Self: self, Log: func(k dotfiles.Kind, key string, args ...any) {
		switch k {
		case dotfiles.OK:
			a.out.OK(msg.T(key), args...)
		case dotfiles.Info:
			a.out.Info(msg.T(key), args...)
		case dotfiles.Warn:
			a.out.Warn(msg.T(key), args...)
		default:
			a.say(msg.T(key)+"\n", args...)
		}
	}}, err
}

// optional accepts at most one argument.
func optional(use string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) > 1 {
			return badArgs("args.usage", buildinfo.Name+" dotfiles "+use)
		}
		return nil
	}
}

func newDotfilesCmd(a *app) *cobra.Command {
	root := &cobra.Command{
		Use: "dotfiles", Short: msg.T("dotfiles.short"), Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	var noInit bool
	folder := func(args []string) string {
		if len(args) == 1 {
			return args[0]
		}
		return filepath.Join(a.store.Home, buildinfo.Name+"-dotfiles")
	}

	export := &cobra.Command{
		Use: "export [dir]", Short: msg.T("dotfiles.export"), Args: optional("export [dir]"),
		RunE: func(_ *cobra.Command, args []string) error {
			e, err := a.dotfilesEnv()
			if err != nil {
				return err
			}
			d := folder(args)
			a.say("\n  "+msg.T("dotfiles.to")+"\n\n", d)
			err = e.Export(d)
			if errors.Is(err, dotfiles.ErrNotExport) {
				return failure("dotfiles.not_export", d)
			}
			if err == nil {
				a.out.Info(msg.T("dotfiles.next"), d)
			}
			return err
		},
	}
	install := &cobra.Command{
		Use: "install [dir] [--no-init]", Short: msg.T("dotfiles.install"), Args: optional("install [dir] [--no-init]"),
		RunE: func(_ *cobra.Command, args []string) error {
			e, err := a.dotfilesEnv()
			if err != nil {
				return err
			}
			claude, err := launch.Binary(a.getenv(buildinfo.EnvPrefix()+"CLAUDE_BIN"), a.getenv("PATH"), e.Self)
			if err != nil {
				return failure("dotfiles.no_claude")
			}
			if launch.Running("/proc") {
				return failure("dotfiles.close")
			}
			d := folder(args)
			a.say("\n  "+msg.T("dotfiles.from")+"\n\n", d)
			err = e.Install(d, dotfiles.InstallOptions{Claude: claude, Shell: a.shell(), NoInit: noInit})
			if errors.Is(err, dotfiles.ErrNoBase) {
				return failure("dotfiles.no_base", d)
			}
			return err
		},
	}
	install.Flags().BoolVar(&noInit, "no-init", false, msg.T("dotfiles.no_init"))
	backup := &cobra.Command{
		Use: "backup-history [file]", Short: msg.T("dotfiles.backup"), Args: optional("backup-history [file]"),
		RunE: func(_ *cobra.Command, args []string) error {
			e, err := a.dotfilesEnv()
			if err != nil {
				return err
			}
			out := filepath.Join(a.store.Home, buildinfo.Name+"-history-"+time.Now().Format("2006-01-02")+".tgz")
			if len(args) == 1 {
				out = args[0]
			}
			if launch.Running("/proc") {
				a.out.Warn("%s", msg.T("dotfiles.incomplete"))
			}
			err = e.Backup(out)
			if errors.Is(err, dotfiles.ErrNoHistory) {
				return failure("dotfiles.no_history")
			}
			if err == nil {
				a.out.OK(msg.T("dotfiles.saved"), out)
			}
			return err
		},
	}
	restore := &cobra.Command{
		Use: "restore-history <file>", Short: msg.T("dotfiles.restore"),
		Args: exactly(1, "dotfiles restore-history <archive.tgz>"),
		RunE: func(_ *cobra.Command, args []string) error {
			e, err := a.dotfilesEnv()
			if err != nil {
				return err
			}
			if launch.Running("/proc") {
				return failure("dotfiles.close")
			}
			bad, err := e.Restore(args[0])
			if errors.Is(err, dotfiles.ErrBadArchive) {
				return failure("dotfiles.bad_archive", bad)
			}
			if err == nil {
				a.out.OK("%s", msg.T("dotfiles.restored"))
			}
			return err
		},
	}
	root.AddCommand(export, install, backup, restore)
	return root
}
