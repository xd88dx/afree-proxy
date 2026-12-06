package xhxwork

import (
	"afree-proxy/internal/exitpool"
)

// egress_binding_rebind.go —— 差分改绑消费面（2026-12-06 抽象重构 B1 收敛）：
// 改绑核心在 exitpool.BindingStore 通用实现。xhx 无 per-凭据域维度（单站点
// 恒 cn），skipCN 走 store 的平台声明判据（平台声明 cn 时全部绑定跳过）。

// XhxworkRebind 差分改绑(出口死/目标风控时把绑定里的 from 换成 to)。
func XhxworkRebind(from, to string, skipCN bool) int {
	return xhBindingStore.Rebind(from, to, skipCN)
}

// XhxworkRebindMain 只改 Main 槽(定时重排专用,2026-11-26),backup 原样。
func XhxworkRebindMain(ruleKind, from, to string) int {
	return xhBindingStore.RebindMain(from, to)
}

// XhxworkProxyBindingPairs 适配器消费面:全部非空绑定对(去凭据标识)。
func XhxworkProxyBindingPairs() []XhxworkProxyBinding {
	return xhBindingStore.Pairs()
}

// XhxworkProxyBindingEntry 适配器消费面:带凭据标识与域。exitpool.BindingEntry
// 别名（含 Kind：定时重排按排除规则 kind 过滤 other 子平台聚合）。
type XhxworkProxyBindingEntry = exitpool.BindingEntry

func XhxworkProxyBindingEntries() []XhxworkProxyBindingEntry {
	return xhBindingStore.Entries()
}
