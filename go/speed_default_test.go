package main

import "testing"

func TestSpeedDefaultWhenUnset(t *testing.T) {
	// 未指定 --speed 时用默认最高倍速
	if maxPlaySpeed <= 1 {
		t.Fatalf("默认/上限倍速应大于 1，得到 %g", maxPlaySpeed)
	}
	if maxPlaySpeed > 20 {
		t.Fatalf("倍速上限 %g 偏高，实测只验证过 10 倍", maxPlaySpeed)
	}
}
