package server

// afree_catalog_stale_test.go —— 目录拉取失败回放上次成功快照（afree 集成，2026-12-04；
// 由 scripts/vendor_misakano_panels.py 生成，re-vendor 重建）。
//
// 生产事故：10.10.10.5 代理池瞬断（11101/11111 connection refused），两个 cn 号
// 拉模型表全失败 → modelList 回落静态表 → 静态表没有 -max 变体 → 客户端在途的
// twcn:deepseek-v4.1-flash-max 被网关 modelIsServed 判 404（retryable=false），
// ZCode 会话中断。修复后失败时回放未超龄的上次成功目录。

import (
	"testing"
	"time"

	"traework2api/internal/auth"
	"traework2api/internal/upstream"
)

// seedStaleCatalog 预置一份超过 TTL、但未超 stale 上限的上次成功快照。
func seedStaleCatalog(t *testing.T) {
	t.Helper()
	resetModelCache(t)
	zero := 0.0
	dynamicModelsCache.Lock()
	dynamicModelsCache.ids = []upstream.ModelInfo{{
		ID:            "deepseek-v4.1-flash",
		Realm:         auth.RealmCN,
		ContextWindow: 200000,
		ContextMax:    1000000,
		MaxModelName:  "deepseek-v4.1-flash__max",
		Rate:          &zero,
	}}
	dynamicModelsCache.fetched = time.Now().Add(-dynamicModelsTTL - time.Minute)
	dynamicModelsCache.Unlock()
}

func staleTestHandler(t *testing.T) *Handler {
	t.Helper()
	p := testPoolWith(&auth.Auth{UID: "c1-bad", AccessToken: "at-bad", ExpiresAt: 9999999999})
	return NewHandler(Config{Pool: p, Upstream: modelsUpstream(t)})
}

// TestFetchDynamicModelsServesStaleOnFailure 拉表全失败时必须回放上次成功快照。
func TestFetchDynamicModelsServesStaleOnFailure(t *testing.T) {
	seedStaleCatalog(t)
	got := staleTestHandler(t).fetchDynamicModels()
	if len(got) != 1 || got[0].ID != "deepseek-v4.1-flash" {
		t.Fatalf("拉表失败时未回放上次成功快照: %+v", got)
	}
}

// TestModelListKeepsMaxTwinOnFetchFailure 失败回放时 -max 变体不得从目录消失
// （2026-12-04 生产 404 的回归点）。
func TestModelListKeepsMaxTwinOnFetchFailure(t *testing.T) {
	seedStaleCatalog(t)
	ids := map[string]bool{}
	for _, m := range staleTestHandler(t).modelList() {
		if id, _ := m["id"].(string); id != "" {
			ids[id] = true
		}
	}
	if !ids["cn:deepseek-v4.1-flash-max"] {
		t.Fatalf("-max 变体从目录消失（生产 404 回归）: %v", ids)
	}
}
