package loomy

import (
	"afree-proxy/internal/exitpool"
)

// egress_binding_rebind.go —— 差分改绑消费面（2026-12-06 抽象重构 B1 收敛）：
// 改绑核心在 exitpool.BindingStore 通用实现。loomy 无 per-凭据域维度，
// skipCN 走 store 的平台声明判据（平台声明 cn 时全部绑定跳过）。

// LoomyRebind 差分改绑(出口死/目标风控时把绑定里的 from 换成 to)。
func LoomyRebind(from, to string, skipCN bool) int {
	return lmBindingStore.Rebind(from, to, skipCN)
}

// LoomyRebindMain 只改 Main 槽(定时重排专用),backup 原样。
func LoomyRebindMain(ruleKind, from, to string) int {
	return lmBindingStore.RebindMain(from, to)
}

// LoomyProxyBindingPairs 适配器消费面:全部非空绑定对(去凭据标识)。
func LoomyProxyBindingPairs() []LoomyProxyBinding {
	return lmBindingStore.Pairs()
}

// LoomyProxyBindingEntry 适配器消费面:带凭据标识与域。exitpool.BindingEntry
// 别名（含 Kind：定时重排按排除规则 kind 过滤 other 子平台聚合）。
type LoomyProxyBindingEntry = exitpool.BindingEntry

func LoomyProxyBindingEntries() []LoomyProxyBindingEntry {
	return lmBindingStore.Entries()
}
