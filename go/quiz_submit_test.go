package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// 四种题型各一道，覆盖答案格式的主要分支
func sampleQuiz() Quiz {
	return Quiz{
		Index:   0,
		Title:   "测试测验",
		Action:  "addStudentWorkNewWeb?classId=1",
		PageURL: "https://smartcourse.hust.edu.cn/mooc-ans/api/work?workId=1",
		Hidden:  map[string]string{"enc": "page-enc", "workTimesEnc": "wt"},
		Questions: []Question{
			{QID: "1001", QType: 0, TypeLabel: "单选题"},
			{QID: "1002", QType: 1, TypeLabel: "多选题"},
			{QID: "1003", QType: 2, TypeLabel: "填空题"},
			{QID: "1004", QType: 3, TypeLabel: "判断题"},
		},
	}
}

func sampleAnswers() map[string]Answer {
	return map[string]Answer{
		"1001": json.RawMessage(`"A"`),
		"1002": json.RawMessage(`["A","B"]`),
		"1003": json.RawMessage(`"foo||bar"`),
		"1004": json.RawMessage(`"true"`),
	}
}

func TestBuildAnswerForm(t *testing.T) {
	form, filled := buildAnswerForm(sampleQuiz(), sampleAnswers())

	if filled != 4 {
		t.Errorf("应填 4 题，实际 %d", filled)
	}
	// 隐藏域原样带上
	if form.Get("enc") != "page-enc" {
		t.Errorf("隐藏域 enc 丢失：%q", form.Get("enc"))
	}
	// 单选：字母
	if form.Get("answer1001") != "A" {
		t.Errorf("单选答案应为 A，实际 %q", form.Get("answer1001"))
	}
	// 多选：字母连写，不是逗号
	if form.Get("answer1002") != "AB" {
		t.Errorf("多选应为连写 AB，实际 %q", form.Get("answer1002"))
	}
	// 判断：true / false 字面量
	if form.Get("answer1004") != "true" {
		t.Errorf("判断答案应为 true，实际 %q", form.Get("answer1004"))
	}
	// 填空：JSON 数组，逐空写 answerEditor
	blank := form.Get("answer1003")
	if !strings.Contains(blank, `"content":"foo"`) || !strings.Contains(blank, `"name":"1"`) {
		t.Errorf("填空答案格式不对：%q", blank)
	}
	if form.Get("answerEditor10031") != "foo" || form.Get("answerEditor10032") != "bar" {
		t.Errorf("填空逐空字段不对：%q / %q",
			form.Get("answerEditor10031"), form.Get("answerEditor10032"))
	}
	// answertype 取题目自身的 qtype
	if form.Get("answertype1003") != "2" {
		t.Errorf("填空 answertype 应为 2，实际 %q", form.Get("answertype1003"))
	}
	// answerwqbid 是全部 qid 逗号拼接 + 末尾逗号
	if got := form.Get("answerwqbid"); got != "1001,1002,1003,1004," {
		t.Errorf("answerwqbid 不对：%q", got)
	}
}

func TestBuildAnswerFormPartial(t *testing.T) {
	// 只给两题的答案，filled 应为 2，未答的题不写字段
	ans := map[string]Answer{
		"1001": json.RawMessage(`"A"`),
		"1003": json.RawMessage(`"只答一空"`),
	}
	form, filled := buildAnswerForm(sampleQuiz(), ans)
	if filled != 2 {
		t.Errorf("应填 2 题，实际 %d", filled)
	}
	if form.Get("answer1002") != "" || form.Get("answer1004") != "" {
		t.Error("未作答的题不应写入答案字段")
	}
	// 题型字段只在真有答案时才补
	if form.Get("answertype1002") != "" {
		t.Error("未作答的题不应补 answertype")
	}
}

func TestBuildAnswerFormEmpty(t *testing.T) {
	form, filled := buildAnswerForm(sampleQuiz(), map[string]Answer{})
	if filled != 0 {
		t.Errorf("没有答案时应填 0 题，实际 %d", filled)
	}
	if form.Get("answerwqbid") != "1001,1002,1003,1004," {
		t.Error("即使没有答案，answerwqbid 也应列出全部 qid")
	}
}

func TestResolveSubmitAction(t *testing.T) {
	base := "https://smartcourse.hust.edu.cn/mooc-ans/api/work?workId=1"

	cases := []struct {
		name   string
		action string
		want   string
	}{
		{"空 action 用默认端点", "", smartOrigin + "/mooc-ans/work/addStudentWorkNewWeb"},
		{"相对地址补前缀", "addStudentWorkNewWeb?classId=1",
			smartOrigin + "/mooc-ans/work/addStudentWorkNewWeb?classId=1"},
		{"api 路径换成 work", "https://smartcourse.hust.edu.cn/mooc-ans/api/addStudentWorkNewWeb?x=1",
			smartOrigin + "/mooc-ans/work/addStudentWorkNewWeb?x=1"},
	}
	for _, c := range cases {
		q := Quiz{Action: c.action, PageURL: base}
		if got := resolveSubmitAction(q); got != c.want {
			t.Errorf("[%s] 得到 %q，期望 %q", c.name, got, c.want)
		}
	}

	// 关键约束：结果里不能出现 /mooc-ans/api/addStudentWorkNewWeb
	for _, c := range cases {
		q := Quiz{Action: c.action, PageURL: base}
		if got := resolveSubmitAction(q); strings.Contains(got, "/mooc-ans/api/addStudentWorkNewWeb") {
			t.Errorf("[%s] 仍落在 api 路径：%q", c.name, got)
		}
	}
}

func TestSubmitEndpoint(t *testing.T) {
	// 没有问号时用 ?
	if got := submitEndpoint("https://a/b"); !strings.HasPrefix(got, "https://a/b?ua=pc") {
		t.Errorf("无查询串时应补 ?，实际 %q", got)
	}
	// 已有问号时用 &
	if got := submitEndpoint("https://a/b?x=1"); !strings.Contains(got, "?x=1&ua=pc") {
		t.Errorf("已有查询串时应补 &，实际 %q", got)
	}
	for _, got := range []string{submitEndpoint("https://a/b"), submitEndpoint("https://a/b?x=1")} {
		for _, part := range []string{"ua=pc", "formType=post", "saveStatus=1", "version=1"} {
			if !strings.Contains(got, part) {
				t.Errorf("缺少固定参数 %s：%q", part, got)
			}
		}
	}
}
