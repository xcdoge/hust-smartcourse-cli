package main

import "strings"

// 平台在三个域名下分别放置不同的 cookie，纯文本粘贴时没有域名信息，
// 只能按字段名推断归属。这张表覆盖实测出现的字段，未列出的归 smartcourse。
var (
	// 统一身份认证域
	cookieHostPass = map[string]bool{
		"castgc": true, "bigipserverpool-icdc-cas2": true, "language": true,
	}
	// 课程平台主域（登录后的用户标识都在这里）
	cookieHostHust = map[string]bool{
		"1731uid": true, "1731enc": true, "1731userinfo": true,
		"uid": true, "_uid": true, "_d": true, "fid": true, "lv": true,
		"p_auth_token": true, "uf": true, "uname": true,
		"vc": true, "vc2": true, "vc3": true, "xxtenc": true,
		"dsstash_log": true,
	}
)

const (
	hostPass        = "pass.hust.edu.cn"
	hostHust        = "hust.edu.cn"
	hostSmartCourse = "smartcourse.hust.edu.cn"
)

// groupCookieByHost 把扁平的 name=value 按已知归属拆到各域名下。
// 实测只把全部字段挂在 smartcourse 下会导致会话校验失败：
// 课程列表接口依赖 hust.edu.cn 下的用户标识。
func groupCookieByHost(kv map[string]string) map[string]map[string]string {
	out := map[string]map[string]string{}
	for k, v := range kv {
		low := strings.ToLower(k)
		host := hostSmartCourse
		switch {
		case cookieHostPass[low]:
			host = hostPass
		case cookieHostHust[low]:
			host = hostHust
		}
		if out[host] == nil {
			out[host] = map[string]string{}
		}
		out[host][k] = v
	}
	return out
}
