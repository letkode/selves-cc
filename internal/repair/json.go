// Package repair restores a corrupt .claude.json from Claude Code's own
// backups (SPEC 7).
package repair

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Result says what JSON did.
type Result struct {
	Corrupt  string // where the broken file was kept, "" when there was nothing to do
	Restored string // the name of the backup used, "" when none was valid
}

func valid(path string) (bool, error) {
	data, err := os.ReadFile(path) //nolint:gosec // inside a profile folder
	if err != nil {
		return false, err
	}
	return json.Valid(data), nil
}

// JSON keeps a corrupt <dir>/.claude.json aside and restores the newest valid
// backup.
func JSON(dir string, now time.Time) (Result, error) {
	var r Result
	file := filepath.Join(dir, ".claude.json")
	ok, err := valid(file)
	if errors.Is(err, fs.ErrNotExist) || ok {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	r.Corrupt = file + ".corrupt-" + now.Format("20060102-150405")
	if err := os.Rename(file, r.Corrupt); err != nil {
		return Result{}, err
	}
	backups := filepath.Join(dir, "backups")
	entries, err := os.ReadDir(backups)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return r, err
	}
	var best string
	var bestTime time.Time
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || !strings.Contains(e.Name(), "claude.json") {
			continue
		}
		if ok, _ := valid(filepath.Join(backups, e.Name())); ok && (best == "" || info.ModTime().After(bestTime)) {
			best, bestTime = e.Name(), info.ModTime()
		}
	}
	if best == "" {
		return r, nil
	}
	data, err := os.ReadFile(filepath.Join(backups, best)) //nolint:gosec // listed above
	if err != nil {
		return r, err
	}
	if err := os.WriteFile(file, data, 0o600); err != nil { //nolint:gosec // a fixed name in the profile folder
		return r, err
	}
	r.Restored = best
	return r, os.Chtimes(file, bestTime, bestTime)
}
