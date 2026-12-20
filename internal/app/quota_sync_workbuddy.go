package app

// quota_sync_workbuddy.go —— WorkBuddy 额度快照导出/导入（app 层持有
// workbuddySub，域包不感知跨实例同步）。
//
// 只写池内 credits/到期批次，不碰 token/会话/冷却；导入后 Flush 落 state。

import (
	"time"

	"afree-proxy/internal/kit"
	"afree-proxy/internal/quotasync"

	wbbridge "github.com/misakano7545/workbuddy2api-panel"
)

func workbuddyQuotaSnapshots() []quotasync.Snapshot {
	sub := *workbuddySub
	if sub == nil || sub.Pool == nil {
		return nil
	}
	list := sub.Pool.List()
	out := make([]quotasync.Snapshot, 0, len(list))
	for _, st := range list {
		snap := quotasync.Snapshot{
			Platform: quotasync.PlatformWorkBuddy,
			Identity: quotasync.Identity(quotasync.PlatformWorkBuddy, st.UID),
			// UpdatedAt=0：池内无观测时刻字段（CreditsEarliestExpiry 是
			// 到期时刻不是观测时刻），导出时刻冒充会架空 stale 防回放
			// （2026-12-11 审计 V4）——0 走既有「不参与 stale」语义。
			UpdatedAt:         0,
			Remaining:         kit.Int64Ptr(st.Credits),
			Allowance:         kit.Int64Ptr(st.CreditsTotal),
			Expiring:          kit.Int64Ptr(st.CreditsExpiring),
			EarliestRemaining: kit.Int64Ptr(st.CreditsEarliestRemaining),
		}
		if !st.CreditsEarliestExpiry.IsZero() {
			snap.EarliestAt = st.CreditsEarliestExpiry.Format(time.RFC3339)
		}
		for _, b := range st.CreditsExpiryBuckets {
			snap.ExpiryBuckets = append(snap.ExpiryBuckets, quotasync.ExpiryBucket{
				Date:      b.Date,
				ExpireAt:  formatUnixTime(b.ExpireAt),
				Remain:    b.Remain,
				Estimated: b.Estimated,
			})
		}
		out = append(out, snap)
	}
	return out
}

func applyWorkbuddyQuotaSnapshots(items []quotasync.Snapshot) (applied, skipped int, appliedIDs []string) {
	sub := *workbuddySub
	if sub == nil || sub.Pool == nil {
		return 0, len(items), nil
	}
	byID := make(map[string]string, len(items))
	for _, st := range sub.Pool.List() {
		byID[quotasync.Identity(quotasync.PlatformWorkBuddy, st.UID)] = st.UID
	}
	for _, it := range items {
		uid, ok := byID[it.Identity]
		if !ok {
			skipped++
			continue
		}
		st, ok := sub.Pool.Status(uid)
		if !ok {
			skipped++
			continue
		}
		// nil 字段 = 对端未知，保留本地现值（quotasync 协议契约），不能写 0。
		buckets := toWorkbuddyBuckets(it.ExpiryBuckets)
		if it.ExpiryBuckets == nil {
			buckets = statusBuckets(st.CreditsExpiryBuckets)
		}
		cs := wbbridge.PoolCreditsSnapshot{
			Remain:            kit.Int64Or(it.Remaining, st.CreditsRaw),
			Total:             kit.Int64Or(it.Allowance, st.CreditsTotal),
			Expiring:          kit.Int64Or(it.Expiring, st.CreditsExpiring),
			EarliestAt:        parseUnixOrTime(it.EarliestAt, st.CreditsEarliestExpiry),
			EarliestRemaining: kit.Int64Or(it.EarliestRemaining, st.CreditsEarliestRemaining),
			ExpiryBuckets:     buckets,
		}
		sub.Pool.SetCreditsSnapshot(uid, cs)
		appliedIDs = append(appliedIDs, it.Identity)
		applied++
	}
	if applied > 0 {
		sub.Pool.Flush()
	}
	return applied, skipped, appliedIDs
}

func toWorkbuddyBuckets(in []quotasync.ExpiryBucket) []wbbridge.PoolExpiryBucket {
	out := make([]wbbridge.PoolExpiryBucket, 0, len(in))
	for _, b := range in {
		out = append(out, wbbridge.PoolExpiryBucket{
			Date:      b.Date,
			ExpireAt:  parseUnixOrTime(b.ExpireAt, time.Time{}),
			Remain:    b.Remain,
			Estimated: b.Estimated,
		})
	}
	return out
}

// statusBuckets 把池内现值批次转回导入结构（对端未提供 buckets 时保留本地）。
func statusBuckets(in []wbbridge.PoolExpiryBucket) []wbbridge.PoolExpiryBucket {
	if len(in) == 0 {
		return nil
	}
	return append([]wbbridge.PoolExpiryBucket(nil), in...)
}

func formatUnixTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func parseUnixOrTime(s string, fallback time.Time) time.Time {
	if s == "" {
		return fallback
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return fallback
	}
	return t
}
