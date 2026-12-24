package zen

import (
	"os"
	"path/filepath"
	"testing"

	"afree-proxy/internal/exitpool"
)

// TestReloadKeyBindings 绑定段热重载：改文件→重载→新绑定生效；损坏文件→
// error 且旧绑定不变、不隔离改名。
func TestReloadKeyBindings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "zen-config.json")
	oldPath, oldCfg := zenConfigPathOverride, ZenConfig
	oldEgress, oldLoaded := EgressBindings, EgressLoaded
	t.Cleanup(func() {
		zenConfigPathOverride = oldPath
		zenConfigMu.Lock()
		ZenConfig = oldCfg
		zenConfigMu.Unlock()
		EgressMu.Lock()
		EgressBindings, EgressLoaded = oldEgress, oldLoaded
		EgressMu.Unlock()
	})
	zenConfigPathOverride = path
	zenConfigMu.Lock()
	ZenConfig = &ZenConfigData{
		Keys:        []string{"k1"},
		KeyBindings: map[string]exitpool.Binding{"k1": {Main: "http://old:1"}},
	}
	zenConfigMu.Unlock()

	if err := os.WriteFile(path, []byte(`{"keys":["k1"],"keyBindings":{"k1":{"main":"http://new:2","backup":"http://bak:3"}},"egressBindings":{"abc":{"proxy":"http://eg:4"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := ReloadKeyBindings()
	if err != nil || n != 1 {
		t.Fatalf("reload: n=%d err=%v", n, err)
	}
	if got := GetZenConfig().KeyBindings["k1"]; got.Main != "http://new:2" || got.Backup != "http://bak:3" {
		t.Fatalf("bindings not reloaded: %+v", got)
	}
	EgressMu.Lock()
	eg := EgressBindings["abc"].Proxy
	EgressMu.Unlock()
	if eg != "http://eg:4" {
		t.Fatalf("egress bindings not reloaded: %q", eg)
	}

	if err := os.WriteFile(path, []byte(`{"keyBindings":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReloadKeyBindings(); err == nil {
		t.Fatal("corrupt file must error")
	}
	if got := GetZenConfig().KeyBindings["k1"]; got.Main != "http://new:2" {
		t.Fatalf("corrupt reload must keep old bindings: %+v", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("corrupt file must not be quarantined/renamed: %v", err)
	}
}
