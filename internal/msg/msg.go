// Package msg holds the user-facing texts in English and Spanish, and the active language.
//
// T returns the template of a text, not a formatted string: the fmt call around it (Sprintf, Errorf, the
// setup report) still formats it, so a text keeps its verbs in both languages.
package msg

import (
	"fmt"

	"go.letkode.cl/cli-kit/i18n"
	"go.letkode.cl/selves/internal/buildinfo"
)

// tables are filled by the messages_*.go files.
var tables = i18n.Tables{i18n.En: {}, i18n.Es: {}}

var current = i18n.En

// register adds the texts of one file. A key defined twice is a mistake and panics at start-up.
func register(l i18n.Lang, m map[string]string) {
	for k, v := range m {
		if _, dup := tables[l][k]; dup {
			panic(fmt.Sprintf("msg: duplicate key %q", k))
		}
		tables[l][k] = v
	}
}

// Init sets the language of every text. Without it (for example in tests) the language is English.
func Init(l i18n.Lang) { current = l }

// Lang is the active language.
func Lang() i18n.Lang { return current }

// T returns the template of a key in the active language. A text missing in that language is the English one,
// and a key missing in both is the key itself.
func T(key string) string { return i18n.New(tables).For(current).T(key) }

// Resolve picks the language: the <NAME>_LANG variable, then the language saved in the [ui] section of
// config.toml, then the system language, then English.
func Resolve(getenv func(string) string, saved string) i18n.Lang {
	return i18n.Resolve(getenv(buildinfo.EnvPrefix()+"LANG"), saved, i18n.SystemLang(getenv))
}
