package main

import (
	"strings"
	"testing"
)

// 一题单选：singleQuesId 分块 + newZy_TItle 标题 + answer 选项
const quizHTMLOneChoice = `
<div class="singleQuesId" id="question1001">
  <div class="newZy_TItle">【单选题】（2分）下面哪个是 HTTP 方法？</div>
  <ul>
    <li qid="1001">
      <span name="answer0" data="A">A</span><a>GET</a>
      <span name="answer1" data="B">B</span><a>POST</a>
      <span name="answer2" data="C">C</span><a>TCP</a>
    </li>
  </ul>
</div>
`

func TestParseQuizSingleChoice(t *testing.T) {
	qs := parseQuiz(quizHTMLOneChoice)
	if len(qs) != 1 {
		t.Fatalf("应解析出 1 题，实际 %d 题", len(qs))
	}
	q := qs[0]
	if q.QID != "1001" {
		t.Errorf("QID = %q，期望 1001", q.QID)
	}
	if q.QType != 0 {
		t.Errorf("QType = %d，单选题应为 0", q.QType)
	}
	if q.TypeLabel != "单选题" {
		t.Errorf("TypeLabel = %q，期望 单选题", q.TypeLabel)
	}
	if q.Score != "2" {
		t.Errorf("Score = %q，期望 2", q.Score)
	}
	if !strings.Contains(q.Stem, "下面哪个是 HTTP 方法") {
		t.Errorf("题干解析错误：%q", q.Stem)
	}
	if strings.Contains(q.Stem, "【单选题】") {
		t.Error("题干里不该残留题型标签")
	}
	if len(q.Options) != 3 {
		t.Fatalf("选项数 = %d，期望 3", len(q.Options))
	}
	wantValues := []string{"A", "B", "C"}
	wantTexts := []string{"GET", "POST", "TCP"}
	for i, o := range q.Options {
		if o.Value != wantValues[i] {
			t.Errorf("第 %d 个选项 Value = %q，期望 %q", i, o.Value, wantValues[i])
		}
		if o.Text != wantTexts[i] {
			t.Errorf("第 %d 个选项 Text = %q，期望 %q", i, o.Text, wantTexts[i])
		}
	}
}

// 四类题型各一题，验证题型归一与填空计数
const quizHTMLMixed = `
<div class="singleQuesId" id="question2001">
  <div class="newZy_TItle">【单选题】（2分）通信协议</div>
  <ul><li qid="2001"><span name="answer0" data="A">A</span><a>HTTP</a></li></ul>
</div>
<div class="singleQuesId" id="question2002">
  <div class="newZy_TItle">【多选题】（4分）属于应用层的有</div>
  <ul><li qid="2002">
    <span name="answercheck0" data="A">A</span><a>HTTP</a>
    <span name="answercheck1" data="B">B</span><a>TCP</a>
  </li></ul>
</div>
<div class="singleQuesId" id="question2003">
  <div class="newZy_TItle">【判断题】（2分）TCP 是可靠传输</div>
  <ul><li qid="2003">
    <span name="answer0" data="true">true</span><a>正确</a>
    <span name="answer1" data="false">false</span><a>错误</a>
  </li></ul>
</div>
<div class="singleQuesId" id="question2004">
  <div class="newZy_TItle">【填空题】（4分）填写端口号</div>
  <input name="answer2004" type="text">
  <input name="answer2004" type="text">
</div>
`

func TestParseQuizMixedTypes(t *testing.T) {
	qs := parseQuiz(quizHTMLMixed)
	if len(qs) != 4 {
		t.Fatalf("应解析出 4 题，实际 %d 题", len(qs))
	}
	want := []struct {
		qid   string
		qtype int
		label string
		score string
	}{
		{"2001", 0, "单选题", "2"},
		{"2002", 1, "多选题", "4"},
		{"2003", 3, "判断题", "2"},
		{"2004", 2, "填空题", "4"},
	}
	for i, w := range want {
		q := qs[i]
		if q.QID != w.qid {
			t.Errorf("第 %d 题 QID = %q，期望 %q", i, q.QID, w.qid)
		}
		if q.QType != w.qtype {
			t.Errorf("第 %d 题 QType = %d，期望 %d（%s）", i, q.QType, w.qtype, w.label)
		}
		if q.TypeLabel != w.label {
			t.Errorf("第 %d 题标签 = %q，期望 %q", i, q.TypeLabel, w.label)
		}
		if q.Score != w.score {
			t.Errorf("第 %d 题分值 = %q，期望 %q", i, q.Score, w.score)
		}
	}
	if qs[3].BlankCount != 2 {
		t.Errorf("填空题应识别出 2 个空，实际 %d", qs[3].BlankCount)
	}
}

func TestParseQuizBlocksDoNotBleed(t *testing.T) {
	// 第一题的选项不能混进第二题
	qs := parseQuiz(quizHTMLMixed)
	if len(qs[0].Options) != 1 {
		t.Errorf("第一题选项数 = %d，期望 1（不应串入后面的题目）", len(qs[0].Options))
	}
	if len(qs[1].Options) != 2 {
		t.Errorf("第二题选项数 = %d，期望 2", len(qs[1].Options))
	}
}

// 没有 singleQuesId 时退回按 TiMu 切块
const quizHTMLTiMu = `
<div class="TiMu newTiMu">
  <div class="newZy_TItle">【判断题】（1分）HTTP 默认端口是 80</div>
  <input type="hidden" name="answer3001" value="">
  <ul><li qid="3001">
    <span name="answer0" data="true">true</span><a>正确</a>
  </li></ul>
</div>
`

func TestParseQuizFallsBackToTiMu(t *testing.T) {
	qs := parseQuiz(quizHTMLTiMu)
	if len(qs) != 1 {
		t.Fatalf("应解析出 1 题，实际 %d 题", len(qs))
	}
	if qs[0].QType != 3 {
		t.Errorf("QType = %d，判断题应为 3", qs[0].QType)
	}
	if qs[0].QID != "3001" {
		t.Errorf("QID = %q，期望从 qid 属性取到 3001", qs[0].QID)
	}
}

func TestParseQuizQTypeAttributeWins(t *testing.T) {
	// 页面显式给了 qType 时以它为准，不要按标签猜
	html := `<div class="singleQuesId" id="question4001">
      <div qtype="2" class="newZy_TItle">【单选题】题干</div>
      <input name="answer4001" type="text">
    </div>`
	qs := parseQuiz(html)
	if len(qs) != 1 {
		t.Fatalf("应解析出 1 题，实际 %d 题", len(qs))
	}
	if qs[0].QType != 2 {
		t.Errorf("QType = %d，应以页面 qtype 属性为准（2）", qs[0].QType)
	}
}

func TestParseQuizEmpty(t *testing.T) {
	if qs := parseQuiz(""); len(qs) != 0 {
		t.Errorf("空页面应解析出 0 题，实际 %d 题", len(qs))
	}
	if qs := parseQuiz("<html><body>没有题目</body></html>"); len(qs) != 0 {
		t.Errorf("无题目页面应解析出 0 题，实际 %d 题", len(qs))
	}
}

func TestParseQuizOptionTextStripped(t *testing.T) {
	// 选项文本里的标签要去掉，只留纯文本
	html := `<div class="singleQuesId" id="question5001">
      <div class="newZy_TItle">【单选题】题干</div>
      <span name="answer0" data="A">A</span><a><b>A. 选项</b></a>
    </div>`
	qs := parseQuiz(html)
	if len(qs) != 1 || len(qs[0].Options) != 1 {
		t.Fatalf("解析结果不符合预期：%+v", qs)
	}
	if strings.Contains(qs[0].Options[0].Text, "<") {
		t.Errorf("选项文本应去掉标签，实际 %q", qs[0].Options[0].Text)
	}
	if !strings.Contains(qs[0].Options[0].Text, "选项") {
		t.Errorf("选项文本内容丢失：%q", qs[0].Options[0].Text)
	}
}

func TestIsLoginPageText(t *testing.T) {
	login := []string{
		`<html><head><title>登录 - 智慧华中大</title></head><body>...</body></html>`,
		`<html><head><title>统一身份认证平台</title></head></html>`,
		`<html><head><title>用户登陆</title></head></html>`,
	}
	for _, h := range login {
		if !isLoginPageText(h) {
			t.Errorf("应识别为登录页：%s", h)
		}
	}
	notLogin := []string{
		`<html><head><title>作业详情</title></head></html>`,
		``,
		`{"status":true}`,
	}
	for _, h := range notLogin {
		if isLoginPageText(h) {
			t.Errorf("不该识别为登录页：%s", h)
		}
	}
}

func TestErrNoChapters(t *testing.T) {
	// 页面结构正常但没有章节
	err := errNoChapters(Target{Name: "测试课程"}, "<html><body>什么都没有</body></html>")
	msg := err.Error()
	if !strings.Contains(msg, "没有解析到章节") {
		t.Errorf("错误信息应说明没有章节：%s", msg)
	}
	if !strings.Contains(msg, "hsc init") {
		t.Errorf("错误信息应提示重新选择课程：%s", msg)
	}
	if !strings.Contains(msg, "测试课程") {
		t.Errorf("错误信息应带上课程名：%s", msg)
	}
	// 名称为空时退回用 courseId
	err2 := errNoChapters(Target{CourseID: "5000000001"}, "")
	if !strings.Contains(err2.Error(), "5000000001") {
		t.Errorf("无课程名时应显示 courseId：%s", err2.Error())
	}
}

func TestErrNoChaptersRecognizesEmptyPage(t *testing.T) {
	// 平台对没有线上内容的课程返回「暂无章节内容」占位页
	html := `<div class="fanyaChapter"><div class="chapter_body xs_table"><div class="nodata">暂无章节内容</div></div></div>`
	err := errNoChapters(Target{Name: "测试课程"}, html)
	msg := err.Error()
	if !strings.Contains(msg, "暂无章节内容") {
		t.Errorf("应准确指出平台返回了暂无章节内容：%s", msg)
	}
	if strings.Contains(msg, "可能是线下课") {
		t.Errorf("确定没有内容时不该再给模糊推测：%s", msg)
	}
	if strings.Contains(msg, "教学班") || strings.Contains(msg, "录播") {
		t.Errorf("不应假定同课另有教学班可选：%s", msg)
	}
	if !strings.Contains(msg, "暂无线上任务点") {
		t.Errorf("应说明暂无线上任务点：%s", msg)
	}
}

func TestParseQuizZyTitleFill(t *testing.T) {
	html := `<div class="singleQuesId" id="question676378" data="676378">
<div class="TiMu newTiMu" data="2">
<div class="Zy_TItle clearfix"><i class="fl" tabindex="0" role="option">38</i>
<div class="clearfix font-cxsecret fontLabel" tabindex="0" role="option">
<span class="newZy_TItle">【填空题】</span><p>《三国演义》____</p>
</div></div>
<div class="clearfix"><ul class="Zy_ulTk"><div class="blankItemDiv">
<span class="font14 tiankong fl">第1空：</span>
<div class="XztiHover1 fl blankItemInp"><div class="textDIV"><textarea name="answerEditor6763781"></textarea></div></div>
</div><input type="hidden" name="tiankongsize676378" value="1"></ul></div>
</div></div>`
	qs := parseQuiz(html)
	if len(qs) != 1 {
		t.Fatalf("parseQuiz = %d 题", len(qs))
	}
	q := qs[0]
	if q.Stem != "《三国演义》____" {
		t.Errorf("题干 = %q", q.Stem)
	}
	if q.TypeLabel != "填空题" || q.BlankCount != 1 {
		t.Errorf("题型/空数 = %q/%d", q.TypeLabel, q.BlankCount)
	}
}

func TestParseQuizFallbackTitleHasNoHTML(t *testing.T) {
	html := `<div class="TiMu newTiMu"><span>普通题干</span><p>` +
		strings.Repeat("题干文字", 250) + `</p></div>`
	qs := parseQuiz(html)
	if len(qs) != 1 {
		t.Fatalf("parseQuiz = %d 题", len(qs))
	}
	if strings.ContainsAny(qs[0].Stem, "<>") || qs[0].Stem == "" {
		t.Errorf("无标题模板的回退题干混入 HTML 残片: %q", qs[0].Stem)
	}
	if n := len([]rune(qs[0].Stem)); n > 800 {
		t.Errorf("回退题干截断为 %d 字", n)
	}
}
