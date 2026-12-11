package main

import (
	"sync"
	"testing"
)

func TestProgressStep(t *testing.T) {
	cases := []struct{ total, want int }{
		{0, 1}, {1, 1}, {5, 1}, {9, 1}, {10, 1},
		{100, 10}, {155, 15}, {154, 15}, {1543, 154},
	}
	for _, c := range cases {
		if got := progressStep(c.total); got != c.want {
			t.Errorf("progressStep(%d) = %d，期望 %d", c.total, got, c.want)
		}
	}
}

func TestProgressHit(t *testing.T) {
	// 155 章、步长 15：只有 15 的倍数与终点要汇报
	total := 155
	hits := 0
	last := 0
	for done := 1; done <= total; done++ {
		if progressHit(done, total) {
			hits++
			last = done
			if done != total && done%15 != 0 {
				t.Errorf("done=%d 不该汇报", done)
			}
		}
	}
	if last != total {
		t.Errorf("最后一次汇报应落在 %d，实际 %d", total, last)
	}
	if hits < 10 {
		t.Errorf("汇报次数 %d 偏少，155 章应至少 10 次", hits)
	}
}

func TestProgressHitSmallTotal(t *testing.T) {
	// 章节很少时逐个汇报，不能一条都不打
	for _, total := range []int{1, 2, 3} {
		if !progressHit(total, total) {
			t.Errorf("total=%d 时终点必须汇报", total)
		}
	}
}

func TestParallelEachProgressCounts(t *testing.T) {
	const n = 200
	var seen []int
	var mu sync.Mutex
	ran := make([]bool, n)
	parallelEachProgress(n, 8, func(i int) {
		ran[i] = true
	}, func(done, total int) {
		if total != n {
			t.Errorf("total = %d，期望 %d", total, n)
		}
		mu.Lock()
		seen = append(seen, done)
		mu.Unlock()
	})
	if len(seen) != n {
		t.Fatalf("回调 %d 次，期望 %d 次", len(seen), n)
	}
	// done 必须覆盖 1..n 且不重复
	hit := make(map[int]bool, n)
	for _, d := range seen {
		if d < 1 || d > n {
			t.Fatalf("done 越界：%d", d)
		}
		if hit[d] {
			t.Fatalf("done 重复：%d", d)
		}
		hit[d] = true
	}
	for i := 0; i < n; i++ {
		if !ran[i] {
			t.Errorf("第 %d 个任务没有执行", i)
		}
	}
}

func TestParallelEachStopsAtLimit(t *testing.T) {
	// workers 大于任务数时不应死锁
	var count int
	var mu sync.Mutex
	parallelEach(3, 99, func(i int) {
		mu.Lock()
		count++
		mu.Unlock()
	})
	if count != 3 {
		t.Errorf("执行 %d 次，期望 3 次", count)
	}
}
