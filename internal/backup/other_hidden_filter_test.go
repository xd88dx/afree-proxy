package backup

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/other"
)

// setupHiddenOtherForTest 把当前实例置于备用节点并把 slug 加入独享列表，
// 返回恢复函数。注入路径与 internal/exclusive/exclusive_test.go 的
// TestSetPersistsAndDedupes 同口径：GlobalConfigPathOverride 指向临时文件 +
// exclusive.Set 落盘 + BACKUP_NODE=true（IsHidden 的两条件）。
func setupHiddenOtherForTest(t *testing.T, slug string) func() {
	t.Helper()
	oldPath := gwconfig.GlobalConfigPathOverride
	oldLoaded := gwconfig.GlobalCfgLoaded
	oldCfg := gwconfig.GlobalCfg
	gwconfig.GlobalConfigPathOverride = filepath.Join(t.TempDir(), "afree-config.json")
	gwconfig.GlobalCfgLoaded = false
	gwconfig.GlobalCfg = nil
	t.Setenv("BACKUP_NODE", "true")
	// other:<slug> 键须活配置里存在该 slug 才通过 keyValid 校验。
	oc := other.Get()
	other.Set(&other.Config{Platforms: []other.Platform{{Slug: slug}}})
	if err := exclusive.Set([]string{"other:" + slug}); err != nil {
		other.Set(oc)
		gwconfig.GlobalConfigPathOverride = oldPath
		gwconfig.GlobalCfgLoaded = oldLoaded
		gwconfig.GlobalCfg = oldCfg
		t.Fatalf("exclusive.Set: %v", err)
	}
	return func() {
		_ = exclusive.Set(nil)
		other.Set(oc)
		gwconfig.GlobalConfigPathOverride = oldPath
		gwconfig.GlobalCfgLoaded = oldLoaded
		gwconfig.GlobalCfg = oldCfg
	}
}

// TestStripHiddenOtherStateSlugs（2026-12-13 审计）：独享隐藏子平台的 state
// 段在导出/导入两侧按 slug 摘除；未隐藏的 slug 原样保留；畸形 JSON 报错。
func TestStripHiddenOtherStateSlugs(t *testing.T) {
	cleanup := setupHiddenOtherForTest(t, "hiddenone")
	defer cleanup()

	raw := json.RawMessage(`{"platforms":{"keepme":{"cool":{}},"hiddenone":{"cool":{"k":{}}}}}`)
	out, err := StripHiddenOtherStateSlugs(raw)
	if err != nil {
		t.Fatalf("strip: %v", err)
	}
	s := string(out)
	if strings.Contains(s, "hiddenone") || !strings.Contains(s, "keepme") {
		t.Fatalf("过滤结果异常: %s", s)
	}
	// 无命中原样。
	raw2 := json.RawMessage(`{"platforms":{"keepme":{"cool":{}}}}`)
	out2, err := StripHiddenOtherStateSlugs(raw2)
	if err != nil || string(out2) != string(raw2) {
		t.Fatalf("无命中应原样返回: err=%v out=%s", err, out2)
	}
	// 畸形输入报错。
	if _, err := StripHiddenOtherStateSlugs(json.RawMessage(`{`)); err == nil {
		t.Fatal("畸形 JSON 应报错")
	}
	// 空输入原样。
	if out3, err := StripHiddenOtherStateSlugs(nil); err != nil || len(out3) != 0 {
		t.Fatalf("空输入: err=%v len=%d", err, len(out3))
	}
}

// TestEncodeOtherSegmentFiltersHiddenSlug：导出段按 slug 过滤 Config.Platforms，
// 未隐藏子平台保留；且不就地改动原 Config（浅拷贝只换切片头）。
func TestEncodeOtherSegmentFiltersHiddenSlug(t *testing.T) {
	cleanup := setupHiddenOtherForTest(t, "hiddenone")
	defer cleanup()

	cb := &ConfigBackup{Other: &other.Config{Platforms: []other.Platform{
		{Slug: "keepme"},
		{Slug: "hiddenone"},
	}}}
	seg := encodeOtherSegment(cb)
	otherSeg, ok := seg.(otherSegment)
	if !ok {
		t.Fatalf("段类型异常: %T", seg)
	}
	if otherSeg.Config == nil || len(otherSeg.Config.Platforms) != 1 || otherSeg.Config.Platforms[0].Slug != "keepme" {
		t.Fatalf("过滤后 Platforms = %+v", otherSeg.Config)
	}
	if len(cb.Other.Platforms) != 2 {
		t.Fatalf("原 Config 被就地改动: %d", len(cb.Other.Platforms))
	}
}
