package main

import (
	"sync"
	"sync/atomic"
)

// parallelEach 并发执行 fn(i, item)，最多 workers 个同时执行。
// 单个任务出错不影响其他任务（错误由 fn 自己记录）。
func parallelEach(n, workers int, fn func(i int)) {
	parallelEachProgress(n, workers, fn, nil)
}

// parallelEachProgress 与 parallelEach 相同，每完成一个任务回调一次 onDone(done, total)。
// 回调可能并发进入，需要自己加锁。
func parallelEachProgress(n, workers int, fn func(i int), onDone func(done, total int)) {
	if n <= 0 {
		return
	}
	if workers <= 0 {
		workers = 8
	}
	if workers > n {
		workers = n
	}
	var done int64
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			fn(i)
			if onDone != nil {
				onDone(int(atomic.AddInt64(&done, 1)), n)
			}
		}(i)
	}
	wg.Wait()
}

// progressStep 返回汇报间隔：总数的十分之一，至少 1。
func progressStep(total int) int {
	step := total / 10
	if step < 1 {
		step = 1
	}
	return step
}

// progressHit 判断这次完成是否需要汇报：落在间隔上，或已全部完成。
func progressHit(done, total int) bool {
	return done == total || done%progressStep(total) == 0
}

// progressTick 返回节流的进度回调：每完成约 10% 打一条，全部完成时必打一条。
// 章节数很少时退化为逐个汇报，避免一条都不打。
func progressTick(total int) func(done, total int) {
	var mu sync.Mutex
	if total > 0 {
		// 先画一条空的 0% 进度条，避免第一项完成前完全没有进度显示
		progressView.update("%s 0/%d 章节", progressBar(0, float64(total), 20), total)
	}
	return func(done, n int) {
		if !progressHit(done, n) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if done == n {
			progressView.finish("%s %d/%d 章节", progressBar(float64(done), float64(n), 20), done, n)
		} else {
			progressView.update("%s %d/%d 章节", progressBar(float64(done), float64(n), 20), done, n)
		}
	}
}
