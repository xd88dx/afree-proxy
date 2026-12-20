package gateway

// WorkBuddy 方言域（gateway 批自 app/wb_handlers.go 迁入）：vendored 子系统的
// anthropic/responses 方言适配；面板 handler 留装配根。

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"afree-proxy/internal/kit"
	"afree-proxy/internal/workbuddy"
)

func writeWorkbuddyAnthropicError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"type": "error",
		"error": map[string]any{
			"type":    "api_error",
			"message": message,
		},
	})
}

// wbDialects 承载 anthropic/responses 方言适配方法（依赖网关翻译域符号，
// 留装配根；WorkbuddySubsystem 嵌入保方法形态与调用点最小改动）。
type wbDialects struct{ *workbuddy.WorkbuddySubsystem }

func (h wbDialects) ServeAnthropicMessages(rw http.ResponseWriter, r *http.Request, req anthropicReq, openAIReq map[string]any, toolSchemas map[string]map[string]bool) {
	body, err := json.Marshal(openAIReq)
	if err != nil {
		writeWorkbuddyAnthropicError(rw, http.StatusBadRequest, "encode request: "+err.Error())
		return
	}
	resp, cleanup, err := h.ServeWorkBuddyChatHTTP(r.Context(), r, body)
	if err != nil {
		writeWorkbuddyAnthropicError(rw, http.StatusServiceUnavailable, err.Error())
		return
	}
	defer cleanup()
	if resp.StatusCode >= http.StatusBadRequest {
		writeWorkbuddyAnthropicError(rw, resp.StatusCode, workbuddy.WorkbuddyErrorText(resp.Body))
		return
	}

	if req.Stream {
		if StreamBuffered() {
			// 缓冲模式：vendor 返回的是 chat SSE，先读全、写 200 前过闸。
			buf, readErr := readBodyBounded(resp.Body, sseBufferLimit)
			if readErr != nil {
				writeWorkbuddyAnthropicError(rw, http.StatusBadGateway, readErr.Error())
				return
			}
			lines := strings.SplitAfter(string(buf), "\n")
			if bad := guardBadToolCalls(lines, openAIReq, nil); bad != "" {
				writeWorkbuddyAnthropicError(rw, http.StatusBadGateway, bad)
				return
			}
			if complete, frameErr := bufferedSSEComplete(lines); !complete {
				why := "truncated"
				if frameErr != "" {
					why = frameErr
				}
				writeWorkbuddyAnthropicError(rw, http.StatusBadGateway, "upstream stream "+why)
				return
			}
			handleAnthropicStreamWithUsage(rw, sseBytesResponse(buf), req.Model, toolSchemas, stopSequencesFrom(openAIReq), nil)
			return
		}
		// 真流式：vendor SSE 逐帧直转。
		handleAnthropicStreamWithUsage(rw, resp, req.Model, toolSchemas, stopSequencesFrom(openAIReq), nil)
		return
	}

	var out map[string]any
	if err := decodeUpstreamJSON(resp.Body, sseBufferLimit, &out); err != nil {
		writeWorkbuddyAnthropicError(rw, http.StatusBadGateway, "decode WorkBuddy response: "+err.Error())
		return
	}
	out = normalizeOpenAIResponse(out)
	truncateAtStopSequences(out, stopSequencesFrom(openAIReq))
	// 坏 tool_call 闸（2026-11-27 审计 G3）：wb /v1/messages 非流式补接
	//（openAIReq 已在入口就地改名，传 nil）。
	if bad := guardBadToolCallsChat(out, openAIReq, nil); bad != "" {
		writeWorkbuddyAnthropicError(rw, http.StatusBadGateway, bad)
		return
	}
	// 文本工具调用还原（与 ServeResponses 孪生一致，2026-12-11 审计 G5②）：
	// 先于 anthropic 转换，否则 DSML/XML/textcall 标记会原样透出。
	repairAggregatedTextToolCalls(out, openAIReq, nil, req.Model)
	anthropicResp := openAIToAnthropic(out)
	if tc, ok := getNested(out, "choices", 0, "message", "tool_calls").([]any); ok && len(tc) > 0 {
		anthropicResp["stop_reason"] = "tool_use"
	}
	writeJSON(rw, http.StatusOK, anthropicResp)
}
func (h wbDialects) ServeResponses(rw http.ResponseWriter, r *http.Request, chat map[string]any, isStream bool) {
	body, err := json.Marshal(chat)
	if err != nil {
		writeJSON(rw, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	resp, cleanup, err := h.ServeWorkBuddyChatHTTP(r.Context(), r, body)
	if err != nil {
		writeJSON(rw, http.StatusServiceUnavailable, map[string]any{"error": err.Error()})
		return
	}
	defer cleanup()
	if resp.StatusCode >= http.StatusBadRequest {
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(rw, resp.Body)
		return
	}

	if isStream {
		if StreamBuffered() {
			// 缓冲模式：vendor 返回的是 chat SSE，先读全、写 200 前过闸。
			buf, readErr := readBodyBounded(resp.Body, sseBufferLimit)
			if readErr != nil {
				writeJSON(rw, http.StatusBadGateway, map[string]any{"error": readErr.Error()})
				return
			}
			lines := strings.SplitAfter(string(buf), "\n")
			if bad := guardBadToolCalls(lines, chat, nil); bad != "" {
				writeAPIError(rw, http.StatusBadGateway, bad, "upstream_error")
				return
			}
			if complete, frameErr := bufferedSSEComplete(lines); !complete {
				why := "truncated"
				if frameErr != "" {
					why = frameErr
				}
				writeAPIError(rw, http.StatusBadGateway, "upstream stream "+why, "upstream_error")
				return
			}
			beginSSE(rw)
			chatStreamToResponses(rw, sseBytesResponse(buf), nil)
			return
		}
		// 真流式：vendor SSE 逐帧转换。
		beginSSE(rw)
		chatStreamToResponses(rw, resp, nil)
		return
	}

	var out map[string]any
	if err := decodeUpstreamJSON(resp.Body, sseBufferLimit, &out); err != nil {
		writeJSON(rw, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	if data, ok := out["data"].(map[string]any); ok {
		out = data
	}
	// 坏 tool_call 闸（2026-11-27 审计 G3）：wb /v1/responses 非流式补接
	//（chat 参数已在入口就地改名，传 nil）。
	if bad := guardBadToolCallsChat(out, chat, nil); bad != "" {
		writeAPIError(rw, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
		return
	}
	// 文本工具调用还原（2026-12-06 审计 S1）：先于 responses 转换。
	wbModel, _ := chat["model"].(string)
	repairAggregatedTextToolCalls(out, chat, nil, wbModel)
	writeJSON(rw, http.StatusOK, chatToResponses(normalizeOpenAIResponse(out)))
}
