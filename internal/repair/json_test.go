package repair

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestJSONRestoresTheNewestValidBackup(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string, age time.Duration) {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		when := time.Now().Add(-age)
		if err := os.Chtimes(p, when, when); err != nil {
			t.Fatal(err)
		}
	}
	write("backups/.claude.json.backup.1", `{"old":1}`, time.Hour)
	write("backups/.claude.json.backup.2", `{"good":2}`, time.Minute)
	write("backups/.claude.json.backup.3", `{"broken":`, 0)
	write(".claude.json", `{"broken":`, 0)

	r, err := JSON(dir, time.Now())
	if err != nil || r.Restored != ".claude.json.backup.2" || r.Corrupt == "" {
		t.Fatalf("%+v, %v", r, err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, ".claude.json")); string(data) != `{"good":2}` {
		t.Errorf("content: %s", data)
	}
	if r, err := JSON(dir, time.Now()); err != nil || r.Corrupt != "" {
		t.Errorf("valid file: %+v, %v", r, err)
	}
}
