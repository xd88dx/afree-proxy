package other

import "testing"

// 过期即弃（2026-12-07 用户定）：目录同步后，勾选表与探测模型只保留
// Known（Fetched ∪ Manual）内的 ID。
func TestSetFetchedPrunesExpiredSelection(t *testing.T) {
	p := &Platform{Models: ModelState{
		Fetched:  []Model{{ID: "live"}, {ID: "gone"}},
		Selected: map[string]bool{"live": true, "gone": true},
		Probe:    "gone",
	}}
	SetFetched(p, []Model{{ID: "live"}})
	if p.Models.Selected["gone"] {
		t.Fatal("expired selection must be pruned after catalog sync")
	}
	if !p.Models.Selected["live"] {
		t.Fatal("live selection must survive catalog sync")
	}
	if p.Models.Probe != "" {
		t.Fatalf("probe = %q, want cleared", p.Models.Probe)
	}
}

// 手动模型被删同样视为过期：勾选与探测一并清掉。
func TestRemoveManualPrunesSelection(t *testing.T) {
	p := &Platform{Models: ModelState{
		Manual:   []string{"manual"},
		Selected: map[string]bool{"manual": true},
		Probe:    "manual",
	}}
	if !RemoveManual(p, "manual") {
		t.Fatal("RemoveManual should report removal")
	}
	if p.Models.Selected["manual"] {
		t.Fatal("manual selection must be pruned with the manual model")
	}
	if p.Models.Probe != "" {
		t.Fatalf("probe = %q, want cleared", p.Models.Probe)
	}
}

// 目录里没有的勾选 ID 不再合成条目放行（旧配置残留也按过期处理）。
func TestResolveSelectedRejectsExpired(t *testing.T) {
	p := &Platform{Models: ModelState{
		Fetched:  []Model{{ID: "live"}},
		Selected: map[string]bool{"live": true, "gone": true},
	}}
	if _, ok := ResolveSelected(p, "gone"); ok {
		t.Fatal("expired selected model must not resolve for routing")
	}
	if _, ok := ResolveSelected(p, "live"); !ok {
		t.Fatal("live selected model must resolve")
	}
}
