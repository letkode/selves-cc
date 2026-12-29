package launch

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"strings"
)

// parseProcargs reads the answer of the macOS sysctl kern.procargs2: argc, the
// executable, NUL padding, argc arguments and the environment. It returns the
// configuration folder of a claude process.
func parseProcargs(raw []byte, base string) (string, bool) {
	if len(raw) < 4 {
		return "", false
	}
	argc := int(binary.LittleEndian.Uint32(raw))
	exe, rest, ok := bytes.Cut(raw[4:], []byte{0})
	if !ok {
		return "", false
	}
	fields := strings.Split(string(bytes.TrimLeft(rest, "\x00")), "\x00")
	if argc < 0 || argc > len(fields) {
		return "", false
	}
	if filepath.Base(string(exe)) != "claude" && (argc == 0 || filepath.Base(fields[0]) != "claude") {
		return "", false
	}
	env := 0
	for _, kv := range fields[argc:] {
		if kv == "" {
			break
		}
		env++
		if v, ok := strings.CutPrefix(kv, "CLAUDE_CONFIG_DIR="); ok && v != "" {
			return v, true
		}
	}
	if env == 0 {
		return unknownDir, true // the system hid the environment
	}
	return base, true
}
