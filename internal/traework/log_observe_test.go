package traework

// log_observe_test.go —— 统一请求日志「账号/出口」两列(2026-12-02)。
// 与 internal/app/workbuddy_log_test.go 同款：选号钩子必须把账号序号与出口
// 类型写进 reqlog 槽位，且不碰无槽位 ctx。

import (
	"context"
	"testing"

	"afree-proxy/internal/reqlog"

	twbridge "traework2api"
)

func TestTraeworkObserveAccountFillsLogColumns(t *testing.T) {
	t.Setenv("PROXY_ISOLATION", "true")
	var prevBindings map[string]TraeworkProxyBinding
	twStore.Use(func(c *twConfigData) { prevBindings = c.Bindings })
	twStore.Mutate(func(c *twConfigData) {
		c.Bindings = map[string]TraeworkProxyBinding{
			"uid-direct": {Main: "direct"},
		}
	})
	t.Cleanup(func() {
		// 恢复导入前的绑定表（reloadPerOp=true：Save 即落盘，须回写原值）。
		twStore.Mutate(func(c *twConfigData) {
			cp := make(map[string]TraeworkProxyBinding, len(prevBindings))
			for uid, b := range prevBindings {
				cp[uid] = TraeworkProxyBinding{Main: b.Main, Backup: b.Backup}
			}
			c.Bindings = cp
		})
	})

	// 绑定直连哨兵：出口列记 direct；测试环境 Current() 为 nil，序号恒 #0。
	ctx, ui := reqlog.WithUpstreamInfo(context.Background())
	TraeworkObserveAccount(ctx, &twbridge.Auth{UID: "uid-direct"})
	if ui.Label != "account #0" {
		t.Fatalf("upstream label = %q, want account #0", ui.Label)
	}
	if ui.Exit != "direct" {
		t.Fatalf("exit = %q, want direct", ui.Exit)
	}

	// 非网关 ctx / nil 账号 / 空 UID：不 panic，不写。
	TraeworkObserveAccount(context.Background(), &twbridge.Auth{UID: "uid-direct"})
	TraeworkObserveAccount(context.Background(), nil)
	TraeworkObserveAccount(nil, &twbridge.Auth{UID: "uid-direct"})
	TraeworkObserveAccount(ctx, &twbridge.Auth{})
}
