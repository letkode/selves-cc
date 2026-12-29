package cli

import (
	"bytes"
	"strings"
	"testing"

	"go.letkode.cl/selves/internal/buildinfo"
)

func TestRun(t *testing.T) {
	version := buildinfo.Name + " " + buildinfo.Version + "\n"
	for name, tt := range map[string]struct {
		lang   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		"version":               {"en", []string{"version"}, 0, version, ""},
		"--version":             {"en", []string{"--version"}, 0, version, ""},
		"-v":                    {"en", []string{"-v"}, 0, version, ""},
		"help in English":       {"en", []string{"--help"}, 0, "Usage:", ""},
		"help in Spanish":       {"es", []string{"--help"}, 0, "Uso:", ""},
		"unknown command":       {"en", []string{"nope"}, 2, "", `unknown command or profile "nope"`},
		"unknown, in Spanish":   {"es", []string{"nope"}, 2, "", "comando o perfil desconocido"},
		"unknown option":        {"en", []string{"--nope"}, 2, "", "invalid option"},
		"argument to a command": {"en", []string{"version", "x"}, 2, "", "takes no arguments"},
		"help of unknown":       {"en", []string{"help", "nope"}, 2, "", "unknown command"},
		"status without args":   {"en", nil, 0, "Here:", ""},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			t.Setenv("HOME", t.TempDir())
			t.Setenv("USERPROFILE", t.TempDir())
			env := map[string]string{buildinfo.EnvPrefix() + "LANG": tt.lang, buildinfo.EnvPrefix() + "CONFIG_DIR": t.TempDir()}
			a := &app{stdout: &out, stderr: &errOut, getenv: func(k string) string { return env[k] }}
			if code := a.run(tt.args); code != tt.code {
				t.Errorf("code %d, want %d (%s)", code, tt.code, errOut.String())
			}
			if !strings.Contains(out.String(), tt.stdout) {
				t.Errorf("stdout: %q", out.String())
			}
			if !strings.Contains(errOut.String(), tt.stderr) {
				t.Errorf("stderr: %q", errOut.String())
			}
		})
	}
}
