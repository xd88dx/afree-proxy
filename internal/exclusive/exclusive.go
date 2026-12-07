// Package exclusive 独享平台（2026-12-07 用户定）：按实例角色隔离平台接入，
// 用于「平台只允许一个实例在线」的多实例部署。
//
//   - BACKUP_NODE=false（默认，独享实例）：列表里的平台正常接入；
//   - BACKUP_NODE=true（备用实例）：列表里的平台完全不存在——/v1/models
//     不列、请求按未知模型 404、面板无页签、后台不签到/不保活/不刷新，
//     零上游调用（防止多实例互踢）。
//
// 键空间与封禁平台一致（cline/zen/workbuddy/traework/xhxwork/loomy/freepi/
// other:<slug>）。列表落盘 afree-config.json 的 exclusivePlatforms 段，
// 实时生效（判定每次读 env + 内存集）。
//
// 独立于 internal/blacklist：blacklist 依赖 workbuddy，而 workbuddy 需要
// 本判定；本包只依赖 gwconfig/kit/platform/other，避免 import cycle。
package exclusive

import (
	"log"
	"sort"
	"strings"
	"sync"

	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
)

var (
	mu       sync.Mutex
	items    = map[string]bool{}
	loaded   bool
	onChange func()
)

// SetChangedHook 列表变更后的回调（装配根注册：备用实例上停止被隐藏平台
// 的后台任务）。在释放锁之后调用。
func SetChangedHook(f func()) {
	mu.Lock()
	onChange = f
	mu.Unlock()
}

// EnsureLoaded 从全局配置懒加载独享平台列表。
func EnsureLoaded() {
	mu.Lock()
	defer mu.Unlock()
	if loaded {
		return
	}
	loaded = true
	gwconfig.GlobalCfgMu.Lock()
	g := gwconfig.LoadGlobalConfigLocked()
	list := append([]string(nil), g.ExclusivePlatforms...)
	gwconfig.GlobalCfgMu.Unlock()
	next := make(map[string]bool, len(list))
	for _, k := range list {
		if k = strings.TrimSpace(k); k != "" {
			next[k] = true
		}
	}
	items = next
	if len(next) > 0 {
		log.Printf("exclusive platforms: restored %d platform(s) from %s (backup node=%v)",
			len(next), gwconfig.GlobalConfigPath(), kit.BackupNode())
	}
}

// IsExclusive 报告平台是否在独享列表内（与实例角色无关）。
func IsExclusive(platformKey string) bool {
	if platformKey == "" {
		return false
	}
	EnsureLoaded()
	mu.Lock()
	defer mu.Unlock()
	return items[platformKey]
}

// IsHidden 当前实例上该平台是否应完全不存在：
// 仅当本实例是备用实例（BACKUP_NODE=true）且平台在独享列表内。
func IsHidden(platformKey string) bool {
	if platformKey == "" || !kit.BackupNode() {
		return false
	}
	return IsExclusive(platformKey)
}

// Snapshot 面板数据（排序稳定）。
func Snapshot() []string {
	EnsureLoaded()
	mu.Lock()
	out := make([]string, 0, len(items))
	for k := range items {
		out = append(out, k)
	}
	mu.Unlock()
	sort.Strings(out)
	return out
}

// Set 整表替换独享平台列表：逐项校验、去重、排序、落盘，并触发变更回调。
func Set(list []string) error {
	seen := make(map[string]bool, len(list))
	out := make([]string, 0, len(list))
	for _, raw := range list {
		k := strings.TrimSpace(raw)
		if k == "" || seen[k] {
			continue
		}
		if !keyValid(k) {
			return &unknownPlatformError{key: k}
		}
		seen[k] = true
		out = append(out, k)
	}
	sort.Strings(out)

	EnsureLoaded()
	mu.Lock()
	next := make(map[string]bool, len(out))
	for _, k := range out {
		next[k] = true
	}
	items = next
	hook := onChange
	mu.Unlock()

	gwconfig.MutateGlobalConfig(func(g *gwconfig.GlobalConfigData) {
		if len(out) == 0 {
			g.ExclusivePlatforms = nil
			return
		}
		g.ExclusivePlatforms = append([]string(nil), out...)
	})
	log.Printf("exclusive platforms: set %d platform(s) (backup node=%v): %v",
		len(out), kit.BackupNode(), out)
	if hook != nil {
		hook()
	}
	return nil
}

// keyValid 校验独享平台键：基础平台由描述符声明，Other 子平台按 slug 查。
// 与 blacklist.PlatformBanKeyValid 同口径（此处独立实现以避免 import cycle）。
func keyValid(key string) bool {
	if p, ok := platform.Default.Lookup(key).(platform.BanKeyProvider); ok && p.BanKeyAllowed() {
		return true
	}
	if slug, ok := strings.CutPrefix(key, "other:"); ok && slug != "" && other.PlatformBySlug(slug) != nil {
		return true
	}
	return false
}

type unknownPlatformError struct{ key string }

func (e *unknownPlatformError) Error() string { return "unknown platform: " + e.key }

// IsUnknownPlatformError 判断是否为未知平台键错误。
func IsUnknownPlatformError(err error) bool {
	_, ok := err.(*unknownPlatformError)
	return ok
}
