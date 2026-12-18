package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// 题目结构、HTML 解析与题目列表抓取。

// ---------------- 题目结构 ----------------

type Option struct {
	Value string `json:"value"`
	Text  string `json:"text"`
}

type Question struct {
	QID        string   `json:"qid"`
	QType      int      `json:"qtype"`
	TypeLabel  string   `json:"typeLabel"`
	Stem       string   `json:"stem"`
	Score      string   `json:"score"`
	Options    []Option `json:"options"`
	BlankCount int      `json:"blankCount"`
	MyAnswer   string   `json:"myAnswer,omitempty"`
	Correct    string   `json:"correctAnswer,omitempty"`
	GotScore   string   `json:"gotScore,omitempty"`
	GradeMark  string   `json:"gradeMark,omitempty"`
}

type Quiz struct {
	Index     int               `json:"index"`
	Title     string            `json:"title"`
	Work      WorkPoint         `json:"work"`
	Action    string            `json:"action"`
	PageURL   string            `json:"pageUrl"`
	Hidden    map[string]string `json:"hidden"`
	Questions []Question        `json:"questions"`
}

// ---------------- HTML 工具 ----------------

var (
	reTag        = regexp.MustCompile(`<[^>]+>`)
	reSpace      = regexp.MustCompile(`\s+`)
	reQBlocks    = regexp.MustCompile(`<div[^>]*class="singleQuesId"[^>]*id="question(\d+)"`)
	reTiMu       = regexp.MustCompile(`<div[^>]*class="[^"]*TiMu[^"]*"`)
	reTitle      = regexp.MustCompile(`(?s)<div[^>]*class="newZy_TItle"[^>]*>(.*?)</div>`)
	reQTContent  = regexp.MustCompile(`(?s)<div[^>]*class="[^"]*\bqtContent\b[^"]*"[^>]*>(.*?)</div>`)
	reZyTitle    = regexp.MustCompile(`(?s)<div[^>]*class="[^"]*\bZy_TItle\b[^"]*"[^>]*>(.*?)</div>`)
	reTitleNum   = regexp.MustCompile(`(?s)^\s*<i[^>]*>.*?</i>`)
	reTypeTag    = regexp.MustCompile(`【([^】]+)】`)
	reScore      = regexp.MustCompile(`（\s*([\d.]+)\s*分\s*）`)
	reOption     = regexp.MustCompile(`(?s)<span[^>]*name="answer(check)?(\d+)"[^>]*data="([^"]*)"[^>]*>.*?</span>.*?<a[^>]*>(.*?)</a>`)
	reQID1       = regexp.MustCompile(`<li[^>]*qid="(\d+)"`)
	reQID2       = regexp.MustCompile(`name="answer(\d+)"`)
	reQID3       = regexp.MustCompile(`id="answer(\d+)"`)
	reQType      = regexp.MustCompile(`qtype="(\d+)"`)
	reBlank      = regexp.MustCompile(`<input[^>]*name="answer(\d+)"[^>]*>`)
	reHidden     = regexp.MustCompile(`(?s)<input[^>]*type="hidden"[^>]*>`)
	reName       = regexp.MustCompile(`name="([^"]+)"`)
	reValue      = regexp.MustCompile(`value="([^"]*)"`)
	reAction     = regexp.MustCompile(`(?s)<form[^>]*(?:id|name)="form1"[^>]*>`)
	reActVal     = regexp.MustCompile(`action="([^"]+)"`)
	reUTEnc      = regexp.MustCompile(`utEnc\s*=\s*"([0-9a-f]{32})"`)
	reTitlePage  = regexp.MustCompile(`<title>([^<]*)</title>`)
	reGradeMy    = regexp.MustCompile(`(?s)<div[^>]*class="[^"]*\bmyAnswer\b[^"]*"[^>]*>(.*?)</div>`)
	reGradeRight = regexp.MustCompile(`(?s)<div[^>]*class="[^"]*\bcorrectAnswer\b[^"]*"[^>]*>(.*?)</div>`)
	reGradeScore = regexp.MustCompile(`(?s)<span[^>]*class="[^"]*\bscoreNum\b[^"]*"[^>]*>(.*?)</span>`)
	reQuestionID = regexp.MustCompile(`\bid="question(\d+)"`)
	reGradeMark  = regexp.MustCompile(`class="[^"]*\bmarking_(dui|cuo|bandui)\b[^"]*"`)
)

func stripTags(s string) string {
	s = reTag.ReplaceAllString(s, "")
	r := strings.NewReplacer("&nbsp;", " ", "&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'")
	s = r.Replace(s)
	return strings.TrimSpace(reSpace.ReplaceAllString(s, " "))
}

// extractQuestionTitle 统一找出题干所在的 HTML 片段：新版用 qtContent，旧版用
// newZy_TItle 或 Zy_TItle（后者可能带 <i>题号</i>）。都不匹配时退回整块，由调用方
// 在剥掉标签后再截断，避免在 HTML 标签中间截出 `<div class="` 之类残片。
func extractQuestionTitle(block string) (string, bool) {
	if m := reQTContent.FindStringSubmatch(block); m != nil {
		return m[1], false
	}
	if m := reTitle.FindStringSubmatch(block); m != nil {
		return m[1], false
	}
	if m := reZyTitle.FindStringSubmatch(block); m != nil {
		return reTitleNum.ReplaceAllString(strings.TrimSpace(m[1]), ""), false
	}
	return block, true
}

// parseQuiz 从作业页面解析题目
func parseQuiz(html string) []Question {
	type block struct {
		html string
		qid  string
	}
	var blocks []block

	locs := reQBlocks.FindAllStringSubmatchIndex(html, -1)
	if len(locs) > 0 {
		for i, loc := range locs {
			end := len(html)
			if i+1 < len(locs) {
				end = locs[i+1][0]
			}
			blocks = append(blocks, block{html: html[loc[0]:end], qid: html[loc[2]:loc[3]]})
		}
	} else {
		offs := reTiMu.FindAllStringIndex(html, -1)
		for i, o := range offs {
			end := len(html)
			if i+1 < len(offs) {
				end = offs[i+1][0]
			}
			blocks = append(blocks, block{html: html[o[0]:end]})
		}
	}

	var out []Question
	for _, b := range blocks {
		h := b.html
		titleHTML, fallbackTitle := extractQuestionTitle(h)
		typeLabel := ""
		if m := reTypeTag.FindStringSubmatch(titleHTML); m != nil {
			typeLabel = m[1]
		}
		score := ""
		if m := reScore.FindStringSubmatch(titleHTML); m != nil {
			score = m[1]
		}
		// 题干哈希不能带每题分值：作答页带「（N分）」，批阅页不带，否则会误判不命中。
		stem := stripTags(reScore.ReplaceAllString(reTypeTag.ReplaceAllString(titleHTML, ""), ""))
		if fallbackTitle {
			if rs := []rune(stem); len(rs) > 800 {
				stem = string(rs[:800])
			}
		}

		var opts []Option
		for _, m := range reOption.FindAllStringSubmatch(h, -1) {
			opts = append(opts, Option{Value: m[3], Text: stripTags(m[4])})
		}

		qid := b.qid
		if qid == "" {
			for _, re := range []*regexp.Regexp{reQuestionID, reQID1, reQID2, reQID3} {
				if m := re.FindStringSubmatch(h); m != nil {
					qid = m[1]
					break
				}
			}
		}

		qtype := 9
		if m := reQType.FindStringSubmatch(h); m != nil {
			qtype = atoiOr(m[1], 9)
		} else {
			switch {
			case strings.Contains(typeLabel, "单选"):
				qtype = 0
			case strings.Contains(typeLabel, "多选"):
				qtype = 1
			case strings.Contains(typeLabel, "判断"):
				qtype = 3
			case strings.Contains(typeLabel, "填空"):
				qtype = 2 // 平台的题型码：2=填空，不是 4
			}
		}
		blanks := len(reBlank.FindAllStringSubmatch(h, -1))
		if blanks == 0 && qid != "" {
			// 部分填空模板用 tiankongsize<qid> 记录空数，没有 answerN 输入框。
			blanks = atoiOr(parseHidden(h)["tiankongsize"+qid], 0)
		}
		myAnswer := gradeAnswerText(h, reGradeMy)
		correctAnswer := gradeAnswerText(h, reGradeRight)
		if strings.Contains(typeLabel, "填空") {
			// 多空题每个空各有一组 myAnswer，需要全部取到。
			if v := gradeAnswerTexts(h, reGradeMy); len(v) > 0 {
				myAnswer = strings.Join(v, " ")
			}
			if v := gradeAnswerTexts(h, reGradeRight); len(v) > 0 {
				correctAnswer = strings.Join(v, " ")
			}
		}
		out = append(out, Question{
			QID: qid, QType: qtype, TypeLabel: typeLabel,
			Stem: stem, Score: score, Options: opts, BlankCount: blanks,
			MyAnswer:  myAnswer,
			Correct:   correctAnswer,
			GotScore:  gradeAnswerText(h, reGradeScore),
			GradeMark: gradeMarkText(h),
		})
	}
	return out
}

func parseHidden(html string) map[string]string {
	out := map[string]string{}
	for _, tag := range reHidden.FindAllString(html, -1) {
		nm := reName.FindStringSubmatch(tag)
		if nm == nil {
			continue
		}
		val := reValue.FindStringSubmatch(tag)
		v := ""
		if val != nil {
			v = strings.ReplaceAll(val[1], "&amp;", "&")
		}
		out[nm[1]] = v
	}
	return out
}

// ---------------- 抓取 ----------------

func ktokenOf(c *Client, t Target, chapterID string, page int) string {
	m, err := fetchCards(c, t, chapterID, page)
	if err != nil {
		return ""
	}
	if v, ok := m.Defaults["ktoken"].(string); ok {
		return v
	}
	return ""
}

func utEncOf(c *Client, t Target, firstChapter string) string {
	u := fmt.Sprintf("%s/mycourse/studentstudy?chapterId=%s&courseId=%s&clazzid=%s&cpi=%s&enc=%s&mooc2=1&hidetype=0",
		smartOrigin, firstChapter, t.CourseID, t.ClazzID, t.CPI, t.Enc)
	body, err := followChecked(c, u, nil)
	if err != nil {
		return ""
	}
	if m := reUTEnc.FindStringSubmatch(string(body)); m != nil {
		return m[1]
	}
	return ""
}

func workPageURL(t Target, w WorkPoint, ktoken, ut string) string {
	q := "api=1&workId=" + w.WorkID +
		"&jobid=" + url.QueryEscape(w.JobID) +
		"&originJobId=" + url.QueryEscape(w.JobID) +
		"&needRedirect=true&skipHeader=true&knowledgeid=" + w.ChapterID +
		"&ktoken=" + ktoken + "&cpi=" + t.CPI + "&ut=s&clazzId=" + t.ClazzID +
		"&type=&enc=" + w.Enc + "&utenc=" + ut + "&mooc2=1&courseid=" + t.CourseID
	return smartOrigin + "/mooc-ans/api/work?" + q
}

var browserHeaders = map[string]string{
	"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
	"Sec-Fetch-Dest":            "iframe",
	"Sec-Fetch-Mode":            "navigate",
	"Sec-Fetch-Site":            "same-origin",
	"Upgrade-Insecure-Requests": "1",
	"Referer":                   smartOrigin + "/ananas/modules/work/index.html?v=1",
}
