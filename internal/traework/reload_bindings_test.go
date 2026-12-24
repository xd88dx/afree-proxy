package traework

import (
	"os"
	"path/filepath"
	"testing"
)

// 绑定段热重载：外部原子写 trae-config.json 后 ReloadBindings 生效
// （xconfig latch 须显式丢弃）；文件损坏返回 error 且旧绑定不变。
func TestReloadBindings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	twStore.Reload()
	t.Cleanup(func() { twStore.Reload() })

	path := filepath.Join(dir, "trae-config.json")
	if err := os.WriteFile(path, []byte(`{"bindings":{"u1":{"main":"http://new:2"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := ReloadBindings()
	if err != nil || n != 1 {
		t.Fatalf("reload: n=%d err=%v", n, err)
	}
	if got := TraeworkProxyBindingsSnapshot()["u1"].Main; got != "http://new:2" {
		t.Fatalf("new binding not effective: %q", got)
	}

	if err := os.WriteFile(path, []byte(`{broken`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReloadBindings(); err == nil {
		t.Fatal("corrupt file must error")
	}
	if got := TraeworkProxyBindingsSnapshot()["u1"].Main; got != "http://new:2" {
		t.Fatalf("corrupt reload must keep old bindings, got %q", got)
	}
}
