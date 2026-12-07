package freepi

import "testing"

// 过期即弃（2026-12-07 用户定）：目录同步后，路由白名单只保留当前
// Known（Fetched ∪ staticModels）内的模型。
func TestSetFetchedPrunesExpiredRoutedModels(t *testing.T) {
	old := Get()
	defer Set(old)
	Set(&Config{RoutedModels: []string{"live", "gone"}})

	SetFetched([]Model{{ID: "live"}})
	got := Get().RoutedModels
	if len(got) != 1 || got[0] != "live" {
		t.Fatalf("routed models = %v, want [live]", got)
	}
}
