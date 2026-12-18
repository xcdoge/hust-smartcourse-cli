package main

import "fmt"

// cmdLogin 统一的登录入口
//
//	hsc login              默认：本地有可用凭据时走账号密码，否则扫码
//	hsc login --qr         扫码
//	hsc login --pw         账号密码
//	hsc login --pw --manual [--code=NNNN]
func cmdLogin(args []string) error {
	pw := hasFlag(args, "--pw") || hasFlag(args, "--password")
	qr := hasFlag(args, "--qr")
	force := hasFlag(args, "--force")
	if pw && qr {
		return fmt.Errorf("--pw 与 --qr 只能选择一个")
	}
	// 先检查一次会话，避免扫码或密码登录的无谓等待
	if !force && alreadyLoggedIn() {
		outln("已登录，会话仍然有效，无需重新登录；如需强制重新登录，请加 --force")
		return nil
	}
	if pw {
		return cmdLoginPw(args)
	}
	if !qr && hasUsableCreds() {
		logf("检测到本地凭据，使用账号密码登录")
		return cmdLoginPw(args)
	}
	return cmdLoginQR(args)
}

// hasUsableCreds 判断本地是否存有可读出的凭据，有则默认不必扫码
func hasUsableCreds() bool {
	creds, err := loadCreds()
	if err != nil {
		return false
	}
	j := NewJar()
	if j.Load() == nil {
		if name := cookieUsername(j); name != "" && !sameUsername(name, creds.Username) {
			return false
		}
	}
	return true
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
