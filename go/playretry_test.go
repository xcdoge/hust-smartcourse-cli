package main

import (
	"errors"
	"testing"
)

func TestPlayErrRetryableFatal(t *testing.T) {
	// 这几类重试也不会变好
	fatal := []error{
		errSessionExpired,
		errors.New("登录态缺少 _uid，请重新执行 hsc login"),
		nonRetryablef("未获取到 reportUrl（status 与 mArg.defaults 均为空），请重新执行 hsc play --objectid=<id>"),
		nonRetryablef("章节 123 中未找到 objectId=abc"),
		nonRetryablef("缺少课程快照，请先执行 hsc refresh"),
		nonRetryablef("任务点时长异常：0"),
	}
	for _, err := range fatal {
		if playErrRetryable(err) {
			t.Errorf("不该重试：%v", err)
		}
	}
}

func TestPlayErrRetryableTransient(t *testing.T) {
	// 网络抖动、限流、解析失败值得再试一次
	transient := []error{
		errors.New("dial tcp: connection reset by peer"),
		errors.New("上报状态返回 \"\""),
		errors.New("解析上报状态失败：unexpected end of JSON"),
		errVideoNotPassed,
	}
	for _, err := range transient {
		if !playErrRetryable(err) {
			t.Errorf("应该重试：%v", err)
		}
	}
}

func TestPlayErrRetryableNil(t *testing.T) {
	if playErrRetryable(nil) {
		t.Error("没有错误时不该触发重试")
	}
}

func TestIsSessionLost(t *testing.T) {
	if !isSessionLost(errSessionExpired) {
		t.Error("errSessionExpired 必须能按类型识别为会话失效")
	}
	lost := []string{
		"会话已失效，先执行 hsc login",
		"未登录，请先执行 hsc login",
		"登录态损坏，请重新执行 hsc login",
	}
	for _, msg := range lost {
		if !isSessionLost(errors.New(msg)) {
			t.Errorf("应判定为会话失效：%s", msg)
		}
	}
	notLost := []string{
		"dial tcp: connection reset by peer",
		"多次上报仍未通过，请稍后重新执行 hsc play --objectid=<id>",
		"任务点时长异常：0",
	}
	for _, msg := range notLost {
		if isSessionLost(errors.New(msg)) {
			t.Errorf("不该判定为会话失效：%s", msg)
		}
	}
	if isSessionLost(nil) {
		t.Error("没有错误时不该判定为会话失效")
	}
}

func TestShouldRelogin(t *testing.T) {
	yes := []error{
		errSessionExpired,
		errors.New("未登录，请先执行 hsc login"),
		errVideoNotPassed,
	}
	for _, err := range yes {
		if !shouldRelogin(err) {
			t.Errorf("应触发重新登录：%v", err)
		}
	}
	no := []string{
		"dial tcp: connection reset by peer",
		"任务点时长异常：0",
		"未获取到 reportUrl（status 与 mArg.defaults 均为空）",
	}
	for _, msg := range no {
		if shouldRelogin(errors.New(msg)) {
			t.Errorf("不该触发重新登录：%s", msg)
		}
	}
	if shouldRelogin(nil) {
		t.Error("没有错误时不该触发重新登录")
	}
}
