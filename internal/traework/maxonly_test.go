package traework

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 「筛选Max模型」开关（2026-12-03）：落盘 trae-config.json 的 maxOnly，
// 清缓存重读（模拟重启）后仍生效；后缀判定大小写不敏感且只认结尾
// （minimax-m3 这类包含 max 的不命中）。
func TestMaxOnlyPersistAndSuffix(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	twCfg = twConfigData{}
	twCfgLoaded = false

	if MaxOnlyEnabled() {
		t.Fatal("maxOnly must default to false")
	}
	SetMaxOnly(true)
	if !MaxOnlyEnabled() {
		t.Fatal("SetMaxOnly(true) not visible in memory")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "trae-config.json"))
	if err != nil {
		t.Fatalf("trae-config.json not written: %v", err)
	}
	if !strings.Contains(string(raw), `"maxOnly": true`) {
		t.Fatalf("maxOnly not persisted: %s", raw)
	}

	// 模拟重启：清缓存重读，值仍在。
	twCfg = twConfigData{}
	twCfgLoaded = false
	if !MaxOnlyEnabled() {
		t.Fatal("maxOnly lost after reload")
	}

	for _, tc := range []struct {
		id   string
		want bool
	}{
		{"twcn:mimo-v2.6-flash-max", true},
		{"twgb:glm-5.2-max", true},
		{"TWCN:MIMO-MAX", true},
		{"twcn:minimax-m3", false},
		{"twcn:max-preview", false},
		{"", false},
	} {
		if got := IsMaxModel(tc.id); got != tc.want {
			t.Errorf("IsMaxModel(%q)=%v want %v", tc.id, got, tc.want)
		}
	}
}
