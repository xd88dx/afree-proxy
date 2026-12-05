package traework

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"

	twbridge "traework2api"
)

// egress_binding.go —— TraeWork per-账号出口绑定(2026-12-02 L2,照 wb 的
// workbuddy_proxy.go 模板):绑定存 tw-config.json(顶层意志文件)的 bindings 段;
// TraeworkEgressRT 是 vendored client.ProxyFor 的实现(返回 RoundTripper 形态,
// vendor 出站 ChatStream 按账号钉定;tr=nil 回落共享动态出口 = 平台级走池)。
//
// 语义与 wb 完全同款:
//   - 隔离关闭:忽略绑定,走平台级走池开关(关=直连;DISABLE_DIRECT 放行闸)。
//   - 隔离开启且账号有绑定:主代理优先、备用代理兜底,双不可用 fail-closed。
//   - 隔离开启且账号未绑定:沿用平台级走池开关(不是永久直连)。

// TraeworkProxyBinding 是 TraeWork 账号的出口绑定。值语义与 wb 一致:主优先、
// 备兜底;两者都不可用 = 该账号本次请求直接失败(隔离优先),绝不退回直连或
// 其他出口。空绑定 = 未分配(平台级走池)。
type TraeworkProxyBinding struct {
	Main   string `json:"main,omitempty"`
	Backup string `json:"backup,omitempty"`
}

var (
	TwProxyMu       sync.Mutex
	TwProxyBindings map[string]TraeworkProxyBinding
)

// LoadTwProxyBindingsLocked 从顶层意志文件的 bindings 段载入(twConfigData
// 经 loadTwConfigLocked 已带 Bindings 字段)。调用方必须持有 TwProxyMu。
func LoadTwProxyBindingsLocked() {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	TwProxyBindings = map[string]TraeworkProxyBinding{}
	for uid, b := range twCfg.Bindings {
		TwProxyBindings[uid] = b
	}
}

// SaveTwProxyBindingsLocked 只覆盖意志文件的 bindings 段。调用方必须持有 TwProxyMu。
func SaveTwProxyBindingsLocked() {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	cp := make(map[string]TraeworkProxyBinding, len(TwProxyBindings))
	for uid, b := range TwProxyBindings {
		cp[uid] = b
	}
	twCfg.Bindings = cp
	saveTwConfigLocked()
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
	if !exitpool.IsolationEnabled() {
		return TraeworkGlobalExit()
	}
	uid := strings.TrimSpace(a.UID)
	if uid == "" {
		return TraeworkGlobalExit()
	}

	TwProxyMu.Lock()
	LoadTwProxyBindingsLocked()
	b, bound := TwProxyBindings[uid]
	TwProxyMu.Unlock()

	if !bound || (b.Main == "" && b.Backup == "") {
		return TraeworkGlobalExit()
	}
	url, _, usable := exitpool.PickBoundProxyFor(exitpool.KindTraework, b.Main, b.Backup)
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
		recordProxyFrom(o.kind, o.url, err == nil, err, time.Since(start).Milliseconds())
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

// recordProxyFrom app 层注入的观测入口(exitpool.RecordProxyOutcome 的别名在
// app 包;域包经此钩子解耦,避免 import app)。装配根注入,未注入 = 不观测。
var recordProxyFrom func(kind, url string, ok bool, err error, hsMs int64)

// SetRecordProxy app 装配点注入(internal/app/traework_egress.go)。
func SetRecordProxy(f func(kind, url string, ok bool, err error, hsMs int64)) {
	recordProxyFrom = f
}

// TraeworkEgressRT vendored client.ProxyFor 的实现(返回 RoundTripper 形态)。
//   - ok=false:绑定出口全不可用,fail-closed(vendor 出站直接报错)。
//   - tr=nil:未绑定/隔离关 → 回落共享动态出口(平台级走池,vendor 原行为)。
//   - tr!=nil:绑定出口(经 exitpool 缓存 transport + 平台健康观测);
//     direct 哨兵 → 真直连 RT(绑定显式直连,绕过走池;DISABLE_DIRECT 时不放行)。
func TraeworkEgressRT(a *twbridge.Auth) (http.RoundTripper, bool) {
	url, ok := TraeworkProxyFor(a)
	if !ok {
		return nil, false
	}
	if url == "" {
		// 直连两种来源:未绑定(平台级直连)或绑定 direct 哨兵。未绑定回落共享
		// 动态出口(tr=nil);绑定 direct 用真直连 RT(绑定显式直连,不走池)。
		if a == nil || !exitpool.IsolationEnabled() {
			return nil, true
		}
		TwProxyMu.Lock()
		LoadTwProxyBindingsLocked()
		b, bound := TwProxyBindings[strings.TrimSpace(a.UID)]
		TwProxyMu.Unlock()
		if !bound || b.Main == "" {
			return nil, true
		}
		if kit.DisableDirect() {
			return nil, false
		}
		return directRoundTripper{}, true
	}
	tr := exitpool.ClientForProfile(url, exitpool.ProfileChrome).Transport
	if recordProxyFrom == nil {
		return tr, true
	}
	return observedRT{kind: exitpool.KindTraework, url: url, tr: tr}, true
}

// directRoundTripper 绑定 direct 哨兵的真直连(默认 Transport,不走池不走动态出口)。
type directRoundTripper struct{}

func (directRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return http.DefaultTransport.RoundTrip(req)
}

// SetTraeworkProxyBinding 设置/清除单个账号的绑定(main/backup 空串对 = 清除)。
func SetTraeworkProxyBinding(uid, main, backup string) error {
	uid = strings.TrimSpace(uid)
	if uid == "" {
		return fmt.Errorf("uid is required")
	}
	main = strings.TrimSpace(main)
	backup = strings.TrimSpace(backup)
	TwProxyMu.Lock()
	defer TwProxyMu.Unlock()
	LoadTwProxyBindingsLocked()
	backup = exitpool.ResolveBackupSlot(backup, TwProxyBindings[uid].Backup)
	if err := exitpool.ValidateBinding(main, backup); err != nil {
		return err
	}
	if main == "" && backup == "" {
		delete(TwProxyBindings, uid)
	} else {
		TwProxyBindings[uid] = TraeworkProxyBinding{Main: main, Backup: backup}
	}
	SaveTwProxyBindingsLocked()
	return nil
}

// TraeworkProxyBindingsSnapshot 返回当前绑定表副本(面板行渲染)。
func TraeworkProxyBindingsSnapshot() map[string]TraeworkProxyBinding {
	TwProxyMu.Lock()
	defer TwProxyMu.Unlock()
	LoadTwProxyBindingsLocked()
	out := make(map[string]TraeworkProxyBinding, len(TwProxyBindings))
	for uid, b := range TwProxyBindings {
		out[uid] = b
	}
	return out
}

// ClearAllTraeworkProxyBindings 清空全部绑定(面板「清空代理」),返回清除条数。
func ClearAllTraeworkProxyBindings() int {
	TwProxyMu.Lock()
	defer TwProxyMu.Unlock()
	LoadTwProxyBindingsLocked()
	n := len(TwProxyBindings)
	TwProxyBindings = map[string]TraeworkProxyBinding{}
	SaveTwProxyBindingsLocked()
	return n
}
