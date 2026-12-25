package app

import (
	"context"
	"strings"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/codearts"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/gateway"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/xhxwork"
	"afree-proxy/internal/zen"
)

// ============================================================================
// 平台注册表装配（2026-12-03 Phase 2 归一化）
//
// 每个平台注册一个 platform.Descriptor，把共享层要问的能力点（可路由/目录/
// 走池开关/探测/出口规则 kind/别名与封禁键合法性）收口到一张表。共享层只查
// registry，不再逐平台 switch——新增平台只改这里 + platform.Kind 常量。
//
// other 子平台是动态多实例：每个 slug 一个 "other:<slug>" 复合键，子平台增删
// 时 ReconcileOtherPlatforms 整表重建；另注册一个父键 "other" 承载走池开关/
// 探测/目录聚合（封禁与别名不允许父键，见 Descriptor 标志位）。
// ============================================================================

// platformRegistry 指向 platform.Default：app 与共享层共用同一张表，避免两套
// 注册表漂移（此前共享层拿不到 registry，只能各自 switch）。
var platformRegistry = platform.Default

func init() {
	registerStaticPlatformsInto(platformRegistry)
}

func registerStaticPlatformsInto(r *platform.Registry) {
	r.Register(clineDescriptor())
	r.Register(workbuddyDescriptor())
	r.Register(zenDescriptor())
	r.Register(freepiDescriptor())
	r.Register(traeworkDescriptor())
	r.Register(xhxworkDescriptor())
	r.Register(loomyDescriptor())
	r.Register(codeartsDescriptor())
	r.Register(otherParentDescriptor())
}

// ---- Cline ----

func clineDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:     platform.KindCline,
		LabelTxt:    "Cline",
		AdminPaths:  []string{"/admin/api/accounts", "/admin/api/models", "/admin/api/sso/import"},
		Prefixes:    platform.PrefixesOf(platform.KindCline),
		RuleKinds:   []string{"acc"},
		ClearKey:    "clineAccounts",
		ClearFn:     func() int { n, _ := clearPoolForDataDelete(); return n },
		ComboTarget: true,
		BanKeyValid: true,
		RoutableFn: func() bool {
			p := loadPool()
			poolMu.Lock()
			defer poolMu.Unlock()
			for _, a := range p.Accounts {
				if a != nil && accountStatusLocked(a) == "active" && accountPoolEnabled(a) {
					return true
				}
			}
			return false
		},
		EntriesFn: func() []map[string]any { return apiModelList() },
		UseProxiesFn: func() *bool {
			p := cline.LoadPool()
			cline.PoolMu.Lock()
			v := p.UseProxies
			cline.PoolMu.Unlock()
			if v == nil {
				return nil
			}
			copied := *v
			return &copied
		},
		SetUseProxiesFn: func(v *bool) {
			cline.MutateConfig(func(p *cline.AccountPool) { p.UseProxies = v })
		},
		ProbeFn: func(ctx context.Context, model string) (map[string]any, string) {
			p := loadPool()
			poolMu.Lock()
			var acc *Account
			for _, a := range p.Accounts {
				if a != nil && accountStatusLocked(a) == "active" && accountPoolEnabled(a) {
					acc = a
					break
				}
			}
			poolMu.Unlock()
			if acc == nil {
				return map[string]any{"ok": false, "model": model, "error": "no enabled cline account"}, "error"
			}
			return testAccount(ctx, acc)
		},
	}
}

// ---- WorkBuddy ----

func workbuddyDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:     platform.KindWorkBuddy,
		LabelTxt:    "WorkBuddy",
		AdminPaths:  []string{"/admin/api/workbuddy"},
		Prefixes:    platform.PrefixesOf(platform.KindWorkBuddy),
		RuleKinds:   []string{"wb"},
		ClearKey:    "workbuddyAccounts",
		ClearFn:     clearWorkbuddyAccountsForDataDelete,
		ComboTarget: true,
		BanKeyValid: true,
		RoutableFn: func() bool {
			if *workbuddySub == nil || (*workbuddySub).Pool == nil {
				return false
			}
			return len((*workbuddySub).Pool.AvailableUIDs()) > 0
		},
		EntriesFn: func() []map[string]any { return gateway.WorkbuddyModelEntries() },
		UseProxiesFn: func() *bool {
			return workbuddy.WkbdConfigUseProxies()
		},
		SetUseProxiesFn: func(v *bool) {
			workbuddy.MutateWkbdConfig(func(k *workbuddy.WkbdConfigData) { k.UseProxies = v })
		},
		ProbeFn: func(_ context.Context, model string) (map[string]any, string) {
			if *workbuddySub == nil || (*workbuddySub).Panel == nil {
				return map[string]any{"ok": false, "model": model, "error": "workbuddy subsystem not loaded"}, "error"
			}
			return (*workbuddySub).Panel.ProbeModel(model)
		},
	}
}

// ---- OpenCode / zen ----

func zenDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:     platform.KindZen,
		LabelTxt:    "OpenCode",
		AdminPaths:  []string{"/admin/api/opencode", "/admin/api/zen"},
		Prefixes:    platform.PrefixesOf(platform.KindZen),
		RuleKinds:   []string{"key"},
		ClearKey:    "opencodeKeys",
		ClearFn:     clearOpenCodeKeysForDataDelete,
		ComboTarget: true,
		BanKeyValid: true,
		RoutableFn: func() bool {
			cfg := getZenConfig()
			for _, k := range cfg.Keys {
				if k != "" && zenKeyRoutingEnabled(k) {
					return true
				}
			}
			return false
		},
		EntriesFn: func() []map[string]any { return zenModelList() },
		UseProxiesFn: func() *bool {
			return zen.ZenConfigUseProxies()
		},
		SetUseProxiesFn: func(v *bool) {
			zen.MutateZenConfigFile(func(z *zen.ZenConfigFileData) { z.ZenUseProxies = v })
		},
		ProbeFn: func(_ context.Context, model string) (map[string]any, string) {
			bare := model
			if i := strings.IndexByte(model, ':'); i >= 0 {
				bare = model[i+1:]
			}
			cfg := getZenConfig()
			for i, k := range cfg.Keys {
				if k == "" || !zenKeyRoutingEnabled(k) {
					continue
				}
				return testZenKey(k, i, bare)
			}
			return map[string]any{"ok": false, "model": model, "error": "no enabled zen key"}, "error"
		},
	}
}

// ---- FreePI ----

func freepiDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:     platform.KindFreepi,
		LabelTxt:    "FreePI",
		AdminPaths:  []string{"/admin/api/freepi"},
		Prefixes:    platform.PrefixesOf(platform.KindFreepi),
		RuleKinds:   []string{"freepi"},
		ClearKey:    "freepiKeys",
		ClearFn:     clearFreepiKeysForDataDelete,
		ComboTarget: true,
		BanKeyValid: true,
		RoutableFn: func() bool {
			c := freepi.Get()
			for _, k := range c.Keys {
				if k != "" && c.RoutingEnabled(k) {
					return true
				}
			}
			return false
		},
		EntriesFn:       func() []map[string]any { return gateway.FreepiModelList() },
		UseProxiesFn:    func() *bool { return freepi.CurrentUseProxies() },
		SetUseProxiesFn: func(v *bool) { freepi.SetConfigUseProxies(v) },
		ProbeFn: func(ctx context.Context, model string) (map[string]any, string) {
			return gateway.FreepiProbeModel(ctx, model)
		},
	}
}

// ---- vendor 面板族后加三平台 ----

func traeworkDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:     platform.KindTraework,
		LabelTxt:    "TraeWork",
		AdminPaths:  []string{"/admin/api/traework"},
		Prefixes:    platform.PrefixesOf(platform.KindTraework),
		RuleKinds:   []string{"traework"},
		ClearKey:    "traeworkAccounts",
		ClearFn:     func() int { return clearMisakanoAccountsForDataDelete("traework") },
		ComboTarget: true,
		BanKeyValid: true,
		RoutableFn:  func() bool { return traework.RoutableCount() > 0 },
		EntriesFn:   func() []map[string]any { return gateway.TraeworkModelEntries() },
		UseProxiesFn: func() *bool {
			return traework.UseProxies()
		},
		SetUseProxiesFn: func(v *bool) { traework.SetUseProxies(v) },
		ProbeFn: func(_ context.Context, model string) (map[string]any, string) {
			return gateway.MisakanoProbeModel(platform.KindTraework, model)
		},
	}
}

func xhxworkDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:     platform.KindXhxwork,
		LabelTxt:    "XhxWork",
		AdminPaths:  []string{"/admin/api/xhxwork"},
		Prefixes:    platform.PrefixesOf(platform.KindXhxwork),
		RuleKinds:   []string{"xhxwork"},
		ClearKey:    "xhxworkAccounts",
		ClearFn:     func() int { return clearMisakanoAccountsForDataDelete("xhxwork") },
		ComboTarget: true,
		BanKeyValid: true,
		RoutableFn:  func() bool { return xhxwork.RoutableCount() > 0 },
		EntriesFn:   func() []map[string]any { return gateway.XhxworkModelEntries() },
		UseProxiesFn: func() *bool {
			return xhxwork.UseProxies()
		},
		SetUseProxiesFn: func(v *bool) { xhxwork.SetUseProxies(v) },
		ProbeFn: func(_ context.Context, model string) (map[string]any, string) {
			return gateway.MisakanoProbeModel(platform.KindXhxwork, model)
		},
	}
}

func loomyDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:     platform.KindLoomy,
		LabelTxt:    "Loomy",
		AdminPaths:  []string{"/admin/api/loomy"},
		Prefixes:    platform.PrefixesOf(platform.KindLoomy),
		RuleKinds:   []string{"loomy"},
		ClearKey:    "loomyAccounts",
		ClearFn:     func() int { return clearMisakanoAccountsForDataDelete("loomy") },
		ComboTarget: true,
		BanKeyValid: true,
		RoutableFn:  func() bool { return loomy.RoutableCount() > 0 },
		EntriesFn:   func() []map[string]any { return gateway.LoomyModelEntries() },
		UseProxiesFn: func() *bool {
			return loomy.UseProxies()
		},
		SetUseProxiesFn: func(v *bool) { loomy.SetUseProxies(v) },
		ProbeFn: func(_ context.Context, model string) (map[string]any, string) {
			return gateway.MisakanoProbeModel(platform.KindLoomy, model)
		},
	}
}

func codeartsDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:         platform.KindCodearts,
		LabelTxt:        "CodeArts",
		AdminPaths:      []string{"/admin/api/codearts"},
		Prefixes:        platform.PrefixesOf(platform.KindCodearts),
		RuleKinds:       []string{"codearts"},
		ClearKey:        "codeartsAccounts",
		ClearFn:         func() int { return clearMisakanoAccountsForDataDelete("codearts") },
		ComboTarget:     true,
		BanKeyValid:     true,
		RoutableFn:      func() bool { return codearts.RoutableCount() > 0 },
		EntriesFn:       func() []map[string]any { return gateway.CodeartsModelEntries() },
		UseProxiesFn:    func() *bool { return codearts.UseProxies() },
		SetUseProxiesFn: func(v *bool) { codearts.SetUseProxies(v) },
		ProbeFn: func(_ context.Context, model string) (map[string]any, string) {
			return gateway.MisakanoProbeModel(platform.KindCodearts, model)
		},
	}
}

// ---- Other（父键：走池/探测/目录聚合；封禁与别名只认子平台键）----

func otherParentDescriptor() *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:     platform.KindOther,
		LabelTxt:    "Other",
		AdminPaths:  []string{"/admin/api/other"},
		RuleKinds:   nil, // 子平台规则 kind 由 exitpool 的 otherRuleKindsFn 动态提供
		ClearKey:    "otherKeys",
		ClearFn:     clearOtherKeysForDataDelete,
		ComboTarget: false,
		BanKeyValid: false,
		RoutableFn: func() bool {
			for _, p := range other.Get().Platforms {
				if otherPlatformHasRoutableKey(&p) {
					return true
				}
			}
			return false
		},
		EntriesFn:       func() []map[string]any { return gateway.OtherModelList() },
		UseProxiesFn:    func() *bool { return other.CurrentUseProxies() },
		SetUseProxiesFn: func(v *bool) { other.SetConfigUseProxies(v) },
		ProbeFn:         otherProbe,
	}
}

// otherProbe 按模型前缀定位子平台，取第一个参与路由的 key 探测。
func otherProbe(ctx context.Context, model string) (map[string]any, string) {
	pfx := model
	if i := strings.IndexByte(model, ':'); i >= 0 {
		pfx = model[:i]
	}
	p := other.PlatformByPrefix(pfx)
	if p == nil {
		return map[string]any{"ok": false, "model": model, "error": "unknown other sub-platform: " + pfx}, "error"
	}
	bare := model
	if i := strings.IndexByte(model, ':'); i >= 0 {
		bare = model[i+1:]
	}
	for i, k := range p.Keys {
		if !p.RoutingEnabled(k) {
			continue
		}
		return otherTestKey(p.Slug, i, bare)
	}
	return map[string]any{"ok": false, "model": model, "error": "no enabled key on " + p.Slug}, "error"
}

// otherSlugDescriptor other 子平台（仅 Routable/Catalog；父键能力由 otherParentDescriptor 承担）。
func otherSlugDescriptor(slug string) *platform.Descriptor {
	return &platform.Descriptor{
		KindKey:  platOtherPrefix + slug,
		LabelTxt: slug,
		RoutableFn: func() bool {
			return otherPlatformHasRoutableKey(other.PlatformBySlug(slug))
		},
		EntriesFn: func() []map[string]any {
			return gateway.OtherModelEntriesFor(slug)
		},
	}
}

// platOtherPrefix other 子平台复合键前缀（registry 键与封禁/路由判定同口径）。
const platOtherPrefix = "other:"

// ReconcileOtherPlatforms 按当前 other 配置重建子平台注册：整表重建（静态
// 平台 + 现存子平台逐 slug）。other 配置变更（增删子平台）后调用；频率极低。
func ReconcileOtherPlatforms() {
	fresh := platform.NewRegistry()
	registerStaticPlatformsInto(fresh)
	for i := range other.Get().Platforms {
		slug := other.Get().Platforms[i].Slug
		fresh.Register(otherSlugDescriptor(slug))
	}
	platformRegistry.ResetFrom(fresh)
}

// platformCatalogEntries 按平台键取目录条目（未注册或未实现 Catalog 返回 nil）。
func platformCatalogEntries(kind string) []map[string]any {
	if c, ok := platformRegistry.Lookup(kind).(platform.Catalog); ok {
		return c.ModelEntries()
	}
	return nil
}
