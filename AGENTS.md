# AGENTS.md

给 AI 编码代理看的工程说明。改代码前先读这一份，能省掉大部分返工。

## 这是什么

智慧华中大课程平台（`smartcourse.hust.edu.cn`，超星泛雅内核）的任务点自动化 CLI。
纯 HTTP 实现，不驱动浏览器。

Go 版是唯一的维护目标；Node 版已冻结，只作协议参考。

| 版本 | 目录 | 说明 |
| --- | --- | --- |
| Go | `go/` | 主力。单文件 exe，零运行时依赖 |
| Node | `src/` | 已冻结的参考实现，不再跟进新功能 |

两个版本共用 `state/` 目录和 `state/config.toml` 的格式，加密凭据互相兼容。

Node 版保留的理由只剩一个：`test/mock-play.mjs` 是不需要真实账号就能验证播放上报的手段。
cookie 导入已在 Go 侧实现为 `hsc import`，不再依赖 Node 版。其余功能只做 Go 版。

接口均来自实测逆向，没有官方文档（详见 `docs/PROTOCOL.md`）。不要凭猜测发明端点；
平台行为变化时以真实响应为准，重新抓包核对，并给对应条目补上实测日期。

## 当前状态

- 对外主命令：`login`、`init`、`refresh`、`play`、`doc`、`quiz`、`check` 等
- `course` 与 `scan` 已合并为 `refresh`，`login-qr` / `login-pw` 已移除
- 以稳定维护为主：只修实际问题；尚无需求的想法记入「未来方向」

## 目录

```
go/                    Go 版（module 名是 hsc）
  main.go              命令分发、用法文本、交互模式
  config.go            target.json 读取
  cas.go               CAS 账密登录
  login_cmd.go         登录 / 会话检查
  args.go              交互模式的引号分词
  course.go            卡片解析与课程快照结构
  scan_doc.go          refresh 全量扫描 + 文档任务点
  video.go             播放上报
  video_refresh.go     开播前刷新章节参数
  quiz_dump.go         抓取未完成测验的题目列表
  quiz_parse.go        题目结构、题干/选项解析
  quiz_submit.go       交卷与答案表单
  quiz_llm.go          LLM 调用与答案解析
  quiz_solve.go        自动答题
  config_toml.go       state/config.toml 读写
  import_cmd.go        从浏览器导入 cookie（备用登录）
  creds.go / cred_cmd.go 凭据加密
  data/captcha-model.json  验证码模型（go:embed）
src/                   Node 版
  cli.mjs              交互模式（npm start），按命令名 spawn 对应脚本
  lib/quiz-parse.mjs   题目解析
  lib/player.mjs       播放核心（可注入 base，便于 mock 测试）
  lib/const.mjs        路径与课程参数
  lib/config.mjs       config.toml 读写
  solve.mjs            自动答题
docs/PROTOCOL.md       协议逆向笔记（登录、播放签名、交卷字段）
docs/FAQ.md            常见问题：报错对照表 + 使用疑问
test/mock-play.mjs     本地 mock 服务端，不需要真实账号
data/captcha-model.json  验证码模型（与 go/data 下是同一份）
```

## 构建与测试

```bash
# Go
cd go
go build -o hsc .          # 产物约 8 MB
go test ./...              # 目前有 playTime 单位换算的用例

# Node
npm install
npm test                   # 启动 mock 服务端运行播放逻辑，不需要账号
node --check src/xxx.mjs   # 改完先过一遍语法
```

如果 `GOPATH` / `GOCACHE` 所在位置不可写，把它们指到可写目录：

```bash
export GOPATH=/some/writable/path
export GOCACHE=$GOPATH/cache
export GOTMPDIR=$GOPATH/tmp
```

CI 在 `.github/workflows/ci.yml`，push 与 pull request 时执行同样的检查：
Go 侧 `go vet`、`go test`、`go build`，Node 侧 `npm install`、`npm test`
与全部 `*.mjs` 的语法检查。

## 文案约定

命令行输出必须**朴素**，这条是硬要求：

- 不使用 `✔ ✘ ▶ ⚠` 等符号，不用 emoji
- 不用「下一步：」「两种填法：」「① ② ③」这类说教句式
- 提示与报错一律中文主导；技术名词（GIF/RSA/JSON/HTTP/CSV/LLM）保留原文，其余英文短语改中文
- 标点用全角：「：」「，」「；」「（）」，命令与参数保持半角
- **书面语，不用口语**。用正式句法，主语可省略，但动词和搭配要规范：
  「重跑」→「重新执行」，「隔一会儿」→「稍后」，「手写/填」→「手动填写」，
  「多半」→「可能」，「看列表」→「查看课程列表」，「抓题」→「抓取题目」，
  「调接口」→「调用接口」，「刷视频」→「播放视频」，「重刷/命中」→「再次作答 / 直接复用」，
  「白扫一次」→「无需重新扫码」，「打码」→「以 * 代替」，「省时间」→「缩短耗时」，
  「打开即算完成」→「打开即计为完成」
- 每条帮助固定四段：用法 / 说明 / 选项（或子命令、参数）/ 示例，不增删小节
- 报错要能直接指导下一步动作，例如
  `未登录，请先执行 hsc login`，
  而不是抛裸路径 `open D:\...\cookies.json: The system cannot find the file specified`
- 所有运行时输出都带 `[HH:MM:SS]` 前缀（`logf` / `outf` / `outln`），条目之间不加装饰性分隔符
- 报错不带时间戳，保持 `hsc: 原因` 一行到底
- 表格（课程列表、题目列表）和 `--help` 文本不加时间戳，避免每行一个前缀
- 提示/引导类句子同样用 `outln` / `outf` 带时间戳（如「选课: hsc init <序号>」）
- 配色参考 [zhs](https://github.com/pjm314159/zhs)：完成=绿、错误=红、警告=黄、信息/表头=青、
  跳过=暗灰、时间戳=绿；进度条填充青、满格绿
- 颜色只用于区分语义，不要在正常文本里乱涂
- 颜色没有开关：是终端就上色，管道/重定向自动退化成纯文本
- 不做 `NO_COLOR` / `HSC_COLOR` 之类的配置项，用户不该为了看见颜色去设环境变量
- 写日志文件时必须去色
- 进度类多次更新用 `progressView.update` 在终端原地刷新，结束用 `progressView.finish` 换行；
  普通 `log*`/`out*` 会先清掉当前进度行再输出（即“覆盖”）。非终端退回逐行
- Go 用 `logOK/logWarn/logErr/logDim`，Node 用 `lib/color.mjs` 的 `logln`，
  不要手写转义序列；Node 的表格输出仍用 `console.log`

改文案只改 Go 版。Node 版已冻结，两边文案不一致是预期状态。

## 文档维护

两份文档随代码同步演进：`docs/PROTOCOL.md` 记录平台协议，`docs/FAQ.md` 收纳报错与疑问。
代码行为变化时，同一次改动里把对应描述一并改掉，不要留到下一次。

### 改之前对照代码核实

文档里的端点、参数、报错原文、状态文件路径，必须是**当前代码里真实存在**的，
不能凭记忆写：

```bash
grep -rhn 'Errorf("' go/*.go | grep -v _test        # 报错原文
grep -rn 'smartOrigin\|ssoService\|courselistdata' go/*.go   # 端点
grep -n 'stateLayout' -A 25 go/config.go            # 状态文件路径
```

- PROTOCOL 只写**平台协议**。设计考量与此前遇到的问题记录属于 AGENTS，不要混进去
- 只写 main 上已有的功能。研究分支的接口与命令不进这两份文档
- 文档引用的源码文件（`go/xxx.go`、`tools/xxx.py`）必须真实存在，改名或删除时同步更新
- Node 已冻结，需要引用其文件时注明「已冻结，仅作参考」

### 脱敏

文档会公开，实测数据按下表处理：

| 类型 | 处理 |
| --- | --- |
| 课程 ID、班级 ID、学号 | 保留末几位或写占位符，如 `clazzId=…0001` |
| 题目 ID（qid、workId） | 换成 `111`、`112` 这类虚构值 |
| 真实课程名、教师名 | 换成「某课程」「测试课程」 |
| 账号、cookie 值 | 一律不出现 |
| 时长、字节数等统计值 | 可以保留，不构成个人标识 |

提交前扫一遍真实值：

```bash
grep -rn '1731000\|185190\|U2026' docs/ README.md
```

### 提交前检查

```bash
python -c "
import io
for p in ('docs/PROTOCOL.md','docs/FAQ.md'):
    t=io.open(p,encoding='utf-8').read()
    bad=[hex(ord(c)) for c in t if ord(c) in (0xad,0x200b,0xfeff)]
    print(p,'行数',t.count(chr(10))+1,'围栏',t.count(chr(96)*3),'不可见字符',bad or '无')
"
```

三条硬要求：

- 代码围栏数量必须是偶数，否则渲染会错乱
- 不可见字符必须为 0。0xad 软连字符、0x200b 零宽空格在粘贴表格时容易混入
- 换行必须是 LF

## 状态文件

`state/` 全部不入库（`.gitignore` 已排除），按用途分子目录：

| 路径 | 内容 |
| --- | --- |
| `config.toml` | LLM 配置，程序自动生成（留在顶层）|
| `auth/cookies.json` | 登录态 |
| `auth/account.json` | 上次登录的平台 UID 与账号名，用于识别换号和校验凭据归属 |
| `auth/cred.enc.json` | 加密凭据（AES-256-GCM + scrypt，密钥绑机器）|
| `course/target.json` | 课程参数，`hsc init` 生成 |
| `course/course.json` / `course/scan.json` | 结构与扫描快照（带 courseId，用于校验）|
| `quiz/quizzes.json` / `quiz/answers.json` / `quiz/qbank.json` | 题目、答案、题库 |
| `logs/gcli.log` | 运行日志（超过 2 MB 轮转为 `gcli.log.1`） |

路径统一走 `statePath(name)`（Go）/ `stateFile(name)`（Node），**不要在别处手工拼接 `state/xxx`**。
新增文件时先往这两张布局表里加一行，迁移逻辑会自动搬运旧文件。
JSON 统一经 `writeJSON` 原子写入（临时文件 → fsync → rename），权限 0600；不要绕过它直接 `os.WriteFile`。
`stateLayout` 的 `Scope` 决定清理范围：`auth` 登录临时文件不自动清，`global` 为共享数据
（qbank/config/日志），`account` 为选课与快照，`course` 为测验状态。清理统一走 `clearStateScope`，
新增状态文件时标好 Scope，不要在清理函数里另写文件名清单。
登录、扫码、import 成功时若平台 UID 与上次不同，会清除 `target.json`、课程快照和题目/答案；
`qbank.json` 与凭据保留。`logout` 会先记下当前 UID 再删 cookie，供下次登录比对。
用 `init`/`--id` 切到不同的 courseId 或 clazzId 时，清空旧课程的 `quizzes.json`、
`answers.json`、`quiz-readable.txt`（不清 qbank）；同一门课重复 init 不清理。

**任何情况下都不要把这些文件提交进仓库，也不要打进发布包。**
打 `dist/*.zip` 时排除 `state/`、`dist/`、`.git/`、`*.exe`、`*.log`。

## 改动的常见姿势

Node 版已冻结，以下涉及 `src/` 的说明只作背景参考，改代码时不需要同步。

**登录入口**：对外只有 `hsc login`（Node：`node src/login.mjs`），
本地有可用凭据时默认走账号密码，没有凭据才扫码；`--pw` / `--qr` 可显式指定。
登录成功（账密、扫码、import）会同步写入 `account.json` 的 `uid` 与 `username`；换号时清空
账号绑定的课程/测验状态，保留 qbank。扫码换号不会更新 `cred.enc.json`；自动重登和默认登录
用 `account.json` 的 `uid`/`username` 对比凭据账号，不一致时不会用旧账号凭据；账密登录
成功会给 `cred.enc.json` 写入 `uid` 绑定，有绑定时以 UID 为准（旧文件退回用户名比对，
需扫码或 `hsc cred save` 更新凭据）。`loadSession` 每次载入会话都按 cookie 的 `_uid`
对账 `account.json`，不一致就清理账号绑定状态（兜底所有登录/导入入口）。
登录/import 成功后的账号收尾统一走 `commitAccountSession`（换号清状态、写 uid/username、绑定凭据），
不要在一个入口单独补步骤。
`play`/`doc`/`quiz submit` 的自动续登统一用 `reloginState`（预算一次、失败后本次运行停止），
不要在各流程自行维护重登计数和失败布尔值。
会话失效判定统一在 `go/session.go`：`sessionExpired` 判跳转 URL，`errSessionExpired` 是统一错误，
`isSessionLost` / `isLoginPageText` 也在该文件；读页面内容统一走 `followChecked`（GET + 判失效），
不要在调用点各自 `Follow` 后再查 `sessionExpired`。
`refresh` 的 tab 重试遇 `errSessionExpired` 不重试；本轮直接返回且不写半截快照。

**加一个命令**：`go/main.go` 的 `switch` 里加分支 + 写实现文件 + 补 `help.go` 的条目 + 更新 README 命令表。

**Node 交互模式**：`src/cli.mjs` 用 readline 做提示符，命令表 `COMMANDS` 映射到脚本，
内部 `spawnSync` 调用（这样各脚本的 `const.mjs` 初始化仍会正常执行）。新增命令时在表中添加一行。

**帮助文本**：每个命令都必须支持 `--help`（不提供 `-h`）。文本集中在 `go/help.go` 的
`commandHelp`，`hsc help <命令>` 复用同一份。漏加会让 `--help` 落到业务逻辑里。

**选课与 `--id`**：`go/courses.go` 负责课程列表（POST `/mooc-ans/visit/courselistdata?courseType=1`，
`courseType=0` 返回空）、缓存到 `state/courses.json`、按序号写 `target.json` 并重抓结构。
`play`/`quiz` 的 `--id=N` 走 `switchCourse`。Node 侧因为 `const.mjs` 在 import 阶段就读 target，
`--id` 用「切换后 respawn 自身」的方式实现，不要在 import 之前改文件。
所有选课入口（`init <序号>`、`init <链接>`、`--id`）写 `target.json` 统一走
`writeCourseSelection`；courseId/clazzId 变化时由它清旧课程的测验状态，不要在各入口自行清。

**改播放逻辑**：`go/video.go` 的 `playOne`。注意三个不变量：
`playTime` 是毫秒；普通 `isdrag=0` 逐点心跳仍按 tick 间隔推进，同一 dtoken 连续大跳会被限流；
`duration - 2` 只是当前逐点逻辑的目标，不是服务端硬阈值。2026-12-19 实测：先发起点心跳，
再用 `isdrag=4` 直接报 `duration` 即可通过；前置上报和完成状态回读的注意事项见 `docs/PROTOCOL.md`。
`play` 默认先走这条快路径，失败会回退逐点上报；`--slow` 可跳过快路径，`--speed`/`--tick`
只能与 `--slow` 同用（否则报错），自动回退逐点时使用内置默认值。快路径的普通请求错误也会
回退逐点；会话失效和非重试型错误仍直接返回。
视频失败的分类用类型：`errVideoNotPassed` 表示到点仍判未通过，`nonRetryablePlayError` 标记
时长异常/reportUrl 缺失/objectId 找不到等重试无效的错误；不要在 `shouldRelogin` 或
`playErrRetryable` 里新加错误文本匹配。

**修改抓取题目**：`go/quiz_parse.go` 的 `parseQuiz`，按 `id="question<qid>"` 切块；题干标题片段统一由
`extractQuestionTitle` 取（qtContent → newZy_TItle → Zy_TItle → 整块回退），回退时先剥标签再截断。

**改自动答题**：`go/quiz_llm.go` 的提示词和 `parseAnswer`，题型归一为
choice / multi / judge / fill / essay 五种，统一用 `QuestionKind` 类型和 `kindChoice` 等常量。
`quiz solve` 先查当前课程的题库：qid 命中且题干
hash 一致时直接用；qid 对不上时按题干 hash 找同题，多条目答案不一致就不采用。
全部题命中题库时不要求配置 LLM；未命中时才检查 `[llm]`。

**题库缓存**：`go/quiz_bank.go` 与 `src/lib/bank.mjs`。键是 qid，值里存题干指纹
（防 qid 复用）和**选项文本**。复用时必须按文本反查当前字母，不能直接回放字母——
老师可以开选项乱序，字母是位置标签。只在 `quiz peek` 从已批阅页面解析到正确答案后写入；
solve、submit 阶段不写。条目带 `source: "graded"`，不是 `graded` 的旧缓存不采用。
`qbank.json` 顶层是 `{"version":2,"courses":{courseId:{"courseName","entries":{qid: entry}}}}`，
旧版平铺题库读入时归入 courseId 为空的「未分类（旧版题库）」。
批阅页没有正确答案时，只认 `marking_dui`（完全正确）的该题作答；`marking_cuo` / `marking_bandui`
不写入。`quizzes.json` 为空时，`quiz peek` 会按 `scan.json` 重新抓已提交测验的批阅页。
（2026-12-18 实测：批阅页题干在 `div.qtContent`，`myAnswer` 文本带「我的答案：」前缀，
对错标记为 `marking_dui` / `marking_cuo` / `marking_bandui`。）

## 未来方向

暂不实现，仅在遇到实际需求时考虑。

- `getStudyCourse` 目前从 `/fyportal-smartcourse/wfw/courselist/course3` 页面解析 `sectionId` 与
  `semesterNum`，再用它们请求课程列表。2026-12-18 实测直接传 `sectionId=0` 返回同样的 11 门课程，
  以后可简化为固定 `sectionId=0`，少依赖两个页面参数
- 文档的 `jtoken` 目前取自 `mArg.attachments[].jtoken`（2026-12-18 实测 49 个文档全部非空）。
  若以后遇到 `jtoken` 为空，可按卡片 id 调 `/mooc-ans/phone/wxcard`（参数含 `cardid`、`courseid`、
  `knowledgeid`、`clazzid`、`cpi`），从响应的 `window.AttachmentSetting.attachments[].jtoken` 获取
- 支持智慧树、优学院等其他平台需要另接一套登录与课程接口，工作量较大，当前不做

## 已知约束（经验与注意事项）

以下为实测结论；新增或修改条目时写明实测日期，平台行为变化后以最新实测为准。

1. **`playTime` 是毫秒，`attDuration` 是秒**。混用会让部分观看的视频从 349000 起报，
   服务端判定为非法跳转，所有上报静默失败（返回 200 但 `isPassed=false`）。
2. **上报的 `userid` 用 cookie 里的 `_uid`**，不是 URL 里的 `cpi`。用错同样静默失败。
3. **章节卡片接口的 `num` 是 tab 序号**（0 学习材料 tab、1 练习题 tab），不是分页。只抓 0 会漏练习题。
   tab 名与附件类型无关：`num=0` 的附件中同样可能挂着 `workid` 章节测验。
4. **`mArg` 前面有一句 `mArg = "";`**，解析时要按 `mArg\s*=\s*\{` 定位。
5. **`http.Client` 必须设置 Jar**，否则 `CASTGC` 这类 Set-Cookie 不会写入 cookie jar，换取票据时无法取得会话。
6. **Go 1.24+ 拒绝 512 位 RSA**，CAS 发的正是 512 位，见 `go/rsa512.go` 中手工实现的填充。
7. **填空的 `answertype` 沿用页面隐藏域**（2），不要用自己推断的题型码覆盖。
8. **`type Answer` 必须是别名 `= json.RawMessage`**，定义类型会被编码成 base64。
9. **`rt_1` 的课只能 1 倍速**（指逐点模式；快速上报走结束事件）。`otherInfo` 里 `rt_1` 表示限速，服务端会校验「进度 ≈ 真实流逝时间」，
   不要把 `--speed` 传入强行运行；`speedLimited()` 负责判定，`play` 会自动降到 1 倍。
   逐点模式下支持倍速的课默认按 `maxPlaySpeed`（10 倍）推进，`--speed` 只能下调，
   超过 10 会被限制。
10. **普通 `isdrag=0` 逐点心跳必须按 tick 间隔 sleep**。一次性快速推进会被服务端判为非法跳转，
    表现为所有 `isPassed=false`。步长是 `speed*tick`，间隔是 `tick` 秒。`isdrag=4` 的结束事件
    不受这个限制：2026-12-19 实测先发起点心跳，再直接报 `duration`（`isdrag=4`）可通过。
11. **交卷地址不能直接 resolve 相对路径**。练习题页面的表单 action 是
    `addStudentWorkNewWeb?...`（相对地址），按页面路径 `/mooc-ans/api/work` 解析会拼成
    `/mooc-ans/api/addStudentWorkNewWeb`，这是 404，表现为交卷返回一堆 HTML。
    正确端点是 `/mooc-ans/work/addStudentWorkNewWeb`。单元检测题给的是带 `/api/` 的完整路径，
    同样要替换成 `/work/`。三种形态分别处理，不要只写一个 replace。
12. **抓卡片要重试**。`/mooc-ans/knowledge/cards` 偶发返回没有 `mArg` 的页面（并发打过去更容易触发），
    一次失败就丢整章任务点。现在统一由 `refreshCourse` 重试 3 次，失败超 30% 直接报错。
13. **切课前必须刷新课程列表**。序号是相对「用户刚看到的列表」的，退课/加课会改变顺序，
    用缓存会把序号对应到另一门课。
14. **作业页面的标题能区分状态**：`做作业` 可作答、`查看作业` 已提交、`查看已批阅作业` 已出分、
    `500` 是平台自身异常。抓取题目和交卷前都要按标题过滤，否则会向已批阅的作业重复提交。
15. **`errNoCards` 对 `num > 0` 的 tab 是正常情况**：`num=0` 是学习材料 tab；练习题等 tab
    没有内容时页面没有 `mArg`，时间上不要退避睡眠，但仍要快速重试确认（共 2 次请求），
    以免偶发空页被当成空 tab；`num = 0` 缺 `mArg` 才按临时错误重试 3 次并退避。
    学习材料 tab 的附件同样可能有 `workid` 测验，不要按附件类型猜 tab。
    `hsc refresh --retry-empty` 可让空 tab 也走退避重试（原 `scan` 行为）。
16. **题干 hash 必须去掉分值**：作答页题干带 `（N分）`，批阅页不带；2026-12-18 实测因此
    出现 `题库复用 0`。`parseQuiz` 在算 `Stem` 前用 `reScore` 把分值剔除（`Score` 仍保留）。
17. **部分课程模板没有 `qtContent`**：题干在 `div.Zy_TItle` 里的 fontLabel div，前面另有
    `<i>题号</i>`；`parseQuiz` 取 `Zy_TItle` 时要把题号剥掉，空数可从 `tiankongsize<qid>` 读。

## 提交与发布

提交信息用中文，一行说清改了什么。

### 推送与发布一律由维护者本人执行

这条是硬性分工，代理不得代劳：

| 可以做 | 不可以做 |
| --- | --- |
| 修改代码、运行测试、构建、签名、打包源码 | `git push`（任何分支、任何 tag） |
| 写 CHANGELOG 与发布说明，`git commit` | 创建或修改 GitHub Release |
| 只读查询远端（`git ls-remote`、GET release） | 上传或删除 Release 附件 |

需要发布时，代理把提交与产物在本地准备齐全，然后列出待执行的动作交给维护者，
不要试图直接推送。遇到网络异常、凭据读取失败时同样不重试推送，直接移交。

### 发版节奏与发布说明

用户通常仅下载一次，之后不会主动查看更新；发布过于频繁亦会给关注者造成打扰。发版以「是否值得重新下载」为准，不以提交数量为准。

- 集中发版：修复与体验优化先以提交积累，待有一批用户可感知的改动后再发布一个版本。
  不得在短期内连续发布多个补丁版本，也不得为文档、注释或内部重构单独发版
- 已公开发布或有用户下载的版本不得再修改内容或移动 tag；发布后的任何改动，包括文案修正，均应留待下一版本。
  尚未发布且无人下载的版本可先行修改
- 不应假定用户会持续更新：首次下载的版本应当完整、稳定，不可将关键修复留待后续版本
- Release 说明首段应直接说明是否值得更新：先写受益人群（例如「建议 1.5.x 用户更新」）
  和一至两项最值得升级的改动，再列其余细节；不得只罗列条目
- 不提供自动检查更新、弹窗或催促。命令改名时应给出明确提示；可行时保留一个版本的兼容别名

### 版本号必须先对 GitHub

**定版本号之前，一定先查远端现状**，不能凭本地 tag 判断：

```bash
node tools/version-state.mjs      # 打印本地/远端 tag、release、附件数，并给出下一个版本号
```

这个脚本会做三件事：拉 GitHub 的 tag 与 release、和本地 tag 逐个比提交、算出下一个可用版本号。
返回非 0 表示存在不一致。

铁律：

- **远端已发布的版本号一律不能再改指向**。发布后 tag 就该冻结，之前发生过把
  `v1.5.2` / `v1.5.3` 重指到新提交、导致 release 里的二进制和 tag 源码对不上的事故
- 本地 tag 与远端不一致时，**以远端为准**，把本地 tag 还原到远端那个提交
- 已发布的版本号不得复用：后续改动在发版时递增补丁位（`1.5.3` → `1.5.4`），
  不得在同一版本号下修改内容
- 文档、注释类改动无需立即发版；但版本一经发布，不得再向原 tag 追加提交
- **minor 位冻结在 `1.6`**。功能已经定型，后续只递增补丁位（`1.6.1`、`1.6.2`……），
  不再按「加了功能」升 minor。只有出现破坏性改动才跳 minor，判据是：
  命令被删除或改名、`state/` 布局需要迁移、`config.toml` 旧格式不再兼容。
  这三条之外，改动再大也走补丁位
- 唯一例外是整条重发：下载量仍在个位数、且错在程序内的文案或说明时，可以删除 release 与
  tag，在修正提交上重新构建，再以同一版本号重建。`v1.5.4` 用过一次（`captcha-test` 的帮助
  文本指错了文件）。除此之外一律升补丁号

发版流程，前四步由代理完成：

```bash
# 0. 整理 dist/：上一版的源码包与发布说明移到 dist/archive/
# 1. 改 go/main.go 里 const version 和 package.json 的 version
# 2. 交叉编译四个平台到 dist/
cd go
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../dist/hsc-windows-amd64.exe .
GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../dist/hsc-linux-amd64 .
GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../dist/hsc-darwin-arm64 .
GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../dist/hsc-darwin-amd64 .
# 3. 打源码包（排除 state/ dist/ .git/ *.exe *.log）
python tools/pack.py vX.Y.Z   # 顶层目录固定为 hust-smartcourse-cli-vX.Y.Z
                              # 不要手工打包 zip，此前曾出现顶层目录为 stage/ 的包
# 4. 签名、写 CHANGELOG 与发布说明，提交到本地
```

**发版前先清理或归档旧版产物**：`dist/` 顶层只保留当前版本要上传的文件。
上一版的 `hust-smartcourse-cli-v*.zip` 与 `RELEASE_v*.md` 移到 `dist/archive/`（或删除）；
四个 `hsc-*` 二进制文件名不带版本，本次构建会覆盖，不需要另留。`repo/dist/` 按同样方式整理。
`hsc-codesign.cer` 每个版本都要用，不要清掉。

Windows 版用自签名证书签一下，证书是 `CN=xcdoge`，公钥放在 `dist/hsc-codesign.cer`。

后三步由维护者本人执行，代理只列出待办，不代为操作：

```bash
# 5. git tag -a vX.Y.Z && git push origin main vX.Y.Z
# 6. 在 GitHub 建 release，正文用 dist/RELEASE_vX.Y.Z.md
# 7. 上传 dist/ 下的四个二进制、源码包与 hsc-codesign.cer
```

### 远端访问一律走代理

所有推送与远端操作都必须经过本机代理，目前为 `127.0.0.1:7890`。仓库已经配置好：

```bash
git -C repo config --local http.proxy  http://127.0.0.1:7890
git -C repo config --local https.proxy http://127.0.0.1:7890
```

代理端口变化时改这两项即可，不要依赖环境变量：git **不读** `HTTP_PROXY` / `HTTPS_PROXY`，
直连的表现是 `RPC failed; curl 56 Recv failure: Connection was reset` 或
`schannel: failed to receive handshake`，看似「无法连接」，实际是请求未走代理。

新克隆的仓库没有这份配置，需要重新写入一次。

`curl` 走代理时还会因为 Windows schannel 的吊销检查失败：
`schannel: CRYPT_E_REVOCATION_OFFLINE (0x80092013)`，加 `--ssl-no-revoke` 跳过；
Python 的 urllib 不受影响（用的是 OpenSSL）。

往 release 里写正文要注意 CRLF：`\r\n` 原样提交会变成 `\r\r\n`，行数翻倍。
维护者上传前应把正文统一成 `\n`。

## 边界

这个项目的用途是协议学习和个人课程自动化。改动时不要加：
绕过平台风控的新手段、批量账号操作、把答案分享出去的功能。

## 安全底线

- cookie 值、密码、`api_key` 以及 `state/auth/` 下文件的内容，不得写进日志、报错或测试输出
- 调试输出与 Issue 附件同样遵循上述要求；提交前先脱敏
- 凭据只经 `state/auth/cred.enc.json` 加密保存，不新增明文副本
