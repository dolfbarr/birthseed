//go:build linux

package storage

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	fsIOCGetFlags = 0x80086601
	fsIOCSetFlags = 0x40086602
	fsNoCOWFlag   = 0x00800000 // FS_NOCOW_FL (chattr +C)
)

// applyBtrfsNoCOW best-effort sets FS_NOCOW_FL on an empty directory before SQLite files are created.
// Non-Btrfs filesystems (ext4, tmpfs) return ENOTTY/EOPNOTSUPP and are ignored cleanly.
func applyBtrfsNoCOW(dir string) {
	f, err := os.Open(dir) // #nosec G304 -- trusted local data directory
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	var flags uintptr
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fsIOCGetFlags, uintptr(unsafe.Pointer(&flags))) // #nosec G103 -- Linux FS_IOC_GETFLAGS ioctl
	if errno != 0 {
		return
	}
	flags |= fsNoCOWFlag
	_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fsIOCSetFlags, uintptr(unsafe.Pointer(&flags))) // #nosec G103 -- Linux FS_IOC_SETFLAGS ioctl
}
