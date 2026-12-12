package xhxwork

// log_observe.go —— 统一请求日志的「账号/出口」两列(2026-12-02)。
//
// vendored server 在选号后回调 AfreeAccountObserver(ctx, acct)
// (server/afree_observe.go)；这里把命中的账号与本次出口类型写进 afree
// 请求日志槽位(reqlog.UpstreamInfo)。ctx 来自网关入站请求；面板/定时
// 任务路径没有槽位时 SetUpstream* 内部即 no-op。
//
// 出口列与 XhxworkProxyFor 同口径：隔离开且账号绑定 → main/backup/direct；
// 未绑定/隔离关 → 空(全局池轮转)或 direct(直连)；fail-closed → 空。

import (
	"context"
	"fmt"
	"strings"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/reqlog"

	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

// EnableLogObserver 装配统一请求日志观测(vendored 选号回调)。
func EnableLogObserver() {
	xhbridge.SetAfreeAccountObserver(XhxworkObserveAccount)
}

// XhxworkObserveAccount server.AfreeAccountObserver 的实现。
func XhxworkObserveAccount(ctx context.Context, a *xhbridge.Auth) {
	if ctx == nil || a == nil {
		return
	}
	uid := strings.TrimSpace(a.UID)
	if uid == "" {
		return
	}
	reqlog.SetUpstreamInfo(ctx, XhxworkUpstreamLabel(uid))
	reqlog.SetUpstreamExit(ctx, XhxworkExitType(a))
}

// XhxworkUpstreamLabel 日志「账号/Key」列：与面板 # 列同序号的 account #N
// (面板按 displayOrder 意志序渲染，这里同一口径；0 = 账号已不在池中)。
// 2026-12-13 修：此前按 Pool.List() 的 uid 升序，拖拽排序后与面板序号错位。
func XhxworkUpstreamLabel(uid string) string {
	uid = strings.TrimSpace(uid)
	n := 0
	if s := Current(); s != nil && s.Pool != nil {
		list := s.Pool.List()
		ids := make([]string, len(list))
		for i, st := range list {
			ids[i] = st.UID
		}
		for i, id := range kit.RankIDs(DisplayOrder(), ids) {
			if id == uid {
				n = i + 1
				break
			}
		}
	}
	return fmt.Sprintf("account #%d", n)
}

// XhxworkExitType 判定出口类型。只读配置，不走 XhxworkProxyFor：
// 后者对未绑定账号会推进全局池轮转计数，请求前多调一次会让池只用到一半出口。
func XhxworkExitType(a *xhbridge.Auth) string {
	if a != nil && exitpool.IsolationEnabled() {
		if uid := strings.TrimSpace(a.UID); uid != "" {
			b, bound := xhBindingStore.Snapshot()[uid]
			if bound && (b.Main != "" || b.Backup != "") {
				url, _, ok := exitpool.PickBoundProxyFor(exitpool.KindXhxwork, b.Main, b.Backup)
				if !ok {
					return "" // fail-closed：绑定出口全不可用
				}
				return exitpool.ProxyExitType(url, b.Main, b.Backup, true)
			}
		}
	}
	return logGlobalExitType(UseProxies())
}

// logGlobalExitType 未绑定/隔离关的出口类型：走池且池非空 → 空(池轮转)，
// 否则 direct(直连)。
func logGlobalExitType(useProxies *bool) string {
	if useProxies != nil && !*useProxies {
		return "direct"
	}
	if p := exitpool.GetPool(); p == nil || len(p.Proxies) == 0 {
		return "direct"
	}
	return ""
}
