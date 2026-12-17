package main

import "testing"

func TestSubmitReasonHidesRawBody(t *testing.T) {
	if got := submitReason(`{"msg":"考试已结束"}`); got != "考试已结束" {
		t.Errorf("应取 msg 字段: %q", got)
	}
	if got := submitReason("<html>500</html>"); got != "平台返回无法解析的内容" {
		t.Errorf("不应输出 HTML 原文: %q", got)
	}
}
