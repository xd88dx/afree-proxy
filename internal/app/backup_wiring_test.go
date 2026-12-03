package app

import (
	"reflect"
	"strings"
	"testing"

	"afree-proxy/internal/backup"
	"afree-proxy/internal/platform"
)

// 备份接线登记表（2026-12-03 P4-1 守卫）：每个已注册平台必须在此声明
// 「它的数据落在 ConfigBackup 的哪些 JSON 段」。新增平台时 platformRegistry
// 多一个 kind，本测试立即失败，逼迫作者显式补一行——把「漏导出/漏导入 =
// 静默丢数据」从运行期事故变成 CI 红灯。
//
// 值 = 顶层 JSON 键；"state.<key>" 表示 backup.StateBackup 的嵌套键。
var backupWiring = map[string][]string{
	platform.KindCline:     {"accounts", "clineUseProxies", "clineCatalogFeedOnly", "state.cline"},
	platform.KindZen:       {"zen", "zenUseProxies", "sessions", "endpoints", "state.zen"},
	platform.KindOther:     {"other", "state.other"},
	platform.KindFreepi:    {"freepi", "freepiUseProxies", "state.freepi"},
	platform.KindWorkBuddy: {"workbuddy", "workBuddyProxies", "workbuddyAccountPrefs", "workbuddyDisplayOrder", "workbuddyShareOptimize", "workbuddyUseProxies"},
	platform.KindTraework:  {"traeworkConfig", "traeworkXConfig", "traeworkAccounts", "traeworkUseProxies", "state.traework"},
	platform.KindXhxwork:   {"xhxworkConfig", "xhxworkXConfig", "xhxworkAccounts", "xhxworkUseProxies", "state.xhxwork"},
	platform.KindLoomy:     {"loomyConfig", "loomyXConfig", "loomyAccounts", "loomyUseProxies", "state.loomy"},
}

// jsonTags 收集结构体的顶层 JSON 键（omitempty 不影响 tag 本身）。
func jsonTags(v any) map[string]bool {
	out := map[string]bool{}
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get("json")
		name := strings.Split(tag, ",")[0]
		if name != "" && name != "-" {
			out[name] = true
		}
	}
	return out
}

// TestBackupWiringCoversRegisteredPlatforms 每个注册平台都必须有接线登记，
// 且登记的段名必须真实存在于 ConfigBackup / StateBackup（防改名后登记表
// 变成永真的死声明）。
func TestBackupWiringCoversRegisteredPlatforms(t *testing.T) {
	top := jsonTags(backup.ConfigBackup{})
	state := jsonTags(backup.StateBackup{})

	for _, kind := range platformRegistry.Kinds() {
		// other 子平台（other:<slug>）的数据归父段 other，不单列。
		if strings.HasPrefix(kind, platform.KindOther+":") {
			continue
		}
		segs, ok := backupWiring[kind]
		if !ok {
			t.Errorf("platform %q is registered but has no backup wiring entry; add it to backupWiring (silent data loss otherwise)", kind)
			continue
		}
		if len(segs) == 0 {
			t.Errorf("platform %q has an empty backup wiring entry", kind)
		}
		for _, seg := range segs {
			if strings.HasPrefix(seg, "state.") {
				if !state[strings.TrimPrefix(seg, "state.")] {
					t.Errorf("platform %q declares %q but StateBackup has no such JSON field", kind, seg)
				}
				continue
			}
			if !top[seg] {
				t.Errorf("platform %q declares %q but ConfigBackup has no such JSON field", kind, seg)
			}
		}
	}

	// 反向：登记表里不得残留已注销平台的条目（防平台下线后留下死声明）。
	for kind := range backupWiring {
		if platformRegistry.Lookup(kind) == nil {
			t.Errorf("backupWiring has entry %q but the platform is not registered", kind)
		}
	}
}
