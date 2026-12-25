package gateway

// misakano 面板族三平台（traework/xhxwork/loomy）网关分发壳（2026-11-30
// 平台基线变更）。chat 主路径走 proxy.go 分支的 handleXxxChat；跨端点路径
// （anthropic/responses）走 resolvePlatformChatCallerRaw 的平台调用器；模型
// 目录条目给 /v1/models。

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"afree-proxy/internal/blacklist"
	"afree-proxy/internal/kit"

	"afree-proxy/internal/codearts"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// 域包进程内管道 client/base 别名（域包各自持有 captureResponse 管道；
// 网关经这里访问避免重复实现）。
var (
	traeworkInprocessHTTP = traework.InprocessHTTP
	traeworkInprocessBase = traework.InprocessBase
	xhxworkInprocessHTTP  = xhxwork.InprocessHTTP
	xhxworkInprocessBase  = xhxwork.InprocessBase
	loomyInprocessHTTP    = loomy.InprocessHTTP
	loomyInprocessBase    = loomy.InprocessBase
	codeartsInprocessHTTP = codearts.InprocessHTTP
	codeartsInprocessBase = codearts.InprocessBase
)

func bytesReader(b []byte) io.Reader { return io.NopCloser(strings.NewReader(string(b))) }

// ============ chat 分发（proxy.go 主路径）============

// inprocessChatter 进程内引擎的 chat 服务面（traework/xhxwork/loomy 同构）。
// 三平台 handler 此前是 17 行 × 3 的复制粘贴，归一后差异只剩平台名与提示语。
type inprocessChatter interface {
	ServeChat(rw http.ResponseWriter, r *http.Request, body []byte)
}

// serveInprocessChat 进程内引擎 chat 的统一出口：子系统未装配 / 无可路由
// 账号 / 参数序列化失败三态收敛，其余交给引擎 ServeChat。
func serveInprocessChat(w http.ResponseWriter, r *http.Request, params map[string]any, sub inprocessChatter, routable int, unavailableMsg, noRoutableMsg string) {
	if sub == nil {
		rejectPlatformChat(w, unavailableMsg)
		return
	}
	if routable == 0 {
		rejectPlatformChat(w, noRoutableMsg)
		return
	}
	body, err := json.Marshal(params)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error(), "api_error")
		return
	}
	stream, _ := params["stream"].(bool)
	if stream && StreamBuffered() {
		serveInprocessChatBuffered(w, r, params, body, sub)
		return
	}
	sub.ServeChat(w, r, body)
}

// serveInprocessChatBuffered 缓冲模式下的进程内引擎 chat：把引擎 SSE 写进
// 捕获 writer，完整拿到 finish/[DONE] 才过守卫回放；断流整单重试
// （STREAM_ATTEMPT 次）。引擎内部记账与选号语义不变，重试即重新入引擎。
func serveInprocessChatBuffered(w http.ResponseWriter, r *http.Request, params map[string]any, body []byte, sub inprocessChatter) {
	model, _ := params["model"].(string)
	attempts := StreamMaxAttempts()
	for n := 1; n <= attempts; n++ {
		if !kit.ConsumeAttempt(r.Context()) {
			break
		}
		if r.Context().Err() != nil {
			return
		}
		cap := newCaptureResponse()
		sub.ServeChat(cap, r, body)
		if cap.status() != http.StatusOK {
			cap.replayTo(w)
			return
		}
		lines, _, complete, _ := bufferUpstreamSSE(bytes.NewReader(cap.bytes()))
		if complete {
			if bad := guardBadToolCalls(lines, params, nil); bad != "" {
				writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
				return
			}
			if bad := guardFreepiRejectionSSE(r.Context(), lines, params); bad != "" {
				writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
				return
			}
			cap.replayTo(w)
			return
		}
		log.Printf("  inprocess chat attempt %d/%d stream broken (model=%s), retrying", n, attempts, model)
	}
	writeAPIError(w, http.StatusBadGateway, "upstream stream interrupted", "upstream_error")
}

func handleTraeworkChat(w http.ResponseWriter, r *http.Request, params map[string]any) {
	sub := traework.Current()
	var sc inprocessChatter
	if sub != nil {
		sc = sub
	}
	serveInprocessChat(w, r, params, sc, traework.RoutableCount(),
		"TraeWork subsystem unavailable", "No routable TraeWork accounts. Enable one on the TraeWork page.")
}

func handleXhxworkChat(w http.ResponseWriter, r *http.Request, params map[string]any) {
	sub := xhxwork.Current()
	var sc inprocessChatter
	if sub != nil {
		sc = sub
	}
	serveInprocessChat(w, r, params, sc, xhxwork.RoutableCount(),
		"xhxwork subsystem unavailable", "No routable xhxwork accounts. Enable one on the xhxwork page.")
}

func handleLoomyChat(w http.ResponseWriter, r *http.Request, params map[string]any) {
	sub := loomy.Current()
	var sc inprocessChatter
	if sub != nil {
		sc = sub
	}
	serveInprocessChat(w, r, params, sc, loomy.RoutableCount(),
		"loomy subsystem unavailable", "No routable loomy accounts. Enable one on the loomy page.")
}

func handleCodeartsChat(w http.ResponseWriter, r *http.Request, params map[string]any) {
	sub := codearts.Current()
	var sc inprocessChatter
	if sub != nil {
		sc = sub
	}
	serveInprocessChat(w, r, params, sc, codearts.RoutableCount(),
		"CodeArts subsystem unavailable", "No routable CodeArts accounts. Enable one on the CodeArts page.")
}

func codeartsCaller(model string) (platformChatCall, bool) {
	if !codearts.IsPlatformModel(model) {
		return nil, false
	}
	if codearts.Current() == nil {
		return rejectCaller("CodeArts subsystem unavailable", false), true
	}
	if codearts.RoutableCount() == 0 {
		return rejectCaller("No routable CodeArts accounts. Add accounts on the CodeArts page.", true), true
	}
	return misakanoStreamCaller(model, func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error) {
		params["stream"] = stream
		if bare, ok := codearts.StripModel(model); ok {
			params["model"] = bare
		}
		return callInprocess(ctx, codeartsInprocessHTTP, codeartsInprocessBase, params)
	}), true
}

// CodeartsModelEntries 对外目录段（cdart: 前缀，benefit/倍率/图片能力透传）。
func CodeartsModelEntries() []map[string]any {
	var out []map[string]any
	for _, m := range codearts.ModelEntries() {
		id, _ := m["id"].(string)
		if id == "" {
			continue
		}
		e := map[string]any{"id": codearts.PrefixedModel(id), "object": "model", "created": time.Now().UnixMilli(), "status": "active"}
		for _, k := range []string{"context_length", "max_output_tokens", "description", "rate", "supports_images", "efforts", "benefit", "benefit_only"} {
			if v, ok := m[k]; ok {
				e[k] = v
			}
		}
		if c := misakanoEntryCost(m); c != nil {
			e["cost"] = c
		}
		out = append(out, e)
	}
	return out
}

func rejectPlatformChat(w http.ResponseWriter, msg string) {
	writeAPIError(w, http.StatusServiceUnavailable, msg, "api_error")
}

// ============ 跨端点调用器（anthropic/responses 路径）============

// traeworkCaller / xhxworkCaller / loomyCaller 跨端点路径的平台调用器。
func traeworkCaller(model string) (platformChatCall, bool) {
	if !traework.IsPlatformModel(model) {
		return nil, false
	}
	if traework.Current() == nil {
		return rejectCaller("TraeWork subsystem unavailable", false), true
	}
	if traework.RoutableCount() == 0 {
		return rejectCaller("No routable TraeWork accounts. Add accounts on the TraeWork page.", true), true
	}
	return misakanoStreamCaller(model, func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error) {
		params["stream"] = stream
		// 探测直发引擎，不经 ServeChat：对外前缀必须先翻译成引擎 realm 形态
		// （twcn:→cn:、twgb:→intl:），与 ServeChat 主路径同口径。否则引擎
		// resolveModel 把整串按裸名落 cn 域，上游必拒，Test 面恒误报。
		if eng, ok := traework.ToEngineModel(model); ok {
			params["model"] = eng
		}
		return callInprocess(ctx, traeworkInprocessHTTP, traeworkInprocessBase, params)
	}), true
}

func xhxworkCaller(model string) (platformChatCall, bool) {
	if !xhxwork.IsPlatformModel(model) {
		return nil, false
	}
	if xhxwork.Current() == nil {
		return rejectCaller("xhxwork subsystem unavailable", false), true
	}
	if xhxwork.RoutableCount() == 0 {
		return rejectCaller("No routable xhxwork accounts. Add accounts on the xhxwork page.", true), true
	}
	return misakanoStreamCaller(model, func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error) {
		params["stream"] = stream
		// 同 traework：stxhx: → 引擎 cn:（见 ServeChat 主路径同口径）。
		if eng, ok := xhxwork.ToEngineModel(model); ok {
			params["model"] = eng
		}
		return callInprocess(ctx, xhxworkInprocessHTTP, xhxworkInprocessBase, params)
	}), true
}

func loomyCaller(model string) (platformChatCall, bool) {
	if !loomy.IsPlatformModel(model) {
		return nil, false
	}
	if loomy.Current() == nil {
		return rejectCaller("loomy subsystem unavailable", false), true
	}
	if loomy.RoutableCount() == 0 {
		return rejectCaller("No routable loomy accounts. Add accounts on the loomy page.", true), true
	}
	return misakanoStreamCaller(model, func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error) {
		params["stream"] = stream
		// 同 traework：loomy: → 引擎裸名（引擎 StripPrefix 缺省开，裸名才与
		// knownModel 目录匹配；带前缀会被补 imodel/ 静默回落默认模型）。
		if bare, ok := loomy.StripModel(model); ok {
			params["model"] = bare
		}
		return callInprocess(ctx, loomyInprocessHTTP, loomyInprocessBase, params)
	}), true
}

// misakanoStreamCaller 跨端点路径的调用器适配：traework/xhxwork/loomy 三引擎
// 的 SSE 经 inprocessHTTP 的 captureResponse 聚合后整体返回（进程内管道无真流，
// 外层 bufferedStreamCaller 按「一次性读全」的响应工作并负责断流重试）。
// 注意 chat 主路径不经过这里：三平台 ServeChat 已直连引擎 mux，真流式。
// usageFn 恒 nil（记账由引擎 usage 台账自行落）。
func misakanoStreamCaller(model string, do func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error)) platformChatCall {
	return func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error) {
		return do(ctx, params, stream)
	}
}

// callInprocess 组请求 → 域包管道 client → 非 200 收敛为 upstreamHTTPError。
// ctx 用入站请求 ctx（日志槽位/客户端取消随管道进引擎；此前 Background 两者皆失）。
func callInprocess(ctx context.Context, client *http.Client, base string, params map[string]any) (*http.Response, func(map[string]any), error) {
	body, err := json.Marshal(params)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		base+"/v1/chat/completions", bytesReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
		return nil, nil, &upstreamHTTPError{Status: resp.StatusCode, Body: string(b)}
	}
	return resp, nil, nil
}

// ============ 模型目录条目（/v1/models 各平台段）============

// misakanoEntryCost 按实际倍率标 cost：倍率 > 0 的模型不能对外宣称 free
// （normalizeModelEntry 会原样透传 cost，客户端会据此误判免费）。倍率缺失
// 按历史语义视为免费；显式 free=true 优先。
func misakanoEntryCost(m map[string]any) any {
	if v, ok := m["free"].(bool); ok && v {
		return "free"
	}
	for _, k := range []string{"credit_rate", "multiplier", "credits"} {
		switch x := m[k].(type) {
		case int:
			if x > 0 {
				return nil
			}
		case int64:
			if x > 0 {
				return nil
			}
		case float64:
			if x > 0 {
				return nil
			}
		}
	}
	return "free"
}

func traeworkModelEntries() []map[string]any {
	sub := traework.Current()
	if sub == nil || traework.RoutableCount() == 0 {
		return nil
	}
	var out []map[string]any
	maxOnly := traework.MaxOnlyEnabled()
	for _, m := range sub.Srv.Models() {
		id, _ := m["id"].(string)
		// vendored modelList 动态拉取失败时回落 staticModels（裸名）；引擎
		// resolveModel 的口径是裸名 = cn 域，按同口径翻译（2026-12-01）。
		var eng string
		if strings.Contains(id, ":") {
			var ok bool
			eng, ok = traework.FromEngineModel(id)
			if !ok {
				continue
			}
		} else {
			eng = traework.PrefixCN + ":" + id
		}
		// 「筛选Max模型」：开时只对外提供 id 以 max 结尾的模型（2026-12-03
		// 用户定，对齐 Cline catalogFeedOnly）。目录与请求闸同源：
		// servedModelEntries 消费本函数，非 max 模型不出现在 /v1/models，
		// 直接请求也被 modelIsServed 挡回（黑名单表同源，与 Cline 一致）。
		if maxOnly && !traework.IsMaxModel(eng) {
			continue
		}
		// 面板模型区要展示倍率/上下文/思考档（与 WorkBuddy 目录同信息密度）：
		// /v1/models 仍由 normalizeModelEntry 收口成 7 字段，这里只是把 vendor
		// 富字段继续带下去（平台段端点不过归一化，见 PlatformModelEntries）。
		e := map[string]any{
			"id":      eng,
			"object":  "model",
			"created": time.Now().UnixMilli(),
			"status":  "active",
		}
		for _, k := range []string{"credit_rate", "free", "context_length", "max_output_tokens", "reasoning_effort_config"} {
			if v, ok := m[k]; ok {
				e[k] = v
			}
		}
		if c := misakanoEntryCost(m); c != nil {
			e["cost"] = c
		}
		out = append(out, e)
	}
	return out
}

func xhxworkModelEntries() []map[string]any {
	sub := xhxwork.Current()
	if sub == nil || xhxwork.RoutableCount() == 0 {
		return nil
	}
	var out []map[string]any
	for _, m := range sub.Srv.Models() {
		id, _ := m["id"].(string)
		eng, ok := xhxwork.FromEngineModel(id)
		if !ok {
			continue
		}
		e := map[string]any{
			"id":      eng,
			"object":  "model",
			"created": time.Now().UnixMilli(),
			"status":  "active",
		}
		for _, k := range []string{"credits", "credit_rate", "base_credits", "billing_status", "context_length", "max_output_tokens", "reasoning_effort_config"} {
			if v, ok := m[k]; ok {
				e[k] = v
			}
		}
		if c := misakanoEntryCost(m); c != nil {
			e["cost"] = c
		}
		out = append(out, e)
	}
	return out
}

func loomyModelEntries() []map[string]any {
	return loomy.ModelEntries()
}

// MisakanoProbeModel 三平台模型探测（2026-12-01：黑名单 Test 面消费，与
// wb Panel.ProbeModel 同语义）：进程内发一次最小非流 chat，用第一个可路由
// 凭据；响应体按 probeBodyVerdict 判定。model 传完整对外 ID（twcn:/twgb:/
// stxhx:/loomy: 前缀），caller 内部自判前缀与子系统可用性。
func MisakanoProbeModel(platform, model string) (map[string]any, string) {
	var pc platformChatCall
	var ok bool
	switch platform {
	case blacklist.PlatTraework:
		pc, ok = traeworkCaller(model)
	case blacklist.PlatXhxwork:
		pc, ok = xhxworkCaller(model)
	case blacklist.PlatLoomy:
		pc, ok = loomyCaller(model)
	case "codearts":
		pc, ok = codeartsCaller(model)
	}
	if !ok || pc == nil {
		return map[string]any{"ok": false, "model": model, "error": "unknown platform: " + platform}, "error"
	}
	params := map[string]any{
		"model":      model,
		"messages":   []map[string]any{{"role": "user", "content": "ping"}},
		"max_tokens": 1,
	}
	resp, _, err := pc(context.Background(), params, false)
	if err != nil {
		return map[string]any{"ok": false, "model": model, "error": err.Error()}, "error"
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if good, reason := ProbeBodyVerdict(string(raw)); !good {
		return map[string]any{"ok": false, "model": model, "error": reason, "status_code": resp.StatusCode}, "error"
	}
	return map[string]any{"ok": true, "model": model}, "active"
}
