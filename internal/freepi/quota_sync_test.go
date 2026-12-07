package freepi

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"afree-proxy/internal/quotasync"
)

func withQuotaSyncTestState(t *testing.T, keys ...string) {
	t.Helper()
	oldCfg := Get()
	oldPath := ConfigPath
	oldUsagePath := UsagePath
	ConfigPath = ""
	UsagePath = ""
	Set(&Config{Keys: keys})
	keyMu.Lock()
	oldUsage := usage
	usage = &usageData{}
	keyMu.Unlock()
	t.Cleanup(func() {
		keyMu.Lock()
		usage = oldUsage
		keyMu.Unlock()
		Set(oldCfg)
		ConfigPath = oldPath
		UsagePath = oldUsagePath
	})
}

func TestQuotaSyncFreePIRoundTrip(t *testing.T) {
	const key = "sk-live-secret"
	withQuotaSyncTestState(t, key)
	SetCredits(key, CreditStats{
		Remaining: 12000,
		Allowance: 15000,
		RefillAt:  "2026-12-08T00:00:00Z",
		Handle:    "source-handle",
		MeAt:      time.Unix(1765000000, 0),
	})

	snaps := QuotaSyncSnapshots()
	if len(snaps) != 1 {
		t.Fatalf("snapshots=%d want 1", len(snaps))
	}
	if snaps[0].Identity == key || strings.Contains(snaps[0].Identity, key) {
		t.Fatal("identity must not contain the raw key")
	}
	body, _ := json.Marshal(snaps)
	if strings.Contains(string(body), key) {
		t.Fatal("serialized snapshot must not contain the raw key")
	}

	// 模拟副本：本地只有同 key 的旧 handle，没有 credits。
	keyMu.Lock()
	usage = &usageData{Credits: map[string]CreditStats{key: {Handle: "local-handle"}}}
	keyMu.Unlock()
	applied, skipped, ids := ApplyQuotaSnapshots(snaps)
	if applied != 1 || skipped != 0 || len(ids) != 1 {
		t.Fatalf("apply=%d skipped=%d ids=%v", applied, skipped, ids)
	}
	got := usage.Credits[key]
	if got.Remaining != 12000 || got.Allowance != 15000 {
		t.Fatalf("credits not applied: %+v", got)
	}
	if got.Handle != "local-handle" {
		t.Fatalf("handle must be preserved, got %q", got.Handle)
	}
	if got.MeAt.Unix() != 1765000000 {
		t.Fatalf("meAt = %v", got.MeAt)
	}
}

func TestQuotaSyncFreePISkipsUnknown(t *testing.T) {
	withQuotaSyncTestState(t, "sk-known")
	applied, skipped, ids := ApplyQuotaSnapshots([]quotasync.Snapshot{{
		Platform: quotasync.PlatformFreePI,
		Identity: quotasync.Identity(quotasync.PlatformFreePI, "sk-unknown"),
	}})
	if applied != 0 || skipped != 1 || len(ids) != 0 {
		t.Fatalf("apply=%d skipped=%d ids=%v", applied, skipped, ids)
	}
}
