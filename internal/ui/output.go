package ui

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/huh"
	"go.letkode.cl/selves/internal/msg"
	"golang.org/x/term"
)

// Printer writes the marked lines both editions use. Results go to Out,
// warnings to Err.
type Printer struct {
	Out, Err io.Writer
	NoColor  bool
}

// Paint wraps s in an ANSI code when w is a terminal that wants color.
func (p Printer) Paint(w io.Writer, code, s string) string {
	if p.NoColor || !isTerminal(w) {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func (p Printer) line(w io.Writer, color, mark, format string, args ...any) {
	_, _ = fmt.Fprintf(w, "  %s  %s\n", p.Paint(w, color, mark), fmt.Sprintf(format, args...))
}

// OK reports something done.
func (p Printer) OK(format string, args ...any) { p.line(p.Out, "32", "✔", format, args...) }

// Info adds a note.
func (p Printer) Info(format string, args ...any) { p.line(p.Out, "36", "▶", format, args...) }

// Note is Info on the error stream, for messages before starting claude.
func (p Printer) Note(format string, args ...any) { p.line(p.Err, "36", "▶", format, args...) }

// Warn reports something to look at.
func (p Printer) Warn(format string, args ...any) { p.line(p.Err, "33", "!", format, args...) }

func isTerminal(v any) bool {
	f, ok := v.(*os.File)
	return ok && term.IsTerminal(int(f.Fd())) //nolint:gosec // file descriptors fit in an int
}

// Confirm asks a yes/no question. yes skips it; without a terminal it is a
// usage error that names --yes.
func Confirm(in io.Reader, out io.Writer, title string, yes bool) (bool, error) {
	if yes {
		return true, nil
	}
	if !isTerminal(in) {
		return false, UsageError("", "%s", msg.T("ui.confirmation_needed"))
	}
	answer := false
	field := huh.NewConfirm().Title(title).Affirmative(msg.T("ui.yes")).Negative("No").Value(&answer)
	err := huh.NewForm(huh.NewGroup(field)).WithInput(in).WithOutput(out).WithShowHelp(false).Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return false, nil
	}
	return answer, err
}

// Select asks for one of the options, given as value and label pairs. Without a
// terminal it is a usage error.
func Select(in io.Reader, out io.Writer, title, current string, pairs []string) (string, error) {
	if !isTerminal(in) {
		return "", UsageError(msg.T("ui.select_hint"), "%s", msg.T("ui.no_terminal"))
	}
	choice := current
	var options []huh.Option[string]
	for i := 0; i+1 < len(pairs); i += 2 {
		options = append(options, huh.NewOption(pairs[i+1], pairs[i]))
	}
	err := huh.NewForm(huh.NewGroup(huh.NewSelect[string]().Title(title).Options(options...).Value(&choice))).
		WithInput(in).WithOutput(out).Run()
	return choice, err
}
