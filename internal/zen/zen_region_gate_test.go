package zen

// 2026-12-07 区域门（403 RegionError）出口级处置回归。
//
// 背景：tinsel-alpha-free 在出口 A 稳定 403，换出口 B 即 200——区域门按出口
// IP 判定。旧实现把 403 一律当会话失效（冷却 key 5/15 分钟），另留了一条
// 永远走不到的死分支。现按出口维度处置：短封出口 → 换绑定另一出口的 key →
// 全无路可走才短标死模型 10 分钟（目录同步提前解除）。
//
// 本文件锁五件事：
//  1. PickZenKeyOtherExit 只挑「绑定到不同出口」的 key（同出口换 key 无意义）；
//  2. 直连与直连视为同一出口，不换；
//  3. handleZenRegionGate 有别的出口 → 不标死；没有 → 短标死且有界；
//  4. pinned 探测不触碰共享状态；
//  5. ZenModelDead 同时认 400 与区域门两张表，目录同步一起清。

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// withRegionTestConfig 注入 key 池与「key → 出口」绑定桩，测试结束还原。
func withRegionTestConfig(t *testing.T, exits map[string]string) {
	t.Helper()
	t.Setenv("DATA_DIR", testDataDir(t))
	prev := *GetZenConfig()
	next := prev
	keys := make([]string, 0, len(exits))
	for k := range exits {
		keys = append(keys, k)
	}
	next.Keys = keys
	SetZenConfig(&next)
	prevExit := Host.BoundExitFor
	Host.BoundExitFor = func(key string) (string, int, bool) {
		p, ok := exits[key]
		return p, -1, ok
	}
	t.Cleanup(func() {
		Host.BoundExitFor = prevExit
		restore := prev
		SetZenConfig(&restore)
		ZenClearDeadModels()
	})
	ZenClearDeadModels()
	zenKeyMu.Lock()
	zenKeyCool = map[string]time.Time{}
	zenKeyMu.Unlock()
}

func TestPickZenKeyOtherExitSkipsSameExit(t *testing.T) {
	withRegionTestConfig(t, map[string]string{
		"k1": "socks5://exit-a:1080",
		"k2": "socks5://exit-a:1080", // 与 k1 同出口
		"k3": "socks5://exit-b:1080", // 唯一不同出口
	})

	next := PickZenKeyOtherExit("k1", "socks5://exit-a:1080")
	if next != "k3" {
		t.Fatalf("next = %q, want k3 (only key on a different exit)", next)
	}
	if got := PickZenKeyOtherExit("k3", "socks5://exit-b:1080"); got != "k1" && got != "k2" {
		t.Fatalf("from exit-b next = %q, want a key on exit-a", got)
	}
}

func TestPickZenKeyOtherExitTreatsDirectAsSameExit(t *testing.T) {
	withRegionTestConfig(t, map[string]string{
		"k1": "",
		"k2": "",
	})
	if got := PickZenKeyOtherExit("k1", ""); got != "" {
		t.Fatalf("next = %q, want empty: two direct keys share one IP", got)
	}
}

func TestRegionGateOneExitAvailableSwitchesKey(t *testing.T) {
	withRegionTestConfig(t, map[string]string{
		"k1": "socks5://exit-a:1080",
		"k2": "socks5://exit-b:1080",
	})
	next, ok := handleZenRegionGate("tinsel-alpha-free", "k1", "socks5://exit-a:1080", -1, false)
	if !ok || next != "k2" {
		t.Fatalf("handleZenRegionGate = (%q,%v), want (k2,true)", next, ok)
	}
	if ZenModelRegionDead("tinsel-alpha-free") {
		t.Fatal("a reachable second exit must not mark the model dead")
	}
}

func TestRegionGateAllExitsDeadMarksModelBounded(t *testing.T) {
	withRegionTestConfig(t, map[string]string{
		"k1": "",
		"k2": "",
	})
	next, ok := handleZenRegionGate("tinsel-alpha-free", "k1", "", -1, false)
	if ok || next != "" {
		t.Fatalf("handleZenRegionGate = (%q,%v), want no switch", next, ok)
	}
	if !ZenModelDead("tinsel-alpha-free") {
		t.Fatal("no alternative exit must mark the model dead through ZenModelDead")
	}

	// 有界：TTL 内隐藏，过期自动复活。
	DepMu.Lock()
	ZenRegionDeadModels[NormalizeZenModelID("tinsel-alpha-free")] =
		time.Now().Add(-ZenRegionDeadTTL - time.Second).Unix()
	DepMu.Unlock()
	if ZenModelDead("tinsel-alpha-free") {
		t.Fatal("region dead mark must expire after ZenRegionDeadTTL")
	}
}

func TestRegionGatePinnedDoesNotTouchState(t *testing.T) {
	withRegionTestConfig(t, map[string]string{
		"k1": "socks5://exit-a:1080",
		"k2": "socks5://exit-b:1080",
	})
	if next, ok := handleZenRegionGate("m", "k1", "socks5://exit-a:1080", -1, true); ok || next != "" {
		t.Fatalf("pinned probe must not switch or mark, got (%q,%v)", next, ok)
	}
	if ZenModelDead("m") {
		t.Fatal("pinned probe must not mark the model dead")
	}
}

func TestCatalogSyncClearsRegionDead(t *testing.T) {
	withRegionTestConfig(t, map[string]string{"k1": ""})
	ZenMarkModelRegionDead("tinsel-alpha-free")
	if !ZenModelDead("tinsel-alpha-free") {
		t.Fatal("mark must be visible before sync")
	}
	ZenClearDeadModels()
	if ZenModelDead("tinsel-alpha-free") {
		t.Fatal("catalog sync must clear both dead tables")
	}
}

func TestIsRegionErrorBodyClassification(t *testing.T) {
	if !IsRegionErrorBody(`{"type":"error","error":{"type":"RegionError","message":"not available in your country"}}`) {
		t.Fatal("RegionError body must be classified as a region gate")
	}
	if IsRegionErrorBody(`{"error":{"message":"session dead"}}`) {
		t.Fatal("non-RegionError body must not be classified as a region gate")
	}
}

// TestCallZenAPIRegionGateDoesNotRemintSession 锁真实入口的处置顺序：
// 403 RegionError 必须走区域门分支，而不是通用「会话失效」分支（旧行为会
// 铸新会话再打一次上游）。单 key 直连没有别的出口，因此一次往返即返回，
// 并把模型放进区域门短标死表。
func TestCallZenAPIRegionGateDoesNotRemintSession(t *testing.T) {
	t.Setenv("DATA_DIR", testDataDir(t))
	ZenClearDeadModels()
	t.Cleanup(ZenClearDeadModels)

	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"RegionError","message":"This model is not available in your country"}}`))
	}))
	defer srv.Close()

	saved := GetZenConfig()
	t.Cleanup(func() { SetZenConfig(saved) })
	cfg := DefaultZenConfig()
	cfg.BaseURL = srv.URL + "/v1"
	cfg.Keys = []string{"oc_sk_region_test"}
	SetZenConfig(cfg)

	savedExit := Host.BoundExitFor
	Host.BoundExitFor = func(string) (string, int, bool) { return "", -1, true }
	t.Cleanup(func() { Host.BoundExitFor = savedExit })

	params := map[string]any{
		"model":    "tinsel-alpha-free",
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	}
	if _, _, err := CallZenAPI(context.Background(), params, false); err == nil {
		t.Fatal("region gate must return an error")
	}
	if calls != 1 {
		t.Fatalf("upstream calls = %d, want 1: region gate must not re-mint a session and retry", calls)
	}
	if !ZenModelRegionDead("tinsel-alpha-free") {
		t.Fatal("all exits region-blocked must short-dead the model")
	}
}
