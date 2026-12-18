package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	smartOrigin = "https://smartcourse.hust.edu.cn"
	casOrigin   = "https://pass.hust.edu.cn"
	casURL      = casOrigin + "/cas"
	ssoService  = "http://smartcourse.hust.edu.cn/fyportal-smartcourse/sso/hust"
	userAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36"
)

// Target 对应 state/target.json
type Target struct {
	Name     string `json:"name"`
	CourseID string `json:"courseId"`
	ClazzID  string `json:"clazzId"`
	CPI      string `json:"cpi"`
	Enc      string `json:"enc"`
}

var (
	rootDir  string
	stateDir string
)

func initPaths() error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	rootDir = wd
	stateDir = filepath.Join(wd, "state")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return err
	}
	if err := migrateState(); err != nil {
		return err
	}
	return ensureStateDirs()
}

// state/ 下按用途分子目录，避免十几个文件平铺在一起
var stateLayout = map[string]string{
	"cookies.json":           "auth",
	"account.json":           "auth",
	"cred.enc.json":          "auth",
	"cred.txt":               "auth",
	"visitor.json":           "auth",
	"login-qr.png":           "auth",
	"login-2fa.json":         "auth",
	"login-2fa-cookies.json": "auth",
	"login-captcha.gif":      "auth",
	"login-captcha.png":      "auth",
	"target.json":            "course",
	"courses.json":           "course",
	"course.json":            "course",
	"scan.json":              "course",
	"quizzes.json":           "quiz",
	"answers.json":           "quiz",
	"qbank.json":             "quiz",
	"quiz-readable.txt":      "quiz",
	"play.log":               "logs",
	"gcli.log":               "logs",
	"config.toml":            "", // 全局配置留在顶层
}

// ensureStateDirs 创建布局中声明的所有状态子目录。
// 这一步独立于迁移逻辑，确保全新安装也能直接写入子目录。
func ensureStateDirs() error {
	seen := map[string]bool{}
	for _, sub := range stateLayout {
		if sub == "" || seen[sub] {
			continue
		}
		seen[sub] = true
		if err := os.MkdirAll(filepath.Join(stateDir, sub), 0o755); err != nil {
			return fmt.Errorf("创建状态目录 %s 失败：%w", sub, err)
		}
	}
	return nil
}

// migrateState 把旧的平铺文件搬进子目录；已经在新位置的跳过
func migrateState() error {
	for name, sub := range stateLayout {
		if sub == "" {
			continue
		}
		oldPath := filepath.Join(stateDir, name)
		newPath := filepath.Join(stateDir, sub, name)
		if !fileExists(oldPath) || fileExists(newPath) {
			continue
		}
		if err := os.MkdirAll(filepath.Join(stateDir, sub), 0o755); err != nil {
			return err
		}
		if err := os.Rename(oldPath, newPath); err != nil {
			return err
		}
	}
	return nil
}

func statePath(parts ...string) string {
	if len(parts) == 1 {
		if sub, ok := stateLayout[parts[0]]; ok && sub != "" {
			return filepath.Join(stateDir, sub, parts[0])
		}
	}
	return filepath.Join(append([]string{stateDir}, parts...)...)
}

// snapshotCourseMismatch 判断快照是否属于另一门课。
// 快照里没记 courseId 时视为未知，不判为不符。
func snapshotCourseMismatch(snapCourseID string, t Target) bool {
	return snapCourseID != "" && snapCourseID != t.CourseID
}

// loadTargetIfExists 允许没有 target.json（登录阶段不需要课程配置）
func loadTargetIfExists() (Target, bool) {
	t, err := loadTarget()
	if err != nil {
		return Target{}, false
	}
	return t, true
}

func loadTarget() (Target, error) {
	var t Target
	b, err := os.ReadFile(statePath("target.json"))
	if err != nil {
		return t, fmt.Errorf("未配置课程，请执行 hsc init \"<课程链接>\"")
	}
	if err := json.Unmarshal(b, &t); err != nil {
		return t, fmt.Errorf("课程配置解析失败：%w；请重新执行 hsc init <序号>", err)
	}
	if t.CourseID == "" || t.ClazzID == "" {
		return t, fmt.Errorf("课程配置缺 courseId / clazzId，重新执行 hsc init <序号>")
	}
	return t, nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, b, 0o600)
}

// writeFileAtomic 把内容写到同目录的临时文件，落盘后改名覆盖目标。
// 这样中途被打断也不会留下半截 JSON，权限统一为 0600。
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	renamed := false
	defer func() {
		if !renamed {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(perm); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	renamed = true
	return nil
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
