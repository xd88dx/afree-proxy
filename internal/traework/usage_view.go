package traework

// usage_view.go —— 账号行「今日/累计 token + 最近使用」（2026-12-02）。
// 数据源是 vendor usage.Recorder（每请求记账，按账号聚合）。归并循环下沉
// kit.MergeUsageRows（2026-12-06 抽象重构 B4，与 xhxwork 同源；loomy 后端
// 不同走 Ledger，归并同源）。今日 = 本地自然日窗口（Snapshot 的小时窗口从
// 当前整点回推，hours=当前小时+1 正好覆盖 00:00 起）；累计 = 全历史
//（hours<=0）。LastOK = 最近一次成功。

import (
	"time"

	"afree-proxy/internal/kit"
)

// UsageStat 单账号用量快照（面板行渲染用）。kit.UsageRow 别名。
type UsageStat = kit.UsageRow

// AccountUsage 按账号汇总用量；子系统未就绪时返回 nil。
func AccountUsage() map[string]UsageStat {
	s := Current()
	if s == nil || s.Usage == nil {
		return nil
	}
	now := time.Now()
	allSnap := s.Usage.Snapshot(0, nil)
	todaySnap := s.Usage.Snapshot(now.Hour()+1, nil)
	all := make(map[string]kit.UsageRow, len(allSnap.ByAccount))
	for _, r := range allSnap.ByAccount {
		all[r.Key] = kit.UsageRow{Total: r.TotalTokens, LastUsed: r.LastOK}
	}
	today := make(map[string]kit.UsageRow, len(todaySnap.ByAccount))
	for _, r := range todaySnap.ByAccount {
		today[r.Key] = kit.UsageRow{Total: r.TotalTokens, LastUsed: r.LastOK}
	}
	return kit.MergeUsageRows(all, today)
}
