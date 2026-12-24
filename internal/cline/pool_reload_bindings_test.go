package cline

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReloadAccountBindings 绑定段热重载：改文件→重载→ProxyMain/Backup
// 生效；文件外账号不动、内存外账号不新增；损坏文件→error 且旧值不变。
func TestReloadAccountBindings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cline-config.json")
	oldPool, oldData := pool, DataPathOverride
	t.Cleanup(func() { pool, DataPathOverride = oldPool, oldData })
	DataPathOverride = path
	pool = &AccountPool{Accounts: []*Account{
		{AccountID: "a1", ProxyMain: "http://old:1"},
		{AccountID: "a2", ProxyMain: "http://keep:9"},
	}}

	body := `{"accounts":[{"accountId":"a1","proxyMain":"http://new:2","proxyBackup":"http://bak:3"},{"accountId":"ghost","proxyMain":"http://ghost:4"}]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := ReloadAccountBindings()
	if err != nil || n != 1 {
		t.Fatalf("reload: n=%d err=%v", n, err)
	}
	if pool.Accounts[0].ProxyMain != "http://new:2" || pool.Accounts[0].ProxyBackup != "http://bak:3" {
		t.Fatalf("bindings not reloaded: %+v", pool.Accounts[0])
	}
	if pool.Accounts[1].ProxyMain != "http://keep:9" {
		t.Fatalf("account absent from file must be untouched: %+v", pool.Accounts[1])
	}
	if len(pool.Accounts) != 2 {
		t.Fatalf("unknown account must not be added: %d", len(pool.Accounts))
	}

	if err := os.WriteFile(path, []byte(`{"accounts":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReloadAccountBindings(); err == nil {
		t.Fatal("corrupt file must error")
	}
	if pool.Accounts[0].ProxyMain != "http://new:2" {
		t.Fatalf("corrupt reload must keep old bindings: %+v", pool.Accounts[0])
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("corrupt file must not be quarantined/renamed: %v", err)
	}
}
