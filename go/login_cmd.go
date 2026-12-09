package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	maxLoginAttempts = 4
	minCaptchaConf   = 0.05
)

func newLoggedClient() *Client {
	return newClient(NewJar())
}

// finishLogin 换票 + 保存 cookie（有课程配置时顺带验证章节页）
func finishLogin(c *Client, t Target) error {
	status, err := exchangeTicket(c)
	if err != nil {
		return err
	}
	if err := c.Jar.Save(); err != nil {
		return err
	}
	fmt.Printf("登录成功，cookie 已写入 %s (%s)\n", statePath("cookies.json"), truncate(status, 40))

	// 没有课程配置时，登录到此为止（选课是下一步的事）
	if t.CourseID == "" {
		fmt.Println("\n课程未配置，先执行: hsc init \"<课程链接>\"")

		return nil
	}

	chapters, size, err := verifySite(c, t)
	if err != nil {
		return err
	}
	fmt.Printf("章节页 %d 字节 / %d 个章节\n", size, chapters)
	if chapters == 0 {
		return fmt.Errorf("章节页没解析到章节，可能课程参数不对")
	}
	return nil
}

// cmdLoginPw 账密登录（自动识别验证码 + 重试）
func cmdLoginPw(args []string) error {
	t, _ := loadTargetIfExists()
	creds, err := loadCreds()
	if err != nil {
		return err
	}

	codeFlag := ""
	phoneCode := ""
	manual := false
	for _, a := range args {
		if strings.HasPrefix(a, "--phone-code=") {
			phoneCode = strings.TrimPrefix(a, "--phone-code=")
		}
		if strings.HasPrefix(a, "--code=") {
			codeFlag = strings.TrimPrefix(a, "--code=")
		}
		if a == "--manual" {
			manual = true
		}
		if a == "--save" {
			defer func() {}()
		}
	}

	c := newLoggedClient()
	lt, execution, err := fetchLoginPage(c)

	// 上次触发过二次验证：复用同一个挑战，避免又发一条新验证码
	if phoneCode != "" && fileExists(statePath("login-2fa.json")) {
		var pend map[string]string
		if readJSON(statePath("login-2fa.json"), &pend) == nil && pend["lt"] != "" {
			if err := c.Jar.LoadAs("login-2fa-cookies.json"); err == nil {
				logf("复用上次的登录挑战")
				lt, execution = pend["lt"], pend["execution"]
				codeFlag = firstNonEmpty(pend["code"], codeFlag)
				res, rerr := submitLogin(c, lt, execution, creds.Username, creds.Password, codeFlag, phoneCode)
				if rerr != nil {
					return rerr
				}
				if res.OK {
					_ = os.Remove(statePath("login-2fa.json"))
					return finishLogin(c, t)
				}
				return fmt.Errorf("动态验证码未通过: %s（可能会重新发一条，重跑 hsc login --pw 即可）", res.Message)
			}
		}
	}
	if err != nil {
		return err
	}
	img, err := fetchCaptcha(c)
	if err != nil {
		return err
	}
	ext := "gif"
	if len(img) < 3 || string(img[:3]) != "GIF" {
		ext = "png"
	}
	_ = os.WriteFile(statePath("login-captcha."+ext), img, 0o644)

	if manual || codeFlag != "" {
		code := codeFlag
		if code == "" {
			res, rerr := recognizeCaptcha(img)
			if rerr == nil {
				fmt.Printf("（自动识别: %s conf=%.3f，仅供参照）\n", res.Code, res.Conf)
			}
			fmt.Printf("验证码已存 state/login-captcha.%s，请运行: hsc login-pw --code=XXXX\n", ext)
			return nil
		}
		res, err := submitLogin(c, lt, execution, creds.Username, creds.Password, code, phoneCode)
		if err != nil {
			return err
		}
		if !res.OK {
			return fmt.Errorf("提交失败: %s", res.Message)
		}
		return finishLogin(c, t)
	}

	for attempt := 1; attempt <= maxLoginAttempts; attempt++ {
		if attempt > 1 {
			c = newLoggedClient()
			lt, execution, err = fetchLoginPage(c)
			if err != nil {
				return err
			}
			img, err = fetchCaptcha(c)
			if err != nil {
				return err
			}
		}
		res, rerr := recognizeCaptcha(img)
		if rerr != nil {
			logf("第 %d 次 | 识别失败: %v", attempt, rerr)
			continue
		}
		logf("第%d次  识别 %s  conf=%.3f  位数 %d", attempt, res.Code, res.Conf, res.Count)
		if res.Count != 4 || res.Conf < minCaptchaConf {
			logf("  置信度或位数不足，换一张")
			continue
		}
		out, err := submitLogin(c, lt, execution, creds.Username, creds.Password, res.Code, phoneCode)
		if err != nil {
			return err
		}
		if !out.OK {
			logf("  服务端拒绝: %s", out.Message)
			if out.Need2FA {
				if phoneCode != "" {
					return fmt.Errorf("动态验证码被拒绝，可能已过期；重跑 hsc login --pw 会重新发送")
				}
				return fmt.Errorf("设备指纹变化，需要动态验证码\n" +
					"  验证码已发到你的手机/企业微信，收到后运行：\n" +
					"    hsc login --pw --phone-code=123456\n" +
					"  或者直接用扫码登录，不受设备校验影响：\n" +
					"    hsc login")
			}
			continue
		}
		return finishLogin(c, t)
	}
	return fmt.Errorf("多次尝试未成功")
}

// cmdLoginQR 扫码登录
func cmdLoginQR(args []string) error {
	t, _ := loadTargetIfExists()
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return err
	}
	uuid := hex.EncodeToString(buf)
	content := casURL + "/qyQrLogin?uuid=" + uuid + "&service="
	qrPath := statePath("login-qr.png")
	if err := qrcode.WriteFile(content, qrcode.Medium, 320, qrPath); err != nil {
		return fmt.Errorf("生成二维码失败: %w", err)
	}
	fmt.Printf("二维码已生成: %s\n请用「企业微信 / 华中大微校园」扫码…（最多等 3 分钟）\n", qrPath)

	c := newLoggedClient()
	redirect := ""
	for i := 1; i <= 60; i++ {
		u := fmt.Sprintf("%s/checkQRCodeScan?random=%d&uuid=%s", casURL, nowNano()/1e9, uuid)
		_, _, body, err := c.Follow(u, map[string]string{
			"X-Requested-With": "XMLHttpRequest",
			"Accept":           "application/json, text/javascript, */*; q=0.01",
			"Referer":          casURL + "/login",
		})
		if err != nil {
			logf("  请求异常: %v", err)
		} else if len(strings.TrimSpace(string(body))) > 0 {
			var r struct {
				RedirectURL string `json:"redirect_url"`
			}
			if json.Unmarshal(body, &r) == nil && r.RedirectURL != "" {
				logf("  已扫码")
				redirect = r.RedirectURL
				break
			}
		} else if i%5 == 0 {
			logf("  %d/%d 等待扫码", i, 60)
		}
		sleepSec(3)
	}
	if redirect == "" {
		return fmt.Errorf("3 分钟内没等到扫码结果")
	}
	if _, _, _, err := c.Follow(redirect, nil); err != nil {
		return fmt.Errorf("兑票失败: %w", err)
	}
	return finishLogin(c, t)
}

// cmdCheck 会话体检
func cmdCheck() error {
	t, err := loadTarget()
	if err != nil {
		return err
	}
	c := newClient(NewJar())
	if err := loadSession(c); err != nil {
		return err
	}
	chapters, size, err := verifySite(c, t)
	if err != nil {
		return err
	}
	fmt.Printf("会话有效，章节页 %d 字节，%d 个章节\n", size, chapters)
	return nil
}
