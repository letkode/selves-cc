package launch

import (
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// configDirs is the configuration folder of each Claude Code process.
func configDirs(_, base string) []string {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	var found []string
	entry := windows.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if !strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), "claude.exe") || int(entry.ProcessID) == os.Getpid() {
			continue
		}
		env, ok := environment(entry.ProcessID)
		dir := base
		if !ok {
			dir = unknownDir
		}
		for _, kv := range env {
			if k, v, _ := strings.Cut(kv, "="); strings.EqualFold(k, "CLAUDE_CONFIG_DIR") && v != "" {
				dir = v
			}
		}
		found = append(found, dir)
	}
	return found
}

// environment reads the environment block of a process through its PEB.
func environment(pid uint32) ([]string, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		return nil, false
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var info windows.PROCESS_BASIC_INFORMATION
	var size uint32
	if windows.NtQueryInformationProcess(h, windows.ProcessBasicInformation, unsafe.Pointer(&info), uint32(unsafe.Sizeof(info)), &size) != nil { //nolint:gosec // Windows API
		return nil, false
	}
	read := func(at uintptr, to unsafe.Pointer, n uintptr) bool {
		return windows.ReadProcessMemory(h, at, (*byte)(to), n, nil) == nil
	}
	var peb windows.PEB
	var params windows.RTL_USER_PROCESS_PARAMETERS
	if !read(uintptr(unsafe.Pointer(info.PebBaseAddress)), unsafe.Pointer(&peb), unsafe.Sizeof(peb)) || //nolint:gosec // Windows API
		!read(uintptr(unsafe.Pointer(peb.ProcessParameters)), unsafe.Pointer(&params), unsafe.Sizeof(params)) { //nolint:gosec // Windows API
		return nil, false
	}
	n := params.EnvironmentSize / 2
	if n == 0 || n > 1<<20 {
		return nil, false
	}
	block := make([]uint16, n)
	if !read(uintptr(params.Environment), unsafe.Pointer(&block[0]), n*2) { //nolint:gosec // Windows API
		return nil, false
	}
	return strings.Split(windows.UTF16ToString(replaceNUL(block)), "\n"), true
}

// replaceNUL turns the NUL separators into newlines, up to the double NUL.
func replaceNUL(block []uint16) []uint16 {
	for i := range block {
		if block[i] == 0 {
			if i+1 < len(block) && block[i+1] == 0 {
				return block[:i]
			}
			block[i] = '\n'
		}
	}
	return block
}
