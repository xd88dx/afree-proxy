package loomy

// usage_view.go —— 账号行「今日/累计 token + 最近使用」（2026-12-02）。
// 数据源是 vendor usage.Ledger（按 unix 秒 Range 查询，Prompt+Completion
// 求和）——与 tw/xh 的 Recorder 后端不同（真差异），但归并循环与 traework/
// xhxwork 同源（kit.MergeUsageRows，2026-12-06 抽象重构 B4）。

import (
	"time"

	"afree-proxy/internal/kit"
)

// UsageStat 单账号用量快照（面板行渲染用）。kit.UsageRow 别名。
type UsageStat = kit.UsageRow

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
	all := make(map[string]kit.UsageRow, len(allWin.ByAccount))
	for name, b := range allWin.ByAccount {
		st := kit.UsageRow{Total: b.Prompt + b.Completion}
		if b.LastOK > 0 {
			st.LastUsed = time.Unix(b.LastOK, 0)
		}
		all[name] = st
	}
	today := make(map[string]kit.UsageRow, len(todayWin.ByAccount))
	for name, b := range todayWin.ByAccount {
		today[name] = kit.UsageRow{Total: b.Prompt + b.Completion}
	}
	return kit.MergeUsageRows(all, today)
}
