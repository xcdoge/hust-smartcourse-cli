//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	k32                = syscall.NewLazyDLL("kernel32.dll")
	procGetStdHandle   = k32.NewProc("GetStdHandle")
	procGetConsoleMode = k32.NewProc("GetConsoleMode")
	procSetConsoleMode = k32.NewProc("SetConsoleMode")
)

const (
	stdOutputHandle                 = ^uintptr(10) // -11
	enableVirtualTerminalProcessing = 0x0004
)

// enableVT 打开控制台的 ANSI 转义支持。
// Windows 10 以前不支持，失败就算了，退化成无色输出。
func enableVT() {
	h, _, _ := procGetStdHandle.Call(stdOutputHandle)
	if h == 0 || h == ^uintptr(0) {
		return
	}
	var mode uint32
	r, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode)))
	if r == 0 {
		return
	}
	_, _, _ = procSetConsoleMode.Call(h, uintptr(mode|enableVirtualTerminalProcessing))
}
