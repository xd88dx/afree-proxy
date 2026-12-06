package xhxwork

// log_observe_test.go —— 统一请求日志「账号/出口」两列(2026-12-02)。
// 与 internal/app/workbuddy_log_test.go 同款：选号钩子必须把账号序号与出口
// 类型写进 reqlog 槽位，且不碰无槽位 ctx。

import (
	"context"
	"testing"

	"afree-proxy/internal/reqlog"

	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

func TestXhxworkObserveAccountFillsLogColumns(t *testing.T) {
	t.Setenv("PROXY_ISOLATION", "true")
	var prevBindings map[string]XhxworkProxyBinding
	xhStore.Use(func(c *xhxConfigData) { prevBindings = c.Bindings })
	xhStore.Mutate(func(c *xhxConfigData) {
		c.Bindings = map[string]XhxworkProxyBinding{
			"uid-direct": {Main: "direct"},
		}
	})
	t.Cleanup(func() {
		xhStore.Mutate(func(c *xhxConfigData) {
			cp := make(map[string]XhxworkProxyBinding, len(prevBindings))
			for uid, b := range prevBindings {
				cp[uid] = XhxworkProxyBinding{Main: b.Main, Backup: b.Backup}
			}
			c.Bindings = cp
		})
	})

	// Auth 内嵌 Data，go1.26 语言版本不允许在复合字面量里用提升字段。
	newAuth := func(uid string) *xhbridge.Auth {
		a := &xhbridge.Auth{}
		a.UID = uid
		return a
	}

	ctx, ui := reqlog.WithUpstreamInfo(context.Background())
	XhxworkObserveAccount(ctx, newAuth("uid-direct"))
	if ui.Label != "account #0" {
		t.Fatalf("upstream label = %q, want account #0", ui.Label)
	}
	if ui.Exit != "direct" {
		t.Fatalf("exit = %q, want direct", ui.Exit)
	}

	XhxworkObserveAccount(context.Background(), newAuth("uid-direct"))
	XhxworkObserveAccount(context.Background(), nil)
	XhxworkObserveAccount(nil, newAuth("uid-direct"))
	XhxworkObserveAccount(ctx, &xhbridge.Auth{})
}
