package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"afree-proxy/internal/backup"
	"afree-proxy/internal/loomy"
)

// 回归：备份导入直接写 loomy-config.json，但引擎的 lmCfgLoaded 是一次性
// latch；不重置会让内存保留导入前的 routing，表现为账号 routable=false、
// /v1/models 里该平台整段消失（2026-12-03 容器实测发现）。
func TestMisakanoImportReloadsRoutingMemory(t *testing.T) {
	t.Setenv("DATA_DIR", testDataDir(t))

	// 先让引擎读到一份 routing=false 的旧配置（模拟导入前状态）。
	if err := os.MkdirAll(filepath.Dir(loomy.XConfigPath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loomy.XConfigPath(), []byte(`{"routing":{"acctA":false}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loomy.ReloadXConfig()
	if loomy.RoutingEnabled("acctA") {
		t.Fatal("precondition: acctA should be disabled before import")
	}

	// 导入一份 routing=true 的 loomy 段。
	cfg := backup.ConfigBackup{
		KeepEnabled:  map[string]bool{"loomy": true},
		LoomyXConfig: json.RawMessage(`{"routing":{"acctA":true}}`),
	}
	imported := map[string]int{}
	importMisakanoAccounts(&cfg, imported, true)

	if !loomy.RoutingEnabled("acctA") {
		t.Fatal("after import, in-memory routing still disabled — ReloadXConfig not wired")
	}
}
