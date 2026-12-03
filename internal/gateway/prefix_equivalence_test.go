package gateway

import (
	"testing"

	"afree-proxy/internal/blacklist"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
)

// P4-3 前置证明：平台前缀归属必须逐项可验证，且改造前 RoutePlatformKeyOf
// 的判定与「前缀表 + 兜底规则」完全一致。不满足就不能把分发改成表驱动。
//
// 期望值是**字面量**（不是从表推导），否则测试自证。
func TestLegacyRouteMatchesLiteralExpectations(t *testing.T) {
	cases := map[string]string{
		"wbcn:m":   blacklist.PlatWorkBuddy,
		"wbgb:m":   blacklist.PlatWorkBuddy,
		"cn:m":     blacklist.PlatWorkBuddy,
		"global:m": blacklist.PlatWorkBuddy,

		"opcd:m": blacklist.PlatZen,
		"zen:m":  blacklist.PlatZen,

		"freepi:m": blacklist.PlatFreepi,

		"twcn:m": blacklist.PlatTraework,
		"twgb:m": blacklist.PlatTraework,

		"stxhx:m": blacklist.PlatXhxwork,
		"loomy:m": blacklist.PlatLoomy,

		"cline:m":      blacklist.PlatCline,
		"cline-free/m": blacklist.PlatCline,

		// 兜底规则（改造前既有语义）：
		"gpt-4o":          blacklist.PlatCline, // 裸名 → Cline
		"":                "",                  // 空串
		"   ":             "",                  // 纯空白
		"unknown:model":   "",                  // 未知前缀
		"other_abc:model": "",                  // 未配置的 other 子平台形态
		"tacn:m":          "",                  // 旧 trae 线前缀：改造前不归属任何平台
		"tagb:m":          "",
		"opencode/m":      blacklist.PlatCline, // 无冒号 → 裸名兜底 Cline（旧归类只在日志）
	}
	for model, want := range cases {
		if got := RoutePlatformKeyOf(model); got != want {
			t.Errorf("RoutePlatformKeyOf(%q) = %q, want %q", model, got, want)
		}
	}
}

// TestPrefixTableCoversEveryRouteablePrefix 前缀表必须覆盖 RoutePlatformKeyOf
// 认可的全部内置前缀，且映射到同一 kind——这是后续把分发改成表驱动的前提。
func TestPrefixTableCoversEveryRouteablePrefix(t *testing.T) {
	for _, p := range platform.PrefixTable {
		model := p.Prefix + "m"
		if got := RoutePlatformKeyOf(model); got != p.Kind {
			t.Errorf("prefix %q: RoutePlatformKeyOf=%q, PrefixTable kind=%q", p.Prefix, got, p.Kind)
		}
		if got := platform.MatchPrefix(model); got != p.Kind {
			t.Errorf("prefix %q: MatchPrefix=%q, want %q", p.Prefix, got, p.Kind)
		}
	}
}

// TestPrefixTableIsDisjoint 前缀互斥：任意两项不得相同，也不得一项是另一项
// 的前缀（否则匹配顺序会改变结果，表化就不安全）。
func TestPrefixTableIsDisjoint(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range platform.PrefixTable {
		if seen[a.Prefix] {
			t.Errorf("duplicate prefix %q", a.Prefix)
		}
		seen[a.Prefix] = true
		for _, b := range platform.PrefixTable {
			if a.Prefix == b.Prefix {
				continue
			}
			if len(a.Prefix) <= len(b.Prefix) && b.Prefix[:len(a.Prefix)] == a.Prefix {
				t.Errorf("prefix %q (%s) is a prefix of %q (%s): matching order would matter",
					a.Prefix, a.Kind, b.Prefix, b.Kind)
			}
		}
	}
}

// TestPrefixTableCoversEveryRegisteredPlatform 每个注册平台（other 子平台
// 除外）都必须在 PrefixTable 里有前缀，否则新增平台会落进裸名兜底被当成
// Cline——这是"新平台漏接分发"的静默失败模式。
func TestPrefixTableCoversEveryRegisteredPlatform(t *testing.T) {
	for _, kind := range platform.Default.Kinds() {
		if kind == platform.KindOther || (len(kind) > len(platform.KindOther) && kind[:len(platform.KindOther)+1] == platform.KindOther+":") {
			continue
		}
		if len(platform.PrefixesOf(kind)) == 0 {
			t.Errorf("platform %q is registered but has no entry in platform.PrefixTable", kind)
		}
	}
}

// TestPrefixTableMatchesReserved other.ReservedPrefixes 必须覆盖全部内置前缀，
// 否则运营可以创建抢占内置前缀的子平台（2026-12-03 已实证 cn:/global: 缺口）。
func TestPrefixTableMatchesReserved(t *testing.T) {
	for _, p := range platform.PrefixTable {
		if !other.IsReservedPrefix(p.Prefix) {
			t.Errorf("prefix %q (%s) is not in other.ReservedPrefixes", p.Prefix, p.Kind)
		}
	}
}
