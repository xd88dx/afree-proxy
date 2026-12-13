package app

// backup_handlers.go —— 备份面板端点（P4 从 cb 域拆回：panel 响应封装
// 属装配根职责；域逻辑在 internal/cb）。

import (
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/gateway"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"afree-proxy/internal/backup"
	"afree-proxy/internal/blacklist"
	"afree-proxy/internal/cline"
	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/other"
	"afree-proxy/internal/workbuddy"
)

// handleAdminConfigExport GET /admin/api/config/export
func handleAdminConfigExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	p := cline.LoadPool()
	cline.PoolMu.Lock()
	accounts := make([]*Account, len(p.Accounts))
	for i, a := range p.Accounts {
		cp := *a
		accounts[i] = &cp
	}
	// cline 统计快照同锁取（poolUsage 由 cline.PoolMu 保护）
	clineState := cline.StateBackupSnapshotLocked()
	cline.PoolMu.Unlock()
	clientKeys := gwconfig.GlobalClientKeys()

	pc := getProxyConfig()
	headers := make(map[string]string, len(pc.Headers))
	for k, v := range pc.Headers {
		headers[k] = v
	}

	loadZenSessions()
	zenSessMu.Lock()
	sessions := make(map[string]*zenSessionEntry, len(*zenSessions))
	for k, e := range *zenSessions {
		if e != nil {
			cp := *e
			sessions[k] = &cp
		}
	}
	zenSessMu.Unlock()

	// cline 走代理池开关：显式落盘（nil = 未设置 = 默认开启），导入按指针还原。
	clineUse := poolClineUseProxies()
	adminLog := poolAdminLogEnabled()
	catalogFeedOnly := globalClineCatalogFeedOnly()
	cb := backup.ConfigBackup{
		Version:                backup.ConfigBackupVersion,
		ExportedAt:             time.Now().UTC(),
		Accounts:               accounts,
		ClientKeys:             clientKeys,
		ClineUseProxies:        &clineUse,
		AdminLogEnabled:        &adminLog,
		ClineCatalogFeedOnly:   &catalogFeedOnly,
		Strategy:               gwconfig.GlobalStrategy(),
		Headers:                headers,
		Zen:                    backup.ZenBackupSnapshot(),
		ProxyPool:              snapshotProxyPool(),
		Proxy:                  getProxyBindingConfig(),
		Sessions:               sessions,
		Endpoints:              loadZenEndpointsFile(),
		Combos:                 listCombos(),
		WorkBuddy:              backup.ExportWorkbuddyBackup(),
		Other:                  other.Get(),
		Freepi:                 freepi.Get(),
		WorkBuddyProxies:       backup.ExportWorkbuddyProxyBindings(),
		ModelBlacklist:         backup.ExportModelBlacklist(),
		PlatformBlacklist:      blacklist.ExportPlatformBlacklist(),
		ExclusivePlatforms:     exclusive.Snapshot(),
		ZenDepAliases:          backup.ExportZenDepAliases(),
		ClineStreamRequired:    backup.ExportClineStreamRequired(),
		ToolRename:             gwconfig.GetToolRename(),
		ZenUseProxies:          gateway.PlatformUseProxies("zen"),
		WorkBuddyUseProxies:    gateway.PlatformUseProxies("workbuddy"),
		FreepiUseProxies:       gateway.PlatformUseProxies("freepi"),
		WorkBuddyAccountPrefs:  backup.ExportWorkbuddyAccountPrefs(),
		WorkBuddyDisplayOrder:  backup.ExportWorkbuddyDisplayOrder(),
		WorkBuddyShareOptimize: workbuddy.WkbdConfigShareOptimize(),
		State: &backup.StateBackup{
			Cline:       clineState,
			Zen:         zenStateBackupSnapshot(),
			Other:       other.StateSnapshotJSON(),
			Freepi:      freepi.StateSnapshotJSON(),
			ProxyHealth: proxyHealthBackupSnapshot(),
		},
	}
	// misakano 三平台（traework/xhxwork/loomy）：引擎 config/auths/意志文件与
	// 走池开关（2026-12-02 审计补接线——此前结构字段与导入辅助已存在，但
	// 导出/导入两端都未接线，勾选导入被静默忽略）。
	exportMisakano(&cb)
	cb.TraeworkUseProxies = gateway.PlatformUseProxies("traework")
	cb.XhxworkUseProxies = gateway.PlatformUseProxies("xhxwork")
	cb.LoomyUseProxies = gateway.PlatformUseProxies("loomy")
	// platforms 段（P4-1 v4）：平台数据的唯一序列化出口。从上面填好的
	// 具名字段派生；具名字段本身已 json:"-"，不会重复写入文件。
	// 派生失败按导出失败处理——宁可报错，也不静默少写一份。
	var encErr error
	cb.Platforms, encErr = backup.EncodePlatforms(&cb)
	if encErr != nil {
		writeAPI(w, http.StatusInternalServerError, apiResponse{Error: "encode platforms: " + encErr.Error()})
		return
	}
	// 独享过滤（P1-2 导出侧另一半）：具名字段本身已 json:"-" 不落盘，
	// 但顶层直写字段（Accounts/ClientKeys/ProxyPool/Proxy/Combos/
	// ModelBlacklist/ToolRename 等）不经 platforms 段；隐藏平台的段已在
	// EncodePlatforms 跳过，这里再清掉 State 内对应子段，防止经顶层
	// State 泄漏隐藏平台运行态。具名平台字段清零只影响本次导出副本。
	stripHiddenStateForExport(&cb)
	data, err := json.MarshalIndent(cb, "", "  ")
	if err != nil {
		writeAPI(w, http.StatusInternalServerError, apiResponse{Error: "marshal: " + err.Error()})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=afree-proxy-config-"+time.Now().Format("20060102")+".json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// stripHiddenStateForExport 清掉导出副本中隐藏平台的 State 子段
// （2026-12-12 审计 P1-2）：平台段已在 EncodePlatforms 跳过，但顶层
// State 直写文件，隐藏平台的运行态（冷却/用量等）仍会漏出。只清 State
// 子段（具名平台字段为 json:"-" 不落盘，无需再清）。
func stripHiddenStateForExport(cb *backup.ConfigBackup) {
	if cb.State == nil {
		return
	}
	if exclusive.IsHidden("cline") {
		cb.State.Cline = nil
	}
	if exclusive.IsHidden("zen") {
		cb.State.Zen = nil
	}
	if exclusive.IsHidden("other") {
		cb.State.Other = nil
	} else if len(cb.State.Other) > 0 {
		// 子平台级细筛（2026-12-13 审计）：父键未隐藏时再按 slug 摘除被独享
		// 隐藏的子平台状态（platforms 段已在 encodeOtherSegment 同口径过滤；
		// 顶层 State 直写文件，这里补齐防泄漏）。净化失败保守清零整段。
		if cleaned, err := backup.StripHiddenOtherStateSlugs(cb.State.Other); err == nil {
			cb.State.Other = cleaned
		} else {
			cb.State.Other = nil
		}
	}
	if exclusive.IsHidden("freepi") {
		cb.State.Freepi = nil
	}
}

// handleAdminConfigImport POST /admin/api/config/import
// body = 导出格式的 JSON；存在的段整体替换，缺失的段保持不动。
// 隔离护栏：导入的上游身份全部禁用（见文件头注释）。
func handleAdminConfigImport(w http.ResponseWriter, r *http.Request) {
	// ONLY_ROUTER 副本只读（2026-12-12 审计 P1-7）：导入会改写绑定/凭据，与只读副本口径冲突。
	if kit.OnlyRouter() {
		writeAPI(w, http.StatusConflict, apiResponse{Error: "ONLY_ROUTER=true: config import is disabled on read-only replica"})
		return
	}
	if r.Method != "POST" {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var cb backup.ConfigBackup
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxRequestBodyBytes())).Decode(&cb); err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	if !backup.ConfigBackupVersionOK(cb.Version) {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: fmt.Sprintf("unsupported backup version %d (want %d)", cb.Version, backup.ConfigBackupVersion)})
		return
	}
	// platforms 段（v4）：每个平台的数据只存在于 platforms.<kind> 段里，
	// 这里先摊回具名字段，后续导入逻辑与平台化之前完全同一条路径。
	// 没有 platforms 的旧文件已被版本闸拒绝，不会走到这里。
	if len(cb.Platforms) > 0 {
		if err := backup.DecodePlatforms(&cb); err != nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "decode platforms: " + err.Error()})
			return
		}
	}

	imported := map[string]int{}
	// 统计层开关（2026-11-03 三层口径）：勾选（缺省）= 本机统计随备份还原；
	// 取消勾选 = 统计保留本机现值。配置态与账号事实不受此开关影响，总是导入。
	includeStats := cb.ImportState == nil || *cb.ImportState

	// 导入流水线（R2）：步骤顺序本身带语义（wb 意志→auths→顺序回放、
	// zen 配置→会话、代理池→绑定），见 import_steps.go 的表与注释。
	runImportSteps(&importCtx{cb: &cb, imported: imported, includeStats: includeStats})

	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"imported": imported}})
}
