package app

// traework_egress.go —— TraeWork / xhxwork / loomy 三平台（misakano 面板族）
// 的出站接管 RoundTripper（2026-11-30 平台基线变更）。
//
// 三引擎的 upstream.Client 把出站收敛在公开的 HTTP/StreamHTTP（loomy 仅
// HTTP）字段上，但没有 per-request 的 ProxyFor 钩子（wb 有）。为不逐调用点
// 改写 vendor 源，这里用**请求级动态出口 RoundTripper** 整体替换那些字段：
// 每请求在 RoundTrip 里按平台语义解析出口（绑定/走池/DISABLE_DIRECT
// fail-closed），再委托给该出口缓存的 *http.Transport。
//
// 语义对齐 wb 的 WorkbuddyProxyFor/WorkbuddyGlobalExit：
//   - 隔离关：按全局走池开关轮转（关 = 直连；DISABLE_DIRECT 时直连不放行）；
//   - 隔离开：无绑定账号沿用走池开关；绑定了的账号主→备 fail-closed。
//   - traework 平台另支持 per-account 绑定（tw-config.json bindings 段）。
//
// 出口观测走 recordProxyOutcome（与 wb/trae 旧引擎同款 recordProxyOutcome
// 面板健康表口径）。

import (
	"net/http"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"

	"afree-proxy/internal/loomy"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// platformEgress 按平台解析出口 URL（空串 = 直连；ok=false = fail-closed）。
// kind 是 exitpool 平台键（"traework"/"xhxwork"/"loomy"）。
func platformEgress(kind string) (string, bool) {
	useProxies := true
	switch kind {
	case exitpool.KindTraework:
		if v := traeworkUseProxies(); v != nil {
			useProxies = *v
		}
	case exitpool.KindXhxwork:
		if v := xhxwork.UseProxies(); v != nil {
			useProxies = *v
		}
	case exitpool.KindLoomy:
		if v := loomy.UseProxies(); v != nil {
			useProxies = *v
		}
	}
	if !useProxies {
		if kit.DisableDirect() {
			return "", false
		}
		return "", true
	}
	url, _, ok := exitpool.UpstreamForKind(kind)
	if !ok {
		return "", false
	}
	if url == "" && kit.DisableDirect() {
		return "", false
	}
	return url, true
}

// egressRoundTripper 请求级动态出口 RoundTripper。stream=true 的客户端不设
// 总超时（SSE 长流），由调用方（引擎）自己的看门狗管。
type egressRoundTripper struct {
	kind string
}

func (e egressRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	url, ok := platformEgress(e.kind)
	if !ok {
		recordProxyOutcome(e.kind, "", false, errNoUsableEgress, 0)
		return nil, errNoUsableEgress
	}
	cli := exitpool.ClientForProfile(url, exitpool.ProfileChrome)
	tr := cli.Transport
	start := time.Now()
	resp, err := tr.RoundTrip(req)
	recordProxyOutcome(e.kind, url, err == nil, err, time.Since(start).Milliseconds())
	return resp, err
}

// errNoUsableEgress 出口全不可用（fail-closed 语义，不回退直连）。
var errNoUsableEgress = &egressError{"no usable egress (bound exits down or isolation denies direct)"}

type egressError struct{ msg string }

func (e *egressError) Error() string { return e.msg }

// applyPlatformEgress 把三引擎的出站客户端整体替换为 afree 动态出口客户端。
// 短 JSON 客户端保留 120s 总超时；SSE 客户端无总超时。
func applyPlatformEgress() {
	applyTraeworkEgress()
	applyXhxworkEgress()
	applyLoomyEgress()
	initLoomyEgressRebind()
}

func applyTraeworkEgress() {
	s := traework.Current()
	if s == nil || s.Up == nil {
		return
	}
	// traework upstream 有 HTTP/StreamHTTP/BalanceCli 三个公开客户端字段。
	// StreamHTTP nil 时 ChatStream 回落 HTTP——只给 HTTP 挂动态出口、StreamHTTP
	// 也挂；BalanceCli 短超时语义保留（15s），同样走动态出口。
	s.Up.HTTP = &http.Client{Timeout: egressShortTimeout, Transport: egressRoundTripper{kind: exitpool.KindTraework}}
	s.Up.StreamHTTP = &http.Client{Transport: egressRoundTripper{kind: exitpool.KindTraework}}
	if s.Up.BalanceCli != nil {
		s.Up.BalanceCli.Transport = egressRoundTripper{kind: exitpool.KindTraework}
	}
	// host 发现客户端同样接管（vendor 注入钩子）。
	traework.SetDiscoveryHTTP(func() *http.Client {
		return &http.Client{Timeout: egressDiscoveryTimeout, Transport: egressRoundTripper{kind: exitpool.KindTraework}}
	})
}

func applyXhxworkEgress() {
	s := xhxwork.Current()
	if s == nil || s.Up == nil {
		return
	}
	s.Up.HTTP = &http.Client{Timeout: egressShortTimeout, Transport: egressRoundTripper{kind: exitpool.KindXhxwork}}
	s.Up.StreamHTTP = &http.Client{Transport: egressRoundTripper{kind: exitpool.KindXhxwork}}
}

func applyLoomyEgress() {
	s := loomy.Current()
	if s == nil || s.Up == nil {
		return
	}
	s.Up.HTTP = &http.Client{Transport: egressRoundTripper{kind: exitpool.KindLoomy}}
}

// initLoomyEgressRebind loomy 配置热更新后的新 upstream client 重新挂出口。
func initLoomyEgressRebind() {
	loomy.SetEgressRebind(func(up *loomy.UpClient) {
		if up != nil {
			up.HTTP = &http.Client{Transport: egressRoundTripper{kind: exitpool.KindLoomy}}
		}
	})
}

const (
	egressShortTimeout     = 120 * time.Second // 与引擎缺省一致
	egressDiscoveryTimeout = 15 * time.Second  // host 发现短超时
)

// traeworkSetDiscoveryHTTP 别名（避免 app 包直接 import 两处 traework 名）。
var traeworkSetDiscoveryHTTP = traework.SetDiscoveryHTTP

// traeworkUseProxies 走池开关读取（nil = 缺省走池）。
func traeworkUseProxies() *bool { return traework.UseProxies() }
