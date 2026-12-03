package app

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/workbuddy"
)

// 删全部数据的平台覆盖（P4-2，2026-12-03）。
//
// 清理现在由注册表驱动：每个平台把 ClearFn 挂在自己的描述符上，
// handleAdminDeleteAllData 遍历 registry 调用。因此不变量是：
//  1. 每个注册平台（other 子平台除外）都实现了 platform.Clearer 且
//     ClearDataKey 非空——漏挂即"删了没删干净"；
//  2. 响应里必须出现每个平台的 ClearDataKey；
//  3. 注册一个新平台（仅测试）后，不改 admin_data.go 也能被清理。
func TestDeleteAllDataCoversEveryPlatform(t *testing.T) {
	for _, kind := range platformRegistry.Kinds() {
		if isOtherSubPlatform(kind) {
			continue // other 子平台数据归父键 other
		}
		p := platformRegistry.Lookup(kind)
		if _, ok := p.(platform.Clearer); !ok {
			t.Errorf("platform %q does not implement platform.Clearer (delete-all would silently skip it)", kind)
			continue
		}
		if kd, ok := p.(interface{ ClearDataKey() string }); !ok || kd.ClearDataKey() == "" {
			t.Errorf("platform %q has no ClearDataKey (response would not report it)", kind)
		}
	}

	// 空态实跑：每个平台的计数字段都必须出现在响应里。
	tmp := testDataDir(t)
	t.Setenv("DATA_DIR", tmp)
	savedPool := cline.RawPool()
	cline.SetPool(nil)
	t.Cleanup(func() { cline.SetPool(savedPool) })
	prevOther, prevOtherPath := other.Get(), other.ConfigPath
	t.Cleanup(func() { other.Set(prevOther); other.ConfigPath = prevOtherPath })
	other.ConfigPath = tmp + "/other-config.json"
	prevFreepi, prevFreepiPath := freepi.Get(), freepi.ConfigPath
	t.Cleanup(func() { freepi.Set(prevFreepi); freepi.ConfigPath = prevFreepiPath })
	freepi.ConfigPath = tmp + "/freepi-config.json"

	rr := httptest.NewRecorder()
	handleAdminDeleteAllData(rr, httptest.NewRequest("POST", "/admin/api/data/delete-all", nil))
	if rr.Code != 200 {
		t.Fatalf("delete-all status = %d: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("parse response: %v", err)
	}
	for _, kind := range platformRegistry.Kinds() {
		if isOtherSubPlatform(kind) {
			continue
		}
		kd := platformRegistry.Lookup(kind).(interface{ ClearDataKey() string })
		if _, ok := resp.Data[kd.ClearDataKey()]; !ok {
			t.Errorf("delete-all response missing field %q for platform %q", kd.ClearDataKey(), kind)
		}
	}
}

// TestDeleteAllDataDrivesNewPlatform 注册一个假平台（仅测试），不改
// admin_data.go 也应被清理并出现在响应里——证明清理确实是表驱动。
func TestDeleteAllDataDrivesNewPlatform(t *testing.T) {
	// 注册表是进程级单例：测试结束必须还原，避免污染其它用例。
	saved := platform.NewRegistry()
	for _, k := range platformRegistry.Kinds() {
		saved.Register(platformRegistry.Lookup(k))
	}
	t.Cleanup(func() { platformRegistry.ResetFrom(saved) })

	called := 0
	platformRegistry.Register(&platform.Descriptor{
		KindKey:  "fakeplat",
		LabelTxt: "Fake",
		ClearKey: "fakeKeys",
		ClearFn:  func() int { called++; return 3 },
	})

	tmp := testDataDir(t)
	t.Setenv("DATA_DIR", tmp)
	savedPool := cline.RawPool()
	cline.SetPool(nil)
	t.Cleanup(func() { cline.SetPool(savedPool) })
	prevOther, prevOtherPath := other.Get(), other.ConfigPath
	t.Cleanup(func() { other.Set(prevOther); other.ConfigPath = prevOtherPath })
	other.ConfigPath = tmp + "/other-config.json"

	rr := httptest.NewRecorder()
	handleAdminDeleteAllData(rr, httptest.NewRequest("POST", "/admin/api/data/delete-all", nil))
	if rr.Code != 200 {
		t.Fatalf("status = %d: %s", rr.Code, rr.Body.String())
	}
	if called != 1 {
		t.Errorf("new platform ClearFn called %d times, want 1", called)
	}
	var resp struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Data["fakeKeys"] != float64(3) {
		t.Errorf("fakeKeys = %v, want 3", resp.Data["fakeKeys"])
	}
}

// TestClearWorkbuddyAccountsDoesNotPanic 回归：2026-11-27 引入的
// `ShareOptimizeSched.Store(nil)` 会在 WB 子系统运行时 panic
// （sync/atomic: store of nil value into Value），导致"删除全部数据"500。
// 必须存 typed nil。
func TestClearWorkbuddyAccountsDoesNotPanic(t *testing.T) {
	savedSub := *workbuddySub
	t.Cleanup(func() { *workbuddySub = savedSub })
	*workbuddySub = &workbuddySubsystem{}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("clearWorkbuddyAccountsForDataDelete panicked: %v", r)
		}
	}()
	if n := clearWorkbuddyAccountsForDataDelete(); n != 0 {
		t.Errorf("accounts = %d, want 0", n)
	}
	if v := (*workbuddySub).ShareOptimizeSched.Load(); v != nil {
		if sched, ok := v.(*workbuddy.WbShareSched); !ok || sched != nil {
			t.Errorf("ShareOptimizeSched = %#v, want typed nil", v)
		}
	}
}

func isOtherSubPlatform(kind string) bool {
	return len(kind) > len(platform.KindOther) && kind[:len(platform.KindOther)+1] == platform.KindOther+":"
}
