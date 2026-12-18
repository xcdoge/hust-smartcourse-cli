package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestFollowCheckedMapsLoginRedirect(t *testing.T) {
	c := newClient(NewJar())
	first := true
	c.hc.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		resp := mockHTMLResponse(req, "登录页")
		if first {
			first = false
			resp.StatusCode = http.StatusFound
			resp.Header.Set("Location", "https://pass.hust.edu.cn/cas/login")
			resp.Body = io.NopCloser(strings.NewReader(""))
		}
		return resp, nil
	})
	if _, err := followChecked(c, "https://smartcourse.hust.edu.cn/page", nil); !errors.Is(err, errSessionExpired) {
		t.Fatalf("被重定向到登录页时应返回 errSessionExpired: %v", err)
	}
}
