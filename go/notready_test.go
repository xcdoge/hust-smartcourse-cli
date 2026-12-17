package main

import (
	"errors"
	"strings"
	"testing"
)

func TestVideoNotReady(t *testing.T) {
	for _, s := range []string{"converting", "transfer", "waiting"} {
		if !videoNotReady(s) {
			t.Errorf("%q 应判定为尚未就绪", s)
		}
	}
	for _, s := range []string{"success", "failed", "", "CONVERTING"} {
		if videoNotReady(s) {
			t.Errorf("%q 不应判定为尚未就绪", s)
		}
	}
}

func TestNotReadyError(t *testing.T) {
	err := error(&notReadyError{Status: "converting"})
	var nre *notReadyError
	if !errors.As(err, &nre) || nre.Status != "converting" {
		t.Fatal("errors.As 应能取出 notReadyError")
	}
	if !strings.Contains(err.Error(), "转码") {
		t.Errorf("错误文案应说明转码：%q", err.Error())
	}
	if msg := (&notReadyError{Status: "waiting"}).Error(); !strings.Contains(msg, "等待转码") {
		t.Errorf("waiting 应有独立文案：%q", msg)
	}
	if shouldRelogin(err) {
		t.Error("转码中的错误不应触发重新登录")
	}
}
