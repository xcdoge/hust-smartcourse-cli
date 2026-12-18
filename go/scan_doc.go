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
	// 视频快照需要的额外字段，供 refresh 一次抓取时复用
	AttDurationEnc      string  `json:"attDurationEnc,omitempty"`
	VideoFaceCaptureEnc string  `json:"videoFaceCaptureEnc,omitempty"`
	PlayTime            float64 `json:"playTime,omitempty"`
	WorkType            string  `json:"worktype,omitempty"`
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
		return nil, fmt.Errorf("缺少 state/scan.json，先执行 hsc refresh")
	}
	if snapshotCourseMismatch(res.CourseID, t) {
		return nil, fmt.Errorf("扫描快照属于另一门课（courseId %s，当前 %s），请先执行 hsc refresh",
			res.CourseID, t.CourseID)
	}
	return &res, nil
}

// cmdRefresh 刷新当前课程的完整快照：结构、视频、文档与练习题一次抓完
func cmdRefresh(args []string) error {
	t, err := loadTarget()
	if err != nil {
		return err
	}
	c, err := sessionClient()
	if err != nil {
		return err
	}
	_, _, err = refreshCourse(c, t, hasFlag(args, "--retry-empty"))
	return err
}

// refreshCourse 逐章扫描全部 tab，一次写入 state/course.json 与 state/scan.json。
// 只请求一遍知识列表：视频快照直接由扫描结果生成。
func refreshCourse(c *Client, t Target, retryEmpty bool) (*CourseSnapshot, *ScanResult, error) {
	chapters, html, err := fetchChapters(c, t)
	if err != nil {
		return nil, nil, err
	}
	logf("章节列表页 %d 字节，解析出 %d 个章节", len(html), len(chapters))
	if len(chapters) == 0 {
		return nil, nil, errNoChapters(t, html)
	}

	res := ScanResult{CourseID: t.CourseID, Chapters: len(chapters), Types: map[string]int{}}
	if done, total, ok := parseTaskPointProgress(html); ok {
		res.TaskDone, res.TaskTotal = done, total
	}
	snap := CourseSnapshot{Target: t, Chapters: chapters}
	reportURLs := make([]string, len(chapters))

	perChapter := make([][]ScanRow, len(chapters))
	var failMu sync.Mutex
	var failList []string
	failCount := 0
	sessionLost := false
	parallelEachProgress(len(chapters), 8, func(i int) {
		ch := chapters[i]
		var rows []ScanRow
		chapterFailed := false
		for num := 0; num < 4; num++ {
			m, err := fetchTabCards(c, t, ch.KnowledgeID, num, retryEmpty)
			if err != nil {
				if errors.Is(err, errSessionExpired) {
					failMu.Lock()
					sessionLost = true
					failMu.Unlock()
					chapterFailed = true
					break
				}
				// 没有 mArg 说明这个 tab 本来就没有内容，不是失败
				if !errors.Is(err, errNoCards) {
					failMu.Lock()
					failList = append(failList, fmt.Sprintf("章节 %s tab %d  %v", ch.KnowledgeID, num, err))
					failMu.Unlock()
					chapterFailed = true
				}
				break
			}
			if v, ok := m.Defaults["reportUrl"].(string); ok && v != "" && reportURLs[i] == "" {
				reportURLs[i] = v
			}
			for _, a := range m.Attachments {
				mod := a.Property.Module
				rows = append(rows, ScanRow{
					Chapter:             ch.KnowledgeID,
					Page:                num,
					Module:              mod,
					Type:                a.Type,
					Title:               firstNonEmpty(a.Property.Name, a.Property.Title),
					JobID:               a.JobID,
					WorkID:              firstNonEmpty(a.Property.WorkID, a.Property.WorkIDAlt),
					ObjectID:            firstNonEmpty(a.ObjectID, a.ObjectIDCamel, a.Property.ObjectID),
					Enc:                 a.Enc,
					JToken:              a.JToken,
					OtherInfo:           a.OtherInfo,
					AttDuration:         a.AttDuration,
					IsPassed:            a.IsPassed,
					AttDurationEnc:      a.AttDurationEnc,
					VideoFaceCaptureEnc: a.VideoFaceCaptureEnc,
					PlayTime:            a.PlayTime,
					WorkType:            a.Property.WorkType,
				})
			}
		}
		perChapter[i] = rows
		if chapterFailed {
			failMu.Lock()
			failCount++
			failMu.Unlock()
		}
	}, progressTick(len(chapters)))

	failMu.Lock()
	stop := sessionLost
	failMu.Unlock()
	if stop {
		return nil, nil, errSessionExpired
	}

	for i, rows := range perChapter {
		if snap.ReportURL == "" && reportURLs[i] != "" {
			snap.ReportURL = reportURLs[i]
		}
		for _, r := range rows {
			res.Types[r.Module+"/"+r.Type]++
			res.Rows = append(res.Rows, r)
			switch {
			case r.Type == "video" || r.Module == "insertvideo":
				if r.ObjectID == "" {
					continue
				}
				snap.Videos = append(snap.Videos, VideoPoint{
					ChapterID: r.Chapter, Title: r.Title, ObjectID: r.ObjectID, JobID: r.JobID,
					OtherInfo: r.OtherInfo, AttDuration: r.AttDuration, AttDurationEnc: r.AttDurationEnc,
					VideoFaceCaptureEnc: r.VideoFaceCaptureEnc, IsPassed: r.IsPassed, PlayTime: r.PlayTime,
				})
			case r.Type == "workid" || r.Type == "work" || r.Module == "work":
				snap.Works = append(snap.Works, WorkPoint{
					ChapterID: r.Chapter, Page: r.Page, Title: r.Title, WorkID: r.WorkID,
					JobID: r.JobID, Enc: r.Enc, WorkType: r.WorkType,
				})
			}
		}
	}

	if failCount > 0 {
		ratio := float64(failCount) / float64(len(chapters))
		logf("有 %d/%d 个章节抓取失败", failCount, len(chapters))
		if ratio >= 0.3 {
			return nil, nil, fmt.Errorf("%.0f%% 的章节抓取失败（可能触发限流），请稍后重新执行 hsc refresh", ratio*100)
		}
	}
	if res.TaskTotal > 0 && len(res.Rows) != res.TaskTotal {
		logWarn("扫描到 %d 个任务点，页面显示共 %d 个，可能漏扫；可重新执行 hsc refresh", len(res.Rows), res.TaskTotal)
	}
	// 抓取结果为空时不要覆盖已有快照，否则下一次 play 会误认为该课程没有任务点
	if len(snap.Videos) == 0 && len(snap.Works) == 0 {
		return nil, nil, fmt.Errorf("未抓到任务点，原有快照未覆盖；请重新执行 hsc refresh，仍为空则执行 hsc login")
	}
	if err := writeJSON(statePath("course.json"), snap); err != nil {
		return nil, nil, err
	}
	if err := writeJSON(statePath("scan.json"), res); err != nil {
		return nil, nil, err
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
	total := 0
	for _, v := range snap.Videos {
		total += v.AttDuration
	}
	limited := 0
	for _, v := range snap.Videos {
		if speedLimited(v.OtherInfo) {
			limited++
		}
	}
	speedTag := speedSummary(limited, len(snap.Videos))
	logf("视频 %d 个（已通过 %d 个，总时长 %.2f 小时）| 文档 %d 个 | 作业 %d 个 | %s",
		len(snap.Videos), countPassed(snap.Videos), float64(total)/3600, docs, len(snap.Works), speedTag)
	msg := fmt.Sprintf("刷新完成：视频 %d 个、文档 %d 个、其他任务点 %d 个", videos, docs, others)
	if res.TaskTotal > 0 {
		msg += fmt.Sprintf("；已完成任务点 %d/%d（%d%%）", res.TaskDone, res.TaskTotal, res.TaskDone*100/res.TaskTotal)
	}
	logf("%s", msg)
	logFailList("未扫描到的章节", failList, 10)
	return &snap, &res, nil
}

// fetchTabCards 是一个 tab 的统一抓取策略：普通错误退避后最多试 3 次；空 tab
// 默认只无等待快速确认 1 次（那可能是并发导致的偶发空页），--retry-empty 时才走
// 普通退避重试；num=0 是学习材料 tab，始终按普通错误处理。
func fetchTabCards(c *Client, t Target, knowledgeID string, num int, retryEmpty bool) (*mArg, error) {
	quickRetries := 0
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		var m *mArg
		m, err = fetchCards(c, t, knowledgeID, num)
		if err == nil {
			return m, nil
		}
		if errors.Is(err, errSessionExpired) {
			return nil, err
		}
		if errors.Is(err, errNoCards) && num > 0 && !retryEmpty {
			if quickRetries >= 1 {
				return nil, err
			}
			quickRetries++
			continue
		}
		if attempt < 2 {
			sleepSec(0.3 * float64(attempt+1))
		}
	}
	return nil, err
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
	var relogin reloginState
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
		if needRelogin && relogin.canTry() {
			needRelogin = false
			if !relogin.attempt(c, "上一条失败疑似登录态失效，尝试自动重新登录", "已重新登录，继续处理") {
				break
			}
		}
		u := fmt.Sprintf("%s/mooc-ans/job/document?jobid=%s&knowledgeid=%s&courseid=%s&clazzid=%s&jtoken=%s&checkMicroTopic=true&microTopicId=&courseEngineInfo=false",
			smartOrigin, r.JobID, r.Chapter, t.CourseID, t.ClazzID, r.JToken)
		body, err := followChecked(c, u, map[string]string{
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
			if isLoginPageText(msg) || errors.Is(err, errSessionExpired) {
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
	case relogin.failed:
		logf("完成 %d，跳过 %d，失败 %d（自动登录失败，请手动执行 hsc login 后重新运行）", done, skipped, failed)
	case relogin.used > 0:
		logf("完成 %d，跳过 %d，失败 %d（中途重新登录 %d 次）", done, skipped, failed, relogin.used)
	case done == 0 && failed == 0:
		logf("文档任务点已全部完成，跳过 %d 个", skipped)
	default:
		logf("完成 %d，跳过 %d，失败 %d", done, skipped, failed)
	}
	return nil
}
