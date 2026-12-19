package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{`hsc init "https://a?x=1&y=2"`, []string{"hsc", "init", "https://a?x=1&y=2"}},
		{`init 'a b'`, []string{"init", "a b"}},
		{`a"b c"d`, []string{"ab cd"}},
		{`   `, nil},
		{`""`, []string{""}},
		{`a '' b`, []string{"a", "", "b"}},
		{`he said "unterminated`, []string{"he", "said", "unterminated"}},
	}
	for _, c := range cases {
		if got := parseArgs(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("parseArgs(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestTrimQuotes(t *testing.T) {
	cases := map[string]string{
		`"abc"`: "abc",
		`'abc'`: "abc",
		`""`:    "",
		`"a'b"`: "a'b",
		`"'a'"`: "a",
		`plain`: "plain",
	}
	for in, want := range cases {
		if got := trimQuotes(in); got != want {
			t.Errorf("trimQuotes(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidateFlags(t *testing.T) {
	ok := [][]string{
		{"--all", "--speed=5", "--limit", "3", "positional", "--help", "-"},
		{"--slow"},
		{},
	}
	for _, args := range ok {
		if err := validateFlags("play", args); err != nil {
			t.Errorf("validateFlags(play, %q) = %v, want nil", args, err)
		}
	}
	if err := validateFlags("play", []string{"--speeed=3"}); err == nil || !strings.Contains(err.Error(), "未知选项") {
		t.Errorf("未知选项应报错，实际: %v", err)
	}
	if err := validateFlags("init", []string{"--refresh"}); err == nil || !strings.Contains(err.Error(), "未知选项") {
		t.Errorf("已删除的 init --refresh 应报未知选项，实际: %v", err)
	}
	if err := validateFlags("play", []string{"--fast"}); err == nil || !strings.Contains(err.Error(), "未知选项") {
		t.Errorf("已转为默认行为的 --fast 应报未知选项，实际: %v", err)
	}
	if err := validateFlags("不存在的命令", []string{"--whatever"}); err != nil {
		t.Errorf("未知命令不应在这里报错: %v", err)
	}
}

func TestValidatePositionals(t *testing.T) {
	if err := validatePositionals("play", []string{"1"}); err == nil || !strings.Contains(err.Error(), "多余的参数") {
		t.Errorf("play 1 应报多余参数: %v", err)
	}
	if err := validatePositionals("play", []string{"--speed=2"}); err != nil {
		t.Errorf("选项不是位置参数: %v", err)
	}
	if err := validatePositionals("init", []string{"3"}); err != nil {
		t.Errorf("init 3 应允许一个位置参数: %v", err)
	}
	if err := validatePositionals("init", []string{"3", "4"}); err == nil {
		t.Error("init 3 4 应报错")
	}
}

func TestQuizSubcommandArgValidation(t *testing.T) {
	if err := cmdQuiz([]string{"peek", "1"}); err == nil || !strings.Contains(err.Error(), "多余的参数") {
		t.Errorf("quiz peek 1 应提示用 --only: %v", err)
	}
	if err := cmdQuiz([]string{"no-such-sub"}); err == nil || !strings.Contains(err.Error(), "未知子命令") {
		t.Errorf("未知子命令应报错: %v", err)
	}
}

func TestFlagAccessors(t *testing.T) {
	args := []string{"--dry", "--id=3", "--id=4", "--speed=2.5", "--code=abcd", "pos"}
	if !hasFlag(args, "--dry") || hasFlag(args, "--all") {
		t.Error("hasFlag 结果不对")
	}
	if !hasPrefixFlag(args, "--id=") || hasPrefixFlag(args, "--wait=") {
		t.Error("hasPrefixFlag 结果不对")
	}
	if got := intFlag(args, "--id", 0); got != 4 {
		t.Errorf("intFlag 应取最后一次出现的值: %d", got)
	}
	if got := intFlag([]string{"--id=abc"}, "--id", 7); got != 7 {
		t.Errorf("intFlag 非法值应返回默认值: %d", got)
	}
	if got := floatFlag(args, "--speed", 10); got != 2.5 {
		t.Errorf("floatFlag = %v, want 2.5", got)
	}
	if got := strFlag(args, "--code", ""); got != "abcd" {
		t.Errorf("strFlag = %q, want abcd", got)
	}
	if got := strFlag(args, "--missing", "def"); got != "def" {
		t.Errorf("strFlag 缺省值不对: %q", got)
	}
}

func TestTargetFromURL(t *testing.T) {
	u := "https://smartcourse.hust.edu.cn/mooc-smartcourse/?courseid=111&clazzid=222&cpi=333&enc=abc"
	got := targetFromURL(u)
	want := Target{CourseID: "111", ClazzID: "222", CPI: "333", Enc: "abc"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("targetFromURL = %+v, want %+v", got, want)
	}
	got = targetFromURL("https://x/?courseId=111&clazzId=222")
	if got.CourseID != "111" || got.ClazzID != "222" {
		t.Errorf("大小写参数名应兼容: %+v", got)
	}
	if got := targetFromURL("://bad"); got != (Target{}) {
		t.Errorf("非法链接应返回零值: %+v", got)
	}
}

func TestPickCookieSource(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	a := statePath("cookie.txt")
	b := statePath("cookies.txt")
	if err := os.WriteFile(a, []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("b"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldT := time.Now().Add(-2 * time.Hour)
	os.Chtimes(a, oldT, oldT)
	if got := pickCookieSource(); got != b {
		t.Errorf("应选较新的 cookies.txt，实际 %s", got)
	}
	os.Chtimes(a, time.Now(), time.Now())
	if got := pickCookieSource(); got != a {
		t.Errorf("应选较新的 cookie.txt，实际 %s", got)
	}
	_ = os.Remove(a)
	_ = os.Remove(b)
	if got := pickCookieSource(); got != a {
		t.Errorf("都不存在时应回退到 cookie.txt，实际 %s", got)
	}
}

func TestDomainMatchesAndMd5(t *testing.T) {
	cases := []struct {
		domain, host string
		want         bool
	}{
		{"example.com", "example.com", true},
		{".example.com", "a.example.com", true},
		{"example.com", "notexample.com", false},
		{"EXAMPLE.com", "sub.EXAMPLE.com", true},
	}
	for _, c := range cases {
		if got := domainMatches(c.domain, c.host); got != c.want {
			t.Errorf("domainMatches(%q, %q) = %v, want %v", c.domain, c.host, got, c.want)
		}
	}
	if got := md5Hex("abc"); got != "900150983cd24fb0d6963f7d28e17f72" {
		t.Errorf("md5Hex(abc) = %s", got)
	}
}

func TestMaskKey(t *testing.T) {
	if got := maskKey(""); got != "(未填写)" {
		t.Errorf("空 key: %q", got)
	}
	if got := maskKey("12345678"); got != "****" {
		t.Errorf("短 key 应全部打码: %q", got)
	}
	if got := maskKey("123456789"); got != "1234****6789" {
		t.Errorf("maskKey = %q", got)
	}
}
