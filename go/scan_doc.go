package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

type ScanRow struct {
	Chapter     string `json:"chapter"`
	ChapterName string `json:"chapterTitle"`
	Page        int    `json:"page"`
	PageTitle   string `json:"pageTitle"`
	Module      string `json:"module"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	JobID       string `json:"jobid"`
	WorkID      string `json:"workid"`
	ObjectID    string `json:"objectId"`
	Enc         string `json:"enc"`
	JToken      string `json:"jtoken"`
	OtherInfo   string `json:"otherInfo"`
	AttDuration int    `json:"attDuration"`
	IsPassed    bool   `json:"isPassed"`
}

type ScanResult struct {
	CourseID  string         `json:"courseId"`
	Chapters  int            `json:"chapters"`
	Types     map[string]int `json:"typeCount"`
	Rows      []ScanRow      `json:"rows"`
	TaskDone  int            `json:"taskDone"`  // 已完成任务点，取自章节页顶部
	TaskTotal int            `json:"taskTotal"` // 任务点总数
}

// reTaskPointProgress 匹配章节页顶部的「已完成任务点: <span>6</span>/8」。
var reTaskPointProgress = regexp.MustCompile(`已完成任务点[:：]\s*(?:<span[^>]*>\s*)?(\d+)\s*(?:</span>\s*)?/\s*(\d+)`)

// parseTaskPointProgress 解析平台在章节页上计算的「已完成任务点数」。
// 按任务点个数计算，章节测验同样计入；仅看视频的 isPassed 会遗漏测验。
func parseTaskPointProgress(html string) (done, total int, ok bool) {
	m := reTaskPointProgress.FindStringSubmatch(html)
	if m == nil {
		return 0, 0, false
	}
	return atoiOr(m[1], 0), atoiOr(m[2], 0), true
}

// loadScanFor 读取 scan.json，并校验它属于当前课程
func loadScanFor(t Target) (*ScanResult, error) {
	var res ScanResult
	if err := readJSON(statePath("scan.json"), &res); err != nil {
		return nil, fmt.Errorf("缺少 state/scan.json，先执行 hsc scan")
	}
	if snapshotCourseMismatch(res.CourseID, t) {
		return nil, fmt.Errorf("扫描快照属于另一门课（courseId %s，当前 %s），请先执行 hsc scan",
			res.CourseID, t.CourseID)
	}
	return &res, nil
}

// cmdScan 逐 tab 全量扫描（num=0 视频学习材料、num=1 练习题…）
func cmdScan() error {
	t, err := loadTarget()
	if err != nil {
		return err
	}
	c, err := sessionClient()
	if err != nil {
		return err
	}
	if _, err := scanCourse(c, t); err != nil {
		return err
	}
	return nil
}

// scanCourse 扫描全部章节的全部 tab，写入 state/scan.json
func scanCourse(c *Client, t Target) (*ScanResult, error) {
	chapters, html, err := fetchChapters(c, t)
	if err != nil {
		return nil, err
	}
	logf("章节 %d 个", len(chapters))
	if len(chapters) == 0 {
		return nil, errNoChapters(t, html)
	}

	res := ScanResult{CourseID: t.CourseID, Chapters: len(chapters), Types: map[string]int{}}
	if done, total, ok := parseTaskPointProgress(html); ok {
		res.TaskDone, res.TaskTotal = done, total
	}

	// 并发扫每个章节的所有 tab（原来串行 6.6 秒）
	perChapter := make([][]ScanRow, len(chapters))
	var failMu sync.Mutex
	var failList []string
	parallelEachProgress(len(chapters), 8, func(i int) {
		ch := chapters[i]
		var rows []ScanRow
		for num := 0; num < 4; num++ {
			// 服务端偶发返回没有 mArg 的页面，重试两次再放弃这个 tab
			var m *mArg
			var err error
			for attempt := 0; attempt < 3; attempt++ {
				if m, err = fetchCards(c, t, ch.KnowledgeID, num); err == nil {
					break
				}
				if num > 0 && errors.Is(err, errNoCards) {
					break // 视频学习材料 tab 之外的页面没有 mArg 是正常情况，不重试、不等待
				}
				if attempt < 2 {
					sleepSec(0.3 * float64(attempt+1))
				}
			}
			if err != nil {
				// 没有 mArg 说明这个 tab 本来就没有内容，不是失败
				if !errors.Is(err, errNoCards) {
					failMu.Lock()
					failList = append(failList, fmt.Sprintf("章节 %s tab %d  %v", ch.KnowledgeID, num, err))
					failMu.Unlock()
				}
				break
			}
			for _, a := range m.Attachments {
				mod := a.Property.Module
				rows = append(rows, ScanRow{
					Chapter:     ch.KnowledgeID,
					Page:        num,
					Module:      mod,
					Type:        a.Type,
					Title:       firstNonEmpty(a.Property.Name, a.Property.Title),
					JobID:       a.JobID,
					WorkID:      firstNonEmpty(a.Property.WorkID, a.Property.WorkIDAlt),
					ObjectID:    firstNonEmpty(a.ObjectID, a.ObjectIDCamel, a.Property.ObjectID),
					Enc:         a.Enc,
					JToken:      a.JToken,
					OtherInfo:   a.OtherInfo,
					AttDuration: a.AttDuration,
					IsPassed:    a.IsPassed,
				})
			}
		}
		perChapter[i] = rows
	}, progressTick(len(chapters)))
	for _, rows := range perChapter {
		for _, r := range rows {
			res.Types[r.Module+"/"+r.Type]++
			res.Rows = append(res.Rows, r)
		}
	}

	if err := writeJSON(statePath("scan.json"), res); err != nil {
		return nil, err
	}
	videos, docs, others := 0, 0, 0
	for _, r := range res.Rows {
		switch {
		case strings.Contains(r.Module, "insertvideo"):
			videos++
		case strings.Contains(r.Module, "insertdoc") || r.Type == "document":
			docs++
		default:
			others++
		}
	}
	msg := fmt.Sprintf("扫描完成：视频 %d 个、文档 %d 个、其他任务点 %d 个", videos, docs, others)
	if res.TaskTotal > 0 {
		msg += fmt.Sprintf("；已完成任务点 %d/%d（%d%%）", res.TaskDone, res.TaskTotal, res.TaskDone*100/res.TaskTotal)
	}
	logf("%s", msg)
	logFailList("未扫描到的章节", failList, 10)
	return &res, nil
}

// docStatus 归类文档任务点的返回：done 新完成、already 早已完成、fail 失败
func docStatus(err error, body string) string {
	if err != nil {
		return "fail"
	}
	msg := docMsg(body)
	switch {
	case strings.Contains(msg, "已经完成"), strings.Contains(msg, "已完成"):
		return "already"
	case strings.Contains(msg, "成功"):
		return "done"
	}
	return "fail"
}

// docMsg 从返回体里取 msg 字段，取不到就退回原文前 60 字
func docMsg(body string) string {
	var r struct {
		Msg    string `json:"msg"`
		Status any    `json:"status"`
	}
	if json.Unmarshal([]byte(body), &r) == nil && r.Msg != "" {
		return r.Msg
	}
	return truncate(strings.TrimSpace(body), 60)
}

// isDocPoint 判断扫描行是否属于文档/图片任务点
func isDocPoint(r ScanRow) bool {
	return strings.Contains(r.Module, "insertdoc") || r.Type == "document"
}

// cmdDoc 完成文档/图片任务点
func cmdDoc(args []string) error {
	force := hasFlag(args, "--all")
	if id := intFlag(args, "--id", 0); id > 0 {
		c, err := sessionClient()
		if err != nil {
			return err
		}
		if _, err := switchCourse(c, id); err != nil {
			return err
		}
	}
	t, err := loadTarget()
	if err != nil {
		return err
	}
	res, err := loadScanFor(t)
	if err != nil {
		return err
	}
	c, err := sessionClient()
	if err != nil {
		return err
	}
	total := 0
	for _, r := range res.Rows {
		if isDocPoint(r) {
			total++
		}
	}
	if total == 0 {
		logf("没有文档或图片任务点（扫描到 %d 个附件）", len(res.Rows))
		return nil
	}

	done, skipped, failed := 0, 0, 0
	limit := intFlag(args, "--limit", 0)
	attempted := 0
	relogins := 0
	reloginFailed := false
	needRelogin := false
	for _, r := range res.Rows {
		if !isDocPoint(r) {
			continue
		}
		if r.IsPassed && !force {
			skipped++
			continue
		}
		if limit > 0 && attempted >= limit {
			break
		}
		attempted++
		// 上一次因登录态失效而失败时，先续一次登录再处理这一条
		if needRelogin && relogins < maxRelogins {
			needRelogin = false
			logWarn("上一条失败疑似登录态失效，尝试自动重新登录")
			if rerr := autoRelogin(c); rerr != nil {
				logErr("自动重新登录未成功：%v", rerr)
				logDim("本次运行不再尝试自动登录，请手动执行 hsc login 后重新运行")
				relogins = maxRelogins
				reloginFailed = true
			} else {
				relogins++
				logOK("已重新登录，继续处理")
			}
		}
		u := fmt.Sprintf("%s/mooc-ans/job/document?jobid=%s&knowledgeid=%s&courseid=%s&clazzid=%s&jtoken=%s&checkMicroTopic=true&microTopicId=&courseEngineInfo=false",
			smartOrigin, r.JobID, r.Chapter, t.CourseID, t.ClazzID, r.JToken)
		_, _, body, err := c.Follow(u, map[string]string{
			"X-Requested-With": "XMLHttpRequest",
			"Referer":          smartOrigin + "/ananas/modules/doc/index.html",
		})
		msg := strings.TrimSpace(string(body))
		st := docStatus(err, msg)
		switch st {
		case "done":
			done++
			logOK("%s  已完成", truncate(r.Title, 40))
		case "already":
			// 平台说早就完成了，不算本次成果
			skipped++
			logDim("%s  此前已完成", truncate(r.Title, 40))
		default:
			failed++
			if isLoginPageText(msg) {
				// 会话失效时平台返回登录页，看起来像普通失败
				needRelogin = true
			}
			reason := strings.TrimSpace(docMsg(msg))
			if strings.HasPrefix(reason, "<") || strings.HasPrefix(reason, "{") {
				reason = "平台返回无法解析的内容"
			}
			logErr("%s  %s", truncate(r.Title, 40), truncate(reason, 40))
		}
		sleepSec(0.25)
	}
	switch {
	case reloginFailed:
		logf("完成 %d，跳过 %d，失败 %d（自动登录失败，请手动执行 hsc login 后重新运行）", done, skipped, failed)
	case relogins > 0:
		logf("完成 %d，跳过 %d，失败 %d（中途重新登录 %d 次）", done, skipped, failed, relogins)
	case done == 0 && failed == 0:
		logf("文档任务点已全部完成，跳过 %d 个", skipped)
	default:
		logf("完成 %d，跳过 %d，失败 %d", done, skipped, failed)
	}
	return nil
}
