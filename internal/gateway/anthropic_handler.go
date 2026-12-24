package gateway

// anthropic messages handler 与流式发射（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/cline"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/reqlog"
	"afree-proxy/internal/toolrename"
	"afree-proxy/internal/workbuddy"
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

func handleAnthropicMessages(w http.ResponseWriter, r *http.Request) {
	r = r.WithContext(kit.WithAttemptBudget(r.Context()))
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
