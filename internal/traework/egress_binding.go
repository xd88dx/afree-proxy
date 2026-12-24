package traework

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"

	twbridge "traework2api"
)

// egress_binding.go —— TraeWork per-账号出口绑定(2026-12-02 L2)。存取/校验/
// 差分改绑的通用面已收敛到 exitpool.BindingStore（2026-12-06 抽象重构 B1，
// 与 xhxwork/loomy 同源）；本文件只剩平台胶水：意志文件 bindings 段读写
//（twCfg 结构与锁）、GlobalExit 的 UseProxies 开关、vendored client.ProxyFor
// /EgressRT 的 *Auth 形态适配。绑定语义与 wb 模板完全一致（主优先备兜底，
// 双不可用 fail-closed）。

// TraeworkProxyBinding 出口绑定（值语义与 wb 一致）。exitpool.Binding 别名：
// 存取/校验/改绑通用面在 store。
type TraeworkProxyBinding = exitpool.Binding

// twBindingStore per-账号绑定表容器。reloadPerOp=true：文件=事实源，备份导入
// 直写 trae-config.json 的 bindings 段靠每次操作前重载生效（wb 的 load-once
// latch 是真差异，不随本收敛改变）。
var twBindingStore = exitpool.NewBindingStore(exitpool.KindTraework, true, loadTwBindings, saveTwBindings, TraeworkGlobalExit)

func init() { twBindingStore.SetRealmFn(twRealmOf) }

// loadTwBindings 意志文件 bindings 段 → 副本（store 回调；map 引用不逃逸出
// Use 回调——并发 Mutate 原位改写 bindings 表）。
func loadTwBindings() map[string]exitpool.Binding {
	out := make(map[string]exitpool.Binding, 8)
	twStore.Use(func(c *twConfigData) {
		for uid, b := range c.Bindings {
			out[uid] = exitpool.Binding{Main: b.Main, Backup: b.Backup}
		}
	})
	return out
}

// saveTwBindings 绑定表 → 意志文件 bindings 段（store 回调）。
func saveTwBindings(m map[string]exitpool.Binding) {
	twStore.Mutate(func(c *twConfigData) {
		cp := make(map[string]TraeworkProxyBinding, len(m))
		for uid, b := range m {
			cp[uid] = TraeworkProxyBinding{Main: b.Main, Backup: b.Backup}
		}
		c.Bindings = cp
	})
}

// TraeworkGlobalExit 未绑定身份的平台级出口(与未绑定路径的共享动态出口同语义):
// 走池开关关 = 直连(DISABLE_DIRECT 时不放行);开 = 池轮转,全冷却 fail-closed。
func TraeworkGlobalExit() (string, bool) {
	if v := UseProxies(); v != nil && !*v {
		if kit.DisableDirect() {
			return "", false
		}
		return "", true
	}
	url, _, ok := exitpool.UpstreamForKind(exitpool.KindTraework)
	if !ok {
		return "", false
	}
	if url == "" && kit.DisableDirect() {
		return "", false
	}
	return url, true
}

// TraeworkProxyFor 是 vendored client.ProxyFor 的 URL 形态实现(供面板/排障复用)。
func TraeworkProxyFor(a *twbridge.Auth) (string, bool) {
	if a == nil {
		return TraeworkGlobalExit()
	}
	return twBindingStore.ProxyForURL(a.UID)
}

// SetRecordProxy app 装配点注入(internal/app/traework_egress.go)。
func SetRecordProxy(f func(kind, url string, ok bool, err error, hsMs int64)) {
	twBindingStore.SetRecordFn(f)
}

// SetEgressWrapKeyed app 装配点注入（2026-12-12 出口分桶修复）：绑定 RT
// 按真实出口 Key 分桶限流（与平台级同一 Limiter 实例）。
func SetEgressWrapKeyed(wrap func(key string, tr http.RoundTripper) http.RoundTripper) {
	twBindingStore.SetEgressWrapKeyed(wrap)
}

// SetEgressWrap app 装配点注入：绑定 RT 外包聚合限流（与平台级同一 Limiter）。
func SetEgressWrap(wrap func(tr http.RoundTripper) http.RoundTripper) {
	twBindingStore.SetEgressWrap(wrap)
}

// SetBindingRTFactory app 装配点注入：绑定出口 Transport 工厂（2026-12-20 审计
// 续修）。注入 vendor wire 工厂后，绑定路径与平台级共用同一线上报文形态；
// nil = 回落 exitpool Chrome h1 缓存 transport。
func SetBindingRTFactory(f func(proxyURL string, direct bool) http.RoundTripper) {
	twBindingStore.SetRTFactory(f)
}

// TraeworkEgressRT vendored client.ProxyFor 的实现(返回 RoundTripper 形态)：
// 绑定 URL → 缓存 transport+观测；未绑定/隔离关 → (nil,true) 回落平台级；
// direct 哨兵 → 真直连 RT(DISABLE_DIRECT 时不放行)；双不可用 → (nil,false)。
func TraeworkEgressRT(a *twbridge.Auth) (http.RoundTripper, bool) {
	if a == nil {
		return twBindingStore.EgressRT("")
	}
	return twBindingStore.EgressRT(a.UID)
}

// SetTraeworkProxyBinding 设置/清除单个账号的绑定(main/backup 空串对 = 清除)。
func SetTraeworkProxyBinding(uid, main, backup string) error {
	uid = strings.TrimSpace(uid)
	if uid == "" {
		return fmt.Errorf("uid is required")
	}
	return twBindingStore.Set(uid, main, backup)
}

// TraeworkProxyBindingsSnapshot 返回当前绑定表副本(面板行渲染)。
func TraeworkProxyBindingsSnapshot() map[string]TraeworkProxyBinding {
	return twBindingStore.Snapshot()
}

// ClearAllTraeworkProxyBindings 清空全部绑定(面板「清空代理」),返回清除条数。
func ClearAllTraeworkProxyBindings() int {
	return twBindingStore.ClearAll()
}

// ReloadBindings 绑定段热重载（2026-12-24 主备同步）：同步脚本把新
// trae-config.json 原子写到本机后调用。绑定住 trae-config.json 的 bindings 段，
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
		return 0, fmt.Errorf("traework reload bindings: read %s: %w", XConfigPath(), err)
	}
	if err == nil {
		var probe struct {
			Bindings map[string]exitpool.Binding `json:"bindings"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return 0, fmt.Errorf("traework reload bindings: invalid trae-config.json: %w", err)
		}
	}
	ReloadXConfig()
	return len(TraeworkProxyBindingsSnapshot()), nil
}
