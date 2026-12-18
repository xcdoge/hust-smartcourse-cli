package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// CourseItem 课程列表里的一项
type CourseItem struct {
	Index    int    `json:"index"`
	Name     string `json:"name"`
	Teacher  string `json:"teacher"`
	CourseID string `json:"courseId"`
	ClazzID  string `json:"clazzId"`
	CPI      string `json:"cpi"`
}

var (
	reCardStart  = regexp.MustCompile(`<div class="course clearfix`)
	reCardID     = regexp.MustCompile(`id="c_([0-9]+)"`)
	reClazzID    = regexp.MustCompile(`class="clazzId"[^>]*value="([0-9]+)"`)
	rePersonID   = regexp.MustCompile(`class="curPersonId"[^>]*value="([0-9]+)"`)
	reCourseName = regexp.MustCompile(`class="course-name[^"]*"[^>]*>\s*([^<]+)`)
	reTeacher    = regexp.MustCompile(`class="line2 color3"[^>]*>\s*([^<]+)`)
	reStuMiddle  = regexp.MustCompile(`stucoursemiddle\?courseid=([0-9]+)&clazzid=([0-9]+)&cpi=([0-9]+)`)
)

// fetchCourseList 获取当前账号的课程列表。
// 接口是 POST /mooc-ans/visit/courselistdata?courseType=1（courseType=0 会返回空）。
func fetchCourseList(c *Client) ([]CourseItem, error) {
	u := smartOrigin + "/mooc-smartcourse/mooc2-ans/visit/courselistdata?courseType=1"
	_, finalURL, body, err := c.Follow(u, map[string]string{
		"X-Requested-With": "XMLHttpRequest",
		"Referer":          smartOrigin + "/mooc-smartcourse/mooc2-ans/visit/interaction",
	})
	if err != nil {
		return nil, err
	}
	// 会话失效时会被重定向到登出页或统一认证，先判这一条，
	// 否则页面里解析不到卡片，会被误报成「平台页面结构有变」
	if sessionExpired(finalURL) {
		return nil, fmt.Errorf("会话已失效，先执行 hsc login")
	}
	html := string(body)
	if len(html) < 500 {
		return nil, fmt.Errorf("课程列表返回内容过短（%d 字节），可能会话失效", len(html))
	}
	return parseCourseList(html)
}

// parseCourseList 从课程列表页解析出课程项。
// 同一门课可以有多个教学班（courseId 相同、clazzId 不同），
// 按 courseId 去重会丢掉后面的班级，因此按 courseId/clazzId 组合去重。
func parseCourseList(html string) ([]CourseItem, error) {
	var out []CourseItem
	seen := map[string]bool{}

	// 按卡片起始位置切块，每块到下个卡片开头为止
	starts := reCardStart.FindAllStringIndex(html, -1)
	for idx, pos := range starts {
		end := len(html)
		if idx+1 < len(starts) {
			end = starts[idx+1][0]
		}
		block := html[pos[0]:end]
		mm := reCardID.FindStringSubmatch(block)
		if mm == nil {
			continue
		}
		courseID := mm[1]
		item := CourseItem{CourseID: courseID}
		if mm := reClazzID.FindStringSubmatch(block); mm != nil {
			item.ClazzID = mm[1]
		}
		if mm := rePersonID.FindStringSubmatch(block); mm != nil {
			item.CPI = mm[1]
		}
		if mm := reCourseName.FindStringSubmatch(block); mm != nil {
			item.Name = strings.TrimSpace(unescapeHTML(mm[1]))
		}
		if mm := reTeacher.FindStringSubmatch(block); mm != nil {
			item.Teacher = strings.TrimSpace(unescapeHTML(mm[1]))
		}
		if item.ClazzID == "" || item.CPI == "" {
			continue
		}
		// 同一门课可以有多个教学班（courseId 相同、clazzId 不同），
		// 比如同一门课的线下班与线上班，只按 courseId 去重会丢掉后一个
		key := courseID + "/" + item.ClazzID
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}

	// 兜底：卡片结构变了就按链接抓
	if len(out) == 0 {
		for _, m := range reStuMiddle.FindAllStringSubmatch(html, -1) {
			key := m[1] + "/" + m[2]
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, CourseItem{CourseID: m[1], ClazzID: m[2], CPI: m[3]})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("未解析到课程列表，平台页面结构可能有变；请稍后重新执行 hsc init")
	}
	for i := range out {
		out[i].Index = i + 1
	}
	return out, nil
}

// loadCourseList 优先使用缓存，--refresh 时重新获取
func loadCourseList(c *Client, refresh bool) ([]CourseItem, error) {
	if !refresh {
		var cached []CourseItem
		if err := readJSON(statePath("courses.json"), &cached); err == nil && len(cached) > 0 {
			return cached, nil
		}
	}
	list, err := fetchCourseList(c)
	if err != nil {
		return nil, err
	}
	_ = writeJSON(statePath("courses.json"), list)
	return list, nil
}

// switchCourse 按序号切课程：写 target.json，并在快照不匹配时重抓
func switchCourse(c *Client, id int) (Target, error) {
	return switchCourseOpt(c, id)
}

func switchCourseOpt(c *Client, id int) (Target, error) {
	// 序号是按「用户刚看到的列表」算的，缓存可能是旧的（课程增减会改变顺序），
	// 所以切课前先刷新一次；刷新失败才退回缓存。
	list, err := loadCourseList(c, true)
	if err != nil {
		var cached []CourseItem
		if e := readJSON(statePath("courses.json"), &cached); e != nil || len(cached) == 0 {
			return Target{}, err
		}
		logf("列表刷新失败，使用缓存（%d 门）", len(cached))
		list = cached
	}
	if id < 1 || id > len(list) {
		return Target{}, fmt.Errorf("序号 %d 超出范围（共 %d 门课）；执行 hsc init 查看课程列表", id, len(list))
	}
	item := list[id-1]
	t := Target{
		Name:     item.Name,
		CourseID: item.CourseID,
		ClazzID:  item.ClazzID,
		CPI:      item.CPI,
	}
	if err := writeCourseSelection(t); err != nil {
		return t, err
	}
	logf("已切换到 [%d] %s", item.Index, firstNonEmpty(item.Name, item.CourseID))

	// 快照属于其他课程时重新抓取一份
	if _, err := ensureCourseReady(c, t); err != nil {
		return t, fmt.Errorf("切换课程后抓取失败：%w", err)
	}
	return t, nil
}

// writeCourseSelection 是课程选择的统一落盘入口：courseId 或 clazzId 变化时清掉旧课程的
// 测验状态；链接选课、序号选课和 --id 都走这里，避免各入口重复维护一份清理条件。
func writeCourseSelection(t Target) error {
	old, hadOld := loadTargetIfExists()
	if !hadOld || old.CourseID != t.CourseID || old.ClazzID != t.ClazzID {
		clearQuizState()
	}
	return writeJSON(statePath("target.json"), t)
}

// ensureCourseReady 确保当前 target 有对应的课程快照（course.json 与 scan.json）。
// 缺失或属于其他课程时重新抓取一份。
// 按序号选课与按链接选课都走这里，避免两条路径行为不一致。
func ensureCourseReady(c *Client, t Target) (CourseSnapshot, error) {
	var snap CourseSnapshot
	var scan ScanResult
	if readJSON(statePath("course.json"), &snap) == nil && snap.Target.CourseID == t.CourseID &&
		readJSON(statePath("scan.json"), &scan) == nil && scan.CourseID == t.CourseID {
		return snap, nil
	}
	logf("刷新课程…")
	fresh, _, err := refreshCourse(c, t, false)
	if err != nil {
		return CourseSnapshot{}, err
	}
	return *fresh, nil
}

// printCourseList 打印课程列表（按显示宽度对齐，中文算两格）。
// 同一门课有多个教学班时增加「班级」列，用 clazzId 末四位区分。
// study 是学习空间列表里的学分、课时、学习进度，缺失时显示 -。
func printCourseList(list []CourseItem, current Target, study map[string]StudyInfo) {
	nameCount := map[string]int{}
	for _, it := range list {
		if it.Name != "" {
			nameCount[it.Name]++
		}
	}
	showClazz := false
	for _, n := range nameCount {
		if n > 1 {
			showClazz = true
			break
		}
	}

	nameW, teacherW := 8, 6
	for _, it := range list {
		if w := displayWidth(it.Name); w > nameW {
			nameW = w
		}
		if w := displayWidth(it.Teacher); w > teacherW {
			teacherW = w
		}
	}
	if nameW > 40 {
		nameW = 40
	}
	if teacherW > 16 {
		teacherW = 16
	}
	const (
		clazzW    = 8
		creditW   = 6
		hoursW    = 6
		progressW = 6
	)

	hdr := padDisplay("序号", 6) + padDisplay("课程", nameW+2) + padDisplay("教师", teacherW+2)
	if showClazz {
		hdr += padDisplay("班级", clazzW)
	}
	hdr += padDisplay("学分", creditW) + padDisplay("课时", hoursW) + padDisplay("进度", progressW) + "状态"
	fmt.Println(cyan(strings.TrimRight(hdr, " ")))

	for _, it := range list {
		name := it.Name
		if name == "" {
			name = "(未命名 " + it.CourseID + ")"
		}
		line := dim(padDisplay(fmt.Sprint(it.Index), 6)) +
			bold(padDisplay(trimDisplay(name, nameW), nameW+2)) +
			dim(padDisplay(trimDisplay(it.Teacher, teacherW), teacherW+2))
		if showClazz {
			line += dim(padDisplay(clazzLabel(it.ClazzID), clazzW))
		}
		credit, hours, progress := "-", "-", "-"
		if s, ok := study[it.CourseID+"/"+it.ClazzID]; ok {
			if s.Credit != "" {
				credit = s.Credit
			}
			if s.Hours != "" {
				hours = s.Hours
			}
			if s.Known {
				progress = fmt.Sprintf("%d%%", s.Progress)
			}
		}
		line += padDisplay(credit, creditW) + padDisplay(hours, hoursW) + padDisplay(progress, progressW)
		// 必须同时比 clazzId：同一门课的线下班与录播班 courseId 相同
		if it.CourseID == current.CourseID && it.ClazzID == current.ClazzID {
			line += green("← 当前")
		}
		fmt.Println(strings.TrimRight(line, " "))
	}
}

// clazzLabel 取班级编号末四位，便于区分同一门课的不同教学班
func clazzLabel(id string) string {
	if len(id) <= 4 {
		return id
	}
	return "…" + id[len(id)-4:]
}

// displayWidth 估算终端显示宽度：CJK / 全角算 2
func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		if isWideRune(r) {
			w += 2
		} else {
			w++
		}
	}
	return w
}

func isWideRune(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F,
		r >= 0x2E80 && r <= 0xA4CF,
		r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE30 && r <= 0xFE6F,
		r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6:
		return true
	}
	return false
}

// trimDisplay 按显示宽度截断，超长补省略号
func trimDisplay(s string, width int) string {
	if displayWidth(s) <= width {
		return s
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := 1
		if isWideRune(r) {
			rw = 2
		}
		if w+rw > width-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	return b.String() + "…"
}

// padDisplay 右侧补空格到指定显示宽度
func padDisplay(s string, width int) string {
	if w := displayWidth(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

var htmlUnescaper = strings.NewReplacer(
	"&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`,
	"&#39;", "'", "&nbsp;", " ",
)

func unescapeHTML(s string) string { return htmlUnescaper.Replace(s) }

var _ = strconv.Itoa
