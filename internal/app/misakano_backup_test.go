package app

import (
	"os"
	"path/filepath"
	"testing"
)

// 备份必须带上引擎运行态：state.json（额度/冷却/签到）与 usage.jsonl（token/
// 最近使用）。此前只导出 config/auths/意志文件，迁移容器后这两类数据清零。
func TestMisakanoStateSnapshot(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state.json")
	usage := filepath.Join(dir, "usage.jsonl")
	if err := os.WriteFile(state, []byte(`{"accounts":{"u1":{"credits":9}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(usage, []byte("{\"uid\":\"u1\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := misakanoStateSnapshot(state, usage)
	if got == nil || len(got.State) == 0 || got.Usage == "" {
		t.Fatalf("snapshot missing state/usage: %+v", got)
	}
	if misakanoStateSnapshot(filepath.Join(dir, "none"), filepath.Join(dir, "none2")) != nil {
		t.Fatal("missing files must produce nil snapshot")
	}
}
