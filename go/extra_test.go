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
	if err := validateFlags("不存在的命令", []string{"--whatever"}); err != nil {
		t.Errorf("未知命令不应在这里报错: %v", err)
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

func TestQuestionKind(t *testing.T) {
	cases := []struct {
		q    Question
		want string
	}{
		{Question{TypeLabel: "多选题"}, "multi"},
		{Question{TypeLabel: "单选题"}, "choice"},
		{Question{TypeLabel: "判断题"}, "judge"},
		{Question{TypeLabel: "填空题"}, "fill"},
		{Question{TypeLabel: "简答题"}, "essay"},
		{Question{TypeLabel: "问答题"}, "essay"},
		{Question{QType: 0}, "choice"},
		{Question{QType: 1}, "multi"},
		{Question{QType: 2}, "fill"},
		{Question{QType: 3}, "judge"},
		{Question{QType: 99}, "essay"},
	}
	for _, c := range cases {
		if got := questionKind(c.q); got != c.want {
			t.Errorf("questionKind(%+v) = %q, want %q", c.q, got, c.want)
		}
	}
}

func TestParseAnswerNormalizes(t *testing.T) {
	cases := []struct {
		raw, kind string
		want      any
	}{
		{"A\n解析略", "choice", "A"},
		{"答案：B", "choice", "B"},
		{"D、B、A、B", "multi", "ABD"},
		{"TRUE", "judge", "true"},
		{"错误", "judge", "false"},
		{`["甲", "乙"]`, "fill", []string{"甲", "乙"}},
		{"甲，乙；丙", "fill", []string{"甲", "乙", "丙"}},
		{" 一段回答 ", "essay", "一段回答"},
	}
	for _, c := range cases {
		got, err := parseAnswer(c.raw, c.kind)
		if err != nil {
			t.Errorf("parseAnswer(%q, %q): %v", c.raw, c.kind, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("parseAnswer(%q, %q) = %#v, want %#v", c.raw, c.kind, got, c.want)
		}
	}
	if _, err := parseAnswer("   ", "choice"); err == nil {
		t.Error("空回答应报错")
	}
	if _, err := parseAnswer("没有字母", "choice"); err == nil {
		t.Error("无效单选项应报错")
	}
}

func TestQuizBankByOptionText(t *testing.T) {
	q := Question{
		QID: "q1", Stem: "下列说法正确的是",
		Options: []Option{{Value: "A", Text: "苹果"}, {Value: "B", Text: "香蕉"}},
	}
	if stemFingerprint(" Hello   WORLD ") != md5Hex("helloworld") {
		t.Error("stemFingerprint 应去空白并转小写")
	}
	if normOption(" A  B ") != "ab" {
		t.Error("normOption 应去空白并转小写")
	}
	if l, ok := letterOfText(q, "香蕉"); !ok || l != "B" {
		t.Errorf("letterOfText = %q, %v", l, ok)
	}

	b := Bank{}
	storeAnswer(b, q, "choice", "B")
	got, ok := answerFromBank(b, q, "choice")
	if !ok || got != "B" {
		t.Fatalf("answerFromBank = %v, %v", got, ok)
	}
	shuffled := q
	shuffled.Options = []Option{{Value: "A", Text: "香蕉"}, {Value: "B", Text: "苹果"}}
	got, ok = answerFromBank(b, shuffled, "choice")
	if !ok || got != "A" {
		t.Errorf("选项乱序后应按文本反查字母，得到 %v, %v", got, ok)
	}
	changed := q
	changed.Stem = "题干变了"
	if _, ok := answerFromBank(b, changed, "choice"); ok {
		t.Error("题干变了不应命中缓存")
	}
	if _, ok := answerFromBank(b, q, "multi"); ok {
		t.Error("题型不同不应命中缓存")
	}

	fillQ := Question{QID: "q2", Stem: "填空题干"}
	storeAnswer(b, fillQ, "fill", []string{"甲", "乙"})
	got, ok = answerFromBank(b, fillQ, "fill")
	if !ok || !reflect.DeepEqual(got, []string{"甲", "乙"}) {
		t.Errorf("填空题缓存 = %#v, %v", got, ok)
	}
}

func TestParseHidden(t *testing.T) {
	html := `<input type="hidden" name="a" value="1&amp;2"><input type="hidden" name="b">`
	got := parseHidden(html)
	if len(got) != 2 || got["a"] != "1&2" || got["b"] != "" {
		t.Errorf("parseHidden = %#v", got)
	}
}

func TestLoadTargetAndErrors(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	if _, err := loadTarget(); err == nil || !strings.Contains(err.Error(), "未配置课程") {
		t.Errorf("缺 target.json 时应提示未配置课程: %v", err)
	}
	if _, ok := loadTargetIfExists(); ok {
		t.Error("缺文件时 loadTargetIfExists 应返回 false")
	}
	tgt := Target{Name: "测试课程", CourseID: "c1", ClazzID: "z1", CPI: "p1", Enc: "e"}
	if err := writeJSON(statePath("target.json"), tgt); err != nil {
		t.Fatal(err)
	}
	got, err := loadTarget()
	if err != nil || !reflect.DeepEqual(got, tgt) {
		t.Errorf("loadTarget = %+v, %v", got, err)
	}
	if _, ok := loadTargetIfExists(); !ok {
		t.Error("有 target.json 时应返回 true")
	}
	if err := writeJSON(statePath("target.json"), Target{CourseID: "c1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTarget(); err == nil || !strings.Contains(err.Error(), "缺 courseId") {
		t.Errorf("缺字段应报错: %v", err)
	}
	if err := os.WriteFile(statePath("target.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTarget(); err == nil || !strings.Contains(err.Error(), "解析失败") {
		t.Errorf("坏 JSON 应报错: %v", err)
	}
}

func TestSnapshotCourseMismatch(t *testing.T) {
	tgt := Target{CourseID: "c1"}
	if snapshotCourseMismatch("", tgt) {
		t.Error("空 courseId 不应判为不符")
	}
	if snapshotCourseMismatch("c1", tgt) {
		t.Error("同一个 courseId 不应判为不符")
	}
	if !snapshotCourseMismatch("c2", tgt) {
		t.Error("不同的 courseId 应判为不符")
	}
}
