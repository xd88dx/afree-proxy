package app

// egress_decode.go —— afree 动态出口 RoundTripper 的响应解压（2026-12-02）。
//
// 背景：vendored traework/xhx/loomy 的请求显式发送
// `Accept-Encoding: gzip, deflate, br, zstd`（客户端指纹），Go 的 net/http 因此
// 关闭自动解压；vendor 原本靠 wire.go 的 decodeBody 解压，但 afree 把
// upstream.HTTP/StreamHTTP 整体替换成 egressRoundTripper，绕过了那层包装。
// 结果：上游返回 Brotli（实测 traework 模型表首字节 0x85）时 JSON 解析失败。
// 这里按 Content-Encoding 解压，语义与 vendor wire.decodeBody 一致。

import (
	"net/http"

	"afree-proxy/internal/kit"
)

// decodeEgressBody 按 Content-Encoding 解压（2026-12-06 审计 M3 收敛为
// kit.DecodeResponse 的薄包装——此前与 kit/http.go 各自维护一份 gzip/deflate/
// br/zstd 实现，kit 版多编码逆序与 deflate 的 zlib 先试分支更完备）。
// 未知编码 kit 侧 fail-open 原样放行；ContentLength/Uncompressed 在此补齐
// （kit 版不动这两个字段，此处维持 egressRoundTripper 既有语义）。
func decodeEgressBody(resp *http.Response) (*http.Response, error) {
	if resp == nil || resp.Body == nil {
		return resp, nil
	}
	if err := kit.DecodeResponse(resp); err != nil {
		// 解码失败 fail-open：body 保持可读状态交回调用方（与未解压一致，
		// 不会比现在更差）。
		return resp, nil
	}
	resp.ContentLength = -1
	resp.Uncompressed = true
	return resp, nil
}
