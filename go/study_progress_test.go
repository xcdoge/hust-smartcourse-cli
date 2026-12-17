package main

import "testing"

const studyCourseHTML = `
<li class="w_couritem" kcenc="aaa111" ckenc="bbb222" personId="90000000" cid="500000001" classid="1000001" cname="测试课程">
	<dd class="myxueke_dd">学分：2.5 </dd>
	<dd class="myxueke_dd">课时： 40课时 </dd>
</li>
<li class="w_couritem" kcenc="ccc333" ckenc="ddd444" personId="90000000" cid="500000002" classid="1000002">
	<dd class="myxueke_dd">学分：   </dd>
	<dd class="myxueke_dd">课时： 0课时 </dd>
</li>
`

func TestParseStudyCourseList(t *testing.T) {
	items := parseStudyCourseList(studyCourseHTML)
	if len(items) != 2 {
		t.Fatalf("解析出 %d 项，期望 2 项", len(items))
	}
	if items[0].CourseID != "500000001" || items[0].ClazzID != "1000001" {
		t.Errorf("第一项 ID 不对：%+v", items[0])
	}
	if items[0].PersonID != "90000000" {
		t.Errorf("personId = %q", items[0].PersonID)
	}
	// 请求参数 ckenc 取自属性 kcenc，不是 ckenc
	if items[0].CKEnc != "aaa111" {
		t.Errorf("CKEnc 应取 kcenc 属性，实际 %q", items[0].CKEnc)
	}
	if items[0].Credit != "2.5" || items[0].Hours != "40" {
		t.Errorf("学分/课时不对：%q / %q", items[0].Credit, items[0].Hours)
	}
	if items[1].Credit != "" || items[1].Hours != "0" {
		t.Errorf("空学分/0 课时不对：%q / %q", items[1].Credit, items[1].Hours)
	}
}
