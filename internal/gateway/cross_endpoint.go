package gateway

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"afree-proxy/internal/freepi"
	"afree-proxy/internal/other"
)

// ============ /v1/responses 与 /v1/messages 的全平台接入 ============
//
// 此前这两个端点只路由 zen/workbuddy/cline，前缀平台（trae:/
// Other 子平台）进不去。本文件把"带平台前缀的模型"统一归口到一个
// chat 调用器：输入已归一的 OpenAI chat params，输出 OpenAI chat 形态响应
// （流式=完整 SSE、非流式=JSON），再经既有的 chat→responses / chat→anthropic
// 转换件回写给客户端。zen/workbuddy 仍走各自的专用路径（协议差异大）。

// platformChatCall 平台统一 chat 调用器：stream=true 时 Body 为 chat SSE，
// stream=false 时为聚合 JSON。调用器内部负责选号/出口解析/重试。
// 第二返回值是该次上游尝试的记账回调（key 已捕获在闭包里，传 usage 帧即记
// token；trae 在聚合内部自行记账，回调恒 nil）。stream=true 时由
// bufferedStreamCaller 在最终成功那次以末帧调用后不再外传（重试的中间尝试
// 不记账，回放路径也不逐帧重复记账）。
type platformChatCall func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error)

// platformModelErr 未命中模型/未配置凭据类错误：对客户端 400/401 而非 502。
type platformModelErr struct {
	msg       string
	authError bool
}

func (e *platformModelErr) Error() string { return e.msg }

// resolvePlatformChatCaller 识别带平台前缀的模型并返回其 chat 调用器
// （已包缓冲重试语义）。未命中（走 zen/cline 既有路径）返回 ok=false。
func resolvePlatformChatCaller(model string) (platformChatCall, bool) {
	caller, ok := resolvePlatformChatCallerRaw(model)
	if !ok {
		return nil, false
	}
	return bufferedStreamCaller(model, caller), true
}

// resolvePlatformChatCallerRaw 未包缓冲的平台调用器（trae 聚合产物可能缺
// [DONE]，由外层 bufferedStreamCaller 统一判完成并重试）。
func resolvePlatformChatCallerRaw(model string) (platformChatCall, bool) {
	// 前缀平台调用器按登记表遍历（R1）：新增平台在 dispatch_table.go 加一行，
	// 漏加会被 TestDispatchTableCoversRegisteredPlatforms 抓住。
	for _, pc := range prefixedChatCallers {
		if caller, ok := pc.make(model); ok {
			return caller, true
		}
	}
	return nil, false
}

// freepiCaller FreePI 跨端点调用器：目录成员判定 + 有凭据闸。
func freepiCaller(model string) (platformChatCall, bool) {
	bare, ok := freepi.StripPrefix(model)
	if !ok {
		return nil, false
	}
	if _, known := freepi.ResolveModel(bare); !known {
		return rejectCaller(fmt.Sprintf("model %q is not in the FreePI catalog — refresh the catalog on the FreePI page", bare), false), true
	}
	if len(freepi.Get().Keys) == 0 {
		return rejectCaller("No keys configured for FreePI. Add keys on the FreePI page.", true), true
	}
	return func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error) {
		return freepiChatCall(ctx, params, bare, stream)
	}, true
}

// otherCaller Other 子平台跨端点调用器：模型勾选 + 有凭据闸。
func otherCaller(model string) (platformChatCall, bool) {
	p, bare, ok := other.ResolvePrefix(model)
	if !ok || p == nil {
		return nil, false
	}
	m, resolved := other.ResolveSelected(p, bare)
	if !resolved {
		return rejectCaller(fmt.Sprintf("model %q is not enabled on platform %q — tick it in the model selector on the Other page", bare, p.Name), false), true
	}
	if len(p.Keys) == 0 {
		return rejectCaller(fmt.Sprintf("No keys configured for platform %q. Add keys on the Other page.", p.Name), true), true
	}
	return func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error) {
		resp, _, err := other.Chat(ctx, p, params, m.ID, stream, globalStrategy(), otherBoundRoutable(p), otherExitFn(p))
		if err != nil {
			return nil, nil, err
		}
		usedKey := takeUsedKey(resp)
		return resp, func(u map[string]any) { other.RecordKeyTokens(p, usedKey, usageTokens(u, params)) }, nil
	}, true
}

// rejectCaller 固定失败的调用器（模型未命中/凭据未配置）。
func rejectCaller(msg string, authError bool) platformChatCall {
	return func(context.Context, map[string]any, bool) (*http.Response, func(map[string]any), error) {
		return nil, nil, &platformModelErr{msg: msg, authError: authError}
	}
}

// bufferedStreamCaller 流式调用加"缓冲+中断重试"（与 handleStreamBufferedGeneric
// 同口径）：完整缓冲上游 chat SSE，未见 finish/[DONE] 整次重试（平台内部
// 自选新账号/key，出口绑定语义不变）。非流式直通。ctx 取消不重试。
// 记账口径：只有最终成功这次以末帧 usage 调一次记账回调并置空外传——
// 重试的中间尝试不重复记账，回放路径（chatStreamToResponses 等）拿到的
// 回调为 nil，也不会逐帧重复记账。
func bufferedStreamCaller(model string, caller platformChatCall) platformChatCall {
	return func(ctx context.Context, params map[string]any, stream bool) (*http.Response, func(map[string]any), error) {
		if !stream || !StreamBuffered() {
			// 真流式模式（STREAM_ATTEMPT 为空）：直通上游响应，交给下游
			// chatStreamToResponses / handleAnthropicStreamWithUsage 逐帧转换。
			// 注意：该模式不做 freepi 推广尾注剥离（剥离点都在缓冲后）；默认
			// 部署开缓冲，/v1/chat 的 freepi 流式更是强制缓冲，故仅显式关掉
			// STREAM_ATTEMPT 时跨端点会漏。
			return caller(ctx, params, stream)
		}
		var lastBrk error
		for n := 1; n <= StreamMaxAttempts(); n++ {
			resp, usageFn, err, cancel := hedgedAttempt(ctx, platFromModel(model), func(actx context.Context) (*http.Response, func(map[string]any), error) {
				return caller(actx, params, true)
			})
			if err != nil {
				cancel()
				return nil, nil, err
			}
			lines, usage, complete, brk := bufferUpstreamSSE(resp.Body)
			resp.Body.Close()
			cancel()
			if complete {
				// usage 为 nil 也要调：usageTokens 退回入站估算兜底，与 chat
				// 缓冲路径（proxy.go）同口径，不把缺 usage 帧记成 0（2026-12-07
				// 审计 #2：跨端点缓冲分支是 S5 修复漏网的第 6 处）。
				if usageFn != nil {
					usageFn(usage)
				}
				return sseLinesResponse(lines), nil, nil
			}
			if ctx.Err() != nil {
				return nil, nil, ctx.Err()
			}
			lastBrk = brk
		}
		if lastBrk != nil {
			return nil, nil, fmt.Errorf("upstream stream interrupted: %v", lastBrk)
		}
		return nil, nil, errors.New("upstream stream interrupted")
	}
}

// sseBytesResponse 把一段 OpenAI SSE 字节包成伪响应。
func sseBytesResponse(data []byte) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(bytes.NewReader(data)),
	}
}

// sseLinesResponse 把缓冲的 SSE 行包成伪响应（保真回放）。
func sseLinesResponse(lines []string) *http.Response {
	var sb strings.Builder
	for _, ln := range lines {
		sb.WriteString(ln)
		if !strings.HasSuffix(ln, "\n") {
			sb.WriteString("\n")
		}
	}
	return sseBytesResponse([]byte(sb.String()))
}

// writePlatformCallError 平台调用错误的统一出口。
func writePlatformCallError(w http.ResponseWriter, err error) {
	var pme *platformModelErr
	if errors.As(err, &pme) {
		status := http.StatusBadRequest
		if pme.authError {
			status = http.StatusUnauthorized
		}
		writeAPIError(w, status, pme.msg, "invalid_request_error")
		return
	}
	log.Printf("  cross-endpoint chat error: %v", err)
	writeUpstreamAPIError(w, "", err, upstreamErrorStatus(err, http.StatusBadGateway))
}

// guardBufferedChatSSE 在向客户端写出 200 之前检查已缓冲的 OpenAI chat SSE。
// /v1/messages 与 /v1/responses 的流式出口此前没有这道闸——上游返回的坏
// tool_call（缺 command / file_path 等 required 字段）以 200 放行后，
// Claude Code 本地校验抛 InputValidationError，agent 任务静默终止。
// 上游响应已由 bufferedStreamCaller 完整缓冲，读走检查后还原 body 即可，
// 不改变后续实时转发语义。命中写 502 并返回 true。
func guardBufferedChatSSE(ctx context.Context, w http.ResponseWriter, resp *http.Response, params map[string]any) bool {
	if resp == nil || resp.Body == nil {
		return false
	}
	body, err := readBodyBounded(resp.Body, sseBufferLimit)
	resp.Body.Close()
	if err != nil {
		// 读失败/超限不得空体放行（2026-12-12 审计 P1-2）：此前把 body
		//（超限时为 nil）塞回去 return false，下游读到空流伪成功。改为
		// 写 502 终止本次响应，与其余缓冲读失败口径一致。
		log.Printf("  cross-endpoint guard read failed: %v", err)
		writeAPIError(w, http.StatusBadGateway, "upstream response too large or unreadable", "upstream_error")
		return true
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	lines := strings.SplitAfter(string(body), "\n")
	bad := guardBadToolCalls(lines, params, nil) // 前缀平台 params 已就地改名
	if bad == "" {
		// freepi 账号共享/轮转拒绝是 200 SSE 正文，结构性检测抓不到；
		// 复用已缓冲的 lines 按文案判一次。同一调用还会就地剥掉推广尾注，
		// 故下面无条件按 lines 重建 body（未改动时 SplitAfter+Join 等价原文）。
		bad = guardFreepiRejectionSSE(ctx, lines, params)
	}
	resp.Body = io.NopCloser(strings.NewReader(strings.Join(lines, "")))
	if bad == "" {
		return false
	}
	log.Printf("  cross-endpoint rejected, returning 502: %s", bad)
	writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
	return true
}

// ============ /v1/responses ============

// handleResponsesViaChat 前缀平台模型的 /v1/responses 入口：上游恒流式拿
// chat SSE（调用器已含缓冲重试），流式客户端经 chatStreamToResponses 重放，
// 非流式聚合后 chatToResponses 输出（与 zen 路径同一套转换件）。
// 记账：流式的已在 bufferedStreamCaller 以末帧完成（回调不外传）；非流式从
// 聚合 chat JSON 提 usage 记账。
func handleResponsesViaChat(w http.ResponseWriter, r *http.Request, chat map[string]any, model string, isStream bool, caller platformChatCall) {
	resp, usageFn, err := caller(r.Context(), chat, true)
	if err != nil {
		writePlatformCallError(w, err)
		return
	}
	defer resp.Body.Close()
	if isStream {
		// freepi 模型强制过守卫（2026-12-11 审计）：拒绝句/推广尾注只有缓冲
		// 后才能检出，真流式直通会漏；其余平台仍按全局缓冲开关。
		if StreamBuffered() || freepiModelParams(chat) {
			if guardBufferedChatSSE(r.Context(), w, resp, chat) {
				return
			}
		}
		beginSSE(w)
		// usageFn 在缓冲模式为 nil（bufferedStreamCaller 已记账）。真流式模式
		// 下按末帧 usage 记一次：逐帧调用会重复计入，这里只收集、返回后记一次。
		var lastUsage map[string]any
		chatStreamToResponses(w, resp, func(u map[string]any) { lastUsage = u })
		recordChatUsage(usageFn, map[string]any{"usage": lastUsage})
		return
	}
	raw, cerr := collectStreamResponse(resp)
	if cerr != nil {
		writeAPIError(w, http.StatusBadGateway, cerr.Error(), "api_error")
		return
	}
	if bad := guardBadToolCallsChat(raw, chat, nil); bad != "" {
		writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
		return
	}
	if bad := guardFreepiRejectionChat(r.Context(), raw, chat); bad != "" {
		writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
		return
	}
	raw["model"] = model
	// 文本工具调用还原（2026-12-06 审计 S1）：前缀平台 chat 已就地改名，
	// 名单即出站形态；先于 responses 转换。
	repairAggregatedTextToolCalls(raw, chat, nil, model)
	recordChatUsage(usageFn, raw)
	writeJSON(w, http.StatusOK, chatToResponses(normalizeOpenAIResponse(raw)))
}

// ============ /v1/messages ============

// handleAnthropicViaChat 前缀平台模型的 /v1/messages 入口：openAIReq 已由
// anthropicToOpenAI 归一；流式经 handleAnthropicStreamWithUsage 转发，非流式
// 聚合后 openAIToAnthropic 输出。记账口径与 handleResponsesViaChat 相同。
func handleAnthropicViaChat(w http.ResponseWriter, r *http.Request, req anthropicReq, openAIReq map[string]any, toolSchemas map[string]map[string]bool, caller platformChatCall) {
	if req.Stream {
		resp, usageFn, err := caller(r.Context(), openAIReq, true)
		if err != nil {
			writePlatformCallError(w, err)
			return
		}
		defer resp.Body.Close()
		if StreamBuffered() || freepiModelParams(openAIReq) {
			if guardBufferedChatSSE(r.Context(), w, resp, openAIReq) {
				return
			}
		}
		// usageFn 在缓冲模式为 nil（bufferedStreamCaller 已记账）；真流式模式
		// 只收集末帧 usage、返回后记一次，避免逐帧重复计入。
		var lastUsage map[string]any
		handleAnthropicStreamWithUsage(w, resp, req.Model, toolSchemas, stopSequencesFrom(openAIReq), func(u map[string]any) { lastUsage = u })
		recordChatUsage(usageFn, map[string]any{"usage": lastUsage})
		return
	}
	resp, usageFn, err := caller(r.Context(), openAIReq, false)
	if err != nil {
		writePlatformCallError(w, err)
		return
	}
	defer resp.Body.Close()
	var chat map[string]any
	if err := decodeUpstreamJSON(resp.Body, sseBufferLimit, &chat); err != nil {
		writeAPIError(w, http.StatusBadGateway, "upstream returned invalid JSON: "+err.Error(), "parse_error")
		return
	}
	if msg := upstreamJSONError(chat); msg != "" {
		writeAPIError(w, http.StatusBadGateway, "upstream error: "+msg, "upstream_error")
		return
	}
	if bad := guardBadToolCallsChat(chat, openAIReq, nil); bad != "" {
		writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
		return
	}
	if bad := guardFreepiRejectionChat(r.Context(), chat, openAIReq); bad != "" {
		writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
		return
	}
	recordChatUsage(usageFn, chat)
	finishAnthropicNonStreamFromChat(w, chat, req.Model, openAIReq)
}

// recordChatUsage 非流式路径记账：usageFn 由平台调用器给出，usage 从聚合的
// chat JSON 提取；usageFn/nil chat 缺失即跳过（trae 内部已记账）。usage 缺帧
// 时以空 usage 调 usageFn——kit.UsageTokens 对 0 值回落入站估算兜底
// （2026-12-06 审计 S5：此前 5 处经本包装的路径缺帧即完全跳过估算，今日
// token 统计偏低）。
func recordChatUsage(usageFn func(map[string]any), chat map[string]any) {
	if usageFn == nil || chat == nil {
		return
	}
	u, ok := chat["usage"].(map[string]any)
	if !ok {
		u = map[string]any{}
	}
	usageFn(u)
}

// finishAnthropicNonStreamFromChat 聚合 chat JSON → Anthropic 响应（与
// finishZenAnthropicNonStream 同一套转换，模型 ID 由调用方给定）。
func finishAnthropicNonStreamFromChat(w http.ResponseWriter, chat map[string]any, model string, openAIReq map[string]any) {
	// 文本工具调用还原（2026-12-06 审计 S1）：前缀平台在入口就地改名，
	// openAIReq 名单即出站形态，ren 传 nil。
	repairAggregatedTextToolCalls(chat, openAIReq, nil, model)
	chat["model"] = model
	chat = normalizeOpenAIResponse(chat)
	truncateAtStopSequences(chat, stopSequencesFrom(openAIReq))
	anthropicResp := openAIToAnthropic(chat)
	if tc, ok := getNested(chat, "choices", 0, "message", "tool_calls").([]any); ok && len(tc) > 0 {
		anthropicResp["stop_reason"] = "tool_use"
	}
	writeJSON(w, http.StatusOK, anthropicResp)
}

// platFromModel 从带前缀模型名取平台标识（对冲粘性判定用）。
func platFromModel(model string) string {
	if i := strings.Index(model, ":"); i > 0 {
		return model[:i]
	}
	return model
}
