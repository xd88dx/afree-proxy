package panel

// 前端对抗测试的负向守卫（2026-12-06 用户决策）：面板已移除余额趋势/积分历史
// 区块与 credit helpers（loadBalance/renderCreditHistory/creditNum 等，后端
// Balance/CreditHistory 注入未装配恒 501）——本文件原来的对抗用例随功能移除。
// 这里断言 helpers 不回潮：re-vendor/上游合并若把 app.js 旧版带回来即红灯。

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func bndAppJS(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBndCreditFrontendRemoved(t *testing.T) {
	src := bndAppJS(t)
	for _, sym := range []string{
		"function creditNum", "function renderCreditHistory", "function loadCreditHistory",
		"function loadBalance", "credit_history", "balance_history", "rescue_today",
	} {
		if strings.Contains(src, sym) {
			t.Errorf("app.js 含已移除的积分历史/余额趋势符号 %q（面板已按 2026-12-06 用户决策移除，helpers 不应回潮）", sym)
		}
	}
}

// node 在场时做同款文本检查（与原对抗测试同执行环境，防漏改两处 app.js 形态）。
func TestBndCreditFrontendRemovedNode(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed; negative guard via os.ReadFile above still runs")
	}
	src := bndAppJS(t)
	if strings.Contains(src, "function creditNum") || strings.Contains(src, "balance_history") {
		t.Fatal("credit history helpers 回潮（node 路径复核）")
	}
}
