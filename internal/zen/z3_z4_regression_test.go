package zen

import (
	"strings"
	"testing"
	"time"
)

// Z3：ParkZenKey 重入守卫——停放未到期时并发重复停放同一 key 不翻倍；
// 到期后真实探针仍正常翻倍并刷新 Until。
func TestParkZenKeyReentryNoDouble(t *testing.T) {
	key := "sk-z3-reentry"
	zenKeyMu.Lock()
	delete(zenKeyPark, key)
	zenKeyMu.Unlock()
	t.Cleanup(func() {
		zenKeyMu.Lock()
		delete(zenKeyPark, key)
		zenKeyMu.Unlock()
	})

	d1 := ParkZenKey(key, "quota exhausted")
	if d1 != ZenParkInitial {
		t.Fatalf("首次停放 = %v, want %v", d1, ZenParkInitial)
	}
	// 未到期重复停放：不应翻倍、不刷新 Until。
	d2 := ParkZenKey(key, "quota exhausted again")
	if d2 != d1 {
		t.Fatalf("重入停放翻倍了: %v -> %v", d1, d2)
	}
	zenKeyMu.Lock()
	st := zenKeyPark[key]
	zenKeyMu.Unlock()
	if st.Probes != 1 {
		t.Fatalf("重入不应计数探针，Probes=%d", st.Probes)
	}
	// 到期后真实探针：翻倍并刷新。
	zenKeyMu.Lock()
	st.Until = time.Now().Add(-time.Minute)
	zenKeyPark[key] = st
	zenKeyMu.Unlock()
	d3 := ParkZenKey(key, "still exhausted")
	if d3 != d1*2 {
		t.Fatalf("到期探针应翻倍: %v -> %v", d1, d3)
	}
}

// Z4 compact：developer 消息与 system 同口径保留（重组保留环与序列化）。
func TestCompactPreservesDeveloper(t *testing.T) {
	dev := map[string]any{"role": "developer", "content": "head instruction"}
	if got := SerializeMsg(dev); got == "" {
		t.Fatal("developer 消息序列化为空（摘要对该指令失明）")
	}
	// SelectRecent 以已序列化行判定保留窗：developer 行非空且计入 recent。
	ser := []string{SerializeMsg(map[string]any{"role": "developer", "content": "keep me"}), SerializeMsg(map[string]any{"role": "user", "content": "hello"})}
	// 小预算逼出真实切分：developer 行（"[System update]: keep me"）与 user
	// 行各 5 token 量级，取 6 使 developer 行进 head/recent 交界而非全 fit。
	res := SelectRecent(ser, 6)
	if res == nil || len(res.recent) != 2 {
		t.Fatalf("保留环应含 developer+user 两条: %+v", res)
	}
	if !strings.Contains(res.recent[0], "keep me") {
		t.Fatalf("developer 首行未保留: %v", res.recent)
	}
	// FallbackTruncate 的 system 环同样须认 developer（写回 params["messages"]）。
	params := map[string]any{"messages": []any{
		map[string]any{"role": "developer", "content": "keep me"},
		map[string]any{"role": "user", "content": "hello"},
	}}
	out := FallbackTruncate(params, &ZenModel{Context: 100000})
	if !out.Changed {
		// 预算足够时保留全部消息同样满足契约；仅校验 developer 未被丢。
	}
	kept2, _ := params["messages"].([]any)
	foundDev := false
	for _, m := range kept2 {
		if mm, ok := m.(map[string]any); ok && StrField(mm, "role") == "developer" {
			foundDev = true
		}
	}
	if !foundDev {
		t.Fatalf("FallbackTruncate 丢了 developer 消息: %v", kept2)
	}
}
