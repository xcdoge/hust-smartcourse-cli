package main

// maxRelogins 单次运行内允许的自动重登次数。
// 平台对短时间内反复登录会做风控，所以只续一次。
const maxRelogins = 1

// reloginState 统一 play、doc、quiz submit 的自动续登预算和失败状态。
// 失败后本次运行的后续条目必须停止，不能各自维护一套计数和布尔值。
type reloginState struct {
	used   int
	failed bool
}

func (s *reloginState) canTry() bool {
	return !s.failed && s.used < maxRelogins
}

// attempt 尝试自动续登。warn/okMsg 由调用场景给出；失败会锁住本次运行的预算。
func (s *reloginState) attempt(c *Client, warn, okMsg string) bool {
	if !s.canTry() {
		return false
	}
	logWarn("%s", warn)
	if err := autoRelogin(c); err != nil {
		logErr("自动重新登录未成功：%v", err)
		logDim("本次运行不再尝试自动登录，请手动执行 hsc login 后重新运行")
		s.used = maxRelogins
		s.failed = true
		return false
	}
	s.used++
	logOK("%s", okMsg)
	return true
}
