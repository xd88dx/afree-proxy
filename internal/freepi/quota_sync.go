package freepi

// quota_sync.go —— FreePI credits 快照的导出/导入（ONLY_ROUTER 副本专用）。
//
// 身份键用 key 明文的 sha256（quotasync.Identity），导出端不吐明文 key；
// 导入端按本地 key 池重算哈希匹配。只写 credits 痕迹，不刷 JWT、不调上游。

import (
	"time"

	"afree-proxy/internal/quotasync"
)

// QuotaSyncSnapshots 导出当前池内已查询过的 key credits 快照。
func QuotaSyncSnapshots() []quotasync.Snapshot {
	c := Get()
	keyMu.Lock()
	defer keyMu.Unlock()
	out := make([]quotasync.Snapshot, 0, len(c.Keys))
	for _, key := range c.Keys {
		cr, ok := usage.Credits[key]
		if !ok {
			continue
		}
		remaining, allowance := cr.Remaining, cr.Allowance
		updated := int64(0)
		if !cr.MeAt.IsZero() {
			updated = cr.MeAt.Unix()
		}
		out = append(out, quotasync.Snapshot{
			Platform:  quotasync.PlatformFreePI,
			Identity:  quotasync.Identity(quotasync.PlatformFreePI, key),
			UpdatedAt: updated,
			Remaining: &remaining,
			Allowance: &allowance,
			RefillAt:  cr.RefillAt,
		})
	}
	return out
}

// ApplyQuotaSnapshots 把主实例快照写回本地 key 的 credits 痕迹。
// 返回 applied/skipped（skipped = 本地没有该 key）与成功应用的 identity。
// Handle 不被覆盖。
func ApplyQuotaSnapshots(items []quotasync.Snapshot) (applied, skipped int, appliedIDs []string) {
	c := Get()
	keyByID := make(map[string]string, len(c.Keys))
	for _, key := range c.Keys {
		keyByID[quotasync.Identity(quotasync.PlatformFreePI, key)] = key
	}
	keyMu.Lock()
	if usage.Credits == nil {
		usage.Credits = map[string]CreditStats{}
	}
	for _, it := range items {
		key, ok := keyByID[it.Identity]
		if !ok {
			skipped++
			continue
		}
		cur := usage.Credits[key]
		if it.Remaining != nil {
			cur.Remaining = *it.Remaining
		}
		if it.Allowance != nil {
			cur.Allowance = *it.Allowance
		}
		if it.RefillAt != "" {
			cur.RefillAt = it.RefillAt
		}
		if it.UpdatedAt > 0 {
			cur.MeAt = time.Unix(it.UpdatedAt, 0)
		}
		usage.Credits[key] = cur
		appliedIDs = append(appliedIDs, it.Identity)
		applied++
	}
	keyMu.Unlock()
	if applied > 0 {
		markTokensDirty()
	}
	return applied, skipped, appliedIDs
}
