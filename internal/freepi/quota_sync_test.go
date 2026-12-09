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

// TestQuotaSyncFreePISlowTier 降级惩罚三态：true 设置、false 清除、缺省保留。
func TestQuotaSyncFreePISlowTier(t *testing.T) {
	const key = "sk-slow-tier"
	withQuotaSyncTestState(t, key)
	SetCredits(key, CreditStats{
		Remaining: 1333,
		Allowance: 1333,
		Slow:      &SlowTier{Until: "2026-12-15T17:53:55Z", Notice: "slow tier line"},
		MeAt:      time.Unix(1765000000, 0),
	})
	snaps := QuotaSyncSnapshots()
	if len(snaps) != 1 || snaps[0].SlowActive == nil || !*snaps[0].SlowActive {
		t.Fatalf("export must mark active penalty: %+v", snaps)
	}
	if snaps[0].SlowUntil != "2026-12-15T17:53:55Z" || snaps[0].SlowNotice != "slow tier line" {
		t.Fatalf("penalty fields lost: %+v", snaps[0])
	}

	// 副本：true → 设置并生效（路由按冷却跳过）。
	keyMu.Lock()
	usage = &usageData{Credits: map[string]CreditStats{key: {Handle: "local"}}}
	keyMu.Unlock()
	if applied, _, _ := ApplyQuotaSnapshots(snaps); applied != 1 {
		t.Fatalf("apply=%d want 1", applied)
	}
	if !SlowPenaltyActive(key) {
		t.Fatal("replica must apply the penalty")
	}
	keyMu.Lock()
	got := usage.Credits[key]
	keyMu.Unlock()
	if got.Slow == nil || got.Slow.Notice != "slow tier line" || got.Handle != "local" {
		t.Fatalf("penalty merge wrong: %+v", got)
	}

	// 缺省（旧主实例）= 未知：保留本地惩罚。
	noState := []quotasync.Snapshot{{
		Platform:  quotasync.PlatformFreePI,
		Identity:  quotasync.Identity(quotasync.PlatformFreePI, key),
		UpdatedAt: 1765000100,
	}}
	if applied, _, _ := ApplyQuotaSnapshots(noState); applied != 1 {
		t.Fatalf("apply=%d want 1", applied)
	}
	if !SlowPenaltyActive(key) {
		t.Fatal("absent slowActive must preserve the local penalty")
	}

	// false = 主实例确认解除：清除本地惩罚。
	cleared := false
	noPenalty := []quotasync.Snapshot{{
		Platform:   quotasync.PlatformFreePI,
		Identity:   quotasync.Identity(quotasync.PlatformFreePI, key),
		UpdatedAt:  1765000200,
		SlowActive: &cleared,
	}}
	if applied, _, _ := ApplyQuotaSnapshots(noPenalty); applied != 1 {
		t.Fatalf("apply=%d want 1", applied)
	}
	if SlowPenaltyActive(key) {
		t.Fatal("slowActive=false must clear the replica penalty")
	}
}
