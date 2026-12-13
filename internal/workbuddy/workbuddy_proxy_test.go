package workbuddy

import (
	"testing"

	wbbridge "github.com/misakano7545/workbuddy2api-panel"
)

// 2026-12-13 审计：WorkbuddyProxyFor 对「无账号上下文」（nil / 空 UID）曾直接
// 返回 ("", true) 放行直连，绕过 WorkbuddyGlobalExit 的 DISABLE_DIRECT 守卫。
func TestWorkbuddyProxyForNoAccountHonorsDisableDirect(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	t.Setenv("DISABLE_DIRECT", "true")
	for name, a := range map[string]*wbbridge.Auth{"nil 账号": nil, "空 UID": {UID: "  "}} {
		if _, ok := WorkbuddyProxyFor(a); ok {
			t.Errorf("%s：DISABLE_DIRECT 下无账号上下文不得直连放行", name)
		}
	}
}
