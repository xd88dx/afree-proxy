package server

// afree_hooks.go —— afree 宿主消费面（re-vendor 整文件保留）。

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"codearts2api/internal/upstream"
)

// ModelEntries 对外目录条目（裸模型 id，宿主加 cdart: 前缀）。
func (h *Handler) ModelEntries() []map[string]any { return h.modelList() }

// RefreshModels 强制重拉目录，返回条目数。
func (h *Handler) RefreshModels() int {
	invalidateDynamicModelsCache()
	return len(h.modelList())
}

// CatalogConfirmed 远端目录是否确认过（benefit 集合三态判据）。
func (h *Handler) CatalogConfirmed() bool { return upstream.BenefitModelIDs() != nil }

// ServeChat 进程内 chat：body 为 OpenAI 请求（模型已剥前缀）。
func (h *Handler) ServeChat(w http.ResponseWriter, r *http.Request, body []byte) {
	r2 := r.Clone(r.Context())
	r2.Method = http.MethodPost
	r2.URL.Path = "/v1/chat/completions"
	r2.Body = &readCloser{Reader: bytes.NewReader(body)}
	r2.ContentLength = int64(len(body))
	h.chatCompletions(w, r2)
}

type readCloser struct{ *bytes.Reader }

func (readCloser) Close() error { return nil }

// AdminHandler 原版面板/API mux（宿主挂 /admin/codearts/ 并补环回 RemoteAddr）。
func (h *Handler) AdminHandler() http.Handler { return h }

// ProbeModel 黑名单页探测：进程内最小 chat。
func (h *Handler) ProbeModel(model string) (map[string]any, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	body, _ := json.Marshal(map[string]any{
		"model": model, "stream": false, "max_tokens": 8,
		"messages": []any{map[string]any{"role": "user", "content": "hi"}},
	})
	rec := &probeRecorder{header: http.Header{}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	h.ServeChat(rec, req, body)
	ok := rec.status >= 200 && rec.status < 300
	out := map[string]any{"ok": ok, "model": model, "status": rec.status}
	if !ok {
		out["error"] = strings.TrimSpace(rec.body.String())
		return out, "error"
	}
	return out, "ok"
}

type probeRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (p *probeRecorder) Header() http.Header  { return p.header }
func (p *probeRecorder) WriteHeader(code int) { p.status = code }
func (p *probeRecorder) Write(b []byte) (int, error) {
	if p.status == 0 {
		p.status = 200
	}
	return p.body.Write(b)
}
func (p *probeRecorder) Flush() {}
