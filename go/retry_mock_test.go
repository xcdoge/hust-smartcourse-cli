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

func TestRefreshRetriesTransientNetworkError(t *testing.T) {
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
			kid := req.URL.Query().Get("knowledgeid")
			num := req.URL.Query().Get("num")
			key := kid + "/" + num
			mu.Lock()
			counts[key]++
			n := counts[key]
			mu.Unlock()
			if key == "1001/0" && n == 1 {
				return nil, errors.New("dial tcp: connection reset by peer")
			}
			if num == "0" {
				return mockHTMLResponse(req, fmt.Sprintf(
					`mArg = {"defaults":{"reportUrl":"https://x/report"},"attachments":[{"type":"video","objectid":"v-%s","attDuration":600}]};`, kid)), nil
			}
			// num>0 的 tab 本来就没有内容，页面里没有 mArg
			return mockHTMLResponse(req, `<html><body>暂无内容</body></html>`), nil
		}
		return nil, fmt.Errorf("unexpected request: %s", req.URL.String())
	})

	tgt := Target{CourseID: "1000", ClazzID: "2000", CPI: "3000"}
	snap, res, err := refreshCourse(c, tgt, false)
	if err != nil {
		t.Fatalf("refreshCourse: %v", err)
	}
	if res.Chapters != 2 {
		t.Fatalf("chapters = %d, want 2", res.Chapters)
	}
	if len(snap.Videos) != 2 || snap.ReportURL != "https://x/report" {
		t.Errorf("视频快照应由同一次扫描生成: videos=%d reportUrl=%q", len(snap.Videos), snap.ReportURL)
	}

	mu.Lock()
	defer mu.Unlock()
	if got := counts["1001/0"]; got != 2 {
		t.Errorf("1001 学习材料 tab 断网后应重试一次，实际请求 %d 次", got)
	}
	if got := counts["1002/0"]; got != 1 {
		t.Errorf("1002 学习材料 tab 不应被无谓重试，实际请求 %d 次", got)
	}
	if got := counts["1001/1"]; got != 3 {
		t.Errorf("空的练习题 tab 应快速重试两次（不睡眠），实际请求 %d 次", got)
	}
	if got := counts["1001/2"]; got != 0 {
		t.Errorf("遇到空 tab 后应停止该章后续 tab 的抓取，实际 num=2 请求 %d 次", got)
	}
}

func TestRefreshIncludesWorksFromPracticeTab(t *testing.T) {
	oldDir := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = oldDir })

	var mu sync.Mutex
	counts := map[string]int{}
	c := newClient(NewJar())
	c.hc.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case strings.HasSuffix(req.URL.Path, "/studentcourse"):
			return mockHTMLResponse(req, `<html>toOld('0','2001')</html>`), nil
		case strings.Contains(req.URL.Path, "/knowledge/cards"):
			num := req.URL.Query().Get("num")
			mu.Lock()
			counts[num]++
			mu.Unlock()
			switch num {
			case "0":
				return mockHTMLResponse(req, `mArg = {"defaults":{"reportUrl":"https://x/report"},"attachments":[{"type":"video","objectid":"v1","attDuration":600,"isPassed":true,"property":{"name":"视频一"}}]};`), nil
			case "1":
				return mockHTMLResponse(req, `mArg = {"defaults":{},"attachments":[{"type":"workid","jobid":"j1","enc":"e1","property":{"module":"work","title":"练习一","workid":"w1","worktype":"0"}}]};`), nil
			}
			return mockHTMLResponse(req, `<html>no mArg</html>`), nil
		}
		return nil, fmt.Errorf("unexpected request: %s", req.URL.String())
	})

	snap, res, err := refreshCourse(c, Target{CourseID: "1000", ClazzID: "2000", CPI: "3000"}, false)
	if err != nil {
		t.Fatalf("refreshCourse: %v", err)
	}
	if len(snap.Videos) != 1 || len(snap.Works) != 1 {
		t.Fatalf("快照应同时包含视频与练习题: videos=%d works=%d", len(snap.Videos), len(snap.Works))
	}
	if snap.Works[0].WorkID != "w1" || snap.Works[0].Page != 1 {
		t.Errorf("练习题快照字段不对: %+v", snap.Works[0])
	}
	if len(res.Rows) != 2 || res.Types["work/workid"] != 1 {
		t.Errorf("扫描行应包含视频和练习题: %+v", res.Types)
	}
	if counts["0"] != 1 || counts["1"] != 1 || counts["2"] != 3 {
		t.Errorf("应扫描到 num=2 的空页为止（空页快速确认 3 次）: %v", counts)
	}
}
