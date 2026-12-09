//go:build windows

package main

import (
	"os"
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

func stdoutHandle() uintptr {
	h, _, _ := procGetStdHandle.Call(stdOutputHandle)
	if h == 0 || h == ^uintptr(0) {
		return 0
	}
	return h
}

// isTerminal 能取到控制台模式就说明挂着控制台（ConPTY 也算）
func isTerminal() bool {
	h := stdoutHandle()
	if h == 0 {
		return false
	}
	var mode uint32
	r, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode)))
	return r != 0
}

// describeStdout 调试用：stdout 是不是字符设备
func describeStdout() string {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return "stat-error"
	}
	if fi.Mode()&os.ModeCharDevice != 0 {
		return "chardev"
	}
	return "pipe/file"
}

// enableVT 打开 ANSI 转义支持，成功返回 true
func enableVT() bool {
	h := stdoutHandle()
	if h == 0 {
		return false
	}
	var mode uint32
	r, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode)))
	if r == 0 {
		return false
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true
	}
	r, _, _ = procSetConsoleMode.Call(h, uintptr(mode|enableVirtualTerminalProcessing))
	return r != 0
}
