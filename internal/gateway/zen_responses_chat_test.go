package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// chatChunks 解析 chat SSE data 帧（跳过 [DONE]）。
func chatChunks(t *testing.T, body string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data: ") || line == "data: [DONE]" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line[6:]), &m); err != nil {
			t.Fatalf("chat 帧不是合法 JSON: %v\n%s", err, line)
		}
		out = append(out, m)
	}
	return out
}

// TestStreamChatFromResponsesText 锁定 S3：/v1/chat 原生 responses 真流式
// ——文本逐帧增量（不再聚合重放），completed 收尾带 finish_reason+usage+[DONE]。
func TestStreamChatFromResponsesText(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.created","response":{"id":"resp_1","model":"spark"}}`,
		`{"type":"response.output_text.delta","output_index":0,"delta":"你"}`,
		`{"type":"response.output_text.delta","output_index":0,"delta":"好"}`,
		`{"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":3,"output_tokens":2}}}`,
	)
	rec := httptest.NewRecorder()
	streamChatFromResponses(rec, strings.NewReader(sse), "test-model", map[string]any{}, "")
	chunks := chatChunks(t, rec.Body.String())
	if len(chunks) == 0 {
		t.Fatal("没有 chat 帧")
	}
	var content strings.Builder
	var finish any
	for _, c := range chunks {
		ch, _ := c["choices"].([]any)
		if len(ch) == 0 {
			continue
		}
		cm, _ := ch[0].(map[string]any)
		d, _ := cm["delta"].(map[string]any)
		if s, ok := d["content"].(string); ok {
			content.WriteString(s)
		}
		if cm["finish_reason"] != nil && cm["finish_reason"] != "" {
			finish = cm["finish_reason"]
		}
	}
	if content.String() != "你好" {
		t.Fatalf("文本增量错误: %q", content.String())
	}
	if finish != "stop" {
		t.Fatalf("finish_reason 应为 stop，得到 %v", finish)
	}
	if !strings.Contains(rec.Body.String(), "data: [DONE]") {
		t.Fatal("缺少 [DONE] 收尾")
	}
}

// TestStreamChatFromResponsesToolCall 锁定 S3 工具路径：output_item.added 起
// 块（假名经外层还原出口处理，此处锁定原样透传）、arguments.delta 逐帧、
// completed 以 tool_calls 收尾。
func TestStreamChatFromResponsesToolCall(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.output_item.added","output_index":1,"item":{"type":"function_call","call_id":"call_x","name":"zkx_Bash"}}`,
		`{"type":"response.function_call_arguments.delta","output_index":1,"item_id":"fc_1","delta":"{\"command\":\"ls\"}"}`,
		`{"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":5,"output_tokens":4}}}`,
	)
	rec := httptest.NewRecorder()
	streamChatFromResponses(rec, strings.NewReader(sse), "test-model", map[string]any{}, "")
	chunks := chatChunks(t, rec.Body.String())
	sawName, sawArgs := false, false
	var finish any
	for _, c := range chunks {
		ch, _ := c["choices"].([]any)
		if len(ch) == 0 {
			continue
		}
		cm, _ := ch[0].(map[string]any)
		if fr := cm["finish_reason"]; fr != nil && fr != "" {
			finish = fr
		}
		d, _ := cm["delta"].(map[string]any)
		tcs, _ := d["tool_calls"].([]any)
		for _, raw := range tcs {
			tc, _ := raw.(map[string]any)
			fn, _ := tc["function"].(map[string]any)
			if n, _ := fn["name"].(string); n == "zkx_Bash" {
				sawName = true
			}
			if a, _ := fn["arguments"].(string); strings.Contains(a, "ls") {
				sawArgs = true
			}
		}
	}
	if !sawName || !sawArgs {
		t.Fatalf("工具调用增量缺失: name=%v args=%v\n%s", sawName, sawArgs, rec.Body.String())
	}
	if finish != "tool_calls" {
		t.Fatalf("finish_reason 应为 tool_calls，得到 %v", finish)
	}
	if !strings.Contains(rec.Body.String(), `"prompt_tokens":5`) {
		t.Fatal("usage 未按 chat 键名交付")
	}
}

// TestRelayResponsesNativeSSE 锁定 S3：/v1/responses 原生近直通——事件原样
// 透传、response.model 改写为网关模型名、event: 框架行保留、原生 usage 键不动。
func TestRelayResponsesNativeSSE(t *testing.T) {
	sse := zenResponsesSSE(
		`{"type":"response.created","response":{"id":"resp_1","model":"spark"}}`,
		`{"type":"response.output_text.delta","output_index":0,"delta":"你"}`,
		`{"type":"response.completed","response":{"id":"resp_1","status":"completed","model":"spark","usage":{"input_tokens":3,"output_tokens":2}}}`,
	)
	rec := httptest.NewRecorder()
	upResp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(sse))}
	relayResponsesNativeSSE(rec, upResp, "test-model", map[string]any{}, "")
	body := rec.Body.String()
	if !strings.Contains(body, `"model":"test-model"`) {
		t.Fatalf("response.model 未改写:\n%s", body)
	}
	if strings.Contains(body, `"model":"spark"`) {
		t.Fatalf("上游模型名残留:\n%s", body)
	}
	if !strings.Contains(body, `"type":"response.output_text.delta"`) {
		t.Fatal("事件未透传")
	}
	if !strings.Contains(body, "event: message\n") {
		t.Fatal("event: 框架行丢失")
	}
	if !strings.Contains(body, `"input_tokens":3`) {
		t.Fatal("原生 usage 键名应原样保留（responses 协议）")
	}
}
