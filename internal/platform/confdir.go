// Package platform knows the paths of each operating system.
package platform

import (
	"path/filepath"

	"go.letkode.cl/selves/internal/buildinfo"
)

// ConfigDir is the configuration folder (SPEC 3): <NAME>_CONFIG_DIR, else the
// usual folder of the system. goos is runtime.GOOS.
func ConfigDir(goos string, getenv func(string) string, home string) string {
	if dir := getenv(buildinfo.EnvPrefix() + "CONFIG_DIR"); dir != "" {
		return dir
	}
	if goos == "windows" {
		return filepath.Join(getenv("APPDATA"), buildinfo.Name)
	}
	xdg := getenv("XDG_CONFIG_HOME")
	switch {
	case xdg != "":
		return filepath.Join(xdg, buildinfo.Name)
	case goos == "darwin":
		return filepath.Join(home, "Library", "Application Support", buildinfo.Name)
	}
	return filepath.Join(home, ".config", buildinfo.Name)
}
