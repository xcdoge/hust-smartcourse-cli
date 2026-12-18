package main

import "os"

type accountState struct {
	UID string `json:"uid"`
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

func rememberAccountUID(uid string) {
	if uid != "" {
		_ = writeJSON(statePath("account.json"), accountState{UID: uid})
	}
}

func accountChanged(oldUID, newUID string) bool {
	return oldUID != "" && newUID != "" && oldUID != newUID
}

// clearQuizState 清除当前课程的测验题目、答案与可读副本，题库保留。
func clearQuizState() {
	for _, name := range []string{"quizzes.json", "answers.json", "quiz-readable.txt"} {
		_ = os.Remove(statePath(name))
	}
}

// clearCourseSelection 清除与当前账号绑定的课程选择及测验快照，保留全局 qbank。
func clearCourseSelection() {
	for _, name := range []string{
		"target.json", "courses.json", "course.json", "scan.json",
		"quizzes.json", "answers.json", "quiz-readable.txt",
	} {
		_ = os.Remove(statePath(name))
	}
}
