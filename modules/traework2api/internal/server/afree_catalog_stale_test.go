package server

// afree_catalog_stale_test.go —— 目录拉取失败回放上次成功快照（afree 集成，2026-12-04；
// 由 scripts/vendor_misakano_panels.py 生成，re-vendor 重建）。
//
// 生产事故：10.10.10.5 代理池瞬断（11101/11111 connection refused），两个 cn 号
// 拉模型表全失败 → modelList 回落静态表 → 静态表没有 -max 变体 → 客户端在途的
// twcn:deepseek-v4.1-flash-max 被网关 modelIsServed 判 404（retryable=false），
// ZCode 会话中断。修复后失败时回放未超龄的上次成功目录。

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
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

// TestFetchDynamicModelsSingleFlight 并发拉取只打上游一次（2026-12-13 S12）：
// 冷缓存下 N 个并发调用，EpModels 端点计数应为「每地区一份」的量级，
// 而不是 N 倍。计数在 RoundTripper 里，首拉用闸门卡住制造重叠窗口。
func TestFetchDynamicModelsSingleFlight(t *testing.T) {
	resetModelCache(t)
	var calls int32
	release := make(chan struct{})
	var once sync.Once
	up := &upstream.Client{
		HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if strings.HasSuffix(r.URL.Path, upstream.EpModelsBatch) {
				return &http.Response{
					StatusCode: 500,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"code":500}`)),
				}, nil
			}
			atomic.AddInt32(&calls, 1)
			// 首拉卡住等其余调用方排队进单飞锁；后续请求不卡。
			once.Do(func() {
				time.Sleep(80 * time.Millisecond)
				close(release)
			})
			<-release
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(modelProbeBody("glm-5.2", "GLM-5.2"))),
			}, nil
		})},
		AgentHost: "https://fake.example",
		UgHost:    "https://fake.example",
		OAuthHost: "https://fake.example",
		ClientID:  upstream.ClientID,
	}
	p := testPoolWith(&auth.Auth{UID: "c1", AccessToken: "at-good", ExpiresAt: 9999999999})
	h := NewHandler(Config{Pool: p, Upstream: up})

	const N = 8
	var wg sync.WaitGroup
	results := make([][]upstream.ModelInfo, N)
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = h.fetchDynamicModels()
		}(i)
	}
	wg.Wait()

	for i, got := range results {
		if len(got) == 0 {
			t.Fatalf("调用 %d 结果为空", i)
		}
	}
	// 无单飞时 8 路并发会打到 8 份（每路至少 1 次 EpModels）；单飞后只有首拉
	// 真打上游（FetchModels 内含双 function 通道，两次），其余锁内复查命中新鲜快照。
	if n := atomic.LoadInt32(&calls); n > 4 {
		t.Fatalf("并发拉取打了上游 %d 次，单飞未生效（期望 ≤4）", n)
	}
}
