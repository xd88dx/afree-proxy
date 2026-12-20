package gateway

// /v1 网关核心（2026-11-18 结构重构 gateway 批，自 app/proxy.go 迁入）：
// 三端点（chat/messages/responses）handler、API key 鉴权、模型分发链、
// SSE 缓冲聚合重试、anthropic↔openai 翻译、/v1/models 聚合与 served gate、
// 请求日志路由归类。装配根（app）负责 mux 注册与子系统启动。

import (
	"bufio"
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/reqlog"
	"afree-proxy/internal/toolrename"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/xhxwork"
	"afree-proxy/internal/zen"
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

// ---- cline 流式缓冲转发 + 中断重试 ----
// 背景：上游 cline 流中断率极高（实测 24h 内 61%），旧直通路径把截断流发
// 给下游后，error 事件被 newapi→openai SDK 链路吞掉，客户端（hermes 等
// agent）把半截文本当正常完成 → "伪完成"、任务静默停止。
// 方案：上游 SSE 先完整缓冲、拿到 finish/[DONE] 才整体回放；中途断流则
// 换账号重试整个请求（沿用现有 failover 通道，每账号仍走自己的绑定出口，
// 隔离语义不变）。代价：免费账号 prompt 重复计费 + 每次重试数秒延迟。

var reqIDSeq atomic.Uint64

func newReqID() string {
	return fmt.Sprintf("%x-%d", time.Now().UnixNano()&0xffffff, reqIDSeq.Add(1))
}

// sseBufferLimit 单次尝试的上游 SSE 缓冲上限。cline 响应通常 <100KB，
// 16MB 是极端防御值：超限说明响应异常巨大，重试无意义。
const sseBufferLimit = 16 << 20

// readBodyBounded 带上限的全量读：超过 limit 视为上游异常输出，返回错误
// 而不是把请求内存吃穿——与 bufferUpstreamSSE 的 sseBufferLimit 同一防御，
// 供各缓冲分支统一使用（2026-12-07 审计 #6：此前 io.ReadAll 无界）。
func readBodyBounded(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("upstream body exceeds %d bytes limit", limit)
	}
	return b, nil
}

// decodeUpstreamJSON 有界解码上游 JSON：与 readBodyBounded 同口径，防止无界
// 响应体把进程内存吃穿。
func decodeUpstreamJSON(r io.Reader, limit int64, out any) error {
	b, err := readBodyBounded(r, limit)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

// cappedSSEReader 读前计数限幅（F4）：累计读满 left 后返回错误，单行拼装
// 在 ReadString 层面即被拦住。left 取 limit+1 与 readBodyBounded 同口径。
type cappedSSEReader struct {
	r    io.Reader
	left int64
}

func (c *cappedSSEReader) Read(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, fmt.Errorf("sse buffer limit %d exceeded", sseBufferLimit)
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	return n, err
}

// upstreamJSONError 非流式上游 JSON 的 error 键上抛（2026-12-13 F1）：
// 与 collectStreamResponse 的非 SSE 分支同口径——否则上游 200 回
// {"error":{...}} 会被原样当成功下发。解包后/解包前双查：外层 obj 与
// 内层 data 都查。返回非空即错误文案。
func upstreamJSONError(obj map[string]any) string {
	check := func(m map[string]any) string {
		if m == nil {
			return ""
		}
		e, ok := m["error"]
		if !ok || e == nil {
			return ""
		}
		if em, ok := e.(map[string]any); ok {
			if msg, _ := em["message"].(string); msg != "" {
				return msg
			}
		}
		return strings.TrimSpace(fmt.Sprint(e))
	}
	if msg := check(obj); msg != "" {
		return msg
	}
	if d, ok := obj["data"].(map[string]any); ok {
		return check(d)
	}
	return ""
}

// bufferUpstreamSSE 完整读一份上游 SSE，不向客户端写任何字节。
// 返回：原始行（保持逐字透传的回放保真度）、usage（成功时记账用）、
// complete（看到 finish_reason 非空或 [DONE]）、中断错误。
// bufferedSSEComplete 对已缓冲（[]byte/[]string）的 SSE 体判终局完整性：
// 见到 finish_reason 非空或 [DONE] 且无帧内 error 才算 complete。与
// bufferUpstreamSSE 的流式判据同口径，供“先 readBodyBounded 再写的缓冲分支”
// 在写头前上抛截断/错误帧（2026-12-13 F1）。
func bufferedSSEComplete(lines []string) (complete bool, frameErr string) {
	_, frameErr = scanBufferedSSE(lines)
	for _, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		payload := strings.TrimSpace(trimmed[5:])
		if payload == "[DONE]" {
			complete = true
			continue
		}
		if payload == "" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		if d, ok := obj["data"].(map[string]any); ok {
			if _, has := d["choices"]; has {
				obj = d
			}
		}
		if chs, ok := obj["choices"].([]any); ok {
			for _, c := range chs {
				if cm, ok := c.(map[string]any); ok && cm["finish_reason"] != nil {
					complete = true
				}
			}
		}
	}
	if frameErr != "" {
		complete = false
	}
	// 非 SSE 首行（纯 JSON 错误体/垃圾）无任何 complete 信号 → incomplete，
	// 由调用方按上游错误改判 502（与 collectStreamResponse 首行判据同口径）。
	return complete, frameErr
}

func bufferUpstreamSSE(body io.Reader) (lines []string, usage map[string]any, complete bool, brk error) {
	total := 0
	// 读前限幅（2026-12-13 F4）：计数 reader 在拼行前拦截——单行无换行时
	// ReadString 会先把整行拼进内存，事后判 total 拦不住无界单行。
	reader := bufio.NewReader(&cappedSSEReader{r: body, left: sseBufferLimit + 1})
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				// 干净 EOF：若已看到 finish/[DONE] 即完整；否则视为中断
				if strings.TrimSpace(line) != "" {
					lines = append(lines, line)
					total += len(line)
				}
				if !complete {
					brk = io.ErrUnexpectedEOF
				}
				return lines, usage, complete, brk
			}
			// 真实读错误（连接重置/取消等）
			return lines, usage, false, err
		}
		total += len(line)
		if total > sseBufferLimit {
			return lines, usage, false, fmt.Errorf("sse buffer limit %d exceeded", sseBufferLimit)
		}
		lines = append(lines, line)

		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		payload := strings.TrimSpace(trimmed[5:])
		switch {
		case payload == "[DONE]":
			complete = true
		case payload != "":
			var obj map[string]any
			if json.Unmarshal([]byte(payload), &obj) != nil {
				continue
			}
			// 部分 cline 响应包 {data:{...}}，与直通路径同款解包
			if d, ok := obj["data"].(map[string]any); ok {
				if _, has := d["choices"]; has {
					obj = d
				}
			}
			if u, ok := obj["usage"].(map[string]any); ok && len(u) > 0 {
				usage = u
			}
			if choices, ok := obj["choices"].([]any); ok {
				for _, c := range choices {
					cm, ok := c.(map[string]any)
					if !ok {
						continue
					}
					if fr := cm["finish_reason"]; fr != nil {
						complete = true
					}
				}
			}
		}
	}
}

// streamAttemptFn 一次上游尝试：返回响应与该次尝试的记账回调（绑定本次
// 实际服务的账号/key，由各平台 attempt 闭包构造）。
type streamAttemptFn func(ctx context.Context) (*http.Response, func(map[string]any), error)

// scanBufferedSSE 从缓冲的 SSE 行里提取自愈记账所需的两件事：
// 上游自报的 model（取最后一个非空值，{data:{...}} 包裹形态先解包）与
// 帧内 error 事件的 message（流式路径错误帧会原样转发给客户端，这里只负责
// 让记账知道它发生过）。都不存在时返回空串。
func scanBufferedSSE(lines []string) (servedModel, frameErr string) {
	for _, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		payload := strings.TrimSpace(trimmed[5:])
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		if d, ok := obj["data"].(map[string]any); ok {
			if _, has := d["choices"]; has {
				obj = d
			}
		}
		if m, ok := obj["model"].(string); ok && m != "" {
			servedModel = m
		}
		if e, ok := obj["error"]; ok && e != nil {
			msg := ""
			if em, ok := e.(map[string]any); ok {
				msg, _ = em["message"].(string)
			}
			if msg == "" {
				msg = strings.TrimSpace(fmt.Sprint(e))
			}
			if msg != "" && msg != "<nil>" {
				frameErr = msg
			}
		}
	}
	return servedModel, frameErr
}

// bufferedSSEHasContent 判断缓冲 SSE 里是否吐过客户端可见的正文（文本/推理/
// 工具调用）。纯 error 帧缓冲（心跳注释 + error 帧 + [DONE]，连 role 占位都
// 没有）不算内容——网关据此把伪成功改判 502（见 handleStreamBufferedGeneric）。
// role 占位块（content 为空串）与 usage 帧不算；anthropic 形态按 content_block
// 帧判定。
func bufferedSSEHasContent(lines []string) bool {
	for _, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		payload := strings.TrimSpace(trimmed[5:])
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		if d, ok := obj["data"].(map[string]any); ok {
			if _, has := d["choices"]; has {
				obj = d
			}
		}
		if choices, ok := obj["choices"].([]any); ok {
			for _, c := range choices {
				cm, ok := c.(map[string]any)
				if !ok {
					continue
				}
				if sseDeltaHasContent(cm["delta"]) || sseDeltaHasContent(cm["message"]) {
					return true
				}
			}
		}
		if t, _ := obj["type"].(string); strings.HasPrefix(t, "content_block") {
			return true
		}
	}
	return false
}

// sseDeltaHasContent 判定单个 delta/message 对象是否携带非空正文/推理/工具调用。
func sseDeltaHasContent(v any) bool {
	dm, ok := v.(map[string]any)
	if !ok {
		return false
	}
	if s, _ := dm["content"].(string); s != "" {
		return true
	}
	if s, _ := dm["reasoning_content"].(string); s != "" {
		return true
	}
	if tc, ok := dm["tool_calls"].([]any); ok && len(tc) > 0 {
		return true
	}
	return false
}

// handleStreamBufferedGeneric 流式出口（2026-12-05 改为模式闸）：
//   - STREAM_ATTEMPT 非空（StreamBuffered）：上游 SSE 先完整缓冲、拿 finish/
//     [DONE] 才回放；中途断流整单重试；写 200 前过守卫（坏工具调用 / freepi
//     拒绝 / 纯错误帧）。
//   - 为空：单次尝试、真流式逐帧转发，不缓冲、不重试、不做前置守卫。
func handleStreamBufferedGeneric(w http.ResponseWriter, r *http.Request, plat string, params map[string]any, attempt streamAttemptFn, forceBuffer ...bool) {
	model, _ := params["model"].(string)
	forced := len(forceBuffer) > 0 && forceBuffer[0]
	if !StreamBuffered() && !forced {
		liveChatAttempt(w, r, plat, model, params, attempt)
		return
	}
	rid := newReqID()
	toolCount := 0
	if tools, ok := params["tools"].([]any); ok {
		toolCount = len(tools)
	}
	log.Printf("  [%s] client(%s): stream=true (buffered) tools=%d model=%s", rid, plat, toolCount, model)

	var lastBrk error
	for n := 1; n <= StreamMaxAttempts(); n++ {
		if r.Context().Err() != nil {
			log.Printf("  [%s] client gone before attempt %d, abort", rid, n)
			return
		}
		resp, usageFn, err := attempt(r.Context())
		if err != nil {
			log.Printf("  [%s] %s attempt %d/%d api error: %v", rid, plat, n, StreamMaxAttempts(), err)
			// zen 的 429 透传给客户端退避；cline 等平台错误非 zenHTTPError，仍回 502；
			// 上下文溢出签名统一改写 400 context_length_exceeded（见 context_overflow.go）
			writeUpstreamAPIError(w, model, err, zenClientErrorStatus(err))
			return
		}
		lines, usage, complete, brk := bufferUpstreamSSE(resp.Body)
		resp.Body.Close()
		if complete {
			// 只把成功这次的上游消耗记账（中断的尝试不重复记账）。
			// usage 为 nil 时也要调用：usageTokens 会退回入站请求估算兜底，
			// 上游末帧没给 usage 不能记成 0（2026-10-29）。
			if usageFn != nil {
				usageFn(usage)
			}
			if n > 1 {
				log.Printf("  [%s] %s attempt %d/%d recovered after %d break(s)", rid, plat, n, StreamMaxAttempts(), n-1)
				reqlog.SetUpstreamNote(r.Context(), fmt.Sprintf("%d次中断已重试", n-1))
			}
			// 模型级自愈记账（上游 2026-11-08 修复的本地等价实现）：流式是
			// 客户端主力路径，success 只在非流式聚合分支记的话，一个到过阈值
			// 的模型 streak 永远清不掉——之后每次模型级错误都再冷却 30 分钟。
			// 优先帧内自报 model（上游真实服务的模型）；帧内缺失时按两种键
			// 形态回查 cline 缓存（zen 等其他平台不在该缓存，no-op）。帧内
			// error 事件已随流原样转发给客户端，此处按模型级失败记账。
			served, frameErr := scanBufferedSSE(lines)
			if served == "" {
				cline.ModelsMu.Lock()
				if key, ok := cline.ClineListLookupLocked(model); ok {
					served = key
				}
				cline.ModelsMu.Unlock()
			}
			if served != "" {
				if frameErr != "" {
					cline.RecordModelFailure(served, http.StatusOK, frameErr)
				} else {
					cline.RecordModelSuccess(served)
				}
			}
			// 纯 error 帧缓冲（无任何正文，2026-11-11 用户定）：afree 尚未向
			// 客户端提交任何字节，直接改判 502——日志/agent 拿到真实失败语义
			//（与"全部尝试中断"同款响应形态），不再出现"200+error 帧"伪成功。
			// 先吐过正文才断流的残余形态仍回放 200 + error 帧（半截结果对
			// 客户端仍有价值，Error 列已如实标记、面板琥珀色）。
			if frameErr != "" && !bufferedSSEHasContent(lines) {
				log.Printf("  [%s] %s buffered stream error-only (no content), returning 502: %s",
					rid, plat, kit.Truncate(frameErr, 200))
				writeAPIError(w, http.StatusBadGateway, kit.Truncate(frameErr, 300), "upstream_error")
				return
			}
			// DSML / 空参数坏工具调用兜底（2026-11-25）：响应已完整缓冲、尚未向
			// 客户端写任何字节，可以在这里直接改判 502。此前 200 + 坏 tool_use
			// 被 new-api 记为成功交给 agent，Claude Code 因 command 缺失校验失败、
			// 任务静默终止；改成真实错误后 agent 可重试/报错。
			// zen 走域包出站 body 改名，判据须认假名（2026-11-27 审计 G2）。
			var ren *toolrename.Mapping
			if plat == toolrename.KindZen {
				ren = zenGuardMapping(params)
			}
			if bad := guardBadToolCalls(lines, params, ren); bad != "" {
				log.Printf("  [%s] %s buffered stream bad tool call, returning 502: %s",
					rid, plat, kit.Truncate(bad, 200))
				reqlog.SetUpstreamNote(r.Context(), "工具调用参数破损")
				writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
				return
			}
			// freepi 账号共享/轮转拒绝以 200 正文返回，结构性 error 检测抓不到；
			// 同一位置按文案判一次，命中 502 让 agent 停下而不是当正常回答收尾。
			if bad := guardFreepiRejectionSSE(r.Context(), lines, params); bad != "" {
				log.Printf("  [%s] %s buffered stream freepi rejection, returning 502: %s", rid, plat, bad)
				reqlog.SetUpstreamNote(r.Context(), "freepi 账号共享拒绝")
				writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
				return
			}
			replaySSE(w, lines, clientWantsStreamUsage(params))
			return
		}
		// 中断归因：ctx 已取消 = 下游先断开连带取消上游读，非上游故障
		if r.Context().Err() != nil {
			log.Printf("  [%s] %s attempt %d/%d stream broken, cause=client_gone (ctx canceled), %d lines buffered, no retry",
				rid, plat, n, StreamMaxAttempts(), len(lines))
			reqlog.SetUpstreamNote(r.Context(), "客户端断开")
			return
		}
		log.Printf("  [%s] %s attempt %d/%d stream broken, cause=upstream_break (%v), %d lines buffered, retrying",
			rid, plat, n, StreamMaxAttempts(), brk, len(lines))
		lastBrk = brk
	}
	// 全部尝试中断：尚未向客户端写过任何字节（缓冲模式），直接 502——
	// 语义正确（newapi 记为真实错误、openai SDK 抛异常走客户端重试）、
	// 面板 Error 列可见，不再伪造 200 + SSE error 事件。
	log.Printf("  [%s] %s all %d attempts broken, returning 502", rid, plat, StreamMaxAttempts())
	reqlog.SetUpstreamNote(r.Context(), fmt.Sprintf("%d次尝试均中断", StreamMaxAttempts()))
	msg := "upstream stream interrupted"
	if lastBrk != nil {
		msg = kit.Truncate("upstream stream interrupted: "+lastBrk.Error(), 300)
	}
	writeAPIError(w, http.StatusBadGateway, msg, "upstream_error")
}

// handleClineStreamBuffered cline 路由入口（账号 failover 在 callClineAPI 内，
// 每次 attempt 由 callClineAPI 自选账号并走其绑定出口）。
func handleClineStreamBuffered(w http.ResponseWriter, r *http.Request, params map[string]any, useProxies bool) {
	handleStreamBufferedGeneric(w, r, "cline", params, func(ctx context.Context) (*http.Response, func(map[string]any), error) {
		resp, acc, _, err := cline.CallAutoStream(ctx, params, true, useProxies)
		if err != nil {
			return nil, nil, err
		}
		// 注意：cline.CallAutoStream 对流式请求恒返回 streamed=false（直通语义），
		// 不能用它判断响应体形态——stream=true 时上游永远回 SSE，直接缓冲。
		return resp, cline.AccountUsageFn(acc, params), nil
	})
}

// replaySSE 逐字回放缓冲的上游 SSE（保真度与旧直通路径一致）。
// clientWantsStreamUsage 客户端是否自己要求了流式 usage 帧
// （stream_options.include_usage）。zen 路径为统计恒向上游要该帧，只有客户端
// 要了才原样透传（见 replaySSE）。
func clientWantsStreamUsage(params map[string]any) bool {
	so, ok := params["stream_options"].(map[string]any)
	if !ok {
		return false
	}
	v, _ := so["include_usage"].(bool)
	return v
}

// isUsageOnlyChunk 判断一帧是否为 stream_options.include_usage 产生的纯 usage 帧：
// choices 为空数组（或缺失）且带 usage。
func isUsageOnlyChunk(obj map[string]any) bool {
	u, ok := obj["usage"].(map[string]any)
	if !ok || len(u) == 0 {
		return false
	}
	raw, present := obj["choices"]
	if !present || raw == nil {
		return true
	}
	choices, _ := raw.([]any)
	return len(choices) == 0
}

// replaySSE 逐字回放缓冲的上游 SSE（保真度与旧直通路径一致）。
// keepUsageOnly=false 时吞掉纯 usage 收尾帧：zen 路径为拿 token 统计恒向上游
// 要 stream_options.include_usage，上游因此在末尾补一帧 choices=[]；客户端自己
// 没要 usage 时这帧是网关引入的额外数据，不下发。
func replaySSE(w http.ResponseWriter, lines []string, keepUsageOnly bool) {
	beginSSE(w)
	var sb strings.Builder
	for _, ln := range lines {
		if !keepUsageOnly {
			trimmed := strings.TrimSpace(ln)
			if strings.HasPrefix(trimmed, "data:") {
				var obj map[string]any
				if json.Unmarshal([]byte(strings.TrimSpace(trimmed[5:])), &obj) == nil && isUsageOnlyChunk(obj) {
					continue
				}
			}
		}
		sb.WriteString(ln)
		if !strings.HasSuffix(ln, "\n") {
			sb.WriteString("\n")
		}
	}
	w.Write([]byte(sb.String()))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func handleNonStreamResponseWithUsage(w http.ResponseWriter, upstream *http.Response, onUsage func(map[string]any), stops []string) {
	var raw map[string]any
	if err := decodeUpstreamJSON(upstream.Body, sseBufferLimit, &raw); err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error(), "parse_error")
		return
	}

	// Some Cline responses wrap in {data: {...}}
	// 必须先解包再取 usage（2026-10-29）：部分 cline 账号的非流式响应是
	// {data:{...Usage...}} 包装形态，此前在解包前取 raw["usage"] 取不到，
	// 该次消耗就完全记不上（面板"今日 token"恒为 0）。
	out := raw
	if data, ok := raw["data"]; ok {
		if d, ok := data.(map[string]any); ok {
			out = d
		}
	}
	if msg := upstreamJSONError(raw); msg != "" {
		writeAPIError(w, http.StatusBadGateway, "upstream error: "+msg, "upstream_error")
		return
	}

	if onUsage != nil {
		// u 可能为 nil/空：usageTokens 会退回入站请求估算兜底，因此无论上游
		// 给没给 usage 都要调用一次——否则兜底形同虚设，缺失时记为 0。
		u, _ := out["usage"].(map[string]any)
		onUsage(u)
	}

	out = normalizeOpenAIResponse(out)
	truncateAtStopSequences(out, stops)

	if msg, ok := getNested(out, "choices", 0, "message").(map[string]any); ok {
		tc, _ := msg["tool_calls"].([]any)
		content, _ := msg["content"].(string)
		log.Printf("  nonstream finish=%v tool_calls=%d content_len=%d",
			getNested(out, "choices", 0, "finish_reason"),
			len(tc), len(content))
	}

	writeJSON(w, http.StatusOK, out)
}

// stopSequencesFrom 从客户端请求中提取 stop 序列（OpenAI 允许 string 或 string[]）。
// json.RawMessage 也是 string 的底层类型但不能直接断言成 string —— Anthropic
// 转换路径写入的 stop 就是 RawMessage，漏掉它会让 /v1/messages 的
// stop_sequences 截断兜底整个失效。
func stopSequencesFrom(params map[string]any) []string {
	var stops []string
	addString := func(s string) {
		if s != "" {
			stops = append(stops, s)
		}
	}
	switch v := params["stop"].(type) {
	case string:
		addString(v)
	case json.RawMessage:
		var one string
		if json.Unmarshal(v, &one) == nil {
			addString(one)
			break
		}
		var many []string
		if json.Unmarshal(v, &many) == nil {
			for _, s := range many {
				addString(s)
			}
		}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok {
				addString(s)
			}
		}
	}
	return stops
}

// truncateAtStopSequences 在网关侧兜底执行 OpenAI 语义的 stop 截断：
// cline 上游对 stop 的执行不可靠（实测时而不截断、时而整体吞掉内容），
// 因此对非流式响应在返回前做确定性截断（截到最早出现的 stop 序列之前）。
// 流式透传路径不做缓冲截断，避免破坏 SSE 的逐块转发。
func truncateAtStopSequences(out map[string]any, stops []string) {
	if len(stops) == 0 {
		return
	}
	choices, ok := out["choices"].([]any)
	if !ok || len(choices) == 0 {
		return
	}
	choice, ok := choices[0].(map[string]any)
	if !ok {
		return
	}
	msg, ok := choice["message"].(map[string]any)
	if !ok {
		return
	}
	content, ok := msg["content"].(string)
	if !ok || content == "" {
		return
	}
	cut := -1
	for _, s := range stops {
		if i := strings.Index(content, s); i >= 0 && (cut < 0 || i < cut) {
			cut = i
		}
	}
	if cut >= 0 {
		msg["content"] = content[:cut]
	}
}

// toolAccum 流式工具调用累积器（按上游 index 分桶）
type toolAccum struct {
	call map[string]any
	args strings.Builder
}

// isSSELine 判断一行是否属于 SSE 语法（字段名 + 冒号，或注释行 ":..."）。
// 上游心跳（": keep-alive"）、event:/id:/retry: 行都与 data: 同属一个流。
func isSSELine(line string) bool {
	if strings.HasPrefix(line, ":") {
		return true // 注释/心跳
	}
	for _, f := range []string{"data:", "event:", "id:", "retry:"} {
		if strings.HasPrefix(line, f) {
			return true
		}
	}
	return false
}

// servedModelOf 取上游自报的模型名，取不到才回退到请求里的模型。
// 自愈记账必须记"真正干活的模型"：cline.NormalizeRequestModel 在缓存 miss 时会
// 返回默认模型，用它记账会把成功/失败记到别的模型头上。
func servedModelOf(resp map[string]any, requested string) string {
	if m, ok := resp["model"].(string); ok && m != "" {
		return m
	}
	return requested
}

// collectStreamResponse 把上游 chat SSE 聚合成一条 chat JSON。
//
// hintModel 用于自愈记账：上游可能在**发出任何帧之前**就报错（provider 整个
// 挂掉时就是这样，0 字节就 error 帧），此时帧里没有 model 字段可用，只能靠
// 调用方传入的模型名。传空串则退化为"只信帧内的 model"。
func collectStreamResponse(upstream *http.Response, hintModel ...string) (map[string]any, error) {
	// 自己关掉响应体：本函数把 body 整个读完，所有权理应在此结束。兄弟函数
	// responsesSSEToChat 一直这么做；这里不关会让连接既不回收也不复用，在长跑
	// 容器里按请求数泄漏（压缩路径每次摘要都走这条）。
	defer upstream.Body.Close()
	var (
		model        string
		content      strings.Builder
		reasoning    strings.Builder
		finishReason string
		sawDone      bool
		usage        map[string]any
		// 并行工具调用按上游 index 分桶累积（与 chatStreamToResponses 一致），
		// 上游交错下发 index 0/1/0/1 片段时单桶会互相污染
		pendingTools = map[int]*toolAccum{}
	)

	// 整段缓冲再逐行解析：能区分"真 SSE 流"与"上游 200 但返回 JSON 错误体"
	//（后者以单行 JSON 到达，无 data: 前缀；按 SSE 解析会得到空 200，把
	// 上游错误伪装成空成功）。
	// 有界全量读（2026-12-12 审计 P1）：此前 io.ReadAll 无界，异常上游
	// 可用巨型 body 吃穿内存；与 bufferUpstreamSSE/readBodyBounded 同一
	// 16MB 缓冲口径，超限按上游错误上抛由调用方重试/502。
	raw, readErr := readBodyBounded(upstream.Body, sseBufferLimit)
	if readErr != nil {
		return nil, fmt.Errorf("upstream read failed: %w", readErr)
	}
	body := string(raw)
	firstNonEmpty := ""
	for _, l := range strings.Split(body, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			firstNonEmpty = t
			break
		}
	}
	// 非 SSE：整段按 JSON 错误体处理（error/data/普通对象都透传给调用方）。
	// 判据是"首个非空行是否为 SSE 行"，而不是只看 data: —— 上游常在首个
	// data 块之前发心跳注释（mimo 实测 ": keep-alive"），把它当非 SSE 会让
	// 正常流被误判成 500 parse_error。
	if firstNonEmpty != "" && !isSSELine(firstNonEmpty) {
		var obj map[string]any
		if err := json.Unmarshal(raw, &obj); err == nil {
			// 带 error 的 JSON 是上游错误体：必须上抛。原样透传会让调用方把它
			// 当成功响应下发（无 choices → 客户端收到"空 200"，错误被吞掉）。
			if e, ok := obj["error"]; ok && e != nil {
				msg := ""
				if em, ok := e.(map[string]any); ok {
					msg, _ = em["message"].(string)
				}
				if msg == "" {
					msg = kit.Truncate(fmt.Sprint(e), 300)
				}
				return nil, fmt.Errorf("upstream error: %s", msg)
			}
			return obj, nil
		}
		if strings.Contains(strings.ToLower(body), "error") {
			return nil, fmt.Errorf("upstream returned non-SSE error body: %s", kit.Truncate(body, 300))
		}
		return nil, fmt.Errorf("upstream returned non-SSE body: %s", kit.Truncate(body, 300))
	}

	reader := bufio.NewReader(strings.NewReader(body))
	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			// 真实读错误（连接中断等）：把部分内容当成功返回会让客户端拿到
			// 截断的代码/工具参数还毫无察觉 —— 上抛由调用方返回 500 重试
			return nil, fmt.Errorf("upstream stream read failed after %d bytes: %w", content.Len(), err)
		}
		line = strings.TrimRight(line, "\r\n")

		if strings.HasPrefix(line, "data:") {
			payload := strings.TrimSpace(line[5:])
			if payload == "[DONE]" {
				sawDone = true
			}
			if payload == "" || payload == "[DONE]" {
				if err == io.EOF {
					break
				}
				continue
			}
			var obj map[string]any
			if json.Unmarshal([]byte(payload), &obj) != nil {
				continue
			}
			if data, ok := obj["data"]; ok {
				if d, ok := data.(map[string]any); ok {
					obj = d
				}
			}
			if m, ok := obj["model"].(string); ok && m != "" {
				model = m
			}
			if u, ok := obj["usage"].(map[string]any); ok && len(u) > 0 {
				usage = u
			}
			// SSE 帧里的 error 事件必须上抛：只凭"没有 choices"就 continue 会把
			// 上游故障静默成空成功（客户端收到 200 + 空内容）。无 choices 本身是
			// 合法的（纯 usage 收尾帧），所以判定条件是 error 键存在且渲染后非空。
			if e, ok := obj["error"]; ok && e != nil {
				msg := ""
				if em, ok := e.(map[string]any); ok {
					msg, _ = em["message"].(string)
				}
				if msg == "" {
					msg = strings.TrimSpace(fmt.Sprint(e))
				}
				if msg != "" && msg != "<nil>" {
					// 模型级自愈：provider 挂掉时上游仍然回 200，错误藏在 SSE
					// 帧里（2026-11-08 实测 laguna 就是这样，API 层完全看不出问题）。
					// 优先用帧内自报的 model；0 字节即报错时帧里没有 model，
					// 退回调用方给的 hintModel。
					failModel := model
					if failModel == "" && len(hintModel) > 0 {
						failModel = hintModel[0]
					}
					if failModel != "" {
						cline.RecordModelFailure(failModel, http.StatusOK, msg)
					}
					return nil, fmt.Errorf("upstream stream error after %d bytes: %s", content.Len(), msg)
				}
			}
			choices, _ := getNested(obj, "choices").([]any)
			if len(choices) == 0 {
				continue
			}
			choice, _ := choices[0].(map[string]any)
			if choice == nil {
				continue
			}
			delta, _ := choice["delta"].(map[string]any)
			if delta == nil {
				delta = choice
			}
			if fr, ok := choice["finish_reason"].(string); ok && fr != "" {
				finishReason = fr
			}
			if c, ok := delta["content"].(string); ok && c != "" {
				content.WriteString(c)
			}
			// 推理内容一并聚合（reasoning_content / reasoning）：Anthropic
			// 出口据此生成 thinking 块（2026-12-05）。
			if r, ok := delta["reasoning_content"].(string); ok && r != "" {
				reasoning.WriteString(r)
			} else if r, ok := delta["reasoning"].(string); ok && r != "" {
				reasoning.WriteString(r)
			}
			if tcRaw, ok := delta["tool_calls"].([]any); ok {
				for _, tc := range tcRaw {
					tcMap, _ := tc.(map[string]any)
					if tcMap == nil {
						continue
					}
					idx := 0
					if i, ok := tcMap["index"].(float64); ok {
						idx = int(i)
					}
					acc := pendingTools[idx]
					if acc == nil {
						acc = &toolAccum{call: map[string]any{
							"id":       tcMap["id"],
							"type":     "function",
							"function": map[string]any{"name": "", "arguments": ""},
						}}
						pendingTools[idx] = acc
					} else if id, ok := tcMap["id"].(string); ok && id != "" {
						// 后续分片才带到 id（部分上游首片 id 为空）——补齐，
						// 否则工具结果回传时 tool_call_id 对不上
						acc.call["id"] = id
					}
					if fn, ok := tcMap["function"].(map[string]any); ok {
						if n, ok := fn["name"].(string); ok && n != "" {
							acc.call["function"].(map[string]any)["name"] = n
						}
						// cline 上游在工具调用的起始分片发送 "arguments":""（空字符串）。
						// 空串必须整体跳过：若走对象分支会把空串序列化成字面量 ""
						// 追加进参数，最终得到 "\"\"\"\"{\"city\":...}" 这样的坏 JSON。
						if a, ok := fn["arguments"].(string); ok {
							if a != "" {
								acc.args.WriteString(a)
							}
						} else if aRaw, ok := fn["arguments"]; ok && aRaw != nil {
							// 某些上游一次性下发完整对象 —— 序列化后追加，不能丢弃
							if bts, merr := json.Marshal(aRaw); merr == nil {
								acc.args.WriteString(string(bts))
							}
						}
					}
				}
			}
		}
		if err == io.EOF {
			break
		}
	}
	// 按 index 顺序汇出工具调用。按 map 键排序而不是 i++ 递增：上游 index
	// 从 1 起跳（或缺号）时，递增式遍历会当场断链，后面的调用全部丢失。
	toolCalls := make([]any, 0, len(pendingTools))
	if len(pendingTools) > 0 {
		idxs := make([]int, 0, len(pendingTools))
		for i := range pendingTools {
			idxs = append(idxs, i)
		}
		sort.Ints(idxs)
		for _, i := range idxs {
			acc := pendingTools[i]
			acc.call["function"].(map[string]any)["arguments"] = chatToolArguments(acc.args.String())
			if id, ok := acc.call["id"].(string); !ok || id == "" {
				acc.call["id"] = fmt.Sprintf("call_%x_%d", time.Now().UnixNano(), i)
			}
			toolCalls = append(toolCalls, acc.call)
		}
	}

	message := map[string]any{
		"role":    "assistant",
		"content": content.String(),
	}
	if reasoning.Len() > 0 {
		message["reasoning_content"] = reasoning.String()
	}
	if len(toolCalls) > 0 {
		message["tool_calls"] = toolCalls
	}
	if finishReason == "" {
		if sawDone {
			// 上游以 [DONE] 收尾但从未给 finish_reason：终止形态完整，
			// 补合法值（空串对 OpenAI 方言客户端非法），与既有口径一致。
			finishReason = "stop"
		} else {
			// EOF 截断：既无 finish_reason 也无 [DONE]——上游中途断流。
			// （2026-12-12 审计 P1）此前静默 mend 成 stop，把半截文本/
			// 半截工具参数当正常完成下发，agent 静默终止且不知情。
			// 与 bufferUpstreamSSE 的 complete 判据同口径：上抛错误，
			// 由调用方走既有失败通道（重试/502），不在聚合层伪成功。
			return nil, fmt.Errorf("upstream stream ended without finish_reason or [DONE] after %d bytes (truncated)", content.Len())
		}
	}
	if len(toolCalls) == 0 && finishReason == "tool_calls" {
		// 反向 mend（2026-11-06，采纳自 magpie #4944 同款场景）：流中没有任何
		// delta 携带过工具调用，末帧却报 tool_calls——某些上游对纯文本回合也
		// 这样收尾，agent 客户端会把每个这样的回合当成"调用被丢弃"而重新
		// prompt（Cline/Claude Code 实测三连重发）。改判 stop，纯文本回合照常
		// 收尾；有调用的回合不受影响，下方正向 mend 照常工作。
		finishReason = "stop"
	}
	if len(toolCalls) > 0 && finishReason == "stop" {
		// 有工具调用却报 stop：agent 循环会把它当普通回复收尾，不再执行工具。
		// length（被截断）保持原样，客户端应丢弃半截调用。
		finishReason = "tool_calls"
	}
	choice := map[string]any{
		"index":         0,
		"message":       message,
		"finish_reason": finishReason,
	}
	out := map[string]any{
		"id":      "chatcmpl_" + fmt.Sprintf("%x", time.Now().UnixMilli()),
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   model,
		"choices": []any{choice},
	}
	if usage != nil {
		out["usage"] = usage
	}
	return out, nil
}

// clineHeaderWatchdog 给单次上游尝试加“响应头看门狗”：派生一个可取消 ctx + 定时
// 取消。返回的 stop 必须在 client.Do 返回后立刻调用（成功/失败都要），它停掉定时器
// 并回报看门狗是否已经触发。
//
// 为什么不能直接用 context.WithTimeout：请求 ctx 控制整个请求（含 body 读取），
// 超时到达会把已建立的长流也掐断。此处的定时器只在“响应头还没到”时取消，头一到
// 就 Stop，SSE 之后跑多久都不受它影响。
// withStreamUsage 我们（而非客户端）替上游打开流式时补 stream_options
// .include_usage：不带该参数的上游 SSE 不吐 usage，聚合回 JSON 后 usage 缺失，
// 账号记账与请求日志的 token 列会整体空掉。客户端自己带了 stream_options 时
// 原样尊重，不覆盖。
func withStreamUsage(params map[string]any) {
	if params == nil {
		return
	}
	if _, ok := params["stream_options"]; ok {
		return
	}
	params["stream_options"] = map[string]any{"include_usage": true}
}

// finishZenChatNonStream 非流式 zen 应答收尾（chat 形态）：上游已被强制
// stream=true，此处把 chat SSE 聚合回 chat JSON 再呈现。handleZenChat /
// handleZenChatDirect 共用同一序列，避免 copy-paste 漂移。ren 为 zen 出站改名
// 映射（zen 调用方传 zenGuardMapping(params)；freepi/other 复用方 params 已
// 就地改写，传 nil——2026-11-27 审计 G2）。
func finishZenChatNonStream(ctx context.Context, w http.ResponseWriter, resp *http.Response, zm *ZenModel, params map[string]any, usageFn func(map[string]any), ren *toolrename.Mapping) {
	chat, aerr := collectStreamResponse(resp)
	if aerr != nil {
		writeUpstreamAPIError(w, zm.ID, aerr, http.StatusInternalServerError)
		return
	}
	if usageFn != nil {
		// usage 缺失也要调（usageTokens 会回落入站估算兜底），与其余出口同口径。
		u, _ := chat["usage"].(map[string]any)
		usageFn(u)
	}
	chat["model"] = zm.ID
	chat = normalizeOpenAIResponse(chat)
	truncateAtStopSequences(chat, stopSequencesFrom(params))
	// 非流式出口同样拦下坏工具调用（2026-11-25）：此处尚未写 200，
	// 与流式路径共用判据，避免 new-api 把 200 + 空 tool_use 记为成功。
	if bad := guardBadToolCallsChat(chat, params, ren); bad != "" {
		log.Printf("  nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
		writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
		return
	}
	// freepi 账号共享/轮转拒绝是 200 + 正文，结构性检测抓不到；写 200 前按
	// 文案判一次，命中 502 让 agent 停下而不是把拒绝当正常回答收尾。
	if bad := guardFreepiRejectionChat(ctx, chat, params); bad != "" {
		log.Printf("  nonstream freepi rejection, returning 502: %s", bad)
		writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
		return
	}
	writeJSON(w, http.StatusOK, chat)
}

// Anthropic Messages API support
type anthropicMsg struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type toolAccumulator struct {
	index   int
	id      string
	name    string
	args    strings.Builder
	emitted bool
}

type anthropicReq struct {
	Model       string          `json:"model"`
	MaxTokens   int             `json:"max_tokens"`
	Messages    []anthropicMsg  `json:"messages"`
	System      json.RawMessage `json:"system,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
	TopP        *float64        `json:"top_p,omitempty"`
	TopK        *int            `json:"top_k,omitempty"`
	Stop        json.RawMessage `json:"stop_sequences,omitempty"`
	Tools       json.RawMessage `json:"tools,omitempty"`
	ToolChoice  json.RawMessage `json:"tool_choice,omitempty"`
	// Thinking extended thinking 请求（2026-12-06 审计 S2 落地，用户定）：
	// {"type":"enabled","budget_tokens":N}——此前被静默丢弃，直连客户端开
	// extended thinking 上游不进推理模式。映射为 reasoning_effort 档位透传。
	Thinking json.RawMessage `json:"thinking,omitempty"`
}

func loadOverrideContent() string {
	data, err := os.ReadFile("override.md")
	if err != nil {
		// override.md 是可选功能，文件不存在时静默使用客户端自带提示词
		return ""
	}
	content := strings.TrimSpace(string(data))
	if content != "" {
		log.Printf("  using override.md as system prompt (%d bytes)", len(content))
	} else {
		log.Printf("  override.md is empty, using client system prompt")
	}
	return content
}

func extractStringContent(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	// Try string first
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	// Try array of content blocks
	var blocks []map[string]any
	if err := json.Unmarshal(raw, &blocks); err == nil {
		parts := []string{}
		for _, b := range blocks {
			if b["type"] == "text" {
				if t, ok := b["text"].(string); ok {
					parts = append(parts, t)
				}
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

func anthropicToolsToOpenAI(tools []any) []any {
	out := make([]any, 0, len(tools))
	for _, t := range tools {
		if tMap, ok := t.(map[string]any); ok {
			// Already in OpenAI format
			if tMap["type"] == "function" {
				out = append(out, t)
				continue
			}
			// Convert Anthropic format to OpenAI
			oai := map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        tMap["name"],
					"description": tMap["description"],
					"parameters":  tMap["input_schema"],
				},
			}
			out = append(out, oai)
		}
	}
	return out
}

// reasoningEffortFromThinking Anthropic thinking.budget_tokens → 网关 effort
// 档位。档位界线取各推理系模型常见的预算分档（<2k 轻量 / <8k 标准 / <16k 深
// 度 / ≥16k 极深）；disabled/空/非数字一律返回 ""（不透传，维持按模型默认）。
func reasoningEffortFromThinking(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var t struct {
		Type         string `json:"type"`
		BudgetTokens int64  `json:"budget_tokens"`
	}
	if err := json.Unmarshal(raw, &t); err != nil || t.Type != "enabled" || t.BudgetTokens <= 0 {
		return ""
	}
	switch {
	case t.BudgetTokens < 2048:
		return "low"
	case t.BudgetTokens < 8192:
		return "medium"
	case t.BudgetTokens < 16384:
		return "high"
	default:
		return "xhigh"
	}
}

func anthropicToOpenAI(req anthropicReq) map[string]any {
	openAI := map[string]any{
		"model":      req.Model,
		"max_tokens": req.MaxTokens,
		"stream":     req.Stream,
		"messages":   []any{},
	}
	// 指针字段：temperature=0（确定性输出）与未设置必须区分开
	if req.Temperature != nil {
		openAI["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		openAI["top_p"] = *req.TopP
	}
	// stop_sequences 是合法的 OpenAI stop 参数，之前被静默丢弃会导致
	// 依赖停止序列的 Agent 生成失控
	if len(req.Stop) > 0 && string(req.Stop) != "null" {
		openAI["stop"] = json.RawMessage(req.Stop)
	}
	// thinking → reasoning_effort（2026-12-06 审计 S2，用户定）：budget_tokens
	// 分四档映射到网关 effort 词汇（与 CLINE_FORCE_STREAM 无关，纯请求语义）。
	// 映射点只在这里一处——流式/非流式共用 anthropicToOpenAI。
	if eff := reasoningEffortFromThinking(req.Thinking); eff != "" {
		openAI["reasoning_effort"] = eff
	}
	// Convert Anthropic tools to OpenAI format
	if req.Tools != nil {
		var toolsArr []any
		if err := json.Unmarshal(req.Tools, &toolsArr); err == nil {
			openAI["tools"] = anthropicToolsToOpenAI(toolsArr)
		}
	}
	if req.ToolChoice != nil {
		// Anthropic 形状 {"type":"any"}/{"type":"tool","name":x} 映射为
		// OpenAI 形状 "required"/{"type":"function",...}，原样透传会被上游 400
		var tc map[string]any
		if json.Unmarshal(req.ToolChoice, &tc) == nil {
			switch tc["type"] {
			case "auto":
				openAI["tool_choice"] = "auto"
			case "none":
				openAI["tool_choice"] = "none"
			case "any":
				openAI["tool_choice"] = "required"
			case "tool":
				if n, _ := tc["name"].(string); n != "" {
					openAI["tool_choice"] = map[string]any{
						"type":     "function",
						"function": map[string]any{"name": n},
					}
				}
			default:
				openAI["tool_choice"] = req.ToolChoice
			}
		}
	}

	msgs := []any{}

	// System prompt: 默认用请求自带的 system；仅 APPLY_SYSTEM_PROMPT_OVERRIDE=true
	// 时才用 override.md 替换（与 chat 路径 applyOverride 行为一致）
	sysContent := ""
	if SystemPromptOverrideEnabled() {
		sysContent = loadOverrideContent()
	}
	if sysContent == "" && req.System != nil {
		sysContent = extractStringContent(req.System)
	}
	if sysContent != "" {
		msgs = append(msgs, map[string]any{"role": "system", "content": sysContent})
	}

	for _, m := range req.Messages {
		switch c := m.Content.(type) {
		case string:
			msgs = append(msgs, map[string]any{"role": m.Role, "content": c})
		case []any:
			textParts := []string{}
			var toolCalls []any
			var toolResults []map[string]any

			for _, block := range c {
				if b, ok := block.(map[string]any); ok {
					switch b["type"] {
					case "text":
						if t, ok := b["text"].(string); ok {
							textParts = append(textParts, t)
						}
					case "image":
						// skip images
					case "tool_use":
						argsStr := "{}"
						if input, ok := b["input"]; ok && input != nil {
							if s, ok := input.(string); ok {
								argsStr = s
							} else if bts, err := json.Marshal(input); err == nil {
								argsStr = string(bts)
							}
						}
						tc := map[string]any{
							"id":   b["id"],
							"type": "function",
							"function": map[string]any{
								"name":      b["name"],
								"arguments": argsStr,
							},
						}
						toolCalls = append(toolCalls, tc)
					case "tool_result":
						toolCallID, _ := b["tool_use_id"].(string)
						if toolCallID == "" {
							continue
						}
						toolResults = append(toolResults, map[string]any{
							"role":         "tool",
							"content":      anthropicContentToString(b["content"]),
							"tool_call_id": toolCallID,
						})
					}
				}
			}

			if m.Role == "assistant" && len(toolCalls) > 0 {
				msg := map[string]any{
					"role":       "assistant",
					"content":    strings.Join(textParts, "\n"),
					"tool_calls": toolCalls,
				}
				msgs = append(msgs, msg)
				log.Printf("  anthropic req: assistant tool_calls=%d", len(toolCalls))
			} else if m.Role == "user" && len(toolResults) > 0 {
				for _, tr := range toolResults {
					msgs = append(msgs, tr)
					content, _ := tr["content"].(string)
					id, _ := tr["tool_call_id"].(string)
					log.Printf("  anthropic req: tool_result id=%s content_len=%d", id, len(content))
				}
				// 混合块中 tool_result 与 text 并存时，text 不能丢
				//（Claude Code 在工具执行期间允许用户输入）
				if len(textParts) > 0 {
					msgs = append(msgs, map[string]any{"role": "user", "content": strings.Join(textParts, "\n")})
				}
			} else {
				content := strings.Join(textParts, "\n")
				msgs = append(msgs, map[string]any{"role": m.Role, "content": content})
			}
		}
	}

	openAI["messages"] = msgs
	return openAI
}

// repairToolArguments 修复上游偶发的损坏 tool arguments（杂散 "" 前缀、
// 整体被字符串包裹、截断 JSON —— parseToolArgs 注释记录的已知怪癖）。
// 参数本身合法时原样返回；可修复时重新序列化为规范 JSON 字符串；
// 修复失败时原样返回（不吞掉上游原始值）。
func repairToolArguments(args string) string {
	if args == "" || json.Valid([]byte(args)) {
		return args
	}
	v, err := parseToolArgs(args)
	if err != nil {
		return args
	}
	b, err := json.Marshal(v)
	if err != nil {
		return args
	}
	return string(b)
}

// chatToolArguments chat 方言 tool_calls.arguments 归一化：空串补 "{}"
// （OpenAI 方言要求合法 JSON 字符串，空串会让严格客户端/上游解析失败），
// 其余交给 repairToolArguments。
func chatToolArguments(args string) string {
	if strings.TrimSpace(args) == "" {
		return "{}"
	}
	return repairToolArguments(args)
}

// mergeConcatenatedJSON 合并粘连的多个 JSON 对象（上游把两次工具调用的参数
// 串成一段时产生）。全部为对象时按键合并，后到的非空值覆盖；出现数组/非
// 对象/截断则失败，交回上层兜底。
func mergeConcatenatedJSON(raw string) (any, bool) {
	dec := json.NewDecoder(strings.NewReader(raw))
	merged := map[string]any{}
	count := 0
	for {
		var v any
		err := dec.Decode(&v)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, false
		}
		m, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		for k, val := range m {
			if s, isStr := val.(string); isStr && s == "" {
				continue // 空值不覆盖已累积内容
			}
			merged[k] = val
		}
		count++
	}
	if count < 2 {
		return nil, false // 单个对象不归这里管
	}
	return merged, true
}

// parseToolArgs 解析工具调用参数 JSON，带容错修复
func parseToolArgs(raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]any{}, nil
	}
	// 清理杂散引号前缀：上游流式输出偶发 "" 前缀（如 ""{"file_path":...}）
	for strings.HasPrefix(raw, `""`) {
		raw = strings.TrimPrefix(raw, `""`)
	}
	raw = strings.TrimSpace(raw)
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err == nil {
		if v == nil {
			return map[string]any{}, nil
		}
		return v, nil
	}
	// 整体被 JSON 字符串包裹（"{\"file_path\": ...}"）时，解包字符串后再解析
	if strings.HasPrefix(raw, `"`) && strings.HasSuffix(raw, `"`) && len(raw) >= 2 {
		var s string
		if json.Unmarshal([]byte(raw), &s) == nil {
			var v2 any
			if json.Unmarshal([]byte(s), &v2) == nil && v2 != nil {
				return v2, nil
			}
		}
	}
	fixed := raw
	if strings.HasPrefix(fixed, "{") && !strings.HasSuffix(fixed, "}") {
		fixed += "}"
	} else if strings.HasPrefix(fixed, "[") && !strings.HasSuffix(fixed, "]") {
		fixed += "]"
	}
	if strings.HasSuffix(fixed, ",") {
		fixed = strings.TrimRight(fixed, ",") + "}"
	}
	if err := json.Unmarshal([]byte(fixed), &v); err == nil && v != nil {
		return v, nil
	}
	// 粘连的多对象：上游把两次工具调用的参数串成一段
	//（实测 spark 并行调用产出 {"query":...}{"url":...}）。
	// 按键合并 —— 按"取首个对象"的兜底会把后一个调用的参数整段丢掉。
	if v2, ok := mergeConcatenatedJSON(raw); ok {
		return v2, nil
	}
	// 最终兜底：从杂散内容中提取首个 JSON 对象/数组
	if i := strings.IndexAny(raw, "{["); i >= 0 {
		openCh := raw[i]
		closeCh := byte('}')
		if openCh == '[' {
			closeCh = ']'
		}
		if j := strings.LastIndex(raw, string(closeCh)); j > i {
			sub := raw[i : j+1]
			if json.Unmarshal([]byte(sub), &v) == nil && v != nil {
				return v, nil
			}
		}
	}
	return nil, fmt.Errorf("invalid json: %s", kit.Truncate(raw, 120))
}

// extractToolSchemas 从 Anthropic 请求的 tools 定义中解析每个工具的 input_schema 属性集合，
// 用于转发 tool_use 时裁剪 input，避免多余字段触发客户端校验失败。
func extractToolSchemas(tools json.RawMessage) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	if len(tools) == 0 {
		return out
	}
	var arr []map[string]any
	if err := json.Unmarshal(tools, &arr); err != nil {
		return out
	}
	for _, t := range arr {
		name, _ := t["name"].(string)
		if name == "" {
			continue
		}
		schema, _ := t["input_schema"].(map[string]any)
		props, _ := schema["properties"].(map[string]any)
		var propNames []string
		for k := range props {
			propNames = append(propNames, k)
		}
		var required []string
		if req, ok := schema["required"].([]any); ok {
			for _, r := range req {
				if s, ok := r.(string); ok {
					required = append(required, s)
				}
			}
		}
		log.Printf("  tool schema: name=%s properties=%v required=%v", name, propNames, required)
		if len(props) == 0 {
			continue
		}
		allowed := map[string]bool{}
		for k := range props {
			allowed[k] = true
		}
		out[name] = allowed
	}
	return out
}

// filterToolInput 将工具参数裁剪到客户端 schema 允许的字段内；
// 找不到 schema 或过滤后为空时保留原参数，避免丢参数。
func filterToolInput(name string, input map[string]any, schemas map[string]map[string]bool) map[string]any {
	allowed, ok := schemas[name]
	if !ok || len(allowed) == 0 {
		return input
	}
	out := map[string]any{}
	for k, v := range input {
		if allowed[k] {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return input
	}
	return out
}

// anthropicContentToString 将 Anthropic content（字符串或块数组）转为纯文本
func anthropicContentToString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	if arr, ok := v.([]any); ok {
		parts := []string{}
		for _, it := range arr {
			if b, ok := it.(map[string]any); ok {
				if t, ok := b["text"].(string); ok {
					parts = append(parts, t)
				}
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

func openAIToAnthropic(openAI map[string]any) map[string]any {
	out := map[string]any{
		"id":    "msg_" + fmt.Sprintf("%x", time.Now().UnixMilli()),
		"type":  "message",
		"role":  "assistant",
		"model": getNested(openAI, "model"),
	}

	choices := getNested(openAI, "choices")
	if choices == nil {
		out["content"] = []any{map[string]any{"type": "text", "text": ""}}
		out["stop_reason"] = "end_turn"
		out["usage"] = map[string]any{"input_tokens": 0, "output_tokens": 0}
		return out
	}

	text := ""
	choice0, ok := getNested(openAI, "choices", 0).(map[string]any)
	if !ok {
		out["content"] = []any{map[string]any{"type": "text", "text": text}}
		out["stop_reason"] = "end_turn"
		out["usage"] = map[string]any{"input_tokens": 0, "output_tokens": 0}
		return out
	}
	msg, _ := choice0["message"].(map[string]any)
	if msg == nil {
		msg, _ = choice0["delta"].(map[string]any)
	}
	if msg != nil {
		if c, ok := msg["content"].(string); ok {
			text = c
		}
	}

	// 推理内容（reasoning_content / reasoning）映射为 Anthropic thinking 块，
	// 与流式路径同口径（2026-12-05 用户定）。
	reasoning := ""
	if msg != nil {
		if r, ok := msg["reasoning_content"].(string); ok {
			reasoning = r
		}
		if reasoning == "" {
			if r, ok := msg["reasoning"].(string); ok {
				reasoning = r
			}
		}
	}

	contentBlocks := []any{}
	if reasoning != "" {
		contentBlocks = append(contentBlocks, map[string]any{
			"type":      "thinking",
			"thinking":  reasoning,
			"signature": "",
		})
	}

	// Convert tool_calls to Anthropic tool_use blocks
	if msg != nil {
		if tc, ok := msg["tool_calls"].([]any); ok && len(tc) > 0 {
			if text != "" {
				contentBlocks = append(contentBlocks, map[string]any{"type": "text", "text": text})
			}
			for _, tcItem := range tc {
				if tcMap, ok := tcItem.(map[string]any); ok {
					funcData, _ := tcMap["function"].(map[string]any)
					if funcData == nil {
						continue
					}
					input := funcData["arguments"]
					// OpenAI arguments is a JSON string; Anthropic expects an object
					if argsStr, ok := input.(string); ok {
						var argsObj any
						if json.Unmarshal([]byte(argsStr), &argsObj) == nil {
							input = argsObj
						}
					}
					if input == nil {
						input = map[string]any{}
					}
					id, _ := tcMap["id"].(string)
					if id == "" {
						id = fmt.Sprintf("toolu_%x_%d", time.Now().UnixMilli(), len(contentBlocks))
					}
					name, _ := funcData["name"].(string)
					if name == "" {
						continue
					}
					block := map[string]any{
						"type":  "tool_use",
						"id":    id,
						"name":  name,
						"input": input,
					}
					contentBlocks = append(contentBlocks, block)
				}
			}
		} else {
			contentBlocks = append(contentBlocks, map[string]any{"type": "text", "text": text})
		}
	} else {
		contentBlocks = append(contentBlocks, map[string]any{"type": "text", "text": text})
	}

	out["content"] = contentBlocks

	switch getNested(openAI, "choices", 0, "finish_reason") {
	case "stop":
		out["stop_reason"] = "end_turn"
	case "length":
		out["stop_reason"] = "max_tokens"
	case "tool_calls":
		out["stop_reason"] = "tool_use"
	default:
		out["stop_reason"] = "end_turn"
	}

	// usage 字段必须有确定数值：缺 key 时置 0，null 会炸掉 Anthropic 客户端
	// 的整数断言（上下文预估 / 费用统计）
	usage := map[string]any{"input_tokens": 0, "output_tokens": 0}
	if u := getNested(openAI, "usage"); u != nil {
		if um, ok := u.(map[string]any); ok {
			if pt, ok := um["prompt_tokens"].(float64); ok {
				usage["input_tokens"] = int(pt)
			}
			if ct, ok := um["completion_tokens"].(float64); ok {
				usage["output_tokens"] = int(ct)
			}
		}
	}
	out["usage"] = usage

	return out
}

func handleAnthropicMessages(w http.ResponseWriter, r *http.Request) {
	// 终局冲刷（G3，与 HandleChat/handleResponses 同步）：闭包捕获当前 w。
	defer func() { FinishRestoreWriter(w) }()
	body, err := reqlog.ReadBodyBounded(r.Body)
	if err != nil {
		if errors.Is(err, reqlog.ErrBodyTooLarge) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, err.Error(), "invalid_request_error")
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error(), "parse_error")
		return
	}

	var req anthropicReq
	if err := json.Unmarshal(body, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error(), "parse_error")
		return
	}

	if len(req.Messages) == 0 {
		writeAPIError(w, http.StatusBadRequest, "messages is required", "parse_error")
		return
	}

	toolSchemas := extractToolSchemas(req.Tools)
	if len(toolSchemas) > 0 {
		log.Printf("  anthropic tools: %d schemas", len(toolSchemas))
	}

	// model 必填（Anthropic 协议本身必填；缺失时显式 400 而非静默兜底）
	if strings.TrimSpace(req.Model) == "" {
		writeAPIError(w, http.StatusBadRequest, "model is required", "invalid_request_error")
		return
	}

	if req.MaxTokens == 0 {
		req.MaxTokens = cline.DefaultMaxTokens
	}

	// combo 别名模型：改写为目标上游模型（anthropicToOpenAI 取 req.Model）
	useProxies := clineProxiesEnabled()
	if c := resolveCombo(req.Model); c != nil {
		log.Printf("  anthropic combo %q -> %s model %q (useProxies=%v)", req.Model, c.Platform, c.Target, c.UseProxies)
		req.Model = c.Target
		if c.UseProxies {
			useProxies = true
		}
	}

	openAIReq := anthropicToOpenAI(req)

	log.Printf("  anthropic: model=%s stream=%v msgs=%d", req.Model, req.Stream, len(req.Messages))

	if shouldServeWorkBuddy(req.Model) {
		// 工具改名二期：wb anthropic 方言从 openAIReq（转换后 chat 形态）
		// marshal 出站——入口改写即可覆盖。
		w = toolRenameApplyChat(toolrename.KindWorkbuddy, openAIReq, w)
		wbDialects{workbuddy.WorkbuddySub}.ServeAnthropicMessages(w, r, req, openAIReq, toolSchemas)
		return
	}

	// 前缀平台（trae:/Other 子平台）：归口到平台 chat 调用器，
	// 经既有 chat→anthropic 转换件输出（与 zen 路径同一套协议转换）。
	if caller, ok := resolvePlatformChatCaller(req.Model); ok {
		// 工具改名二期：前缀平台全部接入（与 /v1/chat 分发表同口径，
		// 2026-12-11 审计 G5①）。
		kind := toolRenameKind(ModelRoutePlatformKey(req.Model))
		w = toolRenameApplyChat(kind, openAIReq, w)
		handleAnthropicViaChat(w, r, req, openAIReq, toolSchemas, caller)
		return
	}

	// zen 免费模型路由
	if route := routeModel(req.Model); route == "zen" {
		// 工具改名一期：zen 在域包出站 body 处改写，这里只包还原出口。
		if m := toolrename.Build(toolrename.KindZen, toolNamesOfChat(openAIReq)); m != nil {
			w = toolrename.NewRestoreWriter(w, m)
		}
		handleZenAnthropic(w, r, req, openAIReq, toolSchemas)
		return
	} else if route == "reject" {
		writeAPIError(w, http.StatusBadRequest, fmt.Sprintf("model %q is a paid zen model; only free zen models are proxied", req.Model), "invalid_request_error")
		return
	}

	// cline 路由：未知模型名显式拒绝（与 chat 路径一致）
	if msg := cline.StrictModelGate(req.Model); msg != "" {
		writeAPIError(w, http.StatusBadRequest, msg, "invalid_request_error")
		return
	}

	// 冷却中的模型显式 503（与 /v1/chat 同口径）：/v1/messages 此前缺这道闸，
	// 冷却时 NormalizeRequestModel 返回空串仍打上游，最终 502 而非 503。
	if clineModelCooling(req.Model) {
		writeAPIError(w, http.StatusServiceUnavailable, "model "+req.Model+" is temporarily cooling down after repeated failures, retry later", "temporarily_unavailable")
		return
	}
	total, activeCount := cline.PoolStatusSnapshot()

	if total == 0 && activeCount == 0 {
		writeAPIError(w, http.StatusUnauthorized, "No accounts in pool", "auth_error")
		return
	}

	upstreamStream := req.Stream
	if !req.Stream && cline.UpstreamNeedsStream(cline.NormalizeRequestModel(req.Model)) {
		upstreamStream = true
		withStreamUsage(openAIReq)
		log.Printf("  anthropic model %s requires stream: forcing upstream stream, will aggregate", req.Model)
	}

	// cline 出站工具改名（方案二一期）：CallAutoStream 从 openAIReq 拷贝工具。
	w = toolRenameApplyChat(toolrename.KindCline, openAIReq, w)
	resp, acc, streamed, err := cline.CallAutoStream(r.Context(), openAIReq, upstreamStream, useProxies)
	if err != nil {
		log.Printf("  anthropic api error: %v", err)
		writeUpstreamAPIError(w, req.Model, err, http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// 当场改流式重试过：上游那份是 SSE，即便客户端要的是非流式也要走聚合
	upstreamStream = upstreamStream || streamed

	usageFn := cline.AccountUsageFn(acc, openAIReq)

	if req.Stream {
		if StreamBuffered() {
			// 缓冲模式：先读全上游 chat SSE，写 200 前过坏工具调用闸；
			// 命中 502 让 Claude Code 重试。代价 TTFB=上游完整响应时间。
			buf, readErr := readBodyBounded(resp.Body, sseBufferLimit)
			if readErr != nil {
				writeUpstreamAPIError(w, req.Model, readErr, http.StatusBadGateway)
				return
			}
			lines := strings.SplitAfter(string(buf), "\n")
			if bad := guardBadToolCalls(lines, openAIReq, nil); bad != "" {
				writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
				return
			}
			// 终局闸（2026-12-13 F1）：缓冲体截断无 finish/[DONE] 或纯错误帧
			// 时写头前改判 502，不让转换器对干净 EOF 合成成功终局。
			if complete, frameErr := bufferedSSEComplete(lines); !complete {
				why := "truncated"
				if frameErr != "" {
					why = frameErr
				}
				writeAPIError(w, http.StatusBadGateway, "upstream stream "+why, "upstream_error")
				return
			}
			handleAnthropicStreamWithUsage(w, sseBytesResponse(buf), cline.NormalizeRequestModel(req.Model), toolSchemas, stopSequencesFrom(openAIReq), usageFn)
			return
		}
		// 真流式：实时转发。结构性无法在写 200 前过坏 tool_call 闸。
		handleAnthropicStreamWithUsage(w, resp, cline.NormalizeRequestModel(req.Model), toolSchemas, stopSequencesFrom(openAIReq), usageFn)
		return
	}

	if upstreamStream {
		out, err := collectStreamResponse(resp)
		if err != nil {
			writeUpstreamAPIError(w, req.Model, err, http.StatusInternalServerError)
			return
		}
		// 上游聚合后无 usage 时同样调用一次：usageTokens 会退回入站请求估算，
		// 不能因为上游没给 usage 就把该次消耗记成 0（2026-10-29）。
		u, _ := out["usage"].(map[string]any)
		usageFn(u)
		out = normalizeOpenAIResponse(out)
		truncateAtStopSequences(out, stopSequencesFrom(openAIReq))
		// 坏 tool_call 闸（2026-11-27 审计 G3）：messages cline 聚合分支补接。
		if bad := guardBadToolCallsChat(out, openAIReq, nil); bad != "" {
			log.Printf("  anthropic cline nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
			writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
			return
		}
		// 文本工具调用还原（2026-12-06 审计 S1）：先于方言转换。
		repairAggregatedTextToolCalls(out, openAIReq, nil, req.Model)
		anthropicResp := openAIToAnthropic(out)
		if tc, ok := getNested(out, "choices", 0, "message", "tool_calls").([]any); ok && len(tc) > 0 {
			anthropicResp["stop_reason"] = "tool_use"
		}
		writeJSON(w, http.StatusOK, anthropicResp)
		return
	}

	var raw map[string]any
	if err := decodeUpstreamJSON(resp.Body, sseBufferLimit, &raw); err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error(), "parse_error")
		return
	}
	if u, ok := raw["usage"].(map[string]any); ok && len(u) > 0 {
		usageFn(u)
	}
	out := raw
	if data, ok := raw["data"]; ok {
		if d, ok := data.(map[string]any); ok {
			out = d
		}
	}
	if msg := upstreamJSONError(raw); msg != "" {
		writeAPIError(w, http.StatusBadGateway, "upstream error: "+msg, "upstream_error")
		return
	}
	out = normalizeOpenAIResponse(out)
	truncateAtStopSequences(out, stopSequencesFrom(openAIReq))
	// 坏 tool_call 闸（2026-11-27 审计 G3）：messages cline 直返 JSON 分支补接。
	if bad := guardBadToolCallsChat(out, openAIReq, nil); bad != "" {
		log.Printf("  anthropic cline nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
		writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
		return
	}
	// 文本工具调用还原（2026-12-06 审计 S1）：先于方言转换。
	repairAggregatedTextToolCalls(out, openAIReq, nil, req.Model)
	anthropicResp := openAIToAnthropic(out)

	if tc, ok := getNested(out, "choices", 0, "message", "tool_calls").([]any); ok && len(tc) > 0 {
		anthropicResp["stop_reason"] = "tool_use"
	}

	writeJSON(w, http.StatusOK, anthropicResp)
}

// handleZenAnthropic Anthropic Messages 请求路由到 zen 免费模型上游
// finishZenAnthropicNonStream 聚合好的 responses chat → Anthropic 非流式应答：
// usage 提取 → model 回填 → normalize → stop 截断 → openAIToAnthropic →
// tool_calls 时 stop_reason=tool_use。handleZenAnthropic 的 responses 直达分支
// 与 auto-learn 重试分支共用，避免 copy-paste 漂移。
func finishZenAnthropicNonStream(w http.ResponseWriter, chat map[string]any, openAIReq map[string]any, zm *ZenModel) {
	if bad := guardBadToolCallsChat(chat, openAIReq, zenGuardMapping(openAIReq)); bad != "" {
		writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
		return
	}
	// 文本工具调用还原（2026-12-06 审计 S1）：zen DSML 块带出站假名，
	// 名单同时收录假名形态（与 guard 同口径），还原出口再由
	// toolrename.NewRestoreWriter 去假名。
	repairAggregatedTextToolCalls(chat, openAIReq, zenGuardMapping(openAIReq), zm.ID)
	chat["model"] = zm.ID
	chat = normalizeOpenAIResponse(chat)
	truncateAtStopSequences(chat, stopSequencesFrom(openAIReq))
	anthropicResp := openAIToAnthropic(chat)
	if tc, ok := getNested(chat, "choices", 0, "message", "tool_calls").([]any); ok && len(tc) > 0 {
		anthropicResp["stop_reason"] = "tool_use"
	}
	writeJSON(w, http.StatusOK, anthropicResp)
}

func handleZenAnthropic(w http.ResponseWriter, r *http.Request, req anthropicReq, openAIReq map[string]any, toolSchemas map[string]map[string]bool) {
	zm, ok := resolveZenFreeModel(req.Model)
	if !ok {
		writeAPIError(w, http.StatusBadRequest, fmt.Sprintf("model %q is not a free zen model", req.Model), "invalid_request_error")
		return
	}
	isStream := req.Stream

	sid := requestSessionID(openAIReq, r.Header)
	out := maybeCompact(openAIReq, zm, sid)
	if out.Changed {
		log.Printf("  anthropic zen: %s", out.Note)
	}

	// 原生 responses 端点模型：先经 responses 原生调用拿到 chat 形态，
	// 再走与 chat 路径完全相同的 anthropic 转换。上游恒 stream=true
	//（spark 只接受 stream=true；false 会 403），客户端形态由 isStream 决定。
	if zm.Upstream == "responses" {
		resp, _, rerr := callZenResponsesAPI(r.Context(), openAIReq, true)
		if rerr != nil {
			log.Printf("  anthropic zen responses api error: %v", rerr)
			writeUpstreamAPIError(w, zm.ID, rerr, zenClientErrorStatus(rerr))
			return
		}
		defer resp.Body.Close()
		usedKey := takeUsedKey(resp)
		// 真流式模式（STREAM_ATTEMPT 为空）：直接增量转换，不聚合、不前置
		// 守卫——与其他平台的真流式模式同语义（2026-12-05 用户定 A 方案）。
		// 缓冲模式仍走下方聚合 + guardBadToolCallsChat 路径。
		if isStream && !StreamBuffered() {
			streamAnthropicFromResponses(w, resp.Body, zm.ID, openAIReq, usedKey)
			return
		}
		// 上游恒 stream=true：resp.Body 是原生 responses SSE，先聚合
		var chat map[string]any
		if chat, rerr = responsesSSEToChat(resp); rerr != nil {
			writeAPIError(w, http.StatusInternalServerError, rerr.Error(), "parse_error")
			return
		}
		// 聚合结果不含上游 model（responsesSSEToChat 置空），两种客户端
		// 形态都要回填网关模型 ID，避免 Anthropic 应答 model 为空。
		chat["model"] = zm.ID
		if bad := guardBadToolCallsChat(chat, openAIReq, zenGuardMapping(openAIReq)); bad != "" {
			writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
			return
		}
		// 记账：聚合已完成，两种客户端形态都在此记一次（chat 路径同口径）。
		recordChatUsage(func(u map[string]any) { recordZenKeyTokens(usedKey, usageTokens(u, openAIReq)) }, chat)
		if isStream {
			// responses 原生流已聚合为 chat：对 Anthropic 流式客户端按
			// Anthropic SSE 事件序列重发（message_start → 文本/工具块 →
			// message_delta → message_stop），不能回非流式 JSON。
			emitAnthropicSSEFromChat(w, normalizeOpenAIResponse(chat), nil)
			return
		}
		finishZenAnthropicNonStream(w, chat, openAIReq, zm)
		return
	}

	resp, _, err := callZenAPI(r.Context(), openAIReq, true)
	if err != nil && isWrongEndpoint(err) {
		// 与 /v1/chat 的端点学习同语义（2026-12-06 审计 G1）：只在 responses
		// 真的成功后才学习——裸 500 既是"走错端点"也是上游瞬时故障的形态，
		// 未验证就学到会把 chat 原生模型钉死在 responses（learned 条目目录
		// 同步不重播种）。
		log.Printf("  anthropic zen endpoint auto-learn: model=%s chat/completions rejected (%v), retrying responses",
			zm.ID, kit.Truncate(err.Error(), 120))
		resp2, _, rerr := callZenResponsesAPI(r.Context(), openAIReq, true)
		if rerr != nil {
			if isWrongEndpointResponses(rerr) {
				// 反向纠错（chat 路径 handleZenResponsesNative 同款）：responses
				// 上报"该用 chat"，学回 chat。本请求不再重试——messages 侧没有
				// 原始 chat params 且客户端要 Anthropic 形态；学习纠正后下一次
				// 请求自然直走 chat 端点。
				learnZenEndpoint(zm.ID, "")
				log.Printf("  anthropic zen endpoint auto-learn: model=%s responses rejected (%v), learned back to chat",
					zm.ID, kit.Truncate(rerr.Error(), 120))
				writeUpstreamAPIError(w, zm.ID, rerr, zenClientErrorStatus(rerr))
				return
			}
			log.Printf("  anthropic zen responses api error: %v — NOT learning", rerr)
			writeUpstreamAPIError(w, zm.ID, rerr, zenClientErrorStatus(rerr))
			return
		}
		learnZenEndpoint(zm.ID, "responses")
		defer resp2.Body.Close()
		usedKey := takeUsedKey(resp2)
		// 同直连分支：真流式模式走增量转换，缓冲模式保留聚合+守卫。
		if isStream && !StreamBuffered() {
			streamAnthropicFromResponses(w, resp2.Body, zm.ID, openAIReq, usedKey)
			return
		}
		chat, aerr := responsesSSEToChat(resp2)
		if aerr != nil {
			writeAPIError(w, http.StatusInternalServerError, aerr.Error(), "parse_error")
			return
		}
		chat["model"] = zm.ID
		if bad := guardBadToolCallsChat(chat, openAIReq, zenGuardMapping(openAIReq)); bad != "" {
			writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
			return
		}
		recordChatUsage(func(u map[string]any) { recordZenKeyTokens(usedKey, usageTokens(u, openAIReq)) }, chat)
		if isStream {
			// 流式客户端：与原生分支一致地重发 Anthropic SSE 事件序列
			//（回非流式 JSON 会让 SDK 的流解析器直接报错）
			emitAnthropicSSEFromChat(w, normalizeOpenAIResponse(chat), nil)
			return
		}
		finishZenAnthropicNonStream(w, chat, openAIReq, zm)
		return
	}
	if err != nil {
		log.Printf("  anthropic zen api error: %v", err)
		writeUpstreamAPIError(w, zm.ID, err, zenClientErrorStatus(err))
		return
	}
	defer resp.Body.Close()

	usedKey := takeUsedKey(resp)
	if isStream {
		usageRecord := func(u map[string]any) { recordZenKeyTokens(usedKey, usageTokens(u, openAIReq)) }
		if !StreamBuffered() {
			// 真流式：逐帧转发，末帧 usage 收集后记一次。
			var lastUsage map[string]any
			handleAnthropicStreamWithUsage(w, resp, zm.ID, toolSchemas, stopSequencesFrom(openAIReq), func(u map[string]any) { lastUsage = u })
			recordChatUsage(usageRecord, map[string]any{"usage": lastUsage})
			return
		}
		// 缓冲模式：先读完再过坏 tool_call 闸，命中 502 让客户端重试。
		body, readErr := readBodyBounded(resp.Body, sseBufferLimit)
		if readErr != nil {
			writeUpstreamAPIError(w, zm.ID, readErr, http.StatusBadGateway)
			return
		}
		if bad := guardBadToolCalls(strings.SplitAfter(string(body), "\n"), openAIReq, zenGuardMapping(openAIReq)); bad != "" {
			writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
			return
		}
		// 终局闸（同 F1）：写头前拒截断/纯错误帧缓冲体。
		if complete, frameErr := bufferedSSEComplete(strings.SplitAfter(string(body), "\n")); !complete {
			why := "truncated"
			if frameErr != "" {
				why = frameErr
			}
			writeAPIError(w, http.StatusBadGateway, "upstream stream "+why, "upstream_error")
			return
		}
		// 记账取末帧 usage，流完后记一次（逐帧记账会重复计入）。
		var lastUsage map[string]any
		handleAnthropicStreamWithUsage(w, sseBytesResponse(body), zm.ID, toolSchemas, stopSequencesFrom(openAIReq), func(u map[string]any) { lastUsage = u })
		recordChatUsage(usageRecord, map[string]any{"usage": lastUsage})
		return
	}

	// FreeTier gate 要求上游恒 stream=true；非流式客户端聚合上游 chat SSE
	// 后再转 anthropic 形态。
	chatOut, aerr := collectStreamResponse(resp)
	if aerr != nil {
		writeUpstreamAPIError(w, zm.ID, aerr, http.StatusInternalServerError)
		return
	}
	chatOut["model"] = zm.ID
	recordChatUsage(func(u map[string]any) { recordZenKeyTokens(usedKey, usageTokens(u, openAIReq)) }, chatOut)
	chatOut = normalizeOpenAIResponse(chatOut)
	// 与 finishZenAnthropicNonStream 保持一致：上游对 stop 的执行不可靠，
	// 非流式应答统一在网关侧兜底截断（漏掉这里会让 stop_sequences 静默失效）
	truncateAtStopSequences(chatOut, stopSequencesFrom(openAIReq))
	// 坏 tool_call 闸（2026-11-27 审计 G3）：此前该分支漏接，Claude Code 会
	// 直收坏 tool_use（input={}）。
	if bad := guardBadToolCallsChat(chatOut, openAIReq, zenGuardMapping(openAIReq)); bad != "" {
		log.Printf("  anthropic zen nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
		writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
		return
	}
	// 文本工具调用还原（2026-12-06 审计 S1）：先于方言转换。
	repairAggregatedTextToolCalls(chatOut, openAIReq, zenGuardMapping(openAIReq), zm.ID)
	anthropicResp := openAIToAnthropic(chatOut)
	if tc, ok := getNested(chatOut, "choices", 0, "message", "tool_calls").([]any); ok && len(tc) > 0 {
		anthropicResp["stop_reason"] = "tool_use"
	}
	writeJSON(w, http.StatusOK, anthropicResp)
}

func handleAnthropicStreamWithUsage(w http.ResponseWriter, upstream *http.Response, modelName string, toolSchemas map[string]map[string]bool, stops []string, onUsage func(map[string]any)) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		log.Printf("  anthropic stream: streaming not supported for client, falling back to non-stream aggregation")
		out, err := collectStreamResponse(upstream)
		if err != nil {
			writeUpstreamAPIError(w, modelName, err, http.StatusInternalServerError)
			return
		}
		if onUsage != nil {
			u, _ := out["usage"].(map[string]any)
			onUsage(u)
		}
		out = normalizeOpenAIResponse(out)
		// 非流式回退仍需网关侧 stop 兜底（与其余非流式出口一致）
		truncateAtStopSequences(out, stops)
		// 文本工具调用还原（2026-12-06 审计 S1）：回退点没有出站请求，
		// 名单取 toolSchemas 键（入站真名；改名平台的假名形态此处不覆盖，
		// 与 guard 的 ren=nil 口径一致）。
		allowed := make(map[string]bool, len(toolSchemas))
		for n := range toolSchemas {
			allowed[n] = true
		}
		repairTextToolCallsAllowed(out, allowed, modelName)
		anthropicResp := openAIToAnthropic(out)
		writeJSON(w, http.StatusOK, anthropicResp)
		return
	}

	log.Printf("  anthropic stream: starting real-time forward")
	beginSSE(w)

	// 原始 SSE 落盘（完整对话内容，无上限）仅在 STREAM_LOG=true 时开启 ——
	// 公网长跑部署默认关闭，避免磁盘无限增长与对话内容留存
	var streamLog *os.File
	if StreamLogEnabled() {
		if sf, err := os.OpenFile(kit.ResolveDataPath("afree-proxy-stream.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
			streamLog = sf
		}
	}
	defer func() {
		if streamLog != nil {
			streamLog.Close()
		}
	}()

	emit := func(event string, data any) {
		d, _ := json.Marshal(data)
		line := fmt.Sprintf("event: %s\ndata: %s\n\n", event, string(d))
		w.Write([]byte(line))
		if streamLog != nil {
			streamLog.WriteString(line)
		}
		flusher.Flush()
	}

	msgID := "msg_" + fmt.Sprintf("%x", time.Now().UnixMilli())
	stopReason := "end_turn"
	// lastUsage 记录最近一次上游 usage 块，message_delta 时回传给客户端
	var lastUsage map[string]any
	emit("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id":      msgID,
			"type":    "message",
			"role":    "assistant",
			"content": []any{},
			"model":   modelName,
			"usage": map[string]any{
				"input_tokens":  0,
				"output_tokens": 0,
			},
			"stop_reason": nil,
		},
	})

	// 内容块状态机：推理（thinking）与正文（text）交替到达时按协议顺序
	// 开/关块——Anthropic 客户端要求块索引连续、同块内不混类型。上游把
	// reasoning_content 先于正文下发（zen deepseek 等），此前直接丢弃；
	// 现在映射为 thinking 块（2026-12-05 用户定，参考 opencode2api 的
	// reasoning→thinking 事件映射）。
	textIndex := -1
	thinkingIndex := -1
	currentBlock := "" // "" | "text" | "thinking"
	pendingTools := map[int]*toolAccumulator{}
	emitIndex := 0
	nextIndex := func() int {
		i := emitIndex
		emitIndex++
		return i
	}
	closeCurrentBlock := func() {
		if currentBlock == "" {
			return
		}
		idx := textIndex
		if currentBlock == "thinking" {
			idx = thinkingIndex
		}
		emit("content_block_stop", map[string]any{
			"type":  "content_block_stop",
			"index": idx,
		})
		currentBlock = ""
	}
	openBlock := func(kind string) {
		if currentBlock == kind {
			return
		}
		closeCurrentBlock()
		switch kind {
		case "thinking":
			thinkingIndex = nextIndex()
			currentBlock = "thinking"
			emit("content_block_start", map[string]any{
				"type":  "content_block_start",
				"index": thinkingIndex,
				"content_block": map[string]any{
					"type":      "thinking",
					"thinking":  "",
					"signature": "",
				},
			})
		case "text":
			textIndex = nextIndex()
			currentBlock = "text"
			emit("content_block_start", map[string]any{
				"type":  "content_block_start",
				"index": textIndex,
				"content_block": map[string]any{
					"type": "text",
					"text": "",
				},
			})
		}
	}

	emitToolBlock := func(acc *toolAccumulator) bool {
		acc.emitted = true
		if acc.name == "" {
			log.Printf("  tool_use missing name, skipping (id=%s)", acc.id)
			return false
		}
		idx := nextIndex()
		id := acc.id
		if id == "" {
			id = fmt.Sprintf("toolu_%x_%d", time.Now().UnixMilli(), idx)
			log.Printf("  tool_use missing id, generated %s", id)
		}
		argsObj, err := parseToolArgs(acc.args.String())
		if err != nil {
			log.Printf("  tool args parse failed for %s: %v", acc.name, err)
			argsObj = map[string]any{}
		}
		if inputMap, ok := argsObj.(map[string]any); ok {
			argsObj = filterToolInput(acc.name, inputMap, toolSchemas)
		}
		parsed, _ := json.Marshal(argsObj)
		// 只记名字/长度: 完整工具入参（文件内容等）不该无条件进日志
		log.Printf("  tool_use emit: name=%s id=%s input_len=%d", acc.name, id, len(parsed))
		emit("content_block_start", map[string]any{
			"type":  "content_block_start",
			"index": idx,
			"content_block": map[string]any{
				"type":  "tool_use",
				"id":    id,
				"name":  acc.name,
				"input": map[string]any{},
			},
		})
		emit("content_block_delta", map[string]any{
			"type":  "content_block_delta",
			"index": idx,
			"delta": map[string]any{
				"type":         "input_json_delta",
				"partial_json": string(parsed),
			},
		})
		emit("content_block_stop", map[string]any{
			"type":  "content_block_stop",
			"index": idx,
		})
		return true
	}

	sawErrorFrame := false
	sawDone, sawFinish := false, false
	processSSELine := func(line string) {
		line = strings.TrimRight(line, "\r\n")
		if !strings.HasPrefix(line, "data:") {
			return
		}
		payload := strings.TrimSpace(line[5:])
		if payload == "" {
			return
		}
		if payload == "[DONE]" {
			sawDone = true
			return
		}

		var obj map[string]any
		if err := json.Unmarshal([]byte(payload), &obj); err != nil {
			return
		}
		if onUsage != nil {
			if u, ok := obj["usage"].(map[string]any); ok && len(u) > 0 {
				lastUsage = u
				onUsage(u)
			}
		}
		if data, ok := obj["data"]; ok {
			if d, ok := data.(map[string]any); ok {
				obj = d
			}
		}

		if errPayload, ok := obj["error"]; ok {
			errBody, _ := json.Marshal(errPayload)
			log.Printf("  upstream SSE error: %s", string(errBody))
			sawErrorFrame = true
			emit("error", map[string]any{"type": "error", "error": errPayload})
			return
		}

		choices, _ := getNested(obj, "choices").([]any)
		if len(choices) == 0 {
			return
		}
		choice, _ := choices[0].(map[string]any)
		if choice == nil {
			return
		}

		delta, ok := choice["delta"].(map[string]any)
		if !ok {
			delta = choice
		}

		// 推理内容先于正文（zen deepseek 等）：映射为 Anthropic thinking 块。
		// reasoning_content 是 OpenAI 兼容层的常用键；部分上游用 reasoning。
		reasoning := ""
		if r, ok := delta["reasoning_content"].(string); ok {
			reasoning = r
		}
		if reasoning == "" {
			if r, ok := delta["reasoning"].(string); ok {
				reasoning = r
			}
		}
		if reasoning != "" {
			openBlock("thinking")
			emit("content_block_delta", map[string]any{
				"type":  "content_block_delta",
				"index": thinkingIndex,
				"delta": map[string]any{
					"type":     "thinking_delta",
					"thinking": reasoning,
				},
			})
		}

		if c, ok := delta["content"].(string); ok && c != "" {
			openBlock("text")
			emit("content_block_delta", map[string]any{
				"type":  "content_block_delta",
				"index": textIndex,
				"delta": map[string]any{
					"type": "text_delta",
					"text": c,
				},
			})
		}

		if tcRaw, ok := delta["tool_calls"].([]any); ok {
			for _, tc := range tcRaw {
				tcMap, _ := tc.(map[string]any)
				if tcMap == nil {
					continue
				}
				idx := 0
				if i, ok := tcMap["index"].(float64); ok {
					idx = int(i)
				}
				acc, exists := pendingTools[idx]
				if !exists {
					acc = &toolAccumulator{index: idx}
					pendingTools[idx] = acc
				}
				if id, ok := tcMap["id"].(string); ok && id != "" {
					acc.id = id
				}
				if fn, ok := tcMap["function"].(map[string]any); ok {
					if name, ok := fn["name"].(string); ok && name != "" {
						acc.name = name
					}
					// 空字符串分片整体跳过（否则序列化成字面量 "" 拼进参数，见
					// collectStreamResponse 同注）；非字符串对象序列化后追加
					if args, ok := fn["arguments"].(string); ok {
						if args != "" {
							acc.args.WriteString(args)
						}
					} else if argsRaw, ok := fn["arguments"]; ok && argsRaw != nil {
						if bts, err := json.Marshal(argsRaw); err == nil {
							acc.args.Write(bts)
						}
					}
				}
			}
		}

		if fr, ok := choice["finish_reason"].(string); ok && fr != "" {
			sawFinish = true
			switch fr {
			case "length":
				stopReason = "max_tokens"
			case "tool_calls":
				stopReason = "tool_use"
			}
		}
	}

	var streamErr error
	reader := bufio.NewReader(upstream.Body)

	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			processSSELine(line)
		}
		if err != nil {
			if err != io.EOF {
				streamErr = err
			}
			break
		}
	}

	// 上游协议内 error 帧（2026-12-07 审计 #4）：error 事件是 Anthropic 规范的
	// 流终止信号——不再补发 closeCurrentBlock/message_delta/message_stop，否则
	// 错误流被伪装成成功收尾（reqlog 记 success、客户端 agent 循环误继续）。
	if sawErrorFrame {
		return
	}

	// 关闭仍在打开的内容块（thinking/text）
	closeCurrentBlock()

	// Emit any remaining un-emitted tool blocks（按 index 升序 —— map 遍历
	// 顺序随机，会让相同请求每次得到不同的工具块顺序）
	idxs := make([]int, 0, len(pendingTools))
	for i := range pendingTools {
		idxs = append(idxs, i)
	}
	sort.Ints(idxs)
	emittedTools := 0
	for _, i := range idxs {
		if acc := pendingTools[i]; !acc.emitted {
			if emitToolBlock(acc) {
				emittedTools++
			}
		}
	}
	if emittedTools > 0 && stopReason == "end_turn" {
		// 上游 finish_reason 常为 stop 但确实发了工具调用；报 end_turn 会让
		// 客户端收尾而不执行工具（agent 循环当场断掉）
		stopReason = "tool_use"
	}

	// 上游中途断流（非 EOF 的真实读错误）: 不能继续伪造 message_delta/end_turn
	// + message_stop —— 那会把截断的响应当成完整成功消息交给客户端
	//（Responses 路径对此发 response.failed，这里按 Anthropic 规范发 error 事件）
	if streamErr != nil {
		log.Printf("  anthropic stream upstream error: %v", streamErr)
		emit("error", map[string]any{
			"type":  "error",
			"error": map[string]any{"type": "api_error", "message": kit.Truncate("upstream stream interrupted: "+streamErr.Error(), 300)},
		})
		return
	}
	// 干净 EOF 但既无 finish_reason 也无 [DONE]：截断流不得补发 message_stop 伪成功。
	if !sawDone && !sawFinish {
		log.Printf("  anthropic stream upstream truncated: missing finish_reason/[DONE]")
		emit("error", map[string]any{
			"type":  "error",
			"error": map[string]any{"type": "api_error", "message": "upstream stream interrupted: missing finish_reason/[DONE]"},
		})
		return
	}

	// 上游 usage 透传给 Anthropic 客户端（Claude Code / ZCode 用它做
	// 上下文预估与自动 compact；一直报 0 会让长会话撑爆上下文才报错）
	usageOut := map[string]any{"output_tokens": 0}
	if lastUsage != nil {
		if ct, ok := lastUsage["completion_tokens"].(float64); ok {
			usageOut["output_tokens"] = int(ct)
		}
		if pt, ok := lastUsage["prompt_tokens"].(float64); ok {
			usageOut["input_tokens"] = int(pt)
		}
	}
	emit("message_delta", map[string]any{
		"type": "message_delta",
		"delta": map[string]any{
			"stop_reason":   stopReason,
			"stop_sequence": nil,
		},
		"usage": usageOut,
	})

	emit("message_stop", map[string]any{"type": "message_stop"})
	log.Printf("  anthropic stream done: blocks=%d tools=%d reason=%s", emitIndex, len(pendingTools), stopReason)
}

// emitAnthropicSSEFromChat 把聚合好的 chat completions 应答按 Anthropic SSE
// 事件序列重发：message_start → text 块（content_block_start/delta/stop）→
// tool_use 块（如有）→ message_delta（stop_reason + usage）→ message_stop。
// 用于 responses 路径的流式 Anthropic 客户端：上游原生 responses SSE 已
// 被聚合为 chat（handleZenAnthropic responses 分支），再以 Anthropic 形态
// 逐事件下发，避免对 stream=true 客户端回非流式 JSON。
func emitAnthropicSSEFromChat(w http.ResponseWriter, chat map[string]any, usageFn func(map[string]any)) {
	flusher := beginSSE(w)

	emit := func(event string, data any) {
		d, _ := json.Marshal(data)
		w.Write([]byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, string(d))))
		if flusher != nil {
			flusher.Flush()
		}
	}

	modelName, _ := chat["model"].(string)
	msgID := "msg_" + fmt.Sprintf("%x", time.Now().UnixMilli())
	stopReason := "end_turn"
	switch getNested(chat, "choices", 0, "finish_reason") {
	case "length":
		stopReason = "max_tokens"
	case "tool_calls":
		stopReason = "tool_use"
	}

	emit("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id":      msgID,
			"type":    "message",
			"role":    "assistant",
			"content": []any{},
			"model":   modelName,
			"usage": map[string]any{
				"input_tokens":  0,
				"output_tokens": 0,
			},
			"stop_reason": nil,
		},
	})

	// 推理内容先发 thinking 块（与流式/非流式转换同口径，2026-12-05）。
	reasoning, _ := getNested(chat, "choices", 0, "message", "reasoning_content").(string)
	if reasoning == "" {
		reasoning, _ = getNested(chat, "choices", 0, "message", "reasoning").(string)
	}
	nextIdx := 0
	if reasoning != "" {
		emit("content_block_start", map[string]any{
			"type":  "content_block_start",
			"index": nextIdx,
			"content_block": map[string]any{
				"type":      "thinking",
				"thinking":  "",
				"signature": "",
			},
		})
		emit("content_block_delta", map[string]any{
			"type":  "content_block_delta",
			"index": nextIdx,
			"delta": map[string]any{
				"type":     "thinking_delta",
				"thinking": reasoning,
			},
		})
		emit("content_block_stop", map[string]any{
			"type":  "content_block_stop",
			"index": nextIdx,
		})
		nextIdx++
	}

	// text 块：整段内容一次下发（上游已聚合，无逐 token 增量）
	text, _ := getNested(chat, "choices", 0, "message", "content").(string)
	if text != "" {
		emit("content_block_start", map[string]any{
			"type":  "content_block_start",
			"index": nextIdx,
			"content_block": map[string]any{
				"type": "text",
				"text": "",
			},
		})
		emit("content_block_delta", map[string]any{
			"type":  "content_block_delta",
			"index": nextIdx,
			"delta": map[string]any{
				"type": "text_delta",
				"text": text,
			},
		})
		emit("content_block_stop", map[string]any{
			"type":  "content_block_stop",
			"index": nextIdx,
		})
		nextIdx++
	}

	// tool_use 块（如有）。块索引必须连续：无文本块时必须从 0 起，
	// 否则 index 跳号会被客户端当成非法流丢弃工具块。
	toolUseEmitted := false
	if tcs, ok := getNested(chat, "choices", 0, "message", "tool_calls").([]any); ok {
		idx := nextIdx
		for _, tc := range tcs {
			tcm, _ := tc.(map[string]any)
			if tcm == nil {
				continue
			}
			fn, _ := tcm["function"].(map[string]any)
			name := ""
			if fn != nil {
				name, _ = fn["name"].(string)
			}
			if name == "" {
				continue
			}
			id, _ := tcm["id"].(string)
			if id == "" {
				id = fmt.Sprintf("toolu_%x_%d", time.Now().UnixMilli(), idx)
			}
			argsObj := map[string]any{}
			if fn != nil {
				if argsStr, ok := fn["arguments"].(string); ok {
					if json.Unmarshal([]byte(argsStr), &argsObj) != nil {
						argsObj = map[string]any{}
					}
				}
			}
			emit("content_block_start", map[string]any{
				"type":  "content_block_start",
				"index": idx,
				"content_block": map[string]any{
					"type":  "tool_use",
					"id":    id,
					"name":  name,
					"input": map[string]any{},
				},
			})
			parsed, _ := json.Marshal(argsObj)
			emit("content_block_delta", map[string]any{
				"type":  "content_block_delta",
				"index": idx,
				"delta": map[string]any{
					"type":         "input_json_delta",
					"partial_json": string(parsed),
				},
			})
			emit("content_block_stop", map[string]any{
				"type":  "content_block_stop",
				"index": idx,
			})
			toolUseEmitted = true
			idx++
		}
	}
	if toolUseEmitted && stopReason == "end_turn" {
		// 有工具块却报 end_turn：客户端会直接收尾、不执行工具（上游
		// finish_reason 常为 stop，工具块却是真的）
		stopReason = "tool_use"
	}

	// usage 透传 + 结束事件
	usageOut := map[string]any{"output_tokens": 0}
	if u, ok := chat["usage"].(map[string]any); ok {
		if ct, ok := u["completion_tokens"].(float64); ok {
			usageOut["output_tokens"] = int(ct)
		}
		if pt, ok := u["prompt_tokens"].(float64); ok {
			usageOut["input_tokens"] = int(pt)
		}
		if usageFn != nil {
			usageFn(u)
		}
	}
	emit("message_delta", map[string]any{
		"type": "message_delta",
		"delta": map[string]any{
			"stop_reason":   stopReason,
			"stop_sequence": nil,
		},
		"usage": usageOut,
	})
	emit("message_stop", map[string]any{"type": "message_stop"})
}

func normalizeOpenAIResponse(obj map[string]any) map[string]any {
	out := make(map[string]any)
	for k, v := range obj {
		if k == "provider_metadata" || k == "proxy_metadata" {
			continue
		}
		out[k] = v
	}

	if choices, ok := out["choices"].([]any); ok {
		normalized := make([]any, 0, len(choices))
		for _, ch := range choices {
			if c, ok := ch.(map[string]any); ok {
				nc := make(map[string]any)
				for k, v := range c {
					if k == "provider_metadata" || k == "proxy_metadata" {
						continue
					}
					nc[k] = v
				}
				if msg, ok := nc["message"].(map[string]any); ok {
					nc["message"] = normalizeMessage(msg)
				}
				if delta, ok := nc["delta"].(map[string]any); ok {
					nd := make(map[string]any)
					for k, v := range delta {
						if k == "provider_metadata" || k == "proxy_metadata" {
							continue
						}
						nd[k] = v
					}
					if tc, ok := nd["tool_calls"].([]any); ok && len(tc) > 0 {
						if nd["content"] == nil {
							nd["content"] = ""
						}
					}
					nc["delta"] = nd
				}
				normalized = append(normalized, nc)
			} else {
				normalized = append(normalized, ch)
			}
		}
		out["choices"] = normalized
	}

	return out
}

func normalizeMessage(msg map[string]any) map[string]any {
	out := make(map[string]any)
	for k, v := range msg {
		if k == "provider_metadata" || k == "proxy_metadata" {
			continue
		}
		out[k] = v
	}
	if tc, ok := out["tool_calls"].([]any); ok && len(tc) > 0 {
		if out["content"] == nil {
			out["content"] = ""
		}
		// 非流式聚合路径的兜底修复：上游偶发损坏 arguments 在这里恢复；
		// 空串补 "{}"（严格客户端/上游不接受空 arguments）
		for _, t := range tc {
			if tm, ok := t.(map[string]any); ok {
				if fn, ok := tm["function"].(map[string]any); ok {
					if a, ok := fn["arguments"].(string); ok {
						fn["arguments"] = chatToolArguments(a)
					} else if fn["arguments"] == nil {
						fn["arguments"] = "{}"
					}
				}
			}
		}
	}
	if c, ok := out["content"].(string); ok {
		out["content"] = c
	}
	return out
}

func getNested(obj map[string]any, keys ...any) any {
	current := any(obj)
	for _, key := range keys {
		switch k := key.(type) {
		case string:
			if m, ok := current.(map[string]any); ok {
				current = m[k]
			} else {
				return nil
			}
		case int:
			// k 必须同时满足上下界：只判 k < len(arr) 时，负数下标会直接 panic
			//（数组越界），而本函数是"取不到就 nil"的宽容语义
			if arr, ok := current.([]any); ok && k >= 0 && k < len(arr) {
				current = arr[k]
			} else {
				return nil
			}
		default:
			return nil
		}
	}
	return current
}

// sortModelEntriesByID 按模型 id 升序稳定排序（/v1/models 段内恒序）。
func sortModelEntriesByID(list []map[string]any) {
	sort.SliceStable(list, func(i, j int) bool {
		a, _ := list[i]["id"].(string)
		b, _ := list[j]["id"].(string)
		return a < b
	})
}

// workbuddyModelEntries 返回 /v1/models 的 WorkBuddy 段条目，段内按 id 恒序。
//
// 段内原始顺序来自上游：cn 对话取 /v3/config 返回序（mergeModelInfos 纯拼接），
// 本地无排序保证——上游改序或 v3 探测降级到 enterprise-only 都会让输出漂移。
//
// 出图模型与页面同源过滤（2026-11-03 用户定「只对外路由各平台页列表可见的
// 模型」+ 同日追定「剔除按费率同源，不按模态一刀切」）：wkbd 页列表按「生效
// 倍率 ≤ 阈值」过滤且倍率缺失不透出（缺失 ≠ 免费），媒体生成模型上游目录不给
// credits 牌价，页面自然不显示。这里对 image_generation / video_generation 条目
// 套用与面板前端 wbRate/wbModelMatchesFilter 同构的倍率筛选（wbEntryRate + 阈值
// pool.model_rate_filter）——当前无牌价全部挡住（2026-11-03 生产实测
// /v1/models 曾比 wkbd 页多出 hunyuan-image-alpha/-edit、hy-image-3.5 三条），
// 将来上游给某个媒体生成模型发了牌价且 ≤ 阈值时会自动放行——afree 未挂
// /v1/videos（/v1/images 同未注册），届时放行即重新违反「列出来的必须调得通」，
// 须先挂载对应端点或改回硬排除。
// /v1/models 与请求闸（servedModelGate）同源，一处筛选两边同时收紧；vendor
// 的 /v1/images 端点在网关层未注册（生产实测 404），即使目录放行，专用出图
// 调用入口仍不存在。
//
// 对话条目按 id 稳定排序：前缀 wbcn:/wbgb: 的字典序天然让 cn 在 global 前，
// 与 vendor 原有域序一致。排序放在 afree 侧而非 vendor 目录
// （internal/workbuddy/），避免下次 sync_workbuddy 三方合并冲突。
func workbuddyModelEntries() []map[string]any {
	// 展示门控与请求入口闸同口径（platform_routability.go）：没有可用账号时
	// 整段不出目录。vendor 对话段由 AvailableUIDs 自然门控——在 app 层统一
	// 闸一次，顺带盖住对话缓存短暂 stale 的回放窗口。
	if workbuddy.WorkbuddySub == nil || !platformHasRoutableCredential(platWorkBuddy) {
		return nil
	}
	list := (workbuddy.WorkbuddySub).ModelList()
	chat := make([]map[string]any, 0, len(list))
	// 媒体生成单列条目（vendor generationModelEntries 产出：image_generation /
	// video_generation）与前端 wbModelMatchesFilter 同口径的费率筛选：倍率缺失/
	// 不可解析一律隐藏（缺失 ≠ 免费），生效倍率 ≤ 阈值（含等号，1e-9 容差）才
	// 放行。阈值分域（2026-11-07）：按条目 id 前缀取 CN/国际阈值。
	//
	// video_generation 2026-11-13 补接：vendor 的视频单列（「视频走
	// /v1/videos/generations」）晚于本筛选落地，app 层此前只认 image_generation
	// ——afree 未挂 /v1/videos，视频条目透出对话目录却没有任何可达端点
	//（2026-11-13 审计实测：kling-video-v3/minimax-video-h3 chat 探针上游 11103
	// 「Backend [maas] is not supported」，官方拒绝），违反「列出来的必须调得通」。
	// 目录与请求闸同源消费本函数，此处收紧两边同时生效；newapi 渠道映射里的
	// 同名目标随之 404，属预期（映射应删去这两条）。
	mediaEntry := func(m map[string]any) bool {
		isImage, _ := m["image_generation"].(bool)
		isVideo, _ := m["video_generation"].(bool)
		return isImage || isVideo
	}
	for _, m := range list {
		if mediaEntry(m) {
			id, _ := m["id"].(string)
			if rate, ok := wbEntryRate(m); !ok || rate > (workbuddy.WorkbuddySub).WorkbuddyRateThresholdFor(id)+1e-9 {
				continue
			}
		}
		chat = append(chat, m)
	}
	sortModelEntriesByID(chat)
	return chat
}

// wbEntryRate 把模型条目的倍率字段解析成数值，语义与面板前端 wbRate/wbNumber
// 同构（出图模型费率同源筛选的数据面）：
//   - promo 生效需 promo_factor 与 promo_credits 同时在场且 promo_credits 非
//     空串（前端 promoted 判据同款）；此时只看 promo_credits，解析失败即缺失
//     （不回落 credits，与前端一致）；
//   - 否则取 credits；
//   - 字段缺失/空串/剥掉装饰后无数字（"abc"/"NaN"/"Infinity"）一律 (0,false)。
func wbEntryRate(m map[string]any) (float64, bool) {
	pick := func(v any) (float64, bool) {
		switch x := v.(type) {
		case float64:
			return x, true
		case string:
			cleaned := strings.Map(func(r rune) rune {
				if (r >= '0' && r <= '9') || r == '.' || r == '-' {
					return r
				}
				return -1
			}, x)
			if !strings.ContainsAny(cleaned, "0123456789") {
				return 0, false
			}
			n, err := strconv.ParseFloat(cleaned, 64)
			if err != nil {
				return 0, false
			}
			return n, true
		}
		return 0, false
	}
	pf, hasPf := m["promo_factor"]
	pc, hasPc := m["promo_credits"]
	if hasPf && pf != nil && hasPc && pc != nil {
		if pc != "" {
			return pick(pc)
		}
		return 0, false
	}
	return pick(m["credits"])
}

// servedModelEntries 对外模型目录的单一口径：全平台聚合（cline/zen/wb/
// trae/other/combo 别名）减去平台封禁与模型黑名单，每条目经
// normalizeModelEntry 统一为基础 7 字段（2026-11-28 用户定；HandleModels
// 出口再补 context_length/max_output_tokens 兼容别名）。/v1/models
// 输出与请求路径的服务闸共用，保证「目录里能看到的才能请求到」严格一致。
func servedModelEntries() []map[string]any {
	// 注册表驱动聚合（2026-12-12 审计 P2-11）：按 platform.Default 注册序遍历
	// Catalog 描述符，各段 EntriesFn 已含平台专属门控；隐藏平台整段跳过且不
	// 触发拉取（零上游）。展示段序按产品口径（Cline → FreePI → OpenCode →
	// TraeWork → WorkBuddy → Other，2026-11-21 用户定）而非注册序——注册序只
	// 承载分发链语义，目录展示序单独钉死在此常量中，两者不互相牵引。
	// cline 段预热 ensureModelsFresh（冷缓存拉取）保留在取条目之前按 kind 判定。
	type seg struct{ kind string }
	segs := []seg{
		{platform.KindCline}, {platform.KindFreepi}, {platform.KindZen},
		{platform.KindTraework}, {platform.KindWorkBuddy}, {platform.KindXhxwork},
		{platform.KindLoomy}, {platform.KindOther},
	}
	var data []map[string]any
	for _, sg := range segs {
		if isPlatformHidden(sg.kind) {
			continue
		}
		c, ok := platform.Default.Lookup(sg.kind).(platform.Catalog)
		if !ok {
			continue
		}
		if sg.kind == platform.KindCline {
			ensureModelsFresh()
		}
		segEntries := c.ModelEntries()
		if sg.kind == platform.KindZen {
			nowMs := time.Now().UnixMilli()
			for _, e := range segEntries {
				e["created"] = nowMs
				if _, has := e["cost"]; !has {
					e["cost"] = "free"
				}
			}
		}
		data = append(data, segEntries...)
	}
	// combo 别名模型保持手工拼装：虚拟模型无描述符，展示门控同平台段。
	for _, c := range listCombos() {
		if !platformHasRoutableCredential(c.Platform) {
			continue
		}
		data = append(data, map[string]any{
			"id":      c.ID,
			"object":  "model",
			"created": c.CreatedAt.UnixMilli(),
			"status":  "active",
			"cost":    "free",
		})
	}
	return filterServedEntries(data)
}

// visibleModelEntries 目录可见性过滤：平台封禁 + 模型黑名单。保留 vendor 富字段。
func visibleModelEntries(data []map[string]any) []map[string]any {
	kept := data[:0]
	for _, m := range data {
		if id, _ := m["id"].(string); id != "" {
			if HiddenPlatformOf(id) != "" {
				continue
			}
			if BannedPlatformOf(id) != "" {
				continue
			}
			if IsModelBlacklisted(id) {
				continue
			}
		}
		kept = append(kept, m)
	}
	return kept
}

// filterServedEntries /v1/models 出口：可见性过滤 + 条目归一化（对外 7 字段契约）。
func filterServedEntries(data []map[string]any) []map[string]any {
	nowMs := time.Now().UnixMilli()
	kept := visibleModelEntries(data)
	for i := range kept {
		kept[i] = normalizeModelEntry(kept[i], nowMs)
	}
	return kept
}

// PlatformModelEntries 单平台段目录（面板模型区端点用）：只计算该平台，避免为
// 一次面板请求聚合全部平台（Cline 同步/各平台动态拉取）。可见性口径与
// /v1/models 一致，但**不做 7 字段归一化**——面板要展示倍率/上下文/思考档，
// 与 WorkBuddy 目录同信息密度（2026-12-02）。
// platformCatalogEntriesFor 按 kind 取注册表目录条目（单平台目录唯一出口，
// 2026-12-12 审计 P2-11）：未注册/无目录能力返回 nil；kind 为空同样 nil。
// other 子平台复合键（other:<slug>）同样可查（描述符 EntriesFn 已按 slug 展开）。
func platformCatalogEntriesFor(kind string) []map[string]any {
	if kind == "" {
		return nil
	}
	if c, ok := platform.Default.Lookup(kind).(platform.Catalog); ok {
		return c.ModelEntries()
	}
	return nil
}

func PlatformModelEntries(kind string) []map[string]any {
	// 备用实例上独享平台按「未接入」处理：面板单平台目录也不返回。
	if isPlatformHidden(kind) {
		return nil
	}
	// 单平台目录走注册表 EntriesFn（2026-12-12 审计 P2-11）：此前 switch 只认
	// misakano 三平台、其余恒 nil，与注册表 EntriesFn（8 平台全有）双轨。
	// EntriesFn 已在各描述符内完成平台专属门控（白名单/开关），此处只叠加
	// 通用可见性过滤（封禁/黑名单/独享），与全量目录口径一致。
	data := platformCatalogEntriesFor(kind)
	if data == nil {
		return nil
	}
	return visibleModelEntries(data)
}

// normalizeModelEntry /v1/models 条目归一化（2026-11-28 用户定）：全平台统一
// 基础 7 字段（id/object/created/status/cost/context/output），缺失置 nil
// 不给假信息；数值 0 视为未知（与 vendor 侧「上游未下发 0」同语义）。
// 平台特有富元数据（name/tags/requiresStream/realm/multiplier 等）不再出现在
// 对外目录——管理端点（/admin/api/models、ModelEntriesDetailed）保持原样，
// 面板消费不受影响。各段字段名映射：cline/wb 用 context_length /
// max_output_tokens，trae 用 context_window / max_tokens，zen 原生
// context/output。旧实现逐段 delete(owned_by/source) 的收口职责由本函数
// 重构 map 一并承担。
func normalizeModelEntry(m map[string]any, nowMs int64) map[string]any {
	id, _ := m["id"].(string)
	obj, _ := m["object"].(string)
	if obj == "" {
		obj = "model"
	}
	created := entryInt64(m["created"])
	if created == 0 {
		created = nowMs
	}
	status, _ := m["status"].(string)
	if status == "" {
		status = "active"
	}
	return map[string]any{
		"id":      id,
		"object":  obj,
		"created": created,
		"status":  status,
		"cost":    entryString(m["cost"]),
		"context": entryPositiveNumber(m, "context", "context_length", "context_window"),
		"output":  entryPositiveNumber(m, "output", "max_output_tokens", "max_tokens"),
	}
}

// entryInt64 / entryString / entryPositiveNumber：归一化的容错取值助手。
// vendor/本仓各段对同名键的类型不一（int / int64 / float64 / string），统一
// 在这里折算；缺失/空串/非正数一律回落零值语义（nil / 0）。
func entryInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	}
	return 0
}

func entryString(v any) any {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return nil
}

func entryPositiveNumber(m map[string]any, keys ...string) any {
	for _, k := range keys {
		switch x := m[k].(type) {
		case int:
			if x > 0 {
				return x
			}
		case int64:
			if x > 0 {
				return x
			}
		case float64:
			if x > 0 {
				return x
			}
		}
	}
	return nil
}

// gateRefreshMinInterval / gateRefreshLast 见 cline.StrictModelGate（models.go）：
// 目录闪断空窗（zen 目录分钟级同步、prune 后秒回）里的请求不应误拒，
// 节流地强制刷新两份缓存再重查，30 秒窗口内多个未命中只真实刷新一次。

// servedModelGate 请求路径的模型服务闸（2026-10-31 用户定，三入口统一收口）：
//   - 已拉黑模型直接拒（此前拉黑只摘目录不拦请求，重复请求仍打上游）；
//   - 不在对外目录的模型直接拒 —— 与 /v1/models 严格同口径（x/y 平台各自
//     只服务自己目录里的模型，网关整体提供并集；客户端拼错/编造的模型名
//     不再透传上游乱猜）。
//
// 空 model 放行：由既有入口校验（三端点 model 必填 400）负责错误语义。
// 返回 (httpStatus, message)；status 0 = 放行。
func servedModelGate(model string) (int, string) {
	model = strings.TrimSpace(model)
	if model == "" {
		return 0, ""
	}
	// 模型拉黑拒请求：ALLOW_BANNED=true 时跳过（封禁退化为仅目录摘除，
	// 请求照常路由——调试/灰度开关）。被拉黑模型同时被摘出目录，"不在目录"
	// 的兜底拒也会拦它，所以放行必须在 modelIsServed 之前短路。
	if banned := IsModelBlacklisted(model); banned && AllowBanned() {
		return 0, ""
	} else if banned {
		return http.StatusNotFound, "model " + model + " is banned and no longer served by this gateway" +
			" (see the Banned models table in the admin panel)"
	}
	// 平台封禁把整段目录摘掉（servedModelEntries 过滤），modelIsServed 会
	// 因"不在目录"连带拒掉被封禁平台的全部模型——ALLOW_BANNED=true 时这层
	// 连带也放行（该平台的模型 ID 仍可路由），否则开关对平台封禁无效。
	if AllowBanned() && BannedPlatformOf(model) != "" {
		return 0, ""
	}
	if modelIsServed(model) {
		return 0, ""
	}
	// 未命中不立即拒绝：目录按分钟刷新且上游存在闪断空窗（2026-09-27 实测
	// zen 目录 prune 后秒回），请求可能恰好落进空窗。节流地强制同步再重查，
	// 仍找不到才拒——真不存在的模型会在这里被拦住，不再透传上游。
	if cline.ThrottledCatalogRefresh("served gate") {
		if modelIsServed(model) {
			return 0, ""
		}
	}
	// freepi 路由白名单（2026-11-24 用户定 400）：目录内但未勾选的模型区别于
	// "编造/已删模型"的 404——白名单是运营选择而非不存在。非白名单模型已从
	// /v1/models 摘除，必然穿过 modelIsServed 落到这里。
	if bare, ok := freepi.StripPrefix(model); ok {
		bare = strings.TrimSpace(bare)
		if bare != "" {
			if _, inCat := freepi.ResolveModel(bare); inCat && !freepi.Get().ModelRouted(bare) {
				return http.StatusBadRequest, "model " + model + " is not routed — tick it in the FreePI model " +
					"catalog (unchecked models are not served while any tick exists)"
			}
		}
	}
	return http.StatusNotFound, "model " + model + " is not served by this gateway (see /v1/models for the model list)"
}

// modelIsServed 模型是否在对外目录（/v1/models 同口径）。对外 ID 天然带
// 平台前缀（cline: opcd: wbcn: wbgb: twcn:/twgb: stxhx: loomy: freepi:，外加
// 运营自定义的 Other 子平台前缀、combo 别名；2026-11-28 前缀硬切，旧 zen:/
// cline-free/ 不在目录即拒；2026-11-30 TraeWork 换线，旧 tacn:/tagb: 同口径移除），
// 请求侧精确匹配即可（2026-10-31 用户定：不做裸名拼写兼容，
// 不在 models api 输出里的形态一律拒）。
//
// 性能（2026-12-13，收尾 12-07 §九建议1）：不再每请求全平台聚合后线性扫。
// 先按路由归属定平台，只查该平台一段（PlatformModelEntries 与全量共用
// EntriesFn+visible 过滤，口径不变）；combo 别名额外查别名表；裸名归
// Cline、未知前缀/other 动态前缀回落全量（other 子平台靠运行时前缀表，
// 不能静态短路）。cline 段保留 ensureModelsFresh 预热（冷缓存拉取语义）。
func modelIsServed(model string) bool {
	model = strings.TrimSpace(model)
	if model == "" {
		return true
	}
	if servedInPlatformSegment(model) {
		return true
	}
	// combo 别名只在别名表里，不在任一平台段的 EntriesFn 结果中：
	// 全量口径里其可见性 = 平台可路由，路由归属平台即声明平台。
	if c := resolveCombo(model); c != nil && platformHasRoutableCredential(c.Platform) {
		// 别名本身还要过通用可见性（封禁/黑名单在闸前已判，这里只问在册）。
		return HiddenPlatformOf(model) == "" && BannedPlatformOf(model) == "" && !IsModelBlacklisted(model)
	}
	return false
}

// servedInPlatformSegment 按路由归属平台只查一段目录；归属为空（未知/
// 动态 other 前缀）返回 false 由上层全量兜底判定。
func servedInPlatformSegment(model string) bool {
	kind := ModelRoutePlatformKey(model)
	if kind == "" {
		// 无法静态归属（未知前缀/空）：全量同口径兜底，保证不漏 other 动态前缀。
		for _, m := range servedModelEntries() {
			if id, _ := m["id"].(string); id == model {
				return true
			}
		}
		return false
	}
	if isPlatformHidden(kind) {
		return false
	}
	if kind == platform.KindCline {
		ensureModelsFresh()
	}
	for _, m := range visibleModelEntries(platformCatalogEntriesFor(kind)) {
		if id, _ := m["id"].(string); id == model {
			return true
		}
	}
	// zen 目录裁剪宽限期：条目已移出 live 列表但仍在 ZenPruneGrace 内，
	// 请求入口必须与解析侧同口径放行（见 ZenPruneGrace 注释）。
	if kind == platform.KindZen && zen.ZenModelInGrace(strings.TrimPrefix(model, zen.ZenModelPrefix)) {
		return true
	}
	return false
}

// classifyReqRoute 请求日志路由归类（reqlog.RouteClassifier 的装配根实现）：
// 分发判定属网关职责，reqlog 只消费归类结果。route 是统计桶（日志 Route 列
// 展示 labelRoute）。Other 子平台各自带自定义前缀：统计仍归 other 桶（面板
// Other 卡片是一张总卡），但日志展示用子平台前缀本身。
func classifyReqRoute(r *http.Request, model string) (route, labelRoute string) {
	route, labelRoute = "unclassified", ""
	otherPlatform, _, otherHit := other.ResolvePrefix(model)
	switch {
	case strings.HasPrefix(r.URL.Path, "/admin") || strings.Contains(r.URL.Path, "health"):
		route = "admin"
	case strings.HasPrefix(model, zen.ZenModelPrefix) || strings.HasPrefix(model, "opencode/") || strings.HasPrefix(model, "zen/"):
		route = "zen"
	case shouldServeWorkBuddy(model):
		route = "workbuddy"
	case strings.HasPrefix(model, freepi.ModelPrefix+":"):
		route = "freepi"
	case traework.IsPlatformModel(model):
		route = "traework"
	case xhxwork.IsPlatformModel(model):
		route = "xhxwork"
	case loomy.IsPlatformModel(model):
		route = "loomy"
	case otherHit:
		route = "other"
		labelRoute = otherPlatform.Prefix
	case model != "":
		route = "cline"
	case strings.Contains(r.URL.Path, "models"):
		route = "meta"
	}
	if labelRoute == "" {
		labelRoute = route
	}
	return route, labelRoute
}

// ============ /v1 端点导出面（装配根注册用）============

// RequestAPIKeyHeader 从请求头提取网关 API key（x-api-key 优先，其次
// Authorization: Bearer 大小写不敏感）。P1-3 预检与正鉴权共用同一提取口径。
func RequestAPIKeyHeader(r *http.Request) string {
	key := r.Header.Get("x-api-key")
	if key == "" {
		if b := r.Header.Get("Authorization"); len(b) > 7 && strings.EqualFold(b[:7], "Bearer ") {
			key = b[7:]
		}
	}
	return key
}

// APIKeyValid header-only 鉴权判定（不读请求体）：API_KEY env 优先，其次
// 动态 key 列表；列表为空放行（本地模式）。P1-3 鉴权预检复用本判定——
// 预检只是「是否值得读满 body」的门，正鉴权仍由 APIKeyAuth 在内层执行并
// 回 401，预检不通过时中间件跳过 ReadAll 直接放行内层回 401。
func APIKeyValid(r *http.Request) bool {
	key := RequestAPIKeyHeader(r)
	if envKey := APIKeyEnv(); envKey != "" {
		return subtle.ConstantTimeCompare([]byte(key), []byte(envKey)) == 1
	}
	keys := poolKeysSnapshot()
	if len(keys) == 0 {
		return true
	}
	for _, k := range keys {
		if k == "" {
			// 空 key 条目视同未配置，绝不能匹配空 Authorization。
			continue
		}
		if subtle.ConstantTimeCompare([]byte(key), []byte(k)) == 1 {
			return true
		}
	}
	return false
}

// APIKeyAuth /v1 三端点共享的 API key 鉴权中间件。
func APIKeyAuth(next http.HandlerFunc) http.HandlerFunc {
	return CORSHandler(func(w http.ResponseWriter, r *http.Request) {
		// 会话粘性（2026-11-25）：显式会话 ID 注入 ctx，供 freepi.Chat 把同一
		// 对话锁定在同一把 key（避免同 messages 换 Bearer 触发上游风控）。
		// 三条 /v1 路径（chat/responses/messages）统一经此中间件，无需逐入口改。
		sid := r.Header.Get("x-freepi-session")
		if sid == "" {
			sid = r.Header.Get("x-opencode-session")
		}
		if sid = strings.TrimSpace(sid); sid != "" {
			r = r.WithContext(freepi.WithStickySession(r.Context(), sid))
		}
		key := r.Header.Get("x-api-key")
		if key == "" {
			// RFC 7235: "Bearer" 前缀大小写不敏感（客户端可能发 "bearer"）。
			if b := r.Header.Get("Authorization"); len(b) > 7 && strings.EqualFold(b[:7], "Bearer ") {
				key = b[7:]
			}
		}

		// API_KEY 环境变量优先：设置后它是 /v1 唯一有效凭证（无状态部署模式）
		if envKey := APIKeyEnv(); envKey != "" {
			if subtle.ConstantTimeCompare([]byte(key), []byte(envKey)) != 1 {
				writeAPIError(w, http.StatusUnauthorized, "invalid API key (server requires the API_KEY env value)", "auth_error")
				return
			}
			next(w, r)
			return
		}

		// 未设置 API_KEY：沿用管理面板生成的动态 key 列表；列表为空则放行（本地模式）
		keys := poolKeysSnapshot()
		if len(keys) == 0 {
			next(w, r)
			return
		}

		valid := false
		for _, k := range keys {
			if subtle.ConstantTimeCompare([]byte(key), []byte(k)) == 1 {
				valid = true
				break
			}
		}

		if !valid {
			writeAPIError(w, http.StatusUnauthorized, "invalid API key. Generate one at /admin/ or set x-api-key header", "auth_error")
			return
		}
		next(w, r)
	})
}

// HandleModels /v1/models 输出（servedModelEntries + 兼容别名补齐）。
func HandleModels(w http.ResponseWriter, r *http.Request) {
	data := servedModelEntries()
	// servedModelEntries 已把每条目收口为基础 7 字段（id/object/created/
	// status/cost/context/output，见 normalizeModelEntry）。这里再补一对
	// 兼容别名：context_length / max_output_tokens（业内聚合器惯例命名，
	// newapi 渠道映射与 IDE 客户端在读这两个名）。来源字段名不一的归一
	// 已在 normalizeModelEntry 完成（cline/wb 的 *_length、trae 的
	// context_window、zen 的 context/output 各自映射）。零值不透出——
	// 与 vendor 侧「不透出假 131072」同哲学；上游无数据不编造。
	//（2026-12-07 审计 #10：原注释描述的重构前透传行为已不存在。）
	for _, m := range data {
		normalizeModelEntryFields(m)
	}
	writeJSON(w, http.StatusOK, map[string]any{"object": "list", "data": data})
}

// HandleChat /v1/chat/completions 分发链。
func HandleChat(w http.ResponseWriter, r *http.Request) {
	// G3 终局：任一分发返回前冲刷外层还原出口扣留字节（finishRestoreWriter
	// 对非还原出口 no-op）；包装在各平台分支内完成，defer 统一收尾。
	defer func() { FinishRestoreWriter(w) }()
	if r.Method != "POST" {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed", "invalid_request_error")
		return
	}

	body, err := reqlog.ReadBodyBounded(r.Body)
	if err != nil {
		if errors.Is(err, reqlog.ErrBodyTooLarge) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, err.Error(), "invalid_request_error")
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error(), "parse_error")
		return
	}

	var params map[string]any
	if err := json.Unmarshal(body, &params); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error(), "parse_error")
		return
	}

	isStream, _ := params["stream"].(bool)
	toolCount := 0
	if tools, ok := params["tools"].([]any); ok {
		toolCount = len(tools)
	}
	// 复用共享提取器（嵌套+扁平兜底，2026-12-11 审计 G7）：此前内联只认
	// function.name，扁平形态文本层零包装。
	toolNames := toolNamesOfChat(params)
	model, _ := params["model"].(string)
	log.Printf("  client: stream=%v tools=%d model=%s", isStream, toolCount, model)
	// 无 model 请求一律 400：现代客户端 model 必填，静默兜底只会掩盖
	// 调用方配置错误（fail-closed）
	if strings.TrimSpace(model) == "" {
		writeAPIError(w, http.StatusBadRequest, "model is required", "invalid_request_error")
		return
	}

	// 网关层文本工具调用兜底（internal/textcall，2026-11-07）：请求带 tools
	// 时包一层响应改写器——所有引擎（wbcn/trae/zen/...）的
	// 响应出口统一在此把模型模仿历史编码格式输出的 `[调用工具 ...]` 转回
	// 结构化 tool_calls。trae 引擎内部已有同样一层（vendored
	// trae2api/server/textcall.go），转过的流到这里无文本可转、自然空转；
	// 本层兜住其余全部引擎。无 tools 请求不包装，零开销。
	// 假名范围与出站改名同源（2026-12-11 审计 G1）：zen 传域包候选映射
	// （排除 gate），其余平台按路由键现算 Build；两者都只认真正发出的假名。
	if len(toolNames) > 0 {
		var ren *toolrename.Mapping
		if toolRenameKind(ModelRoutePlatformKey(model)) == toolrename.KindZen {
			ren = toolrename.Build(toolrename.KindZen, zen.ZenRenameCandidates(params))
		} else {
			ren = toolrename.Build(toolRenameKind(ModelRoutePlatformKey(model)), toolNames)
		}
		w = newTextCallGateway(w, toolNames, model, ren)
	}

	// WorkBuddy 路由：只接管源项目定义的 realm 前缀（cn:/global:），
	// 裸模型名仍走现有 Cline/OpenCode 目录，避免静默改路由。
	if shouldServeWorkBuddy(model) {
		// 工具改名二期：改写 params 后重序列化（wb 引擎从该 JSON 构建出站）。
		if m := toolrename.Build(toolrename.KindWorkbuddy, toolNames); m != nil {
			toolrename.RewriteChatForm(params, m)
			w = toolrename.NewRestoreWriter(w, m)
			if b2, err2 := json.Marshal(params); err2 == nil {
				body = b2
			}
		}
		stream, _ := params["stream"].(bool)
		if stream && StreamBuffered() {
			serveWorkBuddyChatBuffered(w, r, params, body, (workbuddy.WorkbuddySub).ServeWorkBuddyChat)
			return
		}
		(workbuddy.WorkbuddySub).ServeWorkBuddyChat(w, r, body)
		return
	}

	// combo 别名模型：改写为平台上游真实模型后按平台路由;
	// combo 可声明 useProxies 让该别名走出口代理池
	useProxies := clineProxiesEnabled()
	if c := resolveCombo(model); c != nil {
		log.Printf("  combo %q -> %s model %q (useProxies=%v)", model, c.Platform, c.Target, c.UseProxies)
		params["model"] = c.Target
		model = c.Target
		if c.UseProxies {
			useProxies = true
		}
	}
	if shouldServeWorkBuddy(model) {
		// 工具改名二期：同上，combo 改写 model 后的 wb 分支。
		if m := toolrename.Build(toolrename.KindWorkbuddy, toolNames); m != nil {
			toolrename.RewriteChatForm(params, m)
			w = toolrename.NewRestoreWriter(w, m)
		}
		rewritten, err := json.Marshal(params)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, err.Error(), "api_error")
			return
		}
		stream, _ := params["stream"].(bool)
		if stream && StreamBuffered() {
			serveWorkBuddyChatBuffered(w, r, params, rewritten, (workbuddy.WorkbuddySub).ServeWorkBuddyChat)
			return
		}
		(workbuddy.WorkbuddySub).ServeWorkBuddyChat(w, r, rewritten)
		return
	}

	// 前缀平台（freepi/traework/xhxwork/loomy/other）：分发按登记表遍历
	// （R1，见 dispatch_table.go）。新增平台加一行即可，漏加由
	// TestDispatchTableCoversRegisteredPlatforms 红灯。
	for _, ph := range prefixedChatHandlers {
		if !ph.match(model) {
			continue
		}
		w = toolRenameApplyChat(ph.kind, params, w)
		ph.handle(w, r, params)
		return
	}

	// Override system prompt from override.md for OpenAI format
	applyOverride(params)

	// zen 免费模型路由
	if route := routeModel(model); route == "zen" {
		// zen 的改写在域包出站 body 处，这里只包还原出口。
		if m := toolrename.Build(toolrename.KindZen, zen.ZenRenameCandidates(params)); m != nil {
			w = toolrename.NewRestoreWriter(w, m)
		}
		handleZenChat(w, r, params)
		return
	} else if route == "reject" {
		writeAPIError(w, http.StatusBadRequest, fmt.Sprintf("model %q is a paid zen model; only free zen models are proxied", model), "invalid_request_error")
		return
	}

	// 走到这说明是 cline 路由：未知模型名显式拒绝，而不是静默替换成默认模型
	if msg := cline.StrictModelGate(model); msg != "" {
		writeAPIError(w, http.StatusBadRequest, msg, "invalid_request_error")
		return
	}

	// 冷却中的模型显式 503（上游 2026-11-08 自愈修复的本地落地）：列表里
	// 藏掉不够——IDE 把模型名钉在配置里从不看 /v1/models，继续路由会让
	// 每次失败把冷却无限续期。宁弃请求不撞已知坏模型。
	if clineModelCooling(model) {
		writeAPIError(w, http.StatusServiceUnavailable, "model "+model+" is temporarily cooling down after repeated failures, retry later", "temporarily_unavailable")
		return
	}

	upstreamStream := isStream
	if !isStream {
		model := cline.NormalizeRequestModel(model)
		if cline.UpstreamNeedsStream(model) {
			upstreamStream = true
			// 我们替客户端开了流式：补 include_usage，否则聚合后 usage 缺失
			withStreamUsage(params)
			log.Printf("  model %s requires stream: forcing upstream stream, will aggregate", model)
		}
	}

	// cline 出站工具改名（方案二一期）：在严格门/冷却闸之后、池检查之前——
	// 这些闸不依赖工具名。BuildUpstreamBody 从 params 拷贝工具，改写随行。
	w = toolRenameApplyChat(toolrename.KindCline, params, w)

	// cline 路由需要账号池；zen 免费模型不需要账号池，
	// 因此该检查放在路由之后而不是函数开头
	if poolAccountCount() == 0 {
		writeAPIError(w, http.StatusUnauthorized, "No accounts in pool. Run with --add-account or add via /admin/.", "auth_error")
		return
	}

	// 客户端要流式：走"缓冲+中断重试"路径（上游断流对客户端不可见，
	// 杜绝下游把截断流当正常结束的"伪完成"）。必须放在 cline.CallAutoStream
	// 之前——每次重试都要重新调它。非流式路径保持原样。
	if isStream {
		handleClineStreamBuffered(w, r, params, useProxies)
		return
	}

	resp, acc, streamed, err := cline.CallAutoStream(r.Context(), params, upstreamStream, useProxies)
	if err != nil {
		log.Printf("  api error: %v", err)
		writeUpstreamAPIError(w, model, err, upstreamErrorStatus(err, http.StatusInternalServerError))
		return
	}
	defer resp.Body.Close()

	// 当场改流式重试过：上游那份是 SSE，即便客户端要的是非流式也要走聚合
	upstreamStream = upstreamStream || streamed

	usageFn := cline.AccountUsageFn(acc, params)

	if upstreamStream {
		// 传真实模型名给自愈记账：上游 0 字节即报错时帧里没有 model，
		// 只能靠这里。用 cline.NormalizeRequestModel 保证与实际调用的名字一致。
		out, err := collectStreamResponse(resp, cline.NormalizeRequestModel(model))
		if err != nil {
			// collectStreamResponse 内部已经按帧内 model（拿不到时用我们传的
			// hint）记过失败了。这里**不能**再记一次：两条路径在"帧内 model
			// 等于请求 model"这个最常见的形态下同时命中，FailStreak 一次失败
			// 就 +2，阈值 3 实际两次就触发。
			writeUpstreamAPIError(w, model, err, http.StatusInternalServerError)
			return
		}
		// 流聚合成功 = 这个模型真的能干活，此时才清失败计数。
		// 用响应里自报的 model 记账，不要用 cline.NormalizeRequestModel：
		// 它对未知 id 原样透传（不保证是实际服务的模型），等于拿 A 的成功
		// 去清 B 的失败计数（真模型 streak 不变，而健康模型被莫名"复活"）。
		cline.RecordModelSuccess(servedModelOf(out, model))
		if usageFn != nil {
			u, _ := out["usage"].(map[string]any)
			usageFn(u)
		}
		out = normalizeOpenAIResponse(out)
		truncateAtStopSequences(out, stopSequencesFrom(params))
		contentStr, _ := getNested(out, "choices", 0, "message", "content").(string)
		finishReason := getNested(out, "choices", 0, "finish_reason")
		log.Printf("  nonstream (aggregated): model=%v content_len=%d finish=%v",
			out["model"], len(contentStr), finishReason)
		// 坏 tool_call 闸（2026-11-27 审计 G3）：聚合分支此前无闸，写 200 前补上。
		if bad := guardBadToolCallsChat(out, params, nil); bad != "" {
			log.Printf("  nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
			writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
			return
		}
		writeJSON(w, http.StatusOK, out)
		return
	}

	// 纯非流式上游（cline 直返 JSON）：d8fbb8f1 出包重构丢失了本尾行，导致该
	// 分支无任何写出、Go http 层回隐式 200 空响应体（2026-11-27 审计 G1）。
	// 补回写出（写前过坏 tool_call 闸）。
	finishClineChatNonStream(w, resp, params, usageFn)
}

// finishClineChatNonStream cline 纯非流式收尾：读上游 JSON → 坏 tool_call 闸 →
// 既有 usage 记账/stop 截断/写出。抽函数供 G1 回归测试（2026-11-27）。
func finishClineChatNonStream(w http.ResponseWriter, resp *http.Response, params map[string]any, usageFn func(map[string]any)) {
	rawBody, rerr := readBodyBounded(resp.Body, sseBufferLimit)
	if rerr != nil {
		m, _ := params["model"].(string)
		writeUpstreamAPIError(w, m, rerr, http.StatusInternalServerError)
		return
	}
	var chatObj map[string]any
	if jerr := json.Unmarshal(rawBody, &chatObj); jerr == nil && chatObj != nil {
		out := chatObj
		if data, ok := chatObj["data"].(map[string]any); ok {
			out = data
		}
		if bad := guardBadToolCallsChat(out, params, nil); bad != "" {
			log.Printf("  nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
			writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
			return
		}
	}
	handleNonStreamResponseWithUsage(w, &http.Response{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       io.NopCloser(bytes.NewReader(rawBody)),
	}, usageFn, stopSequencesFrom(params))
}

// HandleAnthropic /v1/messages。
func HandleAnthropic(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed", "invalid_request_error")
		return
	}
	handleAnthropicMessages(w, r)
}
