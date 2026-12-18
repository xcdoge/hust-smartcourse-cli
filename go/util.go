package main

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

// stripANSI 去掉终端颜色控制序列。写日志文件前必须调用，
// 否则进度条等带颜色的文案会把 ESC 字节一起写进日志，看着像一堆方框。
func stripANSI(s string) string { return ansiEscapeRe.ReplaceAllString(s, "") }

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func encodeForm(m map[string]string) url.Values {
	v := url.Values{}
	for k, val := range m {
		v.Set(k, val)
	}
	return v
}

func urlQueryEscape(s string) string { return url.QueryEscape(s) }

func logf(format string, args ...any) { logWith("", format, args...) }

// 带颜色的变体：颜色只作用于终端，写进日志文件时保持纯文本
func logOK(format string, args ...any)   { logWith(ansiGreen, format, args...) }
func logWarn(format string, args ...any) { logWith(ansiYellow, format, args...) }
func logErr(format string, args ...any)  { logWith(ansiRed, format, args...) }
func logDim(format string, args ...any)  { logWith(ansiDim, format, args...) }

// stamp 统一的时间前缀 [HH:MM:SS]（绿色）
func stamp() string {
	return green("[" + time.Now().Format("15:04:05") + "]")
}

// outf / outln 面向用户的运行时输出：时间戳 + 正文，走 stdout
func outf(format string, args ...any) {
	closeProgressLine()
	fmt.Fprintln(os.Stdout, stamp()+" "+fmt.Sprintf(format, args...))
}

func outln(s string) {
	closeProgressLine()
	fmt.Fprintln(os.Stdout, stamp()+" "+s)
}

var (
	progressLineMu   sync.Mutex
	progressLineOpen bool
)

// closeProgressLine 结束尚未换行的进度条，避免后续输出与它粘在同一行。
// 保留最后一条进度并换行：后续输出不能把用户刚看到的进度条擦掉。
func closeProgressLine() {
	progressLineMu.Lock()
	if progressLineOpen {
		fmt.Fprint(os.Stderr, "\n")
		progressLineOpen = false
	}
	progressLineMu.Unlock()
}

// progressLog 在终端里用回车覆盖同一行显示进度，last 为真时换行结束。
// 非终端（未启用颜色）时退回逐行输出，管道或重定向仍能看到完整进度记录。
func progressLog(last bool, format string, args ...any) {
	if !useColor {
		logf(format, args...)
		return
	}
	ts := time.Now().Format("15:04:05")
	msg := fmt.Sprintf(format, args...)
	progressLineMu.Lock()
	fmt.Fprint(os.Stderr, "\r"+stamp()+" "+msg+"\x1b[K")
	if last {
		fmt.Fprint(os.Stderr, "\n")
		progressLineOpen = false
	} else {
		progressLineOpen = true
	}
	progressLineMu.Unlock()
	appendLogLine(ts, msg)
}

// gcliLogMaxBytes 是 gcli.log 的轮转阈值；超过后改名为 gcli.log.1，只保留一份旧日志。
const gcliLogMaxBytes = 2 << 20

var logFileMu sync.Mutex

func appendLogLine(ts, msg string) {
	logFileMu.Lock()
	defer logFileMu.Unlock()
	path := statePath("gcli.log")
	if fi, err := os.Stat(path); err == nil && fi.Size() >= gcliLogMaxBytes {
		_ = os.Remove(path + ".1")
		_ = os.Rename(path, path+".1")
	}
	if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		_, _ = f.WriteString("[" + ts + "] " + stripANSI(msg) + "\n")
		_ = f.Close()
	}
}

func logWith(code, format string, args ...any) {
	ts := time.Now().Format("15:04:05")
	msg := fmt.Sprintf(format, args...)
	line := stamp() + " " + msg
	if code != "" && useColor {
		line = stamp() + " " + paint(code, msg)
	}
	progressLineMu.Lock()
	if progressLineOpen {
		fmt.Fprint(os.Stderr, "\n")
		progressLineOpen = false
	}
	fmt.Fprintln(os.Stderr, line)
	progressLineMu.Unlock()
	appendLogLine(ts, msg)
}

// failLines 生成失败明细的展示行：超过 max 条时末尾追加一行折叠提示
func failLines(items []string, max int) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, max+1)
	for i, s := range items {
		if i >= max {
			out = append(out, fmt.Sprintf("其余 %d 个略", len(items)-max))
			break
		}
		out = append(out, s)
	}
	return out
}

// logFailList 打印失败明细；条目过多时折叠，避免刷屏
func logFailList(title string, items []string, max int) {
	lines := failLines(items, max)
	if len(lines) == 0 {
		return
	}
	logDim("%s（%d 个）：", title, len(items))
	for _, s := range lines {
		logDim("%s", s)
	}
}

func sleepSec(sec float64) {
	if sec <= 0 {
		return
	}
	time.Sleep(time.Duration(sec * float64(time.Second)))
}

func nowNano() int64 { return time.Now().UnixNano() }

func atoiOr(s string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
		return n
	}
	return def
}

func atofOr(s string, def float64) float64 {
	if v, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
		return v
	}
	return def
}
