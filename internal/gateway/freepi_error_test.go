package gateway

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"afree-proxy/internal/freepi"
)

// freepi 归属错误文案回归：这句 200 + SSE 正文曾穿透到 agent，被当成
// 正常回答导致任务意外结束。两句固定文案必须同时命中，且仅在 freepi
// 平台生效，避免误伤其它平台正文里泛泛讨论 account/sharing 的回答。
const (
	testShareSentence1 = "This conversation belongs to another free-pi account."
	testShareSentence2 = "Sharing or rotating accounts isn't allowed; use one account per person."
)

func freepiTestParams(model string) map[string]any {
	return map[string]any{"model": model}
}

func freepiTestChat(content string) map[string]any {
	return map[string]any{
		"choices": []any{
			map[string]any{"message": map[string]any{"content": content}},
		},
	}
}

// freepiTestSSELines 模拟上游把拒绝文案切成多个 delta.content 分片。
func freepiTestSSELines(parts ...string) []string {
	out := make([]string, 0, len(parts)+1)
	for _, p := range parts {
		obj := map[string]any{
			"choices": []any{
				map[string]any{"delta": map[string]any{"content": p}},
			},
		}
		b, _ := json.Marshal(obj)
		out = append(out, "data: "+string(b))
	}
	out = append(out, "data: [DONE]")
	return out
}

func TestIsFreepiAccountSharingRejection(t *testing.T) {
	cases := []struct {
		name string
		text string
		want bool
	}{
		{"两句同时命中", testShareSentence1 + " " + testShareSentence2, true},
		{"大小写不敏感", strings.ToUpper(testShareSentence1) + " " + strings.ToLower(testShareSentence2), true},
		{"只有第一句", testShareSentence1, false},
		{"只有第二句", testShareSentence2, false},
		{"空文本", "", false},
		{"正常回答", "Sure, here is the code you asked for.", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isFreepiAccountSharingRejection(tc.text); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGuardFreepiRejectionChat(t *testing.T) {
	rejectText := testShareSentence1 + " " + testShareSentence2
	freepiModel := freepi.ModelPrefix + ":gemini-2.5-flash"

	if got := guardFreepiRejectionChat(context.Background(), freepiTestChat(rejectText), freepiTestParams(freepiModel)); got == "" {
		t.Fatal("freepi 平台命中拒绝文案应返回原因")
	}
	if got := guardFreepiRejectionChat(context.Background(), freepiTestChat("hello"), freepiTestParams(freepiModel)); got != "" {
		t.Fatalf("正常正文不应误伤: %s", got)
	}
	// 非 freepi 平台即使正文含同样文案也不拦，避免误伤其它上游。
	if got := guardFreepiRejectionChat(context.Background(), freepiTestChat(rejectText), freepiTestParams("zen:deepseek")); got != "" {
		t.Fatalf("非 freepi 平台不应误伤: %s", got)
	}
	if got := guardFreepiRejectionChat(context.Background(), map[string]any{}, freepiTestParams(freepiModel)); got != "" {
		t.Fatalf("无 choices 不应命中: %s", got)
	}
}

func TestGuardFreepiRejectionHookNoChainNoop(t *testing.T) {
	freepi.ClearStickySessions()
	t.Cleanup(freepi.ClearStickySessions)
	rejectText := testShareSentence1 + " " + testShareSentence2
	params := freepiTestParams(freepi.ModelPrefix + ":gemini-2.5-flash")
	ctx := freepi.WithStickySession(context.Background(), "guard-no-chain")
	if got := guardFreepiRejectionChat(ctx, freepiTestChat(rejectText), params); got == "" {
		t.Fatal("rejection must still be detected")
	}
	// 无迁移链时回滚钩子 no-op：不 panic、不产生绑定。
	if freepi.StickyRevertOnRejection(freepi.StickyThreadKey(ctx, params)) {
		t.Fatal("revert without migration chain must be a no-op")
	}
}

func TestGuardFreepiRejectionSSE(t *testing.T) {
	freepiModel := freepi.ModelPrefix + ":gemini-2.5-flash"
	// 关键：文案被切成两片，必须拼接后整体判定。
	lines := freepiTestSSELines(testShareSentence1+" ", testShareSentence2)

	if got := guardFreepiRejectionSSE(context.Background(), lines, freepiTestParams(freepiModel)); got == "" {
		t.Fatal("分片拒绝文案应拼接后命中")
	}
	if got := guardFreepiRejectionSSE(context.Background(), lines, freepiTestParams("zen:deepseek")); got != "" {
		t.Fatalf("非 freepi 平台不应误伤: %s", got)
	}
	if got := guardFreepiRejectionSSE(context.Background(), freepiTestSSELines("normal answer"), freepiTestParams(freepiModel)); got != "" {
		t.Fatalf("正常正文不应误伤: %s", got)
	}
	if got := guardFreepiRejectionSSE(context.Background(), nil, freepiTestParams(freepiModel)); got != "" {
		t.Fatalf("空 lines 不应命中: %s", got)
	}
}

// 推广尾注（house ad）剥离回归（2026-12-11）：上游会把广告以 200 正文追加到
// 回答末尾，必须在下游出口剥掉，否则污染会话历史；非 freepi 平台不得误伤。
const testPromoFooter = "\n\n\u2063\u2060Using free-pi from another tool? Get your own API key at " +
	"https://freepi.ai/dashboard/api and set your tool's base URL to " +
	"https://inference.freepi.ai/api/v1.\u2060\u2063"

func freepiTestSSEContent(lines []string) string {
	var b strings.Builder
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if !strings.HasPrefix(ln, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(ln, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		choices, _ := obj["choices"].([]any)
		if len(choices) == 0 {
			continue
		}
		ch, _ := choices[0].(map[string]any)
		delta, _ := ch["delta"].(map[string]any)
		if delta == nil {
			continue
		}
		c, _ := delta["content"].(string)
		b.WriteString(c)
	}
	return b.String()
}

func TestGuardFreepiStripsPromoChat(t *testing.T) {
	freepiModel := freepi.ModelPrefix + ":deepseek-v4.1-flash"
	chat := freepiTestChat("OK" + testPromoFooter)
	if bad := guardFreepiRejectionChat(context.Background(), chat, freepiTestParams(freepiModel)); bad != "" {
		t.Fatalf("unexpected rejection: %s", bad)
	}
	msg, _ := getNested(chat, "choices", 0, "message").(map[string]any)
	if got, _ := msg["content"].(string); got != "OK" {
		t.Fatalf("promo footer not stripped: %q", got)
	}
	// 非 freepi 平台原样保留。
	zenChat := freepiTestChat("OK" + testPromoFooter)
	_ = guardFreepiRejectionChat(context.Background(), zenChat, freepiTestParams("zen:deepseek"))
	zmsg, _ := getNested(zenChat, "choices", 0, "message").(map[string]any)
	if got, _ := zmsg["content"].(string); got != "OK"+testPromoFooter {
		t.Fatalf("non-freepi content must stay intact: %q", got)
	}
}

func TestGuardFreepiStripsPromoSSE(t *testing.T) {
	freepiModel := freepi.ModelPrefix + ":deepseek-v4.1-flash"
	// 尾注被上游切成三片：必须拼接后整体剥离。
	lines := freepiTestSSELines(
		"OK",
		"\n\n\u2063\u2060Using free-pi from another tool? Get your own API key at https://freepi.ai/dashboard/api",
		" and set your tool's base URL to https://inference.freepi.ai/api/v1.\u2060\u2063",
	)
	finish, _ := json.Marshal(map[string]any{
		"choices": []any{map[string]any{"delta": map[string]any{}, "finish_reason": "stop"}},
		"usage":   map[string]any{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
	})
	lines = append(lines[:len(lines)-1], "data: "+string(finish), lines[len(lines)-1])

	if bad := guardFreepiRejectionSSE(context.Background(), lines, freepiTestParams(freepiModel)); bad != "" {
		t.Fatalf("unexpected rejection: %s", bad)
	}
	if got := freepiTestSSEContent(lines); got != "OK" {
		t.Fatalf("promo footer not stripped from SSE: %q", got)
	}
	if strings.TrimSpace(lines[len(lines)-1]) != "data: [DONE]" {
		t.Fatalf("[DONE] must stay last: %q", lines[len(lines)-1])
	}
	var last map[string]any
	raw := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[len(lines)-2]), "data:"))
	if err := json.Unmarshal([]byte(raw), &last); err != nil {
		t.Fatalf("finish frame invalid: %v", err)
	}
	if last["choices"] == nil || last["usage"] == nil {
		t.Fatalf("finish frame lost structure: %v", last)
	}

	// 非 freepi 平台不改。
	zenLines := freepiTestSSELines("OK" + testPromoFooter)
	_ = guardFreepiRejectionSSE(context.Background(), zenLines, freepiTestParams("zen:deepseek"))
	if got := freepiTestSSEContent(zenLines); got != "OK"+testPromoFooter {
		t.Fatalf("non-freepi sse must stay intact: %q", got)
	}
}

// 缓冲行由 ReadString('\n') 产生、每行自带行尾；剥离改写必须保留行尾，
// 否则回放时相邻帧会粘成 "…}{…"（cross-endpoint 按 Join(lines) 重建 body）。
func TestStripPromoSSEPreservesLineBreaks(t *testing.T) {
	freepiModel := freepi.ModelPrefix + ":deepseek-v4.1-flash"
	base := freepiTestSSELines(
		"OK",
		"\n\n\u2063\u2060Using free-pi from another tool? Get your own API key at https://freepi.ai/dashboard/api and set your tool's base URL to https://inference.freepi.ai/api/v1.\u2060\u2063",
	)
	lines := make([]string, len(base))
	for i, ln := range base {
		lines[i] = ln + "\n"
	}
	if bad := guardFreepiRejectionSSE(context.Background(), lines, freepiTestParams(freepiModel)); bad != "" {
		t.Fatalf("unexpected rejection: %s", bad)
	}
	for i, ln := range lines {
		if !strings.HasSuffix(ln, "\n") {
			t.Fatalf("line %d lost its newline: %q", i, ln)
		}
	}
	joined := strings.Join(lines, "")
	if !strings.Contains(joined, "data: [DONE]\n") {
		t.Fatalf("joined stream broken: %q", joined)
	}
	if got := freepiTestSSEContent(strings.SplitAfter(joined, "\n")); got != "OK" {
		t.Fatalf("content after strip = %q, want OK", got)
	}
}
