package main

import "strings"

// 把 help 文本按结构上色：用法行亮青加粗，小节标题加粗，
// 参数名黄色，说明文字保持默认。纯文本原样返回（useColor=false 时 paint 自动退化）。
func renderHelp(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	var b strings.Builder

	for i, line := range lines {
		colored := line
		switch {
		case strings.HasPrefix(line, "用法:"):
			colored = heading(line)
		case isHelpSection(line):
			colored = bold(line)
		default:
			if name, desc, ok := splitFlagLine(line); ok {
				colored = name + desc
			}
		}
		b.WriteString(colored)
		if i < len(lines)-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// 小节标题：顶格的「选项:」「示例:」「参数:」这类
func isHelpSection(line string) bool {
	if line == "" || strings.HasPrefix(line, " ") {
		return false
	}
	if !strings.HasSuffix(line, ":") {
		return false
	}
	for _, kw := range []string{"选项", "示例", "参数", "子命令", "配置项", "题库缓存", "说明"} {
		if strings.HasPrefix(line, kw) {
			return true
		}
	}
	return false
}

// 参数行：「  --all           处理全部未通过的视频」
func splitFlagLine(line string) (string, string, bool) {
	if !strings.HasPrefix(line, "  -") {
		return "", "", false
	}
	trimmed := line[2:]
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] == ' ' && i+1 < len(trimmed) && trimmed[i+1] == ' ' {
			name := "  " + brightYellow(strings.TrimRight(trimmed[:i], " "))
			desc := dim(trimmed[i:])
			return name, desc, true
		}
	}
	return "", "", false
}
