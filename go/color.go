package main

import (
	"fmt"
	"os"
	"strings"
)

// 终端着色：是终端就上色，管道/重定向自动关掉
var useColor bool

func initColor() {
	// 不做任何开关：是终端就上色，管道/重定向时自动退化为纯文本
	tty := isTerminal()
	if !tty {
		return
	}
	// 老 conhost 需要显式打开 VT；打不开就保持无色，避免打出转义序列
	useColor = enableVT()
}

const (
	ansiReset         = "\x1b[0m"
	ansiBold          = "\x1b[1m"
	ansiDim           = "\x1b[2m"
	ansiRed           = "\x1b[31m"
	ansiGreen         = "\x1b[32m"
	ansiYellow        = "\x1b[33m"
	ansiMagenta       = "\x1b[35m"
	ansiCyan          = "\x1b[36m"
	ansiBrightCyan    = "\x1b[96m"
	ansiBrightGreen   = "\x1b[92m"
	ansiBrightYellow  = "\x1b[93m"
	ansiBrightMagenta = "\x1b[95m"
)

func paint(code, s string) string {
	if !useColor || s == "" {
		return s
	}
	return code + s + ansiReset
}

func red(s string) string     { return paint(ansiRed, s) }
func green(s string) string   { return paint(ansiGreen, s) }
func yellow(s string) string  { return paint(ansiYellow, s) }
func cyan(s string) string    { return paint(ansiCyan, s) }
func bold(s string) string    { return paint(ansiBold, s) }
func dim(s string) string     { return paint(ansiDim, s) }
func magenta(s string) string { return paint(ansiMagenta, s) }

func brightCyan(s string) string    { return paint(ansiBrightCyan, s) }
func brightGreen(s string) string   { return paint(ansiBrightGreen, s) }
func brightYellow(s string) string  { return paint(ansiBrightYellow, s) }
func brightMagenta(s string) string { return paint(ansiBrightMagenta, s) }

// heading 段落标题：加粗 + 亮青
// 注意要拼成一个 CSI 序列（[1;96m），不能把两个序列粘起来
func heading(s string) string { return paint("[1;96m", s) }

// progressBar 仿 zhs 的进度条：[####      ] 99.5%
// 填充青色、未填暗灰、百分比白色（满 100% 转绿）
func progressBar(cur, total float64, width int) string {
	if width <= 0 {
		width = 24
	}
	if total <= 0 {
		return dim("[") + dim(strings.Repeat(" ", width)) + dim("] ") + "0.0%"
	}
	p := cur / total
	if p > 1 {
		p = 1
	}
	if p < 0 {
		p = 0
	}
	filled := int(float64(width) * p)
	pct := fmt.Sprintf("%.1f%%", p*100)
	if p >= 1 {
		pct = green(pct)
	}
	return dim("[") + cyan(strings.Repeat("#", filled)) + dim(strings.Repeat(" ", width-filled)) + dim("] ") + pct
}

// printErr 统一错误输出：红色前缀
func printErr(err error) {
	fmt.Fprintf(os.Stderr, "%s %v\n", red("hsc:"), err)
}
