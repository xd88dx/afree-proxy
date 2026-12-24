package xhxwork

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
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

func loadXhBindings() map[string]exitpool.Binding {
	out := make(map[string]exitpool.Binding, 8)
	xhStore.Use(func(c *xhxConfigData) {
		for id, b := range c.Bindings {
			out[id] = exitpool.Binding{Main: b.Main, Backup: b.Backup}
		}
	})
	return out
}

// saveXhBindings 绑定表 → 意志文件 bindings 段（store 回调）。
func saveXhBindings(m map[string]exitpool.Binding) {
	xhStore.Mutate(func(c *xhxConfigData) {
		cp := make(map[string]XhxworkProxyBinding, len(m))
		for id, b := range m {
			cp[id] = XhxworkProxyBinding{Main: b.Main, Backup: b.Backup}
		}
		c.Bindings = cp
	})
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

// ReloadBindings 绑定段热重载（2026-12-24 主备同步）：同步脚本把新
// xhx-config.json 原子写到本机后调用。绑定住 xhx-config.json 的 bindings 段，
// BindingStore reloadPerOp=true 每次操作经 loadFn 重读——但 loadFn 读的是
// xconfig 的 latch 内存缓存（internal/xconfig/xconfig.go loadLocked：
// loaded 后直接返回缓存），外部直写文件不会自动生效，必须先
// ReloadXConfig() 丢弃 latch，下一次操作才从文件重建。本函数先校验
// 文件 JSON 与 bindings 段形态，损坏时返回 error 且不丢弃旧缓存
// （旧绑定继续生效）；校验通过后重载并返回当前绑定条数。不落盘、
// 不中断在途请求（已解析出口的请求不受影响，新请求走新绑定）。
func ReloadBindings() (int, error) {
	raw, err := os.ReadFile(XConfigPath())
	if err != nil && !os.IsNotExist(err) {
		return 0, fmt.Errorf("xhxwork reload bindings: read %s: %w", XConfigPath(), err)
	}
	if err == nil {
		var probe struct {
			Bindings map[string]exitpool.Binding `json:"bindings"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return 0, fmt.Errorf("xhxwork reload bindings: invalid xhx-config.json: %w", err)
		}
	}
	ReloadXConfig()
	return len(XhxworkProxyBindingsSnapshot()), nil
}
