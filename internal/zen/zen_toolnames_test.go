package zen

import (
	"reflect"
	"testing"
)

// TestZenClientToolNameListForms 两种工具形态都必须进改名候选：
// chat 嵌套 function.name 与 responses 扁平 name（2026-12-11 生产事故：
// 只认嵌套时 Muse 流式 responses 路径工具改名失效，上游 400 工具名多点号）。
func TestZenClientToolNameListForms(t *testing.T) {
	params := map[string]any{
		"tools": []any{
			map[string]any{"type": "function", "function": map[string]any{"name": "Read"}},
			map[string]any{"type": "function", "name": "mcp.server.tool"},
			map[string]any{"type": "function", "name": ""},
			map[string]any{"type": "function"},
		},
	}
	got := zenClientToolNameList(params)
	want := []string{"Read", "mcp.server.tool"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("候选清单 = %v, want %v", got, want)
	}
}
