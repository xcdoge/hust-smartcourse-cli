package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
)

// errNoCards 表示页面里没有 mArg。
// 章节的练习题 tab 常常不存在，服务端直接返回没有 mArg 的页面，
// 这属于正常情况，调用方据此区分「tab 不存在」与「请求失败」。
var errNoCards = errors.New("页面里没有 mArg")

// Attachment 章节卡片里的一个任务点
type Attachment struct {
	Type                string  `json:"type"`
	JobID               string  `json:"jobid"`
	Enc                 string  `json:"enc"`
	JToken              string  `json:"jtoken"`
	OtherInfo           string  `json:"otherInfo"`
	IsPassed            bool    `json:"isPassed"`
	AttDuration         int     `json:"attDuration"`
	AttDurationEnc      string  `json:"attDurationEnc"`
	VideoFaceCaptureEnc string  `json:"videoFaceCaptureEnc"`
	ObjectID            string  `json:"objectid"`
	ObjectIDCamel       string  `json:"objectId"`
	PlayTime            float64 `json:"playTime"`
	HeadOffset          float64 `json:"headOffset"`
	Property            struct {
		Module    string `json:"module"`
		Name      string `json:"name"`
		Title     string `json:"title"`
		WorkID    string `json:"workid"`
		WorkType  string `json:"worktype"`
		ObjectID  string `json:"objectid"`
		WorkIDAlt string `json:"workId"`
	} `json:"property"`
}

type mArg struct {
	Defaults    map[string]any `json:"defaults"`
	Attachments []Attachment   `json:"attachments"`
}

type Chapter struct {
	KnowledgeID string `json:"knowledgeId"`
	Title       string `json:"title"`
}

type VideoPoint struct {
	ChapterID           string  `json:"chapterId"`
	Title               string  `json:"title"`
	ObjectID            string  `json:"objectId"`
	JobID               string  `json:"jobid"`
	OtherInfo           string  `json:"otherInfo"`
	AttDuration         int     `json:"attDuration"`
	AttDurationEnc      string  `json:"attDurationEnc"`
	VideoFaceCaptureEnc string  `json:"videoFaceCaptureEnc"`
	IsPassed            bool    `json:"isPassed"`
	PlayTime            float64 `json:"playTime"`
}

type WorkPoint struct {
	ChapterID   string `json:"chapterId"`
	ChapterName string `json:"chapterTitle"`
	Page        int    `json:"page"`
	Title       string `json:"title"`
	WorkID      string `json:"workid"`
	JobID       string `json:"jobid"`
	Enc         string `json:"enc"`
	WorkType    string `json:"worktype"`
}

type CourseSnapshot struct {
	Target    Target       `json:"target"`
	ReportURL string       `json:"reportUrl"`
	Chapters  []Chapter    `json:"chapters"`
	Videos    []VideoPoint `json:"videos"`
	Works     []WorkPoint  `json:"works"`
	FetchedAt string       `json:"fetchedAt"`
}

// extractJSON 从 HTML 里抠出 `marker = { ... }` 的完整 JSON（按括号配平，跳过字符串）
//
// 注意：页面里通常先有一句 `mArg = "";` 的占位赋值，所以必须按 `标记 = {` 来定位，
// 不能只找第一个标记再找下一个 '{'。
func extractJSON(html, marker string) ([]byte, error) {
	re := regexp.MustCompile(regexp.QuoteMeta(marker) + `\s*=\s*\{`)
	loc := re.FindStringIndex(html)
	if loc == nil {
		return nil, fmt.Errorf("页面里找不到 %s = {", marker)
	}
	start := loc[1] - 1
	depth := 0
	inStr := false
	esc := false
	for i := start; i < len(html); i++ {
		c := html[i]
		if inStr {
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return []byte(html[start : i+1]), nil
			}
		}
	}
	return nil, fmt.Errorf("括号不配平")
}

var reToOld = regexp.MustCompile(`toOld\('(\d+)',\s*'(\d+)'`)
var reChapterTitle = regexp.MustCompile(`title="([^"]{1,120})"`)

// fetchChapters 从章节列表页解析章节，同时把页面原文返回给调用方判断空页面原因
func fetchChapters(c *Client, t Target) ([]Chapter, string, error) {
	u := fmt.Sprintf("%s/mooc-smartcourse/mooc2-ans/mycourse/studentcourse?courseid=%s&clazzid=%s",
		smartOrigin, t.CourseID, t.ClazzID)
	_, finalURL, body, err := c.Follow(u, nil)
	if err != nil {
		return nil, "", err
	}
	if sessionExpired(finalURL) {
		return nil, "", fmt.Errorf("会话已失效，先执行 hsc login")
	}
	html := string(body)
	var out []Chapter
	seen := map[string]bool{}
	for _, m := range reToOld.FindAllStringSubmatch(html, -1) {
		kid := m[2]
		if seen[kid] {
			continue
		}
		seen[kid] = true
		out = append(out, Chapter{KnowledgeID: kid})
	}
	return out, html, nil
}

// fetchCards 获取某一章节某个 tab 页的 mArg
func fetchCards(c *Client, t Target, knowledgeID string, num int) (*mArg, error) {
	u := fmt.Sprintf("%s/mooc-ans/knowledge/cards?clazzid=%s&courseid=%s&knowledgeid=%s&num=%d&ut=s&cpi=%s&v=2025-0424-1038-4&mooc2=1&isMicroCourse=false&editorPreview=0&crossId=",
		smartOrigin, t.ClazzID, t.CourseID, knowledgeID, num, t.CPI)
	_, _, body, err := c.Follow(u, nil)
	if err != nil {
		return nil, err
	}
	raw, err := extractJSON(string(body), "mArg")
	if err != nil {
		return nil, fmt.Errorf("%w：%v", errNoCards, err)
	}
	var m mArg
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// cmdCourse 抓课程结构
func cmdCourse() error {
	t, err := loadTarget()
	if err != nil {
		return err
	}
	c, err := sessionClient()
	if err != nil {
		return err
	}
	_, err = crawlCourse(c, t)
	return err
}

// errNoChapters 课程没有解析到任何章节。平台对没有线上内容的课程会返回
// 一个只有表头与「暂无章节内容」占位的页面，这种情况与页面结构异常要分开说。
func errNoChapters(t Target, html string) error {
	name := t.Name
	if name == "" {
		name = t.CourseID
	}
	if strings.Contains(html, "暂无章节内容") {
		return fmt.Errorf("课程「%s」暂无章节内容，平台上暂无线上任务点；可执行 hsc init 选择其他课程", truncate(name, 24))
	}
	return fmt.Errorf("课程「%s」没有解析到章节，可能是线下课或尚未开始的课程；请重新执行 hsc init 选择其他课程", truncate(name, 24))
}

// crawlCourse 抓课程结构并写入 state/course.json
func crawlCourse(c *Client, t Target) (*CourseSnapshot, error) {
	chapters, html, err := fetchChapters(c, t)
	if err != nil {
		return nil, err
	}
	logf("章节列表页 %d 字节，解析出 %d 个章节", len(html), len(chapters))
	if len(chapters) == 0 {
		return nil, errNoChapters(t, html)
	}

	snap := CourseSnapshot{Target: t, Chapters: chapters}

	// 并发抓每章卡片（原来串行，154 章要 3.6 秒）
	type chapterResult struct {
		reportURL string
		videos    []VideoPoint
		works     []WorkPoint
	}
	results := make([]chapterResult, len(chapters))
	var failMu sync.Mutex
	failCount := 0
	var failList []string
	const workers = 8
	parallelEachProgress(len(chapters), workers, func(i int) {
		ch := chapters[i]
		// 服务端偶发返回没有 mArg 的页面，重试几次；一次失败就放弃会丢掉整章任务点
		var m *mArg
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			if m, err = fetchCards(c, t, ch.KnowledgeID, 0); err == nil {
				break
			}
			if errors.Is(err, errNoCards) {
				break // 这个 tab 本来就没有内容，不重试、不等待
			}
			sleepSec(0.3 * float64(attempt+1))
		}
		if err != nil {
			failMu.Lock()
			failCount++
			failList = append(failList, fmt.Sprintf("章节 %s  %v", ch.KnowledgeID, err))
			failMu.Unlock()
			return
		}
		r := chapterResult{}
		if v, ok := m.Defaults["reportUrl"].(string); ok && v != "" {
			r.reportURL = v
		}
		for _, a := range m.Attachments {
			mod := a.Property.Module
			switch {
			case a.Type == "video" || mod == "insertvideo":
				oid := firstNonEmpty(a.ObjectID, a.ObjectIDCamel, a.Property.ObjectID)
				if oid == "" {
					continue
				}
				r.videos = append(r.videos, VideoPoint{
					ChapterID: ch.KnowledgeID, Title: firstNonEmpty(a.Property.Name, a.Property.Title),
					ObjectID: oid, JobID: a.JobID, OtherInfo: a.OtherInfo,
					AttDuration: a.AttDuration, AttDurationEnc: a.AttDurationEnc,
					VideoFaceCaptureEnc: a.VideoFaceCaptureEnc,
					IsPassed:            a.IsPassed, PlayTime: a.PlayTime,
				})
			case a.Type == "workid" || a.Type == "work" || mod == "work":
				r.works = append(r.works, WorkPoint{
					ChapterID: ch.KnowledgeID, Page: 0, Title: a.Property.Title,
					WorkID: firstNonEmpty(a.Property.WorkID, a.Property.WorkIDAlt),
					JobID:  a.JobID, Enc: a.Enc, WorkType: a.Property.WorkType,
				})
			}
		}
		results[i] = r
	}, progressTick(len(chapters)))

	// 按章节顺序汇总，保证输出稳定
	for _, r := range results {
		if snap.ReportURL == "" && r.reportURL != "" {
			snap.ReportURL = r.reportURL
		}
		snap.Videos = append(snap.Videos, r.videos...)
		snap.Works = append(snap.Works, r.works...)
	}

	if failCount > 0 {
		ratio := float64(failCount) / float64(len(chapters))
		logf("有 %d/%d 个章节抓取失败", failCount, len(chapters))
		logFailList("失败章节", failList, 10)
		if ratio >= 0.3 {
			return nil, fmt.Errorf("%.0f%% 的章节抓取失败（可能触发限流），请稍后重新执行 hsc course", ratio*100)
		}
	}

	passed := 0
	total := 0
	for _, v := range snap.Videos {
		total += v.AttDuration
		if v.IsPassed {
			passed += v.AttDuration
		}
	}
	// 抓取结果为空时不要覆盖已有快照，否则下一次 play 会误认为该课程没有任务点
	if len(snap.Videos) == 0 && len(snap.Works) == 0 {
		return nil, fmt.Errorf("未抓到任务点，原有快照未覆盖；请重新执行 hsc course，仍为空则执行 hsc login")
	}
	if err := writeJSON(statePath("course.json"), snap); err != nil {
		return nil, err
	}
	limited := 0
	for _, v := range snap.Videos {
		if speedLimited(v.OtherInfo) {
			limited++
		}
	}
	speedTag := speedSummary(limited, len(snap.Videos))
	logf("视频 %d 个（已通过 %d 个，总时长 %.2f 小时）| 作业 %d 个 | %s",
		len(snap.Videos), countPassed(snap.Videos), float64(total)/3600, len(snap.Works), speedTag)
	return &snap, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func countPassed(vs []VideoPoint) int {
	n := 0
	for _, v := range vs {
		if v.IsPassed {
			n++
		}
	}
	return n
}

// 保持 os 被使用（其他文件会用到，这里仅防误删）
var _ = os.Getenv
