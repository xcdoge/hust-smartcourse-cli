package main

import (
	"strings"
	"testing"
)

// 两张卡片：同一 courseId、不同 clazzId，模拟「线下课 + 线上录播课」
const courseListHTML = `
<div class="course clearfix">
  <input class="clazzId" value="10000000000001">
  <input class="curPersonId" value="90000000">
  <span id="c_5000000001"></span>
  <div class="course-name clearfix">测试课程</div>
  <div class="line2 color3">张老师</div>
</div>
<div class="course clearfix">
  <input class="clazzId" value="10000000000002">
  <input class="curPersonId" value="90000000">
  <span id="c_5000000001"></span>
  <div class="course-name clearfix">测试课程</div>
  <div class="line2 color3">张老师</div>
</div>
<div class="course clearfix">
  <input class="clazzId" value="5000000002">
  <input class="curPersonId" value="90000000">
  <span id="c_5000000002"></span>
  <div class="course-name clearfix">另一门课程</div>
  <div class="line2 color3">刘泽华</div>
</div>
`

func TestParseCourseListKeepsSameCourseDifferentClazz(t *testing.T) {
	list, err := parseCourseList(courseListHTML)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(list) != 3 {
		t.Fatalf("应解析出 3 项，实际 %d 项（同一 courseId 的不同班级不能去重）", len(list))
	}
	if list[0].ClazzID != "10000000000001" || list[1].ClazzID != "10000000000002" {
		t.Errorf("两个班级的 clazzId 不对：%s / %s", list[0].ClazzID, list[1].ClazzID)
	}
	if list[0].CourseID != list[1].CourseID {
		t.Error("两行应是同一门课")
	}
	if list[2].Name != "另一门课程" {
		t.Errorf("第三项名称不对：%q", list[2].Name)
	}
	// 序号按顺序从 1 开始
	for i, it := range list {
		if it.Index != i+1 {
			t.Errorf("第 %d 项序号 = %d，期望 %d", i, it.Index, i+1)
		}
	}
}

func TestParseCourseListDedupesExactDuplicate(t *testing.T) {
	// 完全相同的班级出现两次时应只保留一项
	one := `
<div class="course clearfix">
  <input class="clazzId" value="111">
  <input class="curPersonId" value="222">
  <span id="c_333"></span>
  <div class="course-name clearfix">测试课程</div>
</div>`
	list, err := parseCourseList(one + one)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(list) != 1 {
		t.Errorf("同一班级重复出现应只保留一项，实际 %d 项", len(list))
	}
}

func TestParseCourseListEmpty(t *testing.T) {
	if _, err := parseCourseList("<html><body>无卡片</body></html>"); err == nil {
		t.Error("没有课程卡片时应报错")
	}
}

func TestClazzLabel(t *testing.T) {
	cases := []struct{ in, want string }{
		{"10000000000002", "…0002"},
		{"4282", "4282"},
		{"abc", "abc"},
		{"", ""},
	}
	for _, c := range cases {
		if got := clazzLabel(c.in); got != c.want {
			t.Errorf("clazzLabel(%q) = %q，期望 %q", c.in, got, c.want)
		}
	}
}

func TestPrintCourseListAddsClazzColumnWhenNamesRepeat(t *testing.T) {
	// 仅验证不 panic 且能输出；列布局靠肉眼与上面的解析测试保障
	list, err := parseCourseList(courseListHTML)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("打印课程列表 panic：%v", r)
		}
	}()
	printCourseList(list, Target{CourseID: "5000000001", ClazzID: "10000000000002"}, nil)
}

func TestClazzLabelDiffersForSiblingClasses(t *testing.T) {
	a := clazzLabel("10000000000001")
	b := clazzLabel("10000000000002")
	if a == b {
		t.Errorf("相邻班级的标签不应相同：%s", a)
	}
	if !strings.HasPrefix(a, "…") {
		t.Errorf("长编号应带省略前缀：%s", a)
	}
}
