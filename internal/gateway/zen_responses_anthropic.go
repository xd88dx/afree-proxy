package gateway

// zen_responses_anthropic.go —— zen 原生 responses SSE → Anthropic SSE 增量转换
//（2026-12-05 用户定 A 方案）。
//
// 背景：zen 的 responses-native 模型（muse-spark 等）只接受 /responses +
// stream=true；此前 /v1/messages 一律先 responsesSSEToChat 聚合再按 Anthropic
// 事件重发（上游 cline-proxy 的原设计），首字节 = 完整生成时间。
//
// 本文件只在"真流式模式"（STREAM_ATTEMPT 为空）使用：逐帧解析 Responses
// 事件并即时发 Anthropic 事件，不聚合、不前置守卫。缓冲模式仍走原聚合路径
//（responsesSSEToChat + guardBadToolCallsChat + emitAnthropicSSEFromChat），
// 保留写 200 前拦截坏工具调用的能力。
//
// 事件映射参考 opencode2api 的 protocol bridge（stream_parser.go / stream_emitter.go）：
//   response.created                       → message_start（本函数在 200 时先发）
//   response.reasoning_summary_text.delta  → thinking 块 thinking_delta
//   response.output_text.delta             → text 块 text_delta
//   response.output_item.added(function)   → tool_use 块开始
//   response.function_call_arguments.delta → input_json_delta
//   arguments.done / output_item.done      → 兜底补全参数并关块
//   response.completed/incomplete          → message_delta + message_stop
//   response.failed / error                → Anthropic error 事件

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"afree-proxy/internal/kit"
)

// zenLiveTool 一个进行中的 function_call 块。
type zenLiveTool struct {
	idx      int
	id       string
	name     string
	started  bool
	closed   bool
	sawDelta bool
	args     strings.Builder
}

// zenResponsesStreamer 把 Responses 事件即时映射为 Anthropic SSE。
type zenResponsesStreamer struct {
	emit       func(event string, data any)
	modelName  string
	usedKey    string
	openAIReq  map[string]any
	stopReason string

	textIndex     int
	thinkingIndex int
	currentBlock  string // "" | "text" | "thinking"
	emitIndex     int

	tools      map[string]*zenLiveTool
	toolOrder  []string
	sawAnyTool bool
	completed  bool
}

func newZenResponsesStreamer(w http.ResponseWriter, modelName string, openAIReq map[string]any, usedKey string) *zenResponsesStreamer {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)

	s := &zenResponsesStreamer{
		modelName:     modelName,
		usedKey:       usedKey,
		openAIReq:     openAIReq,
		stopReason:    "end_turn",
		textIndex:     -1,
		thinkingIndex: -1,
		tools:         map[string]*zenLiveTool{},
	}
	s.emit = func(event string, data any) {
		d, _ := json.Marshal(data)
		_, _ = w.Write([]byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, string(d))))
		if flusher != nil {
			flusher.Flush()
		}
	}
	return s
}

func (s *zenResponsesStreamer) nextIndex() int {
	i := s.emitIndex
	s.emitIndex++
	return i
}

func (s *zenResponsesStreamer) closeCurrentBlock() {
	if s.currentBlock == "" {
		return
	}
	idx := s.textIndex
	if s.currentBlock == "thinking" {
		idx = s.thinkingIndex
	}
	s.emit("content_block_stop", map[string]any{"type": "content_block_stop", "index": idx})
	s.currentBlock = ""
}

func (s *zenResponsesStreamer) openBlock(kind string) {
	if s.currentBlock == kind {
		return
	}
	s.closeCurrentBlock()
	switch kind {
	case "thinking":
		s.thinkingIndex = s.nextIndex()
		s.currentBlock = "thinking"
		s.emit("content_block_start", map[string]any{
			"type":  "content_block_start",
			"index": s.thinkingIndex,
			"content_block": map[string]any{
				"type":      "thinking",
				"thinking":  "",
				"signature": "",
			},
		})
	case "text":
		s.textIndex = s.nextIndex()
		s.currentBlock = "text"
		s.emit("content_block_start", map[string]any{
			"type":          "content_block_start",
			"index":         s.textIndex,
			"content_block": map[string]any{"type": "text", "text": ""},
		})
	}
}

func (s *zenResponsesStreamer) keyOf(v map[string]any) string {
	if idx, ok := v["output_index"].(float64); ok {
		return fmt.Sprintf("%d", int(idx))
	}
	if id, ok := v["item_id"].(string); ok && id != "" {
		return id
	}
	return ""
}

func (s *zenResponsesStreamer) ensureTool(key, id, name string) *zenLiveTool {
	t, ok := s.tools[key]
	if !ok {
		t = &zenLiveTool{idx: -1}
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

func (s *zenResponsesStreamer) startTool(t *zenLiveTool) {
	if t.started || t.name == "" {
		return
	}
	s.closeCurrentBlock()
	t.idx = s.nextIndex()
	t.started = true
	s.sawAnyTool = true
	id := t.id
	if id == "" {
		id = fmt.Sprintf("toolu_%x_%d", time.Now().UnixMilli(), t.idx)
	}
	s.emit("content_block_start", map[string]any{
		"type":  "content_block_start",
		"index": t.idx,
		"content_block": map[string]any{
			"type":  "tool_use",
			"id":    id,
			"name":  t.name,
			"input": map[string]any{},
		},
	})
	// 名字晚到场景：先把之前缓存的参数补发出去，避免丢参数
	if t.args.Len() > 0 {
		t.sawDelta = true
		s.emit("content_block_delta", map[string]any{
			"type":  "content_block_delta",
			"index": t.idx,
			"delta": map[string]any{"type": "input_json_delta", "partial_json": t.args.String()},
		})
		t.args.Reset()
	}
}

func (s *zenResponsesStreamer) emitToolDelta(t *zenLiveTool, delta string) {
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
	s.emit("content_block_delta", map[string]any{
		"type":  "content_block_delta",
		"index": t.idx,
		"delta": map[string]any{"type": "input_json_delta", "partial_json": delta},
	})
}

func (s *zenResponsesStreamer) closeTool(t *zenLiveTool) {
	if t.started && !t.closed {
		s.emit("content_block_stop", map[string]any{"type": "content_block_stop", "index": t.idx})
		t.closed = true
	}
}

// emitStart 在 200 后立刻发 message_start，让客户端首字节不依赖上游首个事件。
func (s *zenResponsesStreamer) emitStart() {
	msgID := "msg_" + fmt.Sprintf("%x", time.Now().UnixMilli())
	s.emit("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id":      msgID,
			"type":    "message",
			"role":    "assistant",
			"content": []any{},
			"model":   s.modelName,
			"usage":   map[string]any{"input_tokens": 0, "output_tokens": 0},
		},
	})
}

// finish 关块并收尾；terminal 为 true 表示已发 message_stop / error。
func (s *zenResponsesStreamer) finish(streamErr error) {
	s.closeCurrentBlock()
	keys := append([]string(nil), s.toolOrder...)
	sort.Strings(keys)
	for _, k := range keys {
		s.closeTool(s.tools[k])
	}
	if streamErr != nil {
		s.emit("error", map[string]any{
			"type":  "error",
			"error": map[string]any{"type": "api_error", "message": kit.Truncate("upstream stream interrupted: "+streamErr.Error(), 300)},
		})
		return
	}
	if !s.completed {
		s.emit("error", map[string]any{
			"type":  "error",
			"error": map[string]any{"type": "api_error", "message": "upstream stream ended before completion"},
		})
	}
}

// handle 处理一帧 Responses 事件；返回 true 表示已收尾（成功或 error）。
func (s *zenResponsesStreamer) handle(ev map[string]any) bool {
	typeName, _ := ev["type"].(string)
	switch typeName {
	case "response.reasoning_summary_text.delta":
		if d, _ := ev["delta"].(string); d != "" {
			s.openBlock("thinking")
			s.emit("content_block_delta", map[string]any{
				"type":  "content_block_delta",
				"index": s.thinkingIndex,
				"delta": map[string]any{"type": "thinking_delta", "thinking": d},
			})
		}
	case "response.output_text.delta":
		if d, _ := ev["delta"].(string); d != "" {
			s.openBlock("text")
			s.emit("content_block_delta", map[string]any{
				"type":  "content_block_delta",
				"index": s.textIndex,
				"delta": map[string]any{"type": "text_delta", "text": d},
			})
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
		s.closeTool(t)
	case "response.output_item.done":
		item, _ := ev["item"].(map[string]any)
		if item == nil {
			return false
		}
		switch it, _ := item["type"].(string); it {
		case "function_call":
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
			s.closeTool(t)
		case "reasoning":
			// 无 summary delta 的上游：把 done 帧里的纯文本补成一个 thinking 块
			if s.currentBlock != "thinking" && s.thinkingIndex < 0 {
				if txt := reasoningItemText(item); txt != "" {
					s.openBlock("thinking")
					s.emit("content_block_delta", map[string]any{
						"type":  "content_block_delta",
						"index": s.thinkingIndex,
						"delta": map[string]any{"type": "thinking_delta", "thinking": txt},
					})
					s.closeCurrentBlock()
				}
			}
		}
	case "response.completed", "response.incomplete", "response.done":
		s.completed = true
		resp, _ := ev["response"].(map[string]any)
		if resp == nil {
			resp = map[string]any{}
		}
		status, _ := resp["status"].(string)
		if typeName == "response.incomplete" || status == "incomplete" {
			reason, _ := resp["incomplete_details"].(map[string]any)
			if reason != nil {
				if r, _ := reason["reason"].(string); r == "max_output_tokens" {
					s.stopReason = "max_tokens"
				}
			}
		}
		// 有工具调用（本轮出现过 function_call）时以 tool_use 收尾
		if s.sawAnyTool {
			if s.stopReason == "end_turn" {
				s.stopReason = "tool_use"
			}
		} else if out, ok := resp["output"].([]any); ok {
			for _, raw := range out {
				if item, ok := raw.(map[string]any); ok && item["type"] == "function_call" {
					s.stopReason = "tool_use"
					break
				}
			}
		}
		s.closeCurrentBlock()
		keys := append([]string(nil), s.toolOrder...)
		sort.Strings(keys)
		for _, k := range keys {
			s.closeTool(s.tools[k])
		}
		usageOut := map[string]any{"input_tokens": 0, "output_tokens": 0}
		var in, out int
		if u, ok := resp["usage"].(map[string]any); ok {
			if v, ok := u["input_tokens"].(float64); ok {
				in = int(v)
			}
			if v, ok := u["output_tokens"].(float64); ok {
				out = int(v)
			}
		}
		usageOut["input_tokens"] = in
		usageOut["output_tokens"] = out
		s.emit("message_delta", map[string]any{
			"type":  "message_delta",
			"delta": map[string]any{"stop_reason": s.stopReason, "stop_sequence": nil},
			"usage": usageOut,
		})
		s.emit("message_stop", map[string]any{"type": "message_stop"})
		recordZenKeyTokens(s.usedKey, usageTokens(map[string]any{
			"prompt_tokens":     float64(in),
			"completion_tokens": float64(out),
		}, s.openAIReq))
		return true
	case "response.failed", "error":
		s.emit("error", map[string]any{
			"type":  "error",
			"error": map[string]any{"type": "api_error", "message": kit.Truncate(responsesErrorText(ev), 300)},
		})
		s.completed = true
		return true
	}
	return false
}

// reasoningItemText 从 reasoning output item 提取可读文本（summary 或 content）。
func reasoningItemText(item map[string]any) string {
	var b strings.Builder
	if parts, ok := item["summary"].([]any); ok {
		for _, raw := range parts {
			if p, ok := raw.(map[string]any); ok {
				if t, _ := p["text"].(string); t != "" {
					b.WriteString(t)
				}
			}
		}
	}
	if b.Len() == 0 {
		if parts, ok := item["content"].([]any); ok {
			for _, raw := range parts {
				if p, ok := raw.(map[string]any); ok {
					if t, _ := p["text"].(string); t != "" {
						b.WriteString(t)
					}
				}
			}
		}
	}
	if b.Len() == 0 {
		if t, _ := item["text"].(string); t != "" {
			b.WriteString(t)
		}
	}
	return b.String()
}

// responsesErrorText 取 Responses error/failed 帧的可读错误文本。
func responsesErrorText(ev map[string]any) string {
	if m, _ := ev["message"].(string); m != "" {
		return m
	}
	if e, ok := ev["error"].(map[string]any); ok {
		if m, _ := e["message"].(string); m != "" {
			return m
		}
	}
	if resp, ok := ev["response"].(map[string]any); ok {
		if e, ok := resp["error"].(map[string]any); ok {
			if m, _ := e["message"].(string); m != "" {
				return m
			}
		}
	}
	if m, _ := ev["code"].(string); m != "" {
		return m
	}
	return "upstream Responses stream failed"
}

// streamAnthropicFromResponses 把 zen 原生 Responses SSE 增量转换为 Anthropic
// SSE。返回时 body 已读完，调用方负责 Close。
func streamAnthropicFromResponses(w http.ResponseWriter, body io.Reader, modelName string, openAIReq map[string]any, usedKey string) {
	s := newZenResponsesStreamer(w, modelName, openAIReq, usedKey)
	s.emitStart()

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
