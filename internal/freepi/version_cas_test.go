package freepi

import (
	"sync"
	"testing"
)

// TestCalibrateClientVersionConcurrent 并发校准不得降级（2026-12-12 审计）：
// 目录刷新协程与 chat 426 自愈协程会同时校准，高值一旦写入不得被低值覆盖。
func TestCalibrateClientVersionConcurrent(t *testing.T) {
	serverVersion.Store("")
	t.Cleanup(func() { serverVersion.Store("") })
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			CalibrateClientVersion("0.9.9", "")
		}()
		go func() {
			defer wg.Done()
			CalibrateClientVersion("0.6.40", "")
		}()
	}
	wg.Wait()
	if got := (&Config{}).EffectiveClientVersion(); got != "0.9.9" {
		t.Fatalf("high-water must not regress under concurrency: got %q", got)
	}
}
