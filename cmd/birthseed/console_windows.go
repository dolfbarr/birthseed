//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	utf8CodePage                    = 65001
	enableVirtualTerminalProcessing = 0x0004
)

func prepareConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	_, _, _ = kernel32.NewProc("SetConsoleOutputCP").Call(uintptr(utf8CodePage))
	_, _, _ = kernel32.NewProc("SetConsoleCP").Call(uintptr(utf8CodePage))

	hOut := syscall.Handle(os.Stdout.Fd())
	var mode uint32
	r1, _, _ := kernel32.NewProc("GetConsoleMode").Call(uintptr(hOut), uintptr(unsafe.Pointer(&mode)))
	if r1 != 0 {
		_, _, _ = kernel32.NewProc("SetConsoleMode").Call(uintptr(hOut), uintptr(mode|enableVirtualTerminalProcessing))
	}
}
