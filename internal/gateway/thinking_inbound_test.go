package gateway

import (
	"encoding/json"
	"testing"
)

// S2（2026-12-06 用户定）：直连 /v1/messages 的 thinking.budget_tokens 映射为
// reasoning_effort 档位透传上游——此前被静默丢弃，extended thinking 不生效。
func TestReasoningEffortFromThinking(t *testing.T) {
	cases := []struct {
		thinking string
		want     string
	}{
		{``, ""},     // 未设置
		{`null`, ""}, // 显式 null
		{`{"type":"disabled","budget_tokens":99999}`, ""}, // 关闭
		{`{"type":"enabled"}`, ""},                        // 无预算
		{`{"type":"enabled","budget_tokens":0}`, ""},      // 0 = 无预算
		{`{"type":"enabled","budget_tokens":1024}`, "low"},
		{`{"type":"enabled","budget_tokens":2047}`, "low"},
		{`{"type":"enabled","budget_tokens":2048}`, "medium"},
		{`{"type":"enabled","budget_tokens":8191}`, "medium"},
		{`{"type":"enabled","budget_tokens":8192}`, "high"},
		{`{"type":"enabled","budget_tokens":16383}`, "high"},
		{`{"type":"enabled","budget_tokens":16384}`, "xhigh"},
		{`{bad json`, ""}, // 非法
	}
	for _, c := range cases {
		got := reasoningEffortFromThinking(json.RawMessage(c.thinking))
		if got != c.want {
			t.Errorf("reasoningEffortFromThinking(%s) = %q, want %q", c.thinking, got, c.want)
		}
	}
}

// 端到端：anthropicToOpenAI 把 thinking 换成 reasoning_effort，且不影响无
// thinking 请求（不得凭空多出字段）。
func TestAnthropicToOpenAIMapsThinking(t *testing.T) {
	req := anthropicReq{
		Model: "opcd:m", MaxTokens: 64,
		Thinking: json.RawMessage(`{"type":"enabled","budget_tokens":10000}`),
	}
	out := anthropicToOpenAI(req)
	if out["reasoning_effort"] != "high" {
		t.Errorf("reasoning_effort = %v, want high", out["reasoning_effort"])
	}
	plain := anthropicToOpenAI(anthropicReq{Model: "opcd:m", MaxTokens: 64})
	if _, ok := plain["reasoning_effort"]; ok {
		t.Errorf("无 thinking 请求不应带 reasoning_effort")
	}
}
