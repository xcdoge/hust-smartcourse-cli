package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestFailLinesEmpty(t *testing.T) {
	if got := failLines(nil, 10); len(got) != 0 {
		t.Errorf("空列表应返回 nil，实际 %d 条", len(got))
	}
	if got := failLines([]string{}, 10); len(got) != 0 {
		t.Errorf("空切片应返回 nil，实际 %d 条", len(got))
	}
}

func TestFailLinesUnderLimit(t *testing.T) {
	items := []string{"a", "b", "c"}
	got := failLines(items, 10)
	if len(got) != 3 {
		t.Fatalf("返回 %d 条，期望 3 条", len(got))
	}
	for i, want := range items {
		if got[i] != want {
			t.Errorf("第 %d 条 = %q，期望 %q", i, got[i], want)
		}
	}
}

func TestFailLinesExactLimit(t *testing.T) {
	items := make([]string, 10)
	for i := range items {
		items[i] = fmt.Sprintf("item-%d", i)
	}
	got := failLines(items, 10)
	if len(got) != 10 {
		t.Fatalf("等于上限时不该折叠，返回 %d 条", len(got))
	}
}

func TestFailLinesOverLimit(t *testing.T) {
	items := make([]string, 15)
	for i := range items {
		items[i] = fmt.Sprintf("item-%d", i)
	}
	got := failLines(items, 10)
	if len(got) != 11 {
		t.Fatalf("15 条按上限 10 应返回 11 行（10 条 + 折叠行），实际 %d 行", len(got))
	}
	if got[0] != "item-0" {
		t.Errorf("首行应为 item-0，实际 %q", got[0])
	}
	last := got[len(got)-1]
	if !strings.Contains(last, "其余 5 个") {
		t.Errorf("折叠行应说明数量，实际 %q", last)
	}
}

func TestFailLinesSingleItem(t *testing.T) {
	got := failLines([]string{"only"}, 10)
	if len(got) != 1 || got[0] != "only" {
		t.Errorf("单条不该折叠，实际 %v", got)
	}
}

func TestFailLinesZeroMax(t *testing.T) {
	// max=0 时全部折叠，但不能死循环或越界
	got := failLines([]string{"a", "b", "c"}, 0)
	if len(got) != 1 {
		t.Fatalf("max=0 应只返回折叠行，实际 %d 行", len(got))
	}
	if !strings.Contains(got[0], "其余 3 个") {
		t.Errorf("折叠行应说明数量，实际 %q", got[0])
	}
}
