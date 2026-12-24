package other

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReloadKeyBindings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".other-config.json")
	mu.Lock()
	savedCfg, savedPath := cfg, ConfigPath
	cfg = &Config{Platforms: []Platform{
		{Slug: "acme", Keys: []string{"k1"}, KeyBindings: map[string]Binding{"k1": {Main: "old-main"}}},
		{Slug: "keep", Keys: []string{"k2"}, KeyBindings: map[string]Binding{"k2": {Main: "keep-main"}}},
	}}
	ConfigPath = path
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		cfg, ConfigPath = savedCfg, savedPath
		mu.Unlock()
	})

	// 文件只有 acme（改绑定）+ 内存没有的 ghost（不新增）；keep 不在文件里不动。
	disk, _ := json.Marshal(Config{Platforms: []Platform{
		{Slug: "acme", KeyBindings: map[string]Binding{"k1": {Main: "new-main", Backup: "new-backup"}}},
		{Slug: "ghost", KeyBindings: map[string]Binding{"k9": {Main: "ghost-main"}}},
	}})
	if err := os.WriteFile(path, disk, 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := ReloadKeyBindings()
	if err != nil || n != 1 {
		t.Fatalf("reload n=%d err=%v", n, err)
	}
	if main, backup, bound := BindingOf(PlatformBySlug("acme"), "k1"); !bound || main != "new-main" || backup != "new-backup" {
		t.Fatalf("binding not reloaded: %q %q %v", main, backup, bound)
	}
	if main, _, _ := BindingOf(PlatformBySlug("keep"), "k2"); main != "keep-main" {
		t.Fatalf("platform absent from file must stay: %q", main)
	}
	if PlatformBySlug("ghost") != nil {
		t.Fatal("platform absent from memory must not be added")
	}

	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReloadKeyBindings(); err == nil {
		t.Fatal("corrupt file must error")
	}
	if main, _, _ := BindingOf(PlatformBySlug("acme"), "k1"); main != "new-main" {
		t.Fatalf("corrupt reload overwrote binding: %q", main)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "{broken" {
		t.Fatalf("reload must not write back, file=%q", raw)
	}
}
