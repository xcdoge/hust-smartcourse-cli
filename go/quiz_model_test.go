package main

import (
	"encoding/json"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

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

func TestParseHidden(t *testing.T) {
	html := `<input type="hidden" name="a" value="1&amp;2"><input type="hidden" name="b">`
	got := parseHidden(html)
	if len(got) != 2 || got["a"] != "1&2" || got["b"] != "" {
		t.Errorf("parseHidden = %#v", got)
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
