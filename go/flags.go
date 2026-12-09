package main

import (
	"fmt"
	"strings"
)

// perCommandFlags 每个命令接受的选项（不含 -h / --help，所有命令都支持）。
// 只用于校验：写法不在表里就直接报错，不要静默忽略——
// 静默忽略会让 --speeed=3 这种拼写错误看起来像是没生效而不是写错了。
var perCommandFlags = map[string][]string{
	"login":        {"--qr", "-q", "--pw", "-p", "--force", "-f", "--manual", "--code", "--phone-code", "--password"},
	"login-qr":     {"--qr", "-q", "--force", "-f"},
	"login-pw":     {"--pw", "-p", "--force", "-f", "--manual", "--code", "--phone-code", "--password"},
	"check":        {},
	"logout":       {"--all", "-a"},
	"cred":         {"--save", "--types"},
	"config":       {},
	"init":         {"--no-scan", "--refresh", "-r"},
	"course":       {},
	"scan":         {},
	"play":         {"--all", "--id", "--speed", "--tick", "--limit", "--objectid", "--dry", "--debug"},
	"doc":          {"--all", "--id", "--limit"},
	"quiz":         {"--id", "--only", "--no-cache", "--clear", "--all"},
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
		if a == "-h" || a == "--help" {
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
