package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// parseSSEEvents 把 Anthropic SSE 响应体解析成 data JSON 对象列表，断言不依赖
// 字段序列化顺序。
func parseSSEEvents(t *testing.T, body string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(line[5:])
		if payload == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(payload), &obj); err != nil {
			t.Fatalf("无法解析 SSE data: %v\n%s", err, payload)
		}
		out = append(out, obj)
	}
	return out
}

func blockType(ev map[string]any) string {
	cb, _ := ev["content_block"].(map[string]any)
	if cb == nil {
		return ""
	}
	s, _ := cb["type"].(string)
	return s
}

func deltaType(ev map[string]any) string {
	d, _ := ev["delta"].(map[string]any)
	if d == nil {
		return ""
	}
	s, _ := d["type"].(string)
	return s
}

func eventIndex(ev map[string]any) int {
	if v, ok := ev["index"].(float64); ok {
		return int(v)
	}
	return -1
}

// 流式：上游 reasoning_content 先于正文到达时，Anthropic 出口应输出
// thinking 块（index 0）再输出 text 块（index 1），不能丢弃推理内容。
func TestAnthropicStreamEmitsThinkingBeforeText(t *testing.T) {
	sse := strings.Join([]string{
		`data: {"choices":[{"delta":{"reasoning_content":"先想"}}]}`,
		`data: {"choices":[{"delta":{"reasoning_content":"一下"}}]}`,
		`data: {"choices":[{"delta":{"content":"答"}}]}`,
		`data: {"choices":[{"delta":{"content":"案"}}]}`,
		`data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`,
		`data: [DONE]`,
		"",
	}, "\n\n")
	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(sse))}
	rec := httptest.NewRecorder()
	handleAnthropicStreamWithUsage(rec, resp, "test-model", nil, nil, nil)

	events := parseSSEEvents(t, rec.Body.String())
	thinkIdx, textIdx := -1, -1
	var thinkingText, textText strings.Builder
	for _, ev := range events {
		switch {
		case blockType(ev) == "thinking" && thinkIdx < 0:
			thinkIdx = eventIndex(ev)
		case blockType(ev) == "text" && textIdx < 0:
			textIdx = eventIndex(ev)
		case deltaType(ev) == "thinking_delta":
			d, _ := ev["delta"].(map[string]any)
			s, _ := d["thinking"].(string)
			thinkingText.WriteString(s)
		case deltaType(ev) == "text_delta":
			d, _ := ev["delta"].(map[string]any)
			s, _ := d["text"].(string)
			textText.WriteString(s)
		}
	}
	if thinkIdx != 0 {
		t.Fatalf("thinking 块应从 index 0 开始，得到 %d\n%s", thinkIdx, rec.Body.String())
	}
	if textIdx != 1 {
		t.Fatalf("text 块应为 index 1，得到 %d\n%s", textIdx, rec.Body.String())
	}
	if thinkingText.String() != "先想一下" {
		t.Fatalf("thinking 内容丢失/拼接错误: %q", thinkingText.String())
	}
	if textText.String() != "答案" {
		t.Fatalf("正文内容错误: %q", textText.String())
	}
}

// 非流式：openAIToAnthropic 应把 reasoning_content 映射为首个 thinking 块。
func TestOpenAIToAnthropicEmitsThinking(t *testing.T) {
	out := openAIToAnthropic(map[string]any{
		"model": "test-model",
		"choices": []any{map[string]any{
			"message": map[string]any{
				"role":              "assistant",
				"content":           "答案",
				"reasoning_content": "推理过程",
			},
			"finish_reason": "stop",
		}},
		"usage": map[string]any{"prompt_tokens": float64(1), "completion_tokens": float64(2)},
	})
	blocks, _ := out["content"].([]any)
	if len(blocks) < 2 {
		t.Fatalf("应至少包含 thinking+text 两个块: %#v", out["content"])
	}
	first, _ := blocks[0].(map[string]any)
	if first["type"] != "thinking" || first["thinking"] != "推理过程" {
		t.Fatalf("首块应为 thinking 且内容正确: %#v", first)
	}
	second, _ := blocks[1].(map[string]any)
	if second["type"] != "text" || second["text"] != "答案" {
		t.Fatalf("次块应为 text: %#v", second)
	}
}

// 聚合后重发（zen responses-native 等）：emitAnthropicSSEFromChat 也要带
// thinking 块，且后续块索引连续。
func TestEmitAnthropicSSEFromChatThinking(t *testing.T) {
	rec := httptest.NewRecorder()
	emitAnthropicSSEFromChat(rec, map[string]any{
		"model": "test-model",
		"choices": []any{map[string]any{
			"message": map[string]any{
				"role":              "assistant",
				"content":           "答案",
				"reasoning_content": "推理过程",
			},
			"finish_reason": "stop",
		}},
	}, nil)
	events := parseSSEEvents(t, rec.Body.String())
	thinkIdx, textIdx := -1, -1
	for _, ev := range events {
		if blockType(ev) == "thinking" && thinkIdx < 0 {
			thinkIdx = eventIndex(ev)
		}
		if blockType(ev) == "text" && textIdx < 0 {
			textIdx = eventIndex(ev)
		}
	}
	if thinkIdx != 0 || textIdx != 1 {
		t.Fatalf("块索引应为 thinking=0/text=1，得到 %d/%d\n%s", thinkIdx, textIdx, rec.Body.String())
	}
}
