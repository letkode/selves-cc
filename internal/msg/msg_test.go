package msg

import (
	"testing"

	"go.letkode.cl/cli-kit/i18n"
)

// withTables runs a test with its own tables, and puts the real ones back.
func withTables(t *testing.T, en, es map[string]string) {
	t.Helper()
	oldEn, oldEs, oldLang := tables[i18n.En], tables[i18n.Es], current
	tables[i18n.En], tables[i18n.Es] = en, es
	t.Cleanup(func() { tables[i18n.En], tables[i18n.Es], current = oldEn, oldEs, oldLang })
}

func TestTReturnsTheTemplateOfTheActiveLanguage(t *testing.T) {
	withTables(t, map[string]string{"k": "hello %s", "only": "only english"}, map[string]string{"k": "hola %s"})
	Init(i18n.Es)
	if got := T("k"); got != "hola %s" {
		t.Errorf("es: %q", got)
	}
	Init(i18n.En)
	if got := T("k"); got != "hello %s" {
		t.Errorf("en: %q", got)
	}
	Init(i18n.Es)
	if got := T("only"); got != "only english" { // a missing translation falls back to English
		t.Errorf("fallback: %q", got)
	}
	if got := T("nowhere"); got != "nowhere" { // and a missing key is the key
		t.Errorf("missing: %q", got)
	}
}

func TestResolveOrder(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	for name, tt := range map[string]struct {
		vars  map[string]string
		saved string
		want  i18n.Lang
	}{
		"the variable wins":       {map[string]string{"SELVES_LANG": "en", "LANG": "es_CL.UTF-8"}, "es", i18n.En},
		"then the saved one":      {map[string]string{"LANG": "en_US.UTF-8"}, "es", i18n.Es},
		"then the system":         {map[string]string{"LANG": "es_CL.UTF-8"}, "", i18n.Es},
		"then English":            {map[string]string{}, "", i18n.En},
		"an unsupported variable": {map[string]string{"SELVES_LANG": "fr"}, "es", i18n.Es},
	} {
		if got := Resolve(env(tt.vars), tt.saved); got != tt.want {
			t.Errorf("%s: got %s, want %s", name, got, tt.want)
		}
	}
}

func TestTablesHaveTheSameKeysAndVerbs(t *testing.T) {
	if diff := i18n.Parity(tables); len(diff) > 0 {
		t.Errorf("the languages differ:\n%v", diff)
	}
}

func TestRegisterRefusesADuplicateKey(t *testing.T) {
	withTables(t, map[string]string{"k": "x"}, map[string]string{"k": "x"})
	defer func() {
		if recover() == nil {
			t.Error("a duplicate key did not panic")
		}
	}()
	register(i18n.En, map[string]string{"k": "again"})
}
