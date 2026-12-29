package repair

import (
	"slices"
	"testing"
)

func TestFormsOfAWindowsPath(t *testing.T) {
	want := []string{`C:\a/`, `C:\a"`, `C:\\a\\`, `C:\\a"`}
	if got := forms(`C:\a`, '\\'); !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}
