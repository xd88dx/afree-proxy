package panel

import (
	"strings"
	"testing"
)

// TestGatewayPolicySingleSaveButton 网关策略区是同一性质的一块配置：
// 账号策略/对冲请求/工具改名共用区域底部左侧一个保存按钮，不再各带一个。
func TestGatewayPolicySingleSaveButton(t *testing.T) {
	if n := strings.Count(AdminHTML, `id="gatewayPolicySaveBtn"`); n != 1 {
		t.Fatalf("gateway policy save buttons = %d, want exactly 1", n)
	}
	if !strings.Contains(AdminHTML, `onclick="saveGatewayPolicy()"`) {
		t.Fatal("gateway policy save button must call saveGatewayPolicy()")
	}
	for _, old := range []string{"saveAccountStrategy", "saveHedgeEnabled", "saveToolRename"} {
		if strings.Contains(AdminHTML, old) {
			t.Fatalf("per-item save handler %s still present in panel", old)
		}
	}
}
