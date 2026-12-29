package repair

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// jsonFiles calls fn with every *.json file under root that mentions one of
// olds as a folder ("old/…" or a value ending in it).
func jsonFiles(root string, olds []string, fn func(path string, data []byte) error) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || !strings.HasSuffix(path, ".json") {
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // found by walking a profile folder
		if err != nil {
			return err
		}
		for _, old := range olds {
			if bytes.Contains(data, []byte(old+"/")) || bytes.Contains(data, []byte(old+`"`)) {
				return fn(path, data)
			}
		}
		return nil
	})
}

// Mentions is the first JSON file under root that points into one of olds, or "".
func Mentions(root string, olds []string) string {
	found := ""
	_ = jsonFiles(root, olds, func(path string, _ []byte) error {
		found = path
		return fs.SkipAll
	})
	return found
}

// Rewrite replaces, literally, the folders in olds with dst in the JSON files
// under root, and returns how many changed.
func Rewrite(root string, olds []string, dst string) (int, error) {
	n := 0
	err := jsonFiles(root, olds, func(path string, data []byte) error {
		s := string(data)
		for _, old := range olds {
			s = strings.ReplaceAll(s, old+"/", dst+"/")
			s = strings.ReplaceAll(s, old+`"`, dst+`"`)
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		n++
		// The file exists, so WriteFile keeps its mode.
		return os.WriteFile(path, []byte(s), info.Mode().Perm()) //nolint:gosec // same file that was read
	})
	return n, err
}
