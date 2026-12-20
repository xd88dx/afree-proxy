package app

// traework_wire.go —— TraeWork 动态出口与 vendor wire 形态的汇合层。
//
// 2026-12-20 审计续修：此前 egressRoundTripper 把 TraeWork 的 HTTP 客户端整体
// 换成 exitpool 的 Chrome h1 Transport，丢掉了 vendor upstream 的 HTTP/2 主
// 通道、头名大小写/头序与 utls 指纹。这里按“每个出口一条 vendor wire”缓存
// RoundTripper，只把裸 TCP 拨号交给 afree 出口域（直连或代理隧道），从而同时
// 保留出口池/绑定/fail-closed 语义与客户端线上报文形态。

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/traework"
)

type traeWirePool struct {
	mu     sync.Mutex
	m      map[string]http.RoundTripper
	idle   time.Duration
	header time.Duration
}

func newTraeWirePool(header time.Duration) *traeWirePool {
	if header <= 0 {
		header = 120 * time.Second
	}
	return &traeWirePool{m: map[string]http.RoundTripper{}, idle: 90 * time.Second, header: header}
}

// get 返回指定出口（空串 = 直连）的 vendor wire RoundTripper。
func (p *traeWirePool) get(proxyURL string) http.RoundTripper {
	p.mu.Lock()
	defer p.mu.Unlock()
	if tr := p.m[proxyURL]; tr != nil {
		return tr
	}
	url := proxyURL
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		if url == "" {
			d := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
			return d.DialContext(ctx, network, addr)
		}
		return exitpool.DialViaProxy(ctx, url, network, addr)
	}
	tr := traework.NewAfreeWireTransport(dial, p.idle, p.header)
	p.m[proxyURL] = tr
	return tr
}

func (p *traeWirePool) setHeaderTimeout(d time.Duration) {
	if d <= 0 {
		return
	}
	p.mu.Lock()
	p.header = d
	for _, tr := range p.m {
		if s, ok := tr.(interface{ SetResponseHeaderTimeout(time.Duration) }); ok {
			s.SetResponseHeaderTimeout(d)
		}
	}
	p.mu.Unlock()
}

// traeWireRT 平台级动态出口 RoundTripper：按请求解析出口 → 出口限流 → 对应
// 出口的 vendor wire → 出口健康观测。实现了 SetResponseHeaderTimeout，供
// vendor SetTimeouts 热改穿透。
type traeWireRT struct {
	kind    string
	limiter *traework.EgressLimiter
	pool    *traeWirePool
}

func (e *traeWireRT) RoundTrip(req *http.Request) (*http.Response, error) {
	url, ok := platformEgress(e.kind)
	if !ok {
		recordProxyOutcome(e.kind, "", false, errNoUsableEgress, 0)
		return nil, errNoUsableEgress
	}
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
	start := time.Now()
	resp, err := e.pool.get(url).RoundTrip(req)
	if err != nil {
		obsErr := err
		if req != nil && req.URL != nil {
			obsErr = fmt.Errorf("%s %q: %w", exitpool.TitleMethod(req.Method), req.URL.String(), err)
		}
		recordProxyOutcome(e.kind, url, false, obsErr, time.Since(start).Milliseconds())
		return nil, err
	}
	recordProxyOutcome(e.kind, url, true, nil, time.Since(start).Milliseconds())
	return resp, nil
}

func (e *traeWireRT) SetResponseHeaderTimeout(d time.Duration) {
	if e != nil && e.pool != nil {
		e.pool.setHeaderTimeout(d)
	}
}

func (e *traeWireRT) CloseIdleConnections() {
	// 池内按出口缓存；生命周期由子系统/测试持有，关闭时由调用方丢弃即可。
}

// traeWirePools 进程级缓存：配置导入/重建后复用同一组出口 wire，避免旧连接池泄漏。
var (
	traeWireOnce sync.Once
	traePlatPool *traeWirePool
	traeBillPool *traeWirePool
)

func traeWirePools() (platform, billing *traeWirePool) {
	traeWireOnce.Do(func() {
		traePlatPool = newTraeWirePool(120 * time.Second)
		traeBillPool = newTraeWirePool(15 * time.Second)
	})
	return traePlatPool, traeBillPool
}
