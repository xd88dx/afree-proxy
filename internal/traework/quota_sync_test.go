package traework

import (
	"path/filepath"
	"testing"

	"afree-proxy/internal/quotasync"

	twbridge "traework2api"
)

func withQuotaSyncSubsystem(t *testing.T, p *twbridge.Pool) {
	t.Helper()
	subMu.Lock()
	prev := sub
	sub = &Subsystem{Pool: p}
	subMu.Unlock()
	t.Cleanup(func() {
		subMu.Lock()
		sub = prev
		subMu.Unlock()
	})
}

func TestQuotaSyncTraeWorkRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := twbridge.PoolNew(filepath.Join(dir, "state.json"))
	p.Add(&twbridge.Auth{UID: "u1"})
	p.SetBalance("u1", twbridge.TWBalance{
		Unit: "credit", Remain: 100, Total: 200, ExpireCredits: 10,
	}, 12345)
	withQuotaSyncSubsystem(t, p)

	snaps := QuotaSyncSnapshots()
	if len(snaps) != 1 {
		t.Fatalf("snapshots=%d want 1", len(snaps))
	}
	if snaps[0].Identity == "u1" {
		t.Fatal("identity must not be the raw uid")
	}
	if snaps[0].Remaining == nil || *snaps[0].Remaining != 100 || *snaps[0].Allowance != 200 {
		t.Fatalf("snapshot=%+v", snaps[0])
	}

	p.SetBalance("u1", twbridge.TWBalance{Remain: 1}, 0)
	applied, skipped, ids := ApplyQuotaSnapshots(snaps)
	if applied != 1 || skipped != 0 || len(ids) != 1 {
		t.Fatalf("apply=%d skipped=%d ids=%v", applied, skipped, ids)
	}
	st, _ := p.Status("u1")
	if st.Credits != 100 || st.CreditsTotal != 200 || st.Expire != 12345 || st.ExpireCredits != 10 {
		t.Fatalf("status=%+v", st)
	}
}

func TestQuotaSyncTraeWorkSkipsUnknown(t *testing.T) {
	p := twbridge.PoolNew("")
	p.Add(&twbridge.Auth{UID: "known"})
	withQuotaSyncSubsystem(t, p)
	applied, skipped, ids := ApplyQuotaSnapshots([]quotasync.Snapshot{{
		Platform: quotasync.PlatformTraeWork,
		Identity: quotasync.Identity(quotasync.PlatformTraeWork, "missing"),
	}})
	if applied != 0 || skipped != 1 || len(ids) != 0 {
		t.Fatalf("apply=%d skipped=%d ids=%v", applied, skipped, ids)
	}
}
