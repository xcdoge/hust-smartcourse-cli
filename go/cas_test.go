package main

import "testing"

func TestExtractHiddenHandlesNestedTags(t *testing.T) {
	html := `<div class="x"><p id="errormsghide">验证码已发送到您的<span>手机</span>，请查收</p></div>`
	got := extractHidden(html, "errormsghide")
	want := "验证码已发送到您的手机，请查收"
	if got != want {
		t.Errorf("extractHidden = %q, want %q", got, want)
	}
}

func TestExtractHiddenStopsAtOwnClosingTag(t *testing.T) {
	html := `<div id="errormsghide">验证码错误<br>请重试</div><div>其他内容</div>`
	got := extractHidden(html, "errormsghide")
	want := "验证码错误请重试"
	if got != want {
		t.Errorf("extractHidden = %q, want %q", got, want)
	}
}
