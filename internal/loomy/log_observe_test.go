package loomy

// log_observe_test.go —— 统一请求日志「账号/出口」两列(2026-12-02)。
// 与 internal/app/workbuddy_log_test.go 同款：选号钩子必须把账号序号与出口
// 类型写进 reqlog 槽位，且不碰无槽位 ctx。loomy 账号以 name 标识。

import (
	"context"
	"testing"

	"afree-proxy/internal/reqlog"
)

func TestLoomyObserveAccountFillsLogColumns(t *testing.T) {
	t.Setenv("PROXY_ISOLATION", "true")
	var prevBindings map[string]LoomyProxyBinding
	lmStore.Use(func(c *lmConfigData) { prevBindings = c.Bindings })
	lmStore.Mutate(func(c *lmConfigData) {
		c.Bindings = map[string]LoomyProxyBinding{
			"name-direct": {Main: "direct"},
		}
	})
	t.Cleanup(func() {
		lmStore.Mutate(func(c *lmConfigData) {
			cp := make(map[string]LoomyProxyBinding, len(prevBindings))
			for name, b := range prevBindings {
				cp[name] = LoomyProxyBinding{Main: b.Main, Backup: b.Backup}
			}
			c.Bindings = cp
		})
	})

	ctx, ui := reqlog.WithUpstreamInfo(context.Background())
	LoomyObserveAccount(ctx, "name-direct")
	if ui.Label != "account #0" {
		t.Fatalf("upstream label = %q, want account #0", ui.Label)
	}
	if ui.Exit != "direct" {
		t.Fatalf("exit = %q, want direct", ui.Exit)
	}

	LoomyObserveAccount(context.Background(), "name-direct")
	LoomyObserveAccount(nil, "name-direct")
	LoomyObserveAccount(ctx, "")
}
