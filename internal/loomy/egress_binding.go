package loomy

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
)

// egress_binding.go —— Loomy per-账号出口绑定(2026-12-02 L2c,照 wb 的
// workbuddy_proxy.go 模板):绑定存顶层 loomy-config.json 的 bindings 段;
// LoomyEgressRT 是 vendored server.EgressRTHook 的实现(按账号名返回
// RoundTripper;vendor chat 出站按账号钉定;tr=nil 回落共享动态出口 = 平台级走池)。
//
// 语义与 wb 完全同款:
//   - 隔离关闭:忽略绑定,走平台级走池开关(关=直连;DISABLE_DIRECT 放行闸)。
//   - 隔离开启且账号有绑定:主代理优先、备用代理兜底,双不可用 fail-closed。
//   - 隔离开启且账号未绑定:沿用平台级走池开关(不是永久直连)。

// LoomyProxyBinding 是 Loomy 账号的出口绑定。值语义与 wb 一致:主优先、备兜底;
// 两者都不可用 = 该账号本次请求直接失败。空绑定 = 未分配(平台级走池)。
type LoomyProxyBinding struct {
	Main   string `json:"main,omitempty"`
	Backup string `json:"backup,omitempty"`
}

var (
	LmProxyMu       sync.Mutex
	LmProxyBindings map[string]LoomyProxyBinding
)

// LoadLmProxyBindingsLocked 从顶层意志文件的 bindings 段载入。调用方必须持有
// LmProxyMu。
func LoadLmProxyBindingsLocked() {
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	LmProxyBindings = map[string]LoomyProxyBinding{}
	for name, b := range lmCfg.Bindings {
		LmProxyBindings[name] = b
	}
}

// SaveLmProxyBindingsLocked 只覆盖意志文件的 bindings 段。调用方必须持有
// LmProxyMu。
func SaveLmProxyBindingsLocked() {
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	cp := make(map[string]LoomyProxyBinding, len(LmProxyBindings))
	for name, b := range LmProxyBindings {
		cp[name] = b
	}
	lmCfg.Bindings = cp
	saveLmConfigLocked()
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
// （egressRoundTripper，同语义）——此兜底仅在 app 未接管时生效。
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

// LoomyProxyFor 按账号名解析出口 URL(面板/排障复用)。
func LoomyProxyFor(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return LoomyGlobalExit()
	}
	if !exitpool.IsolationEnabled() {
		return LoomyGlobalExit()
	}

	LmProxyMu.Lock()
	LoadLmProxyBindingsLocked()
	b, bound := LmProxyBindings[name]
	LmProxyMu.Unlock()

	if !bound || (b.Main == "" && b.Backup == "") {
		return LoomyGlobalExit()
	}
	url, _, usable := exitpool.PickBoundProxyFor(exitpool.KindLoomy, b.Main, b.Backup)
	return url, usable
}

// observedRT 绑定出口的成败观测(与平台级 egressRoundTripper 同口径)。直连不观测。
type lmObservedRT struct {
	url string
	tr  http.RoundTripper
}

func (o lmObservedRT) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := o.tr.RoundTrip(req)
	if o.url != "" && recordProxyFromLm != nil {
		recordProxyFromLm(exitpool.KindLoomy, o.url, err == nil, err, time.Since(start).Milliseconds())
	}
	// 绑定路径响应解压（2026-12-06 审计 M3，traework 同款）：vendor 显式声明
	// Accept-Encoding（指纹），Go 关闭自动解压；kit.DecodeResponse 未知编码
	// fail-open，失败原样放行。
	if resp != nil {
		_ = kit.DecodeResponse(resp)
	}
	return resp, err
}

// recordProxyFromLm app 层注入的观测入口(exitpool.RecordProxyOutcome 别名在
// app 包;域包经此钩子解耦)。装配根注入,未注入 = 不观测。
var recordProxyFromLm func(kind, url string, ok bool, err error, hsMs int64)

// SetRecordProxyLm app 装配点注入(internal/app/traework_egress.go)。
func SetRecordProxyLm(f func(kind, url string, ok bool, err error, hsMs int64)) {
	recordProxyFromLm = f
}

// LoomyEgressRT vendored server.EgressRTHook 的实现(按账号名返回 RT)。
//   - ok=false:绑定出口全不可用,fail-closed(vendor chat 出站报错换账号)。
//   - tr=nil:未绑定/隔离关 → 回落共享动态出口(平台级走池,vendor 原行为)。
//   - tr!=nil:绑定出口(exitpool 缓存 transport + 平台健康观测);
//     direct 哨兵 → 真直连 RT(DISABLE_DIRECT 时不放行)。
func LoomyEgressRT(name string) (http.RoundTripper, bool) {
	url, ok := LoomyProxyFor(name)
	if !ok {
		return nil, false
	}
	if url == "" {
		// 直连两种来源:未绑定(平台级直连,回落共享动态出口)或绑定 direct 哨兵
		// (真直连,不走池)。
		if !exitpool.IsolationEnabled() {
			return nil, true
		}
		LmProxyMu.Lock()
		LoadLmProxyBindingsLocked()
		b, bound := LmProxyBindings[strings.TrimSpace(name)]
		LmProxyMu.Unlock()
		if !bound || b.Main == "" {
			return nil, true
		}
		if kit.DisableDirect() {
			return nil, false
		}
		return lmDirectRoundTripper{}, true
	}
	tr := exitpool.ClientForProfile(url, exitpool.ProfileChrome).Transport
	if recordProxyFromLm == nil {
		return tr, true
	}
	return lmObservedRT{url: url, tr: tr}, true
}

// lmDirectRoundTripper 绑定 direct 哨兵的真直连(默认 Transport)。
type lmDirectRoundTripper struct{}

func (lmDirectRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return http.DefaultTransport.RoundTrip(req)
}

// SetLoomyProxyBinding 设置/清除单个账号的绑定(main/backup 空串对 = 清除)。
func SetLoomyProxyBinding(name, main, backup string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name is required")
	}
	main = strings.TrimSpace(main)
	backup = strings.TrimSpace(backup)
	LmProxyMu.Lock()
	defer LmProxyMu.Unlock()
	LoadLmProxyBindingsLocked()
	backup = exitpool.ResolveBackupSlot(backup, LmProxyBindings[name].Backup)
	if err := exitpool.ValidateBinding(main, backup); err != nil {
		return err
	}
	if main == "" && backup == "" {
		delete(LmProxyBindings, name)
	} else {
		LmProxyBindings[name] = LoomyProxyBinding{Main: main, Backup: backup}
	}
	SaveLmProxyBindingsLocked()
	return nil
}

// LoomyProxyBindingsSnapshot 返回当前绑定表副本(面板行渲染)。
func LoomyProxyBindingsSnapshot() map[string]LoomyProxyBinding {
	LmProxyMu.Lock()
	defer LmProxyMu.Unlock()
	LoadLmProxyBindingsLocked()
	out := make(map[string]LoomyProxyBinding, len(LmProxyBindings))
	for name, b := range LmProxyBindings {
		out[name] = b
	}
	return out
}

// ClearAllLoomyProxyBindings 清空全部绑定,返回清除条数。
func ClearAllLoomyProxyBindings() int {
	LmProxyMu.Lock()
	defer LmProxyMu.Unlock()
	LoadLmProxyBindingsLocked()
	n := len(LmProxyBindings)
	LmProxyBindings = map[string]LoomyProxyBinding{}
	SaveLmProxyBindingsLocked()
	return n
}

// LoomyProxyBindingPairs 适配器消费面:全部非空绑定对。
func LoomyProxyBindingPairs() []LoomyProxyBinding {
	LmProxyMu.Lock()
	defer LmProxyMu.Unlock()
	LoadLmProxyBindingsLocked()
	var out []LoomyProxyBinding
	for _, b := range LmProxyBindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, b)
		}
	}
	return out
}

// LoomyProxyBindingEntry 适配器消费面:带凭据标识与域。
type LoomyProxyBindingEntry struct {
	Key          string
	Main, Backup string
	Realm        string
}

// LoomyProxyBindingEntries 适配器消费面:带凭据标识与域(loomy 无 realm,空域)。
func LoomyProxyBindingEntries() []LoomyProxyBindingEntry {
	LmProxyMu.Lock()
	defer LmProxyMu.Unlock()
	LoadLmProxyBindingsLocked()
	var out []LoomyProxyBindingEntry
	for name, b := range LmProxyBindings {
		if b.Main == "" && b.Backup == "" {
			continue
		}
		out = append(out, LoomyProxyBindingEntry{
			Key: name, Main: b.Main, Backup: b.Backup,
			Realm: exitpool.DeclaredRealm("loomy", ""),
		})
	}
	return out
}
