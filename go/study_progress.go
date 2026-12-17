package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strings"
)

// StudyInfo 是学习空间「我学的课」列表卡片上的三项：学分、课时、学习进度。
// 课程列表接口 courselistdata 不返回这三项，只在
// /fyportal-smartcourse/wfw/courselist/course3 这套页面里出现。
type StudyInfo struct {
	Credit   string
	Hours    string
	Progress int
	Known    bool // 是否拿到了学习进度
}

type studyCourseItem struct {
	CourseID string
	ClazzID  string
	PersonID string
	CKEnc    string
	Credit   string
	Hours    string
}

var (
	reStudyItemStart = regexp.MustCompile(`<li class="w_couritem"`)
	reStudyCID       = regexp.MustCompile(`\scid="([0-9]+)"`)
	reStudyClazz     = regexp.MustCompile(`\sclassid="([0-9]+)"`)
	reStudyPerson    = regexp.MustCompile(`\spersonId="([^"]*)"`)
	// 注意属性名是 kcenc（前端也取这个），请求参数里叫 ckenc
	reStudyCKEnc    = regexp.MustCompile(`\skcenc="([^"]*)"`)
	reStudyCredit   = regexp.MustCompile(`学分：\s*([0-9]+(?:\.[0-9]+)?)?`)
	reStudyHours    = regexp.MustCompile(`课时：\s*([0-9]+)`)
	reStudySection  = regexp.MustCompile(`\ssectionId="([^"]*)"`)
	reStudySemester = regexp.MustCompile(`\ssemesterNum="([^"]*)"`)
)

// parseStudyCourseList 解析 getStudyCourse 返回的课程卡片。
func parseStudyCourseList(html string) []studyCourseItem {
	var out []studyCourseItem
	starts := reStudyItemStart.FindAllStringIndex(html, -1)
	for i, pos := range starts {
		end := len(html)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		block := html[pos[0]:end]
		m := reStudyCID.FindStringSubmatch(block)
		if m == nil {
			continue
		}
		item := studyCourseItem{CourseID: m[1]}
		if m := reStudyClazz.FindStringSubmatch(block); m != nil {
			item.ClazzID = m[1]
		}
		if m := reStudyPerson.FindStringSubmatch(block); m != nil {
			item.PersonID = m[1]
		}
		if m := reStudyCKEnc.FindStringSubmatch(block); m != nil {
			item.CKEnc = m[1]
		}
		if m := reStudyCredit.FindStringSubmatch(block); m != nil {
			item.Credit = strings.TrimSpace(m[1])
		}
		if m := reStudyHours.FindStringSubmatch(block); m != nil {
			item.Hours = m[1]
		}
		if item.ClazzID == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

// fetchStudyProgress 取一门课的学习进度（rwdscore，0-100）。
func fetchStudyProgress(c *Client, it studyCourseItem) (int, bool) {
	u := fmt.Sprintf("%s/fyportal-smartcourse/fyportal/wfw/courselist/getstudyprogress?personId=%s&classId=%s&courseId=%s&ckenc=%s",
		smartOrigin, url.QueryEscape(it.PersonID), url.QueryEscape(it.ClazzID), url.QueryEscape(it.CourseID), url.QueryEscape(it.CKEnc))
	_, _, body, err := c.Follow(u, map[string]string{
		"Referer":          smartOrigin + "/fyportal-smartcourse/wfw/courselist/course3",
		"X-Requested-With": "XMLHttpRequest",
	})
	if err != nil {
		return 0, false
	}
	var r struct {
		Status   bool    `json:"status"`
		RwdScore float64 `json:"rwdscore"`
	}
	if json.Unmarshal(body, &r) != nil || !r.Status {
		return 0, false
	}
	return int(math.Round(r.RwdScore)), true
}

// fetchStudyInfos 取整个「学习空间 → 我学的课」列表的学分、课时与学习进度。
// 键是 courseId + "/" + clazzId。
func fetchStudyInfos(c *Client) (map[string]StudyInfo, error) {
	pageURL := smartOrigin + "/fyportal-smartcourse/wfw/courselist/course3"
	_, finalURL, page, err := c.Follow(pageURL, nil)
	if err != nil {
		return nil, err
	}
	if sessionExpired(finalURL) {
		return nil, fmt.Errorf("会话已失效，先执行 hsc login")
	}
	html := string(page)
	sec := ""
	if m := reStudySection.FindStringSubmatch(html); m != nil {
		sec = m[1]
	}
	sem := ""
	if m := reStudySemester.FindStringSubmatch(html); m != nil {
		sem = m[1]
	}
	if sec == "" || sem == "" {
		return nil, fmt.Errorf("学习空间页面没有学期参数，页面结构可能有变")
	}

	u := fmt.Sprintf("%s/fyportal-smartcourse/fyportal/wfw/courselist/getStudyCourse?searchKcxzid=&moreplat=0&sectionId=%s&semesterNum=%s&coursesource=0&coursename=&searchkkstatus=0&belongSchoolId=0&labelid=0",
		smartOrigin, url.QueryEscape(sec), url.QueryEscape(sem))
	_, _, body, err := c.Follow(u, map[string]string{
		"Referer":          pageURL,
		"X-Requested-With": "XMLHttpRequest",
	})
	if err != nil {
		return nil, err
	}
	items := parseStudyCourseList(string(body))
	if len(items) == 0 {
		return nil, fmt.Errorf("学习空间课程列表没有解析到条目")
	}

	infos := make([]StudyInfo, len(items))
	parallelEach(len(items), 8, func(i int) {
		it := items[i]
		infos[i] = StudyInfo{Credit: it.Credit, Hours: it.Hours}
		if it.CKEnc == "" {
			return
		}
		if p, ok := fetchStudyProgress(c, it); ok {
			infos[i].Progress = p
			infos[i].Known = true
		}
	})

	out := make(map[string]StudyInfo, len(items))
	for i, it := range items {
		out[it.CourseID+"/"+it.ClazzID] = infos[i]
	}
	return out, nil
}
