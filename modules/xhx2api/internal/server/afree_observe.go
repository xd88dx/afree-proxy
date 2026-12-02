package server

// afree_observe.go —— 宿主观测钩子(afree 注入,2026-12-02;由
// scripts/vendor_misakano_panels.py 生成,re-vendor 重建)。
// 每次选中账号、出站之前回调;宿主据此填统一请求日志的「账号/出口」两列。
// nil = 上游原样行为。

import (
	"context"

	"github.com/misakano7545/xiaohuanxiong2api-panel/internal/auth"
)

// AfreeAccountObserver 选号后回调(宿主实现,ctx 携带请求日志槽位)。
var AfreeAccountObserver func(ctx context.Context, a *auth.Auth)

// SetAfreeAccountObserver 宿主装配点注入。
func SetAfreeAccountObserver(f func(ctx context.Context, a *auth.Auth)) {
	AfreeAccountObserver = f
}
