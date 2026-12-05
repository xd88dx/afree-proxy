package cline

import (
	"testing"
	"time"
)

// TestPickCooledLockedUnableForce 全冷却兜底：默认拒绝，UNABLE_FORCE=true 时
// 只从 cooldown 账号里选最早解冻者；expired 等不可恢复状态不参与。
func TestPickCooledLockedUnableForce(t *testing.T) {
	oldUsage := Usage()
	t.Cleanup(func() { SetUsageForTest(oldUsage) })
	now := time.Now()
	SetUsageForTest(&PoolUsageData{Accounts: map[string]*AccountUsage{
		"a": {Status: "cooldown", CooldownUntil: now.Add(2 * time.Hour)},
		"b": {Status: "cooldown", CooldownUntil: now.Add(time.Hour)},
		"c": {Status: "expired"},
	}})
	accounts := []*Account{
		{AccountID: "a", APIToken: "t"},
		{AccountID: "b", APIToken: "t"},
		{AccountID: "c", APIToken: "t"},
	}

	t.Setenv("UNABLE_FORCE", "")
	if got := pickCooledLocked(accounts, nil, false); got != nil {
		t.Fatalf("UNABLE_FORCE=false 时应拒绝，got %q", got.AccountID)
	}

	t.Setenv("UNABLE_FORCE", "true")
	got := pickCooledLocked(accounts, nil, false)
	if got == nil || got.AccountID != "b" {
		t.Fatalf("应选最早解冻的 b，got %+v", got)
	}
}
