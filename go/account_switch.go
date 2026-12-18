package main

import (
	"net/url"
	"os"
	"strings"
)

type accountState struct {
	UID      string `json:"uid"`
	Username string `json:"username,omitempty"`
}

// lastAccountUID 先看上次登录记下的 UID；没有记录时退回当前 cookie 的 UID。
func lastAccountUID() string {
	var a accountState
	if readJSON(statePath("account.json"), &a) == nil && a.UID != "" {
		return a.UID
	}
	j := NewJar()
	if j.Load() == nil {
		return j.UID()
	}
	return ""
}

func rememberAccount(uid, username string) {
	if uid == "" && username == "" {
		return
	}
	var a accountState
	_ = readJSON(statePath("account.json"), &a)
	if uid != "" {
		a.UID = uid
	}
	if username != "" {
		a.Username = username
	}
	_ = writeJSON(statePath("account.json"), a)
}

// commitAccountSession 在一个新登录态已经写入 cookie jar 后，统一处理账号身份：
// 换号时清账号绑定状态，记录 UID/账号名，并把可用凭据绑定到 UID。
// 账密/扫码 login 与 cookie import 都走这里，避免某个入口漏掉收尾步骤。
func commitAccountSession(j *Jar, oldUID string) bool {
	newUID := j.UID()
	changed := accountChanged(oldUID, newUID)
	if changed {
		clearCourseSelection()
	}
	username := cookieUsername(j)
	rememberAccount(newUID, username)
	bindCredentialAccount(newUID, username)
	return changed
}

// currentAccountUsername 取当前账号名；优先用登录时记下的值，旧状态退回 cookie 的 uname。
func currentAccountUsername() string {
	var a accountState
	if readJSON(statePath("account.json"), &a) == nil && a.Username != "" {
		return a.Username
	}
	j := NewJar()
	if j.Load() == nil {
		return cookieUsername(j)
	}
	return ""
}

// reconcileAccountFromJar 是账号归属的兜底校验：只要载入了登录态，就确保 account.json
// 与 cookie 的 _uid 一致；发现是另一个账号时清掉账号绑定的状态，避免任何登录入口漏清。
func reconcileAccountFromJar(j *Jar) {
	uid := j.UID()
	if uid == "" {
		return
	}
	var a accountState
	_ = readJSON(statePath("account.json"), &a)
	name := cookieUsername(j)
	if a.UID != "" && a.UID != uid {
		clearCourseSelection()
		_ = writeJSON(statePath("account.json"), accountState{UID: uid, Username: name})
		return
	}
	changed := a.UID != uid
	a.UID = uid
	if name != "" && a.Username != name {
		a.Username = name
		changed = true
	}
	if changed {
		_ = writeJSON(statePath("account.json"), a)
	}
}

func accountChanged(oldUID, newUID string) bool {
	return oldUID != "" && newUID != "" && oldUID != newUID
}

// cookieUsername 从平台 cookie 的 uname 读取当前账号名。
func cookieUsername(j *Jar) string {
	for _, m := range j.Snapshot() {
		v := strings.TrimSpace(m["uname"])
		if v == "" {
			continue
		}
		if u, err := url.QueryUnescape(v); err == nil {
			v = u
		}
		return v
	}
	return ""
}

func sameUsername(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// quizStateFiles 是当前课程测验相关的临时状态；题库 qbank.json 不属于这里。
var quizStateFiles = []string{"quizzes.json", "answers.json", "quiz-readable.txt"}

// clearQuizState 清除当前课程的测验题目、答案与可读副本，题库保留。
func clearQuizState() {
	for _, name := range quizStateFiles {
		_ = os.Remove(statePath(name))
	}
}

// clearCourseSelection 清除与当前账号绑定的课程选择及测验快照，保留全局 qbank。
func clearCourseSelection() {
	for _, name := range []string{"target.json", "courses.json", "course.json", "scan.json"} {
		_ = os.Remove(statePath(name))
	}
	clearQuizState()
}
