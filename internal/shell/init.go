// Package shell writes the code a startup file evaluates (SPEC 8.12).
package shell

import (
	"fmt"
	"strings"

	"go.letkode.cl/selves/internal/buildinfo"
	"go.letkode.cl/selves/internal/launch"
)

// Options of Init.
type Options struct {
	Shell    string // bash, zsh, fish or powershell
	Self     string // absolute path of this program, so PATH order never matters
	ShimDir  string // "" when the shim is not installed
	Wrapper  bool   // define "claude"
	Profiles []string
}

// Init is the shell code.
func Init(o Options) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s shell integration (%s)\n", buildinfo.Name, buildinfo.Version, o.Shell)
	quote, define := launch.Quote, posix
	switch o.Shell {
	case "fish":
		quote, define = fishQuote, fish
	case "powershell":
		quote, define = psQuote, powershell
	}
	if o.ShimDir != "" {
		d := quote(o.ShimDir)
		switch o.Shell {
		case "fish":
			fmt.Fprintf(&b, "contains -- %s $PATH; or set -gx PATH %s $PATH\n", d, d)
		case "powershell": // the shim is not available on Windows
		default:
			fmt.Fprintf(&b, "case \":$PATH:\" in *:%s:*) ;; *) export PATH=%s:\"$PATH\" ;; esac\n", d, d)
		}
	}
	self := quote(o.Self)
	if o.Wrapper {
		define(&b, "claude", self+" auto")
	}
	for _, p := range o.Profiles {
		define(&b, "claude-"+p, self+" run "+p)
	}
	return b.String()
}

// Each of these defines a function that passes its arguments after "--". An
// alias of the same name would win, so it is removed.
func posix(b *strings.Builder, name, command string) {
	fmt.Fprintf(b, "unalias %s 2>/dev/null\n%s() { %s -- \"$@\"; }\n", name, name, command)
}

func fish(b *strings.Builder, name, command string) {
	// In fish an alias is a function, so defining it replaces it.
	fmt.Fprintf(b, "function %s\n    %s -- $argv\nend\n", name, command)
}

func powershell(b *strings.Builder, name, command string) {
	// "&" runs a quoted path; "--" is quoted or PowerShell swallows it.
	fmt.Fprintf(b, "Remove-Item Alias:%s -ErrorAction SilentlyContinue\nfunction %s { & %s '--' @args }\n", name, name, command)
}

func fishQuote(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, "'", `\'`).Replace(s) + "'"
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
