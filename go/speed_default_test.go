package main

import "testing"

func TestSpeedDefaultWhenUnset(t *testing.T) {
	// 未指定 --speed 时用默认最高倍速
	if defaultPlaySpeed <= 1 {
		t.Fatalf("默认倍速应大于 1，得到 %g", defaultPlaySpeed)
	}
	if maxPlaySpeed < defaultPlaySpeed {
		t.Fatalf("上限 %g 不应低于默认值 %g", maxPlaySpeed, defaultPlaySpeed)
	}
}
