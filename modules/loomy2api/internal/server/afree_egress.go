package server

// afree_egress.go —— per-账号出口绑定钩子(afree 注入,2026-12-02 L2c;由
// scripts/vendor_misakano_panels.py 生成,re-vendor 后由 LOOMY_EGRESS 文件段重建)。
// 宿主实现 LoomyEgressRTHook(name) → (RoundTripper, ok):
//   ok=false           → fail-closed(绑定出口全不可用,该账号本次请求失败);
//   tr!=nil            → 走宿主 RT(绑定出口/直连哨兵);
//   tr==nil            → 回落 vendor 共享 client(afree 动态出口,平台级走池)。
// nil 钩子 = 上游原样行为。

import (
	"context"
	"net/http"
)

type egressRTKey struct{}

// WithEgressRT 把本次出站使用的 RoundTripper 挂进 ctx(upstream.Do 消费)。
func WithEgressRT(ctx context.Context, tr http.RoundTripper) context.Context {
	return context.WithValue(ctx, egressRTKey{}, tr)
}

// egressRTFrom ctx 取出站 RT;无 → nil。
func egressRTFrom(ctx context.Context) http.RoundTripper {
	if ctx == nil {
		return nil
	}
	tr, _ := ctx.Value(egressRTKey{}).(http.RoundTripper)
	return tr
}

// EgressRTHook 宿主注入的按账号出口解析钩子(nil = 上游原样)。
var EgressRTHook func(accountName string) (tr http.RoundTripper, ok bool)
