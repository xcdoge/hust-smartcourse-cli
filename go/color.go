package main

import (
	"fmt"
	"os"
	"strings"
)

// 终端着色。默认只在真终端启用，可用环境变量覆盖：
//
//	NO_COLOR=1        关闭（通用约定）
//	HSC_COLOR=always  强制开启
//	HSC_COLOR=never   强制关闭
var useColor bool

func initColor() {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("HSC_COLOR"))) {
	case "always", "1", "true", "yes":
		useColor = true
		return
	case "never", "0", "false", "no":
		useColor = false
		return
	}
	if os.Getenv("NO_COLOR") != "" {
		useColor = false
		return
	}
	// 不能用 Stat 判 ModeCharDevice：ConPTY / Windows Terminal 下 stdout
	// 可能不是字符设备，但控制台照样吃 ANSI。交给平台判断。
	if !isTerminal() {
		return
	}
	// 老 conhost 需要显式打开 VT；打不开就别输出转义序列，免得变成乱码
	useColor = enableVT()
}

const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiDim    = "\x1b[2m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiCyan   = "\x1b[36m"
)

func paint(code, s string) string {
	if !useColor || s == "" {
		return s
	}
	return code + s + ansiReset
}

func red(s string) string    { return paint(ansiRed, s) }
func green(s string) string  { return paint(ansiGreen, s) }
func yellow(s string) string { return paint(ansiYellow, s) }
func cyan(s string) string   { return paint(ansiCyan, s) }
func bold(s string) string   { return paint(ansiBold, s) }
func dim(s string) string    { return paint(ansiDim, s) }

// printErr 统一错误输出：红色前缀
func printErr(err error) {
	fmt.Fprintf(os.Stderr, "%s %v\n", red("hsc:"), err)
}
