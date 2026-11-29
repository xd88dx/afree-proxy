package exitpool

import (
	"testing"
	"time"
)

// TestSameProxySet 集合级判据（2026-11-30 用户定，纯重排判决）：顺序无关，
// 增删/换 URL 才判不同。
func TestSameProxySet(t *testing.T) {
	a := []string{"http://a:1", "http://b:2", "http://c:3"}
	cases := []struct {
		name string
		b    []string
		want bool
	}{
		{"identical", []string{"http://a:1", "http://b:2", "http://c:3"}, true},
		{"pure-reorder", []string{"http://c:3", "http://a:1", "http://b:2"}, true},
		{"url-swapped", []string{"http://a:1", "http://b:2", "http://d:4"}, false},
		{"shorter", []string{"http://a:1", "http://b:2"}, false},
		{"longer", []string{"http://a:1", "http://b:2", "http://c:3", "http://d:4"}, false},
	}
	for _, tc := range cases {
		if got := SameProxySet(a, tc.b); got != tc.want {
			t.Fatalf("%s: SameProxySet = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestReanchorCooldownsByURL 纯重排后索引键冷却按 URL 挪位：仍在新池的 URL
// 冷却延续（全局/平台/手动三表），被移除 URL 的条目丢弃。
func TestReanchorCooldownsByURL(t *testing.T) {
	ResetCooldownsForTest()
	oldList := []string{"http://a:1", "http://b:2", "http://c:3", "http://d:4"}
	newList := []string{"http://c:3", "http://a:1", "http://b:2"}
	ActivatePool(&PoolConfig{Proxies: oldList, Strategy: "round_robin"})
	t.Cleanup(func() {
		ActivatePool(&PoolConfig{Strategy: "round_robin"})
		ResetCooldownsForTest()
	})

	until := time.Now().Add(10 * time.Minute).UTC().Truncate(time.Second)
	SetCooldownForTest(0, until)                      // a：全局
	SetCooldownForTest(3, until)                      // d：全局（新池没有 → 丢弃）
	CooldownUpstreamProxyFor("wb", 2, 10*time.Minute) // c：平台级
	cooldownsMu.Lock()
	manualCooled[1] = true // b：手动
	cooldownsMu.Unlock()

	ReanchorCooldownsByURL(oldList, newList)

	global, platform := CooldownsSnapshot()
	if len(global) != 1 {
		t.Fatalf("全局冷却应只剩 a 一条（d 已丢弃）, got %v", global)
	}
	if got, ok := global[1]; !ok || !got.Equal(until) {
		t.Fatalf("a 的全局冷却应重锚定到索引 1, got %v", global)
	}
	if m := platform["wb"]; len(m) != 1 || m[0].IsZero() {
		t.Fatalf("c 的平台冷却应重锚定到索引 0, got %v", platform)
	}
	cooldownsMu.Lock()
	mc := make(map[int]bool, len(manualCooled))
	for i := range manualCooled {
		mc[i] = manualCooled[i]
	}
	cooldownsMu.Unlock()
	if !mc[2] || len(mc) != 1 {
		t.Fatalf("b 的手动冷却应重锚定到索引 2, got %v", mc)
	}
}
