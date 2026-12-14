package app

import (
	"encoding/json"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/gateway"
	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/reqlog"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/xhxwork"
	"afree-proxy/internal/zen"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// POST /admin/api/data/delete-all
// 删除全部持久化数据：Cline 账号与客户端 key、默认模型、请求头、调度策略、
// OpenCode key/绑定/代理池、zen 粘性会话与端点学习结果、
// WorkBuddy 账号与代理绑定、自定义别名、cline 流式自学习结果、请求日志与用量统计。
// 仅保留运行基础设施（.Session-secret、运行日志），保证面板会话不被踢出。
//
// 复位口径（2026-11-27 审计 S11 落实）：**账号/凭据关联数据全清**——各平台
// key/账号、绑定、路由、冷却/记账/昵称、wb 账号意志（accountPrefs，否则同
// UID 重登旧禁用/昵称锁回填复活）、wb/trae 显示顺序、wb 权重优化任务开关与
// wkbd-state 台账、toolRename；**平台级行为设置保留**——baseURL/勾选目录/
// 走池开关/并发与重试、分域倍率、双黑名单表（可面板单独清）、出口池绑定段
// 与 zone 声明（代理域配置，随备份迁移）。zen 全出厂复位为既有口径（连
// baseURL/压缩设置一并复位）。
func handleAdminDeleteAllData(w http.ResponseWriter, r *http.Request) {
	// ONLY_ROUTER 副本只读（2026-12-12 审计 P1-7）：全量删除会清空本地凭据/绑定，副本禁止。
	if kit.OnlyRouter() {
		WriteAPI(w, http.StatusConflict, apiResponse{Error: "ONLY_ROUTER=true: data delete is disabled on read-only replica"})
		return
	}
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}

	// 平台凭据清理按注册表驱动（P4-2）：每个平台把清理函数挂在自己的
	// 描述符 ClearFn 上，这里只遍历——新增平台漏挂 ClearFn 时
	// TestDeleteAllDataCoversEveryPlatform 会红灯。
	// 顺序约束不变：各 clear* 内部完成「停引擎 → 删盘 → 重启 + 重挂出口」，
	// 不要把这段拆成两趟（misakano 的 flusher 会把刚删的 state 写回）。
	// 客户端 key 数要在清理前取（cline 的 ClearFn 会把它清零）。
	clientKeys := len(globalClientKeys())
	platformCounts := clearAllPlatformDataForDelete()

	// 非平台凭据类数据：仍显式调用（它们不属于任何平台的凭据）。
	// 独享守卫（2026-12-12 审计 P1-1）：zen 被隐藏时其 sessions/endpoints
	// 与代理池重置（内含 setZenConfig(defaultZenConfig()) 全量复位）一律
	// 跳过——此前循环跳过了 zen 的 ClearFn，这三项却无条件执行，等于在
	// 备用节点上把独享 zen 的凭据/端点学习结果删光，与「完全不碰」矛盾。
	sessions, endpoints := 0, 0
	if !exclusive.IsHidden("zen") {
		sessions = clearZenSessionsForDataDelete()
		endpoints = clearZenEndpointsForDataDelete()
	}
	proxies := clearProxyPoolForDataDelete()
	combos := clearCombosForDataDelete()
	streamLearned := clearClineStreamLearnedForDataDelete()
	toolRename := clearToolRenameForDataDelete()
	clearRequestLogsForDataDelete()

	data := map[string]any{
		"clientKeys":    clientKeys,
		"sessions":      sessions,
		"endpoints":     endpoints,
		"proxies":       proxies,
		"combos":        combos,
		"streamLearned": streamLearned,
		"toolRename":    toolRename,
	}
	for k, v := range platformCounts {
		data[k] = v
	}

	WriteAPI(w, http.StatusOK, apiResponse{
		Success: true,
		Message: "All persisted data deleted",
		Data:    data,
	})
}

// clearAllPlatformDataForDelete 遍历注册表调用各平台 ClearFn，返回
// 「响应字段名 → 清理计数」。跳过 other 子平台（其数据归父键 other），
// 备份节点上独享平台一律跳过——与 exclusive「数据保留且完全不碰」不变量
// 对齐（2026-12-11 审计）：注册表是全集表，隐藏判定在请求前置做，此前
// delete-all 绕开全部前置、会对独享平台执行停机→删盘→重启。
func clearAllPlatformDataForDelete() map[string]int {
	out := map[string]int{}
	for _, p := range platformRegistry.Slice() {
		kind := p.Kind()
		if strings.HasPrefix(kind, platOtherPrefix) {
			continue
		}
		if exclusive.IsHidden(kind) {
			continue
		}
		c, ok := p.(platform.Clearer)
		if !ok {
			continue
		}
		key := kind
		if kd, ok := p.(interface{ ClearDataKey() string }); ok {
			if k := kd.ClearDataKey(); k != "" {
				key = k
			}
		}
		out[key] = c.ClearData()
	}
	return out
}

// clearToolRenameForDataDelete 清空工具改名配置（afree-config.json 的
// toolRename 段）：全局配置开关的出厂复位口径与 strategy/headers/流式学习
// 一致（2026-11-25 补——上线时删除数据端点漏了这段，删完数据开关仍残留）。
// 返回清除时勾选的平台数。
func clearToolRenameForDataDelete() int {
	n := 0
	if c := gwconfig.GetToolRename(); c != nil {
		for _, on := range c.Platforms {
			if on {
				n++
			}
		}
	}
	gwconfig.MutateGlobalConfig(func(g *gwconfig.GlobalConfigData) { g.ToolRename = nil })
	return n
}

// clearPoolForDataDelete 清空账号池文件并重置其中的全局配置段：客户端 key、
// 默认模型、cline 走代理池开关、调度策略与请求头全部回到出厂值。内存中的
// 调度配置与默认模型一并复位，避免清完盘上数据后被内存旧值回写。
func clearPoolForDataDelete() (accounts, clientKeys int) {
	accounts = cline.ResetPoolForDataDelete(defaultProxyConfig().Headers)
	clientKeys = len(globalClientKeys())

	setProxyConfig(defaultProxyConfig())
	setGlobalClientKeys(nil)
	setGlobalAdminLogEnabled(false)
	setGlobalStrategy("round_robin")
	// 旧账号的刷新单飞句柄一并作废
	cline.ResetRefreshFlight()
	return accounts, clientKeys
}

func clearOpenCodeKeysForDataDelete() int {
	cfg := getZenConfig()
	n := len(cfg.Keys)
	next := *cfg
	// 清空 key 池即清空 zen 凭据：保留其余 OpenCode 配置（baseURL、压缩和
	// 代理策略），平台转为不可路由（目录隐藏、请求明确报错）。
	// 注意：整个"清空全部数据"流程随后还会跑 clearProxyPoolForDataDelete，那里把
	// zen 配置整体重置为出厂值——最终连 baseURL/压缩设置一并复位，与面板文案
	// 「Deletes ALL persisted data (... config)」一致；上面的"保留"语义只在
	// 单独调用本函数时成立。
	next.Keys = nil
	// key 池已清空，绑定表随之失效（绑定按 key 明文存，留着就是垃圾配置）。
	next.KeyBindings = nil
	setZenConfig(&next)
	// 冷却/记账痕迹一并清空（痕迹文件即时落盘）。
	zen.ClearZenUsage()
	return n
}

// clearZenSessionsForDataDelete 清空 zen 粘性会话（内存 + 落盘文件）。
func clearZenSessionsForDataDelete() int {
	return zen.ClearSessionsForDataDelete()
}

// clearZenEndpointsForDataDelete 删除端点学习结果文件，并把内存模型表中
// 学习器写下的 responses 定论回退到默认 chat（Upstream 清空）。目录 npm
// 播种的 responses（Source!="learned"）是目录固有决策，不回退——取代旧版
// 的"种子目录本身就是 responses 的模型不受影响"基线（种子快照已于
// 2026-11-11 整机制删除）。
func clearZenEndpointsForDataDelete() int {
	return zen.ClearEndpointsForDataDelete()
}

func clearWorkbuddyAccountsForDataDelete() int {
	n := 0
	if sub := *workbuddySub; sub != nil && sub.Pool != nil {
		p := sub.Pool
		statuses := p.List()
		n = len(statuses)
		auths := make([]struct {
			filePath string
		}, 0, len(statuses))
		for _, st := range statuses {
			if a := p.AuthByUID(st.UID); a != nil {
				auths = append(auths, struct{ filePath string }{filePath: a.FilePath})
			}
		}
		p.SyncToDir(nil)
		for _, a := range auths {
			if a.filePath == "" {
				continue
			}
			if err := os.Remove(a.filePath); err != nil && !os.IsNotExist(err) {
				log.Printf("workbuddy data delete: remove %s failed: %v", a.filePath, err)
			}
		}
		n = len(auths)
	}
	// wkbd 复位不依赖账号数（2026-11-27 审计 S11）：accountPrefs 账号意志随
	// UID 回填复活（AccountPrefProvider 在 auth 解析时回读本文件）、displayOrder
	// 同回放、shareOptimize 全局任务开关残留；wkbd-state 用量台账与 zen/other/
	// freepi 三平台 usage 随删全清的口径对齐。走池开关（useProxies）属平台
	// 行为设置，按端点口径保留。
	workbuddy.MutateWkbdConfig(func(k *workbuddy.WkbdConfigData) {
		k.AccountPrefs = nil
		k.DisplayOrder = nil
		k.ShareOptimize = nil
	})
	if sub := *workbuddySub; sub != nil {
		// 必须存 typed nil：atomic.Value.Store(nil) 会 panic
		// （sync/atomic: store of nil value into Value）。消费者
		// （StartWorkbuddyShareOptimizeLoop）已判 `!ok || sched == nil`。
		sub.ShareOptimizeSched.Store((*workbuddy.WbShareSched)(nil)) // 复位回默认行为（未配置语义）
		if sub.Usage != nil {
			if err := sub.Usage.ImportRaw([]byte(`{"buckets":[]}`)); err != nil {
				log.Printf("workbuddy data delete: usage ledger reset failed: %v", err)
			}
		}
	}
	clearAllWorkbuddyProxyBindings()
	return n
}

// clearProxyPoolForDataDelete 把 OpenCode 配置整体重置为出厂值（key、绑定、
// 代理池与别名全部清空），并清掉 cline 账号侧可能残留的代理绑定引用。
func clearProxyPoolForDataDelete() int {
	n := len(getProxyPool().Proxies)
	setProxyPool(defaultProxyPoolConfig())
	// zen 隐藏时不复位 zen 配置（P1-1）：setZenConfig(default) 会把独享
	// zen 的 keys/绑定静默清零。代理池本身是全局域，照常重置。
	if !exclusive.IsHidden("zen") {
		setZenConfig(defaultZenConfig())
		clearAllKeyProxies()
	}
	// cline 隐藏时不清空其账号绑定（同口径）：clearAllAccountProxies 只动
	// cline 账号的 ProxyMain/Backup 字段，隐藏平台数据保留不碰。
	if !exclusive.IsHidden("cline") {
		clearAllAccountProxies()
	}
	// 出口健康统计（独立 proxy-state.json）随代理池一并清空：列表已换，
	// 旧出口的成败样本没有保留价值（与编辑池即清零同一决策口径）。
	resetProxyHealthStats()
	return n
}

// clearCombosForDataDelete 清空全部自定义别名（内存 + combos.json）。
func clearCombosForDataDelete() int {
	return gateway.ClearCombosForDataDelete()
}

// clearClineStreamLearnedForDataDelete 清空 cline "必须流式"自学习结果
// （内存表 + cline-config.json 的 streamRequired 段，2026-11-17 迁入）。
func clearClineStreamLearnedForDataDelete() int {
	return cline.ClearStreamLearned()
}

// clearRequestLogsForDataDelete 清空请求日志与用量统计（内存 + 落盘文件）。
// 两个文件都是按次追加打开的，直接截断即可，无需处理打开句柄。
func clearRequestLogsForDataDelete() {
	reqlog.ClearForDataDelete()
}

// clearMisakanoAccountsForDataDelete 清空 misakano 三平台的账号事实：
// 删 auths/ 凭据文件 + 清路由表 + 池清空（traework/xhxwork 池有 Remove；
// 统一从平台配置文件删除 routing 段）。返回删除的凭据文件数。
func clearMisakanoAccountsForDataDelete(platform string) int {
	var dir, xcfgPath, statePath, usagePath string
	switch platform {
	case "traework":
		dir = traework.DataDir()
		xcfgPath = traework.XConfigPath()
		statePath, usagePath = traeworkStatePath(), traeworkUsagePath()
	case "xhxwork":
		dir = xhxwork.DataDir()
		xcfgPath = xhxwork.XConfigPath()
		statePath, usagePath = xhxworkStatePath(), xhxworkUsagePath()
	case "loomy":
		dir = loomy.DataDir()
		xcfgPath = loomy.XConfigPath()
		statePath, usagePath = loomyStatePath(), loomyUsagePath()
	default:
		return 0
	}
	// 先停引擎再删盘：池 flusher / usage 落盘会把刚删的 state/usage 写回来。
	// 删完重启，新池按空 auths 重建。
	switch platform {
	case "traework":
		traework.Stop()
		defer func() { _, _ = traework.Start(); applyPlatformEgress() }()
	case "xhxwork":
		xhxwork.Stop()
		defer func() { _, _ = xhxwork.Start(); applyPlatformEgress() }()
	case "loomy":
		loomy.Stop()
		defer func() { _, _ = loomy.Start(); applyPlatformEgress() }()
	}
	authsDir := filepath.Join(dir, "auths")
	entries, _ := os.ReadDir(authsDir)
	n := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if err := os.Remove(filepath.Join(authsDir, e.Name())); err != nil && !os.IsNotExist(err) {
			log.Printf("%s data delete: remove %s failed: %v", platform, e.Name(), err)
			continue
		}
		n++
	}
	// 路由表清零：盘上意志文件（域包 XConfigPath 单一事实源）+ 内存缓存
	// （否则后续 SetRouting* 会把缓存里的旧表整体回写，磁盘清理被撤销）。
	if raw, err := os.ReadFile(xcfgPath); err == nil {
		var m map[string]any
		if json.Unmarshal(raw, &m) == nil {
			delete(m, "routing")
			delete(m, "bindings")
			if out, err := json.MarshalIndent(m, "", "  "); err == nil {
				// 原子写（2026-12-14 审计）：路由表清零是删数据的一步，直写失败会
				// 留半截 JSON 让重启装载失败；失败只打日志，删除其余项照常进行。
				if werr := kit.AtomicWriteFileErr(xcfgPath, out); werr != nil {
					log.Printf("%s data delete: clear xconfig routing failed: %v", platform, werr)
				}
			}
		}
	}
	// 运行态也属“全部数据”：state.json（额度/冷却/签到/usedUSD）与
	// usage.jsonl（token 台账）此前漏删，清空后重启又会把旧额度带回来。
	for _, p := range []string{statePath, usagePath} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			log.Printf("%s data delete: remove %s failed: %v", platform, p, err)
		}
	}
	// 活池同步清空（wb SyncToDir(nil) 同款）：删盘不动池 = 清理后选号照常，
	// 重启前一切照旧。loomy 的 SyncToDir 只增不删，逐个 Remove。
	switch platform {
	case "traework":
		traework.ResetRoutingForDataDelete()
		if s := traework.Current(); s != nil && s.Pool != nil {
			s.Pool.SyncToDir(nil)
		}
	case "xhxwork":
		xhxwork.ResetRoutingForDataDelete()
		if s := xhxwork.Current(); s != nil && s.Pool != nil {
			s.Pool.SyncToDir(nil)
		}
	case "loomy":
		loomy.ResetRoutingForDataDelete()
		if s := loomy.Current(); s != nil && s.Pool != nil {
			for _, a := range s.Pool.All() {
				s.Pool.Remove(a.Name)
			}
		}
	}
	return n
}
