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
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("HSC_COLOR")))
	noColorEnv := os.Getenv("NO_COLOR")
	reason := ""

	switch mode {
	case "always", "1", "true", "yes":
		useColor = true
		reason = "HSC_COLOR"
	case "never", "0", "false", "no":
		useColor = false
		reason = "HSC_COLOR"
	default:
		if noColorEnv != "" {
			// 很多环境（CI、部分终端、agent 沙箱）会统一设置 NO_COLOR
			useColor = false
			reason = "NO_COLOR"
		} else {
			tty := isTerminal()
			vt := false
			if tty {
				vt = enableVT()
			}
			useColor = tty && vt
			reason = fmt.Sprintf("tty=%v vt=%v", tty, vt)
		}
	}

	if os.Getenv("HSC_DEBUG_COLOR") != "" {
		fmt.Fprintf(os.Stderr, "[hsc] color=%v reason=%s NO_COLOR=%q stdout=%s\n",
			useColor, reason, noColorEnv, describeStdout())
	}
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
