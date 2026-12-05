package xhxwork

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/exitpool"

	"afree-proxy/internal/kit"
	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

// egress_binding.go —— XhxWork per-账号出口绑定(2026-12-02 L2,照 wb 的
// workbuddy_proxy.go 模板):绑定存 xhx-config.json(顶层意志文件)的 bindings 段;
// XhxworkEgressRT 是 vendored client.ProxyFor 的实现(返回 RoundTripper 形态,
// vendor 出站 ChatStream 按账号钉定;tr=nil 回落共享动态出口 = 平台级走池)。
//
// 语义与 wb 完全同款:
//   - 隔离关闭:忽略绑定,走平台级走池开关(关=直连;DISABLE_DIRECT 放行闸)。
//   - 隔离开启且账号有绑定:主代理优先、备用代理兜底,双不可用 fail-closed。
//   - 隔离开启且账号未绑定:沿用平台级走池开关(不是永久直连)。

// XhxworkProxyBinding 是 XhxWork 账号的出口绑定。值语义与 wb 一致:主优先、
// 备兜底;两者都不可用 = 该账号本次请求直接失败(隔离优先),绝不退回直连或
// 其他出口。空绑定 = 未分配(平台级走池)。
type XhxworkProxyBinding struct {
	Main   string `json:"main,omitempty"`
	Backup string `json:"backup,omitempty"`
}

var (
	XhProxyMu       sync.Mutex
	XhProxyBindings map[string]XhxworkProxyBinding
)

// LoadXhProxyBindingsLocked 从顶层意志文件的 bindings 段载入(xhxConfigData
// 经 loadXhConfigLocked 已带 Bindings 字段)。调用方必须持有 XhProxyMu。
func LoadXhProxyBindingsLocked() {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	XhProxyBindings = map[string]XhxworkProxyBinding{}
	for uid, b := range xhCfg.Bindings {
		XhProxyBindings[uid] = b
	}
}

// SaveXhProxyBindingsLocked 只覆盖意志文件的 bindings 段。调用方必须持有 XhProxyMu。
func SaveXhProxyBindingsLocked() {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	cp := make(map[string]XhxworkProxyBinding, len(XhProxyBindings))
	for uid, b := range XhProxyBindings {
		cp[uid] = b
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
	if !exitpool.IsolationEnabled() {
		return XhxworkGlobalExit()
	}
	uid := strings.TrimSpace(a.UID)
	if uid == "" {
		return XhxworkGlobalExit()
	}

	XhProxyMu.Lock()
	LoadXhProxyBindingsLocked()
	b, bound := XhProxyBindings[uid]
	XhProxyMu.Unlock()

	if !bound || (b.Main == "" && b.Backup == "") {
		return XhxworkGlobalExit()
	}
	url, _, usable := exitpool.PickBoundProxyFor(exitpool.KindXhxwork, b.Main, b.Backup)
	return url, usable
}

// observedRT 绑定出口的成败观测(与平台级 egressRoundTripper 同口径:写
// recordProxyOutcome 的面板健康表)。直连 RT 不观测(与平台级直连口径一致)。
type observedRT struct {
	kind string
	url  string
	tr   http.RoundTripper
}

func (o observedRT) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := o.tr.RoundTrip(req)
	if o.url != "" {
		recordProxyFromXhx(o.kind, o.url, err == nil, err, time.Since(start).Milliseconds())
	}
	// 绑定路径响应解压（2026-12-06 审计 M3）：vendor 显式声明
	// Accept-Encoding: gzip/br/zstd（指纹），Go 关闭自动解压，平台级出口在
	// egressRoundTripper 解压而绑定 RT 此前绕过——上游返回 br 时 SSE 解析
	// 必失败。kit.DecodeResponse 未知编码 fail-open，失败原样放行。
	if resp != nil {
		_ = kit.DecodeResponse(resp)
	}
	return resp, err
}

// recordProxyFromXhx app 层注入的观测入口(exitpool.RecordProxyOutcome 的别名在
// app 包;域包经此钩子解耦,避免 import app)。装配根注入,未注入 = 不观测。
var recordProxyFromXhx func(kind, url string, ok bool, err error, hsMs int64)

// SetRecordProxyXhx app 装配点注入(internal/app/traework_egress.go)。
func SetRecordProxyXhx(f func(kind, url string, ok bool, err error, hsMs int64)) {
	recordProxyFromXhx = f
}

// XhxworkEgressRT vendored client.ProxyFor 的实现(返回 RoundTripper 形态)。
//   - ok=false:绑定出口全不可用,fail-closed(vendor 出站直接报错)。
//   - tr=nil:未绑定/隔离关 → 回落共享动态出口(平台级走池,vendor 原行为)。
//   - tr!=nil:绑定出口(经 exitpool 缓存 transport + 平台健康观测);
//     direct 哨兵 → 真直连 RT(绑定显式直连,绕过走池;DISABLE_DIRECT 时不放行)。
func XhxworkEgressRT(a *xhbridge.Auth) (http.RoundTripper, bool) {
	url, ok := XhxworkProxyFor(a)
	if !ok {
		return nil, false
	}
	if url == "" {
		// 直连两种来源:未绑定(平台级直连)或绑定 direct 哨兵。未绑定回落共享
		// 动态出口(tr=nil);绑定 direct 用真直连 RT(绑定显式直连,不走池)。
		if a == nil || !exitpool.IsolationEnabled() {
			return nil, true
		}
		XhProxyMu.Lock()
		LoadXhProxyBindingsLocked()
		b, bound := XhProxyBindings[strings.TrimSpace(a.UID)]
		XhProxyMu.Unlock()
		if !bound || b.Main == "" {
			return nil, true
		}
		if kit.DisableDirect() {
			return nil, false
		}
		return xhDirectRoundTripper{}, true
	}
	tr := exitpool.ClientForProfile(url, exitpool.ProfileChrome).Transport
	if recordProxyFromXhx == nil {
		return tr, true
	}
	return observedRT{kind: exitpool.KindXhxwork, url: url, tr: tr}, true
}

// xhDirectRoundTripper 绑定 direct 哨兵的真直连(默认 Transport,不走池不走动态出口)。
type xhDirectRoundTripper struct{}

func (xhDirectRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return http.DefaultTransport.RoundTrip(req)
}

// SetXhxworkProxyBinding 设置/清除单个账号的绑定(main/backup 空串对 = 清除)。
func SetXhxworkProxyBinding(uid, main, backup string) error {
	uid = strings.TrimSpace(uid)
	if uid == "" {
		return fmt.Errorf("uid is required")
	}
	main = strings.TrimSpace(main)
	backup = strings.TrimSpace(backup)
	XhProxyMu.Lock()
	defer XhProxyMu.Unlock()
	LoadXhProxyBindingsLocked()
	backup = exitpool.ResolveBackupSlot(backup, XhProxyBindings[uid].Backup)
	if err := exitpool.ValidateBinding(main, backup); err != nil {
		return err
	}
	if main == "" && backup == "" {
		delete(XhProxyBindings, uid)
	} else {
		XhProxyBindings[uid] = XhxworkProxyBinding{Main: main, Backup: backup}
	}
	SaveXhProxyBindingsLocked()
	return nil
}

// XhxworkProxyBindingsSnapshot 返回当前绑定表副本(面板行渲染)。
func XhxworkProxyBindingsSnapshot() map[string]XhxworkProxyBinding {
	XhProxyMu.Lock()
	defer XhProxyMu.Unlock()
	LoadXhProxyBindingsLocked()
	out := make(map[string]XhxworkProxyBinding, len(XhProxyBindings))
	for uid, b := range XhProxyBindings {
		out[uid] = b
	}
	return out
}

// ClearAllXhxworkProxyBindings 清空全部绑定(面板「清空代理」),返回清除条数。
func ClearAllXhxworkProxyBindings() int {
	XhProxyMu.Lock()
	defer XhProxyMu.Unlock()
	LoadXhProxyBindingsLocked()
	n := len(XhProxyBindings)
	XhProxyBindings = map[string]XhxworkProxyBinding{}
	SaveXhProxyBindingsLocked()
	return n
}

// XhxworkProxyBindingEntry 适配器消费面:带凭据标识与域。
type XhxworkProxyBindingEntry struct {
	Key          string
	Main, Backup string
	Realm        string
}

// XhxworkProxyBindingPairs 适配器消费面:全部非空绑定对(去凭据标识)。
func XhxworkProxyBindingPairs() []XhxworkProxyBinding {
	XhProxyMu.Lock()
	defer XhProxyMu.Unlock()
	LoadXhProxyBindingsLocked()
	var out []XhxworkProxyBinding
	for _, b := range XhProxyBindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, b)
		}
	}
	return out
}

// XhxworkProxyBindingEntries 适配器消费面:带凭据标识与域(xhx 无 realm,空域)。
func XhxworkProxyBindingEntries() []XhxworkProxyBindingEntry {
	XhProxyMu.Lock()
	defer XhProxyMu.Unlock()
	LoadXhProxyBindingsLocked()
	var out []XhxworkProxyBindingEntry
	for uid, b := range XhProxyBindings {
		if b.Main == "" && b.Backup == "" {
			continue
		}
		out = append(out, XhxworkProxyBindingEntry{
			Key: uid, Main: b.Main, Backup: b.Backup,
			Realm: exitpool.DeclaredRealm("xhxwork", ""),
		})
	}
	return out
}
