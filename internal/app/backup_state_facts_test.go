package app

import (
	"afree-proxy/internal/backup"
	"encoding/json"
	"strings"
	"testing"
)

// backup.MergeStateFactsJSON 五平台 state 快照的账号事实合并（2026-11-03 三层口径）：
//   - cool（冷却表）= 账号事实，备份携带即整体替换；
//   - keyTokens = 本机统计，永远保留本机值。
func TestMergeStateFactsJSON(t *testing.T) {
	t.Run("flat shape", func(t *testing.T) {
		local := json.RawMessage(`{"cool":{"k1":"2026-01-01T00:00:00Z"},"keyTokens":{"k1":{"Today":9}}}`)
		bk := json.RawMessage(`{"cool":{"k2":"2026-02-02T00:00:00Z"},"keyTokens":{"k1":{"Today":100}}}`)
		merged, err := backup.MergeStateFactsJSON(local, bk)
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			Cool      map[string]string `json:"cool"`
			KeyTokens map[string]struct {
				Today int64 `json:"Today"`
			} `json:"keyTokens"`
		}
		if err := json.Unmarshal(merged, &m); err != nil {
			t.Fatal(err)
		}
		if _, ok := m.Cool["k2"]; !ok {
			t.Fatalf("backup cool must replace local: %v", m.Cool)
		}
		if m.KeyTokens["k1"].Today != 9 {
			t.Fatalf("local keyTokens must be kept: %+v", m.KeyTokens)
		}
	})

	t.Run("backup without cool keeps local", func(t *testing.T) {
		local := json.RawMessage(`{"cool":{"k1":"2026-01-01T00:00:00Z"}}`)
		bk := json.RawMessage(`{}`)
		merged, err := backup.MergeStateFactsJSON(local, bk)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(merged), "k1") {
			t.Fatalf("absent cool in backup must keep local: %s", merged)
		}
	})

	t.Run("nested shape (other real form)", func(t *testing.T) {
		local := json.RawMessage(`{"platforms":{"sub1":{"cool":{"k1":"2026-01-01T00:00:00Z"},"keyTokens":{"k1":{"Today":9}}},"sub2":{"cool":{"k9":"2026-01-01T00:00:00Z"}}}}`)
		bk := json.RawMessage(`{"platforms":{"sub1":{"cool":{"k2":"2026-02-02T00:00:00Z"},"keyTokens":{"k1":{"Today":100}}}}}`)
		merged, err := backup.MergeStateFactsNestedJSON(local, bk, "platforms", "cool")
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			Platforms map[string]struct {
				Cool      map[string]string `json:"cool"`
				KeyTokens map[string]struct {
					Today int64 `json:"Today"`
				} `json:"keyTokens"`
			} `json:"platforms"`
		}
		if err := json.Unmarshal(merged, &m); err != nil {
			t.Fatal(err)
		}
		if _, ok := m.Platforms["sub1"].Cool["k2"]; !ok {
			t.Fatalf("nested cool must be replaced: %+v", m.Platforms["sub1"].Cool)
		}
		if m.Platforms["sub1"].KeyTokens["k1"].Today != 9 {
			t.Fatalf("local keyTokens must be kept: %+v", m.Platforms["sub1"].KeyTokens)
		}
		if _, ok := m.Platforms["sub2"].Cool["k9"]; !ok {
			t.Fatalf("slug absent from backup must be kept: %+v", m.Platforms)
		}
	})
}
