package traework

import (
	"os"
	"path/filepath"
	"testing"
)

// L1 布局统一（2026-12-02）：首次装载时旧子目录意志文件一次性搬迁到顶层
// traework-config.json，内容不变，routing 表可读。
func TestLoadTwConfigMigratesLegacyPath(t *testing.T) {
	// 顶层 trae-config.json(用户定命名口径 cline/zen/freepi/wkbd/trae/xhx/loomy)。
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	twCfg = twConfigData{}
	twCfgLoaded = false

	legacyDir := filepath.Join(dir, "traework")
	if err := os.MkdirAll(legacyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(legacyDir, "tw-config.json")
	if err := os.WriteFile(legacy, []byte(`{"routing":{"u1":true},"useProxies":false}`), 0o600); err != nil {
		t.Fatal(err)
	}

	twCfgMu.Lock()
	loadTwConfigLocked()
	twCfgMu.Unlock()

	if v, ok := twCfg.Routing["u1"]; !ok || !v {
		t.Fatalf("routing not loaded from migrated file: %+v", twCfg.Routing)
	}
	if twCfg.UseProxies == nil || *twCfg.UseProxies {
		t.Fatalf("useProxies not loaded from migrated file: %+v", twCfg.UseProxies)
	}
	if _, err := os.Stat(twConfigPath()); err != nil {
		t.Fatalf("top-level trae-config.json missing after migrate: %v", err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("legacy file should be renamed away, stat err=%v", err)
	}

	// 幂等：重置缓存重跑，迁移 no-op，数据仍可读。
	twCfg = twConfigData{}
	twCfgLoaded = false
	twCfgMu.Lock()
	loadTwConfigLocked()
	twCfgMu.Unlock()
	if _, ok := twCfg.Routing["u1"]; !ok {
		t.Fatalf("reload after migration lost routing table")
	}
}

// L1 命名口径(trae-config.json):顶层残留旧 TraeWork 线文件且子目录仍有现役
// 数据时,残留先归档(.bak-traeline)再搬迁现役数据;已迁移后重跑不得归档现役文件。
func TestLoadTwConfigArchivesLegacyLineFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)

	// 顶层残留旧线文件 + 子目录现役数据并存。
	top := filepath.Join(dir, "trae-config.json")
	if err := os.WriteFile(top, []byte(`{"useProxies":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	legacyDir := filepath.Join(dir, "traework")
	if err := os.MkdirAll(legacyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "tw-config.json"), []byte(`{"routing":{"u2":true}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	twCfg = twConfigData{}
	twCfgLoaded = false
	twCfgMu.Lock()
	loadTwConfigLocked()
	twCfgMu.Unlock()

	if v, ok := twCfg.Routing["u2"]; !ok || !v {
		t.Fatalf("current sub-dir data must win after archive+migrate: %+v", twCfg.Routing)
	}
	if _, err := os.Stat(top + ".bak-traeline"); err != nil {
		t.Fatalf("legacy line file not archived: %v", err)
	}

	// 重跑(已迁移):顶层现役文件不得被二次归档。
	twCfg = twConfigData{}
	twCfgLoaded = false
	twCfgMu.Lock()
	loadTwConfigLocked()
	twCfgMu.Unlock()
	if _, err := os.Stat(top); err != nil {
		t.Fatalf("current file must stay in place on reload: %v", err)
	}
	if v, ok := twCfg.Routing["u2"]; !ok || !v {
		t.Fatalf("reload lost routing after archive run")
	}
}
