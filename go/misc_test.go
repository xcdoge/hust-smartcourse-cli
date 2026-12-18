package main

import (
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestLoadTargetAndErrors(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	if _, err := loadTarget(); err == nil || !strings.Contains(err.Error(), "未配置课程") {
		t.Errorf("缺 target.json 时应提示未配置课程: %v", err)
	}
	if _, ok := loadTargetIfExists(); ok {
		t.Error("缺文件时 loadTargetIfExists 应返回 false")
	}
	tgt := Target{Name: "测试课程", CourseID: "c1", ClazzID: "z1", CPI: "p1", Enc: "e"}
	if err := writeJSON(statePath("target.json"), tgt); err != nil {
		t.Fatal(err)
	}
	got, err := loadTarget()
	if err != nil || !reflect.DeepEqual(got, tgt) {
		t.Errorf("loadTarget = %+v, %v", got, err)
	}
	if _, ok := loadTargetIfExists(); !ok {
		t.Error("有 target.json 时应返回 true")
	}
	if err := writeJSON(statePath("target.json"), Target{CourseID: "c1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTarget(); err == nil || !strings.Contains(err.Error(), "缺 courseId") {
		t.Errorf("缺字段应报错: %v", err)
	}
	if err := os.WriteFile(statePath("target.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTarget(); err == nil || !strings.Contains(err.Error(), "解析失败") {
		t.Errorf("坏 JSON 应报错: %v", err)
	}
}

func TestSnapshotCourseMismatch(t *testing.T) {
	tgt := Target{CourseID: "c1"}
	if snapshotCourseMismatch("", tgt) {
		t.Error("空 courseId 不应判为不符")
	}
	if snapshotCourseMismatch("c1", tgt) {
		t.Error("同一个 courseId 不应判为不符")
	}
	if !snapshotCourseMismatch("c2", tgt) {
		t.Error("不同的 courseId 应判为不符")
	}
}

func TestJarRoundTripAndPersistence(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	u, _ := url.Parse("https://smartcourse.hust.edu.cn/path")
	j := NewJar()
	j.SetCookies(u, []*http.Cookie{
		{Name: "a", Value: "1"},
		{Name: "b", Value: "2", Domain: ".hust.edu.cn"},
	})
	if j.Count() != 2 {
		t.Fatalf("Count = %d, want 2", j.Count())
	}
	h := j.Header(u.String())
	if !strings.Contains(h, "a=1") || !strings.Contains(h, "b=2") {
		t.Errorf("Header = %q", h)
	}
	if len(j.Cookies(u)) != 2 {
		t.Errorf("Cookies = %d, want 2", len(j.Cookies(u)))
	}

	// 删除已存在的 cookie
	j.SetCookies(u, []*http.Cookie{{Name: "a", MaxAge: -1}})
	if j.Count() != 1 {
		t.Errorf("MaxAge<0 应删除 cookie，Count = %d", j.Count())
	}
	j.SetCookies(u, []*http.Cookie{{Name: "a", Value: "1"}})

	snap := j.Snapshot()
	other := NewJar()
	other.Restore(snap)
	if !reflect.DeepEqual(other.Snapshot(), snap) {
		t.Error("Snapshot/Restore 后应一致")
	}
	if err := j.Save(); err != nil {
		t.Fatal(err)
	}
	loaded := NewJar()
	if err := loaded.Load(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.Snapshot(), snap) {
		t.Error("Save/Load 后应一致")
	}
	if err := j.SaveAs("tmp-cookies.json"); err != nil {
		t.Fatal(err)
	}
	as := NewJar()
	if err := as.LoadAs("tmp-cookies.json"); err != nil {
		t.Fatal(err)
	}
	if as.Count() != j.Count() {
		t.Error("SaveAs/LoadAs 数量应一致")
	}
}

func TestFormattingHelpers(t *testing.T) {
	if got := fmtFloat(1000); got != "1000" {
		t.Errorf("fmtFloat(1000) = %q", got)
	}
	if got := fmtFloat(1000.5); got != "1000.5" {
		t.Errorf("fmtFloat(1000.5) = %q", got)
	}
	if got := fmtFloat(1.23456); got != "1.235" {
		t.Errorf("fmtFloat(1.23456) = %q", got)
	}
	if got := fmtClip(60); got != "0_60" {
		t.Errorf("fmtClip(60) = %q", got)
	}
	if got := fmtAns([]string{"A", "B"}); got != "[A, B]" {
		t.Errorf("fmtAns = %q", got)
	}
	if got := fmtAns("X"); got != "X" {
		t.Errorf("fmtAns = %q", got)
	}
	if max(1, 2) != 2 || max(3, 2) != 3 {
		t.Error("max 结果不对")
	}
	if boolMark(true, "是", "否") != "是" || boolMark(false, "是", "否") != "否" {
		t.Error("boolMark 结果不对")
	}
	if got := joinStrings([]string{"a", "b", "c"}, "、"); got != "a、b、c" {
		t.Errorf("joinStrings = %q", got)
	}
}

func TestIsDocPoint(t *testing.T) {
	if !isDocPoint(ScanRow{Module: "insertdoc"}) || !isDocPoint(ScanRow{Type: "document"}) {
		t.Error("文档任务点识别失败")
	}
	if isDocPoint(ScanRow{Module: "insertvideo", Type: "video"}) {
		t.Error("视频不应被识别为文档任务点")
	}
}

func TestHelpHelpers(t *testing.T) {
	if canonicalHelpName("quit") != "q" || canonicalHelpName("exit") != "q" || canonicalHelpName("play") != "play" {
		t.Error("canonicalHelpName 结果不对")
	}
	if !wantsHelp([]string{"--help"}) || wantsHelp([]string{"--help=1"}) || wantsHelp(nil) {
		t.Error("wantsHelp 结果不对")
	}
	if !printCommandHelp("play") {
		t.Error("play 应有帮助")
	}
	if printCommandHelp("不存在") {
		t.Error("不存在的命令不应有帮助")
	}
	for name := range commandHelp {
		if !printCommandHelp(name) {
			t.Errorf("%s 应有帮助", name)
		}
	}
}

func TestEncodingHelpers(t *testing.T) {
	if got := urlQueryEscape("a b&c"); got != "a+b%26c" {
		t.Errorf("urlQueryEscape = %q", got)
	}
	if got := encodeForm(map[string]string{"a": "1", "b": "x y"}).Encode(); got != "a=1&b=x+y" {
		t.Errorf("encodeForm = %q", got)
	}
}

func TestLoadConfigDefaultsAndBadFile(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	cfg, created, err := loadConfig()
	if err != nil || !created {
		t.Fatalf("首次 loadConfig: created=%v err=%v", created, err)
	}
	if cfg.LLM.BaseURL == "" || cfg.LLM.Model == "" || cfg.LLM.MaxTokens <= 0 ||
		cfg.LLM.TimeoutSeconds <= 0 || cfg.Quiz.DelayMs <= 0 || len(cfg.Quiz.Types) == 0 {
		t.Errorf("默认配置不完整: %+v", cfg)
	}
	if _, created2, err := loadConfig(); err != nil || created2 {
		t.Errorf("第二次 loadConfig 不应再创建: created=%v err=%v", created2, err)
	}
	if err := os.WriteFile(configPath(), []byte("broken = ["), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadConfig(); err == nil || !strings.Contains(err.Error(), "解析失败") {
		t.Errorf("坏 TOML 应报解析失败: %v", err)
	}
}
