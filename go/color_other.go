//go:build !windows

package main

import "os"

// isTerminal 非 Windows 用字符设备判断
func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// 非 Windows 终端默认支持 ANSI
func enableVT() bool { return true }

func describeStdout() string { return "n/a" }
