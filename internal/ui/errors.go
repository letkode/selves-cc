// Package ui handles what the user sees and types: user-facing errors and
// exit codes.
package ui

import (
	"errors"
	"fmt"
	"io"

	"go.letkode.cl/selves/internal/msg"
)

// Exit codes returned by the command (SPEC 8).
const (
	ExitOK       = 0
	ExitError    = 1
	ExitUsage    = 2
	ExitWarnings = 3 // doctor found warnings
)

// UserError is an error meant to be shown to the user: a translated message,
// an optional hint and the exit code it maps to (ExitError when zero).
type UserError struct {
	Msg  string
	Hint string
	Code int
}

func (e *UserError) Error() string { return e.Msg }

// SilentExit ends the process with Code without printing anything.
type SilentExit struct{ Code int }

func (e *SilentExit) Error() string { return fmt.Sprintf("exit status %d", e.Code) }

// UsageError builds a UserError for wrong options or arguments.
func UsageError(hint, format string, args ...any) *UserError {
	return &UserError{Msg: fmt.Sprintf(format, args...), Hint: hint, Code: ExitUsage}
}

// ExitCode maps an error to the process exit code.
func ExitCode(err error) int {
	var se *SilentExit
	var ue *UserError
	switch {
	case err == nil:
		return ExitOK
	case errors.As(err, &se):
		return se.Code
	case errors.As(err, &ue) && ue.Code != 0:
		return ue.Code
	}
	return ExitError
}

// PrintError writes err for the user: the message and, when there is one, the hint.
func PrintError(w io.Writer, err error) {
	var se *SilentExit
	if err == nil || errors.As(err, &se) {
		return
	}
	var ue *UserError
	if !errors.As(err, &ue) {
		_, _ = fmt.Fprintf(w, msg.T("ui.error_label"), err)
		return
	}
	_, _ = fmt.Fprintf(w, msg.T("ui.error_label"), ue.Msg)
	if ue.Hint != "" {
		_, _ = fmt.Fprintf(w, msg.T("ui.hint_label"), ue.Hint)
	}
}
