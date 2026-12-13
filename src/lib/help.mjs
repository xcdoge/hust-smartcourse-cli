import { renderHelp } from './color.mjs';

// 各脚本的 --help 文本。node src/xxx.mjs --help 打印对应内容。
// 固定四段，顺序不变：用法 → 说明 → 子命令/参数/选项 → 示例。与 Go 版逐条对应。
export const HELP = {
  login: `用法: node src/login.mjs [选项]

说明:
  登录课程平台。默认扫码，加 --pw 改用账号密码。
  执行前先检查现有会话，会话仍然有效时直接返回，无需重新扫码。
  扫码成功后 cookie 写入 state/auth/cookies.json。

选项:
  --qr            扫码登录（默认）
  --pw            账号密码登录
  --force         已有会话也强制重新登录
  --manual        --pw 时生效，不自动识别验证码，只保存图片
  --code=NNNN     --pw --manual 时生效，指定验证码
  --phone-code=N  设备指纹变化时平台要求的动态验证码
  --help      显示本帮助

示例:
  node src/login.mjs
  node src/login.mjs --pw
  node src/login.mjs --pw --manual --code=5x9r
  node src/login.mjs --pw --phone-code=xxxxxx`,

  'login-qr': `用法: node src/login-qr.mjs

说明:
  旧名脚本，等价于 node src/login.mjs。
  新写法是 node src/login.mjs，本脚本仅保留兼容。

选项:
  --help   显示本帮助

示例:
  node src/login-qr.mjs`,

  'login-pw': `用法: node src/login-pw.mjs

说明:
  旧名脚本，等价于 node src/login.mjs --pw。
  新写法是 node src/login.mjs --pw，本脚本仅保留兼容。

选项:
  --help   显示本帮助

示例:
  node src/login-pw.mjs`,

  check: `用法: node src/probe-session.mjs

说明:
  检查当前会话是否有效，逐个请求关键页面并打印结果。
  会话失效时返回非零退出码，可用于脚本判断。

选项:
  --help   显示本帮助

示例:
  node src/probe-session.mjs`,

  logout: `用法: node src/logout.mjs [选项]

说明:
  清除本地登录态，同时通知 CAS 注销。
  默认只删除 state/auth/cookies.json，保留加密凭据。

选项:
  --all        同时删除 state/auth/cred.enc.json 与 state/auth/cred.txt
  --help   显示本帮助

示例:
  node src/logout.mjs
  node src/logout.mjs --all`,

  cred: `用法: node src/cred.mjs <子命令>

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
  node src/cred.mjs save 2026xxxxxx "<密码>"
  node src/cred.mjs status`,

  config: `用法: node src/config.mjs <子命令>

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
  node src/config.mjs
  node src/config.mjs init`,

  init: `用法: node src/init.mjs [序号|课程链接] [选项]

说明:
  列出课程并选课。不带参数时只列出课程列表。
  选课后自动抓取课程结构，并扫描练习题。

参数:
  序号          选择第 N 门课
  课程链接      从链接中解析 courseid / clazzid / cpi

选项:
  --no-scan       只抓取结构，不扫描练习题（章节较多时可缩短耗时）
  --refresh       强制重新拉取课程列表
  --help      显示本帮助

示例:
  node src/init.mjs
  node src/init.mjs 3
  node src/init.mjs "https://smartcourse.hust.edu.cn/...?courseid=...&clazzid=..."`,

  course: `用法: node src/course.mjs

说明:
  抓取当前课程的章节、视频、文档与测验，写入 state/course/course.json。
  课程或班级变更后需重新执行。

选项:
  --help   显示本帮助

示例:
  node src/course.mjs`,

  scan: `用法: node src/scan.mjs

说明:
  扫描每个章节的全部 tab（学习材料与练习题），写入 state/course/scan.json。
  比 course 更完整，可覆盖练习题等非视频任务点。

选项:
  --help   显示本帮助

示例:
  node src/scan.mjs`,

  play: `用法: node src/play.mjs [选项]

说明:
  播放视频任务点。每次上报推进 speed×tick 秒，两次上报的间隔为 tick 秒。
  支持倍速的课程默认按 10 倍推进；otherInfo 标记 rt_1 的任务点限 1 倍速，会自动降速。
  判过点在 duration-2 秒处，进度必须单调递增，否则服务端判定为非法跳转。

选项:
  --all           处理全部未通过的视频（默认只处理一个）
  --id=N          临时切换到第 N 门课
  --speed=N       倍速，默认 10，上限 10；限速任务点仍按 1 倍
  --tick=N        上报间隔秒数，默认 10
  --limit=N       最多处理 N 个视频
  --objectid=X    只处理指定任务点
  --dry           只打印计划，不实际上报
  --help      显示本帮助

示例:
  node src/play.mjs --all
  node src/play.mjs --all --speed=5 --tick=10
  node src/play.mjs --id=3 --all`,

  doc: `用法: node src/doc.mjs [选项]

说明:
  完成文档与图片任务点。打开即计为完成，不产生观看时长。

选项:
  --all         处理全部未完成的文档
  --id=N        临时切换到第 N 门课
  --help    显示本帮助

示例:
  node src/doc.mjs --all`,

  quiz: `用法: node src/quiz.mjs <子命令> [选项]

说明:
  章节测验与练习题的五步流程：抓取、作答、提交、查分、复用题库。
  答过的题会存入 state/quiz/qbank.json，再次作答同一门课时直接复用，无需调用接口；
  选项类题目保存的是选项文本，复用时会按文本反查当前选项，选项顺序变化也不会匹配错误。
  自动答题需要在 state/config.toml 的 [llm] 段配置接口，执行 node src/config.mjs 查看当前值与字段说明。
  不带子命令时显示本帮助。

子命令:
  dump      抓取题目，写入 state/quiz/quizzes.json 与 state/quiz/quiz-readable.txt
  solve     调用 [llm] 配置的接口自动作答，写入 state/quiz/answers.json
  submit    按 answers.json 提交，仅处理未完成的测验
  peek      查看已有批阅结果
  bank      查看或清空题库缓存

选项:
  --id=N      临时切换到第 N 门课
  --only=N    只处理第 N 份测验（dump/solve/submit/peek 都支持）
  --dry       submit 时只列出将要提交的答案，不实际提交
  --help  显示本帮助

示例:
  node src/quiz.mjs dump
  node src/quiz.mjs solve --only=0
  node src/quiz.mjs submit --dry
  node src/quiz.mjs bank
  node src/quiz.mjs submit`,

  'solve.mjs': `用法: node src/solve.mjs [选项]

说明:
  调用 [llm] 配置的接口自动作答，写入 state/quiz/answers.json。
  等同于 node src/quiz.mjs solve。

选项:
  --only=N     只处理第 N 份测验
  --no-cache   忽略题库缓存，全部重新调用接口
  --help   显示本帮助

示例:
  node src/solve.mjs
  node src/solve.mjs --no-cache`,
};

/** 参数里出现 --help 就打印帮助并退出 */
export function maybeHelp(name) {
  const argv = process.argv.slice(2);
  if (!argv.includes('--help')) return;
  const text = HELP[name];
  if (text) {
    console.log(renderHelp(text));
    process.exit(0);
  }
}
