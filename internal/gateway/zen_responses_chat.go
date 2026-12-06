package gateway

// zen_responses_chat.go —— zen 原生 responses SSE 的两条真流式出口
//（2026-12-06 审计 S3）：
//
//   - streamChatFromResponses：/v1/chat 打原生 responses 模型（muse-spark 等）
//     的增量转换，此前一律 responsesSSEToChat 聚合后 emitChatAsSSE 整段重放，
//     首字节 = 完整生成时间。事件映射与 zen_responses_anthropic.go 同参考
//     （opencode2api protocol bridge），输出为 chat.completion.chunk 序列。
//   - relayResponsesNativeSSE：/v1/responses 打原生 responses 模型的近直通，
//     逐帧透传上游事件序列，仅改写 response.model 与记账；工具假名由外层
//     toolrename 还原出口字节级完成。
//
// 两者都只在真流式模式（STREAM_ATTEMPT 为空）使用：不聚合、不前置守卫，
// 与 /v1/messages 原生真流式（2026-12-05 用户定 A 方案）同语义。缓冲模式仍走
// 聚合 + guardBadToolCallsChat，保留写 200 前拦截坏工具调用的能力。

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"afree-proxy/internal/kit"
)

// zenNativeUsageToChat 原生 responses usage → chat usage 键名（记账口径与
// zen_responses_anthropic.go 一致，明细对象原样透传）。
func zenNativeUsageToChat(u map[string]any) map[string]any {
	in, out := 0.0, 0.0
	if v, ok := u["input_tokens"].(float64); ok {
		in = v
	}
	if v, ok := u["output_tokens"].(float64); ok {
		out = v
	}
	m := map[string]any{"prompt_tokens": in, "completion_tokens": out}
	if d, ok := u["input_tokens_details"].(map[string]any); ok {
		m["prompt_tokens_details"] = d
	}
	if d, ok := u["output_tokens_details"].(map[string]any); ok {
		m["completion_tokens_details"] = d
	}
	return m
}

// zenChatStreamer 把 Responses 事件即时映射为 chat.completion.chunk SSE。
type zenChatStreamer struct {
	w       http.ResponseWriter
	id      string
	created int64
	model   string
	usedKey string
	params  map[string]any

	tools      map[string]*zenLiveTool
	toolOrder  []string
	nextTool   int
	sawAnyTool bool
	completed  bool
}

func newZenChatStreamer(w http.ResponseWriter, modelName string, params map[string]any, usedKey string) *zenChatStreamer {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	if flusher != nil {
		defer flusher.Flush() // 200 头先落盘，首字节不依赖上游首事件
	}
	return &zenChatStreamer{
		w:       w,
		id:      fmt.Sprintf("chatcmpl-%x", time.Now().UnixNano()),
		created: time.Now().Unix(),
		model:   modelName,
		usedKey: usedKey,
		params:  params,
		tools:   map[string]*zenLiveTool{},
	}
}

func (s *zenChatStreamer) emitRaw(obj map[string]any) {
	d, _ := json.Marshal(obj)
	_, _ = s.w.Write([]byte("data: "))
	_, _ = s.w.Write(d)
	_, _ = s.w.Write([]byte("\n\n"))
	if f, ok := s.w.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *zenChatStreamer) emit(delta map[string]any, finish any) {
	s.emitRaw(map[string]any{
		"id":      s.id,
		"object":  "chat.completion.chunk",
		"created": s.created,
		"model":   s.model,
		"choices": []any{map[string]any{
			"index":         0,
			"delta":         delta,
			"finish_reason": finish,
		}},
	})
}

func (s *zenChatStreamer) keyOf(v map[string]any) string {
	if idx, ok := v["output_index"].(float64); ok {
		return fmt.Sprintf("%d", int(idx))
	}
	if id, ok := v["item_id"].(string); ok && id != "" {
		return id
	}
	return ""
}

func (s *zenChatStreamer) ensureTool(key, id, name string) *zenLiveTool {
	t, ok := s.tools[key]
	if !ok {
		t = &zenLiveTool{idx: s.nextTool}
		s.nextTool++
		s.tools[key] = t
		s.toolOrder = append(s.toolOrder, key)
	}
	if id != "" {
		t.id = id
	}
	if name != "" {
		t.name = name
	}
	return t
}

// startTool 发出该工具的首个 delta（id + 名字 + 空参数），随后补发缓存的参数。
func (s *zenChatStreamer) startTool(t *zenLiveTool) {
	if t.started || t.name == "" {
		return
	}
	t.started = true
	s.sawAnyTool = true
	id := t.id
	if id == "" {
		id = fmt.Sprintf("call_%x_%d", time.Now().UnixMilli(), t.idx)
	}
	s.emit(map[string]any{"tool_calls": []any{map[string]any{
		"index": t.idx,
		"id":    id,
		"type":  "function",
		"function": map[string]any{
			"name":      t.name,
			"arguments": "",
		},
	}}}, nil)
	if t.args.Len() > 0 {
		cached := t.args.String()
		t.args.Reset()
		s.emitToolDelta(t, cached)
	}
}

func (s *zenChatStreamer) emitToolDelta(t *zenLiveTool, delta string) {
	if delta == "" || t.closed {
		return
	}
	if !t.started {
		if t.name == "" {
			// 名字未到：先缓存参数，等 output_item.done 补全
			t.args.WriteString(delta)
			return
		}
		s.startTool(t)
	}
	t.sawDelta = true
	s.emit(map[string]any{"tool_calls": []any{map[string]any{
		"index":    t.idx,
		"function": map[string]any{"arguments": delta},
	}}}, nil)
}

func (s *zenChatStreamer) emitDone() {
	_, _ = s.w.Write([]byte("data: [DONE]\n\n"))
	if f, ok := s.w.(http.Flusher); ok {
		f.Flush()
	}
}

// handle 处理一帧 Responses 事件；返回 true 表示已收尾（成功或 error）。
func (s *zenChatStreamer) handle(ev map[string]any) bool {
	typeName, _ := ev["type"].(string)
	switch typeName {
	case "response.reasoning_summary_text.delta":
		if d, _ := ev["delta"].(string); d != "" {
			s.emit(map[string]any{"reasoning_content": d}, nil)
		}
	case "response.output_text.delta":
		if d, _ := ev["delta"].(string); d != "" {
			s.emit(map[string]any{"content": d}, nil)
		}
	case "response.output_item.added":
		item, _ := ev["item"].(map[string]any)
		if item != nil && item["type"] == "function_call" {
			id, _ := item["call_id"].(string)
			if id == "" {
				id, _ = item["id"].(string)
			}
			name, _ := item["name"].(string)
			t := s.ensureTool(s.keyOf(ev), id, name)
			if t.name != "" {
				s.startTool(t)
			}
		}
	case "response.function_call_arguments.delta":
		t := s.ensureTool(s.keyOf(ev), "", "")
		d, _ := ev["delta"].(string)
		s.emitToolDelta(t, d)
	case "response.function_call_arguments.done":
		t := s.ensureTool(s.keyOf(ev), "", "")
		if !t.sawDelta {
			if a, _ := ev["arguments"].(string); a != "" {
				s.emitToolDelta(t, a)
			}
		}
		t.closed = true
	case "response.output_item.done":
		item, _ := ev["item"].(map[string]any)
		if item == nil {
			return false
		}
		if it, _ := item["type"].(string); it == "function_call" {
			id, _ := item["call_id"].(string)
			if id == "" {
				id, _ = item["id"].(string)
			}
			name, _ := item["name"].(string)
			t := s.ensureTool(s.keyOf(ev), id, name)
			if !t.sawDelta {
				if t.args.Len() > 0 {
					cached := t.args.String()
					t.args.Reset()
					s.emitToolDelta(t, cached)
				} else if a, _ := item["arguments"].(string); a != "" {
					s.emitToolDelta(t, a)
				}
			}
			t.closed = true
		}
	case "response.completed", "response.incomplete", "response.done":
		s.completed = true
		resp, _ := ev["response"].(map[string]any)
		if resp == nil {
			resp = map[string]any{}
		}
		finish := "stop"
		status, _ := resp["status"].(string)
		if typeName == "response.incomplete" || status == "incomplete" {
			finish = "length"
		}
		if s.sawAnyTool {
			finish = "tool_calls"
		} else if out, ok := resp["output"].([]any); ok {
			for _, raw := range out {
				if item, ok := raw.(map[string]any); ok && item["type"] == "function_call" {
					finish = "tool_calls"
					break
				}
			}
		}
		usage := map[string]any{}
		if u, ok := resp["usage"].(map[string]any); ok {
			usage = zenNativeUsageToChat(u)
		}
		// usage 与 finish_reason 同帧交付（与 emitChatAsSSE 聚合重放同形态）。
		s.emitRaw(map[string]any{
			"id":      s.id,
			"object":  "chat.completion.chunk",
			"created": s.created,
			"model":   s.model,
			"choices": []any{map[string]any{
				"index":         0,
				"delta":         map[string]any{},
				"finish_reason": finish,
			}},
			"usage": usage,
		})
		s.emitDone()
		if s.usedKey != "" {
			recordZenKeyTokens(s.usedKey, usageTokens(usage, s.params))
		}
		return true
	case "response.failed", "error":
		s.emitRaw(map[string]any{
			"error": map[string]any{"message": kit.Truncate(responsesErrorText(ev), 300), "type": "api_error"},
		})
		s.emitDone()
		s.completed = true
		return true
	}
	return false
}

func (s *zenChatStreamer) finish(streamErr error) {
	if s.completed {
		return
	}
	if streamErr != nil {
		s.emitRaw(map[string]any{
			"error": map[string]any{
				"message": kit.Truncate("upstream stream interrupted: "+streamErr.Error(), 300),
				"type":    "api_error",
			},
		})
	} else {
		s.emitRaw(map[string]any{
			"error": map[string]any{"message": "upstream stream ended before completion", "type": "api_error"},
		})
	}
	s.emitDone()
}

// streamChatFromResponses 把 zen 原生 Responses SSE 增量转换为 chat SSE。
// 返回时 body 已读完，调用方负责 Close。
func streamChatFromResponses(w http.ResponseWriter, body io.Reader, modelName string, params map[string]any, usedKey string) {
	s := newZenChatStreamer(w, modelName, params, usedKey)
	s.emit(map[string]any{"role": "assistant"}, nil)

	var streamErr error
	reader := bufio.NewReader(body)
	for {
		line, rerr := reader.ReadString('\n')
		if rerr != nil && rerr != io.EOF {
			streamErr = rerr
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "data:") {
			payload := strings.TrimSpace(trimmed[5:])
			if payload != "" {
				var ev map[string]any
				if json.Unmarshal([]byte(payload), &ev) == nil {
					if s.handle(ev) {
						return
					}
				}
			}
		}
		if rerr != nil {
			break
		}
	}
	s.finish(streamErr)
}

// relayResponsesNativeSSE /v1/responses 打原生 responses 模型的真流式近直通
// （2026-12-06 审计 S3）：逐帧透传上游事件序列（客户端拿到的就是原生 Responses
// 协议），仅把 response.model 改写为网关模型名，并在 response.completed/incomplete
// 记账；工具假名由外层 toolrename.NewRestoreWriter 字节级还原。
func relayResponsesNativeSSE(w http.ResponseWriter, resp *http.Response, modelName string, params map[string]any, usedKey string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	flush := func() {
		if flusher != nil {
			flusher.Flush()
		}
	}

	reader := bufio.NewReader(resp.Body)
	for {
		line, rerr := reader.ReadString('\n')
		if rerr != nil && rerr != io.EOF {
			log.Printf("  responses native relay: %v", rerr)
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "data:") {
			payload := strings.TrimSpace(trimmed[5:])
			if payload != "" {
				var ev map[string]any
				if json.Unmarshal([]byte(payload), &ev) == nil && ev != nil {
					if robj, ok := ev["response"].(map[string]any); ok {
						robj["model"] = modelName
						switch typeName, _ := ev["type"].(string); typeName {
						case "response.completed", "response.incomplete", "response.done":
							if u, ok := robj["usage"].(map[string]any); ok {
								recordZenKeyTokens(usedKey, usageTokens(zenNativeUsageToChat(u), params))
							}
						}
					}
					if nd, err := json.Marshal(ev); err == nil {
						_, _ = w.Write([]byte("data: "))
						_, _ = w.Write(nd)
						_, _ = w.Write([]byte("\n\n"))
						flush()
					}
				}
			}
		} else if line != "" {
			// event:/注释/空行原样透传，保留上游事件框架
			_, _ = w.Write([]byte(line))
		}
		if rerr != nil {
			break
		}
	}
	flush()
}
