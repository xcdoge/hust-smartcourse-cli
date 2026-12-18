package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Answer 支持字符串、布尔或字符串数组。
// 必须用别名（=）而不是定义类型，否则 encoding/json 会当成 []byte 处理成 base64。
type Answer = json.RawMessage

func answerAsString(a Answer) (string, []string) {
	var s string
	if err := json.Unmarshal(a, &s); err == nil {
		return s, nil
	}
	var arr []string
	if err := json.Unmarshal(a, &arr); err == nil {
		return "", arr
	}
	var iface any
	if err := json.Unmarshal(a, &iface); err == nil {
		switch v := iface.(type) {
		case bool:
			if v {
				return "true", nil
			}
			return "false", nil
		case float64:
			return fmt.Sprintf("%v", v), nil
		}
	}
	return "", nil
}

// isLoginPageText 判断交卷返回的 HTML 是不是登录页。
// 会话中途失效时平台不报错，而是把登录页当结果返回，只能依据标题识别。
// buildAnswerForm 把一份测验的答案填进表单，返回表单与已填题数。
// 隐藏域、answerwqbid 与每题答案都在这里处理；enc 由调用方在 validate 之后补上。
func buildAnswerForm(q Quiz, ans map[string]Answer) (url.Values, int) {
	form := url.Values{}
	for k, v := range q.Hidden {
		form.Set(k, v)
	}
	form.Set("pyFlag", "")

	var qids []string
	for _, qq := range q.Questions {
		if qq.QID != "" {
			qids = append(qids, qq.QID)
		}
	}
	form.Set("answerwqbid", strings.Join(qids, ",")+",")

	filled := 0
	for _, qq := range q.Questions {
		raw, ok := ans[qq.QID]
		if !ok {
			continue
		}
		str, arr := answerAsString(raw)
		if str == "" && len(arr) == 0 {
			continue
		}
		if qq.QType == 2 || strings.Contains(qq.TypeLabel, "填空") {
			parts := arr
			if len(parts) == 0 {
				parts = strings.Split(str, "||")
			}
			type item struct {
				Content string `json:"content"`
				Name    string `json:"name"`
			}
			var items []item
			for i, p := range parts {
				items = append(items, item{Content: p, Name: fmt.Sprint(i + 1)})
				form.Set(fmt.Sprintf("answerEditor%s%d", qq.QID, i+1), p)
			}
			b, _ := json.Marshal(items)
			form.Set("answer"+qq.QID, string(b))
		} else if len(arr) > 0 {
			form.Set("answer"+qq.QID, strings.Join(arr, ""))
		} else {
			form.Set("answer"+qq.QID, str)
		}
		// answertype 必须沿用页面隐藏域，不要用推断的题型覆盖
		if form.Get("answertype"+qq.QID) == "" {
			form.Set("answertype"+qq.QID, fmt.Sprint(qq.QType))
		}
		filled++
	}
	return form, filled
}

// resolveSubmitAction 把页面给的 form action 归一成 /mooc-ans/work/ 下的端点。
// 页面会给出三种形态，按页面路径直接 resolve 相对地址会拼成 404 的 /api/ 路径。
func resolveSubmitAction(q Quiz) string {
	action := q.Action
	switch {
	case action == "":
		return smartOrigin + "/mooc-ans/work/addStudentWorkNewWeb"
	case strings.HasPrefix(action, "addStudentWorkNewWeb"):
		return smartOrigin + "/mooc-ans/work/" + action
	case strings.Contains(action, "/mooc-ans/api/addStudentWorkNewWeb"):
		action = strings.Replace(action, "/mooc-ans/api/addStudentWorkNewWeb",
			"/mooc-ans/work/addStudentWorkNewWeb", 1)
		return resolveURL(q.PageURL, action)
	default:
		return resolveURL(q.PageURL, action)
	}
}

// submitEndpoint 在端点后追加交卷的固定参数
func submitEndpoint(action string) string {
	sep := "?"
	if strings.Contains(action, "?") {
		sep = "&"
	}
	return action + sep + "ua=pc&formType=post&saveStatus=1&pos=&version=1"
}

// submitReason 从平台返回里取出可读原因，不打整坨 JSON
func submitReason(msg string) string {
	var out struct {
		Msg    string `json:"msg"`
		Error  string `json:"error"`
		Status bool   `json:"status"`
	}
	if err := json.Unmarshal([]byte(msg), &out); err == nil {
		if m := firstNonEmpty(out.Msg, out.Error); m != "" {
			return strings.TrimSpace(m)
		}
		if !out.Status {
			return "服务端返回 status=false"
		}
	}
	return "平台返回无法解析的内容"
}

// cmdQuizSubmit 交卷；dry 为 true 时只列答案，不提交
func cmdQuizSubmit(only int, dry bool) error {
	t, err := loadTarget()
	if err != nil {
		return err
	}
	var quizzes []Quiz
	if err := readJSON(statePath("quizzes.json"), &quizzes); err != nil {
		return fmt.Errorf("缺少 state/quizzes.json，先执行 hsc quiz dump")
	}
	answers := map[string]map[string]Answer{}
	if err := readJSON(statePath("answers.json"), &answers); err != nil {
		return fmt.Errorf("缺少 state/quiz/answers.json，请执行 hsc quiz solve 或手动填写")
	}
	if _, _, err := verifySite(c0Client(), t); err != nil {
		return err
	}
	okCount, skipCount, failCount := 0, 0, 0
	dryCount, dryQ, dryBlank := 0, 0, 0
	var relogin reloginState
	needRelogin := false
	for _, q := range quizzes {
		if only >= 0 && q.Index != only {
			continue
		}
		ans, has := answers[fmt.Sprint(q.Index)]
		if !has || len(ans) == 0 {
			// dry 是给用户看的预览，整段走 stdout，避免与 stderr 交错后顺序错乱
			if dry {
				outf("[%d] 没有答案，跳过 %s", q.Index, truncate(q.Title, 20))
			} else {
				logf("[%d] 没有答案，跳过 %s", q.Index, truncate(q.Title, 20))
			}
			skipCount++
			continue
		}
		if dry {
			filled, missing, shown := 0, 0, 0
			outf("[%d] %s  题目 %d", q.Index, truncate(q.Title, 24), len(q.Questions))
			for _, qq := range q.Questions {
				raw, ok := ans[qq.QID]
				text := ""
				if ok {
					str, arr := answerAsString(raw)
					text = str
					if len(arr) > 0 {
						text = strings.Join(arr, " | ")
					}
				}
				if text == "" {
					missing++
					continue
				}
				filled++
				if shown < 20 {
					outln(fmt.Sprintf("    %s  %-6s %s", qq.QID, truncate(qq.TypeLabel, 6), truncate(text, 60)))
					shown++
				}
			}
			if filled > shown {
				outln(fmt.Sprintf("    其余 %d 题略", filled-shown))
			}
			outln(fmt.Sprintf("    已答 %d，未答 %d", filled, missing))
			dryCount++
			dryQ += filled
			dryBlank += missing
			continue
		}
		// 上一份因登录态失效而失败时，先续一次登录再提交这一份
		if needRelogin && relogin.canTry() {
			needRelogin = false
			if !relogin.attempt(c0Client(), "上一份提交失败疑似登录态失效，尝试自动重新登录", "已重新登录，继续提交") {
				break
			}
		}
		// 交卷前先 /work/validate
		validateU := fmt.Sprintf("%s/mooc-ans/work/validate?classId=%s&courseId=%s&knowledgeId=%s&cpi=%s",
			smartOrigin, t.ClazzID, t.CourseID, q.Work.ChapterID, t.CPI)
		vEnc := ""
		if _, _, vb, verr := c0Follow(validateU, q.PageURL); verr == nil {
			var arr []any
			if json.Unmarshal(vb, &arr) == nil && len(arr) > 0 {
				vEnc = fmt.Sprint(arr[0])
			}
		}

		vEncSet := vEnc
		form, filled := buildAnswerForm(q, ans)
		form.Set("enc", vEncSet)

		action := submitEndpoint(resolveSubmitAction(q))

		c := c0Client()
		_, body, err := c.Do("POST", action, form, map[string]string{
			"X-Requested-With": "XMLHttpRequest",
			"Content-Type":     "application/x-www-form-urlencoded; charset=UTF-8",
			"Referer":          q.PageURL,
			"Origin":           smartOrigin,
		})
		msg := strings.TrimSpace(string(body))
		if err != nil {
			logErr("[%d] 提交失败：%v", q.Index, err)
			if shouldRelogin(err) {
				needRelogin = true
			}
			failCount++
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(msg), "<") {
			failCount++
			reason := "平台返回 HTML 错误页"
			if m := reTitlePage.FindStringSubmatch(msg); m != nil {
				reason += "（标题 " + strings.TrimSpace(m[1]) + "）"
			}
			if regexp.MustCompile(`查看作业|已提交|已批阅`).MatchString(msg) {
				reason = "作业已提交过，不能重复提交"
			} else if isLoginPageText(msg) {
				// 会话在交卷途中失效，平台会返回登录页
				needRelogin = true
			}
			logErr("[%d] 提交失败：%s", q.Index, reason)
			continue
		}
		ok := strings.Contains(msg, `"status":true`) || strings.Contains(msg, "success")
		if ok {
			okCount++
			logOK("[%d] %d/%d 题  已提交", q.Index, filled, len(q.Questions))
		} else {
			failCount++
			logErr("[%d] 提交失败：%s", q.Index, submitReason(msg))
		}
		sleepSec(0.3)
	}
	if dry {
		if dryCount == 0 {
			outln("没有可提交的测验，quizzes.json 中无未完成项")
			return nil
		}
		outf("预演完成：%d 份测验，已答 %d 题，未答 %d 题；去掉 --dry 后即可提交", dryCount, dryQ, dryBlank)
		return nil
	}
	if okCount+skipCount+failCount == 0 {
		logf("没有可提交的测验，quizzes.json 中无未完成项")
		return nil
	}
	switch {
	case relogin.failed:
		logf("提交完成：成功 %d，跳过 %d，失败 %d（自动登录失败，请手动执行 hsc login 后重新运行）", okCount, skipCount, failCount)
	case relogin.used > 0:
		logf("提交完成：成功 %d，跳过 %d，失败 %d（中途重新登录 %d 次）", okCount, skipCount, failCount, relogin.used)
	default:
		logf("提交完成：成功 %d，跳过 %d，失败 %d", okCount, skipCount, failCount)
	}
	return nil
}

// 复用同一个 jar 的客户端（交卷要持续用同一会话）
var sharedClient *Client

func c0Client() *Client {
	if sharedClient == nil {
		sharedClient = newClient(NewJar())
		_ = sharedClient.Jar.Load()
	}
	return sharedClient
}

func c0Follow(u, referer string) (*Client, string, []byte, error) {
	c := c0Client()
	h := map[string]string{"X-Requested-With": "XMLHttpRequest"}
	if referer != "" {
		h["Referer"] = referer
	}
	_, finalURL, body, err := c.Follow(u, h)
	return c, finalURL, body, err
}
