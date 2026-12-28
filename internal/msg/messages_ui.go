package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"ui.error_label": "Error: %s\n",
		"ui.hint_label":  "Hint: %s\n",
	})
	register(i18n.Es, map[string]string{
		"ui.error_label": "Error: %s\n",
		"ui.hint_label":  "Sugerencia: %s\n",
	})
}
