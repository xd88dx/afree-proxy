package app

import (
	"testing"
	"time"

	"afree-proxy/internal/quotasync"

	wbbridge "github.com/misakano7545/workbuddy2api-panel"
)

func TestQuotaSyncWorkBuddyRoundTrip(t *testing.T) {
	p := wbbridge.PoolNew("")
	p.Add(&wbbridge.Auth{UID: "u1", Nickname: "n1"})
	expireAt := time.Now().Add(24 * time.Hour)
	p.SetCreditsSnapshot("u1", wbbridge.PoolCreditsSnapshot{
		Remain:            100,
		Total:             200,
		Expiring:          30,
		EarliestAt:        expireAt,
		EarliestRemaining: 30,
		ExpiryBuckets: []wbbridge.PoolExpiryBucket{{
			Date: expireAt.Format("2006-01-02"), ExpireAt: expireAt, Remain: 30,
		}},
	})
	saved := *workbuddySub
	*workbuddySub = &workbuddySubsystem{Pool: p}
	t.Cleanup(func() {
		*workbuddySub = saved
		p.Close()
	})

	snaps := workbuddyQuotaSnapshots()
	if len(snaps) != 1 {
		t.Fatalf("snapshots=%d want 1", len(snaps))
	}
	if snaps[0].Identity == "u1" {
		t.Fatal("identity must not be the raw uid")
	}
	if snaps[0].Remaining == nil || *snaps[0].Remaining != 100 || *snaps[0].Allowance != 200 {
		t.Fatalf("snapshot=%+v", snaps[0])
	}
	if len(snaps[0].ExpiryBuckets) != 1 || snaps[0].ExpiryBuckets[0].Remain != 30 {
		t.Fatalf("buckets=%+v", snaps[0].ExpiryBuckets)
	}

	p.SetCreditsSnapshot("u1", wbbridge.PoolCreditsSnapshot{Remain: 1})
	applied, skipped, ids := applyWorkbuddyQuotaSnapshots(snaps)
	if applied != 1 || skipped != 0 || len(ids) != 1 {
		t.Fatalf("apply=%d skipped=%d ids=%v", applied, skipped, ids)
	}
	st, ok := p.Status("u1")
	if !ok {
		t.Fatal("status missing")
	}
	if st.Credits != 100 || st.CreditsTotal != 200 || st.CreditsExpiring != 30 {
		t.Fatalf("status=%+v", st)
	}
	if len(st.CreditsExpiryBuckets) != 1 || st.CreditsExpiryBuckets[0].Remain != 30 {
		t.Fatalf("buckets=%+v", st.CreditsExpiryBuckets)
	}
}

func TestQuotaSyncWorkBuddySkipsUnknown(t *testing.T) {
	p := wbbridge.PoolNew("")
	p.Add(&wbbridge.Auth{UID: "known"})
	saved := *workbuddySub
	*workbuddySub = &workbuddySubsystem{Pool: p}
	t.Cleanup(func() {
		*workbuddySub = saved
		p.Close()
	})
	applied, skipped, ids := applyWorkbuddyQuotaSnapshots([]quotasync.Snapshot{{
		Platform: quotasync.PlatformWorkBuddy,
		Identity: quotasync.Identity(quotasync.PlatformWorkBuddy, "missing"),
	}})
	if applied != 0 || skipped != 1 || len(ids) != 0 {
		t.Fatalf("apply=%d skipped=%d ids=%v", applied, skipped, ids)
	}
}
