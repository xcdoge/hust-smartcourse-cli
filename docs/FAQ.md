# 常见问题

分两部分：报错对照按程序输出的原文排列，`X`、`N` 表示占位符，实际输出里是具体数值；
使用疑问按问题归类。

Node 版把 `hsc <命令>` 换成对应的 `node src/<脚本>.mjs`，报错文案一致。

## 报错对照

### 登录与会话

| 报错 | 原因 | 处理 |
| --- | --- | --- |
| `未登录，请先执行 hsc login` | `state/auth/cookies.json` 不存在或为空 | 执行 `hsc login` |
| `会话已失效，先执行 hsc login` | cookie 过期，请求被导向登录页 | 重新登录，进度不会丢失 |
| `登录态损坏，请重新执行 hsc login` | cookie 文件损坏 | 删除 `state/auth/cookies.json` 后重新登录 |
| `扫码等待超过 3 分钟，请重新执行 hsc login` | 二维码超时 | 重新执行并扫码 |
| `设备指纹变化，需要动态验证码（已发送）` | 换了设备或网络，平台要求二次验证 | 加 `--phone-code` 提交手机收到的验证码 |
| `验证码多次未通过，可手动指定` | 自动识别连续失败 | 打开 `state/auth/login-captcha.gif` 后加 `--manual --code=XXXX` |
| `已写入，但会话校验未通过` | 导入的 cookie 不完整或已过期 | 在浏览器里重新登录后导出，尽量同时包含 `hust.edu.cn` 与 `smartcourse.hust.edu.cn` |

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
| `缺少 state/quizzes.json，先执行 hsc quiz dump` | 还没有抓取题目 | 执行 `hsc quiz dump` |
| `缺少 state/quiz/answers.json` | 没有答案 | 执行 `hsc quiz solve`，或手工填写 |
| `接口返回 HTTP 401` | `api_key` 无效或未填写 | 检查 `state/config.toml` 的 `[llm]` 段 |
| `接口返回非 JSON` | `base_url` 填错，返回了网页 | DeepSeek 用 `https://api.deepseek.com`，不要带多余路径 |
| `模型返回空内容` | 模型名不对，或 `max_tokens` 太小 | 用 `deepseek-flash`，`max_tokens` 不少于 4096 |

### 参数

| 报错 | 原因 | 处理 |
| --- | --- | --- |
| `未知选项 "--xxx"` | 选项拼错，或用了已移除的短选项 | 执行 `hsc <命令> --help` 查看可用选项 |
| `未知命令 "xxx"` | 命令名拼错 | 执行 `hsc help` 查看全部命令 |

## 使用疑问

### 会话多久过期

约 12 小时。重新登录即可，进度不会丢失，已完成的任务点会自动跳过。

### 为什么漏掉练习题

章节有两个 tab，练习题位于 `num=1` 那一页。执行 `hsc scan` 补齐。

### 测验答案从哪里来

程序不提供答案。`dump` 只负责抓取题目，`submit` 读取 `state/quiz/answers.json`，
该文件由手工填写，或由 `solve` 调用接口生成。

### 为什么不使用 Playwright

驱动真实浏览器需要子进程与命名管道，在受限环境和持续集成环境中会因 `spawn EPERM` 失败。
纯 HTTP 实现更稳定，也能长期运行在服务器上。

### 换机器后为什么凭据无法解密

凭据密钥由主机名与当前用户名经 scrypt 派生，不保存在磁盘上，换机器后无法解密，
需要重新执行 `hsc cred save`。会话 cookie 同样不通用，重新登录即可。

### 程序会改动系统网络设置吗

不会。程序的全部网络行为就是从进程内发往后端接口的 HTTP 请求，不调用系统命令，
不修改 hosts、DNS 与系统代理，不监听端口，不安装服务，也不写注册表。
下载与运行都不会影响无线连接。若同一网络下只有单台设备异常，
应先排查网卡驱动与校园网认证客户端。

唯一涉及系统的是安装 `hsc-codesign.cer`，它只用于消除 SmartScreen 的「未知发布者」提示，
属于可选项。不安装也能正常使用，装过之后可以删除：

```powershell
Get-ChildItem Cert:\CurrentUser\Root | Where-Object { $_.Subject -like '*xcdoge*' } | Remove-Item
```

### 为什么倍速上限是 10 倍

10 倍是实测跑通的上限，更高的倍速未经验证，可能触发平台的进度校验。
默认就按 10 倍推进，`--speed` 只能下调。
