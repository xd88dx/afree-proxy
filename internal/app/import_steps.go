package app

// import_steps.go —— 备份导入的有序流水线（R2，2026-12-03）。
//
// 背景：导入原本是 handleAdminConfigImport 里约 400 行的顺序 if 链，
// 平台段与全局段交错，且**顺序本身带语义**：
//   - wb 账号意志必须在 wb auths 重扫之前落盘（重扫经 AccountPrefProvider
//     把意志带回内存）；
//   - wb 显示顺序必须在 auths 之后回放（SetOrder 会过滤池外 uid）；
//   - zen 配置必须先于 zen 粘性会话写入（否则被按 key 清理）；
//   - 代理池必须先于隔离/绑定段（排除表按导入池清理）；
//   - misakano 三平台最后统一 Stop→写盘→Start。
//
// 因此不能"遍历 map 顺序执行"。这里改成**显式有序步骤表**：每个步骤是一个
// 具名函数，平台步骤与全局步骤混在同一张表里按既定顺序排列。新增平台 =
// 在表里加一条步骤（通常就是一行），而不是在 400 行 if 链里找插入点。
//
// 顺序不变量由 TestImportStepsOrder 锁定：它断言步骤表的名称序列与改造前
// if 链的语义顺序一致，改序会红灯。

import (
	"encoding/json"
	"log"

	"afree-proxy/internal/backup"
	"afree-proxy/internal/blacklist"
	"afree-proxy/internal/cline"
	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/gateway"
	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/other"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/zen"
)

// importCtx 导入步骤的共享上下文。
type importCtx struct {
	cb           *backup.ConfigBackup
	imported     map[string]int
	includeStats bool
}

// importStep 一条导入步骤：名称用于顺序断言与日志，run 执行实际落盘。
type importStep struct {
	name string
	// kinds 该步骤承载的平台 kind（nil = 全局步骤，不属于单个平台）。
	// 只用于覆盖测试：每个注册平台必须至少有一个步骤，新增平台漏接会红灯。
	kinds []string
	run   func(*importCtx)
}

// importSteps 导入流水线（顺序即语义，勿随意重排；改序会让
// TestImportStepsOrder 红灯）。
var importSteps = []importStep{
	{"cline-accounts", []string{"cline"}, stepClineAccounts},
	{"global-clientkeys", nil, stepGlobalClientKeys},
	{"cline-flags", nil, stepClineFlags},
	{"global-strategy-headers", nil, stepStrategyHeaders},
	{"zen-config", []string{"zen"}, stepZenConfig},
	{"proxy-pool", nil, stepProxyPool},
	{"proxy-binding", nil, stepProxyBinding},
	{"zen-sessions", []string{"zen"}, stepZenSessions},
	{"zen-endpoints", []string{"zen"}, stepZenEndpoints},
	{"combos", nil, stepCombos},
	{"other-config", []string{"other"}, stepOtherConfig},
	{"freepi-config", []string{"freepi"}, stepFreepiConfig},
	{"workbuddy-prefs", []string{"workbuddy"}, stepWorkbuddyPrefs},
	{"workbuddy-display-order", []string{"workbuddy"}, stepWorkbuddyDisplayOrder},
	{"workbuddy-share-optimize", []string{"workbuddy"}, stepWorkbuddyShareOptimize},
	{"platform-use-proxies", nil, stepPlatformUseProxies},
	{"state", nil, stepState},
	{"blacklists", nil, stepBlacklists},
	{"tool-rename", nil, stepToolRename},
	{"workbuddy-backup", []string{"workbuddy"}, stepWorkbuddyBackup},
	{"workbuddy-order-replay", []string{"workbuddy"}, stepWorkbuddyOrderReplay},
	{"misakano", []string{"traework", "xhxwork", "loomy"}, stepMisakano},
}

// runImportSteps 按表执行导入。步骤 kinds 命中的平台若在本实例被隐藏
// （独享），整步跳过并记 skipped——导入不得把备份凭据/绑定写回隐藏平台
// 并重启其引擎（2026-12-12 审计 P1-2，与网关/目录隐藏口径对齐）。
// 全局步骤（kinds=nil）不受影响；同一步骤含多平台时（misakano 三平台
// 共用一行）按平台粒度在 stepMisakano 内部再过滤（见该函数）。
func runImportSteps(ic *importCtx) {
	for _, s := range importSteps {
		if len(s.kinds) == 1 && exclusive.IsHidden(s.kinds[0]) {
			ic.imported[s.kinds[0]+"Skipped"] = 1
			log.Printf("  config import: step %s skipped (platform %s is exclusive-hidden on this instance)", s.name, s.kinds[0])
			continue
		}
		s.run(ic)
	}
}

// ---- 各步骤（从 handleAdminConfigImport 原样搬迁，行为不变）----

func stepClineAccounts(ic *importCtx) {
	cb := ic.cb
	if cb.Accounts == nil {
		return
	}
	seen := map[string]bool{}
	accounts := make([]*Account, 0, len(cb.Accounts))
	for _, a := range cb.Accounts {
		if a == nil || (a.RefreshToken == "" && a.APIToken == "") {
			continue
		}
		if a.AccountID == "" || seen[a.AccountID] {
			a.AccountID = "acc_" + kit.RandHex(8)
		}
		seen[a.AccountID] = true
		// 隔离护栏：导入账号一律禁用参与轮换（poolEnabled 缺项 = 启用，
		// 必须显式写 false，不能靠清字段）。弹窗勾选"沿用启用状态"时保留
		// 备份内原状态（nil = 启用同口径）。
		if !cb.KeepEnabled["cline"] {
			off := false
			a.PoolEnabled = &off
		}
		accounts = append(accounts, a)
	}
	p := cline.LoadPool()
	cline.PoolMu.Lock()
	p.Accounts = accounts
	// 账号集合整体替换：清掉不在新集合里的孤儿痕迹（同 ID 账号的本机统计
	// 保留现值）。勾选统计时随后由 state 快照整体回填。
	valid := make(map[string]bool, len(accounts))
	for _, a := range accounts {
		valid[a.AccountID] = true
	}
	cline.PruneUsageLocked(valid)
	cline.PoolMu.Unlock()
	cline.ClearRefreshFlight()
	cline.SavePool()
	ic.imported["accounts"] = len(accounts)
}

func stepGlobalClientKeys(ic *importCtx) {
	if ic.cb.ClientKeys == nil {
		return
	}
	gwconfig.SetGlobalClientKeys(ic.cb.ClientKeys)
	ic.imported["clientKeys"] = len(ic.cb.ClientKeys)
}

func stepClineFlags(ic *importCtx) {
	cb := ic.cb
	if cb.ClineUseProxies != nil {
		setPlatformUseProxies("cline", cb.ClineUseProxies)
		ic.imported["clineUseProxies"] = 1
	}
	if cb.AdminLogEnabled != nil {
		setGlobalAdminLogEnabled(*cb.AdminLogEnabled)
		ic.imported["adminLogEnabled"] = 1
	}
	if cb.ClineCatalogFeedOnly != nil {
		setGlobalClineCatalogFeedOnly(*cb.ClineCatalogFeedOnly)
		ic.imported["clineCatalogFeedOnly"] = 1
	}
}

func stepStrategyHeaders(ic *importCtx) {
	cb := ic.cb
	if cb.Strategy == "" && cb.Headers == nil {
		return
	}
	cur := getProxyConfig()
	merged := &proxyConfigData{Headers: map[string]string{}}
	for k, v := range cur.Headers {
		merged.Headers[k] = v
	}
	switch cb.Strategy {
	case "round_robin", "fill", "random":
		gwconfig.SetGlobalStrategy(cb.Strategy)
	}
	// 与面板保存同口径校验（2026-12-12 审计 P2-5）：备份文件可被构造，
	// 含 CRLF/控制字符的头落盘后会污染上游请求。任一非法即整段拒绝
	// （只导策略），不静默跳过单条。
	for k, v := range cb.Headers {
		if !validHeaderName(k) || !validHeaderValue(v) {
			log.Printf("  config import: headers segment rejected (invalid header %q), keeping local headers", k)
			setProxyConfig(merged)
			persistProxyConfig(merged)
			ic.imported["strategy+headers"] = 1
			return
		}
	}
	for k, v := range cb.Headers {
		merged.Headers[k] = v
	}
	if len(cb.Headers) < len(merged.Headers) {
		log.Printf("  config import: headers merged (%d from backup, %d retained local-only)", len(cb.Headers), len(merged.Headers)-len(cb.Headers))
	}
	setProxyConfig(merged)
	persistProxyConfig(merged)
	ic.imported["strategy+headers"] = 1
}

func stepZenConfig(ic *importCtx) {
	cb := ic.cb
	if cb.Zen == nil {
		return
	}
	// 隔离护栏：导入的 zen key 一律显式禁用。KeyRoutingEnabled 缺项 =
	// 参与路由，必须逐 key 写 false 而不是清空表。先 normalize 让 Keys
	// 定型（SetZenConfig 内部还会再 normalize 一次，幂等）。
	normalizeZenKeys(cb.Zen)
	if !cb.KeepEnabled["zen"] {
		off := make(map[string]bool, len(cb.Zen.Keys))
		for _, k := range cb.Zen.Keys {
			off[k] = false
		}
		cb.Zen.KeyRoutingEnabled = off
	}
	zen.SetZenConfig(cb.Zen)
	ic.imported["zenKeys"] = len(cb.Zen.Keys)
}

func stepProxyPool(ic *importCtx) {
	if ic.cb.ProxyPool == nil {
		return
	}
	setProxyPool(ic.cb.ProxyPool)
	if len(ic.cb.ProxyPool.Proxies) > 0 {
		ic.imported["proxies"] = len(ic.cb.ProxyPool.Proxies)
	}
}

func stepProxyBinding(ic *importCtx) {
	cb := ic.cb
	if cb.Proxy == nil {
		return
	}
	next := *cb.Proxy
	// 自动分配规则的排除表按导入池清理一次：备份来自另一台机器时，池条目
	// 未必在本机存在，留着就是永不命中的垃圾配置。
	if len(next.ProxyExclusions) > 0 {
		// 先按 kind 白名单过滤：旧备份/手改文件里可能有非法 kind。
		clean := make(map[string][]string, len(next.ProxyExclusions))
		for p, kinds := range next.ProxyExclusions {
			var okKinds []string
			for _, k := range kinds {
				if proxyRuleKindValid(k) {
					okKinds = append(okKinds, k)
				}
			}
			if len(okKinds) > 0 {
				clean[p] = okKinds
			}
		}
		if len(clean) == 0 {
			clean = nil
		}
		next.ProxyExclusions = clean
	}
	if len(next.ProxyExclusions) > 0 && cb.ProxyPool != nil && len(cb.ProxyPool.Proxies) > 0 {
		next.ProxyExclusions = pruneProxyExclusions(next.ProxyExclusions, cb.ProxyPool.Proxies)
	}
	if len(next.ProxyExclusionsAll) > 0 && cb.ProxyPool != nil && len(cb.ProxyPool.Proxies) > 0 {
		next.ProxyExclusionsAll = pruneProxyEntries(next.ProxyExclusionsAll, cb.ProxyPool.Proxies)
	}
	// 上限表同样只保留正值（缺项/0/负数 = 不限）。
	if len(next.ProxyBindCaps) > 0 {
		caps := make(map[string]int, len(next.ProxyBindCaps))
		for k, v := range next.ProxyBindCaps {
			if proxyRuleKindValid(k) && v > 0 {
				caps[k] = v
			}
		}
		if len(caps) == 0 {
			caps = nil
		}
		next.ProxyBindCaps = caps
	}
	setProxyBindingConfig(&next)
	ic.imported["proxyBinding"] = 1
}

func stepZenSessions(ic *importCtx) {
	if ic.cb.Sessions == nil {
		return
	}
	zenSessMu.Lock()
	*zenSessions = map[string]*zenSessionEntry{}
	for k, e := range ic.cb.Sessions {
		if e == nil || e.Session == "" {
			continue
		}
		cp := *e
		(*zenSessions)[k] = &cp
	}
	*zenSessLoaded = true
	zenSessMu.Unlock()
	saveZenSessions()
	ic.imported["sessions"] = len(ic.cb.Sessions)
}

func stepZenEndpoints(ic *importCtx) {
	if ic.cb.Endpoints == nil {
		return
	}
	if n := applyZenEndpoints(ic.cb.Endpoints); n > 0 {
		saveZenEndpoints()
	}
	ic.imported["endpoints"] = len(ic.cb.Endpoints)
}

func stepCombos(ic *importCtx) {
	if ic.cb.Combos == nil {
		return
	}
	ic.imported["combos"] = gateway.ImportCombosBackup(ic.cb.Combos)
}

func stepOtherConfig(ic *importCtx) {
	cb := ic.cb
	if cb.Other == nil {
		return
	}
	// 与其它 key 池平台同口径：默认导入的 key 一律禁用（启用状态属导出方
	// 部署）；子平台在弹窗里逐个勾选沿用（key = "other:<slug>"）。
	ocfg := cb.Other
	// 子平台级隐藏过滤（2026-12-13 审计）：父键 "other" 未隐藏、但本实例独享
	// 隐藏单个子平台时，备份里的该子平台不得写回（父键守卫在 runImportSteps
	// 只看 "other"，这里按 slug 细筛，与导出侧 encodeOtherSegment 对称）。
	kept := make([]other.Platform, 0, len(ocfg.Platforms))
	for _, p := range ocfg.Platforms {
		if otherSlugHidden(p.Slug) {
			ic.imported["other:"+p.Slug+"Skipped"] = 1
			continue
		}
		kept = append(kept, p)
	}
	ocfgCopy := *ocfg
	ocfgCopy.Platforms = kept
	ocfg = &ocfgCopy
	nKeys := 0
	for i := range ocfg.Platforms {
		p := &ocfg.Platforms[i]
		if len(p.Keys) == 0 {
			continue
		}
		if p.KeyRoutingEnabled == nil {
			p.KeyRoutingEnabled = map[string]bool{}
		}
		if !cb.KeepEnabled["other:"+p.Slug] {
			for _, k := range p.Keys {
				p.KeyRoutingEnabled[k] = false
			}
		}
		nKeys += len(p.Keys)
	}
	other.Set(ocfg)
	// 子平台集合可能变化：重建 registry，否则新增 "other:<slug>" 未注册
	// 会按 fail-open 放行可路由性闸。
	ReconcileOtherPlatforms()
	ic.imported["otherKeys"] = nKeys
}

func stepFreepiConfig(ic *importCtx) {
	cb := ic.cb
	if cb.Freepi == nil {
		return
	}
	// freepi 同口径：默认导入的 key 一律禁用；勾选"沿用启用状态"才保留原表。
	fcfg := cb.Freepi
	nKeys := 0
	if len(fcfg.Keys) > 0 {
		if fcfg.KeyRoutingEnabled == nil {
			fcfg.KeyRoutingEnabled = map[string]bool{}
		}
		if !cb.KeepEnabled["freepi"] {
			for _, k := range fcfg.Keys {
				fcfg.KeyRoutingEnabled[k] = false
			}
		}
		nKeys = len(fcfg.Keys)
	}
	freepi.Set(fcfg)
	ic.imported["freepiKeys"] = nKeys
}

func stepWorkbuddyPrefs(ic *importCtx) {
	cb := ic.cb
	if len(cb.WorkBuddyProxies) > 0 {
		ic.imported["workBuddyProxies"] = backup.ImportWorkbuddyProxyBindings(cb.WorkBuddyProxies)
	}
	// 注意：WorkBuddyAccountPrefs 必须在 wb auths 段（stepWorkbuddyBackup 的
	// AuthLoadDir 重扫）之前落盘，重扫经 AccountPrefProvider 把意志带回内存。
	if cb.WorkBuddyAccountPrefs != nil {
		ic.imported["workbuddyAccountPrefs"] = backup.ImportWorkbuddyAccountPrefs(cb.WorkBuddyAccountPrefs)
	}
}

func stepWorkbuddyDisplayOrder(ic *importCtx) {
	if ic.cb.WorkBuddyDisplayOrder == nil {
		return
	}
	ic.imported["workbuddyDisplayOrder"] = backup.ImportWorkbuddyDisplayOrder(ic.cb.WorkBuddyDisplayOrder)
}

func stepWorkbuddyShareOptimize(ic *importCtx) {
	so := ic.cb.WorkBuddyShareOptimize
	if so == nil {
		return
	}
	workbuddy.MutateWkbdConfig(func(k *workbuddy.WkbdConfigData) { k.ShareOptimize = so })
	if workbuddy.WorkbuddySub != nil {
		(*workbuddy.WorkbuddySub).ShareOptimizeSched.Store(&workbuddy.WbShareSched{
			Enabled: so.Enabled,
			Cron:    so.Cron,
		})
	}
	ic.imported["workbuddyShareOptimize"] = 1
}

func stepPlatformUseProxies(ic *importCtx) {
	cb := ic.cb
	for _, kv := range []struct {
		key string
		v   *bool
	}{
		{"freepi", cb.FreepiUseProxies},
		{"zen", cb.ZenUseProxies},
		{"workbuddy", cb.WorkBuddyUseProxies},
		{"traework", cb.TraeworkUseProxies},
		{"xhxwork", cb.XhxworkUseProxies},
		{"loomy", cb.LoomyUseProxies},
	} {
		if exclusive.IsHidden(kv.key) {
			continue
		}
		if kv.v != nil {
			gateway.SetPlatformUseProxies(kv.key, kv.v)
			ic.imported[kv.key+"UseProxies"] = 1
		}
	}
}

func stepState(ic *importCtx) {
	st := ic.cb.State
	if st == nil {
		return
	}
	includeStats := ic.includeStats
	if st.Cline != nil && !exclusive.IsHidden("cline") {
		cline.PoolMu.Lock()
		if includeStats {
			cline.ImportStateBackupLocked(st.Cline)
		} else {
			importPoolStateFactsLocked(st.Cline)
		}
		savePoolUsageLocked()
		cline.PoolMu.Unlock()
	}
	if st.Zen != nil && !exclusive.IsHidden("zen") {
		if includeStats {
			importZenStateBackup(st.Zen)
		} else {
			importZenStateFacts(st.Zen)
		}
	}
	// JSON 包：勾选 = 整体替换（全量随备份）；不勾选 = 账号事实合并
	// （冷却表覆盖，本机统计键保留本机值）。
	mergeOrReplace := func(local, backupSeg json.RawMessage, importFn func(json.RawMessage) error, factKeys ...string) {
		if len(backupSeg) == 0 {
			return
		}
		if includeStats {
			_ = importFn(backupSeg)
			return
		}
		merged, err := backup.MergeStateFactsJSON(local, backupSeg, factKeys...)
		if err != nil {
			log.Printf("  config import: state facts merge failed — keeping local values: %v", err)
			return
		}
		_ = importFn(merged)
	}
	if len(st.Other) > 0 && !exclusive.IsHidden("other") {
		// 子平台级净化（2026-12-13 审计）：备份快照里被本实例独享隐藏的子平台
		// slug 整段摘除后再导入，两条路径（整体替换 / 事实合并）同口径。
		otherState := st.Other
		if cleaned, err := backup.StripHiddenOtherStateSlugs(otherState); err == nil {
			otherState = cleaned
		} else {
			log.Printf("  config import: other state hidden-slug strip failed — keeping local values: %v", err)
			otherState = nil
		}
		if len(otherState) > 0 {
			if includeStats {
				_ = other.ImportStateJSON(otherState)
			} else {
				// other 快照是嵌套形态 {"platforms":{slug:{cool,keyTokens}}}，
				// 必须按 slug 合并 cool；旧的顶层 cool 合并恒为空操作。
				merged, err := backup.MergeStateFactsNestedJSON(other.StateSnapshotJSON(), otherState, "platforms", "cool")
				if err != nil {
					log.Printf("  config import: other state facts merge failed — keeping local values: %v", err)
				} else {
					_ = other.ImportStateJSON(merged)
				}
			}
		}
	}
	// freepi 的 credits 余额快照属账号事实（key 级），不勾选统计也随备份迁移。
	if !exclusive.IsHidden("freepi") {
		mergeOrReplace(freepi.StateSnapshotJSON(), st.Freepi, freepi.ImportStateJSON, "credits")
	}
	if includeStats && st.ProxyHealth != nil {
		importProxyHealthBackup(st.ProxyHealth)
	}
	ic.imported["state"] = 1
}

func stepBlacklists(ic *importCtx) {
	cb := ic.cb
	if cb.ModelBlacklist != nil {
		backup.ImportModelBlacklist(cb.ModelBlacklist)
		ic.imported["modelBlacklist"] = len(cb.ModelBlacklist)
	}
	if cb.PlatformBlacklist != nil {
		blacklist.ImportPlatformBlacklist(cb.PlatformBlacklist)
		ic.imported["platformBlacklist"] = len(cb.PlatformBlacklist)
	}
	if cb.ExclusivePlatforms != nil {
		if err := exclusive.Set(cb.ExclusivePlatforms); err != nil {
			log.Printf("import exclusive platforms: %v", err)
		} else {
			ic.imported["exclusivePlatforms"] = len(cb.ExclusivePlatforms)
		}
	}
	if cb.ZenDepAliases != nil {
		backup.ImportZenDepAliases(cb.ZenDepAliases)
		ic.imported["zen.DepAliasesExport"] = len(cb.ZenDepAliases)
	}
	if cb.ClineStreamRequired != nil {
		backup.ImportClineStreamRequired(cb.ClineStreamRequired)
		ic.imported["clineStreamRequired"] = len(cb.ClineStreamRequired)
	}
}

func stepToolRename(ic *importCtx) {
	if ic.cb.ToolRename == nil {
		return
	}
	// 段存在才替换；段内容非法时保留本机现值并记日志。
	if err := gwconfig.SetToolRename(*ic.cb.ToolRename); err != nil {
		log.Printf("  config import: toolRename segment invalid (%v), keeping local values", err)
		return
	}
	ic.imported["toolRename"] = 1
}

func stepWorkbuddyBackup(ic *importCtx) {
	if ic.cb.WorkBuddy == nil {
		return
	}
	wbAuths, wbCfg := backup.ImportWorkbuddyBackup(ic.cb.WorkBuddy, ic.cb.KeepEnabled["wb"], ic.includeStats)
	if wbAuths < 0 {
		// 子系统未运行整段跳过（BK-2）：不伪报导入成功，记 skipped 明示缺口。
		ic.imported["workbuddySkipped"] = 1
		log.Printf("  config import: workbuddy subsystem not running, workbuddy segment skipped (no credentials written)")
	} else {
		ic.imported["workbuddyAuths"] = wbAuths
	}
	if wbCfg {
		ic.imported["workbuddyConfig"] = 1
	}
}

func stepWorkbuddyOrderReplay(ic *importCtx) {
	cb := ic.cb
	// 显示顺序回放必须在 auths 段之后：SetOrder 会过滤池外 uid，提前回放
	// 等于把未导入账号的位次丢给「未入序排尾」。
	if cb.WorkBuddy == nil || len(cb.WorkBuddyDisplayOrder) == 0 {
		return
	}
	if sub := workbuddy.WorkbuddySub; sub != nil && (*sub).Pool != nil {
		(*sub).Pool.SetOrder(cb.WorkBuddyDisplayOrder)
	}
}

func stepMisakano(ic *importCtx) {
	cb := ic.cb
	if cb.TraeworkConfig == nil && cb.XhxworkConfig == nil && cb.LoomyConfig == nil &&
		len(cb.TraeworkAccounts) == 0 && len(cb.XhxworkAccounts) == 0 && len(cb.LoomyAccounts) == 0 &&
		cb.TraeworkXConfig == nil && cb.XhxworkXConfig == nil && cb.LoomyXConfig == nil &&
		(cb.State == nil || (cb.State.Traework == nil && cb.State.Xhxwork == nil && cb.State.Loomy == nil)) {
		return
	}
	importMisakanoAccounts(cb, ic.imported, ic.includeStats)
}
