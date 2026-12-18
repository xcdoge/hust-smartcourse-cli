package main

import (
	"fmt"
	"strings"
)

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
