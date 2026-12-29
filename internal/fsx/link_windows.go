package fsx

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

// Link makes dst lead to src: a junction for folders, a symlink for files. A
// file symlink needs Developer Mode or an administrator; without it, it fails.
func Link(src, dst string) error {
	if info, err := os.Stat(src); err != nil || !info.IsDir() {
		return os.Symlink(src, dst)
	}
	src, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dst, 0o700); err != nil {
		return err
	}
	if err := setJunction(dst, src); err != nil {
		_ = os.Remove(dst)
		return &os.LinkError{Op: "junction", Old: src, New: dst, Err: err}
	}
	return nil
}

// setJunction turns the empty folder dir into a mount point to target.
func setJunction(dir, target string) error {
	name, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(h) }()

	substitute := utf16.Encode([]rune(`\??\` + target))
	shown := utf16.Encode([]rune(target))
	// REPARSE_DATA_BUFFER of a mount point: header, four lengths, both names.
	paths := append(append(append(append([]uint16{}, substitute...), 0), shown...), 0)
	buf := make([]byte, 16+2*len(paths))
	le := binary.LittleEndian
	le.PutUint32(buf[0:], windows.IO_REPARSE_TAG_MOUNT_POINT)
	le.PutUint16(buf[4:], uint16(len(buf)-8))           //nolint:gosec // a path
	le.PutUint16(buf[10:], uint16(2*len(substitute)))   //nolint:gosec // a path
	le.PutUint16(buf[12:], uint16(2*len(substitute)+2)) //nolint:gosec // a path
	le.PutUint16(buf[14:], uint16(2*len(shown)))        //nolint:gosec // a path
	for i, u := range paths {
		le.PutUint16(buf[16+2*i:], u)
	}
	var n uint32
	return windows.DeviceIoControl(h, windows.FSCTL_SET_REPARSE_POINT, &buf[0], uint32(len(buf)), nil, 0, &n, nil) //nolint:gosec // a path
}
