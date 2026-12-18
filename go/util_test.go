package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStripANSI(t *testing.T) {
	withColor(t)
	colored := progressBar(50, 100, 10)
	if !strings.Contains(colored, "\x1b[") {
		t.Fatal("开启颜色后进度条应包含 ANSI 转义")
	}
	plain := stripANSI(colored)
	if strings.Contains(plain, "\x1b") {
		t.Errorf("stripANSI 后仍有转义序列：%q", plain)
	}
	if !strings.Contains(plain, "50.0%") {
		t.Errorf("stripANSI 丢失了正文：%q", plain)
	}
}

func TestLogFileHasNoANSI(t *testing.T) {
	withColor(t)
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := os.MkdirAll(filepath.Join(stateDir, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}

	logWith("", "%s", progressBar(50, 100, 10))

	b, err := os.ReadFile(filepath.Join(stateDir, "logs", "gcli.log"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsRune(string(b), '\x1b') {
		t.Errorf("日志文件不应含 ANSI 转义：%q", b)
	}
	if !strings.Contains(string(b), "50.0%") {
		t.Errorf("日志文件缺少进度正文：%q", b)
	}
}

func TestProgressDisplaySingleLine(t *testing.T) {
	withColor(t)
	oldDir := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = oldDir })
	if err := os.MkdirAll(filepath.Join(stateDir, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}

	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	progressView.update("%s 1/2", progressBar(1, 2, 10))
	progressView.finish("%s 2/2", progressBar(2, 2, 10))
	_ = w.Close()
	os.Stderr = oldStderr
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Count(s, "\n") != 1 {
		t.Errorf("进度只应在结束时换行一次：%q", s)
	}
	if strings.Count(s, "\r") != 2 {
		t.Errorf("两次进度都应以回车开头：%q", s)
	}
	if !strings.Contains(s, "2/2") {
		t.Errorf("漏掉最终进度：%q", s)
	}
}

func TestProgressDisplayLogOverwritesOpenLine(t *testing.T) {
	withColor(t)
	oldDir := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = oldDir })
	if err := os.MkdirAll(filepath.Join(stateDir, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	progressView.clear()
	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	progressView.update("%s 1/2", progressBar(1, 2, 10))
	logWith("", "已通过 50.0%%")
	_ = w.Close()
	os.Stderr = oldStderr
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Count(s, "\n") != 1 || !strings.Contains(s, "已通过") {
		t.Errorf("普通日志应覆盖进度行并只留一行：%q", s)
	}
	if !strings.Contains(s, "\r\x1b[K") {
		t.Errorf("覆盖前应清除当前进度行：%q", s)
	}
}

func TestAppendLogLineRotatesAtLimit(t *testing.T) {
	oldDir := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = oldDir })
	if err := os.MkdirAll(filepath.Join(stateDir, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(stateDir, "logs", "gcli.log")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", gcliLogMaxBytes)), 0o600); err != nil {
		t.Fatal(err)
	}

	appendLogLine("12:00:00", "hello")

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "hello") || len(b) >= gcliLogMaxBytes {
		t.Errorf("轮转后新日志应只含新内容：len=%d", len(b))
	}
	old, err := os.ReadFile(path + ".1")
	if err != nil {
		t.Fatalf("旧日志应轮转为 gcli.log.1：%v", err)
	}
	if len(old) != gcliLogMaxBytes {
		t.Errorf("旧日志长度 = %d，期望 %d", len(old), gcliLogMaxBytes)
	}
}
