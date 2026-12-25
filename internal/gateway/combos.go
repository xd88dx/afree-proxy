package gateway

import (
	"afree-proxy/internal/codearts"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/xhxwork"

	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	CombosMu     sync.Mutex
	combosLoaded bool
	combosList   []*gwconfig.Combo
)

var comboIDRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{1,63}$`)

func loadCombosLocked() {
	if combosLoaded {
		return
	}
	combosLoaded = true
	globalCfgMu.Lock()
	g := loadGlobalConfigLocked()
	list := append([]*gwconfig.Combo(nil), g.Combos...)
	globalCfgMu.Unlock()
	for _, c := range list {
		if c != nil && c.ID != "" && c.Target != "" {
			combosList = append(combosList, c)
		}
	}
}

func saveCombosLocked() {
	cp := append([]*gwconfig.Combo(nil), combosList...)
	mutateGlobalConfig(func(g *globalConfigData) { g.Combos = cp })
}

// listCombos 返回全部 combo（副本语义，只读使用）。
func listCombos() []*gwconfig.Combo {
	CombosMu.Lock()
	defer CombosMu.Unlock()
	loadCombosLocked()
	out := make([]*gwconfig.Combo, len(combosList))
	copy(out, combosList)
	return out
}

// resolveCombo 查找 combo；请求路由与 /v1/models 展示用。
func resolveCombo(id string) *gwconfig.Combo {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	CombosMu.Lock()
	defer CombosMu.Unlock()
	loadCombosLocked()
	for _, c := range combosList {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// comboPlatformValid 自定义别名的平台白名单：由平台描述符声明
// （ComboTarget），不再硬编码六平台列表。other 父键/子平台不允许。
func comboPlatformValid(platformKey string) bool {
	if p, ok := platform.Default.Lookup(platformKey).(platform.ComboTargeter); ok {
		return p.ComboTargetAllowed()
	}
	return false
}

// validateCombo 保存前校验：
//   - ID 格式合法（URL 安全）且不与任何真实模型 ID 冲突
//   - platform ∈ 六平台白名单（comboPlatformValid）
//   - target 必须存在于对应平台的模型列表（严格同平台，禁止跨平台选择）
func validateCombo(id, platform, target string) error {
	if !comboIDRe.MatchString(id) {
		return fmt.Errorf("invalid combo id %q: use 2-64 chars, letters/digits/._- and start with letter or digit", id)
	}
	if !comboPlatformValid(platform) {
		return fmt.Errorf("invalid platform %q: not a combo target (allowed set is driven by the platform registry)", platform)
	}
	target = strings.TrimSpace(target)
	if target == "" {
		return fmt.Errorf("target model is required")
	}
	// ID 不得与真实模型冲突。comboIDRe 的语法不含 ':'，因此带前缀平台的
	// ID（opcd:/twcn:/stxhx:/loomy: 等所有内置前缀形态）在函数入口就被拒，
	// 永远不会走到这里——下面只做裸名冲突检查：Cline 目录裸名、zen 裸名
	// 别名（存量配置仍认裸 ID，见 resolveZenModel）。
	if modelInClineList(id) {
		return fmt.Errorf("combo id %q conflicts with a real cline model", id)
	}
	if _, isZen := resolveZenModel(id); isZen {
		return fmt.Errorf("combo id %q conflicts with a real zen model", id)
	}
	if resolveCombo(id) != nil {
		return fmt.Errorf("combo id %q already exists", id)
	}

	switch platform {
	case "cline":
		if !modelInClineList(target) {
			return fmt.Errorf("target %q is not in the cline model list (cross-platform selection is not allowed)", target)
		}
	case "zen":
		if _, ok := resolveZenFreeModel(target); !ok {
			return fmt.Errorf("target %q is not a free zen model (cross-platform selection is not allowed)", target)
		}
	case "workbuddy":
		if !shouldServeWorkBuddy(target) {
			return fmt.Errorf("target %q is not a WorkBuddy model", target)
		}
		found := false
		for _, m := range (*workbuddy.WorkbuddySub).ModelList() {
			if id, ok := m["id"].(string); ok && id == target {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("target %q is not in the current WorkBuddy model list", target)
		}
	case "freepi":
		if _, ok := freepi.ResolveModel(target); !ok {
			return fmt.Errorf("target %q is not in the FreePI catalog (cross-platform selection is not allowed)", target)
		}
	case "traework":
		if !traework.IsPlatformModel(target) {
			return fmt.Errorf("target %q is not a known TraeWork model (cross-platform selection is not allowed)", target)
		}
	case "xhxwork":
		if !xhxwork.IsPlatformModel(target) {
			return fmt.Errorf("target %q is not a known xhxwork model (cross-platform selection is not allowed)", target)
		}
	case "loomy":
		if !loomy.IsPlatformModel(target) {
			return fmt.Errorf("target %q is not a known loomy model (cross-platform selection is not allowed)", target)
		}
	case "codearts":
		if !codearts.IsPlatformModel(target) {
			return fmt.Errorf("target %q is not a known CodeArts model (cross-platform selection is not allowed)", target)
		}
	}
	return nil
}

// addCombo 校验并持久化新 combo。
func addCombo(id, platform, target string, useProxies bool) (*gwconfig.Combo, error) {
	id = strings.TrimSpace(id)
	target = strings.TrimSpace(target)
	if err := validateCombo(id, platform, target); err != nil {
		return nil, err
	}
	c := &gwconfig.Combo{ID: id, Platform: platform, Target: target, UseProxies: useProxies, CreatedAt: time.Now()}
	CombosMu.Lock()
	defer CombosMu.Unlock()
	loadCombosLocked()
	// validateCombo 里的存在性检查在 CombosMu 之外，并发 addCombo 可能双双通过；
	// 这里在锁内重查一次，保证同一 ID 只能存在一条
	for _, e := range combosList {
		if e.ID == id {
			return nil, fmt.Errorf("combo id %q already exists", id)
		}
	}
	combosList = append(combosList, c)
	saveCombosLocked()
	return c, nil
}

// deleteCombo 按 ID 删除，返回是否删除了条目。
func deleteCombo(id string) bool {
	id = strings.TrimSpace(id)
	CombosMu.Lock()
	defer CombosMu.Unlock()
	loadCombosLocked()
	for i, c := range combosList {
		if c.ID == id {
			combosList = append(combosList[:i], combosList[i+1:]...)
			saveCombosLocked()
			return true
		}
	}
	return false
}

// ============ 管理 API ============

// GET /admin/api/combos
// AddCombo / DeleteCombo 导出面（装配根面板 handler 消费）。
func AddCombo(id, platform, target string, useProxies bool) (*gwconfig.Combo, error) {
	return addCombo(id, platform, target, useProxies)
}

func DeleteCombo(id string) bool { return deleteCombo(id) }

// ---- 导出原语（装配根备份/清空数据与测试消费）----

// ClearCombosForDataDelete 清空全部自定义别名（内存 + 落盘），返回清除条数。
func ClearCombosForDataDelete() int {
	CombosMu.Lock()
	defer CombosMu.Unlock()
	loadCombosLocked()
	n := len(combosList)
	combosList = nil
	combosLoaded = true
	saveCombosLocked()
	return n
}

// ImportCombosBackup 备份导入的 combos 段：逐条校验（ID 形态/平台白名单/
// trae 旧前缀迁移/target 非空）后整表替换，返回导入条数。
func ImportCombosBackup(in []*gwconfig.Combo) int {
	CombosMu.Lock()
	defer CombosMu.Unlock()
	valid := make([]*gwconfig.Combo, 0, len(in))
	for _, c := range in {
		if c == nil || !comboIDRe.MatchString(c.ID) {
			continue
		}
		if !comboPlatformValid(c.Platform) {
			continue
		}
		if c.Target == "" {
			continue
		}
		valid = append(valid, c)
	}
	combosList = valid
	combosLoaded = true
	saveCombosLocked()
	return len(valid)
}

// CombosSnapshotForTest / SetCombosForTest 测试白盒（快照读/整表写）。
func CombosSnapshotForTest() ([]*gwconfig.Combo, bool) {
	CombosMu.Lock()
	defer CombosMu.Unlock()
	return combosList, combosLoaded
}

func SetCombosForTest(list []*gwconfig.Combo, loaded bool) {
	CombosMu.Lock()
	defer CombosMu.Unlock()
	combosList, combosLoaded = list, loaded
}

// ComboPlatformValidForTest 供装配根一致性测试断言别名白名单口径。
func ComboPlatformValidForTest(k string) bool { return comboPlatformValid(k) }
