package traework

// usage_view.go —— 账号行「今日/累计 token + 最近使用」（2026-12-02）。
// 数据源是 vendor usage.Recorder（每请求记账，按账号聚合）。
// 今日 = 本地自然日窗口（Snapshot 的小时窗口从当前整点回推，hours=当前小时+1
// 正好覆盖 00:00 起）；累计 = 全历史（hours<=0）。LastOK = 最近一次成功。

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
	if s == nil || s.Usage == nil {
		return nil
	}
	now := time.Now()
	todaySnap := s.Usage.Snapshot(now.Hour()+1, nil)
	allSnap := s.Usage.Snapshot(0, nil)
	out := make(map[string]UsageStat, len(allSnap.ByAccount))
	for _, r := range allSnap.ByAccount {
		out[r.Key] = UsageStat{Total: r.TotalTokens, LastUsed: r.LastOK}
	}
	for _, r := range todaySnap.ByAccount {
		st := out[r.Key]
		st.Today = r.TotalTokens
		out[r.Key] = st
	}
	return out
}
