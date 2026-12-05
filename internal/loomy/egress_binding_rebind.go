package loomy

import (
	"afree-proxy/internal/exitpool"
)

// rebind 差分改绑核心(照 wb wbRebind 模板)。skipCN=true 时声明国内域的凭据
// 槽位跳过。loomy 无 realm 维度,skipCN 的生效与否取决于平台声明
// (DeclaredRealm("loomy", ""))。调用方必须已持有 LmProxyMu。
func loomyRebindLocked(from, to string, skipCN bool) int {
	n := 0
	for name, b := range LmProxyBindings {
		if skipCN && exitpool.DeclaredRealm("loomy", "") == "cn" {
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
		LmProxyBindings[name] = b
	}
	if n > 0 {
		SaveLmProxyBindingsLocked()
	}
	return n
}

// LoomyRebind 差分改绑(出口死/目标风控时把绑定里的 from 换成 to)。
func LoomyRebind(from, to string, skipCN bool) int {
	LmProxyMu.Lock()
	defer LmProxyMu.Unlock()
	LoadLmProxyBindingsLocked()
	return loomyRebindLocked(from, to, skipCN)
}

// LoomyRebindMain 只改 Main 槽(定时重排专用),backup 原样。
func LoomyRebindMain(ruleKind, from, to string) int {
	if exitpool.DeclaredRealm("loomy", "") == "cn" {
		return 0
	}
	LmProxyMu.Lock()
	defer LmProxyMu.Unlock()
	LoadLmProxyBindingsLocked()
	n := 0
	for name, b := range LmProxyBindings {
		if mainSlotMatchLoomy(b.Main, b.Backup, from, to) {
			b.Main = to
			n++
		}
		LmProxyBindings[name] = b
	}
	if n > 0 {
		SaveLmProxyBindingsLocked()
	}
	return n
}

// mainSlotMatchLoomy RebindMain 的槽位匹配:主槽命中 from 才替换。与 app 包
// mainSlotMatch 同判据(域包无法 import app,复制同语义)。
func mainSlotMatchLoomy(main, backup, from, to string) bool {
	// 判据下沉 exitpool.MainSlotMatch（2026-12-06 审计 E2）：旧复制品缺
	// 直连哨兵分支，"排除直连"的强制改绑对本平台静默 no-op。
	return exitpool.MainSlotMatch(main, backup, from, to)
}
