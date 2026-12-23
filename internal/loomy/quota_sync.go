package loomy

// quota_sync.go —— Loomy 额度快照的导出/导入（ONLY_ROUTER 副本专用）。
//
// 只写账号额度字段与 auths/state 落盘；不调上游、不刷新 session。账号身份用
// 名称的 sha256（quotasync.Identity），导出端不吐手机号/登录名。

import (
	"sync"

	"afree-proxy/internal/quotasync"

	lmbridge "github.com/misakano7545/loomy2api-panel"
)

// quotaApplyMu 串行化额度写回：周期刷新与同步导入可能同时改同一账号的
// auths/*.json，避免后写覆盖先写。
var quotaApplyMu sync.Mutex

// QuotaSyncSnapshots 导出当前账号池的额度快照。
func QuotaSyncSnapshots() []quotasync.Snapshot {
	s := Current()
	if s == nil || s.Pool == nil {
		return nil
	}
	accounts := s.Pool.All()
	out := make([]quotasync.Snapshot, 0, len(accounts))
	for _, a := range accounts {
		pub := a.Public()
		snap := quotasync.Snapshot{
			Platform:   quotasync.PlatformLoomy,
			Identity:   quotasync.Identity(quotasync.PlatformLoomy, a.Name),
			UpdatedAt:  int64OfAny(pub["quota_updated_at"]),
			Balance:    ptrOfAny(pub["balance"]),
			Daily:      ptrOfAny(pub["daily_balance"]),
			Remaining:  a.AvailablePoints(),
			Permanent:  ptrOfAny(pub["permanent"]),
			DailyQuota: ptrOfAny(pub["daily_quota"]),
			DailyUsed:  ptrOfAny(pub["daily_used"]),
			CycleDate:  strOfAny(pub["daily_cycle_date"]),
		}
		out = append(out, snap)
	}
	return out
}

// ApplyQuotaSnapshots 把主实例快照写回本地账号额度。返回 applied/skipped/
// failed（skipped = 本地没有该账号，failed = 落盘失败）与成功应用的 identity。
// nil 字段保留原值。额度与本地现值完全一致（只有 UpdatedAt 先进）时只认
// applied 推进 seen 水位、不落盘：副本每 10 分钟被推一次相同快照时，
// 无条件 SaveAccount+Flush 会让本地 auths/state 每轮改指纹（2026-12-24）。
func ApplyQuotaSnapshots(items []quotasync.Snapshot) (applied, skipped, failed int, appliedIDs []string) {
	s := Current()
	if s == nil || s.Pool == nil {
		return 0, len(items), 0, nil
	}
	nameByID := make(map[string]string, len(items))
	for _, a := range s.Pool.All() {
		nameByID[quotasync.Identity(quotasync.PlatformLoomy, a.Name)] = a.Name
	}
	quotaApplyMu.Lock()
	defer quotaApplyMu.Unlock()
	flushed := false
	for _, it := range items {
		name, ok := nameByID[it.Identity]
		if !ok {
			skipped++
			continue
		}
		a := s.Pool.Get(name)
		if a == nil {
			skipped++
			continue
		}
		pub := a.Public()
		q := &lmbridge.UpQuota{
			Balance:     ptrOr(it.Balance, pub["balance"]),
			Daily:       ptrOr(it.Daily, pub["daily_balance"]),
			Available:   ptrOr(it.Remaining, pub["available"]),
			Permanent:   ptrOr(it.Permanent, pub["permanent"]),
			DailyQuota:  ptrOr(it.DailyQuota, pub["daily_quota"]),
			DailyUsed:   ptrOr(it.DailyUsed, pub["daily_used"]),
			CycleDate:   strOr(it.CycleDate, pub["daily_cycle_date"]),
			RefreshedAt: int64Or(it.UpdatedAt, pub["quota_updated_at"]),
		}
		if !quotaChanged(a, q) {
			a.SetQuota(q)
			appliedIDs = append(appliedIDs, it.Identity)
			applied++
			continue
		}
		a.SetQuota(q)
		if err := lmbridge.PoolSaveAccount(authsDir(), a); err != nil {
			failed++
			continue
		}
		appliedIDs = append(appliedIDs, it.Identity)
		applied++
		flushed = true
	}
	if flushed {
		s.Pool.Flush()
	}
	return applied, skipped, failed, appliedIDs
}

func ptrOr(in *int64, fallback any) *int64 {
	if in != nil {
		return in
	}
	return ptrOfAny(fallback)
}

func ptrOfAny(v any) *int64 {
	if n, ok := v.(int64); ok {
		return &n
	}
	return nil
}

func int64OfAny(v any) int64 {
	if n, ok := v.(int64); ok {
		return n
	}
	return 0
}

func int64Or(in int64, fallback any) int64 {
	if in > 0 {
		return in
	}
	return int64OfAny(fallback)
}

func strOfAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func strOr(in string, fallback any) string {
	if in != "" {
		return in
	}
	return strOfAny(fallback)
}
