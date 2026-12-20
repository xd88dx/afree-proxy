package upstream

// afree_wire.go —— afree 出口域桥接（afree 自有，LIVE_PRESERVE 保留）。
//
// 给 afree 装配层构造与 vendor 同形态的 wire transport（h2 优先、头名大小写、
// 头序重排、utls 指纹、响应解压），只把裸 TCP 拨号交给宿主提供的出口拨号器。
// 这样出口池接管后仍保留 vendor 的线上报文形态，不再退化为 Chrome h1 客户端。

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"sync"
	"time"
)

// AfreeDialFunc 宿主出口拨号器：只建立到 addr 的裸连接（直连或经出口代理
// 隧道），不做 TLS。
type AfreeDialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

type afreeWireTransport struct {
	base       *http.Transport
	link       *wireLink
	hdrMu      sync.RWMutex
	hdrTimeout time.Duration
}

// NewAfreeWireTransport 构造 afree 动态出口使用的 wire transport。
// idleTimeout/headerTimeout <= 0 时回落 vendor 默认值。
func NewAfreeWireTransport(dial AfreeDialFunc, idleTimeout, headerTimeout time.Duration) http.RoundTripper {
	dialRaw := dialRawFunc(dial)
	if dialRaw == nil {
		dialRaw = directDial()
	}
	if idleTimeout <= 0 {
		idleTimeout = 90 * time.Second
	}
	if headerTimeout <= 0 {
		headerTimeout = 120 * time.Second
	}
	base := &http.Transport{
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       idleTimeout,
		ResponseHeaderTimeout: headerTimeout,
	}
	// 与 newWireTransport 同口径：h1 回退通道禁用 net/http 自带 h2，统一由
	// wireLink.h2 走 x/net/http2 + utls。
	base.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	base.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return dialRaw(ctx, network, addr)
	}
	base.DialTLSContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		raw, err := dialRaw(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return handshakeALPN(ctx, raw, addr, currentTLSFingerprint(), false, alpnForH1())
	}
	h2 := newH2Transport(dialRaw, false, idleTimeout)
	return &afreeWireTransport{
		base:       base,
		link:       &wireLink{h1: base, h2: h2},
		hdrTimeout: headerTimeout,
	}
}

func (t *afreeWireTransport) headerTimeout() time.Duration {
	t.hdrMu.RLock()
	defer t.hdrMu.RUnlock()
	return t.hdrTimeout
}

// SetResponseHeaderTimeout 让 vendor SetTimeouts 的热改穿透 afree 包装层。
func (t *afreeWireTransport) SetResponseHeaderTimeout(d time.Duration) {
	if d <= 0 {
		return
	}
	t.hdrMu.Lock()
	t.hdrTimeout = d
	t.hdrMu.Unlock()
	t.base.ResponseHeaderTimeout = d
}

func (t *afreeWireTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r2 := r.Clone(r.Context())
	h := make(http.Header, len(r2.Header))
	for k, v := range r2.Header {
		h[clientHeaderCase(k)] = v
	}
	r2.Header = h
	resp, err := t.link.roundTrip(r2, t.headerTimeout())
	if err != nil {
		return nil, err
	}
	return decodeBody(resp)
}

func (t *afreeWireTransport) CloseIdleConnections() {
	t.link.CloseIdleConnections()
}
