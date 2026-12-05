package xhxwork

import (
	"afree-proxy/internal/exitpool"
)

// rebind 差分改绑核心(照 wb wbRebind 模板)。skipCN=true 时声明国内域的凭据
// 槽位跳过(2026-11-26 用户定:cn 冻结行不参与差分,专属出口不得再分给他人)。
// 调用方必须已持有 XhProxyMu。xhx 无 realm 维度(单站点恒 cn),skipCN 对全部
// 绑定生效与否取决于声明(DeclaredRealm("xhxwork", ""))。
func xhxworkRebindLocked(from, to string, skipCN bool) int {
	n := 0
	for name, b := range XhProxyBindings {
		if skipCN && exitpool.DeclaredRealm("xhxwork", "") == "cn" {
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
		XhProxyBindings[name] = b
	}
	if n > 0 {
		SaveXhProxyBindingsLocked()
	}
	return n
}

// XhxworkRebind 差分改绑(出口死/目标风控时把绑定里的 from 换成 to)。
func XhxworkRebind(from, to string, skipCN bool) int {
	XhProxyMu.Lock()
	defer XhProxyMu.Unlock()
	LoadXhProxyBindingsLocked()
	return xhxworkRebindLocked(from, to, skipCN)
}

// XhxworkRebindMain 只改 Main 槽(定时重排专用,2026-11-26),backup 原样。
func XhxworkRebindMain(ruleKind, from, to string) int {
	if exitpool.DeclaredRealm("xhxwork", "") == "cn" {
		return 0
	}
	XhProxyMu.Lock()
	defer XhProxyMu.Unlock()
	LoadXhProxyBindingsLocked()
	n := 0
	for name, b := range XhProxyBindings {
		if mainSlotMatchXhxwork(b.Main, b.Backup, from, to) {
			b.Main = to
			n++
		}
		XhProxyBindings[name] = b
	}
	if n > 0 {
		SaveXhProxyBindingsLocked()
	}
	return n
}

// mainSlotMatchXhxwork RebindMain 的槽位匹配:主槽命中 from 才替换。与 app 包
// mainSlotMatch 同判据(域包无法 import app,复制同语义)。
func mainSlotMatchXhxwork(main, backup, from, to string) bool {
	// 判据下沉 exitpool.MainSlotMatch（2026-12-06 审计 E2）：旧复制品缺
	// 直连哨兵分支，"排除直连"的强制改绑对本平台静默 no-op。
	return exitpool.MainSlotMatch(main, backup, from, to)
}
