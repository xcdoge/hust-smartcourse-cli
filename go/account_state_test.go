package main

import (
	"strings"
	"testing"
)

func TestAccountSwitchClearsCourseSelection(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"smartcourse.hust.edu.cn": {"_uid": "111"},
	}); err != nil {
		t.Fatal(err)
	}
	if got := lastAccountUID(); got != "111" {
		t.Fatalf("lastAccountUID = %q", got)
	}
	if !accountChanged("111", "222") || accountChanged("111", "111") {
		t.Error("accountChanged 判断不对")
	}
	for _, n := range []string{"target.json", "courses.json", "course.json", "scan.json", "quizzes.json", "answers.json", "quiz-readable.txt", "qbank.json"} {
		if err := writeJSON(statePath(n), map[string]string{"x": "1"}); err != nil {
			t.Fatal(err)
		}
	}
	clearCourseSelection()
	for _, n := range []string{"target.json", "courses.json", "course.json", "scan.json", "quizzes.json", "answers.json", "quiz-readable.txt"} {
		if fileExists(statePath(n)) {
			t.Errorf("%s 应被清除", n)
		}
	}
	if !fileExists(statePath("qbank.json")) {
		t.Error("qbank 不应被清除")
	}
	rememberAccount("222", "U202600002")
	if got := lastAccountUID(); got != "222" {
		t.Errorf("rememberAccount 后 = %q", got)
	}
	if got := currentAccountUsername(); got != "U202600002" {
		t.Errorf("账号名未随 UID 保存: %q", got)
	}
}

func TestLoadSessionReconcilesAccountOwnership(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("account.json"), accountState{UID: "111", Username: "U202600001"}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"target.json", "courses.json", "quizzes.json", "answers.json", "qbank.json"} {
		if err := writeJSON(statePath(n), map[string]string{"x": "1"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"hust.edu.cn": {"_uid": "111", "uname": "U202600001"},
	}); err != nil {
		t.Fatal(err)
	}
	c := newClient(NewJar())
	if err := loadSession(c); err != nil {
		t.Fatal(err)
	}
	if !fileExists(statePath("target.json")) {
		t.Error("同一账号载入会话不应清除课程状态")
	}

	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"hust.edu.cn": {"_uid": "222", "uname": "U202600002"},
	}); err != nil {
		t.Fatal(err)
	}
	c2 := newClient(NewJar())
	if err := loadSession(c2); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"target.json", "courses.json", "quizzes.json", "answers.json"} {
		if fileExists(statePath(n)) {
			t.Errorf("cookie 变成另一个账号后 %s 应被清除", n)
		}
	}
	if !fileExists(statePath("qbank.json")) {
		t.Error("qbank 不应被清除")
	}
	var a accountState
	if err := readJSON(statePath("account.json"), &a); err != nil {
		t.Fatal(err)
	}
	if a.UID != "222" || a.Username != "U202600002" {
		t.Errorf("account.json 未跟随 cookie: %+v", a)
	}
}

func TestWriteCourseSelectionClearsOldQuizState(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	oldTarget := Target{CourseID: "c1", ClazzID: "z1"}
	if err := writeJSON(statePath("target.json"), oldTarget); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"quizzes.json", "answers.json", "quiz-readable.txt", "qbank.json"} {
		if err := writeJSON(statePath(n), map[string]string{"x": "1"}); err != nil {
			t.Fatal(err)
		}
	}
	newTarget := Target{CourseID: "c1", ClazzID: "z2"}
	if err := writeCourseSelection(newTarget); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"quizzes.json", "answers.json", "quiz-readable.txt"} {
		if fileExists(statePath(n)) {
			t.Errorf("换了 clazzId 后 %s 应被清除", n)
		}
	}
	if !fileExists(statePath("qbank.json")) {
		t.Error("qbank 不应被清除")
	}
	if err := writeJSON(statePath("quizzes.json"), map[string]string{"x": "1"}); err != nil {
		t.Fatal(err)
	}
	if err := writeCourseSelection(newTarget); err != nil {
		t.Fatal(err)
	}
	if !fileExists(statePath("quizzes.json")) {
		t.Error("同一课程重复选择不应清除测验状态")
	}
}

func TestCommitAccountSessionClearsStateAndBindsCredential(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	if err := saveCreds("U202600003", "secret"); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"target.json", "quizzes.json", "qbank.json"} {
		if err := writeJSON(statePath(n), map[string]string{"x": "1"}); err != nil {
			t.Fatal(err)
		}
	}
	j := NewJar()
	j.Restore(map[string]map[string]string{
		"hust.edu.cn": {"_uid": "111", "uname": "U202600003"},
	})
	if !commitAccountSession(j, "222") {
		t.Error("换号应返回 changed=true")
	}
	if fileExists(statePath("target.json")) || fileExists(statePath("quizzes.json")) {
		t.Error("换号后账号绑定的课程状态应被清除")
	}
	if !fileExists(statePath("qbank.json")) {
		t.Error("qbank 不应被清除")
	}
	var a accountState
	if err := readJSON(statePath("account.json"), &a); err != nil {
		t.Fatal(err)
	}
	if a.UID != "111" || a.Username != "U202600003" {
		t.Errorf("account.json 未记录新账号: %+v", a)
	}
	var cf credFile
	if err := readJSON(statePath(encCredFile), &cf); err != nil {
		t.Fatal(err)
	}
	if cf.UID != "111" {
		t.Errorf("登录成功后凭据应绑定到 UID，实际 %q", cf.UID)
	}
}

func TestCredentialMismatchBlocksAutoRelogin(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })
	if err := ensureStateDirs(); err != nil {
		t.Fatal(err)
	}
	if err := saveCreds("202600001", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("account.json"), accountState{UID: "222", Username: "202600002"}); err != nil {
		t.Fatal(err)
	}
	c := newClient(NewJar())
	c.Jar.Restore(map[string]map[string]string{"hust.edu.cn": {"uname": "202600002"}})
	if err := autoRelogin(c); err == nil || !strings.Contains(err.Error(), "另一个账号") {
		t.Fatalf("账号不匹配时不应自动重登: %v", err)
	}
	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"hust.edu.cn": {"uname": "202600002"},
	}); err != nil {
		t.Fatal(err)
	}
	if hasUsableCreds() {
		t.Error("cookie 是另一个账号时不应认为本地凭据可用")
	}
	if err := writeJSON(statePath("cookies.json"), map[string]map[string]string{
		"hust.edu.cn": {"uname": "202600001"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(statePath("account.json"), accountState{UID: "111", Username: "202600001"}); err != nil {
		t.Fatal(err)
	}
	if !hasUsableCreds() {
		t.Error("账号匹配时本地凭据应可用")
	}
	bindCredentialAccount("111", "202600001")
	if err := writeJSON(statePath("account.json"), accountState{UID: "333", Username: "202600001"}); err != nil {
		t.Fatal(err)
	}
	if hasUsableCreds() {
		t.Error("用户名相同但 UID 不一致时不应认为凭据可用")
	}
}
