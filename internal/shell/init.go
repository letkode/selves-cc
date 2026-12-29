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
	Shell    string // bash or zsh
	Self     string // absolute path of this program, so PATH order never matters
	ShimDir  string // "" when the shim is not installed
	Wrapper  bool   // define "claude"
	Profiles []string
}

// Init is the shell code.
func Init(o Options) string {
	var b strings.Builder
	q := launch.Quote(o.Self)
	fmt.Fprintf(&b, "# %s %s shell integration (%s)\n", buildinfo.Name, buildinfo.Version, o.Shell)
	if o.ShimDir != "" {
		d := launch.Quote(o.ShimDir)
		fmt.Fprintf(&b, "case \":$PATH:\" in *:%s:*) ;; *) export PATH=%s:\"$PATH\" ;; esac\n", d, d)
	}
	if o.Wrapper {
		fmt.Fprintf(&b, "unalias claude 2>/dev/null\nclaude() { %s auto -- \"$@\"; }\n", q)
	}
	for _, p := range o.Profiles {
		fmt.Fprintf(&b, "unalias claude-%s 2>/dev/null\nclaude-%s() { %s run %s -- \"$@\"; }\n", p, p, q, p)
	}
	return b.String()
}
