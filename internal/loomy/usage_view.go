package loomy

// usage_view.go —— 账号行「今日/累计 token + 最近使用」（2026-12-02）。
// 数据源是 vendor usage.Ledger（每请求一条记录，按账号聚合）。
// 今日 = 本地自然日 [00:00, now]；累计 = [0, now]（台账环形缓冲上限内）。
// LastOK = 最近一次成功（unix 秒，0 = 无）。

import (
	"time"
)

// UsageStat 单账号用量快照（面板行渲染用）。
type UsageStat struct {
	Today    int64
	Total    int64
	LastUsed time.Time
}

// AccountUsage 按账号汇总用量；子系统未就绪时返回 nil。
func AccountUsage() map[string]UsageStat {
	s := Current()
	if s == nil || s.Ledger == nil {
		return nil
	}
	now := time.Now()
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	todayWin := s.Ledger.Range(midnight, now.Unix())
	allWin := s.Ledger.Range(0, now.Unix())
	out := make(map[string]UsageStat, len(allWin.ByAccount))
	for name, b := range allWin.ByAccount {
		st := UsageStat{Total: b.Prompt + b.Completion}
		if b.LastOK > 0 {
			st.LastUsed = time.Unix(b.LastOK, 0)
		}
		out[name] = st
	}
	for name, b := range todayWin.ByAccount {
		st := out[name]
		st.Today = b.Prompt + b.Completion
		out[name] = st
	}
	return out
}
