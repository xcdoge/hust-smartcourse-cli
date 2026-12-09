package main

import (
	"errors"
	"testing"
)

func TestDocStatus(t *testing.T) {
	cases := []struct {
		body string
		err  error
		want string
	}{
		{`{"msg":"考核点已经完成","status":1}`, nil, "already"},
		{`{"msg":"已完成","status":1}`, nil, "already"},
		{`{"msg":"操作成功","status":1}`, nil, "done"},
		{`{"msg":"参数错误","status":0}`, nil, "fail"},
		{``, errors.New("timeout"), "fail"},
	}
	for _, c := range cases {
		if got := docStatus(c.err, c.body); got != c.want {
			t.Errorf("docStatus(%q) = %s, want %s", c.body, got, c.want)
		}
	}
}

func TestDocMsgFallback(t *testing.T) {
	if got := docMsg(`{"msg":"考核点已经完成"}`); got != "考核点已经完成" {
		t.Errorf("取 msg 失败: %q", got)
	}
	if got := docMsg("<html>500</html>"); got == "" || got[0] != '<' {
		t.Errorf("非 JSON 时应退回原文: %q", got)
	}
}
