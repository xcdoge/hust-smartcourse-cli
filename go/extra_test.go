package main

import (
	"encoding/json"
	"net/http"
	"net/url"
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

func TestQuestionKind(t *testing.T) {
	cases := []struct {
		q    Question
		want QuestionKind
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
		raw  string
		kind QuestionKind
		want any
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

func TestQuizBankRequiresGradedSource(t *testing.T) {
	q := Question{
		QID: "q3", TypeLabel: "单选题", Stem: "批阅确认后才写题库",
		Options: []Option{{Value: "A", Text: "甲"}, {Value: "B", Text: "乙"}},
	}
	legacy := Bank{q.QID: BankEntry{Kind: "choice", Stem: stemFingerprint(q.Stem), Texts: []string{"乙"}}}
	if _, ok := answerFromBank(legacy, q, "choice"); ok {
		t.Error("缺少 source 的旧缓存不应命中")
	}
	b := Bank{}
	q.Correct = "B"
	if n := storeGradedAnswers(b, []Question{q}); n != 1 {
		t.Fatalf("storeGradedAnswers = %d, want 1", n)
	}
	if got, ok := answerFromBank(b, q, "choice"); !ok || got != "B" {
		t.Errorf("批阅确认后的缓存应命中: %v, %v", got, ok)
	}
	if b[q.QID].Source != "graded" {
		t.Errorf("source = %q, want graded", b[q.QID].Source)
	}
	old := b[q.QID]
	old.Source = "submit"
	b[q.QID] = old
	if _, ok := answerFromBank(b, q, "choice"); ok {
		t.Error("submit 来源的条目不应命中")
	}
}

func TestGradedAnswerConversions(t *testing.T) {
	if v, ok := gradedAnswerValue(Question{TypeLabel: "多选题"}, "C、A"); !ok || v != "AC" {
		t.Errorf("多选正确答案 = %v, %v", v, ok)
	}
	if v, ok := gradedAnswerValue(Question{TypeLabel: "判断题"}, "对"); !ok || v != "true" {
		t.Errorf("判断正确答案 = %v, %v", v, ok)
	}
	v, ok := gradedAnswerValue(Question{TypeLabel: "填空题"}, "第一空： 政治安全 第二空： 经济安全")
	if !ok || !reflect.DeepEqual(v, []string{"政治安全", "经济安全"}) {
		t.Errorf("填空正确答案 = %v, %v", v, ok)
	}
	if _, ok := gradedAnswerValue(Question{TypeLabel: "简答题"}, "略"); ok {
		t.Error("简答题不应写入题库")
	}
}

func TestParseQuizGradedPage(t *testing.T) {
	html := `<div class="TiMu" data="676236" id="question676236">
<div class="Zy_TItle"><div class="fontLabel qtContent"><span class="newZy_TItle">【单选题】</span>Which ch sounds different?（2.5分）</div></div>
<ul class="Zy_ulTop">
<li><span name="answer1" data="A">A</span><a>interchange</a></li>
<li><span name="answer1" data="B">B</span><a>scheme</a></li>
</ul>
<div class="myAnswer"><div class="answerCon">A</div></div>
<div class="correctAnswer"><div class="answerCon">A</div></div>
<div class="CorrectOrNot fl"><span class="marking_dui"></span></div>
<div class="newAnswerScore"><span class="scoreNum">2.5</span></div>
</div>`
	qs := parseQuiz(html)
	if len(qs) != 1 {
		t.Fatalf("parseQuiz = %d 题", len(qs))
	}
	q := qs[0]
	if q.QID != "676236" || q.MyAnswer != "A" || q.Correct != "A" || q.GotScore != "2.5" || q.GradeMark != "dui" {
		t.Errorf("批阅字段解析不对: %+v", q)
	}
	if !strings.HasPrefix(q.Stem, "Which ch sounds different?") || strings.Contains(q.Stem, "我的答案") {
		t.Errorf("题干应只取 qtContent: %q", q.Stem)
	}
	b := Bank{}
	if _, ok := answerFromBank(b, q, "choice"); ok {
		t.Error("空题库不应命中")
	}
	if n := storeGradedAnswers(b, qs); n != 1 {
		t.Fatalf("storeGradedAnswers = %d, want 1", n)
	}
	if got, ok := answerFromBank(b, q, "choice"); !ok || got != "A" {
		t.Errorf("批阅页答案写入后应命中: %v, %v", got, ok)
	}
}

func TestGradedAnswersFromCorrectMark(t *testing.T) {
	b := Bank{}
	q := Question{QID: "q4", TypeLabel: "判断题", Stem: "判断正确才入库", MyAnswer: "对", GradeMark: "dui"}
	if n := storeGradedAnswers(b, []Question{q}); n != 1 {
		t.Fatalf("标记正确时应写入 1 题，实际 %d", n)
	}
	if e := b[q.QID]; e.Source != "graded" || e.Answer != "true" {
		t.Errorf("写入的答案不对: %+v", e)
	}
	for _, mark := range []string{"cuo", "bandui", ""} {
		b = Bank{}
		q.GradeMark = mark
		if n := storeGradedAnswers(b, []Question{q}); n != 0 || len(b) != 0 {
			t.Errorf("gradeMark=%q 不应写入，实际 n=%d len=%d", mark, n, len(b))
		}
	}
}

func TestParseQuizMultiBlankGraded(t *testing.T) {
	html := `<div class="TiMu" id="question676579">
<div class="qtContent"><span class="newZy_TItle">【填空题】</span>把下面三句排序____、____、____。</div>
<div class="myAnswer marBot16"><span class="answerFont fl">我的答案：</span><p class="clear"></p></div>
<div class="myAllAnswerBx" id="qb676579">
<div class="myAnswer marTop16">第一空：&nbsp;2</div>
<div class="CorrectOrNot fl"><span class="marking_dui"></span></div>
<div class="myAnswer marTop16">第二空：&nbsp;3</div>
<div class="CorrectOrNot fl"><span class="marking_dui"></span></div>
<div class="myAnswer marTop16">第三空：&nbsp;1</div>
<div class="CorrectOrNot fl"><span class="marking_dui"></span></div>
</div>
</div>`
	qs := parseQuiz(html)
	if len(qs) != 1 {
		t.Fatalf("parseQuiz = %d 题", len(qs))
	}
	q := qs[0]
	if q.GradeMark != "dui" || q.QID != "676579" {
		t.Fatalf("多空题解析不对: %+v", q)
	}
	b := Bank{}
	if n := storeGradedAnswers(b, qs); n != 1 {
		t.Fatalf("storeGradedAnswers = %d, want 1", n)
	}
	if got := b[q.QID].Texts; !reflect.DeepEqual(got, []string{"2", "3", "1"}) {
		t.Errorf("应写入三个空: %#v", got)
	}
}

func TestBankChangedCount(t *testing.T) {
	before := Bank{"q1": {Kind: "judge", Stem: "x", Answer: "true", Source: "graded"}}
	after := Bank{"q1": {Kind: "judge", Stem: "x", Answer: "true", Source: "graded"}}
	if n := bankChangedCount(before, after); n != 0 {
		t.Errorf("内容相同应统计为 0，实际 %d", n)
	}
	after["q1"] = BankEntry{Kind: "judge", Stem: "x", Answer: "false", Source: "graded"}
	if n := bankChangedCount(before, after); n != 1 {
		t.Errorf("内容变化应统计为 1，实际 %d", n)
	}
	after = Bank{"q1": before["q1"], "q2": {Kind: "fill", Stem: "y", Texts: []string{"a"}, Source: "graded"}}
	if n := bankChangedCount(before, after); n != 1 {
		t.Errorf("新增应统计为 1，实际 %d", n)
	}
}

func TestBankStoreByCourse(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	st := newBankStore()
	a := st.ensureCourse("c1", "课程甲")
	a["q1"] = BankEntry{Kind: "judge", Stem: "s1", Answer: "true", Source: "graded"}
	b := st.ensureCourse("c2", "课程乙")
	b["q2"] = BankEntry{Kind: "fill", Stem: "s2", Texts: []string{"x"}, Source: "graded"}
	if err := saveBankStore(st); err != nil {
		t.Fatal(err)
	}
	got := loadBankStore()
	if got.Courses["c1"].CourseName != "课程甲" || len(got.Courses["c1"].Entries) != 1 {
		t.Errorf("c1 课程分组不对: %+v", got.Courses["c1"])
	}
	if got.Courses["c2"].CourseName != "课程乙" || len(got.Courses["c2"].Entries) != 1 {
		t.Errorf("c2 课程分组不对: %+v", got.Courses["c2"])
	}

	if err := writeJSON(bankPath(), Bank{"q9": {Kind: "judge", Stem: "s9", Answer: "true", Source: "graded"}}); err != nil {
		t.Fatal(err)
	}
	legacy := loadBankStore()
	if legacy.Courses[""].CourseName != "未分类（旧版题库）" || len(legacy.Courses[""].Entries) != 1 {
		t.Errorf("旧版平铺题库应归入未分类: %+v", legacy.Courses)
	}
}

func TestAccountSwitchClearsCourseSelection(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"smartcourse.hust.edu.cn": {"_uid": "111"},
	}); err != nil {
		t.Fatal(err)
	}
	if got := lastAccountUID(); got != "111" {
		t.Fatalf("lastAccountUID = %q", got)
	}
	if !accountChanged("111", "222") || accountChanged("111", "111") {
		t.Error("accountChanged 判断不对")
	}
	for _, n := range []string{"target.json", "courses.json", "course.json", "scan.json", "quizzes.json", "answers.json", "quiz-readable.txt", "qbank.json"} {
		if err := writeJSON(statePath(n), map[string]string{"x": "1"}); err != nil {
			t.Fatal(err)
		}
	}
	clearCourseSelection()
	for _, n := range []string{"target.json", "courses.json", "course.json", "scan.json", "quizzes.json", "answers.json", "quiz-readable.txt"} {
		if fileExists(statePath(n)) {
			t.Errorf("%s 应被清除", n)
		}
	}
	if !fileExists(statePath("qbank.json")) {
		t.Error("qbank 不应被清除")
	}
	rememberAccount("222", "U202600002")
	if got := lastAccountUID(); got != "222" {
		t.Errorf("rememberAccount 后 = %q", got)
	}
	if got := currentAccountUsername(); got != "U202600002" {
		t.Errorf("账号名未随 UID 保存: %q", got)
	}
}

func TestAnswerFromBankByStemHash(t *testing.T) {
	oldQ := Question{
		QID: "old", TypeLabel: "单选题", Stem: "同一道题换了 qid",
		Options: []Option{{Value: "A", Text: "甲"}, {Value: "B", Text: "乙"}},
	}
	b := Bank{}
	storeAnswer(b, oldQ, "choice", "B")
	newQ := oldQ
	newQ.QID = "new"
	if got, ok := answerFromBank(b, newQ, "choice"); !ok || got != "B" {
		t.Errorf("同题干 hash 应能命中: %v, %v", got, ok)
	}
	newQ.Stem += "变了"
	if _, ok := answerFromBank(b, newQ, "choice"); ok {
		t.Error("题干 hash 不同不应命中")
	}
}

func TestLoadSessionReconcilesAccountOwnership(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("account.json"), accountState{UID: "111", Username: "U202600001"}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"target.json", "courses.json", "quizzes.json", "answers.json", "qbank.json"} {
		if err := writeJSON(statePath(n), map[string]string{"x": "1"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"hust.edu.cn": {"_uid": "111", "uname": "U202600001"},
	}); err != nil {
		t.Fatal(err)
	}
	c := newClient(NewJar())
	if err := loadSession(c); err != nil {
		t.Fatal(err)
	}
	if !fileExists(statePath("target.json")) {
		t.Error("同一账号载入会话不应清除课程状态")
	}

	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"hust.edu.cn": {"_uid": "222", "uname": "U202600002"},
	}); err != nil {
		t.Fatal(err)
	}
	c2 := newClient(NewJar())
	if err := loadSession(c2); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"target.json", "courses.json", "quizzes.json", "answers.json"} {
		if fileExists(statePath(n)) {
			t.Errorf("cookie 变成另一个账号后 %s 应被清除", n)
		}
	}
	if !fileExists(statePath("qbank.json")) {
		t.Error("qbank 不应被清除")
	}
	var a accountState
	if err := readJSON(statePath("account.json"), &a); err != nil {
		t.Fatal(err)
	}
	if a.UID != "222" || a.Username != "U202600002" {
		t.Errorf("account.json 未跟随 cookie: %+v", a)
	}
}

func TestWriteCourseSelectionClearsOldQuizState(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	oldTarget := Target{CourseID: "c1", ClazzID: "z1"}
	if err := writeJSON(statePath("target.json"), oldTarget); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"quizzes.json", "answers.json", "quiz-readable.txt", "qbank.json"} {
		if err := writeJSON(statePath(n), map[string]string{"x": "1"}); err != nil {
			t.Fatal(err)
		}
	}
	newTarget := Target{CourseID: "c1", ClazzID: "z2"}
	if err := writeCourseSelection(newTarget); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"quizzes.json", "answers.json", "quiz-readable.txt"} {
		if fileExists(statePath(n)) {
			t.Errorf("换了 clazzId 后 %s 应被清除", n)
		}
	}
	if !fileExists(statePath("qbank.json")) {
		t.Error("qbank 不应被清除")
	}
	if err := writeJSON(statePath("quizzes.json"), map[string]string{"x": "1"}); err != nil {
		t.Fatal(err)
	}
	if err := writeCourseSelection(newTarget); err != nil {
		t.Fatal(err)
	}
	if !fileExists(statePath("quizzes.json")) {
		t.Error("同一课程重复选择不应清除测验状态")
	}
}

func TestCommitAccountSessionClearsStateAndBindsCredential(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	if err := saveCreds("U202600003", "secret"); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"target.json", "quizzes.json", "qbank.json"} {
		if err := writeJSON(statePath(n), map[string]string{"x": "1"}); err != nil {
			t.Fatal(err)
		}
	}
	j := NewJar()
	j.Restore(map[string]map[string]string{
		"hust.edu.cn": {"_uid": "111", "uname": "U202600003"},
	})
	if !commitAccountSession(j, "222") {
		t.Error("换号应返回 changed=true")
	}
	if fileExists(statePath("target.json")) || fileExists(statePath("quizzes.json")) {
		t.Error("换号后账号绑定的课程状态应被清除")
	}
	if !fileExists(statePath("qbank.json")) {
		t.Error("qbank 不应被清除")
	}
	var a accountState
	if err := readJSON(statePath("account.json"), &a); err != nil {
		t.Fatal(err)
	}
	if a.UID != "111" || a.Username != "U202600003" {
		t.Errorf("account.json 未记录新账号: %+v", a)
	}
	var cf credFile
	if err := readJSON(statePath(encCredFile), &cf); err != nil {
		t.Fatal(err)
	}
	if cf.UID != "111" {
		t.Errorf("登录成功后凭据应绑定到 UID，实际 %q", cf.UID)
	}
}

func TestStemHashIgnoresScore(t *testing.T) {
	scored := parseQuiz(quizHTMLOneChoice)[0]
	plain := parseQuiz(strings.Replace(quizHTMLOneChoice, "（2分）", "", 1))[0]
	if scored.Score != "2" {
		t.Errorf("Score 仍应解析为 2: %q", scored.Score)
	}
	if scored.Stem != plain.Stem || strings.Contains(scored.Stem, "（2分）") {
		t.Errorf("分值不应留在题干: %q vs %q", scored.Stem, plain.Stem)
	}
	if stemFingerprint(scored.Stem) != stemFingerprint(plain.Stem) {
		t.Error("作答页与批阅页的题干 hash 应一致")
	}
}

func TestSolveUsesBankWithoutLLMConfig(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	q := Question{
		QID: "qf", TypeLabel: "单选题", Stem: "题库免调用接口",
		Options: []Option{{Value: "A", Text: "甲"}, {Value: "B", Text: "乙"}},
	}
	b := Bank{}
	storeAnswer(b, q, "choice", "B")
	st := newBankStore()
	st.Courses["c1"] = BankCourse{CourseName: "测试课程", Entries: b}
	if err := saveBankStore(st); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("target.json"), Target{CourseID: "c1", ClazzID: "z1", Name: "测试课程"}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("quizzes.json"), []Quiz{{Index: 0, Title: "测试", Questions: []Question{q}}}); err != nil {
		t.Fatal(err)
	}
	if err := cmdQuizSolve(nil); err != nil {
		t.Fatalf("全命中题库时不应因未配置 LLM 报错: %v", err)
	}
	var answers map[string]map[string]Answer
	if err := readJSON(statePath("answers.json"), &answers); err != nil {
		t.Fatal(err)
	}
	if got := string(answers["0"]["qf"]); got != `"B"` {
		t.Errorf("answers.json 中的题库答案 = %s", got)
	}
}

func TestCredentialMismatchBlocksAutoRelogin(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	if err := saveCreds("202600001", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("account.json"), accountState{UID: "222", Username: "202600002"}); err != nil {
		t.Fatal(err)
	}
	c := newClient(NewJar())
	c.Jar.Restore(map[string]map[string]string{"hust.edu.cn": {"uname": "202600002"}})
	if err := autoRelogin(c); err == nil || !strings.Contains(err.Error(), "另一个账号") {
		t.Fatalf("账号不匹配时不应自动重登: %v", err)
	}
	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"hust.edu.cn": {"uname": "202600002"},
	}); err != nil {
		t.Fatal(err)
	}
	if hasUsableCreds() {
		t.Error("cookie 是另一个账号时不应认为本地凭据可用")
	}
	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"hust.edu.cn": {"uname": "202600001"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("account.json"), accountState{UID: "111", Username: "202600001"}); err != nil {
		t.Fatal(err)
	}
	if !hasUsableCreds() {
		t.Error("账号匹配时本地凭据应可用")
	}
	bindCredentialAccount("111", "202600001")
	if err := writeJSON(statePath("account.json"), accountState{UID: "333", Username: "202600001"}); err != nil {
		t.Fatal(err)
	}
	if hasUsableCreds() {
		t.Error("用户名相同但 UID 不一致时不应认为凭据可用")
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

func TestJarRoundTripAndPersistence(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	u, _ := url.Parse("https://smartcourse.hust.edu.cn/path")
	j := NewJar()
	j.SetCookies(u, []*http.Cookie{
		{Name: "a", Value: "1"},
		{Name: "b", Value: "2", Domain: ".hust.edu.cn"},
	})
	if j.Count() != 2 {
		t.Fatalf("Count = %d, want 2", j.Count())
	}
	h := j.Header(u.String())
	if !strings.Contains(h, "a=1") || !strings.Contains(h, "b=2") {
		t.Errorf("Header = %q", h)
	}
	if len(j.Cookies(u)) != 2 {
		t.Errorf("Cookies = %d, want 2", len(j.Cookies(u)))
	}

	// 删除已存在的 cookie
	j.SetCookies(u, []*http.Cookie{{Name: "a", MaxAge: -1}})
	if j.Count() != 1 {
		t.Errorf("MaxAge<0 应删除 cookie，Count = %d", j.Count())
	}
	j.SetCookies(u, []*http.Cookie{{Name: "a", Value: "1"}})

	snap := j.Snapshot()
	other := NewJar()
	other.Restore(snap)
	if !reflect.DeepEqual(other.Snapshot(), snap) {
		t.Error("Snapshot/Restore 后应一致")
	}
	if err := j.Save(); err != nil {
		t.Fatal(err)
	}
	loaded := NewJar()
	if err := loaded.Load(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.Snapshot(), snap) {
		t.Error("Save/Load 后应一致")
	}
	if err := j.SaveAs("tmp-cookies.json"); err != nil {
		t.Fatal(err)
	}
	as := NewJar()
	if err := as.LoadAs("tmp-cookies.json"); err != nil {
		t.Fatal(err)
	}
	if as.Count() != j.Count() {
		t.Error("SaveAs/LoadAs 数量应一致")
	}
}

func TestFormattingHelpers(t *testing.T) {
	if got := fmtFloat(1000); got != "1000" {
		t.Errorf("fmtFloat(1000) = %q", got)
	}
	if got := fmtFloat(1000.5); got != "1000.5" {
		t.Errorf("fmtFloat(1000.5) = %q", got)
	}
	if got := fmtFloat(1.23456); got != "1.235" {
		t.Errorf("fmtFloat(1.23456) = %q", got)
	}
	if got := fmtClip(60); got != "0_60" {
		t.Errorf("fmtClip(60) = %q", got)
	}
	if got := fmtAns([]string{"A", "B"}); got != "[A, B]" {
		t.Errorf("fmtAns = %q", got)
	}
	if got := fmtAns("X"); got != "X" {
		t.Errorf("fmtAns = %q", got)
	}
	if max(1, 2) != 2 || max(3, 2) != 3 {
		t.Error("max 结果不对")
	}
	if boolMark(true, "是", "否") != "是" || boolMark(false, "是", "否") != "否" {
		t.Error("boolMark 结果不对")
	}
	if got := joinStrings([]string{"a", "b", "c"}, "、"); got != "a、b、c" {
		t.Errorf("joinStrings = %q", got)
	}
}

func TestEmptyReason(t *testing.T) {
	if got := emptyReason(chatResponse{}); got != "接口未返回选项列表" {
		t.Errorf("空 choices: %q", got)
	}
	var cr chatResponse
	if err := json.Unmarshal([]byte(`{"choices":[{"finish_reason":"length","message":{"content":"","reasoning_content":"思考"}}]}`), &cr); err != nil {
		t.Fatal(err)
	}
	got := emptyReason(cr)
	if !strings.Contains(got, "finish_reason=length") || !strings.Contains(got, "max_tokens") || !strings.Contains(got, "思考区") {
		t.Errorf("emptyReason 缺少诊断信息: %q", got)
	}
}

func TestBuildPrompt(t *testing.T) {
	q := Question{
		Stem: "1+1 等于几", TypeLabel: "单选题", BlankCount: 2,
		Options: []Option{{Value: "A", Text: "1"}, {Value: "B", Text: "2"}},
	}
	got := buildPrompt(q, "choice")
	for _, want := range []string{"题型：单选题", "题目：1+1 等于几", "A. 1", "B. 2"} {
		if !strings.Contains(got, want) {
			t.Errorf("buildPrompt 缺少 %q：%q", want, got)
		}
	}
	got = buildPrompt(q, "fill")
	if !strings.Contains(got, "填空题（2 个空）") {
		t.Errorf("填空题空数不对：%q", got)
	}
}

func TestWorkPageURL(t *testing.T) {
	tgt := Target{CourseID: "cid", ClazzID: "zid", CPI: "pid"}
	w := WorkPoint{WorkID: "w1", JobID: "j 1", ChapterID: "k1", Enc: "e1"}
	raw := workPageURL(tgt, w, "kt1", "ut1")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("workId") != "w1" || q.Get("jobid") != "j 1" || q.Get("knowledgeid") != "k1" ||
		q.Get("ktoken") != "kt1" || q.Get("utenc") != "ut1" || q.Get("courseid") != "cid" ||
		q.Get("clazzId") != "zid" || q.Get("cpi") != "pid" || q.Get("enc") != "e1" {
		t.Errorf("workPageURL 参数不对: %s", raw)
	}
}

func TestIsDocPoint(t *testing.T) {
	if !isDocPoint(ScanRow{Module: "insertdoc"}) || !isDocPoint(ScanRow{Type: "document"}) {
		t.Error("文档任务点识别失败")
	}
	if isDocPoint(ScanRow{Module: "insertvideo", Type: "video"}) {
		t.Error("视频不应被识别为文档任务点")
	}
}

func TestHelpHelpers(t *testing.T) {
	if canonicalHelpName("quit") != "q" || canonicalHelpName("exit") != "q" || canonicalHelpName("play") != "play" {
		t.Error("canonicalHelpName 结果不对")
	}
	if !wantsHelp([]string{"--help"}) || wantsHelp([]string{"--help=1"}) || wantsHelp(nil) {
		t.Error("wantsHelp 结果不对")
	}
	if !printCommandHelp("play") {
		t.Error("play 应有帮助")
	}
	if printCommandHelp("不存在") {
		t.Error("不存在的命令不应有帮助")
	}
	for name := range commandHelp {
		if !printCommandHelp(name) {
			t.Errorf("%s 应有帮助", name)
		}
	}
}

func TestEncodingHelpers(t *testing.T) {
	if got := urlQueryEscape("a b&c"); got != "a+b%26c" {
		t.Errorf("urlQueryEscape = %q", got)
	}
	if got := encodeForm(map[string]string{"a": "1", "b": "x y"}).Encode(); got != "a=1&b=x+y" {
		t.Errorf("encodeForm = %q", got)
	}
}

func TestLoadConfigDefaultsAndBadFile(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	cfg, created, err := loadConfig()
	if err != nil || !created {
		t.Fatalf("首次 loadConfig: created=%v err=%v", created, err)
	}
	if cfg.LLM.BaseURL == "" || cfg.LLM.Model == "" || cfg.LLM.MaxTokens <= 0 ||
		cfg.LLM.TimeoutSeconds <= 0 || cfg.Quiz.DelayMs <= 0 || len(cfg.Quiz.Types) == 0 {
		t.Errorf("默认配置不完整: %+v", cfg)
	}
	if _, created2, err := loadConfig(); err != nil || created2 {
		t.Errorf("第二次 loadConfig 不应再创建: created=%v err=%v", created2, err)
	}
	if err := os.WriteFile(configPath(), []byte("broken = ["), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadConfig(); err == nil || !strings.Contains(err.Error(), "解析失败") {
		t.Errorf("坏 TOML 应报解析失败: %v", err)
	}
}
