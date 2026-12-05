package traework

import (
	"afree-proxy/internal/exitpool"
)

// rebind 差分改绑核心(照 wb wbRebind 模板)。skipCN=true 时声明国内域的凭据
// 槽位跳过(2026-11-26 用户定:cn 冻结行不参与差分,专属出口不得再分给他人)。
// 调用方必须已持有 TwProxyMu。
func traeworkRebindLocked(from, to string, skipCN bool) int {
	n := 0
	for uid, b := range TwProxyBindings {
		if skipCN && exitpool.DeclaredRealm("traework", twRealmOf(uid)) == "cn" {
			continue
		}
		if b.Main != "" && exitpool.SameAlias(b.Main, from) {
			b.Main = to
			n++
		}
		if b.Backup != "" && exitpool.SameAlias(b.Backup, from) {
			b.Backup = to
			n++
		}
		TwProxyBindings[uid] = b
	}
	if n > 0 {
		SaveTwProxyBindingsLocked()
	}
	return n
}

// twRealmOf 凭据原始区域(auth.Realm,cn/intl;池查询失败按空域——宁可不跳过
// 不误跳过)。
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

// TraeworkRebind 差分改绑(出口死/目标风控时把绑定里的 from 换成 to)。
// skipCN=true 声明国内域跳过。
func TraeworkRebind(from, to string, skipCN bool) int {
	TwProxyMu.Lock()
	defer TwProxyMu.Unlock()
	LoadTwProxyBindingsLocked()
	return traeworkRebindLocked(from, to, skipCN)
}

// TraeworkRebindMain 只改 Main 槽(定时重排专用,2026-11-26),backup 原样。
// 平台声明国内域时全部账号不参与(cn 冻结与 Rebind 同口径)。
func TraeworkRebindMain(ruleKind, from, to string) int {
	if exitpool.DeclaredRealm("traework", "") == "cn" {
		return 0
	}
	TwProxyMu.Lock()
	defer TwProxyMu.Unlock()
	LoadTwProxyBindingsLocked()
	n := 0
	for uid, b := range TwProxyBindings {
		if exitpool.DeclaredRealm("traework", twRealmOf(uid)) == "cn" {
			continue
		}
		if mainSlotMatchTraework(b.Main, b.Backup, from, to) {
			b.Main = to
			n++
		}
		TwProxyBindings[uid] = b
	}
	if n > 0 {
		SaveTwProxyBindingsLocked()
	}
	return n
}

// mainSlotMatchTraework RebindMain 的槽位匹配:主槽命中 from 才替换(2026-11-26
// 修——此前同代理出现在主/备双槽时按次序误改备槽)。与 app 包 mainSlotMatch
// 同判据(域包无法 import app,复制同语义)。
func mainSlotMatchTraework(main, backup, from, to string) bool {
	// 判据下沉 exitpool.MainSlotMatch（2026-12-06 审计 E2）：旧复制品缺
	// 直连哨兵分支，"排除直连"的强制改绑对本平台静默 no-op。
	return exitpool.MainSlotMatch(main, backup, from, to)
}

// TraeworkProxyBindingPairs 适配器消费面:全部非空绑定对(去凭据标识)。
func TraeworkProxyBindingPairs() []TraeworkProxyBinding {
	TwProxyMu.Lock()
	defer TwProxyMu.Unlock()
	LoadTwProxyBindingsLocked()
	var out []TraeworkProxyBinding
	for _, b := range TwProxyBindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, b)
		}
	}
	return out
}

// TraeworkProxyBindingEntries 适配器消费面:带凭据标识与域。
type TraeworkProxyBindingEntry struct {
	Key          string
	Main, Backup string
	Realm        string
}

func TraeworkProxyBindingEntries() []TraeworkProxyBindingEntry {
	TwProxyMu.Lock()
	defer TwProxyMu.Unlock()
	LoadTwProxyBindingsLocked()
	var out []TraeworkProxyBindingEntry
	for uid, b := range TwProxyBindings {
		if b.Main == "" && b.Backup == "" {
			continue
		}
		out = append(out, TraeworkProxyBindingEntry{
			Key: uid, Main: b.Main, Backup: b.Backup,
			Realm: exitpool.DeclaredRealm("traework", twRealmOf(uid)),
		})
	}
	return out
}
