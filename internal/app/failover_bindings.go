package app

// 出口差分故障转移的平台绑定适配器（2026-11-24 用户定）。
//
// exitpool.OnPlatformScopedFailure 差分判定成立后需要：读该平台全部绑定对
// （判"未被绑定"严格候选）+ 把绑定故障出口的槽位改绑到替补。各平台的绑定
// 表住在各自配置文件、锁也归各域，适配器在此装配层统一实现并注册——依赖
// 方向 app → exitpool / app → 各平台包，均无环。
//
// Rebind 的 from 用别名等价匹配（SameAlias）：绑定行可能因订阅更新只保留
// 旧端口/凭据，备注名相同即同一代理；to 一律写池内当前地址。

import (
	"strings"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
	"afree-proxy/internal/workbuddy"
)

// ---- cline（绑定住账号字段 ProxyMain/ProxyBackup，cline-config.json）----

type clineFailoverBindings struct{}

func (clineFailoverBindings) Pairs() []exitpool.Binding {
	p := loadPool()
	poolMu.Lock()
	defer poolMu.Unlock()
	var out []exitpool.Binding
	for _, a := range p.Accounts {
		if a.ProxyMain != "" || a.ProxyBackup != "" {
			out = append(out, exitpool.Binding{Main: a.ProxyMain, Backup: a.ProxyBackup})
		}
	}
	return out
}

// Entries 带凭据标识与域（cline 无域语义，Realm 恒空）。
func (clineFailoverBindings) Entries() []exitpool.BindingEntry {
	p := loadPool()
	poolMu.Lock()
	defer poolMu.Unlock()
	var out []exitpool.BindingEntry
	for _, a := range p.Accounts {
		if a.ProxyMain != "" || a.ProxyBackup != "" {
			out = append(out, exitpool.BindingEntry{Key: a.AccountID, Main: a.ProxyMain, Backup: a.ProxyBackup, Realm: exitpool.DeclaredRealm("acc", ""), Kind: "acc"})
		}
	}
	return out
}

// Rebind 差分改绑：平台声明国内域时全部凭据不参与（2026-11-26 用户定自动
// 排除不参与国内凭据），返回 0。
func (clineFailoverBindings) Rebind(from, to string) int {
	if exitpool.DeclaredRealm("acc", "") == "cn" {
		return 0
	}
	return (clineFailoverBindings{}).RebindAll(from, to)
}

// RebindAll 无域过滤的改绑（订阅换端口绑定行跟随迁移用）。
func (clineFailoverBindings) RebindAll(from, to string) int {
	p := loadPool()
	poolMu.Lock()
	defer poolMu.Unlock()
	n := 0
	for _, a := range p.Accounts {
		if a.ProxyMain != "" && exitpool.SameAlias(a.ProxyMain, from) {
			a.ProxyMain = to
			n++
		}
		if a.ProxyBackup != "" && exitpool.SameAlias(a.ProxyBackup, from) {
			a.ProxyBackup = to
			n++
		}
	}
	if n > 0 {
		// 配置态显式落盘（同 setAccountProxyBinding 口径）。
		savePoolLocked()
	}
	return n
}

// ---- zen key（绑定住 zen-config.json KeyBindings）----

type zenFailoverBindings struct{}

func (zenFailoverBindings) Pairs() []exitpool.Binding {
	cfg := getZenConfig()
	var out []exitpool.Binding
	for _, b := range cfg.KeyBindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, exitpool.Binding{Main: b.Main, Backup: b.Backup})
		}
	}
	return out
}

// Entries 带凭据标识与域（2026-11-26 补 Realm/Kind：zen 适配器只服务 "key"
// kind；平台声明国内域时 Realm=cn 使重排冻结段生效——此前漏填会让声明 cn 的
// zen 条目照常参与修复段，靠 RebindMain 的整平台守卫兜底）。
func (zenFailoverBindings) Entries() []exitpool.BindingEntry {
	cfg := getZenConfig()
	var out []exitpool.BindingEntry
	for k, b := range cfg.KeyBindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, exitpool.BindingEntry{Key: k, Main: b.Main, Backup: b.Backup,
				Realm: exitpool.DeclaredRealm("key", ""), Kind: "key"})
		}
	}
	return out
}

// Rebind 差分改绑：平台声明国内域时全部 key 不参与（2026-11-26 用户定）。
func (zenFailoverBindings) Rebind(from, to string) int {
	if exitpool.DeclaredRealm("key", "") == "cn" {
		return 0
	}
	return (zenFailoverBindings{}).RebindAll(from, to)
}

// RebindAll 无域过滤的改绑（订阅迁移用）。
func (zenFailoverBindings) RebindAll(from, to string) int {
	cfg := getZenConfig()
	if len(cfg.KeyBindings) == 0 {
		return 0
	}
	bindings := make(map[string]exitpool.Binding, len(cfg.KeyBindings))
	for k, v := range cfg.KeyBindings {
		bindings[k] = v
	}
	n := 0
	for k, v := range bindings {
		if v.Main != "" && exitpool.SameAlias(v.Main, from) {
			v.Main = to
			n++
		}
		if v.Backup != "" && exitpool.SameAlias(v.Backup, from) {
			v.Backup = to
			n++
		}
		bindings[k] = v
	}
	if n > 0 {
		setZenKeyBindings(bindings)
	}
	return n
}

// ---- workbuddy（绑定住 wkbd-config.json bindings 段）----

type wbFailoverBindings struct{}

func (wbFailoverBindings) Pairs() []exitpool.Binding {
	workbuddy.WbProxyMu.Lock()
	defer workbuddy.WbProxyMu.Unlock()
	workbuddy.LoadWorkbuddyProxyBindingsLocked()
	var out []exitpool.Binding
	for _, b := range workbuddy.WbProxyBindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, exitpool.Binding{Main: b.Main, Backup: b.Backup})
		}
	}
	return out
}

// Entries 带凭据标识与域：realm 从 vendor 账号池按 uid 反查（auth.Realm()，
// cn/global；查询失败按空域处理——宁可不跳过不误跳过）。
func (wbFailoverBindings) Entries() []exitpool.BindingEntry {
	workbuddy.WbProxyMu.Lock()
	defer workbuddy.WbProxyMu.Unlock()
	workbuddy.LoadWorkbuddyProxyBindingsLocked()
	var out []exitpool.BindingEntry
	for uid, b := range workbuddy.WbProxyBindings {
		if b.Main == "" && b.Backup == "" {
			continue
		}
		realm := ""
		if workbuddy.WorkbuddySub != nil && workbuddy.WorkbuddySub.Pool != nil {
			if a := workbuddy.WorkbuddySub.Pool.AuthByUID(uid); a != nil {
				realm = a.Realm()
			}
		}
		out = append(out, exitpool.BindingEntry{Key: uid, Main: b.Main, Backup: b.Backup, Realm: exitpool.DeclaredRealm("wb", realm), Kind: "wb"})
	}
	return out
}

// wbRealmOf wb 凭据的原始区域（auth.Realm，cn/global；查询失败按空域）。
func wbRealmOf(uid string) string {
	if workbuddy.WorkbuddySub != nil && workbuddy.WorkbuddySub.Pool != nil {
		if a := workbuddy.WorkbuddySub.Pool.AuthByUID(uid); a != nil {
			return a.Realm()
		}
	}
	return ""
}

// Rebind 差分改绑：声明国内域的凭据槽位跳过（2026-11-26 用户定）。
func (wbFailoverBindings) Rebind(from, to string) int { return wbRebind(from, to, true) }

// RebindAll 无域过滤的改绑（订阅迁移用）。
func (wbFailoverBindings) RebindAll(from, to string) int { return wbRebind(from, to, false) }

func wbRebind(from, to string, skipCN bool) int {
	workbuddy.WbProxyMu.Lock()
	defer workbuddy.WbProxyMu.Unlock()
	workbuddy.LoadWorkbuddyProxyBindingsLocked()
	n := 0
	for uid, b := range workbuddy.WbProxyBindings {
		if skipCN && exitpool.DeclaredRealm("wb", wbRealmOf(uid)) == "cn" {
			continue
		}
		if b.Main != "" && exitpool.SameAlias(b.Main, from) {
			b.Main = to
			n++
		}
		if b.Backup != "" && exitpool.SameAlias(b.Backup, from) {
			b.Backup = to
			n++
		}
		workbuddy.WbProxyBindings[uid] = b
	}
	if n > 0 {
		workbuddy.SaveWorkbuddyProxyBindingsLocked()
	}
	return n
}

// ---- misakano traework（per-账号绑定真实现，2026-12-02 L2；照 wbFailoverBindings）----

type traeworkFailoverBindings struct{}

func (traeworkFailoverBindings) Pairs() []exitpool.Binding {
	var out []exitpool.Binding
	for _, b := range traework.TraeworkProxyBindingPairs() {
		if b.Main != "" || b.Backup != "" {
			out = append(out, exitpool.Binding{Main: b.Main, Backup: b.Backup})
		}
	}
	return out
}

func (traeworkFailoverBindings) Entries() []exitpool.BindingEntry {
	var out []exitpool.BindingEntry
	for _, e := range traework.TraeworkProxyBindingEntries() {
		out = append(out, exitpool.BindingEntry{Key: e.Key, Main: e.Main, Backup: e.Backup, Realm: e.Realm, Kind: "traework"})
	}
	return out
}

func (traeworkFailoverBindings) Rebind(from, to string) int { return traework.TraeworkRebind(from, to, true) }

func (traeworkFailoverBindings) RebindAll(from, to string) int { return traework.TraeworkRebind(from, to, false) }

func (traeworkFailoverBindings) RebindMain(ruleKind, from, to string) int {
	return traework.TraeworkRebindMain(ruleKind, from, to)
}

// ---- misakano xhxwork(per-账号绑定真实现,2026-12-02 L2b;xhx 无 realm 维度)----

type xhxworkFailoverBindings struct{}

func (xhxworkFailoverBindings) Pairs() []exitpool.Binding {
	var out []exitpool.Binding
	for _, b := range xhxwork.XhxworkProxyBindingPairs() {
		if b.Main != "" || b.Backup != "" {
			out = append(out, exitpool.Binding{Main: b.Main, Backup: b.Backup})
		}
	}
	return out
}

func (xhxworkFailoverBindings) Entries() []exitpool.BindingEntry {
	var out []exitpool.BindingEntry
	for _, e := range xhxwork.XhxworkProxyBindingEntries() {
		out = append(out, exitpool.BindingEntry{Key: e.Key, Main: e.Main, Backup: e.Backup, Realm: e.Realm, Kind: "xhxwork"})
	}
	return out
}

func (xhxworkFailoverBindings) Rebind(from, to string) int { return xhxwork.XhxworkRebind(from, to, true) }

func (xhxworkFailoverBindings) RebindAll(from, to string) int { return xhxwork.XhxworkRebind(from, to, false) }

func (xhxworkFailoverBindings) RebindMain(ruleKind, from, to string) int {
	return xhxwork.XhxworkRebindMain(ruleKind, from, to)
}

// ---- misakano loomy(per-账号绑定真实现,2026-12-02 L2c;键=账号名,无 realm)----

type loomyFailoverBindings struct{}

func (loomyFailoverBindings) Pairs() []exitpool.Binding {
	var out []exitpool.Binding
	for _, b := range loomy.LoomyProxyBindingPairs() {
		if b.Main != "" || b.Backup != "" {
			out = append(out, exitpool.Binding{Main: b.Main, Backup: b.Backup})
		}
	}
	return out
}

func (loomyFailoverBindings) Entries() []exitpool.BindingEntry {
	var out []exitpool.BindingEntry
	for _, e := range loomy.LoomyProxyBindingEntries() {
		out = append(out, exitpool.BindingEntry{Key: e.Key, Main: e.Main, Backup: e.Backup, Realm: e.Realm, Kind: "loomy"})
	}
	return out
}

func (loomyFailoverBindings) Rebind(from, to string) int { return loomy.LoomyRebind(from, to, true) }

func (loomyFailoverBindings) RebindAll(from, to string) int { return loomy.LoomyRebind(from, to, false) }

func (loomyFailoverBindings) RebindMain(ruleKind, from, to string) int {
	return loomy.LoomyRebindMain(ruleKind, from, to)
}

// ---- other 子平台（绑定住 other-config.json 各平台 KeyBindings）----

type otherFailoverBindings struct{}

func (otherFailoverBindings) Pairs() []exitpool.Binding {
	var out []exitpool.Binding
	for i := range other.Get().Platforms {
		for _, b := range other.Get().Platforms[i].KeyBindings {
			if b.Main != "" || b.Backup != "" {
				out = append(out, exitpool.Binding{Main: b.Main, Backup: b.Backup})
			}
		}
	}
	return out
}

// Entries 带凭据标识与域：realm = 子平台 Realm 字段（2026-11-26 用户定，
// SenseNova 等国内服务标 cn）。
func (otherFailoverBindings) Entries() []exitpool.BindingEntry {
	var out []exitpool.BindingEntry
	for i := range other.Get().Platforms {
		p := other.Get().Platforms[i]
		for k, b := range p.KeyBindings {
			if b.Main != "" || b.Backup != "" {
				out = append(out, exitpool.BindingEntry{Key: p.Slug + "/" + k, Main: b.Main, Backup: b.Backup, Realm: exitpool.DeclaredRealm("other:"+p.Slug, ""), Kind: "other:" + p.Slug})
			}
		}
	}
	return out
}

// Rebind 差分改绑：声明国内域的子平台跳过（2026-11-26 用户定）。
func (otherFailoverBindings) Rebind(from, to string) int { return otherRebind(from, to, true) }

// RebindAll 无域过滤的改绑（订阅迁移用）。
func (otherFailoverBindings) RebindAll(from, to string) int { return otherRebind(from, to, false) }

func otherRebind(from, to string, skipCN bool) int {
	n := 0
	for i := range other.Get().Platforms {
		p := other.Get().Platforms[i]
		if len(p.KeyBindings) == 0 {
			continue
		}
		if skipCN && exitpool.DeclaredRealm("other:"+p.Slug, "") == "cn" {
			continue
		}
		next := other.ClonePlatform(&p)
		changed := false
		for k, v := range next.KeyBindings {
			if v.Main != "" && exitpool.SameAlias(v.Main, from) {
				v.Main = to
				n++
				changed = true
			}
			if v.Backup != "" && exitpool.SameAlias(v.Backup, from) {
				v.Backup = to
				n++
				changed = true
			}
			next.KeyBindings[k] = v
		}
		if changed {
			otherReplacePlatform(next)
		}
	}
	return n
}

// ---- freepi（绑定住 freepi-config.json KeyBindings）----

type freepiFailoverBindings struct{}

func (freepiFailoverBindings) Pairs() []exitpool.Binding {
	var out []exitpool.Binding
	for _, b := range freepi.Get().KeyBindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, exitpool.Binding{Main: b.Main, Backup: b.Backup})
		}
	}
	return out
}

// Entries 带凭据标识与域（2026-11-26 补 Realm/Kind：freepi 适配器只服务
// "freepi" kind；平台声明国内域时 Realm=cn 使重排冻结段生效——此前漏填会让
// 声明 cn 的 freepi 条目照常参与修复段，靠 RebindMain 的整平台守卫兜底）。
func (freepiFailoverBindings) Entries() []exitpool.BindingEntry {
	var out []exitpool.BindingEntry
	for k, b := range freepi.Get().KeyBindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, exitpool.BindingEntry{Key: k, Main: b.Main, Backup: b.Backup,
				Realm: exitpool.DeclaredRealm("freepi", ""), Kind: "freepi"})
		}
	}
	return out
}

// Rebind 差分改绑：平台声明国内域时全部 key 不参与（2026-11-26 用户定）。
func (freepiFailoverBindings) Rebind(from, to string) int {
	if exitpool.DeclaredRealm("freepi", "") == "cn" {
		return 0
	}
	return (freepiFailoverBindings{}).RebindAll(from, to)
}

// RebindAll 无域过滤的改绑（订阅迁移用）。
func (freepiFailoverBindings) RebindAll(from, to string) int {
	cur := freepi.Get()
	if len(cur.KeyBindings) == 0 {
		return 0
	}
	next := freepi.CloneConfig(cur)
	n := 0
	for k, v := range next.KeyBindings {
		if v.Main != "" && exitpool.SameAlias(v.Main, from) {
			v.Main = to
			n++
		}
		if v.Backup != "" && exitpool.SameAlias(v.Backup, from) {
			v.Backup = to
			n++
		}
		next.KeyBindings[k] = v
	}
	if n > 0 {
		freepi.Set(next)
	}
	return n
}

// ---- misakano 面板族三平台（traework/xhxwork/loomy）：配置住各自
// 意志文件（tw-config/xhx-config/loomy-config.json）的 useProxies/routing 段。
// 出口语义只有平台级走池开关，无 per-key 绑定表——占位适配器让 failover 修复
// 段跳过三平台而不是误报"无适配器"（2026-12-02 审计勘正：面板绑定列已摘除）。----

// passthroughFailoverBindings misakano 三平台占位适配器：绑定住引擎内部
// （vendor upstream client 字段按平台级动态出口解析），差分改绑面不覆盖。
type passthroughFailoverBindings struct{}

func (passthroughFailoverBindings) Pairs() []exitpool.Binding                { return nil }
func (passthroughFailoverBindings) Entries() []exitpool.BindingEntry         { return nil }
func (passthroughFailoverBindings) RebindMain(ruleKind, from, to string) int { return 0 }
func (passthroughFailoverBindings) Rebind(from, to string) int               { return 0 }
func (passthroughFailoverBindings) RebindAll(from, to string) int            { return 0 }

// RegisterFailoverAdapters 装配根注册：各平台适配器 + other 子平台枚举。
// 由 app 启动序列调用（Setup 内，代理域初始化后）。
func RegisterFailoverAdapters() {
	exitpool.RegisterFailoverBindings("acc", clineFailoverBindings{})
	exitpool.RegisterFailoverBindings("key", zenFailoverBindings{})
	exitpool.RegisterFailoverBindings("wb", wbFailoverBindings{})
	exitpool.RegisterFailoverBindings("freepi", freepiFailoverBindings{})
	// misakano 三平台：traework 已补 per-账号绑定真实现（2026-12-02 L2）；
	// xhxwork/loomy 仍是空适配器占位（绑定住引擎内部，差分改绑不覆盖）。
	exitpool.RegisterFailoverBindings("traework", traeworkFailoverBindings{})
	exitpool.RegisterFailoverBindings("xhxwork", xhxworkFailoverBindings{})
	exitpool.RegisterFailoverBindings("loomy", loomyFailoverBindings{})
	exitpool.RegisterFailoverBindings("other", otherFailoverBindings{})
	exitpool.RegisterOtherRuleKinds(func() []string {
		var out []string
		for _, p := range other.Get().Platforms {
			out = append(out, "other:"+p.Slug)
		}
		return out
	})
}

// ---- RebindMain（只改 Main 槽，backup 原样——定时重排专用，2026-11-26）----

// mainSlotMatch RebindMain 的槽位匹配（2026-11-26 修）：
//   - from = 直连哨兵（reorder 对"排除直连"行的修复）→ 匹配 IsDirect 主槽；
//   - 否则按别名匹配（订阅换端口的 SameAlias 语义）。
//
// 目标 to 与本行备用槽同代理时返回 false——ValidateBinding 禁止主备同代理，
// 重排的候选集不排除本行备用槽，不加守卫会落盘非法绑定。
func mainSlotMatch(main, backup, from, to string) bool {
	if exitpool.IsDirect(from) {
		if !exitpool.IsDirect(main) {
			return false
		}
	} else if main == "" || !exitpool.SameAlias(main, from) {
		return false
	}
	return backup == "" || exitpool.IsDirect(backup) || !exitpool.SameAlias(backup, to)
}

func (clineFailoverBindings) RebindMain(ruleKind, from, to string) int {
	// 平台声明国内域时全部账号不参与（cn 冻结与 Rebind 同口径，2026-11-26）：
	// URL 级替换会把同出口上的 cn 冻结行一并改走。
	if exitpool.DeclaredRealm("acc", "") == "cn" {
		return 0
	}
	p := loadPool()
	poolMu.Lock()
	defer poolMu.Unlock()
	n := 0
	for _, a := range p.Accounts {
		if mainSlotMatch(a.ProxyMain, a.ProxyBackup, from, to) {
			a.ProxyMain = to
			n++
		}
	}
	if n > 0 {
		savePoolLocked()
	}
	return n
}

func (zenFailoverBindings) RebindMain(ruleKind, from, to string) int {
	// 平台声明国内域时全部 key 不参与（cn 冻结与 Rebind 同口径，2026-11-26）。
	if exitpool.DeclaredRealm("key", "") == "cn" {
		return 0
	}
	cfg := getZenConfig()
	if len(cfg.KeyBindings) == 0 {
		return 0
	}
	bindings := make(map[string]exitpool.Binding, len(cfg.KeyBindings))
	for k, v := range cfg.KeyBindings {
		bindings[k] = v
	}
	n := 0
	for k, v := range bindings {
		if mainSlotMatch(v.Main, v.Backup, from, to) {
			v.Main = to
			n++
			bindings[k] = v
		}
	}
	if n > 0 {
		setZenKeyBindings(bindings)
	}
	return n
}

func (wbFailoverBindings) RebindMain(ruleKind, from, to string) int {
	workbuddy.WbProxyMu.Lock()
	defer workbuddy.WbProxyMu.Unlock()
	workbuddy.LoadWorkbuddyProxyBindingsLocked()
	n := 0
	for uid, b := range workbuddy.WbProxyBindings {
		// 行级域过滤（2026-11-26 修）：声明国内域的凭据槽位跳过——URL 级替换
		// 会把同出口上的 cn 冻结行一并改走，违背"国内凭据不参与自动化"。
		if exitpool.DeclaredRealm("wb", wbRealmOf(uid)) == "cn" {
			continue
		}
		if mainSlotMatch(b.Main, b.Backup, from, to) {
			b.Main = to
			n++
			workbuddy.WbProxyBindings[uid] = b
		}
	}
	if n > 0 {
		workbuddy.SaveWorkbuddyProxyBindingsLocked()
	}
	return n
}

func (otherFailoverBindings) RebindMain(ruleKind, from, to string) int {
	// 按 ruleKind（other:<slug>）过滤子平台（2026-11-26 修）：聚合适配器的
	// 改绑只动目标子平台，否则定时重排会跨子平台洗牌。ruleKind 不是
	// other:<slug> 形态时退回全子平台（差分语义）。
	slug := strings.TrimPrefix(ruleKind, "other:")
	perSlug := strings.HasPrefix(ruleKind, "other:") && slug != ""
	n := 0
	for i := range other.Get().Platforms {
		p := other.Get().Platforms[i]
		if perSlug && p.Slug != slug {
			continue
		}
		if len(p.KeyBindings) == 0 {
			continue
		}
		// 子平台声明国内域时整平台不参与（cn 冻结与 otherRebind 同口径，
		// 2026-11-26 修）。
		if exitpool.DeclaredRealm("other:"+p.Slug, "") == "cn" {
			continue
		}
		next := other.ClonePlatform(&p)
		changed := false
		for k, v := range next.KeyBindings {
			if mainSlotMatch(v.Main, v.Backup, from, to) {
				v.Main = to
				n++
				changed = true
			}
			next.KeyBindings[k] = v
		}
		if changed {
			otherReplacePlatform(next)
		}
	}
	return n
}

func (freepiFailoverBindings) RebindMain(ruleKind, from, to string) int {
	// 平台声明国内域时全部 key 不参与（cn 冻结与 Rebind 同口径，2026-11-26）。
	if exitpool.DeclaredRealm("freepi", "") == "cn" {
		return 0
	}
	cur := freepi.Get()
	if len(cur.KeyBindings) == 0 {
		return 0
	}
	next := freepi.CloneConfig(cur)
	n := 0
	for k, v := range next.KeyBindings {
		if mainSlotMatch(v.Main, v.Backup, from, to) {
			v.Main = to
			n++
		}
		next.KeyBindings[k] = v
	}
	if n > 0 {
		freepi.Set(next)
	}
	return n
}
