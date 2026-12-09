package xhxwork

// quota_sync.go —— XhxWork 余额快照导出/导入（ONLY_ROUTER 副本专用）。
// 只写池内 Balance/expire，不碰 token/签到/冷却；SetBalance/SetExpireCredits
// 各自同步落盘。

import (
	"time"

	"afree-proxy/internal/kit"
	"afree-proxy/internal/quotasync"

	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

func QuotaSyncSnapshots() []quotasync.Snapshot {
	s := Current()
	if s == nil || s.Pool == nil {
		return nil
	}
	list := s.Pool.List()
	out := make([]quotasync.Snapshot, 0, len(list))
	now := time.Now().UnixMilli()
	for _, st := range list {
		out = append(out, quotasync.Snapshot{
			Platform:      quotasync.PlatformXhxWork,
			Identity:      quotasync.Identity(quotasync.PlatformXhxWork, st.UID),
			UpdatedAt:     now,
			Remaining:     kit.Int64Ptr(st.Credits),
			Allowance:     kit.Int64Ptr(st.CreditsTotal),
			Unit:          st.CreditUnit,
			Expire:        kit.Int64PtrNonZero(st.Expire),
			ExpireCredits: kit.Int64PtrNonZero(st.ExpireCredits),
			UsedUSD:       kit.Float64Ptr(st.UsedUSD),
			LimitUSD:      kit.Float64Ptr(st.LimitUSD),
		})
	}
	return out
}

func ApplyQuotaSnapshots(items []quotasync.Snapshot) (applied, skipped int, appliedIDs []string) {
	s := Current()
	if s == nil || s.Pool == nil {
		return 0, len(items), nil
	}
	byID := make(map[string]string, len(items))
	for _, st := range s.Pool.List() {
		byID[quotasync.Identity(quotasync.PlatformXhxWork, st.UID)] = st.UID
	}
	for _, it := range items {
		uid, ok := byID[it.Identity]
		if !ok {
			skipped++
			continue
		}
		st, ok := s.Pool.Status(uid)
		if !ok {
			skipped++
			continue
		}
		s.Pool.SetBalance(uid, xhbridge.XHXBalance{
			Unit:     kit.StrOr(it.Unit, st.CreditUnit),
			Remain:   kit.Int64Or(it.Remaining, 0),
			Total:    kit.Int64Or(it.Allowance, 0),
			UsedUSD:  kit.Float64Or(it.UsedUSD, 0),
			LimitUSD: kit.Float64Or(it.LimitUSD, 0),
		}, kit.Int64Or(it.Expire, 0))
		s.Pool.SetExpireCredits(uid, kit.Int64Or(it.ExpireCredits, 0))
		appliedIDs = append(appliedIDs, it.Identity)
		applied++
	}
	return applied, skipped, appliedIDs
}
