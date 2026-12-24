package loomy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
)

// egress_binding.go —— Loomy per-账号出口绑定(2026-12-02 L2c)。存取/校验/
// 差分改绑的通用面已收敛到 exitpool.BindingStore（2026-12-06 抽象重构 B1，
// 与 traework/xhxwork 同源）；本文件只剩平台胶水：意志文件 bindings 段读写
//（lmCfg 结构与锁）、GlobalExit 的 UseProxies 开关、vendored EgressRTHook 的
// name 形态适配，以及 loomy 独有的账号服务出站兜底（loomyAccountRT）。绑定
// 语义与 wb 模板完全一致（主优先备兜底，双不可用 fail-closed）。loomy 无
// per-凭据域维度，store 的 realmFn 留空。

// LoomyProxyBinding 出口绑定（值语义与 wb 一致）。exitpool.Binding 别名。
type LoomyProxyBinding = exitpool.Binding

// lmBindingStore per-账号绑定表容器（reloadPerOp=true：文件=事实源）。
var lmBindingStore = exitpool.NewBindingStore(exitpool.KindLoomy, true, loadLmBindings, saveLmBindings, LoomyGlobalExit)

func loadLmBindings() map[string]exitpool.Binding {
	out := make(map[string]exitpool.Binding, 8)
	lmStore.Use(func(c *lmConfigData) {
		for id, b := range c.Bindings {
			out[id] = exitpool.Binding{Main: b.Main, Backup: b.Backup}
		}
	})
	return out
}

// saveLmBindings 绑定表 → 意志文件 bindings 段（store 回调）。
func saveLmBindings(m map[string]exitpool.Binding) {
	lmStore.Mutate(func(c *lmConfigData) {
		cp := make(map[string]LoomyProxyBinding, len(m))
		for id, b := range m {
			cp[id] = LoomyProxyBinding{Main: b.Main, Backup: b.Backup}
		}
		c.Bindings = cp
	})
}

// LoomyGlobalExit 未绑定身份的平台级出口(与共享动态出口同语义)。
func LoomyGlobalExit() (string, bool) {
	if v := UseProxies(); v != nil && !*v {
		if kit.DisableDirect() {
			return "", false
		}
		return "", true
	}
	url, _, ok := exitpool.UpstreamForKind(exitpool.KindLoomy)
	if !ok {
		return "", false
	}
	if url == "" && kit.DisableDirect() {
		return "", false
	}
	return url, true
}

// loomyAccountRT 账号服务（登录/短信/用户信息）的出站 Transport 兜底：域包
// Start 时的初装值（DISABLE_DIRECT 下 fail-closed 而非静默直连）。生产路径
// 由 app 层 applyLoomyEgress 在 Start 之后整体覆盖为平台级动态出口
// （egressRoundTripper，同语义）——此兜底仅在 app 未接管时生效。loomy 独有
// （vendored account.Client 直连账号服务，tw/xh 无此面）。
type loomyAccountRT struct{}

func (loomyAccountRT) RoundTrip(req *http.Request) (*http.Response, error) {
	url, ok := LoomyGlobalExit()
	if !ok {
		return nil, fmt.Errorf("loomy 账号服务：DISABLE_DIRECT 下无可用出口（账号/出口池均不可用）")
	}
	tr := http.DefaultTransport
	if url != "" {
		tr = exitpool.ClientForProfile(url, exitpool.ProfileChrome).Transport
	}
	return tr.RoundTrip(req)
}

// LoomyProxyFor 按账号名解析出口 URL(面板/排障复用)。name 形态（vendored
// EgressRTHook 按账号名回调），与 tw/xh 的 *Auth 形态是 vendor 真差异。
func LoomyProxyFor(name string) (string, bool) {
	return lmBindingStore.ProxyForURL(name)
}

// SetRecordProxyLm app 装配点注入(internal/app/traework_egress.go)。
func SetRecordProxyLm(f func(kind, url string, ok bool, err error, hsMs int64)) {
	lmBindingStore.SetRecordFn(f)
}

// LoomyEgressRT vendored server.EgressRTHook 的实现(按账号名返回 RT)：
// 绑定 URL → 缓存 transport+观测；未绑定/隔离关 → (nil,true) 回落平台级；
// direct 哨兵 → 真直连 RT(DISABLE_DIRECT 时不放行)；双不可用 → (nil,false)。
func LoomyEgressRT(name string) (http.RoundTripper, bool) {
	return lmBindingStore.EgressRT(name)
}

// SetLoomyProxyBinding 设置/清除单个账号的绑定(main/backup 空串对 = 清除)。
func SetLoomyProxyBinding(name, main, backup string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name is required")
	}
	return lmBindingStore.Set(name, main, backup)
}

// LoomyProxyBindingsSnapshot 返回当前绑定表副本(面板行渲染)。
func LoomyProxyBindingsSnapshot() map[string]LoomyProxyBinding {
	return lmBindingStore.Snapshot()
}

// ClearAllLoomyProxyBindings 清空全部绑定,返回清除条数。
func ClearAllLoomyProxyBindings() int {
	return lmBindingStore.ClearAll()
}

// ReloadBindings 绑定段热重载（2026-12-24 主备同步）：同步脚本把新
// loomy-config.json 原子写到本机后调用。绑定住 loomy-config.json 的 bindings 段，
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
		return 0, fmt.Errorf("loomy reload bindings: read %s: %w", XConfigPath(), err)
	}
	if err == nil {
		var probe struct {
			Bindings map[string]exitpool.Binding `json:"bindings"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return 0, fmt.Errorf("loomy reload bindings: invalid loomy-config.json: %w", err)
		}
	}
	ReloadXConfig()
	return len(LoomyProxyBindingsSnapshot()), nil
}
