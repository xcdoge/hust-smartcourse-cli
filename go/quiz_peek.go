package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var reFillBlankLabel = regexp.MustCompile(`第\s*[0-9一二三四五六七八九十]+\s*空\s*[:：]?`)

// gradeAnswerText 取批阅页中某类答案的文本，并去掉“正确答案：”前缀。
func gradeAnswerText(block string, re *regexp.Regexp) string {
	for _, m := range re.FindAllStringSubmatch(block, -1) {
		s := strings.TrimSpace(stripTags(m[1]))
		s = strings.TrimSpace(strings.TrimPrefix(s, "正确答案："))
		s = strings.TrimSpace(strings.TrimPrefix(s, "正确答案:"))
		if s != "" {
			return s
		}
	}
	return ""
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
		if q.QID == "" || strings.TrimSpace(q.Correct) == "" {
			continue
		}
		val, ok := gradedAnswerValue(q, q.Correct)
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
	if t, terr := loadTarget(); terr == nil {
		if _, _, verr := verifySite(c, t); verr != nil {
			return verr
		}
	}
	if len(quizzes) == 0 {
		return fmt.Errorf("没有可查看的测验，先执行 hsc quiz dump")
	}
	bank := loadBank()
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
		fmt.Printf("[%d] %s | %s | %d 字节\n", q.Index, q.Title, title, len(body))
	}
	if only >= 0 && !found {
		return fmt.Errorf("没有编号为 %d 的测验（共 %d 份），先执行 hsc quiz dump 查看列表", only, len(quizzes))
	}
	if updated > 0 {
		if err := saveBank(bank); err != nil {
			return fmt.Errorf("题库保存失败：%w", err)
		}
		logf("已从批阅页写入题库 %d 题", updated)
	} else {
		logf("本次批阅页没有可用的正确答案，题库未更新")
	}
	return nil
}
