package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

// cmdQuizDump 抓取题目
func cmdQuizDump(only int) error {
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
	if _, _, err := verifySite(c, t); err != nil {
		return err
	}

	seen := map[string]bool{}
	var quizzes []Quiz
	ut := ""
	nextIndex := 0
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
		_ = pageURL
		body, err := followChecked(c, pageURL, browserHeaders)
		if err != nil {
			if errors.Is(err, errSessionExpired) {
				return err
			}
			logf("抓取失败 %s：%v", truncate(r.Title, 20), err)
			continue
		}
		html := string(body)
		title := ""
		if m := reTitlePage.FindStringSubmatch(html); m != nil {
			title = m[1]
		}
		// 平台对不同状态返回不同标题：查看作业=已提交，500=服务端异常
		if strings.Contains(title, "已批阅") {
			logDim("跳过（已批阅） %s", truncate(r.Title, 24))
			continue
		}
		if strings.Contains(title, "查看作业") {
			logDim("跳过（已提交，未批阅） %s", truncate(r.Title, 24))
			continue
		}
		if strings.TrimSpace(title) == "500" || len(html) < 3000 {
			logf("跳过（平台返回错误页，标题 %s，%d 字节） %s", firstNonEmpty(title, "空"), len(html), truncate(r.Title, 20))
			continue
		}
		if only >= 0 && nextIndex != only {
			nextIndex++
			continue
		}
		if os.Getenv("HSC_DUMP_QUIZ_HTML") != "" {
			_ = os.WriteFile(statePath("quiz-raw-"+fmt.Sprint(len(quizzes))+".html"), []byte(html), 0o600)
		}
		qs := parseQuiz(html)
		action := ""
		if m := reAction.FindStringSubmatch(html); m != nil {
			if a := reActVal.FindStringSubmatch(m[0]); a != nil {
				action = a[1]
			}
		}
		quizzes = append(quizzes, Quiz{
			Index: nextIndex, Title: firstNonEmpty(r.Title, w.Title), Work: w,
			Action: action, PageURL: pageURL, Hidden: parseHidden(html), Questions: qs,
		})
		logf("[%d] %d 题  %s", nextIndex, len(qs), truncate(r.Title, 24))
		nextIndex++
		if only >= 0 {
			break
		}
		sleepSec(0.2)
	}
	if only >= 0 && len(quizzes) == 0 {
		return fmt.Errorf("没有编号为 %d 的未完成测验（共 %d 份可选）；去掉 --only 执行 hsc quiz dump 查看列表", only, nextIndex)
	}

	if err := writeJSON(statePath("quizzes.json"), quizzes); err != nil {
		return err
	}
	// 人类可读版
	var sb strings.Builder
	total := 0
	for _, q := range quizzes {
		total += len(q.Questions)
		fmt.Fprintf(&sb, "\n===== [%d] %s（%d题）=====\n\n", q.Index, q.Title, len(q.Questions))
		for i, qq := range q.Questions {
			fmt.Fprintf(&sb, "%d %s  [%s qid=%s %s分]\n", i+1, qq.Stem, qq.TypeLabel, qq.QID, qq.Score)
			for _, o := range qq.Options {
				fmt.Fprintf(&sb, "  %s. %s\n", o.Value, o.Text)
			}
		}
	}
	_ = os.WriteFile(statePath("quiz-readable.txt"), []byte(sb.String()), 0o600)
	sort.Slice(quizzes, func(i, j int) bool { return quizzes[i].Index < quizzes[j].Index })
	logf("共 %d 份未完成测验，题目总数 %d", len(quizzes), total)
	return nil
}
