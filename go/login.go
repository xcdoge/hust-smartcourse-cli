package main

import "fmt"

// cmdLogin 统一的登录入口
//
//	hsc login              扫码（默认）
//	hsc login --qr         扫码
//	hsc login --pw         账号密码
//	hsc login --pw --manual [--code=NNNN]
func cmdLogin(args []string) error {
	pw, qr, force := false, false, false
	for _, a := range args {
		switch a {
		case "--pw", "-p", "--password":
			pw = true
		case "--qr", "-q":
			qr = true
		case "--force", "-f":
			force = true
		}
	}
	if pw && qr {
		return fmt.Errorf("--pw 与 --qr 只能选择一个")
	}
	// 先探一次会话，避免扫码或密码登录白等一轮
	if !force && alreadyLoggedIn() {
		outln("已登录，会话仍然有效，无需重新登录")
		fmt.Println("需要强制重新登录时加 --force")
		return nil
	}
	if pw {
		return cmdLoginPw(args)
	}
	return cmdLoginQR(args)
}

// alreadyLoggedIn 判断现有会话是否还能用，能省掉一次扫码空等
func alreadyLoggedIn() bool {
	t, ok := loadTargetIfExists()
	if !ok || t.CourseID == "" {
		return false
	}
	c := newClient(NewJar())
	if loadSession(c) != nil {
		return false
	}
	chapters, _, err := verifySite(c, t)
	return err == nil && chapters > 0
}
