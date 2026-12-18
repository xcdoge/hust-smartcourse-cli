package main

import (
	"fmt"
	"strings"
)

// perCommandFlags 每个命令接受的选项（不含 -h / --help，所有命令都支持）。
// 只用于校验：写法不在表里就直接报错，不要静默忽略——
// 静默忽略会让 --speeed=3 这种拼写错误看起来像是没生效而不是写错了。
var perCommandFlags = map[string][]string{
	"login":        {"--qr", "--pw", "--force", "--manual", "--code", "--phone-code", "--password"},
	"check":        {},
	"logout":       {"--all"},
	"cred":         {"--save", "--types"},
	"import":       {"--check"},
	"config":       {},
	"init":         {"--refresh"},
	"refresh":      {"--retry-empty"},
	"play":         {"--all", "--id", "--speed", "--tick", "--fast", "--wait", "--limit", "--objectid", "--dry", "--debug"},
	"doc":          {"--all", "--id", "--limit"},
	"quiz":         {"--id", "--only", "--no-cache", "--clear", "--all", "--dry"},
	"captcha-test": {},
	"version":      {},
}

// validateFlags 拒绝不认识的选项，并提示查看帮助
func validateFlags(cmd string, args []string) error {
	allowed, ok := perCommandFlags[cmd]
	if !ok {
		return nil
	}
	for _, a := range args {
		if !strings.HasPrefix(a, "-") || a == "-" {
			continue
		}
		if a == "--help" {
			continue
		}
		name := a
		if i := strings.Index(a, "="); i > 0 {
			name = a[:i]
		}
		hit := false
		for _, f := range allowed {
			if name == f {
				hit = true
				break
			}
		}
		if !hit {
			return fmt.Errorf("未知选项 %q，执行 hsc %s --help 查看用法", a, cmd)
		}
	}
	return nil
}

// validatePositionals 拒绝命令未声明接受的位置参数。
// 带子命令的命令（quiz / cred / config）在各自的分发函数里校验。
func validatePositionals(cmd string, args []string) error {
	allowed := 0
	switch cmd {
	case "init", "import", "help":
		allowed = 1
	case "quiz", "cred", "config":
		return nil
	}
	n := 0
	for _, a := range args {
		if strings.HasPrefix(a, "-") && a != "-" {
			continue
		}
		n++
		if n > allowed {
			return fmt.Errorf("多余的参数 %q，执行 hsc %s --help 查看用法", a, cmd)
		}
	}
	return nil
}

// hasFlag 判断开关是否出现，如 hasFlag(args, "--dry")
func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

// hasPrefixFlag 判断是否出现以某前缀开头的参数，用于区分「没传」与「传了空值」
func hasPrefixFlag(args []string, prefix string) bool {
	for _, a := range args {
		if strings.HasPrefix(a, prefix) {
			return true
		}
	}
	return false
}

// intFlag 取 --name=N 的整数，未出现时返回 def
func intFlag(args []string, name string, def int) int {
	v := def
	for _, a := range args {
		if strings.HasPrefix(a, name+"=") {
			v = atoiOr(strings.TrimPrefix(a, name+"="), def)
		}
	}
	return v
}

// floatFlag 取 --name=N 的浮点数，未出现时返回 def
func floatFlag(args []string, name string, def float64) float64 {
	v := def
	for _, a := range args {
		if strings.HasPrefix(a, name+"=") {
			v = atofOr(strings.TrimPrefix(a, name+"="), def)
		}
	}
	return v
}

// strFlag 取 --name=VALUE 的字符串，未出现时返回 def
func strFlag(args []string, name string, def string) string {
	v := def
	for _, a := range args {
		if strings.HasPrefix(a, name+"=") {
			v = strings.TrimPrefix(a, name+"=")
		}
	}
	return v
}
