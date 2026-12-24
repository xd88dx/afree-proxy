package panel

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// 静态面板页下发：AdminHTML 约 700KB，此前每次请求都做一次
// []byte(string) 全量拷贝并以明文下发（无压缩、无 Content-Length）。
// 这里进程内只预压缩一次，请求期零拷贝选 raw/gzip 两份现成字节；
// Cache-Control 仍由调用方设 no-store（登出/改密后旧面板不得复用），
// 压缩只省带宽与拷贝，不引入缓存语义。
type staticPage struct {
	raw  []byte
	gzip []byte
}

func newStaticPage(html string) staticPage {
	raw := []byte(html)
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return staticPage{raw: raw}
	}
	if _, err := zw.Write(raw); err != nil || zw.Close() != nil {
		return staticPage{raw: raw}
	}
	return staticPage{raw: raw, gzip: buf.Bytes()}
}

var (
	adminPageOnce sync.Once
	adminPage     staticPage
	loginPageOnce sync.Once
	loginPage     staticPage
)

// acceptsGzip 解析 Accept-Encoding：gzip 出现且 q 值不为 0 才算接受。
func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		part = strings.TrimSpace(part)
		name, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") &&
			!strings.EqualFold(strings.TrimSpace(name), "*") {
			continue
		}
		for _, p := range strings.Split(params, ";") {
			k, v, ok := strings.Cut(strings.TrimSpace(p), "=")
			if ok && strings.EqualFold(strings.TrimSpace(k), "q") {
				if q, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && q <= 0 {
					return false
				}
			}
		}
		return true
	}
	return false
}

func (p staticPage) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Add("Vary", "Accept-Encoding")
	body := p.raw
	if len(p.gzip) > 0 && acceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		body = p.gzip
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// ServeAdminHTML 下发管理面板整页（预压缩，见 staticPage 说明）。
func ServeAdminHTML(w http.ResponseWriter, r *http.Request) {
	adminPageOnce.Do(func() { adminPage = newStaticPage(AdminHTML) })
	adminPage.serve(w, r)
}

// ServeAdminLoginHTML 下发未认证登录页（预压缩，见 staticPage 说明）。
func ServeAdminLoginHTML(w http.ResponseWriter, r *http.Request) {
	loginPageOnce.Do(func() { loginPage = newStaticPage(AdminLoginPageHTML) })
	loginPage.serve(w, r)
}
