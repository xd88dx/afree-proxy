package xhxwork

import (
	"fmt"
	"net/http"
	"strings"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"

	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

// egress_binding.go —— XhxWork per-账号出口绑定(2026-12-02 L2)。存取/校验/
// 差分改绑的通用面已收敛到 exitpool.BindingStore（2026-12-06 抽象重构 B1，
// 与 traework/loomy 同源）；本文件只剩平台胶水：意志文件 bindings 段读写
//（xhCfg 结构与锁）、GlobalExit 的 UseProxies 开关、vendored client.ProxyFor
// /EgressRT 的 *Auth 形态适配。绑定语义与 wb 模板完全一致（主优先备兜底，
// 双不可用 fail-closed）。xhx 无 per-凭据域维度（单站点恒 cn），store 的
// realmFn 留空。

// XhxworkProxyBinding 出口绑定（值语义与 wb 一致）。exitpool.Binding 别名。
type XhxworkProxyBinding = exitpool.Binding

// xhBindingStore per-账号绑定表容器（reloadPerOp=true：文件=事实源）。
var xhBindingStore = exitpool.NewBindingStore(exitpool.KindXhxwork, true, loadXhBindings, saveXhBindings, XhxworkGlobalExit)

// loadXhBindings 意志文件 bindings 段 → 副本（store 回调；自带 cfg 锁）。
func loadXhBindings() map[string]exitpool.Binding {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	out := make(map[string]exitpool.Binding, len(xhCfg.Bindings))
	for uid, b := range xhCfg.Bindings {
		out[uid] = exitpool.Binding{Main: b.Main, Backup: b.Backup}
	}
	return out
}

// saveXhBindings 绑定表 → 意志文件 bindings 段（store 回调）。
func saveXhBindings(m map[string]exitpool.Binding) {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	cp := make(map[string]XhxworkProxyBinding, len(m))
	for uid, b := range m {
		cp[uid] = XhxworkProxyBinding{Main: b.Main, Backup: b.Backup}
	}
	xhCfg.Bindings = cp
	saveXhConfigLocked()
}

// XhxworkGlobalExit 未绑定身份的平台级出口(与未绑定路径的共享动态出口同语义):
// 走池开关关 = 直连(DISABLE_DIRECT 时不放行);开 = 池轮转,全冷却 fail-closed。
func XhxworkGlobalExit() (string, bool) {
	if v := UseProxies(); v != nil && !*v {
		if kit.DisableDirect() {
			return "", false
		}
		return "", true
	}
	url, _, ok := exitpool.UpstreamForKind(exitpool.KindXhxwork)
	if !ok {
		return "", false
	}
	if url == "" && kit.DisableDirect() {
		return "", false
	}
	return url, true
}

// XhxworkProxyFor 是 vendored client.ProxyFor 的 URL 形态实现(供面板/排障复用)。
func XhxworkProxyFor(a *xhbridge.Auth) (string, bool) {
	if a == nil {
		return XhxworkGlobalExit()
	}
	return xhBindingStore.ProxyForURL(a.UID)
}

// SetRecordProxyXhx app 装配点注入(internal/app/traework_egress.go)。
func SetRecordProxyXhx(f func(kind, url string, ok bool, err error, hsMs int64)) {
	xhBindingStore.SetRecordFn(f)
}

// XhxworkEgressRT vendored client.ProxyFor 的实现(返回 RoundTripper 形态)：
// 绑定 URL → 缓存 transport+观测；未绑定/隔离关 → (nil,true) 回落平台级；
// direct 哨兵 → 真直连 RT(DISABLE_DIRECT 时不放行)；双不可用 → (nil,false)。
func XhxworkEgressRT(a *xhbridge.Auth) (http.RoundTripper, bool) {
	if a == nil {
		return xhBindingStore.EgressRT("")
	}
	return xhBindingStore.EgressRT(a.UID)
}

// SetXhxworkProxyBinding 设置/清除单个账号的绑定(main/backup 空串对 = 清除)。
func SetXhxworkProxyBinding(uid, main, backup string) error {
	uid = strings.TrimSpace(uid)
	if uid == "" {
		return fmt.Errorf("uid is required")
	}
	return xhBindingStore.Set(uid, main, backup)
}

// XhxworkProxyBindingsSnapshot 返回当前绑定表副本(面板行渲染)。
func XhxworkProxyBindingsSnapshot() map[string]XhxworkProxyBinding {
	return xhBindingStore.Snapshot()
}

// ClearAllXhxworkProxyBindings 清空全部绑定(面板「清空代理」),返回清除条数。
func ClearAllXhxworkProxyBindings() int {
	return xhBindingStore.ClearAll()
}
