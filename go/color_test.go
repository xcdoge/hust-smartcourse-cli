package main

import (
	"strings"
	"testing"
)

func withColor(t *testing.T) {
	t.Helper()
	old := useColor
	useColor = true
	t.Cleanup(func() { useColor = old })
}

func TestRenderHelpColorsSections(t *testing.T) {
	withColor(t)
	out := renderHelp("用法: hsc play [--all]\n\n说明行\n\n选项:\n  --all           处理全部\n")
	if !strings.Contains(out, "\x1b[") {
		t.Fatal("开启颜色后应包含 ANSI 转义")
	}
	if !strings.Contains(out, "\x1b[93m") {
		t.Error("参数名应为亮黄")
	}
	if !strings.Contains(out, "\x1b[1m") {
		t.Error("小节标题应加粗")
	}
}

func TestRenderHelpPlainWhenDisabled(t *testing.T) {
	old := useColor
	useColor = false
	t.Cleanup(func() { useColor = old })

	in := "用法: hsc play\n\n选项:\n  --all           处理全部\n"
	if got := renderHelp(in); got != strings.TrimRight(in, "\n") {
		t.Errorf("关闭颜色时应原样输出，得到 %q", got)
	}
}

func TestProgressBarPlain(t *testing.T) {
	old := useColor
	useColor = false
	t.Cleanup(func() { useColor = old })

	if got := progressBar(50, 100, 10); strings.Contains(got, "\x1b[") {
		t.Errorf("关闭颜色时进度条不应有转义序列: %q", got)
	}
}
