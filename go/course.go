package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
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

// parseChapterIDs 按出现顺序解析章节 knowledgeid，并去重。
func parseChapterIDs(html string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range reToOld.FindAllStringSubmatch(html, -1) {
		kid := m[2]
		if seen[kid] {
			continue
		}
		seen[kid] = true
		out = append(out, kid)
	}
	return out
}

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
	for _, kid := range parseChapterIDs(html) {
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
