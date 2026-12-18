package main

import "fmt"

// 每个命令的详细帮助。hsc <命令> --help 打印对应文本。
// hsc help <命令> 走同一份数据，避免两处内容不一致。
//
// 固定四段，顺序不变：用法 → 说明 → 子命令/参数/选项 → 示例。
// 没有子命令或参数的命令不写对应小节；选项段始终包含 --help。
var commandHelp = map[string]string{
	"login": `用法: hsc login [选项]

说明:
  登录课程平台。本地有可用凭据时自动使用账号密码登录，没有凭据才走扫码。
  加 --pw 或 --qr 可以显式指定登录方式。
  执行前先检查现有会话，会话仍然有效时直接返回。
  登录成功后 cookie 写入 state/auth/cookies.json。

选项:
  --qr            扫码登录，即使本地有凭据也强制扫码
  --pw            账号密码登录
  --force         已有会话也强制重新登录
  --manual        --pw 时生效，不自动识别验证码，只保存图片
  --code=NNNN     --pw --manual 时生效，指定验证码
  --phone-code=N  终端疑似发生变化时平台要求的动态验证码
  --help      显示本帮助

示例:
  hsc login
  hsc login --qr
  hsc login --pw
  hsc login --pw --manual --code=5x9r
  hsc login --pw --phone-code=xxxxxx`,

	"check": `用法: hsc check

说明:
  检查当前会话是否有效，打印课程页大小与章节数。
  会话失效时返回非零退出码，可用于脚本判断。

选项:
  --help   显示本帮助

示例:
  hsc check`,

	"logout": `用法: hsc logout [选项]

说明:
  清除本地登录态，同时通知 CAS 注销。
  默认只删除 state/auth/cookies.json，保留加密凭据。

选项:
  --all        同时删除 state/auth/cred.enc.json 与 state/auth/cred.txt
  --help   显示本帮助

示例:
  hsc logout
  hsc logout --all`,

	"cred": `用法: hsc cred <子命令>

说明:
  账号密码的加密管理。加密算法为 AES-256-GCM，密钥由 scrypt 从机器信息派生，
  更换机器或用户后无法解密。
  不带子命令时显示本帮助。

子命令:
  save <学号> <密码>   加密保存到 state/auth/cred.enc.json
  show                显示已保存的账号，密码以 * 代替
  status              查看凭据文件状态与能否解密
  forget              删除已保存的凭据

选项:
  --help   显示本帮助

示例:
  hsc cred save 2026xxxxxx "<密码>"
  hsc cred status`,

	"import": `用法: hsc import [文件] [选项]

说明:
  从浏览器导入 cookie，作为扫码与账密之外的备用登录方式。
  平台拦截自动登录时，先在浏览器中登录课程平台，把 cookie 保存到 state/cookie.txt，
  再执行本命令复用该会话。支持 cURL 命令、JSON、DevTools 表格与纯 name=value 四种格式。

参数:
  文件      来源文件，省略时读取 state/cookie.txt 或 state/cookies.txt 中较新的一份

选项:
  --check   只校验现有登录态，不导入
  --help    显示本帮助

示例:
  hsc import
  hsc import D:\cookie.txt
  hsc import --check`,

	"config": `用法: hsc config <子命令>
说明:
  查看或生成 state/config.toml，自动答题的接口配置保存在此。
  不带子命令时显示本帮助。

子命令:
  show   显示当前配置，api_key 以 * 代替（默认）
  init   重新生成默认配置，覆盖现有文件

配置项:
  [llm]
  enabled          是否启用自动答题
  base_url         接口地址，兼容 OpenAI 格式
  api_key          密钥
  model            模型名
  temperature      采样温度
  max_tokens       单次最大输出
  timeout_seconds  请求超时

  [quiz]
  auto_submit      solve 完成后是否直接交卷
  types            参与作答的题型 choice/multi/judge/fill/essay
  delay_ms         每题间隔
  retries          单题重试次数

选项:
  --help   显示本帮助

示例:
  hsc config
  hsc config init`,

	"init": `用法: hsc init [序号|课程链接] [选项]

说明:
  列出课程并选课。不带参数时只列出课程列表。
  选课后自动抓取课程结构，并扫描练习题。

参数:
  序号          选择第 N 门课
  课程链接      从链接中解析 courseid / clazzid / cpi

选项:
  --refresh       强制重新获取课程列表
  --help      显示本帮助

示例:
  hsc init
  hsc init 3
  hsc init "https://smartcourse.hust.edu.cn/...?courseid=...&clazzid=..."`,

	"refresh": `用法: hsc refresh

说明:
  刷新当前课程的完整快照：逐章扫描全部 tab（学习材料 tab 与练习题 tab），
  一次写入 state/course/course.json 与 state/course/scan.json。
  课程的章节、视频、文档与测验都以此为准；选课（init）后会自动刷新。

选项:
  --retry-empty   空 tab 也按退避重试 3 次（原 scan 的行为）
  --help   显示本帮助

示例:
  hsc refresh`,

	"play": `用法: hsc play [选项]

说明:
  播放视频任务点。每次上报推进 speed×tick 秒，两次上报的间隔为 tick 秒。
  支持倍速的课程默认按 10 倍推进；otherInfo 标记 rt_1 的任务点限 1 倍速，会自动降速。
  逐点模式以 duration-2 秒为目标，进度必须单调递增，否则服务端判定为非法跳转。
  --fast 先发一次起点心跳，再用 isdrag=4 直接上报 duration；未通过时回退逐点模式。
  默认处理全部未通过的视频；可用 --limit 限制数量。
  平台仍在转码的视频暂时跳过，待其余视频处理完成后，按逐轮递增的间隔重试。

选项:
  --all           处理全部未通过的视频（默认行为，可省略）
  --id=N          临时切换到第 N 门课
  --speed=N       倍速，默认 10，上限 10；限速任务点仍按 1 倍
  --tick=N        上报间隔秒数，默认 10
  --fast          先发起点心跳，再以 isdrag=4 直接上报 duration；未通过时回退逐点模式
  --wait=N        转码中视频的等待秒数，默认 60，每轮翻倍，共 3 轮；0 表示不等待重试
  --limit=N       最多处理 N 个视频
  --objectid=X    只处理指定任务点
  --dry           只打印计划，不实际上报
  --debug         打印 uid、rt、进度与服务端原始返回
  --help      显示本帮助

示例:
  hsc play --all
  hsc play --all --speed=5 --tick=10
  hsc play --fast --limit=1 --debug
  hsc play --id=3 --all
  hsc play --limit=1 --debug`,

	"doc": `用法: hsc doc [选项]

说明:
  完成文档与图片任务点。打开即计为完成，不产生观看时长。

选项:
  --all         连同已完成的文档一并处理（默认跳过已完成）
  --limit=N     最多处理 N 个
  --id=N        临时切换到第 N 门课
  --help    显示本帮助

示例:
  hsc doc --all`,

	"quiz": `用法: hsc quiz <子命令> [选项]

说明:
  章节测验与练习题的五步流程：抓取、作答、提交、查分、复用题库。
  平台批阅后执行 quiz peek：批阅页给出正确答案，或平台判定本次作答完全正确时，才会写入
  state/quiz/qbank.json；再次作答同一门课时可复用，无需调用接口。solve、submit 阶段都不写题库。
  没有未完成测验快照时，quiz peek 会按课程扫描快照重新检查已提交的测验。
  旧的未标注 source 或 source 不是 graded 的缓存条目不会复用。
  选项类题目保存的是选项文本，复用时会按文本反查当前选项，选项顺序变化也不会匹配错误。
  solve 会先查题库，命中不调用接口；未命中的题才需要在 state/config.toml 的 [llm] 段配置接口。
  执行 hsc config 查看当前值与字段说明。
  不带子命令时显示本帮助。

子命令:
  dump      抓取题目，写入 state/quiz/quizzes.json 与 state/quiz/quiz-readable.txt
  solve     优先用题库；未命中的题调用 [llm] 接口作答，写入 state/quiz/answers.json
  submit    按 answers.json 提交，仅处理未完成的测验
  peek      查看已有批阅结果，并把正确答案或判对的作答写入题库
  bank      查看或清空题库缓存（按课程分组）

选项:
  --id=N      临时切换到第 N 门课
  --only=N    只处理第 N 份测验（dump / solve / submit / peek 均支持）
  --dry       submit 时只列出将要提交的答案，不实际提交
  --help  显示本帮助

示例:
  hsc quiz dump
  hsc quiz solve --only=0
  hsc quiz submit --dry
  hsc quiz bank
  hsc quiz submit`,

	"captcha-test": `用法: hsc captcha-test

说明:
  以 state/captchas 下的样本与 state/labels.json 的标注做留一验证，
  打印单字准确率与整张准确率。修改识别算法后可用其确认准确率未退化。
  需要自行采集样本并标注：labels.json 的键为样本文件名（不含 .gif），值为对应的数字标注。

选项:
  --help   显示本帮助

示例:
  hsc captcha-test`,

	"version": `用法: hsc version

说明:
  打印版本号。

选项:
  --help   显示本帮助

示例:
  hsc version`,

	"help": `用法: hsc help [命令]

说明:
  显示用法总览，或指定命令的详细帮助。等价于 hsc <命令> --help。
  不带参数时显示总览。

参数:
  命令      可选；省略时显示用法总览

示例:
  hsc help
  hsc help play
  hsc help q`,

	"q": `用法: q/quit/exit

说明:
  退出交互模式。三种写法等价。
  仅在 hsc> 提示符下可用。

选项:
  --help   显示本帮助

示例:
  q
  quit
  exit`,
}

// wantsHelp 判断参数里有没有 -h / --help
func wantsHelp(args []string) bool {
	for _, a := range args {
		if a == "--help" {
			return true
		}
	}
	return false
}

// printCommandHelp 打印某个命令的帮助，命令不存在时返回 false
func printCommandHelp(cmd string) bool {
	text, ok := commandHelp[cmd]
	if !ok {
		return false
	}
	fmt.Println(renderHelp(text))
	return true
}
