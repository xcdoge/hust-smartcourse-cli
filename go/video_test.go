package main

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestPlayTimeSeconds(t *testing.T) {
	cases := []struct {
		name     string
		playTime float64
		duration int
		want     float64
	}{
		{"未观看", 0, 351, 0},
		{"毫秒：349000 = 349 秒", 349000, 351, 349},
		{"秒：已经是秒就别再除", 100, 351, 100},
		{"毫秒小值：2000 = 2 秒", 2000, 60, 2},
		{"无时长信息时按秒处理", 50, 0, 50},
	}
	for _, c := range cases {
		got := playTimeSeconds(VideoPoint{PlayTime: c.playTime, AttDuration: c.duration})
		if got != c.want {
			t.Errorf("%s: playTimeSeconds(%v, %d) = %v, 期望 %v", c.name, c.playTime, c.duration, got, c.want)
		}
	}
}

func TestReportCarriesIsDrag(t *testing.T) {
	for _, drag := range []int{0, 4} {
		t.Run(strconv.Itoa(drag), func(t *testing.T) {
			var got string
			j := NewJar()
			host, _ := url.Parse("https://example.com")
			j.SetCookies(host, []*http.Cookie{{Name: "_uid", Value: "123"}})
			c := newClient(j)
			c.hc.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				got = req.URL.Query().Get("isdrag")
				return mockHTMLResponse(req, `{"isPassed":false}`), nil
			})
			st := &videoStatus{Duration: 10, DToken: "tok", ReportURL: "https://example.com/report"}
			if _, err := report(c, Target{ClazzID: "c"}, VideoPoint{ObjectID: "o", JobID: "j", AttDuration: 10}, st, 5, 10, 1, drag); err != nil {
				t.Fatal(err)
			}
			if got != strconv.Itoa(drag) {
				t.Fatalf("isdrag=%q, 期望 %d", got, drag)
			}
		})
	}
}

func TestTryFastPassSendsStartAndEnd(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := os.MkdirAll(filepath.Join(stateDir, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	j := NewJar()
	host, _ := url.Parse("https://example.com")
	j.SetCookies(host, []*http.Cookie{{Name: "_uid", Value: "123"}})
	c := newClient(j)
	var times, drags []string
	c.hc.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		q := req.URL.Query()
		times = append(times, q.Get("playingTime"))
		drags = append(drags, q.Get("isdrag"))
		passed := q.Get("playingTime") == "10" && q.Get("isdrag") == "4"
		return mockHTMLResponse(req, `{"isPassed":`+strconv.FormatBool(passed)+`}`), nil
	})
	st := &videoStatus{Duration: 10, DToken: "tok", ReportURL: "https://example.com/report"}
	v := VideoPoint{ObjectID: "o", JobID: "j", AttDuration: 10, OtherInfo: "rt_1"}
	passed, err := tryFastPass(c, Target{ClazzID: "c"}, v, st, 10, 8, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if !passed {
		t.Fatal("终点报 duration 后应通过")
	}
	if len(times) != 2 || times[0] != "0" || times[1] != "10" {
		t.Errorf("应先报起点再报终点，playingTime=%v", times)
	}
	if len(drags) != 2 || drags[0] != "4" || drags[1] != "4" {
		t.Errorf("两次都应为 isdrag=4，isdrag=%v", drags)
	}
}

func TestValidateSlowOnlyFlags(t *testing.T) {
	if err := validateSlowOnlyFlags([]string{"--speed=5", "--tick=10"}, false); err == nil {
		t.Fatal("未指定 --slow 时 --speed/--tick 应报错")
	}
	if err := validateSlowOnlyFlags([]string{"--speed=5", "--tick=10", "--slow"}, true); err != nil {
		t.Errorf("与 --slow 同用应允许：%v", err)
	}
	if err := validateSlowOnlyFlags([]string{"--limit=1"}, false); err != nil {
		t.Errorf("无关选项不应报错：%v", err)
	}
}
