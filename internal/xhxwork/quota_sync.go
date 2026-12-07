package xhxwork

// quota_sync.go —— XhxWork 余额快照导出/导入（ONLY_ROUTER 副本专用）。
// 只写池内 Balance/expire，不碰 token/签到/冷却；SetBalance/SetExpireCredits
// 各自同步落盘。

import (
	"time"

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
			Remaining:     int64Ptr(st.Credits),
			Allowance:     int64Ptr(st.CreditsTotal),
			Unit:          st.CreditUnit,
			Expire:        int64PtrNonZero(st.Expire),
			ExpireCredits: int64PtrNonZero(st.ExpireCredits),
			UsedUSD:       float64Ptr(st.UsedUSD),
			LimitUSD:      float64Ptr(st.LimitUSD),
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
			Unit:     strOr(it.Unit, st.CreditUnit),
			Remain:   int64Or(it.Remaining, 0),
			Total:    int64Or(it.Allowance, 0),
			UsedUSD:  float64Or(it.UsedUSD, 0),
			LimitUSD: float64Or(it.LimitUSD, 0),
		}, int64Or(it.Expire, 0))
		s.Pool.SetExpireCredits(uid, int64Or(it.ExpireCredits, 0))
		appliedIDs = append(appliedIDs, it.Identity)
		applied++
	}
	return applied, skipped, appliedIDs
}

func int64Ptr(v int64) *int64 { return &v }

func int64PtrNonZero(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}

func float64Ptr(v float64) *float64 { return &v }

func int64Or(in *int64, fallback int64) int64 {
	if in != nil {
		return *in
	}
	return fallback
}

func float64Or(in *float64, fallback float64) float64 {
	if in != nil {
		return *in
	}
	return fallback
}

func strOr(in, fallback string) string {
	if in != "" {
		return in
	}
	return fallback
}
