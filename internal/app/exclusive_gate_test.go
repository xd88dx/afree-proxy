package app

// 独享平台闸回归（2026-12-07）：备用实例上列表内平台「完全不存在」——
// 会话入口 404（不是封禁 503），管理 API 404，且不进入 handler（零上游调用）。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/gwconfig"
)

func withExclusiveForTest(t *testing.T, list []string) {
	t.Helper()
	oldPath := gwconfig.GlobalConfigPathOverride
	oldLoaded := gwconfig.GlobalCfgLoaded
	oldCfg := gwconfig.GlobalCfg
	gwconfig.GlobalConfigPathOverride = filepath.Join(t.TempDir(), "afree-config.json")
	gwconfig.GlobalCfgLoaded = false
	gwconfig.GlobalCfg = nil
	if err := exclusive.Set(list); err != nil {
		t.Fatalf("exclusive.Set: %v", err)
	}
	t.Cleanup(func() {
		_ = exclusive.Set(nil)
		gwconfig.GlobalConfigPathOverride = oldPath
		gwconfig.GlobalCfgLoaded = oldLoaded
		gwconfig.GlobalCfg = oldCfg
	})
}

func TestExclusiveGateHidesPlatformRequest(t *testing.T) {
	withExclusiveForTest(t, []string{"zen"})
	t.Setenv("BACKUP_NODE", "true")

	called := false
	h := WithModelBlacklistScan(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	body := bytes.NewBufferString(`{"model":"opcd:any-model","messages":[{"role":"user","content":"hi"}]}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", body)
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 (hidden platform must look like unknown model)", rec.Code)
	}
	if called {
		t.Fatal("hidden platform request must not reach the handler (zero upstream calls)")
	}
}

// TestAdminPathPlatform 路径 → 平台归属由描述符 AdminPaths 派生；新增平台
// 只需在描述符声明前缀，不再维护独立 switch。
func TestAdminPathPlatform(t *testing.T) {
	cases := map[string]string{
		"/admin/api/accounts":          "cline",
		"/admin/api/workbuddy/pool":    "workbuddy",
		"/admin/api/opencode/config":   "zen",
		"/admin/api/zen/keys":          "zen",
		"/admin/api/freepi/credits":    "freepi",
		"/admin/api/traework/accounts": "traework",
		"/admin/api/xhxwork/test":      "xhxwork",
		"/admin/api/loomy/config":      "loomy",
		"/admin/api/other/platforms":   "other",
		"/admin/api/config/update":     "",
	}
	for path, want := range cases {
		if got := adminPathPlatform(path); got != want {
			t.Errorf("adminPathPlatform(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestExclusiveGateKeepsPlatformOnPrimary(t *testing.T) {
	withExclusiveForTest(t, []string{"zen"})
	t.Setenv("BACKUP_NODE", "false")

	if got := HiddenPlatformOf("opcd:any-model"); got != "" {
		t.Fatalf("HiddenPlatformOf = %q, want empty on the exclusive instance", got)
	}
	if got := HiddenPlatformOf("opcd:any-model"); got != "" {
		t.Fatalf("unexpected hidden platform %q", got)
	}
}

func TestExclusiveGateAdminAPI(t *testing.T) {
	withExclusiveForTest(t, []string{"zen"})
	t.Setenv("BACKUP_NODE", "true")

	called := false
	h := adminHiddenGuard(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/admin/api/opencode/config", nil)
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusNotFound || called {
		t.Fatalf("admin hidden guard = status %d called=%v, want 404 and not called", rec.Code, called)
	}
	// 独享平台列表本身必须始终可访问（否则无法配置）。
	req2 := httptest.NewRequest(http.MethodGet, "/admin/api/platforms/exclusive", nil)
	rec2 := httptest.NewRecorder()
	adminHiddenGuard(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("exclusive list API must stay accessible, got %d", rec2.Code)
	}
}

// TestExclusiveAdminRoundTrip 面板保存 → 读取：GET/POST 口径一致，且返回
// backupNode 让前端决定是否隐藏页签。
func TestExclusiveAdminRoundTrip(t *testing.T) {
	withExclusiveForTest(t, nil)
	t.Setenv("BACKUP_NODE", "true")

	body := bytes.NewBufferString(`{"platforms":["zen","cline"]}`)
	req := httptest.NewRequest(http.MethodPost, "/admin/api/platforms/exclusive/set", body)
	rec := httptest.NewRecorder()
	handlePlatformExclusiveSet(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("set status = %d body=%s", rec.Code, rec.Body.String())
	}

	req2 := httptest.NewRequest(http.MethodGet, "/admin/api/platforms/exclusive", nil)
	rec2 := httptest.NewRecorder()
	handlePlatformExclusive(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("get status = %d", rec2.Code)
	}
	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			Items      []string `json:"items"`
			BackupNode bool     `json:"backupNode"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || !resp.Data.BackupNode {
		t.Fatalf("resp = %+v, want success and backupNode=true", resp)
	}
	if len(resp.Data.Items) != 2 || resp.Data.Items[0] != "cline" || resp.Data.Items[1] != "zen" {
		t.Fatalf("items = %v, want [cline zen]", resp.Data.Items)
	}

	// 未知平台整表拒绝（400），且不落盘。
	bad := bytes.NewBufferString(`{"platforms":["nope"]}`)
	req3 := httptest.NewRequest(http.MethodPost, "/admin/api/platforms/exclusive/set", bad)
	rec3 := httptest.NewRecorder()
	handlePlatformExclusiveSet(rec3, req3)
	if rec3.Code != http.StatusBadRequest {
		t.Fatalf("unknown platform status = %d, want 400", rec3.Code)
	}
	if got := exclusive.Snapshot(); len(got) != 2 {
		t.Fatalf("snapshot after rejected save = %v, want unchanged", got)
	}
}
