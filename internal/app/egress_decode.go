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
	"compress/flate"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

// decodeEgressBody 按 Content-Encoding 包一层解压 reader；未知编码原样放行。
func decodeEgressBody(resp *http.Response) (*http.Response, error) {
	if resp == nil || resp.Body == nil {
		return resp, nil
	}
	enc := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding")))
	if enc == "" || enc == "identity" {
		return resp, nil
	}
	var rc io.ReadCloser
	switch enc {
	case "gzip":
		zr, err := gzip.NewReader(resp.Body)
		if err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("egress gzip decode: %w", err)
		}
		rc = zr
	case "deflate":
		rc = flate.NewReader(resp.Body)
	case "br":
		rc = io.NopCloser(brotli.NewReader(resp.Body))
	case "zstd":
		zr, err := zstd.NewReader(resp.Body)
		if err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("egress zstd decode: %w", err)
		}
		rc = &zstdReadCloser{d: zr, raw: resp.Body}
	default:
		// 不认识的编码不猜：原样返回，交给上层判断。
		return resp, nil
	}
	resp.Body = &decodedEgressBody{Reader: rc, raw: resp.Body}
	resp.Header.Del("Content-Encoding")
	resp.Header.Del("Content-Length")
	resp.ContentLength = -1
	resp.Uncompressed = true
	return resp, nil
}

// decodedEgressBody 关闭解压器时一并关闭底层连接（SSE 长流不泄漏）。
type decodedEgressBody struct {
	io.Reader
	raw io.ReadCloser
}

func (b *decodedEgressBody) Close() error {
	if c, ok := b.Reader.(io.Closer); ok {
		_ = c.Close()
	}
	return b.raw.Close()
}

// zstdReadCloser zstd.Decoder 的 Close 不关底层 body。
type zstdReadCloser struct {
	d   *zstd.Decoder
	raw io.ReadCloser
}

func (z *zstdReadCloser) Read(p []byte) (int, error) { return z.d.Read(p) }
func (z *zstdReadCloser) Close() error {
	z.d.Close()
	return z.raw.Close()
}
