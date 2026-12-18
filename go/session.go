package main

import (
	"errors"
	"fmt"
	"strings"
)

// errSessionExpired 是会话失效的统一错误。重登判断先认这个类型，不再依赖调用方
// 把中文字符串原样传下去；isSessionLost 里的文字匹配只作为兼容兜底。
var errSessionExpired = errors.New("会话已失效，先执行 hsc login")

// sessionClient 建一个已加载登录态的客户端。绝大部分命令都从这两步开始。
func sessionClient() (*Client, error) {
	c := newClient(NewJar())
	if err := loadSession(c); err != nil {
		return nil, err
	}
	return c, nil
}

// loadSession 读取登录态，失败时给出可操作的提示而不是裸路径
func loadSession(c *Client) error {
	if !fileExists(statePath("cookies.json")) {
		return fmt.Errorf("未登录，请先执行 hsc login")
	}
	if err := c.Jar.Load(); err != nil {
		return fmt.Errorf("登录态损坏，请重新执行 hsc login：%w", err)
	}
	if c.Jar.Count() == 0 {
		return fmt.Errorf("未登录，请先执行 hsc login")
	}
	reconcileAccountFromJar(c.Jar)
	return nil
}

// sessionExpired 判断请求最终是否被导向登录相关页面。
// 会话失效时平台会把请求跳到 /logout、passport 或 CAS 登录页；
// 各命令若只看页面内容，会把这种情况误报成「平台页面结构有变」。
// 实测失效会话请求 courselistdata 会 302 到 passport-smartcourse/login，
// 再跳到 https://pass.hust.edu.cn/cas/login，因此四个标记都要判。
func sessionExpired(finalURL string) bool {
	for _, marker := range []string{"/logout", "passport", "pass.hust.edu.cn", "/cas/login"} {
		if strings.Contains(finalURL, marker) {
			return true
		}
	}
	return false
}

// followChecked 统一 GET 并识别被重定向到登录页的情况。需要读页面内容的抓取都应
// 走这里，而不是每个调用点各自 Follow + 检查 finalURL；这样新增入口也不会漏判。
// 会话失效时仍返回 body，调用方需要报页面大小时可以用。
func followChecked(c *Client, rawURL string, extra map[string]string) ([]byte, error) {
	_, finalURL, body, err := c.Follow(rawURL, extra)
	if err != nil {
		return body, err
	}
	if sessionExpired(finalURL) {
		return body, errSessionExpired
	}
	return body, nil
}

func isSessionLost(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errSessionExpired) {
		return true
	}
	s := err.Error()
	return strings.Contains(s, "会话") || strings.Contains(s, "登录")
}

// isLoginPageText 识别平台把请求转到登录页时返回的 HTML。
func isLoginPageText(html string) bool {
	title := html
	if m := reTitlePage.FindStringSubmatch(html); m != nil {
		title = strings.TrimSpace(m[1])
	}
	if rs := []rune(title); len(rs) > 200 {
		title = string(rs[:200])
	}
	for _, kw := range []string{"登录", "登陆", "统一身份认证", "认证"} {
		if strings.Contains(title, kw) {
			return true
		}
	}
	return false
}
