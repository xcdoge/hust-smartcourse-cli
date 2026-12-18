package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// 备用登录通道：平台拦截扫码与账密时，从浏览器导入 cookie。
//
//	hsc import              读 state/cookie.txt 或 state/cookies.txt（取较新的一份）
//	hsc import <文件>       指定来源文件
//	hsc import --check      只校验现有登录态
var (
	reCurlCookie  = regexp.MustCompile(`(?i)(?:-H|--header)\s+['"]cookie:\s*([^'"]+)['"]`)
	reCookieHead  = regexp.MustCompile(`(?i)^cookie\s*:\s*`)
	reKVSeparator = regexp.MustCompile(`[;\r\n]+`)
	// 粘贴时常见的属性字段，不是真正的 cookie
	cookieAttrs = map[string]bool{
		"path": true, "domain": true, "expires": true, "secure": true,
		"httponly": true, "samesite": true, "max-age": true, "priority": true,
	}
)

func cmdImport(args []string) error {
	checkOnly := false
	src := ""
	for _, a := range args {
		switch {
		case a == "--check":
			checkOnly = true
		case !strings.HasPrefix(a, "-"):
			src = a
		}
	}

	if checkOnly {
		c := newClient(NewJar())
		if err := c.Jar.Load(); err != nil {
			return fmt.Errorf("没有可校验的登录态，先执行 hsc import 或 hsc login")
		}
		return verifyImported(c)
	}

	path := src
	if path == "" {
		path = pickCookieSource()
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		// 最常见的是文件还没放，这时不要把 Go 的英文原始错误一并抛出
		if os.IsNotExist(err) {
			return fmt.Errorf("未找到 cookie 文件 %s；请将浏览器的 cookie 保存到该文件后重新执行", path)
		}
		return fmt.Errorf("无法读取 cookie 文件 %s：%v", path, err)
	}
	data, err := parseCookieText(string(raw))
	if err != nil {
		return err
	}
	// 已有登录态时合并而不是覆盖。浏览器常只导出业务域名的 cookie，
	// 直接覆盖会丢掉 hust.edu.cn 等域名下的字段，导入后会话照样失效。
	var old map[string]map[string]string
	_ = readJSON(statePath("cookies.json"), &old)
	merged := mergeCookieMaps(old, data)
	jar := NewJar()
	jar.Restore(merged)
	oldUID := lastAccountUID()
	if err := jar.SaveAs("cookies.json"); err != nil {
		return fmt.Errorf("写入 state/auth/cookies.json 失败：%w", err)
	}
	if accountChanged(oldUID, jar.UID()) {
		clearCourseSelection()
		outln("已切换账号，课程选择已清除；请重新执行 hsc init")
	}
	rememberAccountUID(jar.UID())
	total := 0
	var hosts []string
	for host, kv := range data {
		total += len(kv)
		hosts = append(hosts, host)
	}
	kept := len(merged) - len(data)
	msg := fmt.Sprintf("已导入 %d 个 cookie（%s）", total, strings.Join(hosts, "、"))
	if kept > 0 {
		msg += fmt.Sprintf("，另保留 %d 个已有域名的登录态", kept)
	}
	outf("%s，写入 state/auth/cookies.json", msg)
	return verifyImported(newClient(jar))
}

// mergeCookieMaps 把 add 叠加到 old 上，同域名同名字段以 add 为准
func mergeCookieMaps(old, add map[string]map[string]string) map[string]map[string]string {
	out := map[string]map[string]string{}
	for host, kv := range old {
		cp := make(map[string]string, len(kv))
		for k, v := range kv {
			cp[k] = v
		}
		out[host] = cp
	}
	for host, kv := range add {
		if out[host] == nil {
			out[host] = map[string]string{}
		}
		for k, v := range kv {
			out[host][k] = v
		}
	}
	return out
}

// pickCookieSource 在两个惯用文件名里取较新的一份，避免读到旧快照
func pickCookieSource() string {
	cands := []string{statePath("cookie.txt"), statePath("cookies.txt")}
	best := ""
	var bestMod int64
	for _, p := range cands {
		if fi, err := os.Stat(p); err == nil && fi.ModTime().UnixNano() > bestMod {
			best, bestMod = p, fi.ModTime().UnixNano()
		}
	}
	if best != "" {
		return best
	}
	return cands[0]
}

// verifyImported 用课程列表接口确认导入的会话是否真的可用
func verifyImported(c *Client) error {
	list, err := fetchCourseList(c)
	if err != nil {
		return fmt.Errorf("已写入，但会话校验未通过：%w。浏览器导出的 cookie 可能不完整，请确认同时包含 hust.edu.cn 与 smartcourse.hust.edu.cn 两个域名后重新导出", err)
	}
	logOK("会话有效，课程列表返回 %d 门课程", len(list))
	return nil
}

// parseCookieText 支持四种粘贴格式：Copy as cURL、JSON、DevTools 表格、纯 name=value
func parseCookieText(raw string) (map[string]map[string]string, error) {
	t := strings.TrimSpace(raw)
	if t == "" {
		return nil, fmt.Errorf("cookie 内容为空")
	}

	// 1) DevTools 的 Copy as cURL，从命令里抠 cookie 头
	if strings.HasPrefix(strings.ToLower(t), "curl") || reCurlCookie.MatchString(t) {
		m := reCurlCookie.FindStringSubmatch(t)
		if m == nil {
			return nil, fmt.Errorf("这段 cURL 命令中没有 cookie 头")
		}
		return parseCookieKV(m[1])
	}

	// 2) JSON：{host: {name: value}} 或直接 {name: value}
	if strings.HasPrefix(t, "{") {
		return parseCookieJSON(t)
	}

	// 3) 纯文本，兼容表格复制出来的 TSV
	return parseCookieKV(t)
}

func parseCookieJSON(t string) (map[string]map[string]string, error) {
	var raw map[string]any
	if err := json.Unmarshal([]byte(t), &raw); err != nil {
		return nil, fmt.Errorf("cookie JSON 解析失败：%w", err)
	}
	// 判断是「按域名分组」还是「扁平的 name=value」
	byHost := true
	for _, v := range raw {
		if _, ok := v.(map[string]any); !ok {
			byHost = false
			break
		}
	}
	out := map[string]map[string]string{}
	if byHost {
		for host, v := range raw {
			kv := map[string]string{}
			for k, vv := range v.(map[string]any) {
				kv[k] = fmt.Sprint(vv)
			}
			if len(kv) > 0 {
				out[host] = kv
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("JSON 中没有可用的 cookie")
		}
		return out, nil
	}
	kv := map[string]string{}
	for k, v := range raw {
		kv[k] = fmt.Sprint(v)
	}
	if len(kv) == 0 {
		return nil, fmt.Errorf("JSON 中没有可用的 cookie")
	}
	// 扁平的 name=value 同样按字段名推断域名归属
	return groupCookieByHost(kv), nil
}

func parseCookieKV(text string) (map[string]map[string]string, error) {
	s := strings.TrimSpace(text)
	s = strings.Trim(s, "\"'`")
	s = reCookieHead.ReplaceAllString(s, "")

	kv := map[string]string{}
	if strings.Contains(s, "\t") {
		// DevTools「应用 -> Cookies」表格：name<TAB>value<TAB>domain...
		for i, line := range strings.Split(s, "\n") {
			f := strings.Split(line, "\t")
			if len(f) < 2 {
				continue
			}
			k := strings.TrimSpace(f[0])
			v := strings.TrimSpace(f[1])
			// 首行可能是表头，不能当成 cookie
			if i == 0 && strings.EqualFold(k, "name") && strings.EqualFold(v, "value") {
				continue
			}
			if k == "" || strings.ContainsAny(k, " \t") || cookieAttrs[strings.ToLower(k)] {
				continue
			}
			kv[k] = v
		}
	} else {
		for _, part := range reKVSeparator.Split(s, -1) {
			p := strings.TrimSpace(part)
			if p == "" {
				continue
			}
			i := strings.Index(p, "=")
			if i <= 0 {
				continue
			}
			k := strings.TrimSpace(p[:i])
			v := strings.TrimSpace(p[i+1:])
			if k == "" || strings.ContainsAny(k, " \t") || cookieAttrs[strings.ToLower(k)] {
				continue
			}
			kv[k] = v
		}
	}
	if len(kv) == 0 {
		return nil, fmt.Errorf("未从内容中解析出任何 name=value")
	}
	return groupCookieByHost(kv), nil
}
