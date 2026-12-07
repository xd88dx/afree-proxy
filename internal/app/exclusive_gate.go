package app

// exclusive_gate.go —— 独享平台运行期收口（2026-12-07 用户定）。
//
// 列表保存后实时生效：
//   - 路由/目录/面板页签/管理 API：每次请求按 exclusive.IsHidden 实时判定；
//   - 目录刷新器 / freepi credits 循环：每轮判定，命中跳过（零上游调用）；
//   - vendor 四平台（workbuddy/traework/xhxwork/loomy）的维护调度：启动时按
//     hidden 跳过；运行期新增隐藏时由本文件回调 Stop 掉其子系统，立即停掉
//     签到/保活/余额刷新与 host 发现。
//
// Stop 后重新启用需重启容器（子系统面板挂载与池状态按启动期装配）；这与
// 「隐藏是安全方向、启用是运维决策」一致。独享实例（BACKUP_NODE=false）
// 不触发任何停止。

import (
	"log"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

func init() {
	exclusive.SetChangedHook(onExclusivePlatformsChanged)
}

func onExclusivePlatformsChanged() {
	if !kit.BackupNode() {
		return
	}
	var stopped []string
	// 平台 → 后台子系统停止函数：新增平台只在此表加一行。
	stoppers := []struct {
		kind string
		stop func()
	}{
		{"workbuddy", func() {
			if s := *workbuddySub; s != nil {
				s.Stop()
				*workbuddySub = nil
			}
		}},
		{"traework", traework.Stop},
		{"xhxwork", xhxwork.Stop},
		{"loomy", loomy.Stop},
	}
	for _, st := range stoppers {
		if !exclusive.IsHidden(st.kind) {
			continue
		}
		st.stop()
		stopped = append(stopped, st.kind)
	}
	if len(stopped) > 0 {
		log.Printf("[backup-node] exclusive list changed: stopped background for %v (restart required to re-enable)", stopped)
	}
}
