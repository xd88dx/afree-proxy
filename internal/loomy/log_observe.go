package loomy

// log_observe.go —— 统一请求日志的「账号/出口」两列(2026-12-02)。
//
// vendored server 在选号后回调 AfreeAccountObserver(ctx, name)
// (server/afree_observe.go；loomy 账号以 name 标识)；这里把命中的账号与
// 本次出口类型写进 afree 请求日志槽位(reqlog.UpstreamInfo)。ctx 来自网关
// 入站请求；面板/定时任务路径没有槽位时 SetUpstream* 内部即 no-op。
//
// 出口列与 LoomyProxyFor 同口径：隔离开且账号绑定 → main/backup/direct；
// 未绑定/隔离关 → 空(全局池轮转)或 direct(直连)；fail-closed → 空。

import (
	"context"
	"strings"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/reqlog"

	lmbridge "github.com/misakano7545/loomy2api-panel"
)

// EnableLogObserver 装配统一请求日志观测(vendored 选号回调)。
func EnableLogObserver() {
	lmbridge.SetAfreeAccountObserver(LoomyObserveAccount)
}

// LoomyObserveAccount server.AfreeAccountObserver 的实现。
func LoomyObserveAccount(ctx context.Context, name string) {
	if ctx == nil {
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	reqlog.SetUpstreamInfo(ctx, LoomyUpstreamLabel(name))
	reqlog.SetUpstreamExit(ctx, LoomyExitType(name))
}

// LoomyUpstreamLabel 日志「账号/Key」列：与面板 # 列同序号的 account #N
// (面板按 displayOrder 意志序渲染，这里同一口径，归一在 kit.AccountLabel；
// 0 = 账号已不在池中)。
func LoomyUpstreamLabel(name string) string {
	name = strings.TrimSpace(name)
	if s := Current(); s != nil && s.Pool != nil {
		all := s.Pool.All()
		ids := make([]string, 0, len(all))
		for _, a := range all {
			if a != nil {
				ids = append(ids, a.Name)
			}
		}
		return kit.AccountLabel(DisplayOrder(), ids, name)
	}
	return "account #0"
}

// LoomyExitType 判定出口类型。只读配置，不走 LoomyProxyFor：
// 后者对未绑定账号会推进全局池轮转计数，请求前多调一次会让池只用到一半出口。
// 判定归一在 exitpool（BoundLogExitType/LogGlobalExitType）。
func LoomyExitType(name string) string {
	if exitpool.IsolationEnabled() {
		if name = strings.TrimSpace(name); name != "" {
			b, bound := lmBindingStore.Snapshot()[name]
			if t, handled := exitpool.BoundLogExitType(exitpool.KindLoomy, b.Main, b.Backup, bound); handled {
				return t
			}
		}
	}
	return exitpool.LogGlobalExitType(UseProxies())
}
