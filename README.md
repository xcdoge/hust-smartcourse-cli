# hust-smartcourse-cli

[![Node](https://img.shields.io/badge/node-%3E%3D18-brightgreen.svg)](https://nodejs.org/)
[![Go](https://img.shields.io/badge/go-%3E%3D1.27-00ADD8.svg)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Downloads](https://img.shields.io/github/downloads/xcdoge/hust-smartcourse-cli/total?label=downloads)

**[智慧华中大课程平台](https://smartcourse.hust.edu.cn) 任务点自动化工具**。纯 HTTP 实现，不启动浏览器，
可长期运行在服务器上。覆盖视频进度、文档与图片任务点、章节测验与练习题；登录支持企业微信扫码与
账号密码，内置验证码识别。

> 本项目仅供学习 HTTP 协议与前端逆向。使用它违反平台用户协议，可能被判定为学习行为异常并取消成绩，
> 后果自负。

---

## 两个实现

| 实现 | 目录 | 依赖 | 说明 |
| --- | --- | --- | --- |
| Go 版（推荐） | `go/` | 无 | 编译为约 8 MB 单文件，下载即用 |
| Node 版 | `src/` | Node 18 以上 | 参考实现，改动文案与验证协议较快 |

两者共用同一个 `state/` 目录，加密凭据格式一致，可以交替使用，不需要重新登录。

## 安装

### Go 版（推荐）

从 [Releases](https://github.com/xcdoge/hust-smartcourse-cli/releases) 下载对应平台的 `hsc-*` 文件即可使用。

双击 exe 会进入交互模式：打印用法后停在 `hsc>` 提示符，输入命令回车执行，输入 `q` 退出，
因此窗口不会一闪而过。在终端中带参数执行时是普通命令行：`hsc.exe play --all`。

自己编译需要 Go 1.27 以上：

```bash
cd go
go build -trimpath -ldflags="-s -w" -o hsc.exe .
```

### Node 版（仅供参考，不推荐）

```bash
git clone https://github.com/xcdoge/hust-smartcourse-cli.git
cd hust-smartcourse-cli
npm install
```

Node 版同样提供交互模式，行为与 exe 一致：

```bash
npm start                        # 等价于 node src/cli.mjs
node src/cli.mjs play --all      # 也可以直接执行单条命令
```

Node 18 以下会报错，因为用到内置 `fetch` 与 `AbortSignal.timeout`。

### Windows 提示未知发布者

exe 使用自签名证书签名，Windows 默认不信任该根证书。消除提示的方法：下载 `hsc-codesign.cer`，
双击安装到「受信任的根证书颁发机构（当前用户）」。不安装也可使用，
在 SmartScreen 中依次选择「更多信息」与「仍要运行」即可。

## 快速开始

### 登录

```bash
hsc login                            # 默认扫码，二维码保存为 state/auth/login-qr.png
hsc login --pw                       # 账号密码，自动识别验证码
hsc login --pw --phone-code=xxxxxx   # 平台要求动态验证码时改用这条
hsc login --pw --manual --code=5x9r  # 不自动识别验证码：--manual 只存图片，--code 指定结果
hsc login --force                    # 忽略现有会话，强制重新登录
hsc check                            # 检查会话是否仍然有效
hsc logout                           # 清除 cookie；加 --all 连同加密凭据一起清除
```

登录前会先检查现有会话，仍然有效时直接返回，无需重新扫码。

账号密码可以加密保存在本地，密钥由机器信息经 scrypt 派生，换机器后无法解密：

```bash
hsc cred save <学号> <密码>
hsc cred show      # 密码以 * 代替
hsc cred status    # 查看凭据文件状态与能否解密
hsc cred forget    # 删除已保存的凭据
```

`login-qr` 与 `login-pw` 作为旧命令名保留，分别等价于 `hsc login` 与 `hsc login --pw`。

### 选择课程

```bash
hsc init                                          # 列出账号下的课程
hsc init 3                                        # 选择第 3 门，自动抓取结构并扫描
hsc init "https://smartcourse.hust.edu.cn/...?courseid=...&clazzid=..."
```

选课结果写入 `state/course/target.json`。章节较多时可加 `--no-scan` 只抓结构不扫描；
课程列表有增删时加 `--refresh` 重新拉取。

### 采集课程结构

```bash
hsc course   # 章节、视频、文档、测验，写入 state/course/course.json
hsc scan     # 逐章扫描全部 tab，包含练习题，写入 state/course/scan.json
```

`course` 只读取学习材料所在的 tab，练习题位于另一个 tab，因此需要 `scan` 才能覆盖完整。
`quiz` 与 `doc` 读取 `scan` 的结果。

### 完成任务点

```bash
hsc play --all                 # 播放全部未通过的视频
hsc play --all --speed=5       # 下调至 5 倍
hsc play --limit=1 --debug     # 只处理一个，打印上报详情与服务端原始返回
hsc doc --all                  # 文档与图片任务点
```

播放时会打印进度条，并记录到 `state/logs/play.log`。

### 测验

```bash
hsc quiz dump      # 抓取题目，写入 state/quiz/quizzes.json
hsc quiz solve     # 调用配置的接口自动作答
hsc quiz submit    # 按 answers.json 提交，仅处理未完成的测验
hsc quiz submit --dry   # 只列出将要提交的答案，确认无误后再去掉 --dry
hsc quiz peek      # 查看已有批阅结果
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
| `hsc login [--qr\|--pw] [--force]` | 登录，默认扫码 |
| `hsc check` | 检查会话，失效时返回非零退出码 |
| `hsc logout [--all]` | 退出登录 |
| `hsc cred save\|show\|status\|forget` | 加密凭据管理 |
| `hsc config [show\|init]` | 查看或重新生成 `state/config.toml` |
| `hsc init [序号\|链接] [--no-scan] [--refresh]` | 列出课程并按序号选课 |
| `hsc course` | 抓取课程结构 |
| `hsc scan` | 扫描每章全部 tab，包含练习题 |
| `hsc play [--all] [--speed=N] [--tick=N] [--limit=N] [--objectid=X] [--dry] [--debug]` | 视频进度上报 |
| `hsc doc [--all] [--limit=N]` | 文档与图片任务点 |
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
- 颜色用于区分状态：完成=绿、错误=红、警告=黄、信息与表头=青、跳过=暗灰
- 输出到终端时上色，管道或重定向时自动退化为纯文本，写入日志文件时也去色

## 视频倍速

课程是否允许倍速取决于 `otherInfo` 字段。标记 `rt_0.9` 与 `rt_d` 的任务点不受限制；
标记 `rt_1` 的任务点由服务端校验进度与真实流逝时间，只能按 1 倍速。

支持倍速的任务点默认按 10 倍推进，`--speed` 只能下调，超过 10 会被夹到 10（测试最高为 10 倍速，不保证更高倍速无异常，故限速）。
限速任务点会自动降到 1 倍， `--speed` 无效。

`course` 与 `play` 会直接标出结论，例如「全部支持倍速」「3 个限 1 倍速」。

## 自动答题

接口配置保存在 `state/config.toml`，首次运行任何命令时自动生成。

```toml
[llm]
# 改成 true 才会真正调用接口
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

将 `enabled` 改为 `true` 并填写 `base_url` 与 `api_key` 后，`hsc quiz solve` 才会调用接口，
兼容 OpenAI 格式的服务均可使用。`hsc config` 查看当前值，`api_key` 以 * 代替。

答过的题存入 `state/quiz/qbank.json`，再次作答同一门课时直接复用，几乎不产生接口调用。
选项类题目保存的是选项文本而不是字母，因此后台调整选项顺序也不会匹配错误。
加 `--no-cache` 可跳过缓存重新提问，`hsc quiz bank --clear` 清空题库。

简答题默认不参与作答，`types` 中不含 `essay` （因为这类题需要人工批改，作答也不计入成绩）。
自动答案会合并进已有的 `answers.json`，不会覆盖手工填写的内容。

未配置接口时，`solve` 会直接打印可复制的 `[llm]` 片段与文件路径。

## 数据与隐私

程序不收集使用数据，没有遥测与统计上报，也不常驻后台，执行完即退出。

本地只写 `state/` 一个目录：

| 内容 | 位置 | 说明 |
| --- | --- | --- |
| 登录态 | `state/auth/cookies.json` | 与浏览器 cookie 等价，用于访问课程平台 |
| 加密凭据 | `state/auth/cred.enc.json` | AES-256-GCM，密码不以明文落盘 |
| 课程与题目 | `state/course/`、`state/quiz/` | 抓取结果与作答缓存 |
| 运行日志 | `state/logs/` | `gcli.log` 记录每次执行，`play.log` 记录播放 |

`state/` 已在 `.gitignore` 中排除，不会被提交，也不会打进发布包。

凭据的加密密钥由主机名与当前用户名经 scrypt 派生，不保存在磁盘上。
换机器或重装系统后需要重新执行 `hsc cred save`；反过来说，凭据文件被拷到别的机器也无法解密。

对外只访问三类地址：

- `smartcourse.hust.edu.cn`：课程平台，任务点抓取与上报
- `pass.hust.edu.cn`：统一身份认证，仅登录时访问
- 你配置的 LLM 接口：仅在使用 `hsc quiz solve` 时访问，默认 `api.deepseek.com`

除此之外不向任何第三方发送数据。使用自动答题时，题目内容会发给你配置的接口；
若不希望题目离开本机，把 `[llm]` 的 `enabled` 保持 `false`，改为手工填写 `answers.json`。

## 实现要点

1. **播放上报需要签名**：`enc = md5([clazzId][userid][jobid][objectId][playingTime][d_yHJ!$pdA~5][duration][clipTime])`，
   其中 `userid` 取 cookie 中的 `_uid`，不是链接里的 `cpi`，用错会被服务端静默忽略。
2. **判过点在 `duration - 2` 秒处**，报满 100% 反而无效。进度必须单调递增，
   两次上报之间要按 `tick` 间隔等待，否则服务端判定为非法跳转。
3. **章节卡片接口的 `num` 是 tab 序号**，`num=0` 为学习材料，`num=1` 为练习题，
   只抓 `num=0` 会漏掉全部练习题，因此需要 `scan`。

完整协议记录见 [docs/PROTOCOL.md](docs/PROTOCOL.md)，包含 CAS 登录、验证码、播放签名与交卷字段。

## 实测数据

| 课程类型 | 任务点 | 结果 |
| --- | --- | --- |
| `rt_d` 不限速 | 154 视频、12 章节测试 | 10 倍速 1 小时 44 分，154/154 通过 |
| `rt_1` 限速 | 49 视频、49 文档、46 练习题 | 视频按 1 倍速约 9 小时，练习题 43/45 满分 |
| `rt_d` | 44 视频、44 章节测验 | 全部交卷 |

验证码识别以 80 张标注样本做留一验证：单字 97.5%（312/320），整图 90.0%（72/80）。
该结果由 `hsc captcha-test` 复现，需要自备 `state/labels.json` 与 `state/captchas/` 下的样本。

## 常见报错

### 登录与会话

| 报错 | 原因 | 处理 |
| --- | --- | --- |
| `未登录，请先执行 hsc login` | `state/auth/cookies.json` 不存在或为空 | 执行 `hsc login` |
| `会话已失效，先执行 hsc login` | cookie 过期，请求被导向登录页 | 重新登录，进度不会丢失 |
| `登录态损坏，请重新执行 hsc login` | cookie 文件损坏 | 删除 `state/auth/cookies.json` 后重新登录 |
| `扫码等待超过 3 分钟，请重新执行 hsc login` | 二维码超时 | 重新执行并扫码 |
| `设备指纹变化，需要动态验证码（已发送）` | 换了设备或网络，平台要求二次验证 | 加 `--phone-code` 提交手机收到的验证码 |
| `验证码多次未通过，可手动指定` | 自动识别连续失败 | 打开 `state/auth/login-captcha.gif` 后加 `--manual --code=XXXX` |

### 课程与快照

| 报错 | 原因 | 处理 |
| --- | --- | --- |
| `未配置课程，请执行 hsc init "<课程链接>"` | 没有 `state/course/target.json` | 执行 `hsc init`，按序号选课 |
| `序号 X 超出范围（共 N 门课）` | 序号写错，或课程列表已变动 | 先执行 `hsc init` 查看当前列表 |
| `参数 "X" 既不是序号也不是课程链接` | 传给 `init` 的参数格式不对 | 用序号，或从地址栏复制完整链接 |
| `课程快照属于另一门课` | 切课后没有重新抓取结构 | 执行 `hsc course` |
| `扫描快照属于另一门课` | 同上，针对练习题数据 | 执行 `hsc scan` |

### 播放

| 报错 | 原因 | 处理 |
| --- | --- | --- |
| `缺少课程快照，请先执行 hsc course` | 没有 `state/course/course.json` | 执行 `hsc course` |
| `未获取到 reportUrl` | 卡片里没有上报地址 | 按提示加 `--objectid` 单独重试 |
| `多次上报仍未通过` | 进度被服务端拒绝，通常是限速或会话问题 | 稍后重试；限速课程只能 1 倍速 |
| `登录态缺少 _uid` | cookie 不完整，会话实际已失效 | 重新登录 |

### 测验与接口

| 报错 | 原因 | 处理 |
| --- | --- | --- |
| `缺少 state/quizzes.json，先执行 hsc quiz dump` | 还没有抓题 | 执行 `hsc quiz dump` |
| `缺少 state/quiz/answers.json` | 没有答案 | 执行 `hsc quiz solve`，或手工填写 |
| `接口返回 HTTP 401` | `api_key` 无效或未填写 | 检查 `state/config.toml` 的 `[llm]` 段 |
| `接口返回非 JSON` | `base_url` 填错，返回了网页 | DeepSeek 用 `https://api.deepseek.com`，不要带多余路径 |
| `模型返回空内容` | 模型名不对，或 `max_tokens` 太小 | 用 `deepseek-flash`，`max_tokens` 不少于 4096 |

### 参数

| 报错 | 原因 | 处理 |
| --- | --- | --- |
| `未知选项 "--xxx"` | 选项拼错，或用了已移除的短选项 | 执行 `hsc <命令> --help` 查看可用选项 |
| `未知命令 "xxx"` | 命令名拼错 | 执行 `hsc help` 查看全部命令 |

## FAQ

### 会话多久过期

约 12 小时。重新登录即可，进度不会丢失，已完成的任务点会自动跳过。

### 为什么漏掉练习题

章节有两个 tab，练习题位于 `num=1` 那一页。执行 `hsc scan` 补齐。

### 测验答案来源

程序不提供答案。`dump` 只负责抓取题目，`submit` 读取 `state/quiz/answers.json`，
该文件由手工填写，或由 `solve` 调用接口生成。

### 为什么不使用 Playwright

驱动真实浏览器需要子进程与命名管道，在受限环境和持续集成环境中会因 `spawn EPERM` 失败。
纯 HTTP 实现更稳定，也能长期运行在服务器上。

### 换机器后为什么凭据无法解密

凭据密钥由机器信息经 scrypt 派生，换机器后无法解密，需要重新执行 `hsc cred save`。
会话 cookie 同样不通用，重新登录即可。

### 程序会改动系统网络设置吗

不会。程序的全部网络行为就是从进程内发往后端接口的 HTTP 请求，不调用系统命令，
不修改 hosts、DNS 与系统代理，不监听端口，不安装服务，也不写注册表。
下载与运行都不会影响无线连接。若同一网络下只有单台设备异常，应先排查网卡驱动与校园网认证客户端。

唯一涉及系统的是安装 `hsc-codesign.cer`，它只用于消除 SmartScreen 的「未知发布者」提示，
属于可选项。不安装也能正常使用，装过之后可以删除：

```powershell
Get-ChildItem Cert:\CurrentUser\Root | Where-Object { $_.Subject -like '*xcdoge*' } | Remove-Item
```

### 为什么倍速上限是 10 倍

10 倍是实测跑通的上限，更高的倍速未经验证，可能触发平台的进度校验。
默认就按 10 倍推进，`--speed` 只能下调。

## 鸣谢

感谢 [智慧树自动化学习 cli](https://github.com/pjm314159/zhs) 与
[hust-cli](https://gitcode.com/BingyanStudio/hust-cli) 提供的灵感。

## 版本变化

详见 [CHANGELOG.md](CHANGELOG.md)。

## License

[MIT](LICENSE)
