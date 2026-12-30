# hust-smartcourse-cli

[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Downloads](https://img.shields.io/github/downloads/xcdoge/hust-smartcourse-cli/total?label=downloads)

**[智慧华中大课程平台](https://smartcourse.hust.edu.cn) 任务点自动化工具**。纯 HTTP 实现，不启动浏览器，
可长期运行在服务器上。覆盖视频进度、文档与图片任务点、章节测验与练习题；登录支持企业微信扫码与
账号密码，内置验证码识别。

> 本项目仅供学习 HTTP 协议与前端逆向。使用它违反平台用户协议，可能被判定为学习行为异常并取消成绩，
> 后果自负。

---

## 第一次使用（Windows）

1. 在 [Releases](https://github.com/xcdoge/hust-smartcourse-cli/releases) 下载 `hsc-windows-amd64.exe`，绝大多数 Windows 电脑选这个即可。
2. 双击运行，出现 `hsc>` 提示符。在提示符后直接输入命令名，例如 `login`，不需要写 `hsc` 前缀。
3. 输入 `login` 登录：本地没有保存凭据时会给出二维码，用企业微信扫码；也可以输入 `login --pw` 使用账号密码登录。
4. 输入 `init` 查看课程列表，再用 `init <序号>` 选课。选课后会自动刷新课程快照。
5. 之后用 `play` 播放视频、`doc` 处理文档任务点。

`state/` 建在当前工作目录下：双击 exe 时就是 exe 所在的文件夹，在终端里执行时就是终端的当前目录。
移动 exe 时请把 `state/` 一起移动，也不要放在 `Program Files` 等没有写入权限的目录。（最好不要放在桌面）
Windows 对自签名 exe 的提示与解除方法见「Windows 提示未知发布者」。

下文以终端写法 `hsc ...` 展示示例；在 `hsc>` 提示符下输入时省略 `hsc` 即可。

## 与浏览器脚本的区别

常见的做法是在浏览器中安装油猴脚本，通过模拟点击「下一节」完成视频播放。两者目标相同，
能力边界不同：

| | 浏览器脚本 | 本项目 |
| --- | --- | --- |
| 运行位置 | 已登录的浏览器页面内 | 独立进程，可无界面运行 |
| 登录 | 复用浏览器会话 | 扫码、账密、验证码识别、二次验证、导入 cookie |
| 倍速 | 受播放器限制，通常最高 2 倍 | 直接构造上报请求，默认 10 倍 |
| 任务点 | 通常只有视频 | 视频、文档与图片、章节测验与练习题 |
| 运行方式 | 需要电脑与浏览器保持开启 | 可挂服务器或定时任务，会话失效会自动续登 |

脚本操作的是页面上的播放器，播放器允许的倍速即为上限；本项目直接拼装上报请求并自行计算签名，
因此不受播放器限速约束，代价是要自行处理整套登录链路。

## 实现

| 实现 | 目录 | 依赖 | 说明 |
| --- | --- | --- | --- |
| Go 版（推荐） | `go/` | 无 | 编译为约 8 MB 单文件，下载后即可使用 |
| Node 版 | `src/` | Node 18 以上 | 已冻结的参考实现，不再跟进新功能 |

两者共用同一个 `state/` 目录，加密凭据格式一致，可以交替使用，不需要重新登录。

Node 版已冻结，仅保留 `test/mock-play.mjs` 用于不经真实账号验证播放上报。
cookie 导入已由 Go 版的 `hsc import` 提供。其余功能以 Go 版为准。

## 图形界面

[hsc 课程助手（GUI）](https://github.com/zheyu-U/HSC-GUI) 是社区维护的 Windows 图形界面，
与本工具共用 `state/`。不习惯命令行的 Windows 用户可以使用它；它只支持超星课程，目前为 beta。

## 安装

[![Node](https://img.shields.io/badge/node-%3E%3D18-brightgreen.svg)](https://nodejs.org/)
[![Go](https://img.shields.io/badge/go-%3E%3D1.27-00ADD8.svg)](https://go.dev/)

### Go 版（推荐）

从 [Releases](https://github.com/xcdoge/hust-smartcourse-cli/releases) 下载对应平台的 `hsc-*` 文件即可使用：

| 系统 | 文件 |
| --- | --- |
| Windows 64 位 | `hsc-windows-amd64.exe` |
| Linux 64 位 | `hsc-linux-amd64` |
| macOS（Apple 芯片） | `hsc-darwin-arm64` |
| macOS（Intel） | `hsc-darwin-amd64` |

双击 exe 会进入交互模式：打印用法后停在 `hsc>` 提示符，输入命令回车执行，输入 `q`、`quit` 或 `exit` 退出，
因此窗口不会立即关闭。在终端中带参数执行时按普通命令行方式运行：`hsc.exe play --all`。

自己编译需要 Go 1.27 以上：

```bash
cd go
go build -trimpath -ldflags="-s -w" -o hsc.exe .
```

### Node 版（已冻结）

```bash
git clone https://github.com/xcdoge/hust-smartcourse-cli.git
cd hust-smartcourse-cli
npm install
```

Node 版同样提供交互模式：

```bash
npm start                        # 等价于 node src/cli.mjs
node src/cli.mjs play --all      # 也可以直接执行单条命令
```

该实现已停止更新，`quiz submit --dry`、抓取进度、失败明细、会话中途续登等
1.5.5 之后的功能只在 Go 版提供。保留它的目的是 `test/mock-play.mjs`（离线验证播放上报）。

Node 18 以下会报错，因为使用了内置的 `fetch` 与 `AbortSignal.timeout`。

### Windows 提示未知发布者

exe 使用自签名证书签名，Windows 默认不信任该根证书。消除提示的方法：下载 `hsc-codesign.cer`，
双击安装到「受信任的根证书颁发机构（当前用户）」。不安装也可使用，
在 SmartScreen 中依次选择「更多信息」与「仍要运行」即可。

## 快速开始

### 登录

```bash
hsc login                            # 有本地凭据用账号密码，否则扫码
hsc login --qr                       # 强制扫码，二维码保存为 state/auth/login-qr.png
hsc login --pw                       # 账号密码，自动识别验证码
hsc login --pw --phone-code=xxxxxx   # 平台要求动态验证码时提交手机收到的验证码
hsc login --pw --manual --code=5x9r  # 不自动识别验证码：--manual 只存图片，--code 指定结果
hsc login --force                    # 忽略现有会话，强制重新登录
hsc check                            # 检查会话是否仍然有效
hsc logout                           # 清除 cookie；加 --all 连同加密凭据一起清除
```

扫码与账号密码登录都被平台拦截时，可从浏览器导入 cookie：

```bash
hsc import                           # 读 state/cookie.txt 或 state/cookies.txt
hsc import D:\cookie.txt             # 指定来源文件
hsc import --check                   # 只校验现有登录态
```

支持 DevTools 的 Copy as cURL、JSON、应用面板表格与纯 `name=value` 四种粘贴格式。
导入时与已有登录态合并，不会丢失其他域名下的 cookie。

登录前会先检查现有会话，仍然有效时直接返回。本地存有可用凭据时，`hsc login`
自动走账号密码登录；没有凭据才扫码。`--qr`、`--pw` 可显式指定登录方式。

账号密码可以加密保存在本地，密钥由机器信息经 scrypt 派生，换机器后无法解密：

```bash
hsc cred save <学号> <密码>
hsc cred show      # 密码以 * 代替
hsc cred status    # 查看凭据文件状态与能否解密
hsc cred forget    # 删除已保存的凭据
```

### 选择课程

```bash
hsc init                                          # 列出账号下的课程
hsc init 3                                        # 选择第 3 门，自动抓取结构并扫描
hsc init "https://smartcourse.hust.edu.cn/...?courseid=...&clazzid=..."
```

选课结果写入 `state/course/target.json`，并自动刷新课程快照（等价于 `hsc refresh`）。
课程列表每次都实时获取，无需额外参数。

列表同时显示学习空间的学分、课时与学习进度。这三项取自「学习空间 → 我学的课」，
会额外请求数次接口，未获取到时该列显示 `-`，不影响选课。

### 刷新课程快照

```bash
hsc refresh   # 逐章扫描全部 tab，更新 state/course/course.json 与 state/course/scan.json
```

`refresh` 一次抓取全部 tab（学习材料 tab 与练习题 tab），同时生成视频结构快照与完整扫描结果。
`quiz` 与 `doc` 读取扫描结果；选课后会自动执行一次。

默认对空 tab 只做不睡眠的快速确认（2 次请求）；加 `--retry-empty` 可按原 `scan` 逻辑
对空 tab 退避重试 3 次。扫到的任务点条数与平台显示的 `x/y` 不一致时会提示可能漏扫。

`refresh` 结束时额外打印一行平台计算的「已完成任务点 x/y（n%）」。该数值按任务点个数计算，
章节测验同样计为一个任务点；仅依据视频的 `isPassed` 会遗漏章节测验，因此不以其推算进度。

### 完成任务点

```bash
hsc play --all                 # 播放全部未通过的视频
hsc play --slow --speed=5      # 跳过快速上报，逐点模式下调到 5 倍
hsc play --limit=1 --debug     # 只处理一个，打印上报详情与服务端原始返回
hsc doc --all                  # 文档与图片任务点
```

播放时会打印进度条；终端里在同一行原地刷新（`refresh` 的章节进度、`play` 的播放进度与扫码等待同样），
日志写入 `state/logs/gcli.log`。

### 测验

```bash
hsc quiz dump      # 抓取题目，写入 state/quiz/quizzes.json
hsc quiz solve     # 调用配置的接口自动作答
hsc quiz submit    # 按 answers.json 提交，仅处理未完成的测验
hsc quiz submit --dry   # 只列出将要提交的答案，确认无误后再去掉 --dry
hsc quiz peek      # 查看已有批阅结果，并把批阅页的正确答案写入题库
hsc quiz bank      # 查看题库缓存
```

手工填写答案时，`state/quiz/answers.json` 的格式为：

```json
{
  "0": { "100001": "C", "100002": "ABD" },
  "1": { "100003": "true", "100004": ["extrovert"] }
}
```

外层的键是测验序号，内层的键是题目 id。多选连写为 `"ABD"`，判断题为 `"true"` 或 `"false"`，
填空为字符串数组，每个空一项。

## 命令一览

| 命令 | 说明 |
| --- | --- |
| `hsc login [--qr\|--pw] [--force]` | 登录，优先本地凭据，否则扫码 |
| `hsc check` | 检查会话与当前课程，失效时返回非零退出码 |
| `hsc logout [--all]` | 退出登录 |
| `hsc cred save\|show\|status\|forget` | 加密凭据管理 |
| `hsc import [文件] [--check]` | 从浏览器导入 cookie（备用登录） |
| `hsc config [show\|init]` | 查看或重新生成 `state/config.toml` |
| `hsc init [序号\|链接]` | 列出课程并按序号选课 |
| `hsc refresh [--retry-empty]` | 刷新课程快照（结构与全部任务点） |
| `hsc play [--all] [--speed=N] [--tick=N] [--slow] [--wait=N] [--limit=N] [--objectid=X] [--dry] [--debug]` | 视频进度上报 |
| `hsc doc [--all] [--limit=N] [--id=N]` | 文档与图片任务点 |
| `hsc quiz dump\|solve\|submit\|peek\|bank [--only=N] [--dry] [--no-cache] [--clear]` | 测验五步流程 |
| `hsc captcha-test` | 验证码识别自测 |
| `hsc version` | 打印版本号 |
| `hsc help [命令]` | 用法总览或单条命令帮助 |

`play`、`doc`、`quiz` 都支持 `--id=N` 临时切换到第 N 门课，不必先执行 `init`。

每个命令都支持 `--help`，等价写法为 `hsc help <命令>`：

```bash
hsc play --help
hsc help play
```

## 输出约定

- 运行时输出带 `[HH:MM:SS]` 前缀；表格、帮助文本与报错不带
- 提示句同样带时间戳；输出行不使用前导空格表示层级
- 颜色用于区分状态：完成=绿、错误=红、警告=黄、信息与表头=青、跳过=暗灰
- 输出到终端时上色，管道或重定向时自动退化为纯文本，写入日志文件时也去色
- 进度条、等待计数在终端里用回车原地刷新；管道/重定向时逐行输出

## 视频倍速

`play` 默认使用结束事件：先发一次起点心跳，再用 `isdrag=4` 直接上报 `duration`，不等待 `tick`；
未通过时回退逐点模式。回退后，课程是否允许倍速取决于 `otherInfo` 字段：标记 `rt_0.9` 与 `rt_d`
的任务点不受限制；标记 `rt_1` 的任务点由服务端校验进度与真实流逝时间，只能按 1 倍速。
逐点模式中，支持倍速的任务点默认按 10 倍推进，`--speed` 只能下调，超过 10 会被限制为 10；
限速任务点会自动降到 1 倍，`--speed` 无效。实测说明见 [docs/PROTOCOL.md](docs/PROTOCOL.md) 的“结束上报”。
`--slow` 可跳过快速上报，直接走逐点模式；`--speed` 和 `--tick` 只能与 `--slow` 同用。

`refresh` 会直接标出倍速结论，例如「全部支持倍速」「3 个限 1 倍速」。

## 长时间运行

会话约 12 小时过期。`play`、`quiz submit` 与 `doc` 在运行中检测到会话失效时，
会用本地加密凭据自动重新登录一次并继续，无需等到运行结束才发现全部失败。

三条限制：

- 每次运行最多重登一次；失败后不再对后续任务重复尝试，避免反复发送验证码
- 没有 `state/auth/cred.enc.json` 时不做尝试，直接提示手动登录
- 被要求动态验证码时立即停止

单个视频失败后会等两秒自动重试一次；会话失效、任务点缺失这类不可恢复的错误不重试。

## 自动答题

接口配置保存在 `state/config.toml`，首次运行任何命令时自动生成。

```toml
[llm]
# 未命中题库的题才调用接口；设为 true 并填 api_key 后启用
enabled = false
base_url = "https://api.deepseek.com"
api_key = ""
model = "deepseek-flash"
temperature = 0.2
max_tokens = 4096
timeout_seconds = 60

[quiz]
# solve 完成后是否直接交卷
auto_submit = false
# 参与自动作答的题型：choice=单选 multi=多选 judge=判断 fill=填空 essay=简答
types = ["choice", "multi", "judge", "fill"]
# 每题之间的间隔，避免触发限流
delay_ms = 300
# 单题失败重试次数
retries = 2
```

`hsc quiz solve` 会先查题库，命中就不调用接口；没有命中的题才需要把 `enabled` 改为 `true`
并填写 `base_url` 与 `api_key`。兼容 OpenAI 格式的服务均可使用。
`hsc config` 查看当前值，`api_key` 以 * 代替。

`quiz solve` 只把答案写入 `state/quiz/answers.json`，`quiz submit` 也不会写题库。平台批阅后，
执行 `quiz peek`：批阅页给出正确答案时直接采用；没给正确答案但标记为「完全正确」的题目，
才采用本次作答。部分正确、错误或尚未批阅的题目不会写入 `state/quiz/qbank.json`
（来源标记 `graded`），再次执行 `quiz solve` 时可复用它们，减少接口调用。
若 `quizzes.json` 为空（例如所有测验已提交），会按 `scan.json` 重新定位已提交的测验。
重复执行不会追加相同的题；题库已是最新时不会再次保存。
`qbank.json` 按 `courseId` 分组并保存 `courseName`，`hsc quiz bank` 会按课程分别显示。
选项类题目保存的是选项文本而不是字母，
因此后台调整选项顺序也不会匹配错误。加 `--no-cache` 可跳过缓存重新提问，
`hsc quiz bank --clear` 清空题库。

简答题默认不参与作答，`types` 中不含 `essay`（这类题需要人工批改，作答也不计入成绩）。
自动答案会合并进已有的 `answers.json`，不会覆盖手工填写的内容。

未配置接口且遇到未命中题库的题时，`solve` 会直接打印可复制的 `[llm]` 片段与文件路径。

## 数据与隐私

程序不收集使用数据，没有遥测与统计上报，也不常驻后台，执行完即退出。

本地只写 `state/` 一个目录：

| 内容 | 位置 | 说明 |
| --- | --- | --- |
| 登录态 | `state/auth/cookies.json` | 与浏览器 cookie 等价，用于访问课程平台 |
| 上次登录账号 | `state/auth/account.json` | 保存 UID 与账号名，用于识别换号、校验凭据归属 |
| 加密凭据 | `state/auth/cred.enc.json` | AES-256-GCM，密码不以明文落盘 |
| 课程与题目 | `state/course/`、`state/quiz/` | 抓取结果与作答缓存 |
| 运行日志 | `state/logs/` | `gcli.log` 记录每次执行；超过 2 MB 自动轮转为 `gcli.log.1` |

`state/` 已在 `.gitignore` 中排除，不会被提交，也不会打入发布包。
`state/` 下的 JSON 文件均为原子写入（先写临时文件，再改名覆盖），POSIX 权限为 0600。
换号登录时会清除当前课程选择和课程/测验快照，保留题库；需要重新执行 `hsc init`。
本地加密凭据不会随扫码换号改写；自动重登前会比对 `account.json` 的账号名（旧状态退回 cookie 的 `uname`），
账号不一致时不用旧凭据。账密登录成功后凭据会绑定到 UID；每次载入登录态也会按 cookie 的 `_uid`
核对 `account.json`，发现是另一个账号就清除账号绑定的课程/测验状态。
用 `hsc init` 切换到另一门课时，会清空旧课程的 `quizzes.json`、`answers.json` 与
`quiz-readable.txt`；题库按 `courseId` 分组保留。

凭据的加密密钥由主机名与当前用户名经 scrypt 派生，不保存在磁盘上。
换机器或重装系统后需要重新执行 `hsc cred save`；反之，凭据文件复制到其他机器后也无法解密。

对外只访问三类地址：

- `smartcourse.hust.edu.cn`：课程平台，任务点抓取与上报
- `pass.hust.edu.cn`：统一身份认证，仅登录时访问
- 所配置的 LLM 接口：仅在使用 `hsc quiz solve` 时访问，默认 `api.deepseek.com`

除此之外不向任何第三方发送数据。使用自动答题时，题目内容会发送至所配置的接口；
若不希望题目离开本机，把 `[llm]` 的 `enabled` 保持 `false`：题库能命中的题仍可直接复用，
未命中的题会提示配置接口，也可以手工填写 `answers.json`。

## 实现要点

1. **播放上报需要签名**：`enc = md5([clazzId][userid][jobid][objectId][playingTime][d_yHJ!$pdA~5][duration][clipTime])`，
   其中 `userid` 取 cookie 中的 `_uid`，不是链接里的 `cpi`，用错会被服务端静默忽略。
2. **是否通过以每次上报响应里的 `isPassed` 为准**，不是固定百分比。普通 `isdrag=0` 逐点心跳
   仍要按 `tick` 间隔、进度递增；实测先发一次起点心跳，再用 `isdrag=4` 直接报 `duration`
   即可通过（见 [docs/PROTOCOL.md](docs/PROTOCOL.md) 的“结束上报”）。
3. **章节卡片接口的 `num` 是 tab 序号**，`num=0` 为学习材料 tab，`num=1` 为练习题 tab，
   `refresh` 会逐章扫描全部 tab。`num=0` 的附件中同样可能有 `workid` 测验。

完整协议记录见 [docs/PROTOCOL.md](docs/PROTOCOL.md)，包含 CAS 登录、验证码、播放签名与交卷字段。

## 实测数据

| 课程类型 | 任务点 | 结果 |
| --- | --- | --- |
| `rt_d` 不限速 | 154 视频、12 章节测试 | 10 倍速 1 小时 44 分，154/154 通过 |
| `rt_1` 限速 | 49 视频、49 文档、46 练习题 | 视频按 1 倍速约 9 小时，练习题 43/45 满分 |
| `rt_d` | 44 视频、44 章节测验 | 全部交卷 |

验证码识别以 80 张标注样本做留一验证：单字 97.5%（312/320），整图 90.0%（72/80）。
该结果由 `hsc captcha-test` 复现，需要自备 `state/labels.json` 与 `state/captchas/` 下的样本。

## 常见问题与反馈

报错对照与使用疑问都整理在 [docs/FAQ.md](docs/FAQ.md)。FAQ 未覆盖的问题，
请在 [Issues](https://github.com/xcdoge/hust-smartcourse-cli/issues) 中提交，并按照 Issue 模板填写。
提交前请先搜索已有 Issue；请勿粘贴账号、密码或 cookie。

## 鸣谢

感谢 [智慧树自动化学习 cli](https://github.com/pjm314159/zhs) 与
[hust-cli](https://gitcode.com/BingyanStudio/hust-cli) 提供的灵感；
也感谢隔壁项目 [hust-course-hack](https://github.com/flyingpig233-cpu/hust-course-hack)
公开的播放实现与 answer-bank 题库。

## 版本变化

详见 [CHANGELOG.md](CHANGELOG.md)。

## License

[MIT](LICENSE)
