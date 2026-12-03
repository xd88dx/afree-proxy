package cline

import "testing"

// 面板 /admin/api/models 与 /v1/models 共用 apiModelEntries：字段必须是
// snake_case（前端 modelMetaTags 按 context_length/max_output_tokens/
// metadata_source 读）。此前直接序列化 ModelInfo 输出 camelCase，标签整块
// 不显示（2026-12-03 审计修复）。
func TestAPIModelEntriesSnakeCase(t *testing.T) {
	rows := apiModelEntries([]*ModelInfo{{
		ID:                       "z-ai/glm-5.3",
		Status:                   ModelActive,
		ContextLength:            200000,
		MaxOutputTokens:          32000,
		SupportsReasoning:        true,
		ReasoningEfforts:         []string{"high", "max"},
		SupportsTools:            true,
		SupportsStructuredOutput: true,
		MetaSource:               "feed",
	}})
	if len(rows) != 1 {
		t.Fatalf("rows=%d want 1", len(rows))
	}
	m := rows[0]
	for _, k := range []string{
		"context_length", "max_output_tokens", "max_completion_tokens",
		"supports_reasoning", "reasoning_efforts", "supports_tools",
		"supports_structured_output", "metadata_source",
	} {
		if _, ok := m[k]; !ok {
			t.Errorf("missing snake_case key %q: %+v", k, m)
		}
	}
	for _, k := range []string{"contextLength", "maxOutputTokens", "metaSource"} {
		if _, ok := m[k]; ok {
			t.Errorf("camelCase key %q leaked into panel payload", k)
		}
	}
}
