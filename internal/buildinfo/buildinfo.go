// Package buildinfo holds the command name and the build metadata injected
// at link time. It is the only place, besides go.mod, cmd/, the release
// config and the workflows, where the command name is written literally.
package buildinfo

import kit "go.letkode.cl/cli-kit/buildinfo"

// Name is the command name. Every user-visible text, path, marker and
// environment variable prefix derives from it.
const Name = "selves"

// Repo is the GitHub repository releases are published in.
const Repo = "letkode/" + Name + "-cc"

// Version and Commit are set with -ldflags "-X" at build time.
var (
	Version = "dev"
	Commit  = "none"
)

// EnvPrefix is the prefix of the environment variables read by the command.
func EnvPrefix() string {
	return kit.EnvPrefix(Name)
}
