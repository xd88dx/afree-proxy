package gateway

import (
	"testing"

	"afree-proxy/internal/platform"
)

// R1 覆盖断言：每个注册平台必须要么登记在分发表里，要么在
// dispatchSpecialCased 里显式说明为什么结构不同。新增平台漏登记时，
// 请求会静默落到 Cline 兜底——这里让它变成 CI 红灯。
func TestDispatchTableCoversRegisteredPlatforms(t *testing.T) {
	inHandlers := map[string]bool{}
	for _, ph := range prefixedChatHandlers {
		inHandlers[ph.kind] = true
	}
	inCallers := map[string]bool{}
	for _, pc := range prefixedChatCallers {
		inCallers[pc.kind] = true
	}

	// 用静态前缀表而非运行期注册表：gateway 包测试不跑 app 的 init，
	// platform.Default 为空；而「有哪些前缀需要分发」正是 PrefixTable 的答案。
	for _, kind := range prefixedKinds() {
		if dispatchSpecialCased[kind] != "" {
			continue
		}
		if !inHandlers[kind] {
			t.Errorf("platform %q has no entry in prefixedChatHandlers (chat would fall through to Cline)", kind)
		}
		if !inCallers[kind] {
			t.Errorf("platform %q has no entry in prefixedChatCallers (responses/messages would fall through)", kind)
		}
	}
}

// 反向：表里的 kind 必须是已注册平台，且不得与 specialCased 重复
// （重复说明有人既说"特殊"又登记了表，语义矛盾）。
func TestDispatchTableKindsAreRegistered(t *testing.T) {
	seen := map[string]bool{}
	for _, ph := range prefixedChatHandlers {
		if !isPrefixedKind(ph.kind) {
			t.Errorf("prefixedChatHandlers kind %q has no prefix in platform.PrefixTable", ph.kind)
		}
		if _, ok := dispatchSpecialCased[ph.kind]; ok {
			t.Errorf("kind %q is both table-driven and special-cased", ph.kind)
		}
		seen[ph.kind] = true
	}
	for _, pc := range prefixedChatCallers {
		if !isPrefixedKind(pc.kind) {
			t.Errorf("prefixedChatCallers kind %q has no prefix in platform.PrefixTable", pc.kind)
		}
		if !seen[pc.kind] {
			t.Errorf("kind %q is in callers but not in chat handlers (endpoints would disagree)", pc.kind)
		}
	}
}

// prefixedKinds platform.PrefixTable 里出现的全部平台 kind（去重）。
func prefixedKinds() []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range platform.PrefixTable {
		if !seen[p.Kind] {
			seen[p.Kind] = true
			out = append(out, p.Kind)
		}
	}
	return out
}

func isPrefixedKind(kind string) bool {
	// other 的前缀是运营配置的动态子平台前缀，不在静态表里——父键本身合法。
	if kind == platform.KindOther {
		return true
	}
	for _, k := range prefixedKinds() {
		if k == kind {
			return true
		}
	}
	return false
}
