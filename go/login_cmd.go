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
	oldUID := lastAccountUID()
	_, err := exchangeTicket(c)
	if err != nil {
		return err
	}
	if err := c.Jar.Save(); err != nil {
		return err
	}
	newUID := c.Jar.UID()
	if accountChanged(oldUID, newUID) {
		clearCourseSelection()
		t = Target{}
	}
	rememberAccount(newUID, cookieUsername(c.Jar))
	outf("登录成功，cookie 已写入 %s", statePath("cookies.json"))

	// 没有课程配置时，登录到此为止（选课是下一步的事）
	if t.CourseID == "" {
		outf("课程未配置，先执行: hsc init " + "\"<课程链接>\"")

		return nil
	}

	chapters, size, err := verifySite(c, t)
	if err != nil {
		return err
	}
	outf("章节页 %d 字节 / %d 个章节", size, chapters)
	if chapters == 0 {
		return fmt.Errorf("章节页未解析到章节，课程参数可能有误，请重新执行 hsc init <序号>")
	}
	return nil
}

// autoRelogin 供长任务在会话中途失效时使用：用本地加密凭据重新登录一次，
// 成功后把新的 cookie 重新载入当前 client。调用方负责限制次数。
func autoRelogin(c *Client) error {
	if !fileExists(statePath("cred.enc.json")) {
		return fmt.Errorf("没有可用的加密凭据，需手动执行 hsc login --pw")
	}
	creds, err := loadCreds()
	if err != nil {
		return err
	}
	name := currentAccountUsername()
	if name == "" {
		name = cookieUsername(c.Jar)
	}
	if name != "" && !sameUsername(name, creds.Username) {
		return fmt.Errorf("本地保存的凭据属于另一个账号，不能用于自动重新登录；请手动执行 hsc login --qr 或更新本地凭据")
	}
	if err := cmdLoginPw(nil); err != nil {
		return err
	}
	if err := c.Jar.Load(); err != nil {
		return fmt.Errorf("重新登录成功但读取登录态失败：%w", err)
	}
	return nil
}

// isSessionLost 判断错误是否由会话失效引起，这类错误值得重新登录后再试。
// 文案里只要提到「会话」或「登录」，就说明登录态本身有问题。
func isSessionLost(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "会话") || strings.Contains(s, "登录")
}

// cmdLoginPw 账密登录（自动识别验证码 + 重试）
func cmdLoginPw(args []string) error {
	t, _ := loadTargetIfExists()
	creds, err := loadCreds()
	if err != nil {
		return err
	}

	codeFlag := strFlag(args, "--code", "")
	phoneCode := strFlag(args, "--phone-code", "")
	manual := hasFlag(args, "--manual")

	c := newLoggedClient()
	lt, execution, err := fetchLoginPage(c)

	// 上次触发过二次验证：复用同一个挑战，避免又发一条新验证码
	if phoneCode != "" && fileExists(statePath("login-2fa.json")) {
		var pend map[string]string
		if readJSON(statePath("login-2fa.json"), &pend) == nil && pend["lt"] != "" {
			if err := c.Jar.LoadAs("login-2fa-cookies.json"); err == nil {
				logf("复用上次的挑战")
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
				return fmt.Errorf("动态验证码未通过：%s；请重新执行 hsc login 获取新的验证码", res.Message)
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
	_ = os.WriteFile(statePath("login-captcha."+ext), img, 0o600)

	if manual || codeFlag != "" {
		code := codeFlag
		if code == "" {
			res, rerr := recognizeCaptcha(img)
			if rerr == nil {
				outf("（自动识别: %s conf=%.3f，仅供参照）", res.Code, res.Conf)
			}
			outf("验证码已存 state/auth/login-captcha.%s，请运行: hsc login --pw --code=XXXX", ext)
			return nil
		}
		res, err := submitLogin(c, lt, execution, creds.Username, creds.Password, code, phoneCode)
		if err != nil {
			return err
		}
		if !res.OK {
			return fmt.Errorf("提交失败：%s", res.Message)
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
			logf("置信度或位数不足，请更换一张")
			continue
		}
		out, err := submitLogin(c, lt, execution, creds.Username, creds.Password, res.Code, phoneCode)
		if err != nil {
			return err
		}
		if !out.OK {
			if out.Need2FA {
				if phoneCode != "" {
					return fmt.Errorf("动态验证码未通过，可能已过期；请重新执行 hsc login 获取新的验证码")
				}
				logf("平台要求动态验证码，验证码已发送")
				return fmt.Errorf("终端疑似发生变化，平台要求动态验证码（验证码已发送）\n" +
					"  hsc login --pw --phone-code=xxxxxx\n" +
					"  或改用扫码，不受设备校验影响：hsc login --qr")
			}
			logf("服务端拒绝: %s", out.Message)
			continue
		}
		return finishLogin(c, t)
	}
	return fmt.Errorf("验证码多次未通过，可手动指定：hsc login --pw --manual --code=XXXX")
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
		return fmt.Errorf("生成二维码失败：%w", err)
	}
	_ = os.Chmod(qrPath, 0o600)
	outf("二维码已生成: %s", qrPath)
	outln("请用「企业微信 / 华中大微校园」扫码…（最多等 3 分钟）")

	c := newLoggedClient()
	redirect := ""
	const (
		qrWaitSeconds = 180 // 最多等待 3 分钟
		qrPollSeconds = 3
	)
	for i := 1; i <= qrWaitSeconds/qrPollSeconds; i++ {
		u := fmt.Sprintf("%s/checkQRCodeScan?random=%d&uuid=%s", casURL, nowNano()/1e9, uuid)
		_, _, body, err := c.Follow(u, map[string]string{
			"X-Requested-With": "XMLHttpRequest",
			"Accept":           "application/json, text/javascript, */*; q=0.01",
			"Referer":          casURL + "/login",
		})
		if err != nil {
			logf("请求异常: %v", err)
		} else if len(strings.TrimSpace(string(body))) > 0 {
			var r struct {
				RedirectURL string `json:"redirect_url"`
			}
			if json.Unmarshal(body, &r) == nil && r.RedirectURL != "" {
				progressLog(true, "已扫码")
				redirect = r.RedirectURL
				break
			}
		} else if i%5 == 0 {
			progressLog(false, "%d/%d 等待扫码", i*qrPollSeconds, qrWaitSeconds)
		}
		sleepSec(3)
	}
	if redirect == "" {
		return fmt.Errorf("扫码等待超过 3 分钟，请重新执行 hsc login --qr")
	}
	if _, _, _, err := c.Follow(redirect, nil); err != nil {
		return fmt.Errorf("兑换票据失败：%w", err)
	}
	return finishLogin(c, t)
}

// cmdCheck 会话体检
func cmdCheck() error {
	c, err := sessionClient()
	if err != nil {
		return err
	}
	// 有课程配置时用章节页验证，更接近真实使用场景
	if t, terr := loadTarget(); terr == nil {
		chapters, size, err := verifySite(c, t)
		if err != nil {
			return err
		}
		outf("会话有效，章节页 %d 字节，%d 个章节；当前课程：%s（班级 %s）",
			size, chapters, firstNonEmpty(t.Name, t.CourseID), clazzLabel(t.ClazzID))
		return nil
	}
	// 刚登录、还没选课时用课程列表验证，这条不需要 target
	list, err := fetchCourseList(c)
	if err != nil {
		return err
	}
	outf("会话有效，课程列表返回 %d 门课程；当前课程：未选择（执行 hsc init 选择课程）", len(list))
	return nil
}
