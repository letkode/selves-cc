package platform

import (
	"path/filepath"
	"testing"

	"go.letkode.cl/selves/internal/buildinfo"
)

func TestConfigDir(t *testing.T) {
	override := buildinfo.EnvPrefix() + "CONFIG_DIR"
	for name, tt := range map[string]struct {
		goos string
		vars map[string]string
		want string
	}{
		"override":   {"linux", map[string]string{override: "/o", "XDG_CONFIG_HOME": "/x"}, "/o"},
		"xdg":        {"linux", map[string]string{"XDG_CONFIG_HOME": "/x"}, filepath.Join("/x", buildinfo.Name)},
		"linux":      {"linux", nil, filepath.Join("/h", ".config", buildinfo.Name)},
		"macos":      {"darwin", nil, filepath.Join("/h", "Library", "Application Support", buildinfo.Name)},
		"macos, xdg": {"darwin", map[string]string{"XDG_CONFIG_HOME": "/x"}, filepath.Join("/x", buildinfo.Name)},
		"windows":    {"windows", map[string]string{"APPDATA": "/a"}, filepath.Join("/a", buildinfo.Name)},
	} {
		if got := ConfigDir(tt.goos, func(k string) string { return tt.vars[k] }, "/h"); got != tt.want {
			t.Errorf("%s: got %q, want %q", name, got, tt.want)
		}
	}
}
