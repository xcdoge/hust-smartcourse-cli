package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func mockHTMLResponse(req *http.Request, body string) *http.Response {
	return &http.Response{
		StatusCode:    200,
		Status:        "200 OK",
		Header:        make(http.Header),
		Body:          io.NopCloser(strings.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       req,
	}
}

func TestScanRetriesTransientNetworkError(t *testing.T) {
	oldDir := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = oldDir })

	chapterHTML := `<html><body>
toOld('0','1001')
toOld('1','1002')
</body></html>`

	var mu sync.Mutex
	counts := map[string]int{}
	c := newClient(NewJar())
	c.hc.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case strings.HasSuffix(req.URL.Path, "/studentcourse"):
			return mockHTMLResponse(req, chapterHTML), nil
		case strings.Contains(req.URL.Path, "/knowledge/cards"):
			key := req.URL.Query().Get("knowledgeid") + "/" + req.URL.Query().Get("num")
			mu.Lock()
			counts[key]++
			n := counts[key]
			mu.Unlock()
			if key == "1001/0" && n == 1 {
				return nil, errors.New("dial tcp: connection reset by peer")
			}
			if req.URL.Query().Get("num") == "0" {
				return mockHTMLResponse(req, `mArg = {"defaults":{},"attachments":[]};`), nil
			}
			// num>0 的 tab 本来就没有内容，页面里没有 mArg
			return mockHTMLResponse(req, `<html><body>暂无内容</body></html>`), nil
		}
		return nil, fmt.Errorf("unexpected request: %s", req.URL.String())
	})

	tgt := Target{CourseID: "1000", ClazzID: "2000", CPI: "3000"}
	res, err := scanCourse(c, tgt)
	if err != nil {
		t.Fatalf("scanCourse: %v", err)
	}
	if res.Chapters != 2 {
		t.Fatalf("chapters = %d, want 2", res.Chapters)
	}

	mu.Lock()
	defer mu.Unlock()
	if got := counts["1001/0"]; got != 2 {
		t.Errorf("1001 视频学习材料 tab 断网后应重试一次，实际请求 %d 次", got)
	}
	if got := counts["1002/0"]; got != 1 {
		t.Errorf("1002 视频学习材料 tab 不应被无谓重试，实际请求 %d 次", got)
	}
	if got := counts["1001/1"]; got != 1 {
		t.Errorf("空的练习题 tab 不应重试，实际请求 %d 次", got)
	}
	if got := counts["1001/2"]; got != 0 {
		t.Errorf("遇到空 tab 后应停止该章后续 tab 的抓取，实际 num=2 请求 %d 次", got)
	}
}

func TestCrawlCourseRetriesTransientNetworkError(t *testing.T) {
	oldDir := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = oldDir })

	var mu sync.Mutex
	counts := map[string]int{}
	c := newClient(NewJar())
	c.hc.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case strings.HasSuffix(req.URL.Path, "/studentcourse"):
			return mockHTMLResponse(req, `<html>toOld('0','1001')toOld('1','1002')</html>`), nil
		case strings.Contains(req.URL.Path, "/knowledge/cards"):
			key := req.URL.Query().Get("knowledgeid")
			mu.Lock()
			counts[key]++
			n := counts[key]
			mu.Unlock()
			if key == "1001" && n == 1 {
				return nil, errors.New("dial tcp: connection reset by peer")
			}
			if key == "1001" {
				return mockHTMLResponse(req, `mArg = {"defaults":{},"attachments":[{"type":"video","objectid":"v1","attDuration":600}]};`), nil
			}
			return mockHTMLResponse(req, `mArg = {"defaults":{},"attachments":[]};`), nil
		}
		return nil, fmt.Errorf("unexpected request: %s", req.URL.String())
	})

	snap, err := crawlCourse(c, Target{CourseID: "1000", ClazzID: "2000", CPI: "3000"})
	if err != nil {
		t.Fatalf("crawlCourse: %v", err)
	}
	if len(snap.Videos) != 1 {
		t.Fatalf("videos = %d, want 1", len(snap.Videos))
	}

	mu.Lock()
	defer mu.Unlock()
	if got := counts["1001"]; got != 2 {
		t.Errorf("断网后应重试一次，实际请求 %d 次", got)
	}
	if got := counts["1002"]; got != 1 {
		t.Errorf("正常的章节不应重试，实际请求 %d 次", got)
	}
}
