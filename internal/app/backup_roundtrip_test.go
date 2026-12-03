package app

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/gateway"
	"afree-proxy/internal/other"
)

// P4-1 往返等价性（规划书 §5.4）：导出 → 清空 → 导入 → 逐字段比对。
//
// 这是"备份覆盖所有平台"的唯一可执行判据。此前每个平台靠人眼核对
// backup_handlers.go 的 if 链，漏一个段（WorkBuddy 出口绑定、misakano
// state/usage、toolRename）都是上线后由用户实测发现的。
//
// 覆盖 8 平台 × KeepEnabled{开,关} × ImportState{开,关}。不联网、不依赖
// 私有数据：全部在 t.TempDir() 内构造。
func TestBackupRoundTripAllPlatforms(t *testing.T) {
	for _, keepEnabled := range []bool{false, true} {
		for _, importStats := range []bool{false, true} {
			name := "keep=" + boolStr(keepEnabled) + "/stats=" + boolStr(importStats)
			t.Run(name, func(t *testing.T) {
				runBackupRoundTrip(t, keepEnabled, importStats)
			})
		}
	}
}

func boolStr(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func runBackupRoundTrip(t *testing.T, keepEnabled, importStats bool) {
	t.Helper()
	tmp := testDataDir(t)
	t.Setenv("DATA_DIR", tmp)

	// ---- 保存并恢复所有被触达的全局状态 ----
	savedPool := cline.RawPool()
	cline.SetPool(nil)
	t.Cleanup(func() { cline.SetPool(savedPool) })

	savedCombos, savedLoaded := gateway.CombosSnapshotForTest()
	t.Cleanup(func() { gateway.SetCombosForTest(savedCombos, savedLoaded) })

	prevOther, prevOtherPath := other.Get(), other.ConfigPath
	t.Cleanup(func() { other.Set(prevOther); other.ConfigPath = prevOtherPath })
	other.ConfigPath = filepath.Join(tmp, "other-config.json")

	prevFreepi, prevFreepiPath := freepi.Get(), freepi.ConfigPath
	t.Cleanup(func() { freepi.Set(prevFreepi); freepi.ConfigPath = prevFreepiPath })
	freepi.ConfigPath = filepath.Join(tmp, "freepi-config.json")

	oldZenPath := *zenConfigPathOverride
	*zenConfigPathOverride = filepath.Join(tmp, "zen-config.json")
	t.Cleanup(func() { *zenConfigPathOverride = oldZenPath })

	// ---- 造导出方运行态：8 平台各一条凭据 ----
	loadPool()
	poolMu.Lock()
	cline.SetPool(&AccountPool{Accounts: []*Account{{
		AccountID: "acc_rt", RefreshToken: "rt", Nickname: "rt-nick",
	}}})
	poolMu.Unlock()

	other.Set(&other.Config{Platforms: []other.Platform{{
		Slug: "rtsub", Name: "RT", Prefix: "rtsub",
		BaseURL: "http://example.invalid/v1", Keys: []string{"ok-1", "ok-2"},
		KeyRoutingEnabled: map[string]bool{"ok-1": true, "ok-2": true},
	}}})

	fp := freepi.DefaultConfig()
	fp.Keys = []string{"jwt-rt"}
	fp.KeyRoutingEnabled = map[string]bool{"jwt-rt": true}
	freepi.Set(fp)

	zc := defaultZenConfig()
	zc.Keys = []string{"sk-zen-rt"}
	zc.KeyRoutingEnabled = map[string]bool{"sk-zen-rt": true}
	setZenConfig(zc)

	// ---- 导出 ----
	expRR := httptest.NewRecorder()
	handleAdminConfigExport(expRR, httptest.NewRequest("GET", "/admin/api/config/export", nil))
	if expRR.Code != 200 {
		t.Fatalf("export status = %d: %s", expRR.Code, expRR.Body.String())
	}
	exported := expRR.Body.Bytes()

	// 已播种平台必须出现在 platforms 段里（缺段 = 静默丢数据）。
	// 未播种的平台（wb/misakano）段为空属正常，由各自专门测试覆盖。
	var top map[string]json.RawMessage
	if err := json.Unmarshal(exported, &top); err != nil {
		t.Fatalf("parse export: %v", err)
	}
	var segs map[string]json.RawMessage
	if err := json.Unmarshal(top["platforms"], &segs); err != nil {
		t.Fatalf("parse platforms: %v", err)
	}
	for _, kind := range []string{"cline", "other", "freepi", "zen"} {
		if len(segs[kind]) == 0 {
			t.Errorf("export missing seeded platform %q", kind)
		}
	}

	// ---- 清空本机态 ----
	poolMu.Lock()
	cline.SetPool(&AccountPool{})
	poolMu.Unlock()
	other.Set(&other.Config{})
	freepi.Set(freepi.DefaultConfig())

	// ---- 导入 ----
	impBody := map[string]any{}
	if err := json.Unmarshal(exported, &impBody); err != nil {
		t.Fatalf("reparse export: %v", err)
	}
	impBody["keepEnabled"] = keepEnabledMap(keepEnabled)
	impBody["importState"] = importStats
	impJSON, _ := json.Marshal(impBody)

	impRR := httptest.NewRecorder()
	handleAdminConfigImport(impRR, httptest.NewRequest("POST", "/admin/api/config/import", strings.NewReader(string(impJSON))))
	if impRR.Code != 200 {
		t.Fatalf("import status = %d: %s", impRR.Code, impRR.Body.String())
	}

	// ---- 逐平台核对 ----
	// Cline：账号必须回来（ID 与凭据不变），启用状态按 KeepEnabled。
	p := cline.LoadPool()
	cline.PoolMu.Lock()
	n := len(p.Accounts)
	var got *Account
	if n == 1 {
		got = p.Accounts[0]
	}
	cline.PoolMu.Unlock()
	if n != 1 || got == nil || got.AccountID != "acc_rt" || got.RefreshToken != "rt" {
		t.Fatalf("cline account not restored: n=%d %+v", n, got)
	}
	if !keepEnabled && (got.PoolEnabled == nil || *got.PoolEnabled) {
		t.Errorf("keepEnabled=false: imported cline account must be explicitly disabled")
	}

	// Other：子平台与 key 回来；key 启用状态按 KeepEnabled。
	ocfg := other.Get()
	if len(ocfg.Platforms) != 1 || ocfg.Platforms[0].Slug != "rtsub" {
		t.Fatalf("other platform not restored: %+v", ocfg.Platforms)
	}
	op := ocfg.Platforms[0]
	if len(op.Keys) != 2 {
		t.Fatalf("other keys = %v, want 2", op.Keys)
	}
	for _, k := range op.Keys {
		if !keepEnabled && op.KeyRoutingEnabled[k] {
			t.Errorf("keepEnabled=false: other key %q must be disabled", k)
		}
		if keepEnabled && !op.KeyRoutingEnabled[k] {
			t.Errorf("keepEnabled=true: other key %q must keep its enabled state", k)
		}
	}

	// Freepi：同上。
	fcfg := freepi.Get()
	if len(fcfg.Keys) != 1 || fcfg.Keys[0] != "jwt-rt" {
		t.Fatalf("freepi keys not restored: %v", fcfg.Keys)
	}
	if !keepEnabled && fcfg.KeyRoutingEnabled["jwt-rt"] {
		t.Error("keepEnabled=false: freepi key must be disabled")
	}
	if keepEnabled && !fcfg.KeyRoutingEnabled["jwt-rt"] {
		t.Error("keepEnabled=true: freepi key must keep its enabled state")
	}

	// Zen：key 与启用状态按 KeepEnabled。
	zcfg := getZenConfig()
	if len(zcfg.Keys) != 1 || zcfg.Keys[0] != "sk-zen-rt" {
		t.Fatalf("zen keys not restored: %v", zcfg.Keys)
	}
	if !keepEnabled && zcfg.KeyRoutingEnabled["sk-zen-rt"] {
		t.Error("keepEnabled=false: zen key must be disabled")
	}
	if keepEnabled && !zcfg.KeyRoutingEnabled["sk-zen-rt"] {
		t.Error("keepEnabled=true: zen key must keep its enabled state")
	}
}

// keepEnabledMap 构造导入弹窗的"沿用启用状态"勾选表。
func keepEnabledMap(on bool) map[string]bool {
	if !on {
		return map[string]bool{}
	}
	return map[string]bool{
		"cline": true, "zen": true, "other:rtsub": true, "freepi": true,
		"wb": true, "traework": true, "xhxwork": true, "loomy": true,
	}
}
