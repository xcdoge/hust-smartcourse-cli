package main

import (
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
)

var reFillBlankLabel = regexp.MustCompile(`第\s*[0-9一二三四五六七八九十]+\s*空\s*[:：]?`)

// gradeAnswerTexts 取批阅页中某类答案的所有文本，并去掉“正确答案：”前缀。
func gradeAnswerTexts(block string, re *regexp.Regexp) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(block, -1) {
		s := strings.TrimSpace(stripTags(m[1]))
		for _, prefix := range []string{"正确答案：", "正确答案:", "我的答案：", "我的答案:"} {
			s = strings.TrimSpace(strings.TrimPrefix(s, prefix))
		}
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// gradeAnswerText 取第一条非空答案文本。
func gradeAnswerText(block string, re *regexp.Regexp) string {
	if out := gradeAnswerTexts(block, re); len(out) > 0 {
		return out[0]
	}
	return ""
}

// gradeMarkText 读取批阅页的判定图标（marking_dui=正确，marking_cuo=错误，marking_bandui=部分正确）。
func gradeMarkText(block string) string {
	ms := reGradeMark.FindAllStringSubmatch(block, -1)
	if len(ms) == 0 {
		return ""
	}
	mark := "dui"
	for _, m := range ms {
		if m[1] == "cuo" {
			return "cuo"
		}
		if m[1] == "bandui" {
			mark = "bandui"
		}
	}
	return mark
}

// gradedFillValues 把批阅页的填空题答案拆成各空的值。
func gradedFillValues(s string) []string {
	s = strings.TrimSpace(s)
	locs := reFillBlankLabel.FindAllStringIndex(s, -1)
	if len(locs) > 0 {
		var out []string
		for i, loc := range locs {
			end := len(s)
			if i+1 < len(locs) {
				end = locs[i+1][0]
			}
			if v := strings.TrimSpace(s[loc[1]:end]); v != "" {
				out = append(out, v)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	for _, sep := range []string{"；", ";"} {
		if strings.Contains(s, sep) {
			var out []string
			for _, p := range strings.Split(s, sep) {
				if v := strings.TrimSpace(p); v != "" {
					out = append(out, v)
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return []string{s}
}

// gradedAnswerValue 把批阅页给出的正确答案转成题库的答案格式。
func gradedAnswerValue(q Question, correct string) (any, bool) {
	kind := questionKind(q)
	correct = strings.TrimSpace(correct)
	if correct == "" {
		return nil, false
	}
	switch kind {
	case "choice", "multi":
		letters := reLetters.FindAllString(strings.ToUpper(correct), -1)
		seen := map[string]bool{}
		var out []string
		for _, l := range letters {
			if !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
		if len(out) == 0 || (kind == "choice" && len(out) != 1) {
			return nil, false
		}
		sort.Strings(out)
		return strings.Join(out, ""), true
	case "judge":
		t := strings.TrimRight(strings.TrimSpace(strings.ToLower(correct)), "。.")
		switch t {
		case "对", "正确", "true", "t", "√", "是":
			return "true", true
		case "错", "错误", "false", "f", "×", "x", "否", "不正确":
			return "false", true
		}
		return nil, false
	case "fill":
		return gradedFillValues(correct), true
	}
	return nil, false
}

// storeGradedAnswers 把批阅页给出的正确答案写入题库。
func storeGradedAnswers(b Bank, qs []Question) int {
	n := 0
	for _, q := range qs {
		if q.QID == "" {
			continue
		}
		correct := strings.TrimSpace(q.Correct)
		if correct == "" && q.GradeMark == "dui" {
			// 页面不展示正确答案时，只有平台判定完全正确的作答才可入库。
			correct = strings.TrimSpace(q.MyAnswer)
		}
		if correct == "" {
			continue
		}
		val, ok := gradedAnswerValue(q, correct)
		if !ok {
			continue
		}
		kind := questionKind(q)
		if storeAnswer(b, q, kind, val) {
			n++
		}
	}
	return n
}

// cmdQuizPeek 查看某一份作业的批阅页，并把页面给出的正确答案写回题库。
func cmdQuizPeek(only int) error {
	var quizzes []Quiz
	if err := readJSON(statePath("quizzes.json"), &quizzes); err != nil {
		return fmt.Errorf("缺少 state/quizzes.json，先执行 hsc quiz dump")
	}
	c, err := sessionClient()
	if err != nil {
		return err
	}
	t, terr := loadTarget()
	if terr != nil {
		return terr
	}
	if _, _, verr := verifySite(c, t); verr != nil {
		return verr
	}
	if len(quizzes) == 0 {
		logf("检查已提交的测验")
		return peekGradedFromScan(c, t, only)
	}
	store := loadBankStore()
	bank := store.ensureCourse(t.CourseID, t.Name)
	updated := 0
	found := false
	for _, q := range quizzes {
		if only >= 0 && q.Index != only {
			continue
		}
		found = true
		_, finalURL, body, err := c.Follow(q.PageURL, map[string]string{"X-Requested-With": "XMLHttpRequest"})
		if err != nil {
			return err
		}
		if sessionExpired(finalURL) {
			return fmt.Errorf("会话已失效，先执行 hsc login")
		}
		title := ""
		if m := reTitlePage.FindStringSubmatch(string(body)); m != nil {
			title = m[1]
		}
		updated += storeGradedAnswers(bank, parseQuiz(string(body)))
		logf("[%d] %s | %s | %d 字节", q.Index, q.Title, title, len(body))
	}
	if only >= 0 && !found {
		return fmt.Errorf("没有编号为 %d 的测验（共 %d 份）", only, len(quizzes))
	}
	return savePeekBank(&store, t.CourseID, updated)
}

func savePeekBank(store *BankStore, courseID string, updated int) error {
	if updated == 0 {
		logf("未发现正确答案，题库未更新")
		return nil
	}
	changed := bankChangedCount(loadBankStore().Courses[courseID].Entries, store.Courses[courseID].Entries)
	if changed == 0 {
		logf("批阅页有 %d 题正确答案，题库无变化", updated)
		return nil
	}
	if err := saveBankStore(*store); err != nil {
		return fmt.Errorf("题库保存失败：%w", err)
	}
	logf("已从批阅页更新题库 %d 题", changed)
	return nil
}

// bankChangedCount 统计新旧题库之间新增或发生变化的条目数。
func bankChangedCount(before, after Bank) int {
	n := 0
	for k, v := range after {
		if old, ok := before[k]; !ok || !reflect.DeepEqual(old, v) {
			n++
		}
	}
	for k := range before {
		if _, ok := after[k]; !ok {
			n++
		}
	}
	return n
}

// peekGradedFromScan 在 quizzes.json 为空时，用 scan.json 重新定位已提交的测验，
// 只读取已批阅页面并从中提取正确答案。
func peekGradedFromScan(c *Client, t Target, only int) error {
	res, err := loadScanFor(t)
	if err != nil {
		return err
	}
	store := loadBankStore()
	bank := store.ensureCourse(t.CourseID, t.Name)
	updated := 0
	graded := 0
	found := false
	seen := map[string]bool{}
	ut := ""
	for _, r := range res.Rows {
		if r.WorkID == "" || seen[r.WorkID] {
			continue
		}
		seen[r.WorkID] = true
		if ut == "" {
			ut = utEncOf(c, t, r.Chapter)
		}
		kt := ktokenOf(c, t, r.Chapter, r.Page)
		w := WorkPoint{ChapterID: r.Chapter, Title: r.Title, WorkID: r.WorkID, JobID: r.JobID, Enc: r.Enc}
		pageURL := workPageURL(t, w, kt, ut)
		_, finalURL, body, err := c.Follow(pageURL, browserHeaders)
		if err != nil {
			logf("抓取失败 %s：%v", truncate(r.Title, 20), err)
			continue
		}
		if sessionExpired(finalURL) {
			return fmt.Errorf("会话已失效，先执行 hsc login")
		}
		title := ""
		if m := reTitlePage.FindStringSubmatch(string(body)); m != nil {
			title = m[1]
		}
		if strings.Contains(title, "已批阅") {
			idx := graded
			graded++
			if only >= 0 && idx != only {
				continue
			}
			found = true
			updated += storeGradedAnswers(bank, parseQuiz(string(body)))
			logf("[%d] %s | %s | %d 字节", idx, r.Title, title, len(body))
			continue
		}
		if strings.Contains(title, "查看作业") {
			logDim("跳过（已提交，未批阅） %s", truncate(r.Title, 24))
			continue
		}
		if strings.TrimSpace(title) == "500" || len(body) < 3000 {
			logf("跳过（平台返回错误页，标题 %s，%d 字节） %s", firstNonEmpty(title, "空"), len(body), truncate(r.Title, 20))
			continue
		}
		logDim("跳过（未提交） %s", truncate(r.Title, 24))
	}
	if only >= 0 && !found {
		return fmt.Errorf("没有编号为 %d 的已批阅测验（共 %d 份）", only, graded)
	}
	if graded == 0 {
		logf("没有已批阅的测验")
		return nil
	}
	return savePeekBank(&store, t.CourseID, updated)
}
