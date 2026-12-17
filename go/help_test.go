package main

import (
	"strings"
	"testing"
)

func TestQHasHelp(t *testing.T) {
	text, ok := commandHelp["q"]
	if !ok {
		t.Fatal("q 应有帮助文本")
	}
	for _, section := range []string{"用法:", "说明:", "选项:", "示例:"} {
		if !strings.Contains(text, section) {
			t.Errorf("q 的帮助缺少 %q 小节", section)
		}
	}
}
