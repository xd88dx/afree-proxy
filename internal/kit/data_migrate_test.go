package kit

import (
	"os"
	"path/filepath"
	"testing"
)

// MigrateDataFile 一次性搬迁语义（2026-12-02 L1）：旧存在+新不存在 → rename；
// 新已存在 → 不动旧文件（以新为准）；旧不存在 → no-op；幂等。
func TestMigrateDataFile(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "sub", "old-config.json")
	newPath := filepath.Join(dir, "new-config.json")
	if err := os.MkdirAll(filepath.Dir(oldPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldPath, []byte(`{"routing":{"u1":true}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	MigrateDataFile(oldPath, newPath)

	raw, err := os.ReadFile(newPath)
	if err != nil {
		t.Fatalf("new file missing after migrate: %v", err)
	}
	if string(raw) != `{"routing":{"u1":true}}` {
		t.Fatalf("content changed: %q", raw)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("old file should be renamed away, stat err=%v", err)
	}

	// 幂等：旧文件已不在，再跑 no-op 且不报错。
	MigrateDataFile(oldPath, newPath)

	// 新已存在：不动新文件。
	if err := os.WriteFile(oldPath, []byte(`{"stale":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	MigrateDataFile(oldPath, newPath)
	raw2, _ := os.ReadFile(newPath)
	if string(raw2) != `{"routing":{"u1":true}}` {
		t.Fatalf("existing new file must win: %q", raw2)
	}
}
