package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const version = "1.5.4"

func usage() {
	kw := func(w, desc string) string {
		return "  " + cyan(fmt.Sprintf("%-13s", w)) + desc
	}
	fmt.Print("hsc " + version + "  智慧华中大课程平台任务点自动化\n\n")
	fmt.Print("用法: hsc <命令> [参数]\n\n")

	fmt.Println(bold("登录"))
	fmt.Println(kw("login", "扫码登录（默认）"))
	fmt.Println(kw("login --pw", "账号密码登录，自动识别验证码"))
	fmt.Println(kw("check", "检查会话是否有效"))
	fmt.Println(kw("logout", "退出登录（--all 连凭据一起清）"))
	fmt.Println(kw("cred", "凭据管理 save|show|status|forget"))
	fmt.Println(kw("config", "配置 show|init（自动答题的接口）"))

	fmt.Println()
	fmt.Println(bold("课程"))
	fmt.Println(kw("init", "列课程并按序号选课，自动抓结构 + 扫描"))
	fmt.Println(kw("course", "抓课程结构：章节、视频、文档、测验"))
	fmt.Println(kw("scan", "扫描每章全部 tab，包含练习题"))

	fmt.Println()
	fmt.Println(bold("任务点"))
	fmt.Println(kw("play", "刷视频（--all --speed=N --tick=N --id=N）"))
	fmt.Println(kw("doc", "文档与图片任务点"))
	fmt.Println(kw("quiz", "测验 dump|solve|submit|peek|bank"))

	fmt.Println()
	fmt.Println(bold("其他"))
	fmt.Println(kw("captcha-test", "验证码识别自测"))
	fmt.Println(kw("version", "版本号"))
	fmt.Println(kw("q", "退出交互模式"))

	fmt.Println()
	fmt.Println(dim("  详细用法: hsc <命令> --help   如 hsc play --help"))
	fmt.Println(dim("  颜色开关: NO_COLOR=1 关闭，HSC_COLOR=always 强制"))
}

// runCommand 执行一条命令；返回错误，由调用方决定怎么处理
func runCommand(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}
	cmd, rest := args[0], args[1:]

	// 任何命令加 -h/--help 都打印该命令的帮助，不进业务逻辑
	if wantsHelp(rest) {
		if !printCommandHelp(cmd) {
			return fmt.Errorf("unknown command %q, run hsc help", cmd)
		}
		return nil
	}

	// 需要子命令的命令，不带参数时直接显示帮助，不要猜一个默认动作
	if len(rest) == 0 {
		switch cmd {
		case "quiz", "cred", "config":
			printCommandHelp(cmd)
			return nil
		}
	}

	switch cmd {
	case "login":
		return cmdLogin(rest)
	case "login-qr", "login-pw": // 旧名，保留兼容
		return cmdLogin(append([]string{"--" + strings.TrimPrefix(cmd, "login-")}, rest...))
	case "check":
		return cmdCheck()
	case "logout":
		return cmdLogout(rest)
	case "cred":
		return cmdCred(rest)
	case "config":
		return cmdConfig(rest)
	case "init":
		return cmdInit(rest)
	case "course":
		return cmdCourse()
	case "scan":
		return cmdScan()
	case "doc":
		return cmdDoc(rest)
	case "play":
		return cmdPlay(rest)
	case "quiz":
		return cmdQuiz(rest)
	case "captcha-test":
		return cmdCaptchaTest()
	case "version", "-v", "--version":
		fmt.Printf("hsc %s\n", version)
		return nil
	case "help":
		// hsc help <命令> 显示单条；不带参数显示总览
		if len(rest) > 0 && printCommandHelp(rest[0]) {
			return nil
		}
		usage()
		return nil
	case "-h", "--help":
		usage()
		return nil
	default:
		return fmt.Errorf("unknown command %q, run hsc help", cmd)
	}
}

// interactiveLoop 双击 exe 时的交互模式：敲命令、回车执行，q 退出
func interactiveLoop() {
	fmt.Printf("hsc %s\n\n", version)
	usage()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("\nhsc> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if line == "q" || line == "quit" || line == "exit" {
			return
		}
		if err := runCommand(parseArgs(line)); err != nil {
			printErr(err)
		}
	}
}

func main() {
	if err := initPaths(); err != nil {
		fmt.Fprintln(os.Stderr, "初始化失败:", err)
		os.Exit(1)
	}
	initColor()
	args := os.Args[1:]

	// 双击 exe（无参数 + 真终端）→ 进交互模式，窗口不会一闪而过
	if len(args) == 0 {
		if isInteractive() {
			interactiveLoop()
			return
		}
		usage()
		return
	}

	if err := runCommand(args); err != nil {
		printErr(err)
		pauseIfInteractive()
		os.Exit(1)
	}
}
