package main

import (
	"fmt"
	"os"
)

// cmdCred 凭据管理
func cmdCred(args []string) error {
	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "show", "status", "forget":
		if len(args) > 1 {
			return fmt.Errorf("多余的参数 %q，执行 hsc cred %s --help 查看用法", args[1], sub)
		}
	case "save":
		if len(args) > 3 {
			return fmt.Errorf("多余的参数 %q，执行 hsc cred save 查看用法", args[3])
		}
	}
	switch sub {
	case "save":
		if len(args) >= 3 {
			u, p := args[1], args[2]
			if err := saveCreds(u, p); err != nil {
				return err
			}
			outf("已保存 state/auth/%s（账号 %s）", encCredFile, maskUser(u))
			return nil
		}
		ok, err := migratePlainCreds()
		if err != nil {
			return err
		}
		if ok {
			outln("已迁移 cred.txt 为加密文件，明文已删除")
			return credStatus()
		}
		return fmt.Errorf("无可迁移的明文凭据，用法：hsc cred save <学号> <密码>")
	case "show":
		c, err := loadCreds()
		if err != nil {
			return err
		}
		src := "明文 cred.txt"
		if c.Source == "enc" {
			src = "加密文件"
		}
		outf("来源：%s", src)
		// 凭据文件本身是加密的，但终端输出会进历史、录屏与滚动缓冲，
		// 这里一律打码，只保留账号前四位用于确认存的是哪个号
		fmt.Println("账号: " + maskUser(c.Username))
		if c.Password == "" {
			fmt.Println("密码: （空）")
		} else {
			fmt.Println("密码: ****")
		}
		return nil
	case "", "status":
		return credStatus()
	case "forget":
		removed := forgetCreds()
		if len(removed) == 0 {
			outln("当前没有凭据文件")
			return nil
		}
		outln("已删除: " + joinStrings(removed, ", "))
		return nil
	default:
		return fmt.Errorf("未知子命令 %s，可用 save / show / status / forget", sub)
	}
}

func credStatus() error {
	encExists := fileExists(statePath(encCredFile))
	plainExists := fileExists(statePath(txtCredFile))
	fmt.Printf("加密凭据 state/%-14s %s\n", encCredFile, boolMark(encExists, "存在", "无"))
	fmt.Printf("明文凭据 state/%-14s %s\n", txtCredFile, boolMark(plainExists, "存在（建议迁移）", "无"))
	if encExists {
		if _, err := loadEncryptedCreds(); err == nil {
			var cf credFile
			_ = readJSON(statePath(encCredFile), &cf)
			fmt.Printf("保存于 %s  账号 %s\n", cf.SavedAt, cf.User)
			fmt.Println("可解密 : 是")
		} else {
			fmt.Println("可解密 : 否（更换机器或用户后无法解密）")
		}
	}
	return nil
}

func boolMark(cond bool, yes, no string) string {
	if cond {
		return yes
	}
	return no
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func joinStrings(items []string, sep string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
