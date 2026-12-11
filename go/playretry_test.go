package main

import (
	"errors"
	"testing"
)

func TestPlayErrRetryableFatal(t *testing.T) {
	// 这几类重试也不会变好
	fatal := []string{
		"会话已失效，先执行 hsc login",
		"会话无效（被重定向到 x），请重新执行 hsc login",
		"登录态缺少 _uid，请重新执行 hsc login",
		"未获取到 reportUrl（status 与 mArg.defaults 均为空），请重新执行 hsc play --objectid=<id>",
		"章节 123 中未找到 objectId=abc",
		"缺少课程快照，请先执行 hsc course",
		"任务点时长异常：0",
	}
	for _, msg := range fatal {
		if playErrRetryable(errors.New(msg)) {
			t.Errorf("不该重试：%s", msg)
		}
	}
}

func TestPlayErrRetryableTransient(t *testing.T) {
	// 网络抖动、限流、解析失败值得再试一次
	transient := []string{
		"dial tcp: connection reset by peer",
		"上报状态返回 \"\"",
		"解析上报状态失败：unexpected end of JSON",
		"多次上报仍未通过，请稍后重新执行 hsc play --objectid=<id>",
	}
	for _, msg := range transient {
		if !playErrRetryable(errors.New(msg)) {
			t.Errorf("应该重试：%s", msg)
		}
	}
}

func TestPlayErrRetryableNil(t *testing.T) {
	if playErrRetryable(nil) {
		t.Error("没有错误时不该触发重试")
	}
}
