# hsc —— Go 版单文件 CLI

`hust-smartcourse-cli` 的 Go 实现。编译结果为约 8 MB 的单文件可执行程序，不依赖 Node，
下载后即可运行。**命令与用法以仓库根目录的 [README.md](../README.md) 为准**，本文只记录 Go 侧的内容。

## 编译

需要 Go 1.27 以上，版本要求见 `go.mod`：

```bash
cd go
go build -trimpath -ldflags="-s -w" -o hsc.exe .
```

产物实测 8618496 字节，约 8.2 MB，含 Go 运行时。

```bash
go vet ./...
go test ./...     # 覆盖倍速默认值、进度条、doc 状态判定、LLM 提示等用例
```

若 `GOPATH` 或 `GOCACHE` 所在位置不可写，指向可写目录后再编译：

```bash
export GOPATH=/some/writable/path
export GOCACHE=$GOPATH/cache
export GOTMPDIR=$GOPATH/tmp
```

## 与 Node 版的关系

- `state/` 目录结构完全一致，两个实现可以混用
- `state/auth/cred.enc.json` 互相兼容，同样为 scrypt 派生密钥加 AES-256-GCM，换实现无需重新登录
- `data/captcha-model.json` 与仓库根目录那份是同一份，Go 通过 `//go:embed` 打进二进制

## Go 特有的实现要点

1. **512 位 RSA 被拒**。Go 1.24 起对小于 1024 位的密钥直接报错，而 HUST CAS 下发的正是 512 位。
   见 `rsa512.go`，手写 PKCS#1 v1.5 填充（`EM = 0x00 || 0x02 || PS || 0x00 || M`）后做模幂。
2. **`mArg` 前面先有一句空赋值**。页面里先写 `mArg = "";`，之后才在 `try` 中赋真值，
   必须按 `mArg\s*=\s*\{` 定位，不能只找第一个 `mArg` 再找下一个 `{`。
3. **`http.Client` 必须挂 Jar**。否则 `CASTGC` 这类 Set-Cookie 不会落入 cookie 罐，换票始终拿不到会话。
4. **`userid` 取 cookie 中的 `_uid`**，不是链接里的 `cpi`。签名中同样使用它，用错会被服务端静默忽略。
5. **`reportUrl` 优先取 `mArg.defaults.reportUrl`**。`/ananas/status` 不保证返回该字段，
   两处都为空时 `play` 会给出带 `--objectid` 的提示，而不是静默失败。

## 终端颜色

Windows 下通过 `GetConsoleMode` 判断是否为真实终端，因此 Windows Terminal 与 ConPTY 环境同样能上色。
`SetConsoleMode` 开启虚拟终端失败时不输出转义序列，避免旧版 conhost 显示乱码。
输出到管道或文件时自动退化为纯文本，日志文件始终去色。颜色没有开关键，
不提供 `NO_COLOR` 一类的环境变量配置。
