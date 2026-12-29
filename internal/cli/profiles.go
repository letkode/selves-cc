package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/msg"
	"go.letkode.cl/selves/internal/profile"
	"go.letkode.cl/selves/internal/ui"
)

func msgf(key string, args ...any) string { return fmt.Sprintf(msg.T(key), args...) }

// failure is an error with exit code 1; badArgs one with exit code 2.
func failure(key string, args ...any) error {
	return &ui.UserError{Msg: fmt.Sprintf(msg.T(key), args...)}
}

func badArgs(key string, args ...any) error {
	return ui.UsageError("", msg.T(key), args...)
}

// exactly requires n arguments.
func exactly(n int, usage string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) != n {
			return badArgs("args.usage", buildinfo.Name+" "+usage)
		}
		return nil
	}
}

func (a *app) checkNewName(name string) error {
	switch other := a.store.Collision(name); {
	case !profile.ValidName(name):
		return badArgs("name.invalid", name)
	case profile.Reserved(name):
		return badArgs("name.reserved", name)
	case other != "":
		return badArgs("name.collides", name, other)
	}
	return nil
}

// resolve is the profile of the current folder.
func (a *app) resolve() (profile.Resolution, error) {
	dir, err := os.Getwd() // the logical path ($PWD), as the user sees it
	if err != nil {
		return profile.Resolution{}, err
	}
	r, err := a.store.Resolve(dir)
	switch {
	case errors.Is(err, profile.ErrInvalidName):
		return r, failure("binding.invalid", r.Name, r.File)
	case errors.Is(err, profile.ErrMissing):
		return r, failure("binding.missing", r.Name, r.File, buildinfo.Name, r.Name)
	}
	return r, err
}

func how(r profile.Resolution) string {
	switch r.Source {
	case profile.FromBinding:
		return fmt.Sprintf(msg.T("how.binding"), r.File)
	case profile.FromDefault:
		return msg.T("how.default")
	}
	return msg.T("how.fallback")
}

func (a *app) tildify(path string) string {
	if rest, ok := strings.CutPrefix(path, a.store.Home); ok && (rest == "" || rest[0] == os.PathSeparator) {
		return "~" + rest
	}
	return path
}

func (a *app) say(format string, args ...any) { _, _ = fmt.Fprintf(a.stdout, format, args...) }

func newCreateCmd(a *app) *cobra.Command {
	var bare bool
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: msg.T("create.short"),
		Args:  exactly(1, "create <name> [--bare]"),
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			if err := a.checkNewName(name); err != nil {
				return err
			}
			dir := a.store.Dir(name)
			if profile.Exists(dir) {
				if profile.MarkerOf(dir) != "" {
					return failure("create.exists", name)
				}
				return failure("create.use_adopt", dir, buildinfo.Name, name)
			}
			links, err := a.store.Create(name, bare)
			if err != nil {
				return err
			}
			a.say("\n  "+msg.T("create.title")+"\n", name)
			a.printLinks(links)
			if bare {
				a.say("    %s\n", msg.T("create.nothing"))
			}
			a.say("\n")
			a.out.OK(msg.T("create.done"), dir)
			a.out.Info(msg.T("create.login"), buildinfo.Name, name)
			return nil
		},
	}
	cmd.Flags().BoolVar(&bare, "bare", false, msg.T("create.bare"))
	return cmd
}

func newAdoptCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "adopt <name>",
		Short: msg.T("adopt.short"),
		Args:  exactly(1, "adopt <name>"),
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			if err := a.checkNewName(name); err != nil {
				return err
			}
			dir := a.store.Dir(name)
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				return failure("adopt.no_dir", dir)
			}
			if profile.MarkerOf(dir) != "" {
				return failure("adopt.already", dir)
			}
			if err := a.store.Adopt(name); err != nil {
				return err
			}
			a.out.OK(msg.T("adopt.done"), dir, name)
			a.out.Info(msg.T("adopt.relink"), buildinfo.Name)
			return nil
		},
	}
}

func (a *app) list() error {
	def, _ := a.store.Default()
	bound := ""
	if dir, err := os.Getwd(); err == nil {
		if f := profile.FindBinding(dir); f != "" {
			bound, _ = profile.ReadValue(f)
		}
	}
	a.say("\n  %s\n\n", a.out.Paint(a.stdout, "1", msg.T("list.title")))
	for _, name := range append([]string{profile.Base}, a.store.List()...) {
		dir := a.store.Dir(name)
		mark := "  "
		if name == def {
			mark = a.out.Paint(a.stdout, "33", "★") + " "
		}
		if name == bound {
			mark = a.out.Paint(a.stdout, "32", "●") + " "
		}
		login := map[string]string{"yes": "list.logged_in", "keychain": "list.keychain", "no": "list.no_login"}[a.store.Login(dir)]
		bare := ""
		if a.store.IsBare(name) {
			bare = " " + msg.T("list.bare")
		}
		a.say("  %s%-14s %-34s %s%s\n", mark, name, a.tildify(dir), msg.T(login), bare)
	}
	a.say("\n  %s\n\n", msg.T("list.legend"))
	return nil
}

func (a *app) status() error {
	r, err := a.resolve()
	if err != nil {
		return err
	}
	a.say("\n  %s %s  (%s)\n", msg.T("status.here"), a.out.Paint(a.stdout, "32", r.Name), how(r))
	return a.list()
}

func newListCmd(a *app) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: msg.T("list.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error {
			if asJSON {
				return a.listJSON()
			}
			return a.list()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, msg.T("json.flag"))
	return cmd
}

func newStatusCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "status", Short: msg.T("status.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error { return a.status() },
	}
}

func newWhichCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "which", Short: msg.T("which.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error {
			r, err := a.resolve()
			if err != nil {
				return err
			}
			a.say("%s\n", r.Name)
			_, err = fmt.Fprintf(a.stderr, "  (%s)\n", how(r))
			return err
		},
	}
}

func newDeleteCmd(a *app) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "delete <name>", Aliases: []string{"rm", "remove"}, Short: msg.T("delete.short"),
		Args: exactly(1, "delete <name> [--yes]"),
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			if name == profile.Base {
				return failure("delete.base")
			}
			if !a.store.Exists(name) {
				return failure("profile.absent", name)
			}
			dir := a.store.Dir(name)
			a.out.Warn(msg.T("delete.warning"), dir)
			ok, err := ui.Confirm(a.stdin, a.stdout, fmt.Sprintf(msg.T("delete.confirm"), name), yes)
			if err != nil {
				return err
			}
			if !ok {
				a.out.Info("%s", msg.T("delete.cancel"))
				return nil
			}
			inKeychain := a.store.HasKeychainItem(dir)
			if err := a.store.Delete(name); err != nil {
				return err
			}
			a.out.OK(msg.T("delete.done"), dir)
			if !inKeychain {
				return nil
			}
			// Asked apart: "--yes" covers the folder only.
			if remove, err := ui.Confirm(a.stdin, a.stdout, msg.T("delete.keychain"), false); err != nil || !remove {
				a.out.Info(msg.T("delete.keychain_kept"), a.store.KeychainService(dir))
				return nil
			}
			return a.store.DeleteKeychainItem(dir)
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, msg.T("delete.yes"))
	return cmd
}

func newBindCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "bind <profile>", Short: msg.T("bind.short"), Args: exactly(1, "bind <profile>"),
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			if !a.store.Exists(name) {
				return failure("profile.absent", name)
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			if err := profile.WriteFile(filepath.Join(dir, profile.BindFile), name+"\n"); err != nil {
				return err
			}
			a.out.OK(msg.T("bind.done"), dir, name)
			// Git metadata is never changed: only the command is shown.
			if exec.Command("git", "rev-parse", "--git-dir").Run() == nil {
				a.out.Info(msg.T("bind.git"), profile.BindFile)
				a.say("      echo %s >> \"$(git rev-parse --git-dir)/info/exclude\"\n", profile.BindFile)
			}
			return nil
		},
	}
}

func newUnbindCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "unbind", Short: msg.T("unbind.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error {
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			file := filepath.Join(dir, profile.BindFile)
			if !profile.Exists(file) {
				return failure("unbind.none", profile.BindFile)
			}
			if err := os.Remove(file); err != nil {
				return err
			}
			a.out.OK(msg.T("unbind.done"), dir)
			return nil
		},
	}
}

func newDefaultCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use: "default [name]", Short: msg.T("default.short"),
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 1 {
				return badArgs("args.usage", buildinfo.Name+" default [name]")
			}
			return nil
		},
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				name, _ := a.store.Default()
				a.say("%s\n", name)
				return nil
			}
			name, file := args[0], a.store.DefaultFile()
			if name == profile.Base {
				if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
					return err
				}
				a.out.OK("%s", msg.T("default.reset"))
				return nil
			}
			if !a.store.Exists(name) {
				return failure("profile.absent", name)
			}
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil { //nolint:gosec // same mode as the bash edition
				return err
			}
			if err := profile.WriteFile(file, name+"\n"); err != nil {
				return err
			}
			a.out.OK(msg.T("default.set"), name)
			return nil
		},
	}
}

// listed is a profile in "list --json".
type listed struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Login   string `json:"login"` // yes, no, or keychain when macOS does not tell
	Default bool   `json:"default"`
	Bound   bool   `json:"bound"` // the folder binding of the current directory
}

func (a *app) listJSON() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	bound := ""
	if f := profile.FindBinding(cwd); f != "" {
		bound, _ = profile.ReadValue(f)
	}
	def, _ := a.store.Default()
	var out []listed
	for _, name := range append([]string{profile.Base}, a.store.List()...) {
		dir := a.store.Dir(name)
		out = append(out, listed{name, dir, a.store.Login(dir), name == def, name == bound})
	}
	enc := json.NewEncoder(a.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
