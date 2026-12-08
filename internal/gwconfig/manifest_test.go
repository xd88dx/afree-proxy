package gwconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// manifestTestEntries 在临时 DATA_DIR 构造文件树并收集清单。
func manifestTestEntries(t *testing.T, layout map[string]string) map[string]ConfigManifestEntry {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range layout {
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(abs, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	t.Setenv("DATA_DIR", dir)
	out := map[string]ConfigManifestEntry{}
	for _, e := range CollectConfigManifestEntries() {
		out[e.File] = e
	}
	return out
}

// misakano 三平台配置态纳管：引擎 config.json 与 auths/ 凭据（平台子目录，须
// 显式登记）；afree 意志文件已迁顶层（traework-config.json 等，2026-12-02 L1
// 布局统一，wb 同款），由顶层 glob 收；运行态（state.json / usage.jsonl）不进。
func TestCollectConfigManifestMisakanoPlatforms(t *testing.T) {
	entries := manifestTestEntries(t, map[string]string{
		"traework-config.json":        `{"routing":{"u1":true}}`,
		"xhxwork-config.json":         `{"useProxies":true}`,
		"loomy-config.json":           `{"routing":{}}`,
		"traework/config.json":        `{"api_key":""}`,
		"traework/auths/u1.json":      `{"refreshToken":"r"}`,
		"traework/data/state.json":    `{"pool":"runtime"}`,
		"traework/usage.jsonl":        "{}\n",
		"xhxwork/config.json":         `{"api_key":""}`,
		"xhxwork/auths/u2.json":       `{}`,
		"loomy/config.json":           `{"strip_model_prefix":true}`,
		"loomy/auths/a.json":          `{}`,
		"freepi-config.json":          `{}`,
		"workbuddy/config.json":       `{}`,
		"workbuddy/model_limits.json": `{"version":1}`,
	})
	for _, want := range []string{
		filepath.FromSlash("traework-config.json"),
		filepath.FromSlash("xhxwork-config.json"),
		filepath.FromSlash("loomy-config.json"),
		filepath.FromSlash("traework/config.json"),
		filepath.FromSlash("traework/auths/u1.json"),
		filepath.FromSlash("xhxwork/config.json"),
		filepath.FromSlash("xhxwork/auths/u2.json"),
		filepath.FromSlash("loomy/config.json"),
		filepath.FromSlash("loomy/auths/a.json"),
		filepath.FromSlash("freepi-config.json"),
		filepath.FromSlash("workbuddy/model_limits.json"),
	} {
		if _, ok := entries[want]; !ok {
			t.Fatalf("manifest missing %q (got %d entries)", want, len(entries))
		}
	}
	for _, banned := range []string{
		filepath.FromSlash("traework/data/state.json"),
		filepath.FromSlash("traework/usage.jsonl"),
		// 旧 TraeWork 路径随 2026-11-30 换线移除，不得再登记。
		filepath.FromSlash("trae2api/config.json"),
	} {
		if _, ok := entries[banned]; ok {
			t.Fatalf("manifest must not contain %q", banned)
		}
	}
}

// 平台子目录缺文件（未装配/未登录）时静默跳过，不产生空条目也不报错。
func TestCollectConfigManifestMissingPlatformDirsSkipped(t *testing.T) {
	entries := manifestTestEntries(t, map[string]string{
		"zen-config.json": `{}`,
	})
	if _, ok := entries["zen-config.json"]; !ok {
		t.Fatalf("top-level glob entry missing")
	}
	if len(entries) != 1 {
		t.Fatalf("want only 1 entry, got %d: %+v", len(entries), entries)
	}
}

func resetManifestBaseline(t *testing.T) {
	t.Helper()
	ManifestMu.Lock()
	ManifestLastBody = ""
	ManifestMu.Unlock()
	t.Cleanup(func() {
		ManifestMu.Lock()
		ManifestLastBody = ""
		ManifestMu.Unlock()
	})
}

func readManifestFile(t *testing.T, path string) ConfigManifestFile {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var out ConfigManifestFile
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	return out
}

// 进程重启后 ManifestLastBody 为空，但现有 manifest 的 entries 未变：不得重写
// updatedAt（外部按文件/watch 判断配置变化时，重启不能算配置变更）。
func TestRebuildConfigManifestKeepsUpdatedAtAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	resetManifestBaseline(t)
	cfg := filepath.Join(dir, "zen-config.json")
	if err := os.WriteFile(cfg, []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	old := ConfigManifestFile{
		UpdatedAt: "2020-01-01T00:00:00Z",
		Entries:   CollectConfigManifestEntries(),
	}
	raw, err := json.MarshalIndent(old, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ConfigManifestPath(), raw, 0o600); err != nil {
		t.Fatal(err)
	}

	RebuildConfigManifest()

	got := readManifestFile(t, ConfigManifestPath())
	if got.UpdatedAt != old.UpdatedAt {
		t.Fatalf("restart rewrote updatedAt: got %q want %q", got.UpdatedAt, old.UpdatedAt)
	}
}

// 基线回填后配置真变了仍必须写盘：updatedAt 与对应条目哈希都要更新。
func TestRebuildConfigManifestWritesWhenEntriesChange(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	resetManifestBaseline(t)
	cfg := filepath.Join(dir, "zen-config.json")
	if err := os.WriteFile(cfg, []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	old := ConfigManifestFile{
		UpdatedAt: "2020-01-01T00:00:00Z",
		Entries:   CollectConfigManifestEntries(),
	}
	raw, err := json.MarshalIndent(old, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ConfigManifestPath(), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	RebuildConfigManifest() // 先回填基线，确认无变化不写
	if got := readManifestFile(t, ConfigManifestPath()); got.UpdatedAt != old.UpdatedAt {
		t.Fatalf("unchanged rebuild rewrote updatedAt: got %q", got.UpdatedAt)
	}

	if err := os.WriteFile(cfg, []byte(`{"a":2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	RebuildConfigManifest()

	got := readManifestFile(t, ConfigManifestPath())
	if got.UpdatedAt == old.UpdatedAt {
		t.Fatal("changed entries did not update updatedAt")
	}
	if len(got.Entries) != 1 || got.Entries[0].SHA256 == old.Entries[0].SHA256 {
		t.Fatalf("changed file hash not refreshed: %+v", got.Entries)
	}
}
