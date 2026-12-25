package app

// traework_egress.go —— TraeWork / xhxwork / loomy 三平台（misakano 面板族）
// 的出站接管 RoundTripper（2026-11-30 平台基线变更）。
//
// 出站接管两层（2026-12-06 勘正：L2 落地后 per-账号绑定已实现，旧注释
// 「无法实现」的勘误声明作废）：
//
//  1. 平台级：三引擎的 upstream.Client 把出站收敛在公开的 HTTP/StreamHTTP
//     （loomy 仅 HTTP）字段上，这里用**请求级动态出口 RoundTripper** 整体替换
//     那些字段——每请求按平台语义解析出口（走池/DISABLE_DIRECT fail-closed），
//     委托给该出口缓存的 *http.Transport。
//  2. per-账号绑定（2026-12-02 L2）：vendor 注入 ProxyFor/EgressRTHook 钩子
//     （traework/xhx 按账号返回 RT、loomy server.EgressRTHook+ctx 载体），
//     实现见各域包 egress_binding.go——绑定主→备 fail-closed、direct 哨兵
//     真直连、未绑定回落平台级，与 wb 同构。
//
// 出口观测走 recordProxyOutcome（与 wb/trae 旧引擎同款 recordProxyOutcome
// 面板健康表口径）。

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"

	"afree-proxy/internal/codearts"
	"afree-proxy/internal/loomy"

	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
	lmbridge "github.com/misakano7545/loomy2api-panel"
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
	// limiter traework 平台级出站速率闸（2026-12-12 出口分桶修复）：动态
	// 出口 URL 在本层解析，令牌必须在此按真实出口键取——外层先取令牌再进
	// 本层会把全平台并成单桶（default 键），且二次解析可能选中不同出口。
	// nil = 不限速（xhxwork/loomy 无此闸，字段留空）。
	limiter *traework.EgressLimiter
}

func (e egressRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	url, ok := platformEgress(e.kind)
	if !ok {
		recordProxyOutcome(e.kind, "", false, errNoUsableEgress, 0)
		return nil, errNoUsableEgress
	}
	// 按本次实际出口取令牌（直连落 DirectKey）。等待上限 30s 与 vendor
	// Transport.WaitCap 同口径；ctx 取消原样上抛，不伪装成限流。
	if e.limiter != nil {
		actx, cancel := context.WithTimeout(req.Context(), 30*time.Second)
		key := exitpool.DirectKeyOf(url)
		err := e.limiter.Acquire(actx, key)
		cancel()
		if err != nil {
			if cerr := req.Context().Err(); cerr != nil {
				return nil, cerr
			}
			return nil, traework.ErrEgressLimitWait
		}
	}
	cli := exitpool.ClientForProfile(url, exitpool.ProfileChrome)
	tr := cli.Transport
	start := time.Now()
	resp, err := tr.RoundTrip(req)
	if err != nil {
		// P2-a：观测副本补 Method+URL 前缀（与 net/http Client.Do 同形态），
		// 使 IsUpstreamSideStreamFailure/failedTargetOf 能识别隧道后流错误；
		// 返回给 vendor 的仍是真错误，不改语义。
		obsErr := err
		if req != nil && req.URL != nil {
			obsErr = fmt.Errorf("%s %q: %w", exitpool.TitleMethod(req.Method), req.URL.String(), err)
		}
		recordProxyOutcome(e.kind, url, false, obsErr, time.Since(start).Milliseconds())
		return nil, err
	}
	// vendor 显式发 Accept-Encoding（指纹），net/http 不会自动解压；原本由
	// vendor wire.go 的 decodeBody 处理，afree 替换 HTTP 字段后必须在这里补上，
	// 否则 Brotli 响应会以二进制进 JSON 解析（2026-12-02 traework 模型表实测）。
	resp, derr := decodeEgressBody(resp)
	recordProxyOutcome(e.kind, url, derr == nil, derr, time.Since(start).Milliseconds())
	if derr != nil {
		return nil, derr
	}
	return resp, nil
}

// errNoUsableEgress 出口全不可用（fail-closed 语义，不回退直连）。
var errNoUsableEgress = &egressError{"no usable egress (bound exits down or isolation denies direct)"}

type egressError struct{ msg string }

func (e *egressError) Error() string { return e.msg }

// applyPlatformEgress 把三引擎的出站客户端整体替换为 afree 动态出口客户端。
// 短 JSON 客户端总超时从引擎配置读；SSE 客户端无总超时。
// 时序约束：只在 StartProxy 早期（initMisakanoPanels，HTTP 尚未监听）调用
// 一次——vendor upstream client 的字段替换不走其 timeoutMu 读写锁协议，
// 运行期重挂会与在途请求竞态（2026-12-02 审计备忘；header_timeout 热改对
// afree 包装层不生效、重启生效——动态出口 Transport 是共享缓存，改字段会
// 跨平台竞态，不做）。
func applyPlatformEgress() {
	applyTraeworkEgress()
	applyXhxworkEgress()
	applyLoomyEgress()
	codearts.SetRecordProxy(exitpool.RecordProxyOutcome)
	// 统一请求日志观测（2026-12-02）：vendored 选号后回调，回填账号/出口两列。
	traework.EnableLogObserver()
	xhxwork.EnableLogObserver()
	loomy.EnableLogObserver()
}

func applyTraeworkEgress() {
	s := traework.Current()
	if s == nil || s.Up == nil {
		return
	}
	// per-账号绑定(2026-12-02 L2):vendored ProxyFor 钩子实现(tr=nil 回落共享
	// 动态出口;tr!=nil 绑定出口;fail-closed),观测入口同步注入。
	traework.SetRecordProxy(exitpool.RecordProxyOutcome)
	// 聚合速率闸收口（2026-12-11 审计）：vendor 内 doJSONFor/ChatStream 在
	// 绑定非 nil 时用 BindingStore 的 RT 直发，绕过平台级包装——注入同一
	// Limiter 外包绑定 RT，配置值与真实出站量重新等价（limiter 热改即生效）。
	if s.Up.EgressLimiter != nil {
		lim := s.Up.EgressLimiter
		traework.SetEgressWrap(func(tr http.RoundTripper) http.RoundTripper {
			return &traework.EgressLimitTransport{Base: tr, Limiter: lim}
		})
		// 出口分桶（2026-12-12 公平性修复）：绑定出口真实 URL 已知，按
		// 规范化出口键分桶，不再全平台单桶假共享。
		traework.SetEgressWrapKeyed(func(key string, tr http.RoundTripper) http.RoundTripper {
			return &traework.EgressLimitTransport{Base: tr, Limiter: lim, Key: key}
		})
	}
	s.Up.ProxyFor = traework.TraeworkEgressRT
	// 2026-12-20 审计续修：平台级与绑定路径都改用 vendor wire（h2/头名大小写/
	// 头序/utls 指纹），只把裸拨号交给 afree 出口域；每出口独立连接池。
	traePool, traeBillPool := traeWirePools()
	traework.SetBindingRTFactory(func(url string, direct bool) http.RoundTripper {
		if direct {
			url = ""
		}
		return traePool.get(url)
	})
	// traework upstream 有 HTTP/StreamHTTP/BalanceCli 三个公开客户端字段。
	// StreamHTTP nil 时 ChatStream 回落 HTTP——只给 HTTP 挂动态出口、StreamHTTP
	// 也挂；BalanceCli 短超时语义保留（15s），同样走动态出口。
	// 短超时从引擎配置读（timeout_seconds，<=0 回落 120 与引擎缺省一致）——
	// 硬编码 120 会让配置值在启动后失效到下次保存（2026-12-02 审计修复）。
	short := time.Duration(s.Cfg.Upstream.TimeoutSeconds) * time.Second
	if short <= 0 {
		short = egressShortTimeout
	}
	// 聚合出站速率闸（2026-12-11 上游同步）：afree 整体替换了 HTTP/StreamHTTP/
	// BalanceCli，引擎自建的 egresslimit.Transport 被绕开——限流改在
	// egressRoundTripper 内层按真实出口取令牌，egress_rpm/egress_burst 才不是死配置。limiter 由
	// upstream.New 一次建好，热改只改速率，包装层无需重建。
	// 限流下沉至 egressRoundTripper 内层（2026-12-12 出口分桶修复）：
	// URL 在内层已解析，按 DirectKeyOf 天然分桶，不再外包单桶 Transport。
	rt := http.RoundTripper(&traeWireRT{kind: exitpool.KindTraework, limiter: s.Up.EgressLimiter, pool: traePool})
	s.Up.HTTP = &http.Client{Timeout: short, Transport: rt}
	s.Up.StreamHTTP = &http.Client{Transport: rt}
	if s.Up.BalanceCli != nil {
		s.Up.BalanceCli.Transport = &traeWireRT{kind: exitpool.KindTraework, limiter: s.Up.EgressLimiter, pool: traeBillPool}
	}
	// 计费回查（2026-12-20 审计续修）：此前 billing.New 用默认直连 Transport，
	// 绕开 afree 出口域；注入同一动态出口与限流口径。口径说明：回查当前走
	// 平台级出口（traeWireRT 按请求解析出口池），不按账号绑定——billing 客户端
	// 无账号维度，账单端点不敏感于来源 IP；如后续要求与 chat 同绑定，需由
	// vendor 在 fetch 时传入账号并经 ProxyFor 解析，afree 侧不在此处伪造绑定。
	if s.Billing != nil {
		s.Billing.SetTransport(&traeWireRT{kind: exitpool.KindTraework, limiter: s.Up.EgressLimiter, pool: traeBillPool})
	}
	// host 发现客户端同样接管（vendor 注入钩子），并同样过出口闸（与上游
	// discoveryHTTP 的语义一致：发现流量也算真实出站）。
	traework.SetDiscoveryHTTP(func() *http.Client {
		return &http.Client{Timeout: egressDiscoveryTimeout,
			Transport: &traeWireRT{kind: exitpool.KindTraework, limiter: s.Up.EgressLimiter, pool: traePool}}
	})
}

func applyXhxworkEgress() {
	s := xhxwork.Current()
	if s == nil || s.Up == nil {
		return
	}
	// per-账号绑定(2026-12-02 L2b):vendored ProxyFor 钩子实现(traework 同构)。
	xhxwork.SetRecordProxyXhx(exitpool.RecordProxyOutcome)
	s.Up.ProxyFor = xhxwork.XhxworkEgressRT
	// 同 traework：短超时从引擎配置读（2026-12-02 审计修复）。
	short := time.Duration(s.Cfg.Upstream.TimeoutSeconds) * time.Second
	if short <= 0 {
		short = egressShortTimeout
	}
	s.Up.HTTP = &http.Client{Timeout: short, Transport: egressRoundTripper{kind: exitpool.KindXhxwork}}
	s.Up.StreamHTTP = &http.Client{Transport: egressRoundTripper{kind: exitpool.KindXhxwork}}
}

func applyLoomyEgress() {
	s := loomy.Current()
	if s == nil || s.Up == nil {
		return
	}
	s.Up.HTTP = &http.Client{Transport: egressRoundTripper{kind: exitpool.KindLoomy}}
	// 账号服务客户端（余额/配额维护流量）同挂动态出口——此前它按引擎 cfg.Proxy
	// 直出，走池开关/隔离/DISABLE_DIRECT 对它不生效（2026-12-02 审计 L4 修复，
	// 与 traework/xhxwork 的 s.Up 接管口径对齐）。Timeout 30s 保留 vendor 原值。
	if s.Acc != nil {
		s.Acc.HTTP = &http.Client{Timeout: 30 * time.Second, Transport: egressRoundTripper{kind: exitpool.KindLoomy}}
	}
	// per-账号绑定(2026-12-02 L2c):vendored server.EgressRTHook 实现(按账号名
	// 返回 RT;fail-closed 由 vendor chat 出站换账号兜底),观测入口同步注入。
	loomy.SetRecordProxyLm(exitpool.RecordProxyOutcome)
	lmbridge.SetServerEgressHook(loomy.LoomyEgressRT)
}

const (
	egressShortTimeout     = 120 * time.Second // 与引擎缺省一致
	egressDiscoveryTimeout = 15 * time.Second  // host 发现短超时
)

// traeworkUseProxies 走池开关读取（nil = 缺省走池）。
func traeworkUseProxies() *bool { return traework.UseProxies() }
