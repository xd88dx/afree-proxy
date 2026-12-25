package app

import (
	"afree-proxy/internal/panel"
	"afree-proxy/internal/reqlog"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/keypool"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/platform"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// panel.AdminCORS 管理路由的跨域策略：SPA 是同源的，管理员 API 无需 CORS。
// 不回显 Access-Control-Allow-Origin —— 通配符会让任意网页在无密码模式
// （默认本机部署）下读写 /admin/api/*（含导出 refresh token、删除全部账号）。
// OPTIONS 预检在认证前短路。
//
// 同时做 CSRF 防线。本面板不使用 CSRF token，靠两道判据：
//   - 状态变更（非 GET/HEAD）必须是 application/json。跨站页面无法在不触发
//     预检的前提下发出 application/json 请求（它属于非 safelisted 类型），
//     而本服务对预检只回 204、不回 CORS 头，浏览器会拦下真正的请求。
//     这一条挡住 `fetch(..., {headers:{'Content-Type':'text/plain'}})` 这类
//     "简单请求"写法——json.Unmarshal 并不在乎 Content-Type，没有这道检查
//     就形同虚设。
//   - Origin 若存在，必须与 Host 同源。SameSite=Strict 只能挡跨站，挡不住
//     同一 registrable domain 下的兄弟子域。
//
// bindingWriteOnly ONLY_ROUTER=true 时拒绝"凭据→出口"绑定写接口：该实例
// 只负责会话路由，绑定以主实例的同步快照为准（2026-12-05 用户定）。
// 读侧接口（绑定列表/配置）不受影响。ONLY_ROUTER 是启动时静态 env，
// 这里在注册路由时就按值包好，不引入每请求判断。
func bindingWriteOnly(h http.HandlerFunc) http.HandlerFunc {
	if !kit.OnlyRouter() {
		return h
	}
	return func(w http.ResponseWriter, r *http.Request) {
		WriteAPI(w, http.StatusConflict, apiResponse{Error: "ONLY_ROUTER=true: this instance only routes; credential→exit bindings are managed by the primary instance and are read-only here"})
	}
}

// panel.AdminOriginAllowed Origin 存在时必须与 Host 同源；不存在则放行（同源
// 浏览器导航、curl、脚本调用都不发 Origin）。
// adminHiddenGuard 备用实例上独享平台的管理 API 闸：按路径前缀判平台，
// 命中隐藏平台统一 404（与「从未接入」一致）。认证先于本闸执行，避免匿名
// 探测暴露平台存在性。
func adminHiddenGuard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if kind := adminPathPlatform(r.URL.Path); kind != "" && exclusive.IsHidden(kind) {
			WriteAPI(w, http.StatusNotFound, apiResponse{Error: "not found"})
			return
		}
		h(w, r)
	}
}

// adminPathPlatform 管理 API 路径 → 平台 kind（无平台归属返回 ""）。
// 路径前缀由各平台描述符的 AdminPaths 声明，新增平台只改描述符。
func adminPathPlatform(p string) string {
	// 全局模型黑名单挂在 /admin/api/models/blacklist* 下，不属 cline 平台段；
	// 否则 cline 隐藏时 HasPrefix("/admin/api/models") 会把它一并 404。
	if p == "/admin/api/models/blacklist" || strings.HasPrefix(p, "/admin/api/models/blacklist/") {
		return ""
	}
	for _, d := range platform.Default.Slice() {
		ap, ok := d.(platform.AdminPathProvider)
		if !ok {
			continue
		}
		for _, prefix := range ap.AdminPathList() {
			if strings.HasPrefix(p, prefix) {
				return d.Kind()
			}
		}
	}
	return ""
}

func registerAdminRoutes(mux *http.ServeMux) {
	// 管理面板认证：ADMIN_PASSWORD 设置后所有 /admin/*（含静态页与全部 API）
	// 需要会话凭证；登录/登出端点本身豁免。panel.AdminCORS 在外层保证 OPTIONS
	// 预检在认证前短路。
	// 认证通过后再过独享平台闸：备用实例上被隐藏平台的任何管理 API 一律 404，
	// 防止绕过前端页签直接触发 Test/签到/刷新等上游调用。
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return panel.AdminAuthMiddleware(adminHiddenGuard(h))
	}
	mux.HandleFunc("/admin/api/login", panel.AdminCORS(panel.HandleAdminLogin))
	mux.HandleFunc("/admin/api/logout", panel.AdminCORS(panel.HandleAdminLogout))
	// 跨实例额度快照同步：独立 token 鉴权，不经过管理员会话；GET 导出、
	// POST 仅 ONLY_ROUTER 副本接受导入。
	mux.HandleFunc("/admin/api/sync/quota", panel.AdminCORS(handleQuotaSync))
	// 静态页自行区分认证状态：未认证返回独立登录页，认证后返回完整面板
	//（数据全部由下方带 auth 的 API 提供，面板 HTML 本身不含敏感信息）
	mux.HandleFunc("/admin/", adminStaticHandler)
	mux.HandleFunc("/admin/api/accounts", panel.AdminCORS(auth(handleAdminAccounts)))
	mux.HandleFunc("/admin/api/accounts/add", panel.AdminCORS(auth(handleAdminAccountAdd)))
	mux.HandleFunc("/admin/api/accounts/delete", panel.AdminCORS(auth(handleAdminAccountDelete)))
	mux.HandleFunc("/admin/api/accounts/test", panel.AdminCORS(auth(handleAdminAccountTest)))
	mux.HandleFunc("/admin/api/sso/import", panel.AdminCORS(auth(handleSSOImport)))
	mux.HandleFunc("/admin/api/request-stats", panel.AdminCORS(auth(handleRequestStats)))
	mux.HandleFunc("/admin/api/stats", panel.AdminCORS(auth(handleAdminStats)))
	mux.HandleFunc("/admin/api/runtime-flags", panel.AdminCORS(auth(handleRuntimeFlags)))
	mux.HandleFunc("/admin/api/accounts/delete-all", panel.AdminCORS(auth(handleAdminDeleteAll)))
	mux.HandleFunc("/admin/api/data/delete-all", panel.AdminCORS(auth(handleAdminDeleteAllData)))
	mux.HandleFunc("/admin/api/accounts/reset", panel.AdminCORS(auth(handleAdminAccountReset)))
	mux.HandleFunc("/admin/api/accounts/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleAdminAccountSetProxy))))
	mux.HandleFunc("/admin/api/accounts/proxy/clear", panel.AdminCORS(auth(bindingWriteOnly(handleAdminAccountClearProxies))))
	mux.HandleFunc("/admin/api/accounts/pool/enabled", panel.AdminCORS(auth(handleAdminAccountSetPoolEnabled)))
	mux.HandleFunc("/admin/api/accounts/pool/enabled/all", panel.AdminCORS(auth(handleAdminAccountSetPoolEnabledAll)))
	mux.HandleFunc("/admin/api/accounts/reorder", panel.AdminCORS(auth(handleAdminAccountsReorder)))
	mux.HandleFunc("/admin/api/accounts/nickname", panel.AdminCORS(auth(handleAdminAccountNickname)))
	mux.HandleFunc("/admin/api/accounts/credential", panel.AdminCORS(auth(handleAdminAccountCredential)))
	mux.HandleFunc("/admin/api/logs", panel.AdminCORS(auth(handleRequestLogs)))
	mux.HandleFunc("/admin/api/keys", panel.AdminCORS(auth(handleAdminGetKeys)))
	mux.HandleFunc("/admin/api/keys/generate", panel.AdminCORS(auth(handleAdminGenerateKey)))
	mux.HandleFunc("/admin/api/headers/reset", panel.AdminCORS(auth(handleAdminHeadersReset)))
	mux.HandleFunc("/admin/api/config/export", panel.AdminCORS(auth(handleAdminConfigExport)))
	mux.HandleFunc("/admin/api/config/import", panel.AdminCORS(auth(handleAdminConfigImport)))
	// 代理池订阅：手动触发一次更新（面板"立即更新"按钮）——ONLY_ROUTER 实例
	// 拒绝（2026-12-06 审计 E1：更新会 setProxyPool→RebindAllEverywhere 改写
	// 绑定，与"绑定以主实例同步快照为准"矛盾；worker 已停但手动入口此前漏网）。
	mux.HandleFunc("/admin/api/proxypool/subscription/update", panel.AdminCORS(auth(bindingWriteOnly(handleProxySubUpdate))))
	// 手动解禁：清除某出口的全局/平台级冷却与失败计数（2026-10-31）
	mux.HandleFunc("/admin/api/proxypool/cooldown/clear", panel.AdminCORS(auth(handleProxyCooldownClear)))
	// 手动置冷：把某出口置入冷却（与 clear 对称，2026-10-31）
	mux.HandleFunc("/admin/api/proxypool/cooldown/set", panel.AdminCORS(auth(handleProxyCooldownSet)))
	// 代理测试：批量测全部出口到中性目标的延迟（2026-11-03，纯测量不触碰路由）
	mux.HandleFunc("/admin/api/proxypool/test", panel.AdminCORS(auth(handleProxyPoolLatencyTest)))
	// 测速目标保存（面板健康表输入框，回车/失焦即存）
	mux.HandleFunc("/admin/api/proxypool/test-target", panel.AdminCORS(auth(handleProxyTestTargetSet)))
	mux.HandleFunc("/admin/api/keys/delete", panel.AdminCORS(auth(handleAdminDeleteKey)))
	mux.HandleFunc("/admin/api/models", panel.AdminCORS(auth(handleAdminModels)))
	mux.HandleFunc("/admin/api/models/refresh", panel.AdminCORS(auth(handleAdminModelsRefresh)))
	// 模型封禁（封禁模型区）：列表 / 手动封禁 / 测试 / 解禁
	mux.HandleFunc("/admin/api/models/blacklist", panel.AdminCORS(auth(handleModelBlacklist)))
	mux.HandleFunc("/admin/api/models/blacklist/ban", panel.AdminCORS(auth(handleModelBlacklistBan)))
	mux.HandleFunc("/admin/api/models/blacklist/test", panel.AdminCORS(auth(handleModelBlacklistTest)))
	mux.HandleFunc("/admin/api/models/blacklist/unblock", panel.AdminCORS(auth(handleModelBlacklistUnblock)))
	mux.HandleFunc("/admin/api/models/blacklist/batch-ban", panel.AdminCORS(auth(handleModelBlacklistBatchBan)))
	// 平台封禁（封禁平台区，封禁模型区上方）：整平台退出会话路由
	mux.HandleFunc("/admin/api/platforms/blacklist", panel.AdminCORS(auth(handlePlatformBlacklist)))
	mux.HandleFunc("/admin/api/platforms/blacklist/ban", panel.AdminCORS(auth(handlePlatformBlacklistBan)))
	mux.HandleFunc("/admin/api/platforms/blacklist/unban", panel.AdminCORS(auth(handlePlatformBlacklistUnban)))
	// 独享平台（封禁平台下方）：仅 BACKUP_NODE=false 的独享实例接入
	mux.HandleFunc("/admin/api/platforms/exclusive", panel.AdminCORS(auth(handlePlatformExclusive)))
	mux.HandleFunc("/admin/api/platforms/exclusive/set", panel.AdminCORS(auth(handlePlatformExclusiveSet)))
	// 绑定段热重载（主备同步：文件原子写后调此入口，不重启进程）
	mux.HandleFunc("/admin/api/bindings/reload", panel.AdminCORS(auth(handleBindingsReload)))
	mux.HandleFunc("/admin/api/config", panel.AdminCORS(auth(handleAdminConfig)))
	mux.HandleFunc("/admin/api/config/update", panel.AdminCORS(auth(handleAdminUpdateConfig)))
	mux.HandleFunc("/admin/api/combos", panel.AdminCORS(auth(handleCombosList)))
	mux.HandleFunc("/admin/api/combos/create", panel.AdminCORS(auth(handleComboCreate)))
	mux.HandleFunc("/admin/api/combos/delete", panel.AdminCORS(auth(handleComboDelete)))
	mux.HandleFunc("/admin/api/opencode/config", panel.AdminCORS(auth(handleZenConfig)))
	mux.HandleFunc("/admin/api/opencode/config/update", panel.AdminCORS(auth(handleZenConfigUpdate)))
	mux.HandleFunc("/admin/api/opencode/models", panel.AdminCORS(auth(handleZenModels)))
	mux.HandleFunc("/admin/api/opencode/models/refresh", panel.AdminCORS(auth(handleZenModelsRefresh)))
	// 旧 zen 路径别名,兼容旧引用
	mux.HandleFunc("/admin/api/zen/config", panel.AdminCORS(auth(handleZenConfig)))
	mux.HandleFunc("/admin/api/zen/config/update", panel.AdminCORS(auth(handleZenConfigUpdate)))
	mux.HandleFunc("/admin/api/zen/models", panel.AdminCORS(auth(handleZenModels)))
	mux.HandleFunc("/admin/api/zen/models/refresh", panel.AdminCORS(auth(handleZenModelsRefresh)))
	mux.HandleFunc("/admin/api/zen/keys/test", panel.AdminCORS(auth(handleZenKeyTest)))
	mux.HandleFunc("/admin/api/opencode/keys/routing", panel.AdminCORS(auth(handleZenKeySetRouting)))
	mux.HandleFunc("/admin/api/opencode/keys/routing/all", panel.AdminCORS(auth(handleZenKeySetRoutingAll)))
	mux.HandleFunc("/admin/api/opencode/keys/reorder", panel.AdminCORS(auth(handleZenKeysReorder)))
	mux.HandleFunc("/admin/api/opencode/keys/delete", panel.AdminCORS(auth(handleZenKeyDelete)))
	mux.HandleFunc("/admin/api/opencode/keys/proxy/clear", panel.AdminCORS(auth(bindingWriteOnly(handleZenKeyClearProxies))))
	mux.HandleFunc("/admin/api/zen/keys/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleZenKeySetProxy))))
	mux.HandleFunc("/admin/api/opencode/keys/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleZenKeySetProxy))))
	// Other 平台（动态子平台 key 池，自定义前缀）：配置/平台 CRUD/模型/key 管理/测试/代理绑定
	mux.HandleFunc("/admin/api/other/config", panel.AdminCORS(auth(handleOtherConfig)))
	mux.HandleFunc("/admin/api/other/config/update", panel.AdminCORS(auth(handleOtherConfigUpdate)))
	mux.HandleFunc("/admin/api/other/platforms", panel.AdminCORS(auth(handleOtherPlatformCreate)))
	mux.HandleFunc("/admin/api/other/platforms/delete", panel.AdminCORS(auth(handleOtherPlatformDelete)))
	mux.HandleFunc("/admin/api/other/platforms/reorder", panel.AdminCORS(auth(handleOtherPlatformReorder)))
	mux.HandleFunc("/admin/api/other/models/refresh", panel.AdminCORS(auth(handleOtherModelsRefresh)))
	mux.HandleFunc("/admin/api/other/models/manual", panel.AdminCORS(auth(handleOtherModelsManualAdd)))
	mux.HandleFunc("/admin/api/other/models/manual/delete", panel.AdminCORS(auth(handleOtherModelsManualDelete)))
	mux.HandleFunc("/admin/api/other/models/selected", panel.AdminCORS(auth(handleOtherModelsSelected)))
	mux.HandleFunc("/admin/api/other/keys/update", panel.AdminCORS(auth(handleOtherKeysUpdate)))
	mux.HandleFunc("/admin/api/other/keys/get", panel.AdminCORS(auth(handleOtherKeyGet)))
	mux.HandleFunc("/admin/api/other/keys/routing", panel.AdminCORS(auth(handleOtherKeySetRouting)))
	mux.HandleFunc("/admin/api/other/keys/routing/all", panel.AdminCORS(auth(handleOtherKeySetRoutingAll)))
	mux.HandleFunc("/admin/api/other/keys/reorder", panel.AdminCORS(auth(handleOtherKeysReorder)))
	mux.HandleFunc("/admin/api/other/keys/delete", panel.AdminCORS(auth(handleOtherKeyDelete)))
	mux.HandleFunc("/admin/api/other/keys/test", panel.AdminCORS(auth(handleOtherKeyTest)))
	mux.HandleFunc("/admin/api/other/chat", panel.AdminCORS(auth(handleOtherLiveRequest)))
	mux.HandleFunc("/admin/api/other/keys/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleOtherKeySetProxy))))
	mux.HandleFunc("/admin/api/other/keys/proxy/clear", panel.AdminCORS(auth(bindingWriteOnly(handleOtherKeyClearProxies))))

	// FreePI 平台（freepi.ai 免费日额度 key 池，单一 /admin/api/freepi/ 前缀）：
	// 配置/key 管理/测试（/me）/目录/额度刷新/代理绑定
	mux.HandleFunc("/admin/api/freepi/config", panel.AdminCORS(auth(handleFreepiConfig)))
	mux.HandleFunc("/admin/api/freepi/config/update", panel.AdminCORS(auth(handleFreepiConfigUpdate)))
	mux.HandleFunc("/admin/api/freepi/models/refresh", panel.AdminCORS(auth(handleFreepiModelsRefresh)))
	mux.HandleFunc("/admin/api/freepi/credits/refresh", panel.AdminCORS(auth(handleFreepiCreditsRefresh)))
	mux.HandleFunc("/admin/api/freepi/keys/update", panel.AdminCORS(auth(handleFreepiKeysUpdate)))
	mux.HandleFunc("/admin/api/freepi/keys/get", panel.AdminCORS(auth(handleFreepiKeyGet)))
	mux.HandleFunc("/admin/api/freepi/keys/routing", panel.AdminCORS(auth(handleFreepiKeySetRouting)))
	mux.HandleFunc("/admin/api/freepi/keys/routing/all", panel.AdminCORS(auth(handleFreepiKeySetRoutingAll)))
	mux.HandleFunc("/admin/api/freepi/keys/reorder", panel.AdminCORS(auth(handleFreepiKeysReorder)))
	mux.HandleFunc("/admin/api/freepi/keys/delete", panel.AdminCORS(auth(handleFreepiKeyDelete)))
	mux.HandleFunc("/admin/api/freepi/keys/test", panel.AdminCORS(auth(handleFreepiKeyTest)))
	mux.HandleFunc("/admin/api/freepi/keys/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleFreepiKeySetProxy))))
	mux.HandleFunc("/admin/api/freepi/keys/proxy/clear", panel.AdminCORS(auth(bindingWriteOnly(handleFreepiKeyClearProxies))))
	mux.HandleFunc("/admin/api/freepi/sticky/clear", panel.AdminCORS(auth(handleFreepiStickyClear)))
	mux.HandleFunc("/admin/api/freepi/device/start", panel.AdminCORS(auth(handleFreepiDeviceStart)))
	mux.HandleFunc("/admin/api/freepi/device/poll", panel.AdminCORS(auth(handleFreepiDevicePoll)))
	// misakano 面板族三平台（traework/xhxwork/loomy，2026-11-30 平台基线变更）：
	// 账号/启停/配置/走池。源面板在 /admin/<x>/（MountMisakanoPanels 挂）。
	mux.HandleFunc("/admin/api/traework/accounts", panel.AdminCORS(auth(handleTraeworkAccounts)))
	mux.HandleFunc("/admin/api/traework/accounts/routing", panel.AdminCORS(auth(handleTraeworkRouting)))
	mux.HandleFunc("/admin/api/traework/accounts/routing/all", panel.AdminCORS(auth(handleTraeworkRoutingAll)))
	mux.HandleFunc("/admin/api/traework/accounts/enable", panel.AdminCORS(auth(handleTraeworkAccountEnable)))
	mux.HandleFunc("/admin/api/traework/accounts/nickname", panel.AdminCORS(auth(handleTraeworkAccountNickname)))
	mux.HandleFunc("/admin/api/traework/accounts/delete", panel.AdminCORS(auth(handleTraeworkDelete)))
	mux.HandleFunc("/admin/api/traework/accounts/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleTraeworkProxy))))
	mux.HandleFunc("/admin/api/traework/accounts/reorder", panel.AdminCORS(auth(handleTraeworkReorder)))
	mux.HandleFunc("/admin/api/traework/models", panel.AdminCORS(auth(handleMisakanoModels("traework"))))
	mux.HandleFunc("/admin/api/traework/models/refresh", panel.AdminCORS(auth(handleMisakanoModelsRefresh("traework"))))
	mux.HandleFunc("/admin/api/traework/config", panel.AdminCORS(auth(handleTraeworkConfig)))
	mux.HandleFunc("/admin/api/traework/config/update", panel.AdminCORS(auth(handleTraeworkConfigUpdate)))
	mux.HandleFunc("/admin/api/xhxwork/accounts", panel.AdminCORS(auth(handleXhxworkAccounts)))
	mux.HandleFunc("/admin/api/xhxwork/accounts/routing", panel.AdminCORS(auth(handleXhxworkRouting)))
	mux.HandleFunc("/admin/api/xhxwork/accounts/routing/all", panel.AdminCORS(auth(handleXhxworkRoutingAll)))
	mux.HandleFunc("/admin/api/xhxwork/accounts/enable", panel.AdminCORS(auth(handleXhxworkAccountEnable)))
	mux.HandleFunc("/admin/api/xhxwork/accounts/nickname", panel.AdminCORS(auth(handleXhxworkAccountNickname)))
	mux.HandleFunc("/admin/api/xhxwork/accounts/delete", panel.AdminCORS(auth(handleXhxworkDelete)))
	mux.HandleFunc("/admin/api/xhxwork/accounts/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleXhxworkProxy))))
	mux.HandleFunc("/admin/api/xhxwork/accounts/reorder", panel.AdminCORS(auth(handleXhxworkReorder)))
	mux.HandleFunc("/admin/api/xhxwork/models", panel.AdminCORS(auth(handleMisakanoModels("xhxwork"))))
	mux.HandleFunc("/admin/api/xhxwork/models/refresh", panel.AdminCORS(auth(handleMisakanoModelsRefresh("xhxwork"))))
	mux.HandleFunc("/admin/api/xhxwork/config", panel.AdminCORS(auth(handleXhxworkConfig)))
	mux.HandleFunc("/admin/api/xhxwork/config/update", panel.AdminCORS(auth(handleXhxworkConfigUpdate)))
	mux.HandleFunc("/admin/api/loomy/accounts", panel.AdminCORS(auth(handleLoomyAccounts)))
	mux.HandleFunc("/admin/api/loomy/accounts/routing", panel.AdminCORS(auth(handleLoomyRouting)))
	mux.HandleFunc("/admin/api/loomy/accounts/routing/all", panel.AdminCORS(auth(handleLoomyRoutingAll)))
	mux.HandleFunc("/admin/api/loomy/accounts/enable", panel.AdminCORS(auth(handleLoomyAccountEnable)))
	mux.HandleFunc("/admin/api/loomy/accounts/nickname", panel.AdminCORS(auth(handleLoomyAccountNickname)))
	mux.HandleFunc("/admin/api/loomy/accounts/delete", panel.AdminCORS(auth(handleLoomyDelete)))
	mux.HandleFunc("/admin/api/loomy/accounts/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleLoomyProxy))))
	mux.HandleFunc("/admin/api/loomy/accounts/reorder", panel.AdminCORS(auth(handleLoomyReorder)))
	mux.HandleFunc("/admin/api/loomy/models", panel.AdminCORS(auth(handleMisakanoModels("loomy"))))
	mux.HandleFunc("/admin/api/loomy/models/refresh", panel.AdminCORS(auth(handleMisakanoModelsRefresh("loomy"))))
	mux.HandleFunc("/admin/api/loomy/config", panel.AdminCORS(auth(handleLoomyConfig)))
	mux.HandleFunc("/admin/api/loomy/config/update", panel.AdminCORS(auth(handleLoomyConfigUpdate)))
	mux.HandleFunc("/admin/api/codearts/accounts", panel.AdminCORS(auth(handleCodeartsAccounts)))
	mux.HandleFunc("/admin/api/codearts/accounts/routing", panel.AdminCORS(auth(handleCodeartsRouting)))
	mux.HandleFunc("/admin/api/codearts/accounts/routing/all", panel.AdminCORS(auth(handleCodeartsRoutingAll)))
	mux.HandleFunc("/admin/api/codearts/accounts/enable", panel.AdminCORS(auth(handleCodeartsAccountEnable)))
	mux.HandleFunc("/admin/api/codearts/accounts/nickname", panel.AdminCORS(auth(handleCodeartsAccountNickname)))
	mux.HandleFunc("/admin/api/codearts/accounts/delete", panel.AdminCORS(auth(handleCodeartsDelete)))
	mux.HandleFunc("/admin/api/codearts/accounts/proxy", panel.AdminCORS(auth(bindingWriteOnly(handleCodeartsProxy))))
	mux.HandleFunc("/admin/api/codearts/accounts/reorder", panel.AdminCORS(auth(handleCodeartsReorder)))
	mux.HandleFunc("/admin/api/codearts/models", panel.AdminCORS(auth(handleMisakanoModels("codearts"))))
	mux.HandleFunc("/admin/api/codearts/models/refresh", panel.AdminCORS(auth(handleMisakanoModelsRefresh("codearts"))))
	mux.HandleFunc("/admin/api/codearts/config", panel.AdminCORS(auth(handleCodeartsConfig)))
	mux.HandleFunc("/admin/api/codearts/config/update", panel.AdminCORS(auth(handleCodeartsConfigUpdate)))
	mux.HandleFunc("/admin/zen/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/", http.StatusFound)
	})
}

func adminStaticHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/admin/" || r.URL.Path == "/admin" {
		// no-store：登出/改密后不能让缓存的旧面板继续可用
		w.Header().Set("Cache-Control", "no-store")
		// 配置了密码且未认证时只返回独立登录页，不暴露面板 HTML
		if AdminAuthRequired() && !panel.VerifySessionToken(panel.SessionFromRequest(r)) {
			panel.ServeAdminLoginHTML(w, r)
			return
		}
		panel.ServeAdminHTML(w, r)
		return
	}
	http.NotFound(w, r)
}

// handleRuntimeFlags GET /admin/api/runtime-flags：运行时环境开关快照，面板
// 用它呈现"被 env 强制覆盖"的状态（如 ONLY_ROUTER 停用维护任务），避免出现
// 静默无效的开关（死配置判据）。实时读 env，进程内不缓存。
func handleRuntimeFlags(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Data: map[string]any{
		"onlyRouter": kit.OnlyRouter(),
	}})
}

// GET /admin/api/accounts
func handleAdminAccounts(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	accounts := ListAccounts()
	// cline 账号不走 egress 自动钉定表（那是 zen 专属，见 egress.go
	// reconcileEgressBindings）：cline 的出口绑定是账号级 ProxyMain/ProxyBackup
	//（proxy_binding.go + 面板绑定列）。2026-10-29 移除了对空表的查询——它
	// 恒未命中，只会给每个账号盖上错误的 NoEgress=true。
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Data: map[string]any{
			"accounts":  accounts,
			"total":     len(accounts),
			"poolIndex": poolCurrentIdx(),
		},
	})
}

// POST /admin/api/accounts/pool/enabled  body: { accountId, poolEnabled }
// 保存“是否参与池轮换”独立开关；Status 保持 active/cooldown/expired 不变。
func handleAdminAccountSetPoolEnabled(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	var req struct {
		AccountID   string `json:"accountId"`
		PoolEnabled *bool  `json:"poolEnabled"`
		Enabled     *bool  `json:"enabled"` // 兼容客户端用 enabled 表达同一布尔值
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}
	if req.AccountID == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "accountId is required"})
		return
	}
	enabled := req.PoolEnabled
	if enabled == nil {
		enabled = req.Enabled
	}
	if enabled == nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "poolEnabled is required"})
		return
	}
	if err := setAccountPoolEnabled(req.AccountID, *enabled); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Message: "Pool participation saved",
		Data: map[string]any{
			"accountId":   req.AccountID,
			"poolEnabled": *enabled,
		},
	})
}

// POST /admin/api/accounts/pool/enabled/all  body: { poolEnabled }
// 一键启用/禁用全部账号的参与轮换开关（与单个设置同语义：只动 PoolEnabled，
// 不改 Status），返回实际改写的账号数。
func handleAdminAccountSetPoolEnabledAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	var req struct {
		PoolEnabled *bool `json:"poolEnabled"`
		Enabled     *bool `json:"enabled"` // 兼容客户端用 enabled 表达同一布尔值
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}
	enabled := req.PoolEnabled
	if enabled == nil {
		enabled = req.Enabled
	}
	if enabled == nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "poolEnabled is required"})
		return
	}
	n := setAllAccountsPoolEnabled(*enabled)
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Message: "Pool participation saved",
		Data:    map[string]any{"updated": n, "poolEnabled": *enabled},
	})
}

// handleAdminAccountsReorder POST /admin/api/accounts/reorder  body: { order: [accountId,...] }
// 管理面板拖拽排序：按给定顺序重排 Cline 账号池并立即落盘。顺序即轮转数组
// 顺序，重排后 round-robin 从原游标指向账号继续（游标语义不变）。
func handleAdminAccountsReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		Order []string `json:"order"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}
	n, err := reorderAccounts(req.Order)
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Message: "Order saved",
		Data:    map[string]any{"updated": n},
	})
}

// handleAdminAccountNickname POST /admin/api/accounts/nickname
// body: { accountId, nickname }
// 设置 Cline 账号的显示昵称（面板账号列）。昵称 trim 后 ≤64 字符；空串 =
// 清除昵称（账号列恢复显示邮箱）。仅影响展示，不参与选号路由。
func handleAdminAccountNickname(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		AccountID string `json:"accountId"`
		Nickname  string `json:"nickname"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}
	if req.AccountID == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "accountId is required"})
		return
	}
	nick := strings.TrimSpace(req.Nickname)
	if len(nick) > 64 {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "nickname too long (max 64)"})
		return
	}

	p := loadPool()
	poolMu.Lock()
	var target *Account
	for _, a := range p.Accounts {
		if a != nil && a.AccountID == req.AccountID {
			target = a
			break
		}
	}
	if target == nil {
		poolMu.Unlock()
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "unknown accountId: " + req.AccountID})
		return
	}
	target.Nickname = nick
	markPoolDirtyLocked()
	poolMu.Unlock()
	savePool()
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Message: "Nickname saved",
		Data:    map[string]any{"accountId": req.AccountID, "nickname": nick},
	})
}

// handleAdminAccountCredential GET/POST /admin/api/accounts/credential
// POST body: { accountId, credential } —— 账号列点击编辑（2026-11-20 起
// 两类凭据均可编辑，与 opencode 同逻辑）：api 型（APIToken 非空）改
// APIToken；oauth 型改 RefreshToken，同时清运行态 AccessToken/ExpiresAt
// （下次请求用新 token 刷新）并把账号状态重置 active（新凭据不背旧冷却/
// 过期）。GET ?accountId=... 返回凭据明文与类型（编辑弹窗眼睛/复制用；
// 面板信任模型已允许明文出网关——代理池页/zen keys 同口径）。
func handleAdminAccountCredential(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		id := r.URL.Query().Get("accountId")
		if id == "" {
			panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "accountId is required"})
			return
		}
		p := loadPool()
		poolMu.Lock()
		var target *Account
		for _, a := range p.Accounts {
			if a != nil && a.AccountID == id {
				target = a
				break
			}
		}
		if target == nil {
			poolMu.Unlock()
			panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "unknown accountId: " + id})
			return
		}
		cred, ct := target.RefreshToken, "oauth"
		if target.APIToken != "" {
			cred, ct = target.APIToken, "api"
		}
		poolMu.Unlock()
		panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
			Success: true,
			Data:    map[string]any{"accountId": id, "credType": ct, "credential": cred},
		})
		return
	}
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		AccountID  string `json:"accountId"`
		Credential string `json:"credential"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}
	if req.AccountID == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "accountId is required"})
		return
	}
	token := strings.TrimSpace(req.Credential)
	if token == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "credential is required"})
		return
	}
	p := loadPool()
	poolMu.Lock()
	var target *Account
	for _, a := range p.Accounts {
		if a != nil && a.AccountID == req.AccountID {
			target = a
			break
		}
	}
	if target == nil {
		poolMu.Unlock()
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "unknown accountId: " + req.AccountID})
		return
	}
	resetRuntime := func() {
		target.AccessToken = ""
		target.ExpiresAt = 0
		u := usageForLocked(target)
		u.Status = "active"
		u.LastReason = ""
		u.CooldownUntil = time.Time{}
	}
	if target.APIToken != "" {
		if target.APIToken != token {
			// api 型改 key 同样重置运行态：旧 key 的过期/冷却不得继续压住新凭据。
			target.APIToken = token
			resetRuntime()
		}
	} else if target.RefreshToken != token {
		// oauth 型：改 RefreshToken 并清运行态 token/到期（下次请求即用新
		// 凭据刷新），状态重置 active——新凭据不背旧冷却/过期（2026-11-20）。
		// 同值提交是 no-op，不得抹掉冷却/过期运行态：面板"点眼睛看明文再
		// 保存"会把明文填进输入框，tok !== 掩码恒成立（2026-11-27 复审 F2）。
		target.RefreshToken = token
		resetRuntime()
	}
	markPoolDirtyLocked()
	poolMu.Unlock()
	savePool()
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Message: "Credential saved",
		Data:    map[string]any{"accountId": req.AccountID},
	})
}

// handleAdminAccountAdd POST /admin/api/accounts/add  body: { refreshToken, email }
func handleAdminAccountAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	var req struct {
		Credential string `json:"credential"`
		Nickname   string `json:"nickname"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}

	if req.Credential == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "credential is required (sk_ static key or workos refreshToken)"})
		return
	}

	// 类型智能识别（2026-11-20 与 opencode 添加同口径）：sk_ 前缀 = 静态 key
	// 账号（直接入池，首次使用时验证，被吊销的 key 会在 401 时自动标记
	// expired）；否则 = OAuth refreshToken（校验刷新换 token）。
	if strings.HasPrefix(req.Credential, "sk_") {
		acc := &Account{
			AccountID: "acc_" + kit.RandHex(8),
			Nickname:  req.Nickname,
			APIToken:  req.Credential,
		}
		addAccount(acc) // 痕迹表懒创建，默认 status=active
		log.Printf("API-key account added: %s", cline.AccountLabel(acc))
		panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
			Success: true,
			Message: "API-key account added",
			Data: map[string]any{
				"accountId": acc.AccountID,
				"kind":      "api_key",
			},
		})
		return
	}

	// Validate by refreshing
	resp, err := cline.RefreshClineToken(req.Credential)
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid credential: " + err.Error()})
		return
	}

	acc := &Account{
		AccountID:    "acc_" + kit.RandHex(8),
		Nickname:     req.Nickname,
		RefreshToken: req.Credential,
		AccessToken:  "workos:" + resp.Data.AccessToken,
		ExpiresAt:    clineExpiryMs(resp.Data.ExpiresAt),
	}
	if resp.Data.RefreshToken != "" {
		acc.RefreshToken = resp.Data.RefreshToken
	}

	addAccount(acc) // 痕迹表懒创建，默认 status=active
	log.Printf("Account added via API: %s", cline.AccountLabel(acc))

	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Message: "Account added",
		Data: map[string]any{
			"accountId": acc.AccountID,
			"nickname":  req.Nickname,
			"status":    "active",
		},
	})
}

// POST /admin/api/accounts/delete  body: { accountId }
func handleAdminAccountDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	var req struct {
		AccountID string `json:"accountId"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}

	if req.AccountID == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "accountId is required"})
		return
	}

	if removeAccount(req.AccountID) {
		panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Message: "Account deleted"})
	} else {
		panel.WriteAPI(w, http.StatusNotFound, panel.ApiResponse{Error: "Account not found"})
	}
}

// POST /admin/api/sso/import  body: { ssoCookies: string, email?: string }
func handleSSOImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	// handler 层显式限幅：行数已有 500 上限，这里再把字节钉在 1MiB，
	// 不依赖中间件的 32MB 全局上限（500 行 cookie 远用不到 1MiB）。
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	var req struct {
		SSOCookies string `json:"ssoCookies"`
		Email      string `json:"email"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}

	if req.SSOCookies == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "ssoCookies is required"})
		return
	}

	// SSO cookies import - try to use WorkOS device auth (requires browser)
	// For direct SSO cookie conversion, we'd need the WorkOS session cookie
	// to exchange for tokens. This is a placeholder that accepts WorkOS session
	// cookies. In practice, users should use OAuth or direct refreshToken.
	//
	// SSO cookie format expected: workos_session=xxx or similar
	lines := strings.Split(req.SSOCookies, "\n")
	// 每行都会触发一次**同步**上游 /auth/refresh 调用。不设上限时，一个 32MB
	// 的请求体（全局 MaxBytesReader 的默认上限）能排进几十万次认证请求：既是
	// 自我 DoS（handler 长时间占着 goroutine，服务端没有 WriteTimeout），也是
	// 对 cline 的请求洪泛。batch-import 早已有同样的 500 上限，这里补齐。
	const maxSSOImportLines = 500
	if len(lines) > maxSSOImportLines {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{
			Error: fmt.Sprintf("too many entries: %d (max %d per request)", len(lines), maxSSOImportLines),
		})
		return
	}
	imported := 0
	errors := []string{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Try to use the cookie as a refresh token directly (common format)
		if strings.HasPrefix(line, "workos:") || len(line) > 20 {
			token := strings.TrimPrefix(line, "workos:")
			resp, err := cline.RefreshClineToken(token)
			if err != nil {
				errors = append(errors, fmt.Sprintf("token %s...: %v", kit.Truncate(token, 16), err))
				continue
			}

			acc := &Account{
				AccountID:    "acc_" + kit.RandHex(8),
				RefreshToken: token,
				AccessToken:  "workos:" + resp.Data.AccessToken,
				ExpiresAt:    clineExpiryMs(resp.Data.ExpiresAt),
			}
			addAccount(acc) // 痕迹表懒创建，默认 status=active
			imported++
		}
	}

	result := map[string]any{
		"imported": imported,
		"failed":   len(errors),
	}
	if len(errors) > 0 {
		result["errors"] = errors
	}

	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Message: fmt.Sprintf("Imported %d accounts, %d failed", imported, len(errors)),
		Data:    result,
	})
}

// POST /admin/api/accounts/delete-all
func handleAdminDeleteAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	// 只清空账号：Keys（/v1 的 API key）必须保留，
	// 否则"删除全部账号"会顺手作废所有已分发的客户端 key
	cline.ResetPool() // 池+痕迹一并清空并落盘（key 等全局段不在 cline 域）
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Message: "All accounts deleted"})
}

// POST /admin/api/accounts/reset  body: { accountId }
// （handler 层显式限幅 4096：与同文件 pool/enabled 族同口径，不依赖中间件 32MB）
// 检测限流并解除：向上游发送探测请求。若上游仍限流（429）则保持冷却，
// 重置无效；若探测成功则清除冷却、恢复正常状态，并重置今日统计。
func handleAdminAccountReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	var req struct {
		AccountID string `json:"accountId"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}

	acc := getAccountByID(req.AccountID)
	if acc == nil {
		panel.WriteAPI(w, http.StatusNotFound, panel.ApiResponse{Error: "account not found"})
		return
	}

	result, status := testAccount(r.Context(), acc)

	if status == "active" {
		// 探测通过：解除冷却并重置今日统计
		resetTodayUsage(acc)
		panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
			Success: true,
			Message: "Check passed: upstream not rate-limited; cooldown lifted and today's stats reset",
			Data:    result,
		})
		return
	}

	// 仍限流/失效：保持冷却，重置无效
	msg := "Upstream still rate-limited; reset ineffective, staying in cooldown"
	if status == "expired" {
		msg = "Token expired; reset ineffective"
	} else if status == "error" {
		msg = "Probe error; try again later"
	}
	// 恢复时刻与剩余时长都不在此处拼接：面板按浏览器本地时区渲染
	// data.cooldownUntil（RFC3339；服务器格式化只会给出容器时区=UTC 的读数，
	// 同一时刻在面板里会显示成两个不同的钟点），remaining 由面板统一附加一次。
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: false,
		Message: msg,
		Data:    result,
	})
}

// POST /admin/api/accounts/test  body: { accountId }
// 用指定账号发送一个 max_tokens=1 的极小探测请求，验证该账号是否可用。
// 如果命中 429/INFERENCE_CAP_ERROR，自动标记冷却并返回预计恢复时间。
func handleAdminAccountTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	var req struct {
		AccountID string `json:"accountId"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}
	if req.AccountID == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "accountId is required"})
		return
	}

	acc := getAccountByID(req.AccountID)
	if acc == nil {
		panel.WriteAPI(w, http.StatusNotFound, panel.ApiResponse{Error: "account not found"})
		return
	}

	result, status := testAccount(r.Context(), acc)
	reason, _ := result["reason"].(string)
	log.Printf("Test account %s: status=%s reason=%s", cline.AccountLabel(acc), status, reason)

	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: status == "active",
		Message: status,
		Data:    result,
	})
}

// testAccount 对单个账号执行轻量探测请求，返回详细结果与最终状态。
// 测试按钮是"升级版重置"：无论账号当前是 active/cooldown/expired，
// 都会尝试刷新 Token 并发起一次真实探测；成功则清除所有异常状态。
// 返回的 status: active / cooldown / expired / error
// testAccountProbeModel Cline 探测模型：live 免费表里字典序最小的可用模型
// （确定性）。Cline 与 zen 目录互不相关，不做任何 zen 检查。
func testAccountProbeModel() string {
	return firstActiveModel()
}

// testAccount 执行单账号探测（Test 按钮语义）。
// ctx 来自客户端请求：kit.HTTPClient 没有 Timeout，而 BaseURL/代理都是可配的。
// 没有 ctx 时一个"接住 TCP 但永不复"的上游会把 handler goroutine 永久挂住，
// 浏览器早关掉了也没人知道。
func testAccount(ctx context.Context, acc *Account) (map[string]any, string) {
	// 状态快照必须在池锁内取：探测可能持续数秒，期间刷新协程/其他请求会改写
	// 同一痕迹表，锁外读是数据竞争。
	poolMu.Lock()
	prevStatus := accountStatusLocked(acc)
	poolMu.Unlock()

	// 取 token（expired/cooldown 也尝试刷新，测试按钮不因状态直接拒绝）
	token, err := ensureAccountToken(acc)
	if err != nil {
		reason := "token refresh failed: " + err.Error()
		poolMu.Lock()
		u := usageForLocked(acc)
		u.LastReason = reason
		u.Status = "expired"
		u.CooldownUntil = time.Time{}
		savePoolUsageLocked()
		poolMu.Unlock()
		return map[string]any{
			"accountId":  acc.AccountID,
			"label":      cline.AccountLabel(acc),
			"status":     "expired",
			"reason":     reason,
			"prevStatus": prevStatus,
		}, "expired"
	}

	// 构造极小探测请求：max_tokens=1, 单条用户消息。探测请求需与正常代理请求
	// 使用相同的模型选择、流式策略和任务 ID，否则部分模型会返回空响应。
	probeModel := testAccountProbeModel()
	if probeModel == "" {
		// 目录为空（同步持续失败，如出口断/直连不可达）时把空 model 交给上游
		// 只会得到一条不知所谓的 400 "invalid model format"（2026-11-05 审计
		// 实测）。这里明确报因，指向真正的故障面。
		return map[string]any{
			"accountId": acc.AccountID,
			"label":     cline.AccountLabel(acc),
			"status":    "error",
			"reason":    "no probe model: cline catalog is empty (model sync failing — check gateway logs / sync egress)",
		}, "error"
	}
	sessionID := fmt.Sprintf("test_%d", time.Now().UnixMilli())
	probeBody := map[string]any{
		"model":            probeModel,
		"max_tokens":       1,
		"session_id":       sessionID,
		"reasoning_effort": defaultReasoningEffort,
		"messages": []map[string]any{
			{"role": "user", "content": "ping"},
		},
	}
	if modelNeedsStream(probeModel) {
		probeBody["stream"] = true
	}
	bodyJSON, _ := json.Marshal(probeBody)

	// 探针时限双闸（2026-12-16 审计 P2-7）：总界 ProbeTotalTimeout 包住整个
	// Test（首发+可能的改流式重试共用同一总界，不各算各的），首发再套
	// ProbeHeaderTimeout 首字节界——此前首发用调用方 r.Context() 无显式时限
	// （HTTPClient 无 Timeout），上游长挂时面板 Test 可无限等。
	probeCtx, cancelProbe := context.WithTimeout(ctx, kit.ProbeTotalTimeout)
	defer cancelProbe()
	headerCtx, cancelHeader := context.WithTimeout(probeCtx, kit.ProbeHeaderTimeout)
	defer cancelHeader()
	req, err := http.NewRequestWithContext(headerCtx, "POST", clineAPIBase()+"/chat/completions", bytes.NewReader(bodyJSON))
	if err != nil {
		return map[string]any{
			"accountId": acc.AccountID,
			"label":     cline.AccountLabel(acc),
			"status":    "error",
			"reason":    "build request: " + err.Error(),
		}, "error"
	}
	req.Header = clineHeaders(token, sessionID)

	// 出口：绑定账号（隔离模式）必须从绑定出口探测 —— 探测同样是一次真实
	// 上游请求，从服务器本机 IP 发出会破坏"一个账号一个 IP"的隔离。绑定
	// 出口全不可用时按 error 回报（与五平台一致；此处并未给账号设置冷却，
	// 报 cooldown 会让面板渲染成"冷却中"误导排查），不降级直连。
	probeClient := kit.HTTPClient
	var probeExit string
	if main, backup, bound := accountProxyBinding(acc); bound {
		proxyURL, _, ok := pickBoundProxyFor(pkCline, main, backup)
		if !ok {
			return map[string]any{
				"accountId": acc.AccountID,
				"label":     cline.AccountLabel(acc),
				"status":    "error",
				"reason": blockedExitMessage(
					"bound proxies unavailable (cooling or removed); probe skipped by proxy isolation",
					main, backup),
			}, "error"
		}
		probeClient = proxyClientFor(proxyURL)
		probeExit = proxyURL
	} else if clineProxiesEnabled() {
		// 未绑定 + 走池：探测与请求路径同出口（全局轮转），不许探测绕开
		// 池直连——那会把服务器 IP 暴露给按池路由的账号，且本机直连不可达的
		// 部署上探测恒败、与真实流量结论相反（2026-11-05 审计对齐）。
		proxyURL, _, exitOK := upstreamProxyForKind(pkCline)
		if !exitOK {
			return map[string]any{
				"accountId": acc.AccountID,
				"label":     cline.AccountLabel(acc),
				"status":    "error",
				"reason":    "no proxy exit: every pool exit is manually cooled; probe skipped",
			}, "error"
		}
		if proxyURL == "" && kit.DisableDirect() {
			return map[string]any{
				"accountId": acc.AccountID,
				"label":     cline.AccountLabel(acc),
				"status":    "error",
				"reason":    "no proxy exit: direct egress disabled by DISABLE_DIRECT; probe skipped",
			}, "error"
		}
		probeClient = proxyClientFor(proxyURL)
		probeExit = proxyURL
	}
	// 未绑定 + 面板直连模式：探测出口 = 服务器本机直连（probeExit 空）。
	// DISABLE_DIRECT=true 时直连是明确禁用的出口，与请求路径（proxy.go）同
	// 口径——探测同样是一次真实上游请求。
	if probeExit == "" && kit.DisableDirect() {
		return map[string]any{
			"accountId": acc.AccountID,
			"label":     cline.AccountLabel(acc),
			"status":    "error",
			"reason":    "direct egress disabled by DISABLE_DIRECT; probe skipped",
		}, "error"
	}

	resp, err := probeClient.Do(req)
	if err != nil {
		// 网络错误：5 分钟短冷却（恢复时间取返回值，避免锁外读账号字段）
		recordProxyOutcome(pkCline, probeExit, false, err, 0)
		reason := "network error: " + err.Error()
		until := markAccountCooldown(acc, reason, 5*time.Minute)
		return map[string]any{
			"accountId": acc.AccountID,
			"label":     cline.AccountLabel(acc),
			"status":    "cooldown",
			"reason":    reason,
			// RFC3339（带时区）：面板用 new Date(...).toLocaleString() 渲染成浏览器本地时间；
			// 服务器格式化只能给出容器时区读数，同一时刻会显示成两个钟点
			"cooldownUntil": until.UTC().Format(time.RFC3339),
			"remaining":     formatDuration(time.Until(until)),
		}, "cooldown"
	}
	recordProxyOutcome(pkCline, probeExit, true, nil, 0)
	defer resp.Body.Close()

	// 上游响应体必须有上限：BaseURL/代理是管理面板可配的，一个无限流的
	// 上游能把进程 OOM 掉。判错只需要前几百字节。
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	bodyStr := string(bodyBytes)

	// cline「必须流式」指纹（500 empty response content）：请求路径有同款当场
	// 重试，Test 探针此前没有——字典序选中的探测模型一旦必须流式（当前目录
	// 全是此类），max_tokens=1 的非流式探针结构性 500，健康账号全部假阴性
	//（2026-11-13 审计实测 19/19 error）。立即改流式重试一次：SSE 也是 200
	// 即探针通过（usage 提取对 SSE no-op，无副作用）。
	if clineEmptyStreamErr(resp.StatusCode, bodyBytes) && probeBody["stream"] != true {
		probeBody["stream"] = true
		retryJSON, _ := json.Marshal(probeBody)
		// 重试共用外层总界 probeCtx，不另起 30s——首发+重试合计恒 ≤ ProbeTotalTimeout。
		retryReq, err := http.NewRequestWithContext(probeCtx, "POST", clineAPIBase()+"/chat/completions", bytes.NewReader(retryJSON))
		if err == nil {
			retryReq.Header = clineHeaders(token, sessionID)
			retryResp, retryErr := probeClient.Do(retryReq)
			if retryErr == nil {
				retryBody, _ := io.ReadAll(io.LimitReader(retryResp.Body, 64<<10))
				retryResp.Body.Close()
				resp, bodyBytes, bodyStr = retryResp, retryBody, string(retryBody)
			}
		}
	}

	if resp.StatusCode == 429 {
		// 与请求路径同口径分流（2026-11-09）：此前这里直接调 markAccountCooldown，
		// 解析不出时长就落到它 18h 的兜底，一次面板 Test 就能把健康账号雪藏一天。
		duration := cline429CooldownDuration(cline.AccountLabel(acc), bodyStr, resp.Header.Get("Retry-After"))
		reason := "429: " + kit.Truncate(bodyStr, 500)
		until := markAccountCooldown(acc, reason, duration)
		log.Printf("Test hit 429 on %s, cooldown %v", cline.AccountLabel(acc), duration)
		return map[string]any{
			"accountId": acc.AccountID,
			"label":     cline.AccountLabel(acc),
			"status":    "cooldown",
			"reason":    reason,
			// RFC3339（带时区）：面板用 new Date(...).toLocaleString() 渲染成浏览器本地时间；
			// 服务器格式化只能给出容器时区读数，同一时刻会显示成两个钟点
			"cooldownUntil": until.UTC().Format(time.RFC3339),
			"remaining":     formatDuration(time.Until(until)),
			"httpStatus":    resp.StatusCode,
		}, "cooldown"
	}

	if resp.StatusCode == 401 {
		poolMu.Lock()
		u := usageForLocked(acc)
		u.Status = "expired"
		u.LastReason = "401 unauthorized"
		u.CooldownUntil = time.Time{}
		savePoolUsageLocked()
		poolMu.Unlock()
		return map[string]any{
			"accountId":  acc.AccountID,
			"label":      cline.AccountLabel(acc),
			"status":     "expired",
			"reason":     "401 unauthorized",
			"httpStatus": resp.StatusCode,
		}, "expired"
	}

	if resp.StatusCode != 200 {
		// 其它错误：不强制冷却，按一次失败处理
		return map[string]any{
			"accountId":  acc.AccountID,
			"label":      cline.AccountLabel(acc),
			"status":     "error",
			"reason":     fmt.Sprintf("API %d: %s", resp.StatusCode, kit.Truncate(bodyStr, 300)),
			"httpStatus": resp.StatusCode,
		}, "error"
	}

	// 2026-11-26 事故加固（凭据 11 实案）：200 但响应体不是 API 响应（出口
	// 拦截页/代理劫持）不算通过——请求没到上游，清冷却/改 active 是假阳性。
	// 此处不改账号状态：拦截页说明不了凭据健康，不罚号。
	if ok, vr := probeBodyVerdict(bodyStr); !ok {
		return map[string]any{
			"accountId":  acc.AccountID,
			"label":      cline.AccountLabel(acc),
			"status":     "error",
			"reason":     fmt.Sprintf("HTTP 200 but not an API response: %s", vr),
			"httpStatus": resp.StatusCode,
		}, "error"
	}

	// 成功：清除所有异常状态（冷却/过期/原因），并递增使用计数
	poolMu.Lock()
	u := usageForLocked(acc)
	u.Status = "active"
	u.LastReason = ""
	u.CooldownUntil = time.Time{}
	poolMu.Unlock()
	bumpUsage(acc)
	// Test 也是真实上游消耗：记账口径与 /v1 业务流量统一（2026-10-27 用户定）。
	// 响应可能被 {data:{...}} 包裹（与直通路径同款），usage 从 bodyStr 提取。
	if u := usageFromChatPayload(bodyStr); len(u) > 0 {
		if n := usageTokens(u, nil); n > 0 {
			recordAccountTokens(acc, n)
		}
	}
	return map[string]any{
		"accountId":  acc.AccountID,
		"label":      cline.AccountLabel(acc),
		"status":     "active",
		"reason":     "ok",
		"httpStatus": resp.StatusCode,
		"prevStatus": prevStatus,
	}, "active"
}

func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}
	days := int(d / (24 * time.Hour))
	d -= time.Duration(days) * 24 * time.Hour
	hours := int(d / time.Hour)
	d -= time.Duration(hours) * time.Hour
	mins := int(d / time.Minute)
	d -= time.Duration(mins) * time.Minute
	secs := int(d / time.Second)
	parts := []string{}
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%dd", days))
	}
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	if mins > 0 {
		parts = append(parts, fmt.Sprintf("%dm", mins))
	}
	if secs > 0 && days == 0 && hours == 0 {
		parts = append(parts, fmt.Sprintf("%ds", secs))
	}
	if len(parts) == 0 {
		return "0s"
	}
	return strings.Join(parts, " ")
}

// Global proxy config (mutable via API)
var (
	proxyConfig   = defaultProxyConfig()
	proxyConfigMu sync.Mutex
)

type proxyConfigData struct {
	Headers map[string]string `json:"headers"`
}

func defaultProxyConfig() *proxyConfigData {
	return &proxyConfigData{
		Headers: map[string]string{
			"User-Agent":         clineUserAgent(),
			"HTTP-Referer":       "https://cline.bot",
			"X-Title":            "Cline",
			"X-IS-MULTIROOT":     "false",
			"X-CLIENT-TYPE":      "cline-cli",
			"X-CLIENT-VERSION":   clineClientVersion,
			"X-PLATFORM":         "cli",
			"X-PLATFORM-VERSION": clineClientVersion,
			"X-CORE-VERSION":     clineCoreVersion,
		},
	}
}

// normalizeIdentityHeaders 把持久化配置里"仍是历史版本号"的客户端指纹头升级到
// 当前常量，返回改写条数。
//
// 必要性：持久化 headers 会整体覆盖 clineHeaders 的默认值（pool 加载时回放），
// 所以客户端版本升级后，线上会继续发旧指纹（如 Cline/3.0.70、core 0.0.92），
// 新常量对已部署实例形同虚设。这里只改写"明确是旧默认形态"的值：
// UA 形如 "Cline/x.y.z"（可带历史 ai-sdk 后缀，版本段必须是纯 semver），
// 版本号头形如 "x.y.z"。用户自定义的其它取值一律不动。
func normalizeIdentityHeaders(h map[string]string) int {
	n := 0
	for k, v := range h {
		var want string
		switch http.CanonicalHeaderKey(k) {
		case "User-Agent":
			if !isClineVersionedUA(v) {
				continue
			}
			want = clineUserAgent()
		case "X-Client-Version", "X-Platform-Version":
			if !isSemver(v) {
				continue
			}
			want = clineClientVersion
		case "X-Core-Version":
			if !isSemver(v) {
				continue
			}
			want = clineCoreVersion
		default:
			continue
		}
		if isClineUA(v) && want == v { // UA 已是最新完整形态
			continue
		}
		if v != want {
			h[k] = want
			n++
		}
	}
	return n
}

// isSemver 判断是否为纯三段数字版本号（x.y.z）。
func isSemver(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for i := 0; i < len(p); i++ {
			if p[i] < '0' || p[i] > '9' {
				return false
			}
		}
	}
	return true
}

// isClineVersionedUA 判断是否为 "Cline/<semver>" 开头的自产 UA 形态
// （其后可跟任意后缀）。
func isClineVersionedUA(v string) bool {
	if !strings.HasPrefix(v, "Cline/") {
		return false
	}
	rest := v[len("Cline/"):]
	if i := strings.IndexByte(rest, ' '); i >= 0 {
		rest = rest[:i]
	}
	return isSemver(rest)
}

// isClineUA 判断是否为完整自产 UA（带 ai-sdk 后缀）。
func isClineUA(v string) bool {
	return strings.HasPrefix(v, "Cline/") && strings.Contains(v, " ai-sdk/")
}

func getProxyConfig() *proxyConfigData {
	proxyConfigMu.Lock()
	defer proxyConfigMu.Unlock()
	return proxyConfig
}

func setProxyConfig(c *proxyConfigData) {
	proxyConfigMu.Lock()
	defer proxyConfigMu.Unlock()
	proxyConfig = c
}

// validHeaderName 仅接受 token 字符（字母/数字/连字符），阻止头部注入。
func validHeaderName(k string) bool {
	if k == "" {
		return false
	}
	for i := 0; i < len(k); i++ {
		c := k[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

// validHeaderValue 拒绝 CR/LF 及其他控制字符（可见 ASCII 与空格/制表除外）。
func validHeaderValue(v string) bool {
	for i := 0; i < len(v); i++ {
		c := v[i]
		if (c < 0x20 && c != '\t') || c == 0x7f {
			return false
		}
	}
	return true
}

// GET /admin/api/keys
func handleAdminGetKeys(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	// poolKeysSnapshot: 在池锁内取副本，避免与并发的 key 增删竞态
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Data: map[string]any{"keys": poolKeysSnapshot()}})
}

// POST /admin/api/keys/generate
func handleAdminGenerateKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	// key 只能来自 crypto/rand —— 时间戳生成的 key 可预测，
	// 而它把守着公网暴露的 /v1 接口
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		panel.WriteAPI(w, http.StatusInternalServerError, panel.ApiResponse{Error: "keygen failed"})
		return
	}
	key := "afree_" + hex.EncodeToString(b)
	setGlobalClientKeys(append(globalClientKeys(), key))
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Data: map[string]any{"key": key}})
}

// POST /admin/api/keys/delete  body: { key }
func handleAdminDeleteKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}
	keys := globalClientKeys()
	for i, k := range keys {
		if k == req.Key {
			keys = append(keys[:i], keys[i+1:]...)
			break
		}
	}
	setGlobalClientKeys(keys)
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Message: "Key deleted"})
}

// POST /admin/api/accounts/proxy  body: { accountId, main, backup }
// 设置/清除账号的绑定出口（代理隔离，proxy_binding.go）。main/backup 传空串
// 即清除对应槽位；两者都为空 = 解除绑定，账号回到全局代理规则。
func handleAdminAccountSetProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		AccountID string `json:"accountId"`
		Main      string `json:"main"`
		Backup    string `json:"backup"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}
	if req.AccountID == "" {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "accountId is required"})
		return
	}
	if err := setAccountProxyBinding(req.AccountID, req.Main, req.Backup); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Message: "Proxy binding saved"})
}

// GET /admin/api/config
func handleAdminConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	cfg := getProxyConfig()
	address := r.Host
	if address == "" {
		address = proxyListenAddress
	}
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Data: map[string]any{
		"address":              address,
		"strategy":             globalStrategy(),
		"version":              version,
		"poolPath":             poolDataPath(),
		"headers":              cfg.Headers,
		"clineUseProxies":      poolClineUseProxies(),
		"adminLogEnabled":      poolAdminLogEnabled(),
		"clineCatalogFeedOnly": globalClineCatalogFeedOnly(),
		"toolRename":           toolRenamePayload(),
		"hedgeEnabled":         gwconfig.GlobalHedgeEnabled(),
	}})
}

// toolRenamePayload 工具改名配置的面板视图（nil 配置展开成全关缺省）。
func toolRenamePayload() map[string]any {
	c := gwconfig.GetToolRename()
	plats := c.Platforms
	if plats == nil {
		plats = map[string]bool{}
	}
	return map[string]any{
		"prefix":    c.Prefix,
		"platforms": plats,
	}
}

// POST /admin/api/config/update  body: { strategy?, headers?, clineUseProxies?, adminLogEnabled?, clineCatalogFeedOnly?, hedgeEnabled?, toolRename? }
func handleAdminUpdateConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	var req struct {
		Strategy             string            `json:"strategy"`
		Headers              map[string]string `json:"headers"`
		ClineUseProxies      *bool             `json:"clineUseProxies"`
		AdminLogEnabled      *bool             `json:"adminLogEnabled"`
		ClineCatalogFeedOnly *bool             `json:"clineCatalogFeedOnly"`
		HedgeEnabled         *bool             `json:"hedgeEnabled"`
		ToolRename           *struct {
			Prefix    string          `json:"prefix"`
			Platforms map[string]bool `json:"platforms"`
		} `json:"toolRename"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid JSON"})
		return
	}

	// 全部字段先校验、后落盘：此前 toolRename 先写、strategy/headers 后校验，
	// 非法 strategy 或 header 会返回 400 但前半已生效。
	var pendingToolRename *gwconfig.ToolRenameConfig
	if req.ToolRename != nil {
		tr := gwconfig.ToolRenameConfig{Prefix: req.ToolRename.Prefix, Platforms: req.ToolRename.Platforms}
		if err := tr.Normalize(); err != nil {
			panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
			return
		}
		pendingToolRename = &tr
	}
	if req.Strategy != "" {
		// 与 /opencode/config/update 同口径：env 锁定策略时整次拒绝，
		// 不能让网关策略统一保存把面板值写进去却不生效。
		if poolStrategyEnvLocked() {
			panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "POOL_STRATEGY is set and takes precedence; unset the env var to control the rotation strategy from the panel"})
			return
		}
		switch req.Strategy {
		case "round_robin", "fill", "random":
		default:
			panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: "invalid strategy, must be: round_robin, fill, random"})
			return
		}
	}

	// 写时复制：getProxyConfig 返回的是被请求路径并发读取的活配置，
	// 直接原地改 Headers 会与读方竞态（concurrent map read/write
	// 直接 panic 进程）；先验证全部字段，再整体替换。
	// 调度策略存 afree-config.json（setGlobalStrategy 自行落盘），不在此复制。
	cfg := getProxyConfig()
	// 本 handler 不再预填旧 Headers 拷贝（2026-12-12 Fix3）：headers 键
	// 出现时改为整表替换——前端 saveHeaders() 从 DOM 整表提交，缺席的键
	// 即“已删”，合并保留会让删除复活（原唯一异类语义）。newCfg 只承载
	// 需要经 setProxyConfig/persistProxyConfig 落盘的整表，初始值为空表；
	// 未带 headers 键时不构造新配置、不落盘（changed 路径自理）。
	newCfg := cfg
	changed := false

	var pendingHeaders map[string]string
	headersChanged := false
	if req.Headers != nil {
		// 整表替换（2026-12-12 Fix3）：先全量校验，通过后以提交集为落盘表；
		// 空 map = 清空全部自定义头。校验失败零写入，不得半截落盘。
		// 自定义头最终会被 Set 到上游请求上：注入 CR/LF 或控制字符
		// 可能造成请求走私，格式不合法直接拒绝
		clean := make(map[string]string, len(req.Headers))
		for k, v := range req.Headers {
			if !validHeaderName(k) || !validHeaderValue(v) {
				panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: fmt.Sprintf("invalid header %q: name allows letters/digits/hyphen, value must not contain control characters", k)})
				return
			}
			clean[k] = v
		}
		pendingHeaders = clean
		headersChanged = true
	}

	// 校验全部通过后才开始写入。
	if pendingToolRename != nil {
		if err := gwconfig.SetToolRename(*pendingToolRename); err != nil {
			panel.WriteAPI(w, http.StatusBadRequest, panel.ApiResponse{Error: err.Error()})
			return
		}
	}
	if req.Strategy != "" {
		setGlobalStrategy(req.Strategy)
		changed = true
	}
	if headersChanged {
		newCfg = &proxyConfigData{Headers: pendingHeaders}
		changed = true
	}

	// cline 走共享出口代理池的开关：存在 proxy-config.json 的代理池段。
	// 未设置（nil）默认开启，见 poolClineUseProxies。
	if req.ClineUseProxies != nil {
		setPlatformUseProxies("cline", req.ClineUseProxies)
		changed = true
	}

	// /admin 访问日志开关：存 afree-config.json，未设置（nil）默认关闭。
	if req.AdminLogEnabled != nil {
		setGlobalAdminLogEnabled(*req.AdminLogEnabled)
		changed = true
	}

	// 对冲请求全局开关：存 afree-config.json，未设置（nil）默认启用。
	if req.HedgeEnabled != nil {
		gwconfig.SetGlobalHedgeEnabled(*req.HedgeEnabled)
		changed = true
	}

	// cline 目录「仅展示插件免费」开关：存 cline-config.json（2026-11-17 配置重组迁入），未设置（nil）
	// 默认关闭（展示全部免费目录）。/admin/api/models 侧按此过滤，见 models.go。
	if req.ClineCatalogFeedOnly != nil {
		setGlobalClineCatalogFeedOnly(*req.ClineCatalogFeedOnly)
		changed = true
	}

	if changed {
		setProxyConfig(newCfg)
		persistProxyConfig(newCfg)
		cfg = newCfg
	}

	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Data: map[string]any{
		"strategy": globalStrategy(),
		"headers":  cfg.Headers,
	}})
}

// GET /admin/api/models
func handleAdminModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	if exclusive.IsHidden(platCline) {
		panel.WriteAPI(w, http.StatusNotFound, panel.ApiResponse{Error: "not found"})
		return
	}
	ensureModelsFresh()
	// 展示门控（2026-10-27 与各平台统一）：没有任何启用账号时不
	// 对外提供模型目录——列出来也调不通。credentialsEnabled 供前端区分
	// 「无凭据」（引导启用账号）与「目录为空」两种空态。
	credentialsEnabled := platformHasRoutableCredential(platCline)
	// 用 APIModelList 而不是裸 getFreeModels：面板与 /v1/models 必须同一份
	// snake_case 字段（context_length/max_output_tokens/metadata_source…）。
	// 裸 ModelInfo 走 camelCase，前端 modelMetaTags 读不到，标签整块丢失
	// （2026-12-03 审计实证）。APIModelList 内部同样执行可路由门控与
	// CatalogFeedOnly 过滤，不会绕过既有语义。
	models := cline.APIModelList()
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Data: map[string]any{
		"models":             models,
		"lastSync":           cline.LastSyncTime(),
		"credentialsEnabled": credentialsEnabled,
	}})
}

// POST /admin/api/models/refresh
// 2026-10-31：改走全平台统一的刷新契约（见 admin_models_refresh.go）。Cline 的
// 目录同步是异步 goroutine（要遍历多个上游，同步等会让面板卡几十秒），如实
// 返回 sync_started —— 前端按同一套 key 渲染，不再拿「已刷新」冒充结果。
func handleAdminModelsRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	// 与 zen 同口径：无启用账号时拒绝同步并给出提示（目录此时也不展示，
	// 同步无意义）。
	if exclusive.IsHidden(platCline) {
		panel.WriteAPI(w, http.StatusNotFound, panel.ApiResponse{Error: "not found"})
		return
	}
	if !platformHasRoutableCredential(platCline) {
		panel.WriteCatalogNoCredential(w, platCline)
		return
	}
	initModelsCache()
	if syncing := cline.SyncInProgress(); syncing {
		panel.WriteCatalogAlreadyRunning(w, platCline)
		return
	}
	go syncModelsOnce()
	panel.WriteCatalogSyncStarted(w, platCline)
}

// GET /admin/api/stats
func handleAdminStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}

	total, active, cooldown, expired := poolStatusCounts()

	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Data: map[string]any{
			"total":    total,
			"active":   active,
			"cooldown": cooldown,
			"expired":  expired,
			"strategy": globalStrategy(),
			"version":  version,
		},
	})
}

// GET /admin/api/logs 最近请求日志（对话/调用历史）
func handleRequestLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	logs := reqlog.LoadRequestLogs()
	if logs == nil {
		logs = []reqlog.RequestLog{}
	}
	// 倒序返回（最新在前）
	for i, j := 0, len(logs)-1; i < j; i, j = i+1, j-1 {
		logs[i], logs[j] = logs[j], logs[i]
	}
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: true,
		Data: map[string]any{
			"logs": logs,
		},
	})
}

// POST /admin/api/headers/reset 恢复默认请求头（模拟 Cline CLI 的出厂集合），
// 与保存一致地持久化到账号池文件。调度策略不受影响。
func handleAdminHeadersReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	def := defaultProxyConfig()
	newCfg := &proxyConfigData{Headers: def.Headers}
	setProxyConfig(newCfg)
	persistProxyConfig(newCfg)
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Data: map[string]any{"headers": newCfg.Headers}})
}

// POST /admin/api/accounts/proxy/clear 一键清空全部账号的代理绑定，
// 全部回到"全局"默认值。
func handleAdminAccountClearProxies(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	n := clearAllAccountProxies()
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Message: fmt.Sprintf("Cleared bindings on %d account(s)", n)})
}

// POST /admin/api/keys/proxy/clear 一键清空全部 zen key 的代理绑定，
// 全部回到"全局"默认值（启用状态不受影响）。
func handleZenKeyClearProxies(w http.ResponseWriter, r *http.Request) {
	keypool.HandleClearProxies(w, r, zenKeyPoolImpl, keypool.ClearMessage)
}

// handleRequestStats GET /admin/api/request-stats —— 仪表盘统计区数据：
// 各路由进程生命周期内的请求数/错误数/平均耗时 + 计数起点。
func handleRequestStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	since, routes := reqlog.RouteStatsSnapshot()
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{Success: true, Data: map[string]any{
		"since":  since,
		"routes": routes,
	}})
}
