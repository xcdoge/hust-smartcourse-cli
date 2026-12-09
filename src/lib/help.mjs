// 各脚本的 --help 文本。node src/xxx.mjs --help 打印对应内容。
export const HELP = {
  login: `用法: node src/login.mjs [--pw] [--qr]

登录。默认扫码；加 --pw 走账号密码。

选项:
  --qr, -q        扫码登录（默认）
  --pw, -p        账号密码登录
  --manual        --pw 时生效：不自动识别验证码，只取图
  --code=NNNN     --pw --manual 时生效：手动指定验证码
  --phone-code=N  设备指纹变化时的动态验证码
  -h, --help      显示本帮助

示例:
  node src/login.mjs
  node src/login.mjs --pw
  node src/login.mjs --pw --manual --code=5x9r`,

  'login-qr': `用法: node src/login-qr.mjs（等价于 node src/login.mjs）

注意：新写法是 node src/login.mjs，本脚本作为旧入口保留。`,

  'login-pw': `用法: node src/login-pw.mjs（等价于 node src/login.mjs --pw）

注意：新写法是 node src/login.mjs --pw，本脚本作为旧入口保留。`,

  check: `用法: node src/probe-session.mjs

逐个请求关键页面，检查会话是否有效。

选项:
  -h, --help   显示本帮助`,

  logout: `用法: node src/logout.mjs [--all]

清除登录态，并通知 CAS 注销。默认保留加密凭据。

选项:
  --all, -a    同时删除 state/cred.enc.json 和 cred.txt
  -h, --help   显示本帮助`,

  cred: `用法: node src/cred.mjs <子命令>

不带子命令时显示本帮助。

账号密码加密管理（AES-256-GCM + scrypt，密钥绑机器）。

子命令:
  save <学号> <密码>   加密保存到 state/cred.enc.json
  show                显示已保存的账号
  status              查看凭据状态、能否解密
  forget              删除已保存的凭据

选项:
  -h, --help   显示本帮助`,

  config: `用法: node src/config.mjs <show|init>

不带子命令时显示本帮助。

查看或生成 state/config.toml（自动答题的接口配置）。

子命令:
  show   显示当前配置，api_key 打码（默认）
  init   重新生成默认配置

选项:
  -h, --help   显示本帮助`,

  init: `用法: node src/init.mjs [序号|课程链接] [--refresh]

选课。不带参数时列出账号下的所有课程。

参数:
  序号          选第 N 门课，自动抓结构并扫描练习题
  课程链接      从 URL 里解析 courseid / clazzid / cpi

选项:
  --no-scan       只抓结构，不扫描练习题
  --refresh, -r   强制重新拉课程列表
  -h, --help      显示本帮助`,

  course: `用法: node src/course.mjs

抓取当前课程的章节与任务点，写入 state/course/course.json。

选项:
  -h, --help   显示本帮助`,

  scan: `用法: node src/scan.mjs

扫描每个章节的全部 tab，结果写到 state/course/scan.json。

选项:
  -h, --help   显示本帮助`,

  play: `用法: node src/play.mjs [--all] [--id=N] [--objectid=X] [--speed=N] [--tick=N] [--dry]

播放视频任务点。每次上报推进 speed*tick 秒，两次上报的间隔为 tick 秒。

选项:
  --all           处理全部未通过的视频
  --id=N          临时切换到第 N 门课
  --objectid=X    只处理指定视频
  --speed=N       倍速，默认 1
  --tick=N        上报间隔秒数，默认 10
  --dry           只打印计划，不实际上报
  -h, --help      显示本帮助`,

  doc: `用法: node src/doc.mjs [--all] [--id=N]

完成文档和图片任务点。

选项:
  --all         处理全部未完成的文档
  --id=N        临时切换到第 N 门课
  -h, --help    显示本帮助`,

  quiz: `用法: node src/quiz.mjs <dump|solve|submit|peek|bank> [--id=N] [--only=N]

不带子命令时显示本帮助。

测验与练习题。

子命令:
  dump      抓取题目，写入 state/quiz/quizzes.json 与 state/quiz/quiz-readable.txt
  solve     调用 [llm] 配置的接口自动作答，写入 state/quiz/answers.json
  submit    按 answers.json 提交（仅未完成的测验）
  peek      查看已有批阅结果
  bank      查看或清空题库缓存

选项:
  --id=N      临时切换到第 N 门课
  --only=N    只处理第 N 份测验（dump/solve/submit/peek 都支持）
  -h, --help  显示本帮助

题库缓存:
  solve 会把答过的题存入 state/quiz/qbank.json，再次作答同一门课时直接复用，无需调用接口。
  选项类题目保存的是选项文本，复用时会按文本反查当前选项，选项顺序变化也不会匹配错误。

示例:
  node src/quiz.mjs dump
  node src/quiz.mjs solve --only=0
  node src/quiz.mjs bank`,

  'solve.mjs': `用法: node src/solve.mjs [--only=N] [--types=choice,judge]

自动答题。读 state/quizzes.json，调 state/config.toml 里 [llm] 的接口，
结果写入 state/answers.json。

选项:
  --only=N            只做第 N 份测验
  --types=a,b,c       限定题型 choice/multi/judge/fill/essay
  -h, --help          显示本帮助`,
};

/** 参数里出现 -h/--help 就打印帮助并退出 */
export function maybeHelp(name) {
  const argv = process.argv.slice(2);
  if (!argv.includes('-h') && !argv.includes('--help')) return;
  const text = HELP[name];
  if (text) {
    console.log(text);
    process.exit(0);
  }
}
