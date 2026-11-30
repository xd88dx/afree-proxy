package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/zen"
)

// TestRefreshProxySubscriptionOrderAlign 订阅刷新口径（2026-11-30 用户定）：
// 池序对齐订阅源当前顺序；内容与顺序完全一致时 skip；纯重排刷新不丢冷却
// （按 URL 重锚定），集合真变化（增删/换 URL）仍走清零口径。
func TestRefreshProxySubscriptionOrderAlign(t *testing.T) {
	setupBindingTest(t, nil)
	resetProxyCooldownsForTest()

	proxyA := "socks5://10.0.0.1:1080#node-a"
	proxyB := "socks5://10.0.0.2:1080#node-b"
	proxyC := "socks5://10.0.0.3:1080#node-c"

	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	poolOf := func() []string { return append([]string(nil), getProxyPool().Proxies...) }
	poolList := func() string { return strings.Join(poolOf(), ",") }
	setSub := func(lines ...string) { body = strings.Join(lines, "\n") + "\n" }

	setProxyPool(&proxyPoolConfigData{Proxies: []string{proxyA, proxyB}, SubURL: srv.URL, Strategy: "round_robin"})

	t.Run("池序对齐订阅序（新别名落在订阅位置）", func(t *testing.T) {
		setSub(proxyB, proxyA, proxyC)
		n, err := refreshProxySubscription()
		if err != nil || n != 3 {
			t.Fatalf("refresh = (%d, %v), want (3, nil)", n, err)
		}
		if want := strings.Join([]string{proxyB, proxyA, proxyC}, ","); poolList() != want {
			t.Fatalf("池序应照订阅序 [B A C], got %v", poolList())
		}
	})

	t.Run("内容与顺序完全一致 → skip", func(t *testing.T) {
		n, err := refreshProxySubscription()
		if err != nil || n != 0 {
			t.Fatalf("identical refresh = (%d, %v), want (0, nil)", n, err)
		}
		if got := len(poolOf()); got != 3 {
			t.Fatalf("skip 不应动池, got %d", got)
		}
	})

	t.Run("纯重排刷新：冷却按 URL 重锚定不丢失", func(t *testing.T) {
		// 当前池 [B A C]，A 在索引 1；设全局冷却后订阅改成 [C B A]（纯重排）。
		exitpool.SetCooldownForTest(1, time.Now().Add(10*time.Minute))
		setSub(proxyC, proxyB, proxyA)
		if n, err := refreshProxySubscription(); err != nil || n != 3 {
			t.Fatalf("reorder refresh = (%d, %v)", n, err)
		}
		if want := strings.Join([]string{proxyC, proxyB, proxyA}, ","); poolList() != want {
			t.Fatalf("池序应照订阅序 [C B A], got %v", poolList())
		}
		if st := proxyCooldownStatus(); st[proxyA] == "" {
			t.Fatalf("A 的冷却应跨纯重排延续, status=%v", st)
		}
		global, _ := proxyCooldownsSnapshot()
		if _, ok := global[2]; !ok {
			t.Fatalf("A 的冷却应重锚定到新索引 2, got %v", global)
		}
		if _, ok := global[1]; ok {
			t.Fatalf("旧索引 1（现在是 B）不应带冷却, got %v", global)
		}
	})

	t.Run("集合变化（删一个）：仍走清零口径", func(t *testing.T) {
		setSub(proxyB, proxyA)
		if n, err := refreshProxySubscription(); err != nil || n != 2 {
			t.Fatalf("remove refresh = (%d, %v)", n, err)
		}
		if got := len(poolOf()); got != 2 {
			t.Fatalf("池应剩 2 条, got %d", got)
		}
		if st := proxyCooldownStatus(); st[proxyA] != "" {
			t.Fatalf("集合变化应清冷却, status=%v", st)
		}
	})

	t.Run("换端口同别名：用订阅新 URL，旧 URL 移除", func(t *testing.T) {
		proxyA2 := "socks5://10.0.0.1:9999#node-a"
		setSub(proxyA2, proxyB)
		if n, err := refreshProxySubscription(); err != nil || n != 2 {
			t.Fatalf("port-change refresh = (%d, %v)", n, err)
		}
		joined := "," + poolList() + ","
		if !strings.Contains(joined, ","+proxyA2+",") || strings.Contains(joined, ","+proxyA+",") {
			t.Fatalf("池应含新端口 A' 且不含旧 A, got %v", poolList())
		}
	})
}

// TestSetProxyPoolReanchorsEgressBindings 池换端口/换 URL 但备注名不变时，
// zen egress 自动绑定跟着改写而不是被 Reconcile 判失效删除（换 IP）。
func TestSetProxyPoolReanchorsEgressBindings(t *testing.T) {
	setupBindingTest(t, nil)
	oldA := "socks5://10.9.9.9:1080#node-a"
	oldB := "socks5://10.9.9.8:1080#node-b"
	newA := "socks5://10.9.9.9:9999#node-a"

	zen.EgressMu.Lock()
	saved := zen.EgressBindings
	savedLoaded := zen.EgressLoaded
	zen.EgressBindings = map[string]zen.EgressBinding{"zen:key1": {Proxy: oldA, Since: 7}}
	zen.EgressLoaded = true // 避免 LoadEgressBindings 用磁盘覆盖测试写入
	zen.EgressMu.Unlock()
	t.Cleanup(func() {
		zen.EgressMu.Lock()
		zen.EgressBindings = saved
		zen.EgressLoaded = savedLoaded
		zen.EgressMu.Unlock()
	})

	setProxyPool(&proxyPoolConfigData{Proxies: []string{oldA, oldB}, Strategy: "round_robin"})
	setProxyPool(&proxyPoolConfigData{Proxies: []string{newA, oldB}, Strategy: "round_robin"})

	zen.EgressMu.Lock()
	got := zen.EgressBindings["zen:key1"]
	zen.EgressMu.Unlock()
	if got.Proxy != newA || got.Since != 7 {
		t.Fatalf("egress 绑定应随换端口重锚定且 Since 保留, got %+v", got)
	}
}
