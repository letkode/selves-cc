package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/cli-kit/i18n"
	"go.letkode.cl/cli-kit/userconfig"
	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/launch"
	"go.letkode.cl/selves/internal/msg"
	"go.letkode.cl/selves/internal/platform"
	"go.letkode.cl/selves/internal/profile"
	"go.letkode.cl/selves/internal/ui"
)

func (a *app) configDir() string {
	return platform.ConfigDir(runtime.GOOS, a.getenv, a.store.Home)
}

func (a *app) configFile() string { return filepath.Join(a.configDir(), "config.toml") }

func newSetupCmd(a *app) *cobra.Command {
	var lang string
	cmd := &cobra.Command{
		Use: "setup [--lang en|es]", Short: msg.T("setup.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error {
			choice := lang
			if choice == "" {
				var err error
				if choice, err = ui.Select(a.stdin, a.stdout, "Language / Idioma", string(msg.Lang()),
					[]string{string(i18n.En), "English", string(i18n.Es), "Español"}); err != nil {
					return err
				}
			}
			l, ok := i18n.Parse(choice)
			if !ok {
				return badArgs("setup.bad_language", choice)
			}
			path := a.configFile()
			if err := userconfig.SetLanguage(path, l); err != nil {
				return err
			}
			msg.Init(l)
			a.out.OK(msg.T("setup.saved"), l, a.tildify(path))
			a.out.Info(msg.T("setup.next"), buildinfo.Name)
			return nil
		},
	}
	cmd.Flags().StringVar(&lang, "lang", "", msg.T("setup.lang"))
	return cmd
}

// initLine matches the line that loads the shell integration.
var initLine = regexp.MustCompile(regexp.QuoteMeta(buildinfo.Name) + `"?\s+init`)

func newUninstallCmd(a *app) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "uninstall [--yes]", Short: msg.T("uninstall.short"), Args: noArgs,
		RunE: func(*cobra.Command, []string) error { return a.uninstall(yes) },
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, msg.T("uninstall.yes"))
	return cmd
}

// uninstall removes what this program installed: its shim, its settings, its
// lines in the startup files and itself. Never a profile, nor ~/.claude.
func (a *app) uninstall(yes bool) error {
	self, err := a.self()
	if err != nil {
		return err
	}
	shimDir := launch.ShimDir(a.getenv, a.store.Home)
	shim := filepath.Join(shimDir, "claude")
	if !launch.IsShim(shim) {
		shim = ""
	}
	// Only the files of ours: the folder can be one the user chose.
	var settings []string
	for _, f := range []string{a.configFile(), a.store.DefaultFile()} {
		if profile.Exists(f) {
			settings = append(settings, f)
		}
	}
	var rcs []string
	for _, name := range []string{".bashrc", ".zshrc"} {
		rc := filepath.Join(a.store.Home, name)
		if data, err := os.ReadFile(rc); err == nil && initLine.Match(data) { //nolint:gosec // startup file
			rcs = append(rcs, rc)
		}
	}
	a.say("\n  %s\n\n", msg.T("uninstall.plan"))
	for _, f := range append(append([]string{shim}, settings...), self) {
		if f != "" {
			a.say("    %s\n", msgf("uninstall.remove", a.tildify(f)))
		}
	}
	for _, rc := range rcs {
		a.say("    %s\n", msgf("uninstall.rc", a.tildify(rc), "."+buildinfo.Name+".bak"))
	}
	a.say("\n  %s\n\n", msg.T("uninstall.keeps"))
	ok, err := ui.Confirm(a.stdin, a.stdout, msg.T("uninstall.confirm"), yes)
	if err != nil {
		return err
	}
	if !ok {
		a.out.Info("%s", msg.T("delete.cancel"))
		return nil
	}
	for _, rc := range rcs {
		if err := removeInitLines(rc); err != nil {
			return err
		}
	}
	if shim != "" {
		if err := a.shimRemove(shimDir, shim); err != nil {
			return err
		}
	}
	for _, f := range settings {
		if err := os.Remove(f); err != nil {
			return err
		}
	}
	_ = os.Remove(a.configDir()) // only when empty
	if err := os.Remove(self); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return failure("uninstall.self", self, err)
	}
	a.out.OK("%s", msg.T("uninstall.done"))
	return nil
}

// removeInitLines drops the init line and the comment this program wrote above it.
func removeInitLines(rc string) error {
	data, err := os.ReadFile(rc) //nolint:gosec // startup file
	if err != nil {
		return err
	}
	backup := rc + "." + buildinfo.Name + ".bak"
	if !profile.Exists(backup) {
		if err := os.WriteFile(backup, data, 0o600); err != nil { //nolint:gosec // next to the startup file
			return err
		}
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		if initLine.MatchString(line) && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			if n := len(out); n > 0 && out[n-1] == "# "+buildinfo.Name {
				out = out[:n-1]
			}
			continue
		}
		out = append(out, line)
	}
	return profile.WriteFile(rc, strings.Join(out, "\n"))
}
