package buildinfo

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoHardcodedName fails when the command name is written literally
// outside the few files allowed to hold it.
func TestNoHardcodedName(t *testing.T) {
	root := repoRoot(t)
	module := modulePath(t, root)
	allowedFiles := map[string]bool{
		"go.mod":           true,
		"LICENSE":          true,
		".goreleaser.yaml": true,
	}
	allowedDirs := []string{
		"internal/buildinfo/",
		"cmd/" + Name + "/",
		".github/workflows/",
	}
	skipDirs := map[string]bool{".git": true, ".idea": true, "bin": true, "dist": true, ".superpowers": true, "tests": true}

	var offenders []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		// Documentation talks about the command by name.
		if strings.HasSuffix(rel, ".md") || allowedFiles[rel] {
			return nil
		}
		for _, dir := range allowedDirs {
			if strings.HasPrefix(rel, dir) {
				return nil
			}
		}
		data, err := os.ReadFile(path) //nolint:gosec // paths come from walking the repository
		if err != nil {
			return err
		}
		if bytes.IndexByte(data, 0) >= 0 {
			return nil // binary file
		}
		// Import paths necessarily contain the module path, which lives in go.mod.
		data = bytes.ReplaceAll(data, module, nil)
		if bytes.Contains(data, []byte(Name)) {
			offenders = append(offenders, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(offenders) > 0 {
		t.Fatalf("the literal %q appears outside the allowed files; use buildinfo.Name instead:\n  %s",
			Name, strings.Join(offenders, "\n  "))
	}
}

// modulePath reads the module path from go.mod.
func modulePath(t *testing.T, root string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "go.mod")) //nolint:gosec // fixed file in the repository
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if mod, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return []byte(strings.TrimSpace(mod))
		}
	}
	t.Fatal("module line not found in go.mod")
	return nil
}

// repoRoot walks up from the test's directory to the folder holding go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
