package upstream

// afree_egress.go —— per-账号出口 RT 的 ctx 载体(afree 注入,2026-12-02 L2c;
// scripts/vendor_misakano_panels.py 生成)。server 层经 WithEgressRT 挂载,
// Do 收敛点消费;未挂载时回落共享 client(afree 动态出口,平台级走池)。

import (
	"context"
	"net/http"
)

type egressRTKey struct{}

// WithEgressRT 把本次出站使用的 RoundTripper 挂进 ctx。
func WithEgressRT(ctx context.Context, tr http.RoundTripper) context.Context {
	return context.WithValue(ctx, egressRTKey{}, tr)
}

func egressRTFromContext(ctx context.Context) http.RoundTripper {
	if ctx == nil {
		return nil
	}
	tr, _ := ctx.Value(egressRTKey{}).(http.RoundTripper)
	return tr
}

// wrapResponse 统一错误透传形态(Do 分支共用)。
func wrapResponse(resp *http.Response, err error) (*Response, error) {
	if err != nil {
		return nil, err
	}
	return &Response{Status: resp.StatusCode, Header: resp.Header, Body: resp.Body}, nil
}
