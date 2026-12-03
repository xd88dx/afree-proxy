package server

import (
	"testing"
	"time"
)

// 面板「刷新模型」必须同时失效 /v1/models 的动态目录缓存：此前只清 global
// 与面板快照，对外目录仍给 dynamicModelsTTL 内的旧数据（2026-12-03 审计）。
func TestInvalidateDynamicModelsCache(t *testing.T) {
	dynamicModelsCache.Lock()
	dynamicModelsCache.fetched = time.Now()
	dynamicModelsCache.lastFail = time.Now()
	dynamicModelsCache.Unlock()
	t.Cleanup(func() {
		dynamicModelsCache.Lock()
		dynamicModelsCache.ids = nil
		dynamicModelsCache.fetched = time.Time{}
		dynamicModelsCache.lastFail = time.Time{}
		dynamicModelsCache.Unlock()
	})

	InvalidateDynamicModelsCache()

	dynamicModelsCache.RLock()
	defer dynamicModelsCache.RUnlock()
	if !dynamicModelsCache.fetched.IsZero() {
		t.Fatalf("fetched not cleared: %v", dynamicModelsCache.fetched)
	}
	if !dynamicModelsCache.lastFail.IsZero() {
		t.Fatalf("lastFail (negative cache) not cleared: %v", dynamicModelsCache.lastFail)
	}
	if len(dynamicModelsCache.ids) != 0 {
		t.Fatalf("ids not cleared: %v", dynamicModelsCache.ids)
	}
}
