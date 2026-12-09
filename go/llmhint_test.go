package main

import (
	"strings"
	"testing"
)

func TestLLMConfigHint(t *testing.T) {
	h := llmConfigHint()
	for _, want := range []string{"[llm]", "enabled", "base_url", "api_key", "model", "hsc config"} {
		if !strings.Contains(h, want) {
			t.Errorf("提示缺少 %q", want)
		}
	}
	if !strings.Contains(h, configPath()) {
		t.Error("提示应给出配置文件绝对路径")
	}
}
