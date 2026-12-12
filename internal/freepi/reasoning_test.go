package freepi

import "testing"

// TestBuildBodyThinkingFloor 思考模型输出额度兜底（2026-12-12 方案 A）：
// 会思考模型缺/小 max_tokens 抬到下限；不思考模型原样；effort 只对可调档下发。
func TestBuildBodyThinkingFloor(t *testing.T) {
	// 会思考模型缺额度：补下限
	b := BuildBody(map[string]any{}, "glm-5.3-flash", false)
	if b["max_tokens"] != thinkingMinTokens {
		t.Fatalf("thinking model missing budget must be floored: %v", b["max_tokens"])
	}
	// 会思考模型小额度：抬升（float64 JSON 形态）
	b = BuildBody(map[string]any{"max_tokens": float64(100)}, "kimi-k3.1-pro", false)
	if b["max_tokens"] != float64(thinkingMinTokens) {
		t.Fatalf("small budget must be floored: %v", b["max_tokens"])
	}
	// 两键都有时各自钳
	b = BuildBody(map[string]any{"max_tokens": float64(100), "max_completion_tokens": float64(200)}, "glm-5.3-flash", false)
	if b["max_tokens"] != float64(thinkingMinTokens) || b["max_completion_tokens"] != float64(thinkingMinTokens) {
		t.Fatalf("both keys must be floored: %v / %v", b["max_tokens"], b["max_completion_tokens"])
	}
	// 非数字形态不动（客户端显式值）
	b = BuildBody(map[string]any{"max_tokens": "4096"}, "glm-5.3-flash", false)
	if b["max_tokens"] != "4096" {
		t.Fatalf("non-numeric budget must stay untouched: %v", b["max_tokens"])
	}
	// 不思考模型：不补、不抬
	b = BuildBody(map[string]any{}, "solar-pro-4", false)
	if _, ok := b["max_tokens"]; ok {
		t.Fatalf("non-thinking model must not gain a budget floor: %v", b)
	}
	b = BuildBody(map[string]any{"max_tokens": float64(100)}, "solar-pro-4", false)
	if b["max_tokens"] != float64(100) {
		t.Fatalf("non-thinking small budget must stay: %v", b["max_tokens"])
	}
	// effort 只对可调档模型下发
	b = BuildBody(map[string]any{"reasoning_effort": "high"}, "glm-5.3-flash", false)
	if r, ok := b["reasoning"].(map[string]any); !ok || r["effort"] != "high" {
		t.Fatalf("effort model must receive reasoning.effort: %v", b["reasoning"])
	}
	b = BuildBody(map[string]any{"reasoning_effort": "high"}, "kimi-k3.1-pro", false)
	if _, ok := b["reasoning"]; ok {
		t.Fatalf("fixed-depth thinking model must not receive effort: %v", b["reasoning"])
	}
	b = BuildBody(map[string]any{"reasoning_effort": "high"}, "solar-pro-4", false)
	if _, ok := b["reasoning"]; ok {
		t.Fatalf("non-thinking model must not receive effort: %v", b["reasoning"])
	}
	// reasoningEffort 别名同样受门控
	b = BuildBody(map[string]any{"reasoningEffort": "low"}, "deepseek-v4.1-flash", false)
	if r, ok := b["reasoning"].(map[string]any); !ok || r["effort"] != "low" {
		t.Fatalf("alias effort must map on effort models: %v", b["reasoning"])
	}
}
