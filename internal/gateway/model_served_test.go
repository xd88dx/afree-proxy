package gateway

import (
	"net/http"
	"testing"
)

// TestModelIsServedSegmentEquivalence 锁定短路判定与全量同口径：每个内置
// 前缀取一个「不存在」的模型名，两条判定路径必须一致；空名按入口语义放行。
func TestModelIsServedSegmentEquivalence(t *testing.T) {
	for _, prefix := range []string{"cline:", "opcd:", "wbcn:", "wbgb:", "twcn:", "twgb:", "stxhx:", "loomy:", "freepi:"} {
		model := prefix + "definitely-not-a-real-model-xyz"
		full := false
		for _, m := range servedModelEntries() {
			if id, _ := m["id"].(string); id == model {
				full = true
				break
			}
		}
		if got := modelIsServed(model); got != full {
			t.Fatalf("%s: segment path = %v, full path = %v (parity broken)", model, got, full)
		}
		if got := modelIsServed(model); got {
			t.Fatalf("%s: nonexistent model must not be served", model)
		}
	}
	if !modelIsServed("") {
		t.Fatal("empty model keeps pass-through (entry validation owns 400)")
	}
	if !modelIsServed("  ") {
		t.Fatal("blank model keeps pass-through")
	}
}

// TestModelIsServedUnknownPrefixFallsBack 未知前缀回落全量路径且不误放行。
func TestModelIsServedUnknownPrefixFallsBack(t *testing.T) {
	const model = "nope-not-a-prefix:whatever"
	if modelIsServed(model) {
		t.Fatalf("%s must not be served via fallback", model)
	}
	if servedInPlatformSegment(model) {
		t.Fatalf("%s: segment path must be false on fallback miss", model)
	}
	_ = http.StatusOK
}
