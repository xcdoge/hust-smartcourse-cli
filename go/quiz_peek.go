package main

import (
	"fmt"
)

// cmdQuizPeek 查看某一份作业的批阅页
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
		fmt.Printf("[%d] %s | %s | %d 字节\n", q.Index, q.Title, title, len(body))
	}
	if only >= 0 && !found {
		return fmt.Errorf("没有编号为 %d 的测验（共 %d 份），先执行 hsc quiz dump 查看列表", only, len(quizzes))
	}
	return nil
}
