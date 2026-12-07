package loomy

import (
	"testing"

	"afree-proxy/internal/quotasync"

	lmbridge "github.com/misakano7545/loomy2api-panel"
)

func withQuotaSyncSubsystem(t *testing.T, a *lmbridge.Account) *Subsystem {
	t.Helper()
	t.Setenv("DATA_DIR", t.TempDir())
	p := lmbridge.PoolNew("")
	p.Add(a)
	s := &Subsystem{Pool: p}
	subMu.Lock()
	prev := sub
	sub = s
	subMu.Unlock()
	t.Cleanup(func() {
		subMu.Lock()
		sub = prev
		subMu.Unlock()
	})
	return s
}

func TestQuotaSyncLoomyRoundTrip(t *testing.T) {
	const name = "13800000000"
	a := &lmbridge.Account{Name: name, Enabled: true, Session: "sess", ExpireAt: 9999999999}
	a.SetQuota(&lmbridge.UpQuota{
		Balance:     ptrInt64(15000),
		Daily:       ptrInt64(5000),
		Available:   ptrInt64(20000),
		Permanent:   ptrInt64(15000),
		DailyQuota:  ptrInt64(5000),
		DailyUsed:   ptrInt64(100),
		CycleDate:   "2026-12-07",
		RefreshedAt: 1765000000,
	})
	withQuotaSyncSubsystem(t, a)

	snaps := QuotaSyncSnapshots()
	if len(snaps) != 1 {
		t.Fatalf("snapshots=%d want 1", len(snaps))
	}
	if snaps[0].Identity == name {
		t.Fatal("identity must not be the raw account name")
	}
	if snaps[0].Remaining == nil || *snaps[0].Remaining != 20000 {
		t.Fatalf("remaining=%v want 20000", snaps[0].Remaining)
	}

	// 模拟副本旧值：导入后应被主实例快照覆盖。
	a.SetQuota(&lmbridge.UpQuota{Balance: ptrInt64(1), RefreshedAt: 1})
	applied, skipped, failed, ids := ApplyQuotaSnapshots(snaps)
	if applied != 1 || skipped != 0 || failed != 0 || len(ids) != 1 {
		t.Fatalf("apply=%d skipped=%d failed=%d ids=%v", applied, skipped, failed, ids)
	}
	pub := a.Public()
	if got := int64OfAny(pub["balance"]); got != 15000 {
		t.Fatalf("balance=%d want 15000", got)
	}
	if got := int64OfAny(pub["available"]); got != 20000 {
		t.Fatalf("available=%d want 20000", got)
	}
	if got := int64OfAny(pub["quota_updated_at"]); got != 1765000000 {
		t.Fatalf("quotaAt=%d", got)
	}
}

func TestQuotaSyncLoomySkipsUnknown(t *testing.T) {
	a := &lmbridge.Account{Name: "known", Enabled: true}
	withQuotaSyncSubsystem(t, a)
	applied, skipped, failed, ids := ApplyQuotaSnapshots([]quotasync.Snapshot{{
		Platform: quotasync.PlatformLoomy,
		Identity: quotasync.Identity(quotasync.PlatformLoomy, "missing"),
	}})
	if applied != 0 || skipped != 1 || failed != 0 || len(ids) != 0 {
		t.Fatalf("apply=%d skipped=%d failed=%d ids=%v", applied, skipped, failed, ids)
	}
}

func ptrInt64(v int64) *int64 { return &v }
