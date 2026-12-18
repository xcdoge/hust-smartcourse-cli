package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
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

func TestRefreshStopsOnSessionExpired(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	c := newClient(NewJar())
	var mu sync.Mutex
	cardRequests := 0
	c.hc.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if strings.HasSuffix(req.URL.Path, "/studentcourse") {
			return mockHTMLResponse(req, `<html>toOld('0','1001')</html>`), nil
		}
		if strings.Contains(req.URL.Path, "/knowledge/cards") {
			mu.Lock()
			cardRequests++
			mu.Unlock()
			r := mockHTMLResponse(req, "登录页")
			r.StatusCode = http.StatusFound
			r.Header.Set("Location", "https://pass.hust.edu.cn/cas/login")
			return r, nil
		}
		return mockHTMLResponse(req, "登录页"), nil
	})
	_, _, err := refreshCourse(c, Target{CourseID: "c1", ClazzID: "z1", CPI: "p1"}, false)
	if !errors.Is(err, errSessionExpired) {
		t.Fatalf("章节抓取途中会话失效应返回 errSessionExpired: %v", err)
	}
	mu.Lock()
	n := cardRequests
	mu.Unlock()
	if n != 1 {
		t.Errorf("会话失效的 tab 不应重试，实际请求 %d 次", n)
	}
	if fileExists(statePath("course.json")) {
		t.Error("会话失效时不应保存部分课程快照")
	}
}
