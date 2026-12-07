package xhxwork

import (
	"path/filepath"
	"testing"

	"afree-proxy/internal/quotasync"

	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

func withQuotaSyncSubsystem(t *testing.T, p *xhbridge.Pool) {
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

func TestQuotaSyncXhxWorkRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := xhbridge.PoolNew(filepath.Join(dir, "state.json"))
	a := &xhbridge.Auth{}
	a.UID = "u1"
	p.Add(a)
	p.SetBalance("u1", xhbridge.XHXBalance{Unit: "credit", Remain: 100, Total: 200}, 12345)
	p.SetExpireCredits("u1", 10)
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

	p.SetBalance("u1", xhbridge.XHXBalance{Remain: 1}, 0)
	applied, skipped, ids := ApplyQuotaSnapshots(snaps)
	if applied != 1 || skipped != 0 || len(ids) != 1 {
		t.Fatalf("apply=%d skipped=%d ids=%v", applied, skipped, ids)
	}
	st, _ := p.Status("u1")
	if st.Credits != 100 || st.CreditsTotal != 200 || st.Expire != 12345 || st.ExpireCredits != 10 {
		t.Fatalf("status=%+v", st)
	}
}

func TestQuotaSyncXhxWorkSkipsUnknown(t *testing.T) {
	p := xhbridge.PoolNew("")
	a := &xhbridge.Auth{}
	a.UID = "known"
	p.Add(a)
	withQuotaSyncSubsystem(t, p)
	applied, skipped, ids := ApplyQuotaSnapshots([]quotasync.Snapshot{{
		Platform: quotasync.PlatformXhxWork,
		Identity: quotasync.Identity(quotasync.PlatformXhxWork, "missing"),
	}})
	if applied != 0 || skipped != 1 || len(ids) != 0 {
		t.Fatalf("apply=%d skipped=%d ids=%v", applied, skipped, ids)
	}
}
