package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"time"
)

const logSalt = "d_yHJ!$pdA~5"

// defaultReportURL 来自课程卡片 mArg.defaults.reportUrl（status 接口不一定给）
var defaultReportURL string

var reRT = regexp.MustCompile(`rt_([0-9.]+|d)`)

type videoStatus struct {
	Status    string  `json:"status"`
	Duration  float64 `json:"duration"`
	DToken    string  `json:"dtoken"`
	ReportURL string  `json:"reportUrl"`
	RT        float64 `json:"rt"`
}

// notReadyError 表示平台尚未处理完视频，稍后重试可能恢复。
// 取值来自播放器 /ananas/modules/video/index.js 的 switch(status)：
// converting 转码中、transfer 传输中、waiting 排队等待。
type notReadyError struct{ Status string }

func (e *notReadyError) Error() string {
	switch e.Status {
	case "converting":
		return "视频转码中（converting）"
	case "transfer":
		return "视频传输中（transfer）"
	case "waiting":
		return "视频等待转码（waiting）"
	}
	return "视频尚未就绪（" + e.Status + "）"
}

// videoNotReady 判断 status 是否属于「平台尚未处理完成」。
// 其余取值里只有 success 可以直接播放，failed 是永久失败。
func videoNotReady(status string) bool {
	switch status {
	case "converting", "transfer", "waiting":
		return true
	}
	return false
}

// videoMeta 取视频状态（dtoken / reportUrl / duration）
func videoMeta(c *Client, v VideoPoint) (*videoStatus, error) {
	u := fmt.Sprintf("%s/ananas/status/%s?k=1731&flag=normal&ro=0", smartOrigin, v.ObjectID)
	body, err := followChecked(c, u, nil)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(body))
	if i := strings.Index(text, "{"); i > 0 {
		text = text[i:]
	}
	var st videoStatus
	if err := json.Unmarshal([]byte(text), &st); err != nil {
		return nil, fmt.Errorf("解析上报状态失败：平台返回的内容不是有效的 JSON")
	}
	if st.Status != "success" {
		if videoNotReady(st.Status) {
			return nil, &notReadyError{Status: st.Status}
		}
		return nil, fmt.Errorf("上报状态返回 %q", st.Status)
	}
	return &st, nil
}

// maxPlaySpeed 既是默认倍速也是上限：服务端对 rt_d 的课不校验真实流逝时间，
// 实测 10 倍稳定，再高没验证过，就不放开。
const maxPlaySpeed = 10.0

// courseRT 从 otherInfo 里读限速标记：rt_d → 0.9，rt_1 → 1
// speedSummary 课程级摘要，如「全部支持倍速」「13 个限 1 倍速」
func speedSummary(limited, total int) string {
	switch {
	case total == 0:
		return "无任务点"
	case limited == 0:
		return "全部支持倍速"
	case limited == total:
		return "全部限 1 倍速"
	default:
		return fmt.Sprintf("%d 个限 1 倍速", limited)
	}
}

// speedLimited 判断这个任务点是否被限制为 1 倍速（otherInfo 里 rt_1）
func speedLimited(otherInfo string) bool {
	m := reRT.FindStringSubmatch(otherInfo)
	return len(m) >= 2 && m[1] == "1"
}

func courseRT(otherInfo string) float64 {
	m := reRT.FindStringSubmatch(otherInfo)
	if len(m) < 2 {
		return 0.9
	}
	if m[1] == "d" {
		return 0.9
	}
	return atofOr(m[1], 1)
}

// report 上报一次播放进度
var debugReport bool

func report(c *Client, t Target, v VideoPoint, st *videoStatus, playingTime, clipTime float64, rt float64, isdrag int) (bool, error) {
	playingMs := int64(math.Round(playingTime * 1000))
	durMs := int64(math.Round(st.Duration * 1000))
	uid := c.Jar.UID()
	if uid == "" {
		return false, fmt.Errorf("登录态缺少 _uid，请重新执行 hsc login")
	}
	sign := md5Hex(fmt.Sprintf("[%s][%s][%s][%s][%d][%s][%d][%s]",
		t.ClazzID, uid, v.JobID, v.ObjectID, playingMs, logSalt, durMs, fmtClip(clipTime)))

	q := strings.Join([]string{
		"clazzId=" + t.ClazzID,
		"playingTime=" + fmtFloat(playingTime),
		"duration=" + fmtFloat(st.Duration),
		"clipTime=" + fmtClip(clipTime),
		"objectId=" + v.ObjectID,
		"otherInfo=" + v.OtherInfo,
		"jobid=" + v.JobID,
		"userid=" + uid,
		"isdrag=" + fmt.Sprint(isdrag),
		"view=pc",
		"enc=" + sign,
		"rt=" + fmtFloat(rt),
		"videoFaceCaptureEnc=" + v.VideoFaceCaptureEnc,
		"dtype=Video",
		"_t=" + fmt.Sprint(time.Now().UnixMilli()),
		"attDuration=" + fmt.Sprint(v.AttDuration),
		"attDurationEnc=" + v.AttDurationEnc,
		"courseEngineInfo=false",
	}, "&")
	base := st.ReportURL
	if base == "" {
		base = defaultReportURL
	}
	if base == "" {
		return false, nonRetryablef("未获取到 reportUrl（status 与 mArg.defaults 均为空），请重新执行 hsc play --objectid=<id>")
	}
	u := base + "/" + st.DToken + "?" + q
	body, err := followChecked(c, u, map[string]string{
		"Referer":          smartOrigin + "/ananas/modules/video/index.html",
		"X-Requested-With": "XMLHttpRequest",
	})
	if err != nil {
		return false, err
	}
	var out struct {
		IsPassed bool `json:"isPassed"`
	}
	_ = json.Unmarshal(body, &out)
	if debugReport {
		logf("返回 %s", truncate(string(body), 200))
	}
	return out.IsPassed, nil
}

// tryFastPass 用“起点心跳 → 结束事件”直接上报到 duration。
// 2026-12-19 实测：终点必须用 isdrag=4；只有终点而没有前置心跳时，
// 响应里的 isPassed 不能作为完成依据，因此这里始终先报起点。
func tryFastPass(c *Client, t Target, v VideoPoint, st *videoStatus, dur, target, rt float64, debug bool) (bool, error) {
	start := playTimeSeconds(v)
	if start < 0 {
		start = 0
	}
	if start > dur {
		start = dur
	}
	logf("快速上报：起点 %.0fs → 终点 %.0fs", start, dur)
	for _, pos := range []float64{start, dur} {
		passed, err := report(c, t, v, st, pos, dur, rt, 4)
		if err != nil {
			return false, err
		}
		if debug {
			logf("快速上报 %.0fs/%.0fs -> isPassed=%v", pos, dur, passed)
		}
		if passed {
			pct := pos / target * 100
			if pct > 100 {
				pct = 100
			}
			logOK("已通过 %.1f%% %.0fs/%.0fs", pct, pos, dur)
			return true, nil
		}
	}
	return false, nil
}

func fmtFloat(f float64) string {
	// 去掉多余小数：1000 → "1000"，1000.5 → "1000.5"
	if math.Abs(f-math.Round(f)) < 1e-9 {
		return fmt.Sprintf("%.0f", f)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", f), "0"), ".")
}

func fmtClip(dur float64) string {
	return "0_" + fmtFloat(dur)
}

// playTimeSeconds 把卡片里的 playTime 归一成秒。
//
// 注意：mArg 里 playTime 是毫秒（349000 表示 349 秒），attDuration 是秒。
// 直接当秒用会从 349000 开始上报，等于一步跳到结尾，服务端会判无效。
func playTimeSeconds(v VideoPoint) float64 {
	p := v.PlayTime
	if p <= 0 {
		return 0
	}
	if v.AttDuration > 0 && p > float64(v.AttDuration)*3 {
		return p / 1000
	}
	if p > 100000 { // 超过 27 小时的"秒"显然不对，按毫秒处理
		return p / 1000
	}
	return p
}

// playOne 把一个视频刷到通过
func playOne(c *Client, t Target, v VideoPoint, speed float64, tickSec float64, dry bool, debug bool, fast bool) error {
	// dry 只是预演，不需刷新参数或查询状态，否则每个视频会发出两次无效请求
	if dry {
		logf("(dry-run，不实际上报)")
		return nil
	}
	// 先获取一次最新参数：otherInfo/attDurationEnc/playTime 都可能已经变化
	// HSC_SKIP_REFRESH=1 可跳过（仅用于调试/测试）
	skipRefresh := os.Getenv("HSC_SKIP_REFRESH") != ""
	if !skipRefresh {
		if fresh, err := refreshedVideo(c, t, v); err == nil {
			if fresh.PlayTime != v.PlayTime || fresh.OtherInfo != v.OtherInfo {
				logf("参数已更新 playTime %.0f -> %.0f", v.PlayTime, fresh.PlayTime)
			}
			v = fresh
			if v.IsPassed {
				logf("服务端标记已通过，跳过")
				return nil
			}
		}
	}
	st, err := videoMeta(c, v)
	if err != nil {
		return err
	}
	rt := courseRT(v.OtherInfo)
	dur := st.Duration
	if dur <= 0 {
		return nonRetryablef("任务点时长异常：%v", dur)
	}
	target := dur - 2
	if rt < 1 {
		// 不限速：按倍速推进
		target = dur - 2
	}
	tag := green("支持倍速")
	if speedLimited(v.OtherInfo) {
		tag = yellow("限 1 倍速")
	}
	logf("%s  %s  rt=%.2f  %s", bold(truncate(v.Title, 40)), dim(fmt.Sprintf("%.0fs", dur)), rt, tag)

	if fast {
		passed, err := tryFastPass(c, t, v, st, dur, target, rt, debug)
		if err != nil {
			return err
		}
		if passed {
			return nil
		}
		logWarn("快速上报未通过，回退逐点上报")
	}

	// 限速课程无法使用倍速，直接按 1 倍速播放，避免用户无效等待
	if speedLimited(v.OtherInfo) && speed > 1 {
		logWarn("该任务点限 1 倍速，忽略 --speed=%g", speed)
		speed = 1
	}
	if debug {
		logf("%s", describeReport(c, t, v, v.PlayTime, rt))
	}
	// 每次上报推进 speed*tick 秒，两次上报之间等 tick 秒——这样倍速才和真实节奏成比例。
	// 循环里不 sleep 的话，服务端会看到「1 秒内前进几百秒」，直接判刷量。
	if tickSec <= 0 {
		tickSec = 10
	}
	step := speed * tickSec
	if step <= 0 {
		step = tickSec
	}
	played := playTimeSeconds(v)
	if played < 0 {
		played = 0
	}
	// 服务端记录的进度不能超过时长；超了就从头开始（否则会被当成非法跳转）
	if played >= target {
		played = math.Max(target-step, 0)
	}
	lastMark := int(playTimeSeconds(v) / target * 10)
	progressView.update("%s %.0fs/%.0fs", progressBar(played, target, 24), played, dur)
	// 不设固定次数上限：tick 很小时 400 次可能连目标时长都走不完。
	// step>0 且 played 单调增长到 target 就会 break。
	for {
		played = math.Min(played+step, target)
		passed, err := report(c, t, v, st, played, dur, rt, 0)
		if err != nil {
			return err
		}
		if debug {
			logf("上报 %.0f/%.0f -> isPassed=%v", played, dur, passed)
		}
		if mark := int(played / target * 10); mark > lastMark {
			lastMark = mark
			progressView.update("%s %.0fs/%.0fs", progressBar(played, target, 24), played, dur)
		}
		if passed {
			logOK("已通过 %.1f%% %.0fs/%.0fs", played/target*100, played, dur)
			return nil
		}
		if played >= target {
			break
		}
		sleepSec(tickSec)
	}
	logWarn("已到判过点（时长前 2 秒），平台尚未判定通过，正在补报确认…")
	// 阶梯补报：95% → 98%，每次换新 dtoken
	for i, pct := range []float64{0.95, 0.96, 0.97, 0.98} {
		if st2, err := videoMeta(c, v); err == nil {
			st = st2
		}
		if passed, err := report(c, t, v, st, dur*pct, dur, rt, 0); err == nil && passed {
			logOK("补报通过 %.0f%%", pct*100)
			return nil
		}
		if i < 3 {
			sleepSec(math.Max(tickSec/2, 1))
		}
	}
	// 换 token 再报几次
	for i := 0; i < 4; i++ {
		st2, err := videoMeta(c, v)
		if err != nil {
			if i < 3 {
				sleepSec(2)
			}
			continue
		}
		if passed, err := report(c, t, v, st2, dur*0.97, dur, rt, 0); err == nil && passed {
			logOK("更换 token 后通过")
			return nil
		}
		if i < 3 {
			sleepSec(3)
		}
	}
	return errVideoNotPassed
}

// cmdPlay 批量播放
type playOpts struct {
	All      bool
	Speed    float64
	SpeedSet bool // 用户是否显式传了 --speed，用于区分「默认最高倍速」与「自己指定」
	Tick     float64
	Wait     float64 // 转码中视频的首次等待秒数，逐轮翻倍
	Limit    int
	ObjectID string
	Dry      bool
	Debug    bool
	Fast     bool
	ID       int
}

func cmdPlay(args []string) error {
	// Speed 为 0 表示未指定：支持倍速的任务点按默认最高倍速推进
	// --all 对 play 是默认行为，不单列分支
	opts := playOpts{All: true, Tick: 10}
	opts.Dry = hasFlag(args, "--dry")
	opts.Debug = hasFlag(args, "--debug")
	opts.Fast = hasFlag(args, "--fast")
	debugReport = opts.Debug
	opts.ID = intFlag(args, "--id", 0)
	opts.Speed = floatFlag(args, "--speed", 0)
	opts.SpeedSet = hasPrefixFlag(args, "--speed=")
	opts.Tick = floatFlag(args, "--tick", 10)
	opts.Wait = floatFlag(args, "--wait", 60)
	if opts.Wait < 0 {
		opts.Wait = 0
	}
	opts.Limit = intFlag(args, "--limit", 0)
	opts.ObjectID = strFlag(args, "--objectid", "")

	// 未指定就用默认最高倍速；超过上限按上限处理
	if opts.Speed <= 0 {
		opts.Speed = maxPlaySpeed
	}
	if opts.Speed > maxPlaySpeed {
		logWarn("倍速 %g 超过上限，按 %g 处理", opts.Speed, maxPlaySpeed)
		opts.Speed = maxPlaySpeed
	}

	var snap CourseSnapshot
	if err := readJSON(statePath("course.json"), &snap); err != nil {
		return nonRetryablef("缺少课程快照，请先执行 hsc refresh")
	}
	// 快照可能属于另一门课程（切课后未重新抓取），以此播放会持续失败
	if cur, ok := loadTargetIfExists(); ok && snapshotCourseMismatch(snap.Target.CourseID, cur) {
		return fmt.Errorf("课程快照属于另一门课（courseId %s），请先执行 hsc refresh", snap.Target.CourseID)
	}
	c, err := sessionClient()
	if err != nil {
		return err
	}
	if opts.ID > 0 {
		if _, err := switchCourse(c, opts.ID); err != nil {
			return err
		}
	}
	defaultReportURL = snap.ReportURL

	var todo []VideoPoint
	for _, v := range snap.Videos {
		if opts.ObjectID != "" && v.ObjectID != opts.ObjectID {
			continue
		}
		if v.IsPassed {
			continue
		}
		todo = append(todo, v)
	}
	if opts.Limit > 0 && len(todo) > opts.Limit {
		todo = todo[:opts.Limit]
	}
	totalMin := 0
	for _, v := range todo {
		totalMin += v.AttDuration
	}
	limitedTodo := 0
	for _, v := range todo {
		if speedLimited(v.OtherInfo) {
			limitedTodo++
		}
	}
	logf("待处理 %d 个，合计 %.2f 小时", len(todo), float64(totalMin)/3600)
	if opts.Fast {
		logOK("模式：快速（起点心跳 + 结束事件）")
	} else {
		switch {
		case limitedTodo == 0:
			// 未指定 --speed 时说「按 N 倍推进」，不暗示用户传过参数
			logOK("倍速：按 %g 倍推进", opts.Speed)
		case limitedTodo == len(todo):
			// 全部限速时不要提默认倍速，那组数字对这门课没有意义
			if opts.SpeedSet {
				logWarn("倍速：该课程限 1 倍速，--speed=%g 不生效", opts.Speed)
			} else {
				logWarn("倍速：该课程限 1 倍速")
			}
		default:
			logWarn("倍速：%d 个限 1 倍速，%d 个按 %g 倍推进", limitedTodo, len(todo)-limitedTodo, opts.Speed)
		}
	}
	// 混合场景已在上一行说明各有多少个，不再补充 --speed 的适用范围

	ok, fail, retried := 0, 0, 0
	var relogin reloginState
	var fails []string
	var deferred []VideoPoint

	deferNotReady := func(v VideoPoint, nre *notReadyError) {
		// 平台仍在转码，暂排到队尾，待其余视频处理完成后再重试
		logWarn("%v，待其余视频处理完成后重试", nre)
		deferred = append(deferred, v)
	}

	handle := func(v VideoPoint) {
		err := playOne(c, snap.Target, v, opts.Speed, opts.Tick, opts.Dry, opts.Debug, opts.Fast)
		if err != nil && !opts.Dry {
			var nre *notReadyError
			if errors.As(err, &nre) {
				deferNotReady(v, nre)
				return
			}
			switch {
			case shouldRelogin(err) && relogin.canTry():
				// 会话中途失效时，上报会被静默拒绝，表现为本视频始终不通过。
				// 用本地凭据重新登录一次后重试，避免整晚运行全部失败。
				warn := fmt.Sprintf("处理未通过（%s），尝试自动重新登录后重试", truncate(err.Error(), 60))
				if relogin.attempt(c, warn, "已重新登录，继续处理") {
					err = playOne(c, snap.Target, v, opts.Speed, opts.Tick, opts.Dry, opts.Debug, opts.Fast)
				}
			case playErrRetryable(err):
				// 可能是瞬时抖动或 dtoken 失效，等待两秒后重试一次再决定是否记为失败
				logWarn("失败：%v；两秒后重试一次", err)
				sleepSec(2)
				retried++
				err = playOne(c, snap.Target, v, opts.Speed, opts.Tick, opts.Dry, opts.Debug, opts.Fast)
			}
			// 重试或续登之后才遇到转码状态，同样排到队尾
			if errors.As(err, &nre) {
				deferNotReady(v, nre)
				return
			}
		}
		if err != nil {
			logErr("失败：%v", err)
			fails = append(fails, fmt.Sprintf("%s  %s  %v", v.ObjectID, truncate(v.Title, 24), err))
			fail++
			return
		}
		ok++
	}

	for i, v := range todo {
		logf("[%d/%d] %s", i+1, len(todo), truncate(v.Title, 28))
		handle(v)
		if relogin.failed {
			break
		}
	}

	// 转码中的视频排到队尾：待其余视频全部处理完成后再重试。
	// 平台转码通常需要数分钟，间隔从 opts.Wait 起逐轮翻倍，共 notReadyRounds 轮。
	wait := opts.Wait
	for round := 1; round <= notReadyRounds && len(deferred) > 0 && wait > 0 && !relogin.failed; round++ {
		logf("%d 个视频尚未就绪，等待 %.0f 秒后重试（%d/%d）", len(deferred), wait, round, notReadyRounds)
		sleepSec(wait)
		batch := deferred
		deferred = nil
		for i, v := range batch {
			logf("[重试 %d/%d] %s", i+1, len(batch), truncate(v.Title, 28))
			handle(v)
			if relogin.failed {
				break
			}
		}
		if relogin.failed {
			break
		}
		wait *= 2
	}
	if !relogin.failed {
		for _, v := range deferred {
			msg := "视频转码中，等待后仍未就绪，稍后重新执行 hsc play"
			logErr("失败：%s", msg)
			fails = append(fails, fmt.Sprintf("%s  %s  %s", v.ObjectID, truncate(v.Title, 24), msg))
			fail++
		}
	}
	switch {
	case opts.Dry:
		// 预演不计成功，也不该说重试
		logf("预演完成：%d 个视频，未实际播放", ok+fail)
	case relogin.failed:
		logf("完成：成功 %d，失败 %d（重试 %d 次，自动登录失败，请手动执行 hsc login）", ok, fail, retried)
	case retried > 0 || relogin.used > 0:
		logf("完成：成功 %d，失败 %d（重试 %d 次，重新登录 %d 次）", ok, fail, retried, relogin.used)
	default:
		logf("完成：成功 %d，失败 %d", ok, fail)
	}
	if len(fails) > 0 {
		logFailList("失败明细", fails, 10)
		logDim("可按 objectId 单独复查：hsc play --objectid=<id> --debug")
	}
	return nil
}

// shouldRelogin 判断这次失败是否值得用重新登录来排除。
// 实测会话失效时状态接口仍会返回视频参数，但每次上报都被静默拒绝，
// 最终表现为「多次上报仍未通过」，所以这条也要算进来。
func shouldRelogin(err error) bool {
	if err == nil {
		return false
	}
	return isSessionLost(err) || errors.Is(err, errVideoNotPassed)
}

// notReadyRounds 等待转码的视频最多重试的轮数；每轮等待秒数翻倍。
const notReadyRounds = 3

// errVideoNotPassed 表示视频上报到了目标进度仍判定未通过；它可能由会话失效引起，
// 所以 shouldRelogin 按类型识别它，而不是匹配错误文本。
var errVideoNotPassed = errors.New("多次上报仍未通过，请稍后重新执行 hsc play --objectid=<id>")

// nonRetryablePlayError 标记重试也不会好转的错误（如无效时长、缺少参数）。
type nonRetryablePlayError struct{ err error }

func (e *nonRetryablePlayError) Error() string { return e.err.Error() }
func (e *nonRetryablePlayError) Unwrap() error { return e.err }

func nonRetryablef(format string, args ...any) error {
	return &nonRetryablePlayError{err: fmt.Errorf(format, args...)}
}

// playErrRetryable 判断播放错误是否值得自动重试。
// 会话失效、登录态缺失、任务点不存在这类问题重试也不会变好，直接记为失败。
func playErrRetryable(err error) bool {
	if err == nil {
		return false
	}
	if isSessionLost(err) {
		return false
	}
	var nr *nonRetryablePlayError
	if errors.As(err, &nr) {
		return false
	}
	return true
}
