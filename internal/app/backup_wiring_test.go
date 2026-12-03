package app

import (
	"reflect"
	"strings"
	"testing"

	"afree-proxy/internal/backup"
	"afree-proxy/internal/platform"
)

// 备份接线守卫（P4-1，2026-12-03 v4 起）。
//
// v4 之后平台数据只从 platforms 段进出（具名字段 json:"-"），所以「有没有
// 接线」等价于「有没有 codec」。这里校验三件事：
//  1. 每个注册平台都有 codec，且 codec 不指向未注册平台；
//  2. codec 的段结构至少有一个字段（防有人登记一个空段，导出永远缺键）；
//  3. 用带数据的备份编码后，该平台的键确实出现（防 encode 恒返回 nil）。
func TestBackupWiringCoversRegisteredPlatforms(t *testing.T) {
	codecKinds := map[string]bool{}
	for _, kind := range backup.PlatformKinds() {
		codecKinds[kind] = true
		if platformRegistry.Lookup(kind) == nil {
			t.Errorf("platform codec %q has no registered platform", kind)
		}
	}
	for _, kind := range platformRegistry.Kinds() {
		// other 子平台（other:<slug>）的数据归父段 other，不单列。
		if strings.HasPrefix(kind, platform.KindOther+":") {
			continue
		}
		if !codecKinds[kind] {
			t.Errorf("platform %q is registered but has no backup platform codec (silent data loss otherwise)", kind)
		}
	}

	// 段结构必须非空：空段 = 永远不写键 = 平台数据静默丢失。
	for _, kind := range backup.PlatformKinds() {
		seg := backup.SegmentForTest(kind)
		if seg == nil {
			t.Errorf("platform %q codec produces no segment", kind)
			continue
		}
		typ := reflect.TypeOf(seg)
		for typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct || typ.NumField() == 0 {
			t.Errorf("platform %q segment must be a non-empty struct, got %v", kind, typ)
		}
	}

	// 带数据时必须真的写出该平台的键。
	src := populatedBackup()
	segs, err := backup.EncodePlatforms(src)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	for _, kind := range backup.PlatformKinds() {
		if _, ok := segs[kind]; !ok {
			t.Errorf("platform %q produced no platforms key despite populated data", kind)
		}
	}
}
