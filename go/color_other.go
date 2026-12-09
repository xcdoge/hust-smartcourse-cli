//go:build !windows

package main

// 非 Windows 终端默认支持 ANSI
func enableVT() {}
