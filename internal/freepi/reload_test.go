package freepi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReloadKeyBindings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "freepi-config.json")
	mu.Lock()
	savedCfg, savedPath := cfg, ConfigPath
	cfg = &Config{Keys: []string{"k1"}, KeyBindings: map[string]Binding{"k1": {Main: "old-main"}}}
	ConfigPath = path
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		cfg, ConfigPath = savedCfg, savedPath
		mu.Unlock()
	})

	disk, _ := json.Marshal(Config{Keys: []string{"k1"}, KeyBindings: map[string]Binding{
		"k1": {Main: "new-main", Backup: "new-backup"},
	}})
	if err := os.WriteFile(path, disk, 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := ReloadKeyBindings()
	if err != nil || n != 1 {
		t.Fatalf("reload n=%d err=%v", n, err)
	}
	if main, backup, bound := BindingOf("k1"); !bound || main != "new-main" || backup != "new-backup" {
		t.Fatalf("binding not reloaded: %q %q %v", main, backup, bound)
	}

	// 损坏文件：error 且旧值不变、不回写落盘（文件内容保持损坏原样）。
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReloadKeyBindings(); err == nil {
		t.Fatal("corrupt file must error")
	}
	if main, _, _ := BindingOf("k1"); main != "new-main" {
		t.Fatalf("corrupt reload overwrote binding: %q", main)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "{broken" {
		t.Fatalf("reload must not write back, file=%q", raw)
	}
}
