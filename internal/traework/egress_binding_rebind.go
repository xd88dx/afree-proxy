package traework

import (
	"afree-proxy/internal/exitpool"
)

// egress_binding_rebind.go —— 差分改绑消费面（2026-12-06 抽象重构 B1 收敛）：
// 改绑核心（Rebind/RebindMain/Pairs/Entries）在 exitpool.BindingStore 通用
// 实现，本文件只剩 traework 特有的 per-凭据域查询（twRealmOf，auth.Realm
// cn/intl）与导出包装。

// twRealmOf 凭据原始区域(auth.Realm,cn/intl;池查询失败按空域——宁可不跳过
// 不误跳过)。store 的差分 cn 冻结跳过与 Entries 域标注经 init 接入。
func twRealmOf(uid string) string {
	s := Current()
	if s == nil || s.Pool == nil {
		return ""
	}
	if a := s.Pool.AuthByUID(uid); a != nil {
		return a.Realm()
	}
	return ""
}

func init() { twBindingStore.SetRealmFn(twRealmOf) }

// TraeworkRebind 差分改绑(出口死/目标风控时把绑定里的 from 换成 to)。
// skipCN=true 声明国内域跳过。
func TraeworkRebind(from, to string, skipCN bool) int {
	return twBindingStore.Rebind(from, to, skipCN)
}

// TraeworkRebindMain 只改 Main 槽(定时重排专用,2026-11-26),backup 原样。
// 平台声明国内域时全部账号不参与(cn 冻结与 Rebind 同口径)。ruleKind 参数
// 保留适配器签名（实现不按 ruleKind 分支——traework 单排除规则 kind）。
func TraeworkRebindMain(ruleKind, from, to string) int {
	return twBindingStore.RebindMain(from, to)
}

// TraeworkProxyBindingPairs 适配器消费面:全部非空绑定对(去凭据标识)。
func TraeworkProxyBindingPairs() []TraeworkProxyBinding {
	return twBindingStore.Pairs()
}

// TraeworkProxyBindingEntry 适配器消费面:带凭据标识与域。exitpool.BindingEntry
// 别名（含 Kind：定时重排按排除规则 kind 过滤 other 子平台聚合）。
type TraeworkProxyBindingEntry = exitpool.BindingEntry

func TraeworkProxyBindingEntries() []TraeworkProxyBindingEntry {
	return twBindingStore.Entries()
}
