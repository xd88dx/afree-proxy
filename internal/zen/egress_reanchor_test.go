package zen

import (
	"path/filepath"
	"testing"
)

// TestReanchorEgressBindingsByURL 池换端口/换 URL 但备注名不变时，绑定按别名
// 改写、Since 保留；不在旧池的绑定与"被删除的代理"绑定原样保留；幂等。
func TestReanchorEgressBindingsByURL(t *testing.T) {
	SetZenConfigPathOverride(filepath.Join(t.TempDir(), "zen-config.json"))
	EgressMu.Lock()
	EgressBindings = map[string]EgressBinding{}
	EgressLoaded = true // 阻止 LoadEgressBindings 用磁盘覆盖测试写入的绑定
	EgressMu.Unlock()
	t.Cleanup(func() {
		SetZenConfigPathOverride("")
		EgressMu.Lock()
		EgressBindings = map[string]EgressBinding{}
		EgressLoaded = false
		EgressMu.Unlock()
	})

	oldA := "socks5://1.1.1.1:1080#a"
	oldB := "socks5://2.2.2.2:1080#b"
	oldC := "socks5://3.3.3.3:1080#c"
	newA := "socks5://1.1.1.1:9999#a" // a 换端口
	// b 不变；c 从池中删除；z 从来不在旧池。
	oldList := []string{oldA, oldB, oldC}
	newList := []string{newA, oldB}

	EgressMu.Lock()
	EgressBindings["zen:key1"] = EgressBinding{Proxy: oldA, Since: 111}
	EgressBindings["zen:key2"] = EgressBinding{Proxy: oldB, Since: 222}
	EgressBindings["zen:key3"] = EgressBinding{Proxy: oldC, Since: 333} // 代理已删：保持
	EgressBindings["zen:key4"] = EgressBinding{Proxy: "socks5://9.9.9.9:1#z", Since: 444}
	EgressMu.Unlock()

	ReanchorEgressBindingsByURL(oldList, newList)

	EgressMu.Lock()
	got := map[string]EgressBinding{}
	for k, v := range EgressBindings {
		got[k] = v
	}
	EgressMu.Unlock()

	if got["zen:key1"].Proxy != newA || got["zen:key1"].Since != 111 {
		t.Fatalf("key1 应重锚定到新端口且 Since 保留, got %+v", got["zen:key1"])
	}
	if got["zen:key2"].Proxy != oldB {
		t.Fatalf("key2 不应变, got %+v", got["zen:key2"])
	}
	if got["zen:key3"].Proxy != oldC {
		t.Fatalf("已删代理的绑定应原样保留（交给 Reconcile 剪除）, got %+v", got["zen:key3"])
	}
	if got["zen:key4"].Proxy != "socks5://9.9.9.9:1#z" {
		t.Fatalf("不在旧池的绑定不应被改写, got %+v", got["zen:key4"])
	}

	// 幂等：第二次调用结果不变。
	ReanchorEgressBindingsByURL(oldList, newList)
	EgressMu.Lock()
	if EgressBindings["zen:key1"].Proxy != newA {
		t.Fatalf("幂等失败, got %+v", EgressBindings["zen:key1"])
	}
	EgressMu.Unlock()
}
