package app

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// 面板 OpenCode 页每行的"删除"按钮契约（POST /opencode/keys/delete {index}）：
// 按索引移除 key，随行清掉代理绑定与路由参与记录；删空后 key 池为空（不再回退
// 到匿名 public 哨兵）。

func deleteZenKeyAt(t *testing.T, index int) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"index":` + strconv.Itoa(index) + `}`)
	handleZenKeyDelete(rec, httptest.NewRequest("POST", "/admin/api/opencode/keys/delete", body))
	return rec
}

func TestZenKeyDeleteRemovesKeyAndItsState(t *testing.T) {
	setupZenProbeTest(t, func(w http.ResponseWriter, r *http.Request) {})

	cfg := *getZenConfig()
	cfg.KeyRoutingEnabled = map[string]bool{"sk-bbb222": false}
	setZenConfig(&cfg)
	zenCfg := *getZenConfig()
	zenCfg.KeyBindings = map[string]proxyBinding{"sk-bbb222": {Main: "http://p1:1"}}
	zenCfg.KeyNicknames = map[string]string{"sk-bbb222": "运维号", "sk-aaa111": "主力"}
	setZenConfig(&zenCfg)

	if rec := deleteZenKeyAt(t, 1); rec.Code != http.StatusOK {
		t.Fatalf("delete -> %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	got := getZenConfig()
	if strings.Join(got.Keys, ",") != "sk-aaa111,sk-pin333" {
		t.Fatalf("keys = %v, want [sk-aaa111 sk-pin333]", got.Keys)
	}
	if _, ok := getZenConfig().KeyBindings["sk-bbb222"]; ok {
		t.Fatal("deleted key left a proxy binding behind")
	}
	if _, ok := got.KeyRoutingEnabled["sk-bbb222"]; ok {
		t.Fatal("deleted key left a routing entry behind")
	}
	if _, ok := got.KeyNicknames["sk-bbb222"]; ok {
		t.Fatal("deleted key left a nickname behind")
	}
	if got.KeyNicknames["sk-aaa111"] != "主力" {
		t.Fatalf("surviving nickname = %q, want 主力", got.KeyNicknames["sk-aaa111"])
	}
}

// 删除最后一个 key 必须真的删空：normalizeZenKeys 见到"空 Keys + 非空 Key"
// 会把 Key 灌回池子（旧单 key 迁移规则），所以 handler 必须一起清 Key，否则
// 接口回 200 但 key 仍在，属于无声的假成功；清空后也不再回退 public 哨兵。
func TestZenKeyDeleteLastKeyLeavesEmptyPool(t *testing.T) {
	setupZenProbeTest(t, func(w http.ResponseWriter, r *http.Request) {})

	cfg := *getZenConfig()
	cfg.Keys = []string{"sk-only-one"}
	setZenConfig(&cfg)

	if rec := deleteZenKeyAt(t, 0); rec.Code != http.StatusOK {
		t.Fatalf("delete -> %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	got := getZenConfig()
	if len(got.Keys) != 0 {
		t.Fatalf("keys = %v, want empty pool", got.Keys)
	}
}

func TestZenKeyDeleteRejectsBadIndex(t *testing.T) {
	setupZenProbeTest(t, func(w http.ResponseWriter, r *http.Request) {})

	if rec := deleteZenKeyAt(t, 99); rec.Code != http.StatusBadRequest {
		t.Fatalf("index out of range -> %d, want 400", rec.Code)
	}
	rec := httptest.NewRecorder()
	handleZenKeyDelete(rec, httptest.NewRequest("POST", "/admin/api/opencode/keys/delete", strings.NewReader(`{invalid`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid JSON -> %d, want 400", rec.Code)
	}
	if rec := deleteZenKeyAt(t, 0); rec.Code != http.StatusOK {
		t.Fatalf("valid delete after failures -> %d, want 200", rec.Code)
	}
}
