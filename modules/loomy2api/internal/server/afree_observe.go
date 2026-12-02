package server

// afree_observe.go —— 宿主观测钩子(afree 注入,2026-12-02;由
// scripts/vendor_misakano_panels.py 生成,re-vendor 重建)。
// 每次选中账号、出站之前回调;宿主据此填统一请求日志的「账号/出口」两列。
// nil = 上游原样行为。

import (
	"context"

	"github.com/misakano7545/loomy2api-panel/internal/pool"
)

// AfreeAccountObserver 选号后回调(宿主实现,ctx 携带请求日志槽位)。
var AfreeAccountObserver func(ctx context.Context, name string)

// SetAfreeAccountObserver 宿主装配点注入。
func SetAfreeAccountObserver(f func(ctx context.Context, name string)) {
	AfreeAccountObserver = f
}

// observeAccount 选号后回报宿主(统一请求日志的账号/出口列)。
func observeAccount(ctx context.Context, a *pool.Account) {
	if AfreeAccountObserver != nil && a != nil {
		AfreeAccountObserver(ctx, a.Name)
	}
}
