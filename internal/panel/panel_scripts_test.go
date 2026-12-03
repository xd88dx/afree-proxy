package panel

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var scriptBlockRe = regexp.MustCompile(`(?s)<script[^>]*>(.*?)</script>`)

func panelScriptBlocks(t *testing.T) []string {
	t.Helper()
	m := scriptBlockRe.FindAllStringSubmatch(AdminHTML, -1)
	if len(m) == 0 {
		t.Fatal("AdminHTML contains no <script> block")
	}
	out := make([]string, 0, len(m))
	for _, b := range m {
		out = append(out, b[1])
	}
	return out
}

// 面板产物必须通过 node --check（PROJECT.md §8 的既有防线，这里机器化）。
// node 不在 PATH 时跳过而不是失败：CI/本地第三方环境可能没有 node，但装了
// 就必须过。
func TestPanelJSSyntax(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found in PATH; skip JS syntax check")
	}
	dir := t.TempDir()
	for i, s := range panelScriptBlocks(t) {
		p := filepath.Join(dir, "block"+string(rune('0'+i))+".js")
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatalf("write script: %v", err)
		}
		out, err := exec.Command(node, "--check", p).CombinedOutput()
		if err != nil {
			t.Fatalf("node --check block %d failed: %v\n%s", i, err, out)
		}
	}
}

// 账号/凭据表共享单元格必须存在且被复用：绑定列的“备用代理锁定/生效值”
// 规则只允许有一份实现（此前六张表各写一遍，改一处漏五处）。
// 这是结构不变量，第三方只需 `go test ./internal/panel` 即可验证。
func TestSharedCredentialCellsUsed(t *testing.T) {
	js := strings.Join(panelScriptBlocks(t), "\n")
	for _, fn := range []string{
		"function credBindCell(",
		"function credRoutingCell(",
		"function credCooldownCell(",
	} {
		if !strings.Contains(js, fn) {
			t.Errorf("shared cell helper missing: %s", fn)
		}
	}
	if n := strings.Count(js, "backupLocked = !backupProxyOn"); n != 1 {
		t.Errorf("backup-lock rule implemented %d times, want exactly 1 (inside credBindCell)", n)
	}
	// egComboHTML 只应有定义 + credBindCell 内两处调用（main/backup）。
	if n := strings.Count(js, "egComboHTML("); n != 3 {
		t.Errorf("egComboHTML occurrences = %d, want 3 (definition + 2 calls in credBindCell)", n)
	}
	// 六张表都应经由 credBindCell 生成绑定列（含 WB 的 wbBindingCell 包装）。
	if n := strings.Count(js, "credBindCell("); n < 7 {
		t.Errorf("credBindCell call sites = %d, want >= 7 (helper def + six renderers)", n)
	}
}

// 六张账号/凭据表必须经由 renderAccountTable 装配；空表 colspan 由列数派生，
// 不再逐表硬编码（此前 WB 表 11 列却写 colspan=10，空态行错位）。
func TestAccountTableRendererUnified(t *testing.T) {
	js := strings.Join(panelScriptBlocks(t), "\n")
	if !strings.Contains(js, "function renderAccountTable(") {
		t.Fatal("renderAccountTable helper missing")
	}
	if !strings.Contains(js, `colspan="' + columns.length + '"`) {
		t.Error("renderAccountTable must derive empty-row colspan from columns.length")
	}
	if n := strings.Count(js, "renderAccountTable("); n != 7 {
		t.Errorf("renderAccountTable call sites = %d, want 7 (definition + six renderers)", n)
	}
}
