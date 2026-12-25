package platform

// prefixes.go —— 对外模型前缀 → 平台 kind 的单一映射（P4-3，2026-12-03）。
//
// 背景：前缀归属此前分散在 gateway.RoutePlatformKeyOf、classifyReqRoute、
// cross_endpoint 的 if 链与各域包的 IsPlatformModel 里，新增平台要逐处补。
// 这里把「哪个前缀属于哪个平台」收成一张纯表，不依赖运行期装配，低层包与
// 测试可直接验证。
//
// 语义边界（与改造前的 RoutePlatformKeyOf 逐项一致，见
// TestMatchPrefixEqualsLegacyRoute）：
//   - 返回 "" 表示不属于任何内置平台（运营自定义 other 前缀、未知前缀、空串）；
//   - 裸名（无冒号）不在这里判；按历史口径归 Cline，由调用方兜底；
//   - 前缀互斥是本表的核心不变量（TestPrefixTableIsDisjoint）。

// PrefixOwner 一条前缀归属。
type PrefixOwner struct {
	Prefix string
	Kind   string
}

// PrefixTable 内置平台的对外前缀表。顺序不影响结果（前缀互斥），
// 声明顺序仅为可读性。
//
// 只收录**当前对外请求面**认可的前缀；历史形态（tacn:/tagb:/opencode/）
// 只用于日志归类（classifyReqRoute），不进本表，否则会改变可路由性闸的
// 判定口径。
var PrefixTable = []PrefixOwner{
	// WorkBuddy：对外模型前缀 + 引擎 realm 前缀。
	{"wbcn:", KindWorkBuddy},
	{"wbgb:", KindWorkBuddy},
	{"cn:", KindWorkBuddy},
	{"global:", KindWorkBuddy},
	// OpenCode：opcd: 现行，zen: 旧形态（存量数据仍可能带）。
	{"opcd:", KindZen},
	{"zen:", KindZen},
	// FreePI。
	{"freepi:", KindFreepi},
	// TraeWork。
	{"twcn:", KindTraework},
	{"twgb:", KindTraework},
	// XhxWork。
	{"stxhx:", KindXhxwork},
	// Loomy。
	{"loomy:", KindLoomy},
	{"cdart:", KindCodearts},
	// Cline：cline: 现行；cline-free/ 旧形态（改造前也归 Cline，结果一致）。
	{"cline:", KindCline},
	{"cline-free/", KindCline},
}

// MatchPrefix 返回模型名所属内置平台的 kind；不属于任何内置前缀时返回 ""。
// 纯函数：不查运行期配置，同一输入永远同一答案。
func MatchPrefix(model string) string {
	for _, p := range PrefixTable {
		if len(model) >= len(p.Prefix) && model[:len(p.Prefix)] == p.Prefix {
			return p.Kind
		}
	}
	return ""
}

// PrefixesOf 某平台的全部前缀（供描述符声明与 Other 保留前缀校验复用）。
func PrefixesOf(kind string) []string {
	var out []string
	for _, p := range PrefixTable {
		if p.Kind == kind {
			out = append(out, p.Prefix)
		}
	}
	return out
}
