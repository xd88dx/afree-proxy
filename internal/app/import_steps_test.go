package app

import (
	"reflect"
	"testing"

	"afree-proxy/internal/platform"
)

// 导入流水线的顺序即语义（见 import_steps.go 头注释）。这条测试把顺序钉死：
// 任何重排都会在这里红灯，迫使改动者先解释为什么不会破坏
// wb 意志→auths→顺序回放、zen 配置→会话、代理池→绑定 这些依赖。
func TestImportStepsOrder(t *testing.T) {
	want := []string{
		"exclusive-platforms",
		"cline-accounts",
		"global-clientkeys",
		"cline-flags",
		"global-strategy-headers",
		"zen-config",
		"proxy-pool",
		"proxy-binding",
		"zen-sessions",
		"combos",
		"other-config",
		"freepi-config",
		"workbuddy-prefs",
		"workbuddy-display-order",
		"workbuddy-share-optimize",
		"platform-use-proxies",
		"state",
		"blacklists",
		"tool-rename",
		"workbuddy-backup",
		"workbuddy-order-replay",
		"misakano",
	}
	var got []string
	for _, s := range importSteps {
		got = append(got, s.name)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("import step order changed:\n got: %v\nwant: %v", got, want)
	}
}

// 每个注册平台必须至少被一个导入步骤承载：新增平台漏接导入会让
// "备份里有、导入后没有"这种静默数据丢失无人发现。
func TestImportStepsCoverRegisteredPlatforms(t *testing.T) {
	covered := map[string]bool{}
	for _, s := range importSteps {
		for _, k := range s.kinds {
			covered[k] = true
		}
	}
	for _, kind := range platform.Default.Kinds() {
		if kind == platform.KindOther || len(kind) > len(platform.KindOther) && kind[:len(platform.KindOther)+1] == platform.KindOther+":" {
			continue
		}
		if !covered[kind] {
			t.Errorf("platform %q is registered but no import step declares it", kind)
		}
	}
}
