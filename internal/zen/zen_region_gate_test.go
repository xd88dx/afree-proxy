package zen

// 2026-12-07 可用性审计回归：zen 区域门的处置从「网关层永久拉黑」降级为
// 「引擎内有界标死」——tinsel-alpha-free 实证 RegionError 按出口 IP/账号区域
// 判定，同一模型换出口即 200，永久拉黑会错杀还能用的模型。本测试锁定：
// ①403 RegionError 经 ZenHandleDeprecatedModel 标死；②目录同步清空后复活；
// ③非 RegionError 的 403 不标死。

import (
	"net/http"
	"testing"
)

func TestRegionErrorMarksModelDead(t *testing.T) {
	ZenClearDeadModels()
	t.Cleanup(ZenClearDeadModels)

	body := `{"type":"error","error":{"type":"RegionError","message":"This model is not available in your country"}}`
	migrated := ZenHandleDeprecatedModel(http.StatusForbidden, body, "tinsel-alpha-free", map[string]any{}, false, false)
	if migrated {
		t.Fatal("RegionError must not migrate to a replacement")
	}
	if !ZenModelDead("tinsel-alpha-free") {
		t.Fatal("RegionError must mark the model dead (bounded)")
	}

	// 目录同步清空 → 复活（对应 5min 周期刷新成功后的自动复探）。
	ZenClearDeadModels()
	if ZenModelDead("tinsel-alpha-free") {
		t.Fatal("catalog sync must clear dead marks")
	}
}

func TestNonRegion403DoesNotMarkDead(t *testing.T) {
	ZenClearDeadModels()
	t.Cleanup(ZenClearDeadModels)

	ZenHandleDeprecatedModel(http.StatusForbidden, `{"error":{"message":"session dead"}}`, "some-model", map[string]any{}, false, false)
	if ZenModelDead("some-model") {
		t.Fatal("non-region 403 must not mark dead")
	}
}
