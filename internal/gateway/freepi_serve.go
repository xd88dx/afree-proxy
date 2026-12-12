package gateway

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/kit"
)

// ============ FreePI 网关侧段（freepi.ai 免费日额度 key 池）============
//
// 与 other_serve.go 同构的单平台形态：模型目录条目、出口解析闭包（fail-closed）、
// 隔离判定与 chat 分发。闸门（ads/session/concurrent）的处理在 freepi 包内。

// freepiModelList /v1/models 的 freepi 段：前缀拼接 + 段内恒序（按 ID 升序，
// models_order_test 锁死契约）。展示门控与请求入口闸同判定——无参与路由的
// key 时整段摘除（「列出来的必须调得通」）。
func freepiModelList() []map[string]any {
	out := make([]map[string]any, 0)
	c := freepi.Get()
	routable := false
	for _, k := range c.Keys {
		if c.RoutingEnabled(k) {
			routable = true
			break
		}
	}
	if !routable {
		return out
	}
	for _, m := range freepi.KnownModels() {
		// 路由白名单（2026-11-24 用户定）：非空白名单只列勾选模型——
		// 「列出来的必须调得通」的镜像面「没列的必调不到」。
		if !c.ModelRouted(m.ID) {
			continue
		}
		entry := map[string]any{
			"id":      freepi.ModelPrefix + ":" + m.ID,
			"object":  "model",
			"created": time.Now().UnixMilli(),
			"status":  "active",
			"cost":    "free",
		}
		// 窗口声明随目录下发（2026-12-12）：normalizeModelEntry 已认
		// context/output 键，出站 7 字段即带真实窗口而非 null。
		if m.Context > 0 {
			entry["context"] = m.Context
		}
		if m.Output > 0 {
			entry["output"] = m.Output
		}
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["id"].(string) < out[j]["id"].(string) })
	return out
}

// freepiExitFn key 的出口解析（fail-closed，与 otherExitFn 同语义）：
// 未绑定 key 走全局规则（平台走池开关 → 池轮转；DISABLE_DIRECT 时直连不放行），
// 绑定 key 走主备 fail-closed——双不可用整体跳过，绝不回退其他出口或直连。
func freepiExitFn(key string) (string, bool) {
	if key == "" {
		return "", true
	}
	main, backup, bound := freepi.BindingOf(key)
	if !bound {
		if !freepi.ProxiesEnabled() {
			if kit.DisableDirect() {
				return "", false // 直连被禁：凭据失效
			}
			return "", true
		}
		url, _, ok := exitpool.UpstreamForKind(exitpool.KindFreepi)
		if !ok {
			return "", false // 出口全被手动冷却
		}
		if url == "" && kit.DisableDirect() {
			return "", false
		}
		return url, true
	}
	url, _, ok := exitpool.PickBoundProxyFor(exitpool.KindFreepi, main, backup)
	return url, ok
}

// freepiBoundRoutable 隔离模式下 key 绑定出口的可用性判定（未绑定恒可路由）。
func freepiBoundRoutable() func(key string) bool {
	return func(key string) bool {
		if !exitpool.IsolationEnabled() {
			return true
		}
		main, backup, bound := freepi.BindingOf(key)
		if !bound {
			return true
		}
		return exitpool.BoundProxiesRoutableFor(exitpool.KindFreepi, main, backup)
	}
}

// freepiChatCall 平台 chat 调用器（cross_endpoint 的 platformChatCall 契约）：
// 返回 (resp, usageFn, err)——usageFn 漏接 = /v1/messages 与 /v1/responses 上
// 该平台用量恒 0。非 200 错误由 freepi.Chat 内部已分类冷却。
func freepiChatCall(ctx context.Context, params map[string]any, bare string, stream bool) (*http.Response, func(map[string]any), error) {
	m, ok := freepi.ResolveModel(bare)
	if !ok {
		return nil, nil, fmt.Errorf("model %q is not in the FreePI catalog — refresh the catalog on the FreePI page", bare)
	}
	// 路由白名单（2026-11-24 用户定）：非空白名单外拒绝——/v1/messages 与
	// /v1/responses 的 cross_endpoint 路径同闸（/v1/chat 在 handleFreepiChat
	// 里显式 400，此处错误经各入口既有 upstreamErrorStatus 落状态码）。
	if !freepi.Get().ModelRouted(bare) {
		return nil, nil, fmt.Errorf("model %q is not routed — tick it in the FreePI model catalog (unchecked models are not served while any tick exists)", bare)
	}
	resp, _, err := freepi.Chat(ctx, params, m.ID, stream, gwconfig.GlobalStrategy(), freepiBoundRoutable(), freepiExitFn)
	if err != nil {
		return nil, nil, err
	}
	usedKey := takeUsedKey(resp)
	return resp, func(u map[string]any) { freepi.RecordKeyTokens(usedKey, kit.UsageTokens(u, params)) }, nil
}

// handleFreepiChat /v1/chat/completions 的 freepi 分发（handleOtherChat 同构，
// 单平台无 slug 维度）。
func handleFreepiChat(w http.ResponseWriter, r *http.Request, params map[string]any) {
	model, _ := params["model"].(string)
	bare, ok := freepi.StripPrefix(model)
	if !ok || strings.TrimSpace(bare) == "" {
		writeUpstreamAPIError(w, model, fmt.Errorf("invalid model: expected %s:<model-id>", freepi.ModelPrefix), http.StatusBadRequest)
		return
	}
	bare = strings.TrimSpace(bare)
	m, ok := freepi.ResolveModel(bare)
	if !ok {
		writeUpstreamAPIError(w, freepi.ModelPrefix+":"+bare, fmt.Errorf("model %q is not in the FreePI catalog", bare), http.StatusBadRequest)
		return
	}
	// 路由白名单（2026-11-24 用户定）：非空白名单外 400。/v1/models 与此同
	// 判定（freepiModelList）——「没列的必调不到」。
	if !freepi.Get().ModelRouted(bare) {
		writeUpstreamAPIError(w, freepi.ModelPrefix+":"+bare,
			fmt.Errorf("model %q is not routed — tick it in the FreePI model catalog (unchecked models are not served while any tick exists)", bare),
			http.StatusBadRequest)
		return
	}
	if len(freepi.Get().Keys) == 0 {
		writeUpstreamAPIError(w, freepi.ModelPrefix+":"+bare, fmt.Errorf("no freepi credentials configured. Add keys on the FreePI page"), http.StatusUnauthorized)
		return
	}
	isStream, _ := params["stream"].(bool)
	if isStream {
		// freepi 强制走缓冲：上游的账号共享拒绝是 200+正文，只有聚合后才能
		// 判出来（guardFreepiRejectionSSE）。真流式会把拒绝句当正常回答转给
		// 客户端，表现为会话突然结束——这里宁可多一次缓冲也不让该文案漏出。
		handleStreamBufferedGeneric(w, r, "freepi", params, func(ctx context.Context) (*http.Response, func(map[string]any), error) {
			return freepiChatCall(ctx, params, bare, true)
		}, true)
		return
	}
	resp, usageFn, err := freepiChatCall(r.Context(), params, bare, true)
	if err != nil {
		log.Printf("  freepi api error: %v", err)
		writeUpstreamAPIError(w, freepi.ModelPrefix+":"+bare, err, upstreamErrorStatus(err, http.StatusBadGateway))
		return
	}
	defer resp.Body.Close()
	finishZenChatNonStream(r.Context(), w, resp, &ZenModel{ID: m.ID}, params, usageFn, nil) // params 已就地改名
}

// FreepiModelList/FreepiExitFn/FreepiBoundRoutable 导出面（app 装配根消费，
// 对齐 other 的 OtherXxx 家族；新代码直接 import gateway 即可）。
func FreepiModelList() []map[string]any         { return freepiModelList() }
func FreepiExitFn() func(string) (string, bool) { return freepiExitFn }
func FreepiBoundRoutable() func(string) bool    { return freepiBoundRoutable() }

// FreepiProbeModel 模型探测（2026-12-01：黑名单 Test 面消费，wb ProbeModel
// 同语义）：走 freepiChatCall 主链路发一次最小非流请求；model 传完整对外 ID
// （freepi: 前缀），白名单/凭据校验由 freepiChatCall 内部既有闸完成。
func FreepiProbeModel(ctx context.Context, model string) (map[string]any, string) {
	bare, ok := freepi.StripPrefix(model)
	if !ok || strings.TrimSpace(bare) == "" {
		return map[string]any{"ok": false, "model": model, "error": "invalid model: expected " + freepi.ModelPrefix + ":<model-id>"}, "error"
	}
	bare = strings.TrimSpace(bare)
	params := map[string]any{
		"model":      bare,
		"messages":   []map[string]any{{"role": "user", "content": "ping"}},
		"max_tokens": 1,
	}
	resp, _, err := freepiChatCall(ctx, params, bare, false)
	if err != nil {
		return map[string]any{"ok": false, "model": model, "error": err.Error()}, "error"
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if good, reason := ProbeBodyVerdict(string(raw)); !good {
		return map[string]any{"ok": false, "model": model, "error": reason, "status_code": resp.StatusCode}, "error"
	}
	// 拒绝正文也是 200+choices，ProbeBodyVerdict 会判活（A2）：探活成功前
	// 按账号共享拒绝文案再判一次，命中即判死。
	if freepi.IsSharingRejectionBody(raw) {
		return map[string]any{"ok": false, "model": model, "error": "upstream returned sharing rejection text", "status_code": resp.StatusCode}, "error"
	}
	return map[string]any{"ok": true, "model": model}, "active"
}
