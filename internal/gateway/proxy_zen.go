package gateway

// 网关 zen chat 入口与探活判定（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/kit"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

func CORSHandler(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, x-api-key, anthropic-version, anthropic-beta, x-freepi-session, x-opencode-session")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		h(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeAPIError 统一错误信封 {"error":{"message":...,"type":...}}：此前
// gateway 内 60+ 处字面量各写一遍（map[string]any/string 两种内层、单行/
// 多行/字段序两种排布），收敛为一处。字段序与内层类型不影响 JSON 输出。
func writeAPIError(w http.ResponseWriter, status int, message, typ string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"message": message, "type": typ},
	})
}

// applyOverride 用 override.md 替换系统提示词。默认关闭：需设置
// APPLY_SYSTEM_PROMPT_OVERRIDE=true 才启用（编码 IDE / Agent 保留自己的提示词）。
func applyOverride(params map[string]any) {
	if !SystemPromptOverrideEnabled() {
		return
	}
	override := loadOverrideContent()
	if override == "" {
		return
	}
	if msgs, ok := params["messages"].([]any); ok {
		found := false
		for _, m := range msgs {
			if mm, ok := m.(map[string]any); ok {
				if mm["role"] == "system" {
					mm["content"] = override
					found = true
					break
				}
			}
		}
		if !found {
			params["messages"] = append([]any{map[string]any{"role": "system", "content": override}}, msgs...)
		}
	}
}

// handleZenChat opencode zen 免费模型分支: 压缩 -> 上游 -> 透传,并记录统计
func handleZenChat(w http.ResponseWriter, r *http.Request, params map[string]any) {
	model, _ := params["model"].(string)
	zm, ok := resolveZenFreeModel(model)
	if !ok {
		writeAPIError(w, http.StatusBadRequest, fmt.Sprintf("model %q is not a free zen model", model), "invalid_request_error")
		return
	}
	isStream, _ := params["stream"].(bool)

	sid := requestSessionID(params, r.Header)
	out := maybeCompact(params, zm, sid)
	if out.Changed {
		log.Printf("  zen: %s", out.Note)
	}

	// 端点自适应：Upstream=="" 的模型先走 chat/completions；若上游报
	// "wrong-endpoint"（500/400 系列 + 端点错误特征），学习为 responses 并
	// 本次直接改走原生 responses 路径重试。muse-spark 等已知 responses 模型
	// 仍由 Upstream 字段直达，无额外探测开销。
	// （trade-off 记录：曾考虑按目录 provider.npm 推断端点，但 29 个免费模型
	// 中 23 个无 npm 字段、无规律可循——运行时探测是唯一可靠信号。）
	if zm.Upstream == "responses" {
		captureZenRequest("responses-native", params, r.Header)
		_ = handleZenResponsesNative(w, r, params, zm)
		return
	}

	// 抓包点必须在上游调用之前：目的是记录"客户端到底发了什么"，
	// 即便这次请求随后 429，抓包文件仍然落地，才能与失败日志对上时间。
	captureZenRequest("chat", params, r.Header)
	resp, _, err := callZenAPI(r.Context(), params, true)
	if err != nil && isWrongEndpoint(err) {
		// 只在另一个端点真的成功后才持久化"该模型走 responses"。
		//
		// 裸 500 既是"走错端点"的信号，也是上游瞬时故障的形态（实测 muse-spark
		// 在正确端点上也会偶发 {"error":"Internal server error"}）。未经验证就落盘
		// 会把 chat 原生模型永久翻到 responses —— 目录同步不会改写既有条目的
		// Upstream，只能靠人工删文件恢复。先重试、成功才学。
		log.Printf("  zen endpoint probe: model=%s chat/completions rejected (%v), retrying responses",
			zm.ID, kit.Truncate(err.Error(), 120))
		if handleZenResponsesNative(w, r, params, zm) {
			learnZenEndpoint(zm.ID, "responses")
		} else {
			log.Printf("  zen endpoint probe: model=%s responses retry also failed, NOT learning", zm.ID)
		}
		return
	}
	if err != nil {
		log.Printf("  zen api error: %v", err)
		writeUpstreamAPIError(w, zm.ID, err, zenClientErrorStatus(err))
		return
	}
	defer resp.Body.Close()

	usedKey := takeUsedKey(resp)
	usageFn := func(u map[string]any) {
		recordZenKeyTokens(usedKey, usageTokens(u, params))
	}
	if isStream {
		// 首次尝试用上面已建立的响应（含端点自适应结果）；重试重新 callZenAPI
		//（端点已由本次调用验证/学习，重试不会走错端点）。
		firstUsed := false
		handleStreamBufferedGeneric(w, r, "zen", params, func(ctx context.Context) (*http.Response, func(map[string]any), error) {
			if !firstUsed {
				firstUsed = true
				return resp, usageFn, nil
			}
			r2, _, err := callZenAPI(ctx, params, true)
			if err != nil {
				return nil, nil, err
			}
			uk := takeUsedKey(r2)
			return r2, func(u map[string]any) { recordZenKeyTokens(uk, usageTokens(u, params)) }, nil
		})
		return
	}
	// FreeTier gate 要求上游恒 stream=true（buildZenBody 恒注入）；非流式
	// 客户端在此把上游 chat SSE 聚合回 chat JSON，语义与直连非流式一致。
	finishZenChatNonStream(r.Context(), w, resp, zm, params, usageFn, zenGuardMapping(params))
}

// handleZenChatDirect chat/completions 直调（端点自适应的反向纠错口：
// responses 路径上报"该用 chat"时，学回 chat 后经此重试，避免递归回主入口）。
func handleZenChatDirect(w http.ResponseWriter, r *http.Request, params map[string]any, zm *ZenModel) {
	isStream, _ := params["stream"].(bool)
	resp, _, err := callZenAPI(r.Context(), params, true)
	if err != nil {
		log.Printf("  zen api error: %v", err)
		writeUpstreamAPIError(w, zm.ID, err, zenClientErrorStatus(err))
		return
	}
	defer resp.Body.Close()
	usedKey := takeUsedKey(resp)
	usageFn := func(u map[string]any) {
		recordZenKeyTokens(usedKey, usageTokens(u, params))
	}
	if isStream {
		firstUsed := false
		handleStreamBufferedGeneric(w, r, "zen", params, func(ctx context.Context) (*http.Response, func(map[string]any), error) {
			if !firstUsed {
				firstUsed = true
				return resp, usageFn, nil
			}
			r2, _, err := callZenAPI(ctx, params, true)
			if err != nil {
				return nil, nil, err
			}
			uk := takeUsedKey(r2)
			return r2, func(u map[string]any) { recordZenKeyTokens(uk, usageTokens(u, params)) }, nil
		})
		return
	}
	finishZenChatNonStream(r.Context(), w, resp, zm, params, usageFn, zenGuardMapping(params))
}

// handleZenResponsesNative 原生 responses 端点模型（Upstream=="responses"）的
// chat 入口：上游走 callZenResponsesAPI，流式时把原生 SSE 转成 chat SSE
// 即时下发，非流式时把聚合好的 chat 直接呈现。统计/日志语义与 chat 路径一致。
// handleZenResponsesNative 走 zen 原生 responses 端点。返回 true 表示本次请求
// 已被成功应答（2xx 已写出）—— 端点学习的调用方据此判断"该模型真的该走 responses"，
// 避免把上游瞬时 500 当成端点信号持久化。
func handleZenResponsesNative(w http.ResponseWriter, r *http.Request, params map[string]any, zm *ZenModel) bool {
	clientStream, _ := params["stream"].(bool)
	// spark 等原生 responses 模型只接受 stream=true（官方 CLI 恒发 true；
	// stream=false（即使显式传）上游按"非 CLI"请求 403）。网关非流式请求
	// 在上游侧强制 stream=true 再聚合（与 cline 路由 force-stream 聚合约
	// 定一致），客户端仍按非流式接收。
	resp, _, err := callZenResponsesAPI(r.Context(), params, true)
	if err != nil {
		// 反向纠错：若 responses 路径上报"该用 chat"（未来反向模型），
		// 学回 chat 并改走 chat 路径重试一次。
		if isWrongEndpointResponses(err) {
			// 这里已经学到了正确答案（该走 chat），不能再让调用方把
			// "responses 可用"落盘覆盖掉它 —— 返回 false 表示"不要记 responses"。
			// 早先返回 true，调用方据此 learnZenEndpoint(zm.ID,"responses")，
			// 把刚学到的 chat 覆盖成刚被拒绝的 responses，模型就此永久钉死在
			// 错误端点上，每个请求白付两次失败往返。
			learnZenEndpoint(zm.ID, "")
			log.Printf("  zen endpoint auto-learn: model=%s responses rejected (%v), retrying chat",
				zm.ID, kit.Truncate(err.Error(), 120))
			handleZenChatDirect(w, r, params, zm)
			return false
		}
		log.Printf("  zen responses api error: %v", err)
		writeUpstreamAPIError(w, zm.ID, err, zenClientErrorStatus(err))
		return false
	}
	defer resp.Body.Close()
	usedKey := takeUsedKey(resp)
	usageFn := func(u map[string]any) {
		recordZenKeyTokens(usedKey, usageTokens(u, params))
	}

	if clientStream {
		if StreamBuffered() {
			// 缓冲模式：先聚合（保持 tool_calls/reasoning/usage 完整），写 200
			// 前过坏 tool_call 闸，再以 chat chunk 形态逐块发出。
			chat, aerr := responsesSSEToChat(resp)
			if aerr != nil {
				writeAPIError(w, http.StatusBadGateway, aerr.Error(), "api_error")
				return false
			}
			chat["model"] = zm.ID
			// 坏 tool_call 闸（2026-11-27 审计 G3）：聚合完成后、SSE 下发前拦截。
			if bad := guardBadToolCallsChat(chat, params, zenGuardMapping(params)); bad != "" {
				log.Printf("  zen responses-native stream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
				writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
				return false
			}
			emitChatAsSSE(w, chat, usageFn)
			return true
		}
		// 真流式：原生 responses SSE 增量转 chat SSE（2026-12-06 审计 S3），
		// 不聚合、不前置守卫——与 /v1/messages 原生真流式同语义。还原出口
		//（restoreWriter/textCallGW 包裹层）对增量 chunk 照常生效。
		streamChatFromResponses(w, resp.Body, zm.ID, params, usedKey)
		return true
	}
	// 非流式客户端：上游已强制 stream=true，resp.Body 是原生 responses SSE，
	// 先聚合成 chat 再按非流式呈现。
	chat, aerr := responsesSSEToChat(resp)
	if aerr != nil {
		writeAPIError(w, http.StatusBadGateway, aerr.Error(), "api_error")
		return false
	}
	chat["model"] = zm.ID
	// 坏 tool_call 闸（2026-11-27 审计 G3）：非流式呈现前拦截。
	if bad := guardBadToolCallsChat(chat, params, zenGuardMapping(params)); bad != "" {
		log.Printf("  zen responses-native nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
		writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
		return false
	}
	data, merr := json.Marshal(chat)
	if merr != nil {
		writeAPIError(w, http.StatusBadGateway, merr.Error(), "api_error")
		return false
	}
	handleNonStreamResponseWithUsage(w, &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(data)),
	}, usageFn, nil)
	return true
}

// emitChatAsSSE 把聚合好的 chat completions 按标准 chat SSE chunk 下发：
// role 首块 + 内容分片（每 ~2KB 一块）+ tool_calls（如有）+ usage 尾块 + [DONE]。
func emitChatAsSSE(w http.ResponseWriter, chat map[string]any, usageFn func(map[string]any)) {
	flusher := beginSSE(w)
	flush := func() {
		if flusher != nil {
			flusher.Flush()
		}
	}
	emit := func(obj map[string]any) {
		data, _ := json.Marshal(obj)
		w.Write(append(append([]byte("data: "), data...), '\n', '\n'))
		flush()
	}
	model, _ := chat["model"].(string)
	msg, _ := getNested(chat, "choices", 0, "message").(map[string]any)
	if msg == nil {
		msg = map[string]any{}
	}
	finish, _ := getNested(chat, "choices", 0, "finish_reason").(string)
	chunk := func(delta map[string]any, fr any) {
		emit(map[string]any{
			"id":      fmt.Sprintf("chatcmpl-%x", time.Now().UnixNano()),
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   model,
			"choices": []any{map[string]any{
				"index":         0,
				"delta":         delta,
				"finish_reason": fr,
			}},
		})
	}
	chunk(map[string]any{"role": "assistant"}, nil)
	content, _ := msg["content"].(string)
	for len(content) > 0 {
		n := 2048
		if len(content) <= n {
			// 必须用 <=：内容长度正好是 2048 的整数倍时，下面探测 content[n]
			// 会越界 panic（len==2048 时 content[2048] 下标越界）。recover 兜得住，
			// 但 SSE 头已经发出去了，客户端只会看到一条没有 finish_reason /
			// [DONE] 的截断流。
			n = len(content)
		} else {
			// 不能在多字节字符中间切断：SSE 消费端逐块做 UTF-8 解码，半个字符会被
			// 替换成 U+FFFD 永久污染正文（中文/emoji 尤甚）。退到完整 rune 边界。
			for n > 0 && !utf8.RuneStart(content[n]) {
				n--
			}
			if n == 0 {
				// UTF-8 单字符最多 4 字节，正常不会走到；兜底避免死循环
				n = 2048
			}
		}
		chunk(map[string]any{"content": content[:n]}, nil)
		content = content[n:]
	}
	if tcs, ok := msg["tool_calls"].([]any); ok && len(tcs) > 0 {
		for i, tc := range tcs {
			tcm, _ := tc.(map[string]any)
			if tcm == nil {
				continue
			}
			fn, _ := tcm["function"].(map[string]any)
			if fn == nil {
				fn = map[string]any{}
			}
			id, _ := tcm["id"].(string)
			name, _ := fn["name"].(string)
			args, _ := fn["arguments"].(string)
			chunk(map[string]any{"tool_calls": []any{map[string]any{
				"index": i,
				"id":    id,
				"type":  "function",
				"function": map[string]any{
					"name":      name,
					"arguments": args,
				},
			}}}, nil)
		}
	}
	if u, ok := chat["usage"].(map[string]any); ok && len(u) > 0 {
		if usageFn != nil {
			usageFn(u)
		}
		chunk(map[string]any{}, nil)
		last := map[string]any{
			"id":      fmt.Sprintf("chatcmpl-%x", time.Now().UnixNano()),
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   model,
			"choices": []any{map[string]any{
				"index":         0,
				"delta":         map[string]any{},
				"finish_reason": finish,
			}},
			"usage": u,
		}
		emit(last)
	} else {
		chunk(map[string]any{}, finish)
	}
	w.Write([]byte("data: [DONE]\n\n"))
	flush()
}

// asInt 把数值型 any 转为 int（客户端 JSON 解码得到 float64，
// anthropic/responses 内部转换路径写入 int/int64）。
func usageFromChatPayload(body string) map[string]any {
	first := ""
	for _, l := range strings.Split(body, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			first = t
			break
		}
	}
	if first != "" && !isSSELine(first) {
		var obj map[string]any
		if json.Unmarshal([]byte(body), &obj) == nil {
			if d, ok := obj["data"].(map[string]any); ok {
				if _, has := d["usage"]; has {
					obj = d
				}
			}
			if u, ok := obj["usage"].(map[string]any); ok {
				return u
			}
		}
		return nil
	}
	var usage map[string]any
	for _, l := range strings.Split(body, "\n") {
		if !strings.HasPrefix(l, "data:") {
			continue
		}
		payload := strings.TrimSpace(l[5:])
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		if d, ok := obj["data"].(map[string]any); ok {
			obj = d
		}
		if u, ok := obj["usage"].(map[string]any); ok && len(u) > 0 {
			usage = u
		}
	}
	return usage
}

// ProbeBodyVerdict Test 探测响应体判定（2026-11-26 凭据 11 事故加固）：
// HTTP 200 不再直接判成功——绑定出口故障时链路中间层可能截胡并返回
// 200 + HTML 拦截页，请求根本没到上游，只看状态码会"测试通过但 token 不动"
// 的假阳性。判定升级为"响应体是合法 API 响应且含模型输出证据"：
//
//   - SSE 流：必须存在至少一个 data 帧解析为 JSON 且含 choices/usage；
//     纯 [DONE]/心跳不算证据；
//   - 非 SSE：整段 JSON 解析成功且含 choices/usage（含 {data:{...}} 包裹）；
//     带 error 字段按"上游错误体"报因；
//   - HTML（<!DOCTYPE/<html）→ 明确报"出口拦截页/代理劫持"；
//
// 返回 (是否通过, 失败原因)。原因按"一眼可识别"口径写短语（2026-11-26 用户定：
// toast 只显示关键信息），不携带 body 转储——HTML 内容没有诊断价值，未知形态
// 只带 80 字节摘要。通过时调用方再从同一份 body 提取 usage 记账。
func ProbeBodyVerdict(body string) (ok bool, reason string) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return false, "empty body"
	}
	lower := strings.ToLower(trimmed)
	if strings.Contains(lower, "<!doctype html") || strings.Contains(lower, "<html") {
		return false, "HTML intercept page (exit hijack?)"
	}
	lines := strings.Split(trimmed, "\n")
	first := ""
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" {
			first = t
			break
		}
	}
	if first != "" && isSSELine(first) {
		// SSE 流（与 collectStreamResponse 同判据：首个非空行是 SSE 语法）。
		// 心跳注释/event 行都同属一个流，证据只认带 choices/usage 的 data 帧。
		for _, l := range lines {
			if !strings.HasPrefix(l, "data:") {
				continue
			}
			payload := strings.TrimSpace(l[5:])
			if payload == "" || payload == "[DONE]" {
				continue
			}
			var obj map[string]any
			if json.Unmarshal([]byte(payload), &obj) != nil {
				continue
			}
			if probeBodyHasEvidence(obj) {
				return true, ""
			}
		}
		return false, "SSE stream without model output"
	}
	// 非 SSE：整段按 JSON 处理。
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return false, "non-API body: " + kit.Truncate(trimmed, 80)
	}
	if e, exists := obj["error"]; exists && e != nil {
		msg := ""
		if em, isMap := e.(map[string]any); isMap {
			msg, _ = em["message"].(string)
		}
		if msg == "" {
			msg = kit.Truncate(fmt.Sprint(e), 120)
		}
		return false, "upstream error: " + msg
	}
	if d, isMap := obj["data"].(map[string]any); isMap {
		obj = d
	}
	if probeBodyHasEvidence(obj) {
		return true, ""
	}
	return false, "no model output: " + kit.Truncate(trimmed, 80)
}

// probeBodyHasEvidence 判定单个 JSON 对象是否含模型输出证据。
func probeBodyHasEvidence(obj map[string]any) bool {
	if c, ok := obj["choices"].([]any); ok && len(c) > 0 {
		return true
	}
	if u, ok := obj["usage"].(map[string]any); ok && len(u) > 0 {
		return true
	}
	// responses 上游完成帧形态：{"type":"response.completed","response":{...}}。
	if r, ok := obj["response"].(map[string]any); ok && len(r) > 0 {
		return true
	}
	return false
}

// takeUsedKey 从上游 resp 取出实际服务的 key 并删头（防透传客户端）。
func takeUsedKey(resp *http.Response) string {
	if resp == nil {
		return ""
	}
	k := resp.Header.Get("X-Afree-Used-Key")
	resp.Header.Del("X-Afree-Used-Key")
	return k
}
