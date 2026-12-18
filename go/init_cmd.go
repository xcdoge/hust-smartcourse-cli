package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// cmdInit 选课
//
//	hsc init             列出账号下所有课程
//	hsc init <序号>       选第 N 门课（自动抓结构）
//	hsc init "<课程链接>"  从 URL 解析参数
//	hsc init --refresh   强制重新获取课程列表
func cmdInit(args []string) error {
	refresh := false
	var positional []string
	for _, a := range args {
		if a == "--refresh" {
			refresh = true
			continue
		}
		positional = append(positional, trimQuotes(a))
	}
	if len(positional) > 1 {
		return fmt.Errorf("多余的参数 %q，执行 hsc init --help 查看用法", positional[1])
	}

	c := newClient(NewJar())
	hasSession := loadSession(c) == nil
	oldTarget, hadOldTarget := loadTargetIfExists()

	// ① 带课程链接：直接解析，不需要列表
	if len(positional) > 0 && (strings.HasPrefix(positional[0], "http://") || strings.HasPrefix(positional[0], "https://")) {
		t := targetFromURL(positional[0])
		if t.CourseID == "" || t.ClazzID == "" {
			return fmt.Errorf("链接缺少 courseid / clazzid，请从课程页地址栏复制完整链接")
		}
		if !hadOldTarget || oldTarget.CourseID != t.CourseID || oldTarget.ClazzID != t.ClazzID {
			clearQuizState()
		}
		if err := writeJSON(statePath("target.json"), t); err != nil {
			return err
		}
		outf("已选择课程：courseId=%s，clazzId=%s，cpi=%s", t.CourseID, t.ClazzID, firstNonEmpty(t.CPI, "-"))
		// 与按序号选课保持一致：选课后立即抓取结构，以免用户还需手动执行一条命令
		if !hasSession {
			fmt.Println()
			outln("未登录，先执行 hsc login 再抓取课程结构")
			return nil
		}
		if _, err := ensureCourseReady(c, t); err != nil {
			return fmt.Errorf("抓取课程结构失败：%w", err)
		}
		return nil
	}

	// ② 带序号：切课程
	if len(positional) > 0 {
		n, err := strconv.Atoi(positional[0])
		if err != nil {
			return fmt.Errorf("参数 %q 既不是序号也不是课程链接；执行 hsc init 查看课程序号", positional[0])
		}
		if !hasSession {
			return fmt.Errorf("未登录，请先执行 hsc login")
		}
		_, err = switchCourseOpt(c, n)
		return err
	}

	// ③ 无参数：列课程
	if !hasSession {
		return fmt.Errorf("未登录，请先执行 hsc login")
	}
	// 列表必须实时获取：缓存中的顺序可能已经变化（退课/加课），
	// 而紧接着的 `init <序号>` 会刷新，两边不一致就会切错课
	list, err := loadCourseList(c, true)
	if err != nil {
		return err
	}
	_ = refresh
	cur, _ := loadTargetIfExists()
	study, serr := fetchStudyInfos(c)
	if serr != nil {
		logWarn("学分/课时/学习进度获取失败：%v", serr)
	}
	outf("共 %d 门课程", len(list))
	fmt.Println()
	printCourseList(list, cur, study)
	fmt.Println()
	outln("选课: hsc init <序号>    重新获取课程列表: hsc init --refresh")
	return nil
}

// targetFromURL 从课程链接里抠出参数
func targetFromURL(raw string) Target {
	t := Target{}
	u, err := url.Parse(raw)
	if err != nil {
		return t
	}
	q := u.Query()
	t.CourseID = firstNonEmpty(q.Get("courseid"), q.Get("courseId"))
	t.ClazzID = firstNonEmpty(q.Get("clazzid"), q.Get("clazzId"))
	t.CPI = q.Get("cpi")
	t.Enc = q.Get("enc")
	return t
}

// resolvePlayTarget 处理 --id：给了就切课程，没给就用现有 target
func resolvePlayTarget(c *Client, id int) (Target, error) {
	if id > 0 {
		return switchCourse(c, id)
	}
	return loadTarget()
}
