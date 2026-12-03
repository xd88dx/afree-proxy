package app

// misakano_models.go —— 三平台模型目录后台刷新（2026-12-03）。
//
// 与 other/freepi/zen/cline 同款 5 分钟节奏。此前三平台只有打开面板或手动
// 点“刷新模型”才拉上游：traework/loomy 成功缓存 TTL 1h，loomy 冷缓存还会
// 用 7 条无免费标签的兜底表，导致 /v1/models 与面板目录长期滞后。
// WorkBuddy 由自身 10min TTL + 面板实时探测承担，不在此列。

import (
	"time"

	"afree-proxy/internal/loomy"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

const misakanoModelsRefreshInterval = 5 * time.Minute

func startMisakanoModelsRefresher() {
	refreshMisakanoModelsOnce()
	ticker := time.NewTicker(misakanoModelsRefreshInterval)
	defer ticker.Stop()
	for range ticker.C {
		refreshMisakanoModelsOnce()
	}
}

func refreshMisakanoModelsOnce() {
	traework.RefreshModels()
	xhxwork.RefreshModels()
	loomy.RefreshModels()
}
