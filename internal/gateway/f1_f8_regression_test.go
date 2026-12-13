package gateway

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

// F1：缓冲终局闸——截断（无 finish/[DONE]）、纯错误帧均不 complete；
// 正常 finish 与 [DONE] 收尾 complete。
func TestBufferedSSECompleteGate(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"finish", "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"},\"finish_reason\":\"stop\"}]}\n\n", true},
		{"done", "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\ndata: [DONE]\n\n", true},
		{"truncated", "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\n", false},
		{"errorframe", "data: {\"error\":{\"message\":\"boom\"}}\n\n", false},
		{"jsonbody", "{\"error\":{\"message\":\"boom\"}}\n", false},
	}
	for _, tc := range cases {
		complete, frameErr := bufferedSSEComplete(strings.SplitAfter(tc.body, "\n"))
		if complete != tc.want {
			t.Errorf("%s: complete=%v want %v (frameErr=%q)", tc.name, complete, tc.want, frameErr)
		}
	}
	if _, frameErr := bufferedSSEComplete(strings.SplitAfter("data: {\"error\":{\"message\":\"boom\"}}\n\n", "\n")); frameErr != "boom" {
		t.Errorf("error 帧应提取 message，得 %q", frameErr)
	}
}

// F1：非流式 error 键上抛（外层与 data 包裹内层双查）。
func TestUpstreamJSONError(t *testing.T) {
	if got := upstreamJSONError(map[string]any{"error": map[string]any{"message": "boom"}}); got != "boom" {
		t.Errorf("外层 error = %q, want boom", got)
	}
	if got := upstreamJSONError(map[string]any{"data": map[string]any{"error": map[string]any{"message": "inner"}}}); got != "inner" {
		t.Errorf("内层 error = %q, want inner", got)
	}
	if got := upstreamJSONError(map[string]any{"choices": []any{}}); got != "" {
		t.Errorf("正常响应不应报错，得 %q", got)
	}
	if got := upstreamJSONError(map[string]any{"error": nil}); got != "" {
		t.Errorf("null error 不应报错，得 %q", got)
	}
}

// F4：计数 reader 在拼行前拦截——超过上限的单行无换行体读出错误而非整段进内存。
func TestCappedSSEReaderBoundsSingleLine(t *testing.T) {
	big := strings.Repeat("x", sseBufferLimit+100)
	cr := &cappedSSEReader{r: strings.NewReader(big), left: sseBufferLimit + 1}
	buf := make([]byte, 1<<20)
	total := 0
	var readErr error
	for {
		n, err := cr.Read(buf)
		total += n
		if err != nil {
			readErr = err
			break
		}
		if n == 0 {
			break
		}
	}
	if readErr == nil {
		t.Fatalf("超限应报错，total=%d", total)
	}
	if total > sseBufferLimit+1 {
		t.Fatalf("读出字节数 %d 超上限", total)
	}
}

// F6：textcall Finish 出口——上游不发 [DONE]（finish_reason 收尾）时，
// 暂扣 finish 块经 Finish 冲刷下发；[DONE] 已 finalize 后 Finish 幂等无重复。
func TestTextcallFinishWithoutDone(t *testing.T) {
	g := newTextCallGWForTest()
	// delta 一帧 + finish 一帧，不发 [DONE]。
	_, _ = g.Write([]byte(sseTestFrame(t, map[string]any{
		"choices": []any{map[string]any{"delta": map[string]any{"content": "hi"}}},
	})))
	_, _ = g.Write([]byte(sseTestFrame(t, map[string]any{
		"choices": []any{map[string]any{"delta": map[string]any{}, "finish_reason": "stop"}},
	})))
	g.Finish()
	out := g.ResponseWriter.(*httptest.ResponseRecorder).Body.String()
	if !strings.Contains(out, "hi") || !strings.Contains(out, `"finish_reason":"stop"`) {
		t.Fatalf("Finish 未冲刷暂扣 finish 块: %s", out)
	}
	// 幂等：再调 Finish 不重复下发。
	before := out
	g.Finish()
	if after := g.ResponseWriter.(*httptest.ResponseRecorder).Body.String(); after != before {
		t.Fatalf("Finish 非幂等，重复下发:\nbefore=%s\nafter=%s", before, after)
	}
}

// F2：live 扫描的终局标记——finish_reason 与 [DONE] 均置 sawFinish，
// 普通 delta 不置。
func TestScanLiveSSELineFinishMark(t *testing.T) {
	var usage map[string]any
	var served, errMsg string
	saw := false
	scanLiveSSELine("data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n", &usage, &served, &errMsg, &saw)
	if saw {
		t.Fatal("普通 delta 不应置 finish")
	}
	scanLiveSSELine("data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n", &usage, &served, &errMsg, &saw)
	if !saw {
		t.Fatal("finish_reason 应置 finish")
	}
	saw = false
	scanLiveSSELine("data: [DONE]\n", &usage, &served, &errMsg, &saw)
	if !saw {
		t.Fatal("[DONE] 应置 finish")
	}
}

// sseTestFrame 把对象编成一帧完整 SSE 事件（data 行 + 空行分隔）。
func sseTestFrame(t *testing.T, obj map[string]any) string {
	t.Helper()
	b, err := json.Marshal(obj)
	if err != nil {
		t.Fatalf("marshal frame: %v", err)
	}
	return "data: " + string(b) + "\n\n"
}
