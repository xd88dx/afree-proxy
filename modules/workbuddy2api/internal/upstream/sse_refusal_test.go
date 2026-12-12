package upstream

import (
	"strings"
	"testing"
)

// refusal 是客户端可见交付（2026-12-12 审计）：首帧否决判据与聚合都必须认它，
// 否则拒绝正文会被随后的错误帧当成零产出丢弃。
func TestFrameHasClientOutputRefusalAndFunctionCall(t *testing.T) {
	cases := []struct {
		name string
		obj  map[string]any
		want bool
	}{
		{"refusal", map[string]any{"choices": []any{map[string]any{
			"delta": map[string]any{"refusal": "I can't help with that."},
		}}}, true},
		{"legacy function_call", map[string]any{"choices": []any{map[string]any{
			"delta": map[string]any{"function_call": map[string]any{"name": "Read", "arguments": `{"p":1}`}},
		}}}, true},
		{"role only", map[string]any{"choices": []any{map[string]any{
			"delta": map[string]any{"role": "assistant"},
		}}}, false},
	}
	for _, tc := range cases {
		if got := frameHasClientOutput(tc.obj); got != tc.want {
			t.Fatalf("%s: frameHasClientOutput=%v want %v", tc.name, got, tc.want)
		}
	}
}

func TestAggregateKeepsRefusal(t *testing.T) {
	stream := "data: {\"choices\":[{\"delta\":{\"refusal\":\"blocked\"}}]}\n\n" +
		"data: {\"error\":{\"message\":\"quota\",\"code\":6004}}\n\n" +
		"data: [DONE]\n\n"
	resp, err := Aggregate(strings.NewReader(stream))
	if err != nil {
		t.Fatalf("refusal must count as output, got error: %v", err)
	}
	choices, _ := resp["choices"].([]any)
	if len(choices) != 1 {
		t.Fatalf("choices=%v", resp["choices"])
	}
	choice, _ := choices[0].(map[string]any)
	msg, _ := choice["message"].(map[string]any)
	if msg["refusal"] != "blocked" {
		t.Fatalf("refusal lost in aggregate: %v", msg)
	}
}
