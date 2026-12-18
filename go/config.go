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

type stateScope uint8

const (
	// stateScopeAuth 是登录流程的临时文件；换号/换课都不自动清。
	stateScopeAuth stateScope = iota
	// stateScopeGlobal 是跨账号共享的数据（题库、配置、日志）。
	stateScopeGlobal
	// stateScopeAccount 属于当前账号（选课与课程快照）。
	stateScopeAccount
	// stateScopeCourse 属于当前课程的测验状态。
	stateScopeCourse
)

type stateFileSpec struct {
	Dir   string
	Scope stateScope
}

// state/ 下按用途分子目录，避免十几个文件平铺在一起。
// Scope 是唯一清理依据：换号清 Account+Course，换课清 Course；不要再手写文件名清单。
var stateLayout = map[string]stateFileSpec{
	"cookies.json":           {Dir: "auth", Scope: stateScopeAuth},
	"account.json":           {Dir: "auth", Scope: stateScopeAuth},
	"cred.enc.json":          {Dir: "auth", Scope: stateScopeAuth},
	"cred.txt":               {Dir: "auth", Scope: stateScopeAuth},
	"visitor.json":           {Dir: "auth", Scope: stateScopeAuth},
	"login-qr.png":           {Dir: "auth", Scope: stateScopeAuth},
	"login-2fa.json":         {Dir: "auth", Scope: stateScopeAuth},
	"login-2fa-cookies.json": {Dir: "auth", Scope: stateScopeAuth},
	"login-captcha.gif":      {Dir: "auth", Scope: stateScopeAuth},
	"login-captcha.png":      {Dir: "auth", Scope: stateScopeAuth},
	"target.json":            {Dir: "course", Scope: stateScopeAccount},
	"courses.json":           {Dir: "course", Scope: stateScopeAccount},
	"course.json":            {Dir: "course", Scope: stateScopeAccount},
	"scan.json":              {Dir: "course", Scope: stateScopeAccount},
	"quizzes.json":           {Dir: "quiz", Scope: stateScopeCourse},
	"answers.json":           {Dir: "quiz", Scope: stateScopeCourse},
	"qbank.json":             {Dir: "quiz", Scope: stateScopeGlobal},
	"quiz-readable.txt":      {Dir: "quiz", Scope: stateScopeCourse},
	"play.log":               {Dir: "logs", Scope: stateScopeGlobal},
	"gcli.log":               {Dir: "logs", Scope: stateScopeGlobal},
	"config.toml":            {Dir: "", Scope: stateScopeGlobal},
}

// ensureStateDirs 创建布局中声明的所有状态子目录。
// 这一步独立于迁移逻辑，确保全新安装也能直接写入子目录。
func ensureStateDirs() error {
	seen := map[string]bool{}
	for _, spec := range stateLayout {
		if spec.Dir == "" || seen[spec.Dir] {
			continue
		}
		seen[spec.Dir] = true
		if err := os.MkdirAll(filepath.Join(stateDir, spec.Dir), 0o755); err != nil {
			return fmt.Errorf("创建状态目录 %s 失败：%w", spec.Dir, err)
		}
	}
	return nil
}

// migrateState 把旧的平铺文件搬进子目录；已经在新位置的跳过
func migrateState() error {
	for name, spec := range stateLayout {
		if spec.Dir == "" {
			continue
		}
		oldPath := filepath.Join(stateDir, name)
		newPath := filepath.Join(stateDir, spec.Dir, name)
		if !fileExists(oldPath) || fileExists(newPath) {
			continue
		}
		if err := os.MkdirAll(filepath.Join(stateDir, spec.Dir), 0o755); err != nil {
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
		if spec, ok := stateLayout[parts[0]]; ok && spec.Dir != "" {
			return filepath.Join(stateDir, spec.Dir, parts[0])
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
