package main

import (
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
