package gateway

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// zenResponsesSSE 拼 Responses SSE（event: + data: 两行）。
func zenResponsesSSE(events ...string) string {
	var b strings.Builder
	for _, ev := range events {
		b.WriteString("event: message\n")
		b.WriteString("data: ")
		b.WriteString(ev)
		b.WriteString("\n\n")
	}
	return b.String()
}

func collectBlocks(events []map[string]any) (starts map[int]string, deltas map[int][]string) {
	starts = map[int]string{}
	deltas = map[int][]string{}
	for _, ev := range events {
		if blockType(ev) != "" {
			starts[eventIndex(ev)] = blockType(ev)
			continue
		}
		if deltaType(ev) == "input_json_delta" {
			d, _ := ev["delta"].(map[string]any)
			s, _ := d["partial_json"].(string)
			deltas[eventIndex(ev)] = append(deltas[eventIndex(ev)], s)
		}
	}
	return
}

// 纯文本：text 块 index 0，逐帧 text_delta，completed 收尾。
func TestStreamAnthropicFromResponsesText(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.created","response":{"id":"resp_1","model":"spark"}}`,
		`{"type":"response.output_text.delta","output_index":0,"delta":"你"}`,
		`{"type":"response.output_text.delta","output_index":0,"delta":"好"}`,
		`{"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":3,"output_tokens":2}}}`,
	)
	rec := httptest.NewRecorder()
	streamAnthropicFromResponses(rec, strings.NewReader(sse), "test-model", map[string]any{"model": "test-model"}, "")
	events := parseSSEEvents(t, rec.Body.String())
	starts, _ := collectBlocks(events)
	if starts[0] != "text" {
		t.Fatalf("text 块应为 index 0，得到 %#v", starts)
	}
	var text strings.Builder
	for _, ev := range events {
		if deltaType(ev) == "text_delta" {
			d, _ := ev["delta"].(map[string]any)
			s, _ := d["text"].(string)
			text.WriteString(s)
		}
	}
	if text.String() != "你好" {
		t.Fatalf("文本增量错误: %q", text.String())
	}
	if !strings.Contains(rec.Body.String(), `"stop_reason":"end_turn"`) {
		t.Fatalf("缺少 end_turn 收尾:\n%s", rec.Body.String())
	}
}

// 推理 + 正文：thinking index 0、text index 1。
func TestStreamAnthropicFromResponsesThinkingThenText(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.reasoning_summary_text.delta","output_index":0,"delta":"想"}`,
		`{"type":"response.output_text.delta","output_index":0,"delta":"答"}`,
		`{"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":1,"output_tokens":1}}}`,
	)
	rec := httptest.NewRecorder()
	streamAnthropicFromResponses(rec, strings.NewReader(sse), "m", map[string]any{"model": "m"}, "")
	events := parseSSEEvents(t, rec.Body.String())
	starts, _ := collectBlocks(events)
	if starts[0] != "thinking" || starts[1] != "text" {
		t.Fatalf("块索引应为 thinking=0/text=1，得到 %#v", starts)
	}
}

// 工具增量：function_call 开块 + 逐段 input_json_delta + stop_reason=tool_use。
func TestStreamAnthropicFromResponsesToolDeltas(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.output_item.added","output_index":0,"item":{"type":"function_call","id":"fc_1","call_id":"call_1","name":"Bash"}}`,
		`{"type":"response.function_call_arguments.delta","output_index":0,"delta":"{\"command\":"}`,
		`{"type":"response.function_call_arguments.delta","output_index":0,"delta":"\"ls\"}"}`,
		`{"type":"response.function_call_arguments.done","output_index":0,"arguments":"{\"command\":\"ls\"}"}`,
		`{"type":"response.output_item.done","output_index":0,"item":{"type":"function_call","id":"fc_1","call_id":"call_1","name":"Bash","arguments":"{\"command\":\"ls\"}"}}`,
		`{"type":"response.completed","response":{"status":"completed","output":[{"type":"function_call","name":"Bash"}],"usage":{"input_tokens":5,"output_tokens":9}}}`,
	)
	rec := httptest.NewRecorder()
	streamAnthropicFromResponses(rec, strings.NewReader(sse), "m", map[string]any{"model": "m"}, "")
	events := parseSSEEvents(t, rec.Body.String())
	starts, deltas := collectBlocks(events)
	if starts[0] != "tool_use" {
		t.Fatalf("tool_use 块应为 index 0，得到 %#v", starts)
	}
	if got := strings.Join(deltas[0], ""); got != `{"command":"ls"}` {
		t.Fatalf("工具参数增量拼接错误: %q", got)
	}
	if !strings.Contains(rec.Body.String(), `"stop_reason":"tool_use"`) {
		t.Fatalf("缺少 tool_use 收尾:\n%s", rec.Body.String())
	}
}

// 只有 done 帧（无增量）：补一次完整参数，仍应输出 input_json_delta。
func TestStreamAnthropicFromResponsesToolDoneOnly(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.output_item.done","output_index":0,"item":{"type":"function_call","id":"fc_1","call_id":"call_1","name":"Bash","arguments":"{\"command\":\"pwd\"}"}}`,
		`{"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":1,"output_tokens":1}}}`,
	)
	rec := httptest.NewRecorder()
	streamAnthropicFromResponses(rec, strings.NewReader(sse), "m", map[string]any{"model": "m"}, "")
	events := parseSSEEvents(t, rec.Body.String())
	_, deltas := collectBlocks(events)
	if got := strings.Join(deltas[0], ""); got != `{"command":"pwd"}` {
		t.Fatalf("done-only 工具参数错误: %q\n%s", got, rec.Body.String())
	}
}

// 名字晚到：增量先于 output_item.added 时先缓存，done 帧补名字后一次性补发，
// 参数不能丢也不能重复。
func TestStreamAnthropicFromResponsesToolLateName(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.function_call_arguments.delta","output_index":0,"delta":"{\"a\":"}`,
		`{"type":"response.function_call_arguments.delta","output_index":0,"delta":"1}"}`,
		`{"type":"response.output_item.done","output_index":0,"item":{"type":"function_call","id":"fc_1","call_id":"call_1","name":"Bash","arguments":"{\"a\":1}"}}`,
		`{"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":1,"output_tokens":1}}}`,
	)
	rec := httptest.NewRecorder()
	streamAnthropicFromResponses(rec, strings.NewReader(sse), "m", map[string]any{"model": "m"}, "")
	events := parseSSEEvents(t, rec.Body.String())
	starts, deltas := collectBlocks(events)
	if starts[0] != "tool_use" {
		t.Fatalf("tool_use 块应为 index 0，得到 %#v", starts)
	}
	if got := strings.Join(deltas[0], ""); got != `{"a":1}` {
		t.Fatalf("晚到名字场景参数错误: %q\n%s", got, rec.Body.String())
	}
}

// 上游失败帧：输出 Anthropic error 事件，不伪造 message_stop。
func TestStreamAnthropicFromResponsesFailed(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.failed","response":{"status":"failed","error":{"message":"boom"}}}`,
	)
	rec := httptest.NewRecorder()
	streamAnthropicFromResponses(rec, strings.NewReader(sse), "m", map[string]any{"model": "m"}, "")
	body := rec.Body.String()
	if !strings.Contains(body, `"type":"error"`) || !strings.Contains(body, "boom") {
		t.Fatalf("缺少 error 事件:\n%s", body)
	}
	if strings.Contains(body, "message_stop") {
		t.Fatalf("失败不应发 message_stop:\n%s", body)
	}
}
