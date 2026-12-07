package exclusive

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/platform"
)

// 2026-12-07 独享平台判定：BACKUP_NODE=false（默认）为独享实例，列表内平台
// 正常；true 为备用实例，列表内平台完全隐藏。列表本身与实例角色无关。
func TestIsHiddenRespectsBackupNode(t *testing.T) {
	mu.Lock()
	items = map[string]bool{"zen": true, "other:foo": true}
	loaded = true
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		items = map[string]bool{}
		loaded = false
		mu.Unlock()
	})

	t.Setenv("BACKUP_NODE", "false")
	if IsHidden("zen") {
		t.Fatal("BACKUP_NODE=false must keep exclusive platforms available")
	}
	if !IsExclusive("zen") {
		t.Fatal("IsExclusive must be independent of the instance role")
	}

	t.Setenv("BACKUP_NODE", "true")
	if !IsHidden("zen") || !IsHidden("other:foo") {
		t.Fatal("BACKUP_NODE=true must hide exclusive platforms")
	}
	if IsHidden("cline") {
		t.Fatal("platforms not in the exclusive list must stay available")
	}
	if IsHidden("") {
		t.Fatal("empty platform must never be hidden")
	}
}

func TestSnapshotSorted(t *testing.T) {
	mu.Lock()
	items = map[string]bool{"zen": true, "cline": true}
	loaded = true
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		items = map[string]bool{}
		loaded = false
		mu.Unlock()
	})
	got := Snapshot()
	if len(got) != 2 || got[0] != "cline" || got[1] != "zen" {
		t.Fatalf("Snapshot = %v, want sorted [cline zen]", got)
	}
}

func TestSetRejectsUnknownPlatform(t *testing.T) {
	mu.Lock()
	loaded = true
	items = map[string]bool{}
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		items = map[string]bool{}
		loaded = false
		mu.Unlock()
	})
	if err := Set([]string{"definitely-not-a-platform"}); err == nil {
		t.Fatal("unknown platform must be rejected")
	} else if !IsUnknownPlatformError(err) {
		t.Fatalf("error type = %T, want unknownPlatformError", err)
	}
}

// TestSetPersistsAndDedupes 整表替换：去重、排序、写 afree-config.json，
// 并让 IsHidden 立即按新列表生效（实时，无需重启）。
func TestSetPersistsAndDedupes(t *testing.T) {
	oldPath := gwconfig.GlobalConfigPathOverride
	oldLoaded := gwconfig.GlobalCfgLoaded
	oldCfg := gwconfig.GlobalCfg
	oldDefault := platform.Default
	platform.Default = platform.NewRegistry()
	// 生产环境由装配根注册描述符；单测注册最小 fake 以验证键校验口径。
	platform.Default.Register(&platform.Descriptor{KindKey: "zen", BanKeyValid: true})
	platform.Default.Register(&platform.Descriptor{KindKey: "cline", BanKeyValid: true})
	gwconfig.GlobalConfigPathOverride = filepath.Join(t.TempDir(), "afree-config.json")
	gwconfig.GlobalCfgLoaded = false
	gwconfig.GlobalCfg = nil
	mu.Lock()
	items = map[string]bool{}
	loaded = false
	mu.Unlock()
	t.Cleanup(func() {
		gwconfig.GlobalConfigPathOverride = oldPath
		gwconfig.GlobalCfgLoaded = oldLoaded
		gwconfig.GlobalCfg = oldCfg
		platform.Default = oldDefault
		mu.Lock()
		items = map[string]bool{}
		loaded = false
		mu.Unlock()
	})

	t.Setenv("BACKUP_NODE", "true")
	if err := Set([]string{"zen", "zen", " cline "}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got := Snapshot()
	if len(got) != 2 || got[0] != "cline" || got[1] != "zen" {
		t.Fatalf("Snapshot = %v, want [cline zen]", got)
	}
	if !IsHidden("zen") || IsHidden("freepi") {
		t.Fatal("new list must take effect immediately for IsHidden")
	}
	raw, err := os.ReadFile(gwconfig.GlobalConfigPath())
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var file struct {
		ExclusivePlatforms []string `json:"exclusivePlatforms"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode config: %v", err)
	}
	if len(file.ExclusivePlatforms) != 2 || file.ExclusivePlatforms[0] != "cline" {
		t.Fatalf("persisted = %v, want [cline zen]", file.ExclusivePlatforms)
	}
}
