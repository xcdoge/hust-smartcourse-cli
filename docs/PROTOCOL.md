# 协议逆向笔记

平台：`smartcourse.hust.edu.cn`，内核是**超星泛雅**（Chaoxing Fanya），
部署了自定义的 CAS 单点登录与若干反爬与限速策略。

本文记录五块逆向结果：**登录链路**、**课程与章节**、**播放上报签名**、**章节测验**、**作业模块**。

文中出现的课程名、班级编号、题目 ID 均以占位符或虚构值代替。
实现以 `go/` 为准，Node 版已冻结，相关文件仅在个别环节留作对照。

---

## 一、登录链路

```
GET /mooc-smartcourse/mooc2-ans/...        → 302 /passport-smartcourse/login
                                           → 302 /fyportal-smartcourse/sso/hust
                                           → 302 https://pass.hust.edu.cn/cas/login?service=...
```

CAS 是 HUST 定制版 Apereo，前端脚本 `login_stander_new.js`：

1. `POST /cas/rsa` 返回 512 位 RSA 公钥（base64 SPKI）
2. 前端用 `JSEncrypt`（PKCS#1 v1.5）分别加密账号、密码，填入 `#ul` / `#pl`
3. 表单提交到 `/cas/login?service=...`，成功返回 `302 ...?ticket=ST-xxx`
4. 跟随 ticket 完成 SSO，取得 `smartcourse` 域下的会话 cookie

Go 侧见 `go/cas.go` 与 `go/rsa512.go`（Go 1.24+ 拒绝 512 位密钥，填充为手工实现）。

### 已知问题

- **图形验证码是强校验的**（早期结论「不校验」有误）：`/cas/code` 返回一张**多帧动图**，
  填错会直接返回 `id="errormsghide">验证码错误`，与密码错误是两种不同的提示
- **验证码识别**：
  1. GIF 多帧解码后取**交集**去噪（静止的数字在多帧均为黑色 → `cnt > 1` 才计为墨迹）
  2. 按**列投影**切出 4 个数字块（比按写死的 x 偏移更稳健）
  3. 每块裁紧包围盒、居中补到 24×24（**不缩放**，Go 与 Python 两边结果一致）
  4. 与标注样本做 1-NN（汉明距离），**允许 ±1 像素平移**取最小距离，
     并用 top1/top2 距离差作为置信度

  实测（80 张标注样本 = 320 个数字，留一验证）：

  | 策略 | 单字 | 整图 |
  | --- | --- | --- |
  | 1-NN | 95.9% | 84.7% |
  | 3-NN 投票 | 94.4% | 79.3% |
  | **1-NN + ±1 平移容差** | **97.8%** | **91.5%** |

  配合「低置信度时更换图片、失败时重试」的策略，连续多次自动化登录均一次通过。
  实现见 `go/captcha.go` 与 `go/data/captcha-model.json`（`go:embed` 编译进二进制）。
  重建码本的方法见 `tools/build-model.py`（抓图 → 人工标注 → 生成模型）。
- **失败计数**：连续 5 次锁定 1 分钟，不封禁账号
- **扫码登录可行，但必须「先取得会话、再换取票据」**（见下一节）

### 账密登录（已验证，但需要验证码）

```
① GET  /cas/login              ← 不带 service！从页面抠 lt / execution
② GET  /cas/code               ← 获取验证码动图（多帧 GIF）
③ POST /cas/rsa                ← 获取公钥
④ POST /cas/login              ← 字段见下
      ua=<JSON> visitorId=<32hex> rsa="" ul pl code phoneCode lt execution _eventId=submit
      成功判据：302 → http://one.hust.edu.cn/
⑤ GET  /cas/login?service=<超星> → 302 带 ticket → 进入平台
```

`ul` / `pl` 用 RSA PKCS#1 v1.5 + base64；`ua` 是浏览器指纹 JSON；
`visitorId` 持久化复用即可，存于 `state/auth/visitor.json`。

如果账号开了两步验证，响应会是 200 且页面含 `id="phoneCode"`，
此时要再带企业微信验证码提交一次。程序检测到这一情形会停止，不会重复发送验证码。

### 扫码登录：两步流程（已验证）

CAS 的扫码**不发放 service ticket**，它只给一个 `pass.hust.edu.cn` 的 CAS 会话：

```
① 二维码内容：https://pass.hust.edu.cn/cas/qyQrLogin?uuid=<32位hex>&service=
                                                                  ↑ 必须留空
② 轮询：GET /cas/checkQRCodeScan?random=<float>&uuid=<uuid>
        headers: X-Requested-With: XMLHttpRequest, Referer: /cas/login
        每 3 秒一次，最多 60 次
        扫码成功后响应体：{"redirect_url":"http://one.hust.edu.cn/"}
        同时 Set-Cookie: CASTGC=…      ← 这才是真正的登录凭证
③ GET redirect_url（用同一个 cookie jar）
④ 换票：GET /cas/login?service=<超星 SSO 地址>   → 302 带 ?ticket=ST-…
⑤ 跟随 ticket 进入 smartcourse，取得业务 cookie
```

**三个必须注意的点**（均曾导致第一版失败）：

| 问题 | 后果 |
| --- | --- |
| `service` 不能填 | 填写后无法取得会话，`redirect_url` 变为 service 地址本身 |
| 轮询必须**保存 Set-Cookie** | `CASTGC` 就是轮询响应里下发的；只发送不接收，会话会丢失 |
| 换票要单独再请求一次 | 扫码取得的是 CAS 会话，并非某一个系统的 ticket |

超星的 SSO service 是：`http://smartcourse.hust.edu.cn/fyportal-smartcourse/sso/hust`
（注意是 **http**，不是 https）。见 `go/config.go` 的 `ssoService`。

- **cookie 完整性**：`document.cookie` 无法读取 HttpOnly 的 `jrose-mooc-ans`、`_d`、
  `1731enc` 等，缺少这些 cookie 时门户会 302 到 `/mh-smartcourse/logout`。
  手工导入时必须从**网络面板的请求头**里整行复制。

### cookie 分三个域名

平台把 cookie 分散在三个域下，跨域请求时需要各自携带：

| 域名 | 主要内容 |
| --- | --- |
| `hust.edu.cn` | 用户标识与登录态（`_uid`、`1731UID`、`fid`、`p_auth_token` 等） |
| `pass.hust.edu.cn` | 认证票据（`CASTGC`） |
| `smartcourse.hust.edu.cn` | 课程会话（`JSESSIONID`、`cdmhsession`、`jrose-mooc-ans` 等） |

播放上报签名里的 `userid` 取的是 `_uid`，位于 `hust.edu.cn` 域。
把全部 cookie 都归到 `smartcourse` 域会导致请求主域时不带用户标识，会话校验失败。

---

## 二、课程与章节

### 课程列表

```http
POST /mooc-smartcourse/mooc2-ans/visit/courselistdata?courseType=1
```

`courseType=0` 返回空。卡片以 `<div class="course clearfix">` 起始，每块含：

| 字段 | 形式 |
| --- | --- |
| 课程 ID | `id="c_<courseId>"` |
| 教学班 ID | `<input class="clazzId" value="…">` |
| 个人标识 | `<input class="curPersonId" value="…">` |
| 课程名 | `<div class="course-name">…</div>` |
| 教师 | `<div class="line2 color3">…</div>` |

**同一门课可以有多个教学班**：`courseId` 相同而 `clazzId` 不同。
实测存在同一门课同时开设线下班与线上录播班的情况，线下班的章节页为空，
录播班有课程内容。去重键必须用 `courseId + clazzId` 的组合，只按 `courseId`
去重会丢失后一个班级。

列表本身不提供班级名称，也不标注哪个是线下班，只能依据 `clazzId` 末几位区分。

### 学分、课时与学习进度

这三项不由 `courselistdata` 的 HTML 返回，而在「学习空间 → 我学的课」的页面中。

```http
GET /fyportal-smartcourse/wfw/courselist/course3
```

页面的 `.spaceBox` 元素带有当前学期参数 `sectionId` 与 `semesterNum`，并以二者请求课程列表：

```http
GET /fyportal-smartcourse/fyportal/wfw/courselist/getStudyCourse
    ?searchKcxzid=&moreplat=0&sectionId=…&semesterNum=…&coursesource=0
    &coursename=&searchkkstatus=0&belongSchoolId=0&labelid=0
```

每个课程条目是 `li.w_couritem`，属性 `cid`（courseId）、`classid`（clazzId）、
`personId`（cpi）、`kcenc`。学分与课时位于
`<dd class="myxueke_dd">学分：2.5</dd>`、`<dd class="myxueke_dd">课时： 40课时</dd>` 中，
学分可能为空。

```http
GET /fyportal-smartcourse/fyportal/wfw/courselist/getstudyprogress
    ?personId=…&classId=…&courseId=…&ckenc=…
→ {"status":true,"jobcount":8,"finishjobcount":8,"rwdscore":100}
```

`rwdscore` 即页面显示的「学习进度」百分比（0–100），前端直接用作进度条的宽度与文字。
`jobcount` / `finishjobcount` 与 `studentcourse` 页的「已完成任务点」一致。

> 卡片上同时有 `kcenc` 与 `ckenc` 两个属性，前端使用的是 `kcenc`（请求参数名为 `ckenc`）。

### 章节列表

```http
GET /mooc-smartcourse/mooc2-ans/mycourse/studentcourse?courseid=…&clazzid=…
```

章节以 `toOld('<courseid>','<knowledgeid>')` 的形式内联在 HTML 里，
统计该模式的出现次数即为章节数。

正常课程页约 34 KB 起步（样式与脚本占大部分），章节多时可达 300 KB 以上。
**没有线上内容的课程**返回一个约 16 KB 的**空页面**，可见文本只有一句：

```
已完成任务点: 0 /0  目录  状态  暂无章节内容
```

结构上仍有 `fanyaChapter` 外壳与表头，但缺 `chapter_item` 与 `catalog_name`，
章节区只有一个 `nodata` 占位。识别这句话即可确定「课程暂无线上任务点」，
无需再推测页面结构是否变化。

有内容的页面顶部有平台计算的「已完成任务点」：

```html
已完成任务点: <span style="color:#00B368">6</span>/8
<div class="catalog_ressbar_width" style="width:75%"></div>
```

它按任务点**个数**计算，视频、文档、章节测验各计为一个；进度条宽度即该比值。
章节测验在卡片附件里的 `isPassed` 不适用，不能用于判断测验是否已完成。

### 章节卡片

```http
GET /mooc-ans/knowledge/cards?clazzid=…&courseid=…&knowledgeid=…&num=<tab>
    &ut=s&cpi=…&v=2025-0424-1038-4&mooc2=1&isMicroCourse=false&editorPreview=0&crossId=
```

`num` 是 **tab 序号**，不是分页：`0` 学习材料 tab、`1` 练习题 tab。
只抓 0 会漏掉练习题。`0` 是学习材料 tab，附件中除视频、文档外也可能有 `workid` 测验。

响应是 JS，正文里有一段 `mArg = {...}`，前面还有一句 `mArg = "";`，
解析时要按 `mArg\s*=\s*\{` 定位。

并发请求时该接口偶发返回不含 `mArg` 的页面，需要重试。

---

## 三、播放上报签名

播放器模块 `/ananas/modules/video/index.js` 与 `/ananas/videojs-ext/videojs-ext.min.js`
都是 **obfuscator.io** 混淆（字符串数组 + 旋转 + 索引）。

### 还原方法

`tools/deobf-generic.mjs`：

1. 用**字符串感知**的括号匹配提取 `function _0x????(){var _0x????=[...]}` 数组函数
2. 从文件开头的 `var _0xAAAA=_0xBBBB;` 取得访问器，从其函数体解析下标偏移（`-0x123` 之类）
3. 直接 `new Function` 执行文件自带的旋转 IIFE（精确）——失败时回退到
   「按标识符密度打分」暴力尝试旋转
4. 把所有 `_0x????(0xNNN)` 引用替换成字面量

> `videojs-ext.min.js` 的旋转量是 **198**（脚本自动求出）。

### 上报流程

```http
GET /ananas/status/{objectid}?k={fid}&flag=normal&ro=0
```

响应（可能带 `var d=` 前缀，需宽松解析）：

```json
{ "status":"success", "duration":1896, "dtoken":"d58140ad...",
  "reportUrl":"https://smartcourse.hust.edu.cn/mooc-ans/multimedia/log/a/{cpi}",
  "rt":0.9, "filename":"...", "crc":"..." }
```

`status` 的取值来自播放器 `/ananas/modules/video/index.js` 的 `switch(status)`：

| 取值 | 含义 |
| --- | --- |
| `success` | 已就绪，可播放 |
| `converting` | 转码中 |
| `transfer` | 传输中 |
| `waiting` | 排队等待转码 |
| `failed` | 转码失败 |

objectId 不存在时返回 404 的 HTML 页面，而非 JSON。

```http
GET {reportUrl}/{dtoken}?clazzId=…&playingTime=…&duration=…&clipTime=…
    &objectId=…&otherInfo=…&jobid=…&userid=…&isdrag=0&view=pc&enc=…
    &rt=…&videoFaceCaptureEnc=…&dtype=Video&_t=…&attDuration=…&attDurationEnc=…
    &courseEngineInfo=false
```

`enc` 算法（固定盐）：

```js
enc = md5(
  `[${clazzId}][${userid}][${jobid}][${objectId}][${playingTime*1000}]` +
  `[d_yHJ!$pdA~5][${duration*1000}][${clipTime}]`
)
```

### 关键细节（均经实测）

| 细节 | 结论 |
| --- | --- |
| `userid` | 取 cookie 里的 `_uid`，**不是** URL 里的 `cpi`；用错会静默失败 |
| `playTime` 单位 | 毫秒；`attDuration` 是秒，混用会让部分视频从错误进度起报 |
| `otherInfo` | 内嵌 `&courseId=…`，**不能 URL 编码**，要原样拼接到查询串中 |
| `rt` | 必须与课程配置一致；取自 `otherInfo` 的 `rt_d`(→0.9) / `rt_1`(→1)。传错直接返回 `403 code=6` |
| `otherInfo` 里的 `-enc_xxx` | 是课程访问口令，原样透传 |
| `playTime` | 服务端会**被最后一次上报值覆盖**，并非取最大值 |
| `headOffset` | 才是历史最大进度 |
| 判过点 | 没有固定的百分比；以每次上报响应里的 `isPassed` 为准。`isdrag=4` 的结束上报可直接报 `duration`，见下文 |
| 上报节奏 | 普通 `isdrag=0` 逐点心跳必须按 tick 间隔 sleep（步长 `speed*tick`），连续快速推进会被判为非法跳转 |
| 限速 | `rt_1` 的课按普通逐点心跳上报时，1.5 倍速也无法通过；但 `isdrag=4` 的结束直跳实测可以通过，见下文 |

### 结束上报（2026-12-19 实测）

- 先发一次起点心跳（`isdrag=0` 或 `isdrag=4` 均可），随后立刻发 `isdrag=4` 且
  `playingTime=duration` 的上报，无需等 `tick`，服务端返回 `isPassed=true`。
  同一门 `rt_1` 课程的 17 个视频按此方式通过，刷新后卡片为 `isPassed=true`。
- 起点用 `isdrag=4` 再发 `isdrag=3`、最后 `isdrag=4` 的原始播放器序列同样有效；
  `isdrag=3` 不是必要条件。
- 终点用 `isdrag=0` 时（起点用 `isdrag=0` 或 `4` 后重试），仍返回 `isPassed=false`。
  直接到 `duration` 有效的是 `isdrag=4` 的结束事件，不是“报满 100%”本身。
- 没有前置上报、只发一次 `isdrag=4` 的终点：接口可能先返回 `isPassed=true`，
  但随后卡片仍是 `isPassed=false`、`playTime=0`。不要仅凭这次响应判定完成。
- 完成状态的回读不是强一致：`isPassed=true` 后立刻 `refresh`，个别视频可能仍为 false；
  连续刷新也可能在 true/false 之间摆动（实测出现 20→18）。应等待并多次刷新持续为 true 再确认。

### 文档/图片任务点

`insertdoc` 附件的完成接口（取自 `/ananas/ueditor/documentJob.js` 的 `finishJob()`）：

```http
GET /mooc-ans/job/document?jobid=&knowledgeid=&courseid=&clazzid=
    &jtoken=&checkMicroTopic=true&microTopicId=&courseEngineInfo=false
→ {"msg":"添加考核点成功","status":true}    // 再次调用返回「考核点已经完成」
```

`jtoken` 位于附件对象中。

---

## 四、章节测验

### 抓取题目

```http
GET /mooc-ans/api/work?api=1&workId=…&jobid=…&originJobId=…&needRedirect=true
    &skipHeader=true&knowledgeid=…&ktoken=…&cpi=…&ut=s&clazzId=…&enc=…
    &utenc=…&mooc2=1&courseid=…
```

这个接口的 **WAF 会检查 `Sec-Fetch-*` 头**，缺失时直接返回 403。补齐如下：

```
sec-fetch-dest: iframe
sec-fetch-mode: navigate
sec-fetch-site: same-origin
upgrade-insecure-requests: 1
```

页面标题能区分状态：`做作业` 可作答、`查看作业` 已提交、
`查看已批阅作业` 已出分、`500` 是平台自身异常。

### 交卷

1. 先 `GET /mooc-ans/work/validate?classId=&courseId=&knowledgeId=&cpi=`
   （时间校验，返回的 `enc` 实际为空）
2. `POST` 到 `/mooc-ans/work/addStudentWorkNewWeb?…&ua=pc&formType=post&saveStatus=1&pos=&version=1`
3. 表单字段：
   - 原有隐藏域原样带上（`enc`、`workTimesEnc`、`totalQuestionNum`…）
   - `answerwqbid` = 所有 qid 逗号拼接 + 末尾逗号
   - 单选 `answer<qid>` = `A`
   - 多选 `answer<qid>` = 字母连写 `ABD`（不是逗号）
   - 判断 `answer<qid>` = `true` / `false`
   - **填空（`answertype=2`）** `answer<qid>` = `[{"content":"每空内容","name":"1"},…]` 的 JSON

> 交卷地址不能直接 resolve 相对路径。页面给的 action 是 `addStudentWorkNewWeb?...`
> 这样的相对地址，按页面路径 `/mooc-ans/api/work` 解析会拼成
> `/mooc-ans/api/addStudentWorkNewWeb`，该地址返回 404，表现为交卷返回一个 HTML 页面。
> 正确端点是 `/mooc-ans/work/addStudentWorkNewWeb`，三种形态分别处理。

> 注意：`answertype<qid>` 必须**沿用页面里的隐藏域值**
> （填空=2 / 单选=0 / 多选=1 / 判断=3），不要用自行推断的题型覆盖。
> 覆盖成 4（简答）后，服务端仍返回 `success`，
> 但批阅页「我的答案」为空、得 0 分——**提交成功不等于已填入答案**。

### 判分状态

- 批阅页标题 `查看已批阅作业` + 有「本次成绩」= 已批阅
- 标题 `查看作业` = 尚未批阅；此时填空/简答一律显示 0 分，是**占位符**，并非实际的 0 分
- 含简答题的测验需等待人工批改，整份会一直处于待批阅状态

---

## 五、作业模块

与章节测验是两套不同的模块：作业挂在「全部任务」列表里，与章节无关。
实测存在章节为空、作业仍照常布置的课程，`refresh` 在这类课上会先报「暂无章节内容」，
无法进入作业模块。

### 作业列表

```http
GET /mooc-smartcourse/mooc-ans/mooc2/work/all-task
```

不需要任何参数，通过会话识别用户，返回该账号全部课程的作业（跨课程混合）。

```html
<li onclick="goTask(this);" data="完整URL">
  <p class="overHidden2 fl">标题</p>
  <span class="stuStatus statusbg">未提交</span>
  <span class="courseName">《课程名》</span>
  <div class="time notOver">剩余…分钟</div>
</li>
```

`data` 属性是完整地址，已含 `courseId`、`classId`、`cpi`、`workId`、`answerId`、`enc`，
直接请求即可，无需自行拼接参数。

状态取值：`未提交`、`待重做`、`已完成`。只有前两种仍可作答。

### 作业作答页

路径 `/mooc-ans/mooc2/work/task?...`，页面标题「作业作答」，约 95 KB。

题目结构与测验页完全不同：

```html
<div class="padBom50 questionLi fontLabel singleQuesId" typeName="论述题" id="question111" data="111">
  <h3 class="mark_name colorDeep fontLabel workTextWrap">1. <span class="colorShallow">(论述题, 20分)</span>
    <p>题干正文</p>
  </h3>
  <input type="hidden" id="answertype112" name="answertype112" value="6" />
</div>
```

题型编码在 `answertype` 隐藏域里（`6` 为论述题），也可能只体现在 `typeName` 属性上。

注意 `answertype` 的后缀数字与 `question` 的 id **可能不一致**（上例 111 对 112），
按 qid 精确匹配会遗漏，解析时不要用这条对应关系。

### 两套解析器不能通用

| | 测验页 | 作业页 |
| --- | --- | --- |
| 题目容器 | `div.quesDetail` | `div.questionLi` |
| 题目标识 | `id="question<qid>"` | `id="question<qid>"` + `typeName` 属性 |
| 题干 | 独立节点 | `h3.mark_name` 内 |
| 题型来源 | 隐藏域 | `typeName` 属性与隐藏域 |

用测验的解析器解析作业页只会得到一条错误结果（抓取到的是作业说明全文）。
作业页需要单独的解析器。

### 状态

本项目的 `hsc work` 未实现，以上内容只是接口记录，供后续参考。
提交接口亦未探明。该平台布置的作业多为手写拍照上传，自动化提交没有实际意义。

---

## 六、会话与限流

| 现象 | 原因 |
| --- | --- |
| 302 到 `/mh-smartcourse/logout` | cookie 残缺或会话过期（约 12 小时） |
| 302 到 `passport-smartcourse/login` 再跳 CAS | 登录态失效，重新执行 `hsc login` |
| 403 `【9011】…code=6` | `rt` 参数与课程不符 |
| 同一个 `dtoken` 连续跳报后被忽略 | 限流；更换新的 `dtoken`，间隔数秒后再上报即可 |
| 课程首页只有几百字节 | 它是 JS 外壳，校验会话须使用**章节列表页** |
| 章节页约 16 KB 且含「暂无章节内容」 | 课程暂无线上任务点，并非会话问题 |

会话失效不一定报错：播放过程中失效时，状态接口仍返回参数，
但每次上报都返回 200 并带 `isPassed=false`，表现为「多次上报仍未通过」。
判断会话是否有效，取决于最终 URL 是否落在 `/logout`、`passport`、
`pass.hust.edu.cn`、`/cas/login` 这几处。
