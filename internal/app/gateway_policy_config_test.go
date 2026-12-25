package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"afree-proxy/internal/gwconfig"
)

// TestGatewayPolicyUnifiedSave 网关策略区三项（账号策略/对冲请求/工具改名）
// 由一个保存按钮一次请求下发：合法组合三项一起生效；任一项非法或策略被
// env 锁定时整次拒绝，其余两项也不得半截落盘。
func TestGatewayPolicyUnifiedSave(t *testing.T) {
	resetGlobalConfigForTest(t)
	t.Setenv("DATA_DIR", t.TempDir())
	oldFromEnv, oldEnvStrategy := gwconfig.PoolStrategyFromEnv, gwconfig.EnvStrategy
	gwconfig.PoolStrategyFromEnv, gwconfig.EnvStrategy = false, ""
	t.Cleanup(func() {
		gwconfig.PoolStrategyFromEnv, gwconfig.EnvStrategy = oldFromEnv, oldEnvStrategy
	})

	post := func(body string) int {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/admin/api/config/update", strings.NewReader(body))
		rec := httptest.NewRecorder()
		handleAdminUpdateConfig(rec, req)
		return rec.Code
	}
	assertState := func(strategy string, hedge bool, prefix string) {
		t.Helper()
		if got := globalStrategy(); got != strategy {
			t.Fatalf("strategy = %q, want %q", got, strategy)
		}
		if got := gwconfig.GlobalHedgeEnabled(); got != hedge {
			t.Fatalf("hedgeEnabled = %v, want %v", got, hedge)
		}
		if got := gwconfig.GetToolRename().Prefix; got != prefix {
			t.Fatalf("toolRename.prefix = %q, want %q", got, prefix)
		}
	}

	if code := post(`{"strategy":"random","hedgeEnabled":false,"toolRename":{"prefix":"cnmsb","platforms":{"zen":true}}}`); code != http.StatusOK {
		t.Fatalf("unified save status = %d, want 200", code)
	}
	assertState("random", false, "cnmsb")

	// 工具改名前缀非法：整次拒绝，账号策略与对冲开关保持原值。
	if code := post(`{"strategy":"fill","hedgeEnabled":true,"toolRename":{"prefix":"9bad","platforms":{"zen":true}}}`); code != http.StatusBadRequest {
		t.Fatalf("invalid prefix status = %d, want 400", code)
	}
	assertState("random", false, "cnmsb")

	// POOL_STRATEGY 锁定：携带 strategy 的统一保存整次拒绝。
	gwconfig.PoolStrategyFromEnv, gwconfig.EnvStrategy = true, "round_robin"
	if code := post(`{"strategy":"fill","hedgeEnabled":true,"toolRename":{"prefix":"othergw","platforms":{"zen":true}}}`); code != http.StatusBadRequest {
		t.Fatalf("env-locked strategy status = %d, want 400", code)
	}
	if gwconfig.GlobalHedgeEnabled() {
		t.Fatal("hedgeEnabled changed despite env-locked strategy rejection")
	}
	if got := gwconfig.GetToolRename().Prefix; got != "cnmsb" {
		t.Fatalf("toolRename.prefix = %q after env-locked rejection, want cnmsb", got)
	}

	// 锁定态前端不带 strategy：其余两项照常保存。
	if code := post(`{"hedgeEnabled":true,"toolRename":{"prefix":"othergw","platforms":{"zen":true}}}`); code != http.StatusOK {
		t.Fatalf("locked-state save without strategy status = %d, want 200", code)
	}
	if !gwconfig.GlobalHedgeEnabled() || gwconfig.GetToolRename().Prefix != "othergw" {
		t.Fatal("hedge/toolRename not saved in locked state without strategy")
	}
}
