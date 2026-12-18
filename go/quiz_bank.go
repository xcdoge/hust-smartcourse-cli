package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// 题库缓存：按 qid 记住批阅页确认的正确答案，再次作答同一门课无需调用接口。
//
// 选项类题目存的是「选中选项的文本」，复用时会按文本在当前选项里反查字母，
// 这样即使教师在后台启用选项乱序也不会答错。题干指纹用于防止 qid 被复用到别的题。
// 只由 quiz peek 从已批阅页面回写；solve 和 submit 阶段都不写入。
type BankEntry struct {
	Kind   QuestionKind `json:"kind"`
	Stem   string       `json:"stem"`
	Texts  []string     `json:"texts,omitempty"`
	Answer string       `json:"answer,omitempty"`
	Source string       `json:"source,omitempty"`
}

type Bank map[string]BankEntry

const bankStoreVersion = 2

type BankCourse struct {
	CourseName string `json:"courseName"`
	Entries    Bank   `json:"entries"`
}

type BankStore struct {
	Version int                   `json:"version"`
	Courses map[string]BankCourse `json:"courses"`
}

func bankPath() string { return statePath("qbank.json") }

func newBankStore() BankStore {
	return BankStore{Version: bankStoreVersion, Courses: map[string]BankCourse{}}
}

// loadBankStore 读取按 courseId 分组的题库；旧版平铺题库暂归入「未分类」。
func loadBankStore() BankStore {
	st := newBankStore()
	_ = readJSON(bankPath(), &st)
	if st.Courses == nil {
		st.Courses = map[string]BankCourse{}
	}
	if len(st.Courses) == 0 {
		var legacy Bank
		if readJSON(bankPath(), &legacy) == nil && len(legacy) > 0 {
			st.Courses[""] = BankCourse{CourseName: "未分类（旧版题库）", Entries: legacy}
		}
	}
	st.Version = bankStoreVersion
	return st
}

func saveBankStore(st BankStore) error {
	st.Version = bankStoreVersion
	if st.Courses == nil {
		st.Courses = map[string]BankCourse{}
	}
	return writeJSON(bankPath(), st)
}

// ensureCourse 取某门课的题库；没有就创建，并同步课程名称。
func (st *BankStore) ensureCourse(courseID, courseName string) Bank {
	if st.Courses == nil {
		st.Courses = map[string]BankCourse{}
	}
	c := st.Courses[courseID]
	if courseName != "" {
		c.CourseName = courseName
	}
	if c.Entries == nil {
		c.Entries = Bank{}
	}
	st.Courses[courseID] = c
	return c.Entries
}

// stemFingerprint 题干指纹：去空白、转小写后取 md5
func stemFingerprint(stem string) string {
	norm := strings.ToLower(strings.Join(strings.Fields(stem), ""))
	sum := md5.Sum([]byte(norm))
	return hex.EncodeToString(sum[:])
}

// normOption 选项文本归一，用于比较（容忍大小写与空白差异）
func normOption(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), ""))
}

// letterOfText 在当前选项里找文本对应的字母
func letterOfText(q Question, text string) (string, bool) {
	want := normOption(text)
	for _, o := range q.Options {
		if normOption(o.Text) == want {
			return o.Value, true
		}
	}
	return "", false
}

// answerFromEntry 把一条题库记录里的答案，转成当前题目的答案格式。
func answerFromEntry(e BankEntry, q Question, kind QuestionKind) (any, bool) {
	switch kind {
	case kindChoice:
		if len(e.Texts) == 0 {
			return nil, false
		}
		if l, ok := letterOfText(q, e.Texts[0]); ok {
			return l, true
		}
		return nil, false
	case kindMulti:
		if len(e.Texts) == 0 {
			return nil, false
		}
		var letters []string
		for _, t := range e.Texts {
			l, ok := letterOfText(q, t)
			if !ok {
				return nil, false // 有一个选项找不到就不敢用
			}
			letters = append(letters, l)
		}
		sort.Strings(letters)
		return strings.Join(letters, ""), true
	case kindJudge:
		if e.Answer == "" {
			return nil, false
		}
		return e.Answer, true
	case kindFill:
		if len(e.Texts) == 0 {
			return nil, false
		}
		out := make([]string, len(e.Texts))
		copy(out, e.Texts)
		return out, true
	default: // essay
		if e.Answer == "" {
			return nil, false
		}
		return e.Answer, true
	}
}

// answerFromBank 命中返回答案与 true。先按 qid 找；qid 没有命中时，
// 再按题干 hash 找（同题不同 qid 的变体题），但答案必须一致。
func answerFromBank(b Bank, q Question, kind QuestionKind) (any, bool) {
	fp := stemFingerprint(q.Stem)
	if e, ok := b[q.QID]; ok && e.Kind == kind && e.Source == "graded" && e.Stem == fp {
		if ans, ok := answerFromEntry(e, q, kind); ok {
			return ans, true
		}
	}
	var ans any
	found := false
	for _, e := range b {
		if e.Kind != kind || e.Source != "graded" || e.Stem != fp {
			continue
		}
		got, ok := answerFromEntry(e, q, kind)
		if !ok {
			continue
		}
		if found && !reflect.DeepEqual(ans, got) {
			return nil, false // 同题干 hash 的条目答案互相矛盾，不采用
		}
		ans = got
		found = true
	}
	return ans, found
}

// storeAnswer 写入经过批阅确认的答案。只在 quiz peek 解析到正确答案后调用。
func storeAnswer(b Bank, q Question, kind QuestionKind, ans any) bool {
	e := BankEntry{Kind: kind, Stem: stemFingerprint(q.Stem), Source: "graded"}

	switch v := ans.(type) {
	case string:
		if kind == kindChoice || kind == kindMulti {
			var texts []string
			for _, l := range v {
				for _, o := range q.Options {
					if o.Value == string(l) {
						texts = append(texts, o.Text)
						break
					}
				}
			}
			if len(texts) != len(v) {
				return false // 有字母对不上选项，别存
			}
			e.Texts = texts
			e.Answer = v
		} else {
			e.Answer = v
		}
	case []string:
		e.Texts = append([]string(nil), v...)
	default:
		return false
	}
	b[q.QID] = e
	return true
}

// cmdQuizBank 查看或清空题库缓存
func cmdQuizBank(args []string) error {
	clear := hasFlag(args, "--clear")
	if clear {
		if err := saveBankStore(newBankStore()); err != nil {
			return err
		}
		outln("题库缓存已清空")
		return nil
	}

	st := loadBankStore()
	total := 0
	for _, c := range st.Courses {
		total += len(c.Entries)
	}
	if total == 0 {
		outln("题库为空，执行 quiz peek 可积累")
		return nil
	}

	ids := make([]string, 0, len(st.Courses))
	for id := range st.Courses {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := st.Courses[ids[i]], st.Courses[ids[j]]
		if a.CourseName != b.CourseName {
			return a.CourseName < b.CourseName
		}
		return ids[i] < ids[j]
	})

	outf("题库共 %d 题  %s", total, bankPath())
	for _, id := range ids {
		c := st.Courses[id]
		count := map[QuestionKind]int{}
		for _, e := range c.Entries {
			count[e.Kind]++
		}
		var kinds []string
		for _, k := range []QuestionKind{kindChoice, kindMulti, kindJudge, kindFill, kindEssay} {
			if n := count[k]; n > 0 {
				kinds = append(kinds, fmt.Sprintf("%s %d", k, n))
			}
		}
		name := c.CourseName
		if name == "" {
			name = "未命名课程"
		}
		if id == "" {
			outf("%s  %d 题  %s", name, len(c.Entries), strings.Join(kinds, "，"))
		} else {
			outf("%s  courseId=%s  %d 题  %s", name, id, len(c.Entries), strings.Join(kinds, "，"))
		}
	}
	outln("清空: hsc quiz bank --clear    跳过缓存作答: hsc quiz solve --no-cache")
	return nil
}
