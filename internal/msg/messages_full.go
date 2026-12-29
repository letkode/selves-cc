package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"json.flag":            "print JSON",
		"delete.keychain":      "Also remove its login from the keychain?",
		"delete.keychain_kept": "The keychain item %q was kept.",
		"doctor.WIN_USER_ENV":  "CLAUDE_CONFIG_DIR=%s is saved in Windows; remove it from Environment Variables.",
		"doctor.COPY_DRIFT":    "%s: %s is a copy that differs from base — run: %s relink",
	})
	register(i18n.Es, map[string]string{
		"json.flag":            "imprimir JSON",
		"delete.keychain":      "¿Borrar también su sesión del llavero?",
		"delete.keychain_kept": "Se conservó el elemento %q del llavero.",
		"doctor.WIN_USER_ENV":  "CLAUDE_CONFIG_DIR=%s está guardada en Windows; quítala en Variables de entorno.",
		"doctor.COPY_DRIFT":    "%s: %s es una copia distinta de base — ejecuta: %s relink",
	})
}
