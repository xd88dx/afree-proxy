package app

import (
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/gateway"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// ============================================================================
// 平台注册表装配（2026-11-17 结构重构 P3 第一步）
//
// 五平台以 Platform 适配器注册进 registry，共享层（platform_routability/
// platform_blacklist 等）逐步改查 registry——共享层不再 switch 各平台符号，
// 新平台注册即接入。适配器是既有判定函数的薄包装，行为逐字节等价：
// 各平台"凭据启用"语义不变（见 platform_routability.go 顶部口径表）。
//
// other 子平台是动态多实例：每个 slug 一个 "other:<slug>" 复合键。子平台
// 增删时 ReconcileOtherPlatforms 按当前配置重建注册（静态注册只做一次的
// 模型对动态子平台不成立）。
// ============================================================================

// platformRegistry 全局注册表（装配根唯一实例）。
var platformRegistry = platform.NewRegistry()

// ---- 静态平台适配器（other 走动态注册）----

type clinePlatform struct{}

func (clinePlatform) Kind() string { return platform.KindCline }
func (clinePlatform) Routable() bool {
	p := loadPool()
	poolMu.Lock()
	defer poolMu.Unlock()
	for _, a := range p.Accounts {
		if a != nil && accountStatusLocked(a) == "active" && accountPoolEnabled(a) {
			return true
		}
	}
	return false
}

type workbuddyPlatform struct{}

func (workbuddyPlatform) Kind() string { return platform.KindWorkBuddy }
func (workbuddyPlatform) Routable() bool {
	if *workbuddySub == nil || (*workbuddySub).Pool == nil {
		return false
	}
	return len((*workbuddySub).Pool.AvailableUIDs()) > 0
}

type zenPlatform struct{}

func (zenPlatform) Kind() string { return platform.KindZen }
func (zenPlatform) Routable() bool {
	cfg := getZenConfig()
	for _, k := range cfg.Keys {
		if k != "" && zenKeyRoutingEnabled(k) {
			return true
		}
	}
	return false
}

// otherPlatform 单个子平台的适配器（kind = "other:<slug>"）。
type otherPlatform struct{ slug string }

func (p otherPlatform) Kind() string { return platOtherPrefix + p.slug }
func (p otherPlatform) Routable() bool {
	return otherPlatformHasRoutableKey(other.PlatformBySlug(p.slug))
}

// platOtherPrefix other 子平台复合键前缀（registry 键与封禁/路由判定同口径）。
const platOtherPrefix = "other:"

// registerStaticPlatforms 静态平台注册（进程一次）。
func registerStaticPlatforms() {
	registerStaticPlatformsInto(platformRegistry)
}

// traeworkPlatform 新 TraeWork 适配器（misakano traework2api 引擎）。
type traeworkPlatform struct{}

func (traeworkPlatform) Kind() string   { return platform.KindTraework }
func (traeworkPlatform) Routable() bool { return traework.RoutableCount() > 0 }

// xhxworkPlatform 小浣熊适配器（misakano xiaohuanxiong2api 引擎）。
type xhxworkPlatform struct{}

func (xhxworkPlatform) Kind() string   { return platform.KindXhxwork }
func (xhxworkPlatform) Routable() bool { return xhxwork.RoutableCount() > 0 }

// loomyPlatform 讯飞 Loomy 适配器（misakano loomy2api 引擎）。
type loomyPlatform struct{}

func (loomyPlatform) Kind() string   { return platform.KindLoomy }
func (loomyPlatform) Routable() bool { return loomy.RoutableCount() > 0 }

// freepiPlatform FreePI 静态适配器：Routable = 有参与路由的 key。
type freepiPlatform struct{}

func (freepiPlatform) Kind() string { return platform.KindFreepi }
func (freepiPlatform) Routable() bool {
	c := freepi.Get()
	for _, k := range c.Keys {
		if k != "" && c.RoutingEnabled(k) {
			return true
		}
	}
	return false
}

// registerStaticPlatformsInto 把静态平台注册进指定表（重建路径复用）。
// 漏注册的平台在 platformHasRoutableCredential 里会按"未注册 = 可路由"
// 放行，可路由性闸就形同虚设，新增平台务必在此登记。
func registerStaticPlatformsInto(r *platform.Registry) {
	r.Register(clinePlatform{})
	r.Register(workbuddyPlatform{})
	r.Register(zenPlatform{})
	r.Register(freepiPlatform{})
	r.Register(traeworkPlatform{})
	r.Register(xhxworkPlatform{})
	r.Register(loomyPlatform{})
}

// ReconcileOtherPlatforms 按当前 other 配置重建子平台注册：整表重建（静态
// 四平台 + 现存子平台逐slug）。other 配置变更（增删子平台）后调用；频率极低
// （面板子平台增删才触发），适配器全是无状态结构体，整表重建最简单。
func ReconcileOtherPlatforms() {
	fresh := platform.NewRegistry()
	registerStaticPlatformsInto(fresh)
	for i := range other.Get().Platforms {
		fresh.Register(otherPlatform{slug: other.Get().Platforms[i].Slug})
	}
	platformRegistry.ResetFrom(fresh)
}

// init 装配：静态平台注册。other 子平台动态：首次 Load 后由
// ReconcileOtherPlatforms 补齐（other.Load 的调用方负责触发）。
func init() {
	registerStaticPlatforms()
}

// ============ 目录能力点（platform.Catalog，2026-12-03 Phase 2）============
//
// 只给「目录条目」这一件事收口：黑名单批量封禁、面板单平台目录、/v1/models
// 聚合都改查 registry，新增平台实现一次即可接入，不必再逐处 switch。
// 各平台仍各自决定「有没有可路由凭据 / 返回哪些条目」——那是业务差异。

func (clinePlatform) ModelEntries() []map[string]any { return apiModelList() }
func (workbuddyPlatform) ModelEntries() []map[string]any {
	return gateway.WorkbuddyModelEntries()
}
func (zenPlatform) ModelEntries() []map[string]any { return zenModelList() }
func (freepiPlatform) ModelEntries() []map[string]any {
	return gateway.FreepiModelList()
}
func (traeworkPlatform) ModelEntries() []map[string]any {
	return gateway.TraeworkModelEntries()
}
func (xhxworkPlatform) ModelEntries() []map[string]any {
	return gateway.XhxworkModelEntries()
}
func (loomyPlatform) ModelEntries() []map[string]any {
	return gateway.LoomyModelEntries()
}
func (p otherPlatform) ModelEntries() []map[string]any {
	return gateway.OtherModelEntriesFor(p.slug)
}

// platformCatalogEntries 按平台键取目录条目（未注册或未实现 Catalog 返回 nil）。
// "other" 父键聚合全部子平台（批量封禁按父平台操作的历史口径）。
func platformCatalogEntries(kind string) []map[string]any {
	if kind == platOther {
		return otherModelList()
	}
	if c, ok := platformRegistry.Lookup(kind).(platform.Catalog); ok {
		return c.ModelEntries()
	}
	return nil
}
