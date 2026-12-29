package doctor

import "golang.org/x/sys/windows/registry"

// systemEnvironment looks for a CLAUDE_CONFIG_DIR saved in Windows, which
// every new program inherits.
func (r *report) systemEnvironment() {
	for _, at := range []struct {
		root registry.Key
		path string
	}{
		{registry.CURRENT_USER, `Environment`},
		{registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`},
	} {
		key, err := registry.OpenKey(at.root, at.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := key.GetStringValue("CLAUDE_CONFIG_DIR")
		_ = key.Close()
		if err == nil && v != "" {
			r.warn("WIN_USER_ENV", v)
		}
	}
}
