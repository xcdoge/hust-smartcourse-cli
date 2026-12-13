package main

import (
	"strings"
	"testing"
)

func single(t *testing.T, text string) map[string]string {
	t.Helper()
	got, err := parseCookieText(text)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(got) != 1 {
		t.Fatalf("应只有一个域名分组，实际 %d 个", len(got))
	}
	for _, kv := range got {
		return kv
	}
	return nil
}

func TestParseCookiePlainKV(t *testing.T) {
	kv := single(t, "  _uid=12345; fid=678; _d=abc==")
	if kv["_uid"] != "12345" || kv["fid"] != "678" || kv["_d"] != "abc==" {
		t.Errorf("解析结果不对：%v", kv)
	}
}

func TestParseCookieHeaderPrefix(t *testing.T) {
	// 复制 Cookie 请求头时的常见前缀要去掉
	kv := single(t, "Cookie: _uid=1; fid=2")
	if kv["_uid"] != "1" {
		t.Errorf("Cookie: 前缀没有去掉：%v", kv)
	}
}

func TestParseCookieSkipsAttributes(t *testing.T) {
	// path / domain / expires 这些属性不是 cookie
	kv := single(t, "_uid=1; path=/; domain=.hust.edu.cn; expires=Wed; secure")
	if len(kv) != 1 || kv["_uid"] != "1" {
		t.Errorf("属性字段应被过滤，实际 %v", kv)
	}
}

func TestParseCookieNewlineSeparated(t *testing.T) {
	kv := single(t, "_uid=1\nfid=2\n_d=3")
	if kv["_uid"] != "1" || kv["fid"] != "2" || kv["_d"] != "3" {
		t.Errorf("换行分隔解析失败：%v", kv)
	}
}

func TestParseCookieTSV(t *testing.T) {
	// DevTools 应用面板复制出来的表格
	tsv := "Name\tValue\tDomain\n_uid\t123\t.hust.edu.cn\nfid\t456\t.hust.edu.cn"
	kv := single(t, tsv)
	if kv["_uid"] != "123" || kv["fid"] != "456" {
		t.Errorf("TSV 解析失败：%v", kv)
	}
	if _, ok := kv["Name"]; ok {
		t.Error("表头不应被当成 cookie")
	}
}

func TestParseCookieJSONFlat(t *testing.T) {
	kv := single(t, `{"_uid":"1","fid":"2"}`)
	if kv["_uid"] != "1" || kv["fid"] != "2" {
		t.Errorf("扁平 JSON 解析失败：%v", kv)
	}
}

func TestParseCookieJSONByHost(t *testing.T) {
	got, err := parseCookieText(`{"smartcourse.hust.edu.cn":{"_uid":"1"},"pass.hust.edu.cn":{"CASTGC":"x"}}`)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(got) != 2 {
		t.Fatalf("应有两个域名分组，实际 %d 个", len(got))
	}
	if got["smartcourse.hust.edu.cn"]["_uid"] != "1" {
		t.Errorf("业务域名解析错误：%v", got)
	}
	if got["pass.hust.edu.cn"]["CASTGC"] != "x" {
		t.Errorf("认证域名解析错误：%v", got)
	}
}

func TestParseCookieCurl(t *testing.T) {
	// DevTools 的 Copy as cURL 只取 cookie 头
	curl := `curl 'https://smartcourse.hust.edu.cn/x' -H 'cookie: _uid=1; fid=2' -H 'accept: */*'`
	kv := single(t, curl)
	if kv["_uid"] != "1" || kv["fid"] != "2" {
		t.Errorf("cURL 解析失败：%v", kv)
	}
	if _, ok := kv["accept"]; ok {
		t.Error("只应取 cookie 头，不该带其他请求头")
	}
}

func TestParseCookieCurlWithoutCookie(t *testing.T) {
	_, err := parseCookieText(`curl 'https://x' -H 'accept: */*'`)
	if err == nil || !strings.Contains(err.Error(), "cookie") {
		t.Errorf("缺少 cookie 头时应报错，实际 %v", err)
	}
}

func TestParseCookieEmpty(t *testing.T) {
	if _, err := parseCookieText("   \n\t "); err == nil {
		t.Error("空内容应报错")
	}
}

func TestParseCookieGarbage(t *testing.T) {
	if _, err := parseCookieText("这不是 cookie 内容"); err == nil {
		t.Error("无法解析的内容应报错")
	}
}

func TestParseCookieValueWithEquals(t *testing.T) {
	// base64 或 JWT 类值里常有 =
	kv := single(t, "_d=YWJj==")
	if kv["_d"] != "YWJj==" {
		t.Errorf("值里的 = 应保留，实际 %q", kv["_d"])
	}
}

func TestMergeCookieMapsKeepsOtherHosts(t *testing.T) {
	old := map[string]map[string]string{
		"hust.edu.cn": {"_uid": "1"},
	}
	add := map[string]map[string]string{
		"smartcourse.hust.edu.cn": {"JSESSIONID": "a"},
	}
	got := mergeCookieMaps(old, add)
	if len(got) != 2 {
		t.Fatalf("应保留两个域名，实际 %d 个", len(got))
	}
	if got["hust.edu.cn"]["_uid"] != "1" {
		t.Error("旧域名被丢了")
	}
	if got["smartcourse.hust.edu.cn"]["JSESSIONID"] != "a" {
		t.Error("新域名没写进去")
	}
}

func TestMergeCookieMapsOverridesSameKey(t *testing.T) {
	old := map[string]map[string]string{"hust.edu.cn": {"_uid": "old", "fid": "keep"}}
	add := map[string]map[string]string{"hust.edu.cn": {"_uid": "new"}}
	got := mergeCookieMaps(old, add)
	if got["hust.edu.cn"]["_uid"] != "new" {
		t.Errorf("同名字段应以新值为准，实际 %q", got["hust.edu.cn"]["_uid"])
	}
	if got["hust.edu.cn"]["fid"] != "keep" {
		t.Error("同域名下其他字段应保留")
	}
}

func TestMergeCookieMapsEmptyOld(t *testing.T) {
	add := map[string]map[string]string{"a": {"k": "v"}}
	got := mergeCookieMaps(nil, add)
	if got["a"]["k"] != "v" {
		t.Error("空旧值时结果应等于新增内容")
	}
}

func TestGroupCookieByHost(t *testing.T) {
	kv := map[string]string{
		"CASTGC":       "cas-ticket", // 认证域
		"Language":     "zh_CN",      // 认证域
		"1731UID":      "123",        // hust 域
		"_uid":         "456",        // hust 域
		"p_auth_token": "tok",        // hust 域
		"JSESSIONID":   "sess",       // 课程平台
		"cdmhsession":  "cdmh",       // 课程平台
		"fanyamoocs":   "fanya",      // 课程平台
	}
	got := groupCookieByHost(kv)

	if got[hostPass]["CASTGC"] != "cas-ticket" {
		t.Errorf("CASTGC 应归到 %s，实际分组：%v", hostPass, got)
	}
	if got[hostPass]["Language"] != "zh_CN" {
		t.Errorf("Language 应归到 %s", hostPass)
	}
	for _, k := range []string{"1731UID", "_uid", "p_auth_token"} {
		if got[hostHust][k] == "" {
			t.Errorf("%s 应归到 %s，实际分组：%v", k, hostHust, got)
		}
	}
	for _, k := range []string{"JSESSIONID", "cdmhsession", "fanyamoocs"} {
		if got[hostSmartCourse][k] == "" {
			t.Errorf("%s 应归到 %s", k, hostSmartCourse)
		}
	}
}

func TestGroupCookieByHostTotals(t *testing.T) {
	// 分组不能丢字段
	kv := map[string]string{
		"CASTGC": "a", "1731UID": "b", "_uid": "c", "JSESSIONID": "d", "unknown_key": "e",
	}
	got := groupCookieByHost(kv)
	total := 0
	for _, m := range got {
		total += len(m)
	}
	if total != len(kv) {
		t.Errorf("分组后共 %d 个，原 %d 个，有字段丢失", total, len(kv))
	}
	// 未知字段归课程平台
	if got[hostSmartCourse]["unknown_key"] != "e" {
		t.Error("未知字段应归到课程平台域")
	}
}
