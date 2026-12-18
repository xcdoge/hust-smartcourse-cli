package main

import (
	"reflect"
	"strings"
	"testing"
)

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
