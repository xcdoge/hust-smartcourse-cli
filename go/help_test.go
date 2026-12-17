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

func TestAllCommandHelpHaveSections(t *testing.T) {
	for name, text := range commandHelp {
		for _, section := range []string{"用法:", "说明:", "示例:"} {
			if !strings.Contains(text, section) {
				t.Errorf("%s 的帮助缺少 %q 小节", name, section)
			}
		}
		if !strings.Contains(text, "选项:") && !strings.Contains(text, "子命令:") && !strings.Contains(text, "参数:") {
			t.Errorf("%s 的帮助缺少选项、子命令或参数小节", name)
		}
	}
}
