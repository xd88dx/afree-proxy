package upstream

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/misakano7545/xiaohuanxiong2api-panel/internal/auth"
)

// 限免口径：上游用 billing_status=limited_free + billing_effective_multiplier=0 标记，
// 面板要靠这两个字段画「限免」徽标并把倍率显示成 0×（原倍率划掉）。
// 普通折扣（glm-5-3：billing_multiplier 0.75 / effective 0.75、status normal）不能被当成限免。
func TestNormalizeEntryLimitedFree(t *testing.T) {
	free := map[string]any{
		"name":                         "sn-sensenova-6-8-flash",
		"display_description":          "SenseNova-6.8-Flash",
		"tags":                         []any{"general", "fast"},
		"billing_multiplier":           float64(0.5),
		"billing_effective_multiplier": float64(0),
		"billing_status":               "limited_free",
		"billing_status_note":          "限免至10月31日",
		"params":                       map[string]any{"context_window": float64(128000)},
	}
	mi, ok := normalizeEntry(free)
	if !ok {
		t.Fatal("limited_free 条目应被接受")
	}
	if mi.BillingStatus != "limited_free" || mi.FreeNote != "限免至10月31日" {
		t.Fatalf("限免字段丢失: status=%q note=%q", mi.BillingStatus, mi.FreeNote)
	}
	if mi.Credits != "x0" || mi.BaseCredits != "x0.5" {
		t.Fatalf("倍率口径错: credits=%q base=%q（期望 x0 / x0.5）", mi.Credits, mi.BaseCredits)
	}

	// 普通折扣：status normal、effective 0.75 → 原样保留，不标限免。
	discount := map[string]any{
		"name":                         "sn-glm-5-3",
		"billing_multiplier":           float64(0.75),
		"billing_effective_multiplier": float64(0.75),
		"billing_status":               "normal",
	}
	md, ok := normalizeEntry(discount)
	if !ok {
		t.Fatal("普通条目应被接受")
	}
	if md.BillingStatus != "" || md.Credits != "x0.75" || md.BaseCredits != "" {
		t.Fatalf("普通折扣被误判为限免: status=%q credits=%q base=%q", md.BillingStatus, md.Credits, md.BaseCredits)
	}

	// 没有 note 时用 billing_discounts 的名字兜底。
	noNote := map[string]any{
		"name":                         "sn-deepseek-v4-1-flash-1017",
		"billing_multiplier":           float64(0.25),
		"billing_effective_multiplier": float64(0),
		"billing_status":               "limited_free",
		"billing_discounts": []any{map[string]any{
			"name": "限免至10月31日", "multiplier": float64(0), "active": true,
		}},
	}
	mn, _ := normalizeEntry(noNote)
	if mn.FreeNote != "限免至10月31日" {
		t.Fatalf("折扣名兜底失效: note=%q", mn.FreeNote)
	}
}

// TestRefreshModelsNegativeCache 失败后 5 分钟内不重复打上游（2026-12-13，
// 收尾 12-07 §九建议3：此前每次刷新都直打上游，瞬断时目录请求放大）。
// 计数用 RoundTripper 拦截，httptest 不起真实端口。
func TestRefreshModelsNegativeCache(t *testing.T) {
	var calls int32
	rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		atomic.AddInt32(&calls, 1)
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"code":0,"data":{"categories":[{"models":[{"name":"glm-5-3"}]}]}}`)),
		}, nil
	})
	cl := New()
	cl.HTTP = &http.Client{Transport: rt}
	cl.SetAgentHosts("https://fake.example", "https://fake.example")
	a := &auth.Auth{Data: auth.Data{UID: "u1", AccessToken: "at-1"}}

	// 先成功拉一次，种下新鲜快照。
	if _, err := cl.RefreshModels(a, true); err != nil {
		t.Fatalf("首拉应成功: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("首拉后上游计数 = %d, want 1", got)
	}

	// 标记失败：直接置 catFail 为现在，catalog 仍为上次快照且未超龄。
	cl.catMu.Lock()
	cl.catFail = time.Now()
	cl.catMu.Unlock()

	// 强刷在负缓存期内应直接回放，不打上游。
	got, err := cl.RefreshModels(a, false)
	if err != nil {
		t.Fatalf("负缓存回放不应报错: %v", err)
	}
	if len(got) == 0 || got[0].ID != "glm-5-3" {
		t.Fatalf("负缓存应回放上次快照, got %+v", got)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Fatalf("负缓存期内多打了上游: calls=%d, want 1", n)
	}

	// 非强刷且新鲜仍走原 TTL。
	if _, err := cl.RefreshModels(a, false); err != nil {
		t.Fatalf("新鲜快照应直接返回: %v", err)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Fatalf("新鲜快照不应打上游: calls=%d, want 1", n)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
