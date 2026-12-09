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
	// R3：表头必须由列定义同源派生——每个 renderAccountTable 调用点都要传
	// heads，且 5 个平台 panel_tab.html 不再自带静态 <th>（否则增删列仍要
	// 改两处，2026-12-02 列错位事故的根因）。
	if n := strings.Count(js, "heads: ["); n != 5 {
		t.Errorf("inline heads arrays = %d, want 5 (cline/zen/other/freepi/workbuddy)", n)
	}
	if n := strings.Count(js, "heads: misakanoHeads(cfg)"); n != 1 {
		t.Errorf("misakano heads wiring = %d, want 1", n)
	}
	for _, p := range []string{"cline", "zen", "other", "freepi", "workbuddy"} {
		body, err := os.ReadFile(filepath.Join("..", p, "panel_tab.html"))
		if err != nil {
			t.Fatalf("read %s panel_tab.html: %v", p, err)
		}
		// 只看凭据表本身：其表头第一个 <th> 是 #（宽度 44/50px）。
		// 其它表（cline 的 Headers 表、wb 的 share 表）与列定义无关。
		if strings.Contains(string(body), `<thead><tr><th style="width:44px">#`) ||
			strings.Contains(string(body), `<thead><tr><th style="width:50px">#`) {
			t.Errorf("%s panel_tab.html still ships a static credential-table <thead>; header must come from heads", p)
		}
	}

}

// 压缩后换 key 的开关必须三段齐备：面板控件、加载回填、保存提交。
// 只加控件不接线 = 撒谎的开关（AGENTS §8 死配置判据）。
func TestFreepiRotateCompactSwitchWired(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "freepi", "panel_tab.html"))
	if err != nil {
		t.Fatalf("read freepi panel_tab.html: %v", err)
	}
	if !strings.Contains(string(body), `id="freepiRotateCompactOpt"`) {
		t.Fatal("freepi panel_tab.html must ship the rotate-on-compact checkbox")
	}
	js := strings.Join(panelScriptBlocks(t), "\n")
	if !strings.Contains(js, "freepiConfig.rotateOnCompact") {
		t.Fatal("panel must load rotateOnCompact into the checkbox")
	}
	if !strings.Contains(js, "rotateOnCompact: _('freepiRotateCompactOpt').checked") {
		t.Fatal("panel must submit the rotate-on-compact switch")
	}
	// 粘性关时该开关无从生效：置灰逻辑必须存在，避免撒谎的控件。
	if !strings.Contains(js, "function syncFreepiRotateSwitch(") ||
		!strings.Contains(string(body), `onchange="syncFreepiRotateSwitch()"`) {
		t.Fatal("rotate-on-compact must be disabled while session sticky is off")
	}
}

// 三张 key 表（zen/other/freepi）的批量路由/清代理/保存必须共用一份实现：
// 此前各写一份（相似度 0.87~0.94），改一处漏两处。这里断言共享实现存在、
// 且三个平台入口只是薄壳。
func TestKeyTableHelpersShared(t *testing.T) {
	js := strings.Join(panelScriptBlocks(t), "\n")
	for _, fn := range []string{
		"function stageAllKeyRouting(",
		"function stageClearKeyTableProxies(",
		"async function saveKeyTableEdits(",
		"const KEY_TABLE = {",
	} {
		if !strings.Contains(js, fn) {
			t.Errorf("shared key-table helper missing: %s", fn)
		}
	}
	// 每个平台入口只允许一行转发（函数体 <= 3 行）。
	for _, fn := range []string{"stageAllKeysRouting", "stageAllOtherKeysRouting", "stageAllFreepiKeysRouting",
		"stageClearZenKeyProxies", "stageClearOtherKeyProxies", "stageClearFreepiKeyProxies"} {
		i := strings.Index(js, "function "+fn+"(")
		if i < 0 {
			t.Errorf("%s missing", fn)
			continue
		}
		n, ok := functionBodyLines(js, fn)
		if !ok {
			t.Errorf("%s body not found", fn)
			continue
		}
		if n > 5 {
			t.Errorf("%s is %d lines, want a thin wrapper (<=5)", fn, n)
		}
	}
}

// functionBodyLines 按花括号配对统计一个顶层函数的行数（不含其后注释）。
func functionBodyLines(js, fn string) (int, bool) {
	i := strings.Index(js, "function "+fn+"(")
	if i < 0 {
		return 0, false
	}
	k := strings.Index(js[i:], "{")
	if k < 0 {
		return 0, false
	}
	depth := 0
	for j := i + k; j < len(js); j++ {
		switch js[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return strings.Count(js[i:j], "\n") + 1, true
			}
		}
	}
	return 0, false
}
