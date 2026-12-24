package workbuddy

import (
	"os"
	"path/filepath"
	"testing"
)

// 绑定段热重载：外部原子写 wkbd-config.json 后 ReloadProxyBindings 生效；
// 文件损坏返回 error 且旧绑定不变。
func TestReloadProxyBindings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wkbd-config.json")
	savedOverride := WkbdConfigPathOverride
	savedCfg, savedLoaded := WkbdCfg, WkbdCfgLoaded
	savedBindings, savedWbLoaded := WbProxyBindings, WbProxyLoaded
	t.Cleanup(func() {
		WkbdConfigPathOverride = savedOverride
		WkbdCfg, WkbdCfgLoaded = savedCfg, savedLoaded
		WbProxyBindings, WbProxyLoaded = savedBindings, savedWbLoaded
	})
	WkbdConfigPathOverride = path
	WkbdCfg, WkbdCfgLoaded = nil, false
	WbProxyBindings = map[string]WorkbuddyProxyBinding{"u1": {Main: "http://old:1"}}
	WbProxyLoaded = true

	if err := os.WriteFile(path, []byte(`{"bindings":{"u1":{"main":"http://new:2"},"u2":{"main":"http://n2:3"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := ReloadProxyBindings()
	if err != nil || n != 2 {
		t.Fatalf("reload: n=%d err=%v", n, err)
	}
	if got := WbProxyBindings["u1"].Main; got != "http://new:2" {
		t.Fatalf("new binding not effective: %q", got)
	}

	if err := os.WriteFile(path, []byte(`{broken`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReloadProxyBindings(); err == nil {
		t.Fatal("corrupt file must error")
	}
	if got := WbProxyBindings["u1"].Main; got != "http://new:2" {
		t.Fatalf("corrupt reload must keep old bindings, got %q", got)
	}
}
