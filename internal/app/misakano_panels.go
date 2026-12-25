package app

// misakano_panels.go —— misakano 面板族三平台（traework/xhxwork/loomy）的
// app 装配与面板管理 API（2026-11-30 平台基线变更）。
//
// 装配职责：
//   - Start 三个子系统（失败只打日志，平台闸按 nil 子系统 503）；
//   - 出站接管（applyPlatformEgress，见 traework_egress.go）；
//   - 面板挂载（/admin/traework/ /admin/xhxwork/ /admin/loomy/，管理会话
//     Cookie 复用——vendor 面板 APIKey 恒空，门禁在 /admin 会话）。
//
// 管理 API（/admin/api/<x>/*）：账号列表/启停（反代开关，新增身份默认禁用）、
// 删除、批量启停、走池开关、配置读写（引擎 config JSON 透传）、面板摘要
//（dashboard/统计卡消费）。

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"afree-proxy/internal/codearts"
	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/panel"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// initMisakanoPanels Start 三子系统 + 出站接管 + 面板挂载（StartProxy 早期
// 调用一次，mux 是 /admin 静态路由的宿主）。
func initMisakanoPanels() {
	if _, err := traework.Start(); err != nil {
		log.Printf("traework start: %v", err)
	}
	if _, err := xhxwork.Start(); err != nil {
		log.Printf("xhxwork start: %v", err)
	}
	if _, err := loomy.Start(); err != nil {
		log.Printf("loomy start: %v", err)
	}
	if _, err := codearts.Start(); err != nil {
		log.Printf("codearts start: %v", err)
	}
	applyPlatformEgress()
	// 目录同步已并入 startPlatformCatalogRefreshers（catalog_refreshers.go）。
}

// MountMisakanoPanels 把三块源面板挂到指定 mux（proxy.go 装配点调用）。
func MountMisakanoPanels(mux *http.ServeMux) {
	mux.Handle("/admin/traework/", panel.AdminCORS(panel.AdminAuthMiddleware(hiddenPanelGate("traework", traeworkAdminHandler()))))
	mux.Handle("/admin/xhxwork/", panel.AdminCORS(panel.AdminAuthMiddleware(hiddenPanelGate("xhxwork", xhxworkAdminHandler()))))
	mux.Handle("/admin/loomy/", panel.AdminCORS(panel.AdminAuthMiddleware(hiddenPanelGate("loomy", loomyAdminHandler()))))
	mux.Handle("/admin/codearts/", panel.AdminCORS(panel.AdminAuthMiddleware(hiddenPanelGate("codearts", codeartsAdminHandler()))))
	// xhxwork 浏览器 OAuth 回调：官方授权页只认 127.0.0.1:<port>/auth/callback
	// 这个精确根路径；/admin/xhxwork/ 的前缀重写够不到 vendor 的根路由，必须
	// 单独暴露（2026-12-02）。state 随机一次性，vendor 设计为无会话鉴权。
	mux.HandleFunc("/auth/callback", hiddenPanelGate("xhxwork", func(w http.ResponseWriter, r *http.Request) {
		s := xhxwork.Current()
		if s == nil {
			http.NotFound(w, r)
			return
		}
		s.ServeAuthCallback(w, r)
	}))
	// codearts 浏览器 OAuth 回调：授权页跳 127.0.0.1:<afree端口>/oauth/callback
	// 精确根路径，同 xhxwork 模式单独暴露；会话 secret/ticket 一次性校验在 vendor。
	mux.HandleFunc("/oauth/callback", hiddenPanelGate("codearts", func(w http.ResponseWriter, r *http.Request) {
		s := codearts.Current()
		if s == nil {
			http.NotFound(w, r)
			return
		}
		s.ServeOAuthCallback(w, r)
	}))
}

// hiddenPanelGate 备用实例上独享平台的「原版面板 / OAuth 回调」闸（2026-12-09
// 审计）：/admin/api/* 已由 adminHiddenGuard 覆盖，但 /admin/<x>/ 源面板与
// /auth/callback 是直接挂载、不经过那层；源面板里的 Test/签到/刷新全是真
// 上游请求，隐藏平台必须在这里就按未接入 404，保证三节点独享的零上游承诺。
func hiddenPanelGate(kind string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if exclusive.IsHidden(kind) {
			http.NotFound(w, r)
			return
		}
		h(w, r)
	}
}

// 面板 handler 按请求取 Current()：配置导入会停/起子系统，挂载时捕获旧
// Panel 会让导入后仍指向已停的池（2026-12-03）。
func traeworkAdminHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := traework.Current()
		if s == nil {
			http.Error(w, "TraeWork subsystem unavailable", http.StatusServiceUnavailable)
			return
		}
		s.AdminHandler().ServeHTTP(w, r)
	}
}

func xhxworkAdminHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := xhxwork.Current()
		if s == nil {
			http.Error(w, "xhxwork subsystem unavailable", http.StatusServiceUnavailable)
			return
		}
		s.AdminHandler().ServeHTTP(w, r)
	}
}

func loomyAdminHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := loomy.Current()
		if s == nil {
			http.Error(w, "loomy subsystem unavailable", http.StatusServiceUnavailable)
			return
		}
		s.AdminHandler().ServeHTTP(w, r)
	}
}

func codeartsAdminHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := codearts.Current()
		if s == nil {
			http.Error(w, "CodeArts subsystem unavailable", http.StatusServiceUnavailable)
			return
		}
		s.AdminHandler().ServeHTTP(w, r)
	}
}

// ============ 管理 API handlers ============

// misakanoAccountRow 账号列表行的统一形状（前端三张表共用渲染器）。
type misakanoAccountRow struct {
	ID          string `json:"id"`
	Nickname    string `json:"nickname,omitempty"`
	Disabled    bool   `json:"disabled"`
	Cooling     bool   `json:"cooling"`
	Routing     bool   `json:"routing"`
	ProxyMain   string `json:"proxy_main,omitempty"`   // per-账号绑定主出口(2026-12-02 L2;traework 先行)
	ProxyBackup string `json:"proxy_backup,omitempty"` // per-账号绑定备出口
	Credits     any    `json:"credits,omitempty"`
	Detail      any    `json:"detail,omitempty"`
	// 账号行数据列（2026-12-02 与 WB 对齐）：今日/累计 token、最近成功时间、
	// 冷却恢复时刻、今日签到结果。
	TokensToday  int64  `json:"tokensToday,omitempty"`
	TokensTotal  int64  `json:"tokensTotal,omitempty"`
	LastUsed     string `json:"lastUsed,omitempty"`
	CoolingUntil string `json:"cooling_until,omitempty"`
	CheckinDay   string `json:"checkin_day,omitempty"`
	CheckinOK    bool   `json:"checkin_ok,omitempty"`
}

// ---- 平台差异表（2026-12-06 抽象重构 B2 收敛）----

// misakanoPlatform 九组管理面 handler 的平台差异表。tw/xh 引擎池逐字同构
// （Pool.List/Status/Enable/Remove + AuthByUID 持锁改名）；loomy vendor
// Account 模型不同（Pool.All/Get、Enabled/Remark 委托域包、delete 预校验+
// 先清绑定、config 无 maxOnly）——真差异留在闭包里，合并的是 HTTP 模式。
type misakanoPlatform struct {
	display    string   // 503 文案平台名（"TraeWork" 大写 T 是排障契约）
	idMissing  string   // id 缺失文案（"uid is required"/"name is required"）
	idJSON     string   // JSON body id 字段名（"uid"/"name"——loomy 真差异）
	idsMissing string   // id+enabled 缺失文案
	quickKeys  []string // config-update 快捷键（stripMisakanoQuickKeys 参数）
	hasMaxOnly bool     // traework 独有（config 响应多 maxOnly 键）

	sub           func() bool                        // 子系统就绪检查
	listRows      func() ([]misakanoAccountRow, int) // 前提：sub()==true
	routable      func() int
	setRouting    func(id string, enabled bool)
	setRoutingAll func(enabled bool) int
	exists        func(id string) bool
	setEnabled    func(id string, enabled bool) bool
	setNickname   func(id, nick string) bool
	setProxy      func(id, main, backup string) error
	deleteAcct    func(id string) bool
	// displayOrder 账号显示顺序意志（2026-12-12 拖拽排序补齐）：get 读副本供
	// 列表按拖拽序渲染，set 为重排端点唯一写入口（落顶层 -config.json）。
	displayOrder  func() []string
	setDisplayOdr func(ids []string)
	configData    func() map[string]any
	savePatch     func(raw []byte) ([]string, error)
	setUseProxies func(v *bool)
	setMaxOnly    func(v bool) // nil = 无 maxOnly（xhx/loomy）
	// enableNickNoSub loomy enable/nickname 无 503 闸（真差异）：域包
	// SetAccountEnabled/SetAccountRemark 内部自查 Current()==nil→false→404。
	// tw/xh 的 Pool.Enable/AuthByUID 会 panic on nil，必须先过 503 闸。
	enableNickNoSub bool
}

var misakanoFamily = map[string]*misakanoPlatform{
	"traework": misakanoTraeworkAdapter(),
	"xhxwork":  misakanoXhxworkAdapter(),
	"loomy":    misakanoLoomyAdapter(),
	"codearts": misakanoCodeartsAdapter(),
}

// misakanoFillRow 行公共后处理：今日/累计 token + 最近使用 + per-账号绑定。
// bindings/usages 类型在 B1/B4 收敛后跨平台统一（exitpool.Binding / kit.UsageRow）。
func misakanoFillRow(row *misakanoAccountRow, id string,
	bindings map[string]exitpool.Binding, usages map[string]kit.UsageRow) {
	if u, ok := usages[id]; ok {
		row.TokensToday, row.TokensTotal = u.Today, u.Total
		if !u.LastUsed.IsZero() {
			row.LastUsed = u.LastUsed.Format(time.RFC3339)
		}
	}
	if b, bound := bindings[id]; bound && (b.Main != "" || b.Backup != "") {
		row.ProxyMain = b.Main
		row.ProxyBackup = b.Backup
	}
}
func misakanoTraeworkAdapter() *misakanoPlatform {
	return &misakanoPlatform{
		display: "TraeWork", idJSON: "uid", idMissing: "uid is required", idsMissing: "uid and enabled are required",
		quickKeys: []string{"maxOnly", "useProxies"}, hasMaxOnly: true,
		sub:           func() bool { return traework.Current() != nil },
		routable:      traework.RoutableCount,
		setRouting:    traework.SetRoutingEnabled,
		setRoutingAll: traework.SetRoutingAll,
		setUseProxies: traework.SetUseProxies,
		setMaxOnly:    traework.SetMaxOnly,
		displayOrder:  traework.DisplayOrder,
		setDisplayOdr: traework.SetDisplayOrder,
		listRows: func() ([]misakanoAccountRow, int) {
			s := traework.Current()
			bindings := traework.TraeworkProxyBindingsSnapshot()
			usages := traework.AccountUsage()
			rows := make([]misakanoAccountRow, 0, 16)
			for _, st := range s.Pool.List() {
				row := misakanoAccountRow{
					ID: st.UID, Nickname: st.Nickname,
					Disabled:   st.Disabled,
					Cooling:    st.Cooling || st.ErrCount >= 3 || st.Degraded > 0,
					Routing:    traework.RoutingEnabled(st.UID),
					Detail:     st,
					CheckinDay: st.CheckinDay, CheckinOK: st.CheckinOK,
				}
				if st.Cooling && !st.Until.IsZero() {
					row.CoolingUntil = st.Until.Format(time.RFC3339)
				}
				misakanoFillRow(&row, st.UID, bindings, usages)
				rows = append(rows, row)
			}
			return rows, traework.RoutableCount()
		},
		exists: func(id string) bool {
			_, ok := traework.Current().Pool.Status(id)
			return ok
		},
		setEnabled: func(id string, enabled bool) bool {
			s := traework.Current()
			if enabled {
				// 上游 2026-12-08 起 Enable 返回 (bool, error)：error 是落盘失败，
				// 内存已启用但 state.json 可能没写成功——照实记日志，别静默吞掉。
				ok, err := s.Pool.Enable(id)
				if err != nil {
					log.Printf("traework enable %s: state save failed: %v", id, err)
				}
				return ok
			}
			if _, ok := s.Pool.Status(id); !ok {
				return false
			}
			s.Pool.Disable(id, "disabled from afree panel")
			return true
		},
		setNickname: func(id, nick string) bool {
			a := traework.Current().Pool.AuthByUID(id)
			if a == nil {
				return false
			}
			a.Lock()
			a.Nickname = nick
			a.Unlock()
			return a.SaveAtomic() == nil
		},
		setProxy: func(id, main, backup string) error {
			return traework.SetTraeworkProxyBinding(id, main, backup)
		},
		deleteAcct: func(id string) bool {
			s := traework.Current()
			// 上游 2026-12-08 起 Remove 返回 (auth, bool, error)：error 是落盘
			// 失败（内存已删但 state.json 可能留旧号），记日志但按内存结果返回。
			_, ok, err := s.Pool.Remove(id)
			if err != nil {
				log.Printf("traework remove %s: state save failed: %v", id, err)
			}
			if !ok {
				return false
			}
			_ = traework.SetTraeworkProxyBinding(id, "", "")
			_ = os.Remove(filepath.Join(traework.DataDir(), "auths", filepath.Base(id)+".json"))
			return true
		},
		configData: func() map[string]any {
			s := traework.Current()
			return map[string]any{
				"config": s.Cfg, "routable": traework.RoutableCount(),
				"accounts": len(s.Pool.List()), "useProxies": traework.UseProxies(),
				"maxOnly": traework.MaxOnlyEnabled(),
			}
		},
		savePatch: func(raw []byte) ([]string, error) {
			return traework.SaveConfigPatch(raw)
		},
	}
}

func misakanoXhxworkAdapter() *misakanoPlatform {
	a := misakanoTraeworkAdapter()
	// xhxwork 与 traework 引擎池逐字同构（Pool.List/Status/Enable/Remove +
	// AuthByUID 持锁改名），仅域名与错误文案不同——直接替换标识符。
	a.display = "xhxwork"
	a.hasMaxOnly = false
	a.setMaxOnly = nil
	// quickKeys 必须同步收窄（2026-12-12 Fix4）：xhx 无 maxOnly 开关，
	// 若仍带 maxOnly 键，前端送的 maxOnly 会被 stripMisakanoQuickKeys
	// 摘走且无人接住（静默丢弃）；loomy 同口径单键。
	a.quickKeys = []string{"useProxies"}
	a.sub = func() bool { return xhxwork.Current() != nil }
	a.routable = xhxwork.RoutableCount
	a.setRouting = xhxwork.SetRoutingEnabled
	a.setRoutingAll = xhxwork.SetRoutingAll
	a.setUseProxies = xhxwork.SetUseProxies
	a.displayOrder = xhxwork.DisplayOrder
	a.setDisplayOdr = xhxwork.SetDisplayOrder
	a.listRows = func() ([]misakanoAccountRow, int) {
		s := xhxwork.Current()
		bindings := xhxwork.XhxworkProxyBindingsSnapshot()
		usages := xhxwork.AccountUsage()
		rows := make([]misakanoAccountRow, 0, 16)
		for _, st := range s.Pool.List() {
			row := misakanoAccountRow{
				ID: st.UID, Nickname: st.Nickname,
				Disabled:   st.Disabled,
				Cooling:    st.Cooling || st.ErrCount >= 3 || st.Degraded > 0,
				Routing:    xhxwork.RoutingEnabled(st.UID),
				Detail:     st,
				CheckinDay: st.CheckinDay, CheckinOK: st.CheckinOK,
			}
			if st.Cooling && !st.Until.IsZero() {
				row.CoolingUntil = st.Until.Format(time.RFC3339)
			}
			misakanoFillRow(&row, st.UID, bindings, usages)
			rows = append(rows, row)
		}
		return rows, xhxwork.RoutableCount()
	}
	a.exists = func(id string) bool {
		_, ok := xhxwork.Current().Pool.Status(id)
		return ok
	}
	a.setEnabled = func(id string, enabled bool) bool {
		s := xhxwork.Current()
		if enabled {
			return s.Pool.Enable(id)
		}
		if _, ok := s.Pool.Status(id); !ok {
			return false
		}
		s.Pool.Disable(id, "disabled from afree panel")
		return true
	}
	a.setNickname = func(id, nick string) bool {
		a := xhxwork.Current().Pool.AuthByUID(id)
		if a == nil {
			return false
		}
		a.Lock()
		a.Nickname = nick
		a.Unlock()
		return a.SaveAtomic() == nil
	}
	a.setProxy = func(id, main, backup string) error {
		return xhxwork.SetXhxworkProxyBinding(id, main, backup)
	}
	a.deleteAcct = func(id string) bool {
		s := xhxwork.Current()
		if _, ok := s.Pool.Remove(id); !ok {
			return false
		}
		_ = xhxwork.SetXhxworkProxyBinding(id, "", "")
		_ = os.Remove(filepath.Join(xhxwork.DataDir(), "auths", filepath.Base(id)+".json"))
		return true
	}
	a.configData = func() map[string]any {
		s := xhxwork.Current()
		return map[string]any{
			"config": s.Cfg, "routable": xhxwork.RoutableCount(),
			"accounts": len(s.Pool.List()), "useProxies": xhxwork.UseProxies(),
		}
	}
	a.savePatch = func(raw []byte) ([]string, error) {
		return xhxwork.SaveConfigPatch(raw)
	}
	return a
}

func misakanoLoomyAdapter() *misakanoPlatform {
	return &misakanoPlatform{
		display: "loomy", idJSON: "name", idMissing: "name is required", idsMissing: "name and enabled are required",
		quickKeys: []string{"useProxies"}, hasMaxOnly: false,
		enableNickNoSub: true,
		sub:             func() bool { return loomy.Current() != nil },
		routable:        loomy.RoutableCount,
		setRouting:      loomy.SetRoutingEnabled,
		setRoutingAll:   loomy.SetRoutingAll,
		setUseProxies:   loomy.SetUseProxies,
		displayOrder:    loomy.DisplayOrder,
		setDisplayOdr:   loomy.SetDisplayOrder,
		listRows: func() ([]misakanoAccountRow, int) {
			s := loomy.Current()
			bindings := loomy.LoomyProxyBindingsSnapshot()
			usages := loomy.AccountUsage()
			rows := make([]misakanoAccountRow, 0, 16)
			for _, a := range s.Pool.All() {
				// 积分口径与 vendor 面板一致：available = 当前可用总额（缺失回落
				// balance）；realm 恒 cn（引擎只有国内站）。
				detail := map[string]any{"realm": "cn", "credit_unit": "points"}
				if a.Available != nil {
					detail["credits"] = *a.Available
				} else if a.Balance != nil {
					detail["credits"] = *a.Balance
				}
				checkinDone := a.CheckinDone()
				detail["checkin_done"] = checkinDone
				row := misakanoAccountRow{
					ID: a.Name, Nickname: a.Remark,
					Disabled: !a.Enabled, Cooling: a.Paused,
					Routing: loomy.RoutingEnabled(a.Name),
					Detail:  detail,
				}
				if checkinDone {
					row.CheckinDay = time.Now().Format("2006-01-02")
					row.CheckinOK = true
				}
				misakanoFillRow(&row, a.Name, bindings, usages)
				rows = append(rows, row)
			}
			return rows, loomy.RoutableCount()
		},
		exists: func(id string) bool {
			return loomy.Current().Pool.Get(id) != nil
		},
		setEnabled:  loomy.SetAccountEnabled,
		setNickname: loomy.SetAccountRemark,
		setProxy: func(id, main, backup string) error {
			return loomy.SetLoomyProxyBinding(id, main, backup)
		},
		deleteAcct: func(id string) bool {
			s := loomy.Current()
			// 先校验池成员再删：vendor Remove 无返回值，未命中也 200 会把任意
			// 输入当成功；同时把凭据文件名约束到池内既有名（防路径段注入逃出
			// auths 目录，2026-12-02 审计修复）。必须在 Pool.Remove 之前清绑定。
			if s.Pool.Get(id) == nil {
				return false
			}
			_ = loomy.SetLoomyProxyBinding(id, "", "")
			s.Pool.Remove(id)
			_ = os.Remove(filepath.Join(loomy.DataDir(), "auths", filepath.Base(id)+".json"))
			return true
		},
		configData: func() map[string]any {
			s := loomy.Current()
			return map[string]any{
				"config": s.Cfg, "routable": loomy.RoutableCount(),
				"accounts": s.Pool.Count(), "useProxies": loomy.UseProxies(),
			}
		},
		savePatch: func(raw []byte) ([]string, error) {
			return loomy.SaveConfigPatch(raw)
		},
	}
}

func misakanoCodeartsAdapter() *misakanoPlatform {
	return &misakanoPlatform{
		display: "CodeArts", idJSON: "uid", idMissing: "uid is required", idsMissing: "uid and enabled are required",
		quickKeys: []string{"useProxies"}, hasMaxOnly: false,
		sub:           func() bool { return codearts.Current() != nil },
		routable:      codearts.RoutableCount,
		setRouting:    codearts.SetRoutingEnabled,
		setRoutingAll: codearts.SetRoutingAll,
		setUseProxies: codearts.SetUseProxies,
		displayOrder:  codearts.DisplayOrder,
		setDisplayOdr: codearts.SetDisplayOrder,
		listRows: func() ([]misakanoAccountRow, int) {
			s := codearts.Current()
			bindings := codearts.ProxyBindingsSnapshot()
			usages := codearts.AccountUsage()
			rows := make([]misakanoAccountRow, 0, 16)
			for _, d := range s.Pool.List() {
				uid, _ := d["uid"].(string)
				nick := codearts.Nickname(uid)
				if nick == "" {
					nick, _ = d["nickname"].(string)
				}
				disabled, _ := d["disabled"].(bool)
				cooling, _ := d["cooling"].(bool)
				row := misakanoAccountRow{
					ID: uid, Nickname: nick, Disabled: disabled, Cooling: cooling,
					Routing: codearts.RoutingEnabled(uid), Detail: d,
				}
				if u, ok := d["until"].(string); ok {
					row.CoolingUntil = u
				}
				if ck, ok := d["checkin"].(map[string]any); ok && ck != nil {
					if okv, _ := ck["ok"].(bool); okv {
						row.CheckinOK = true
						row.CheckinDay = time.Now().Format("2006-01-02")
					}
				}
				misakanoFillRow(&row, uid, bindings, usages)
				rows = append(rows, row)
			}
			return rows, codearts.RoutableCount()
		},
		exists: func(id string) bool { return codearts.Current().Pool.Get(id) != nil },
		setEnabled: func(id string, enabled bool) bool {
			s := codearts.Current()
			if enabled {
				return s.Pool.Enable(id)
			}
			return s.Pool.DisableManual(id, "disabled from afree panel")
		},
		setNickname: codearts.SetNickname,
		setProxy: func(id, main, backup string) error {
			return codearts.SetProxyBinding(id, main, backup)
		},
		deleteAcct: func(id string) bool {
			s := codearts.Current()
			if s.Pool.Get(id) == nil {
				return false
			}
			_ = codearts.SetProxyBinding(id, "", "")
			if !s.Pool.Remove(id) {
				return false
			}
			// 凭据文件 codearts-<uid>.json（vendor FileName 口径），约束在 auths 内。
			_ = os.Remove(filepath.Join(codearts.DataDir(), "auths", "codearts-"+filepath.Base(id)+".json"))
			return true
		},
		configData: func() map[string]any {
			s := codearts.Current()
			return map[string]any{
				"config": codearts.ConfigData(), "routable": codearts.RoutableCount(),
				"accounts": len(s.Pool.List()), "useProxies": codearts.UseProxies(),
			}
		},
		savePatch: func(raw []byte) ([]string, error) { return codearts.SaveConfigPatch(raw) },
	}
}

// ---- 9 组泛型 handler（模式收敛，平台差异见 misakanoPlatform） ----

// misakanoParseIDEnabled 解析 {idField: "...", enabled: bool} 请求体。
// idField 由平台表给出（"uid"/"name"——loomy 真差异）。
func misakanoParseIDEnabled(r *http.Request, idJSON string) (id string, enabled bool, ok bool) {
	var body map[string]any
	if err := readJSONBody(r, &body); err != nil {
		return "", false, false
	}
	id, _ = body[idJSON].(string)
	ena, hasEna := body["enabled"].(bool)
	if !hasEna || id == "" {
		return "", false, false
	}
	return id, ena, true
}

// misakanoParseIDNick 解析 {idField: "...", nickname: "..."} 请求体。
func misakanoParseIDNick(r *http.Request, idJSON string) (id, nick string, ok bool) {
	var body map[string]any
	if err := readJSONBody(r, &body); err != nil {
		return "", "", false
	}
	id, _ = body[idJSON].(string)
	if id == "" {
		return "", "", false
	}
	nick, _ = body["nickname"].(string)
	return id, nick, true
}

func misakanoRequireSub(w http.ResponseWriter, p *misakanoPlatform) bool {
	if p.sub() {
		return true
	}
	writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: p.display + " subsystem unavailable"})
	return false
}

func misakanoAccountsHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !misakanoRequireSub(w, p) {
			return
		}
		rows, routable := p.listRows()
		// 显示顺序（2026-12-12 拖拽排序）：按 displayOrder 意志稳定排序——
		// 顺序内 id 按拖拽序优先，未列出的（新增账号/意志残缺）保持引擎原序
		// 附后。仅影响面板展示，不参与选号路由。
		if order := p.displayOrder(); len(order) > 0 {
			// 排序语义在 kit.RankIDs（与请求日志「账号 #N」共用同一实现，
			// 保证面板序号与日志序号不再漂移）：意志内 id 按拖拽序优先，
			// 未列出的（新增账号/意志残缺）保持引擎原序附后。
			ids := make([]string, len(rows))
			for i, row := range rows {
				ids[i] = row.ID
			}
			pos := make(map[string]int, len(rows))
			for i, id := range kit.RankIDs(order, ids) {
				pos[id] = i
			}
			sort.SliceStable(rows, func(i, j int) bool {
				return pos[rows[i].ID] < pos[rows[j].ID]
			})
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"accounts": rows, "routable": routable}})
	}
}

// misakanoReorderHandler 凭据列表拖拽排序落盘（POST accounts/reorder）。
// body: { order: [id,...] }（id 字段随平台：uid/name，与列表 data-drag-id 同值）。
// 校验：非空、去重、trim 后非空；未知 id 忽略（池已删/前端旧快照），不伪造。
func misakanoReorderHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !misakanoRequireSub(w, p) {
			return
		}
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		var body map[string]any
		if err := readJSONBody(r, &body); err != nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
			return
		}
		raw, _ := body["order"].([]any)
		if len(raw) == 0 {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "order is required"})
			return
		}
		seen := make(map[string]bool, len(raw))
		order := make([]string, 0, len(raw))
		for _, v := range raw {
			id, ok := v.(string)
			if !ok {
				writeAPI(w, http.StatusBadRequest, apiResponse{Error: "order entries must be strings"})
				return
			}
			id = strings.TrimSpace(id)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			order = append(order, id)
		}
		if len(order) == 0 {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "order is required"})
			return
		}
		// 只落当前池里仍存在的 id（与列表同源），已删除账号/前端旧快照的
		// id 不写进意志表——否则 displayOrder 会随删号无限增长。
		rows, _ := p.listRows()
		valid := make(map[string]bool, len(rows))
		for _, row := range rows {
			valid[row.ID] = true
		}
		kept := order[:0]
		for _, id := range order {
			if valid[id] {
				kept = append(kept, id)
			}
		}
		if len(kept) == 0 {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "no known account id in order"})
			return
		}
		p.setDisplayOdr(kept)
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ordered": len(kept)}})
	}
}

func misakanoRoutingHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		id, enabled, ok := misakanoParseIDEnabled(r, p.idJSON)
		if !ok {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: p.idsMissing})
			return
		}
		p.setRouting(id, enabled)
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
	}
}

func misakanoEnableHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		if !p.enableNickNoSub && !misakanoRequireSub(w, p) {
			return
		}
		id, enabled, ok := misakanoParseIDEnabled(r, p.idJSON)
		if !ok {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: p.idsMissing})
			return
		}
		if !p.setEnabled(id, enabled) {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
			return
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
	}
}

func misakanoNicknameHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		if !p.enableNickNoSub && !misakanoRequireSub(w, p) {
			return
		}
		id, nick, ok := misakanoParseIDNick(r, p.idJSON)
		if !ok {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: p.idMissing})
			return
		}
		nick = strings.TrimSpace(nick)
		if len([]rune(nick)) > 64 {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "nickname too long (max 64)"})
			return
		}
		if !p.setNickname(id, nick) {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
			return
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
	}
}

func misakanoProxyHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		if !misakanoRequireSub(w, p) {
			return
		}
		var bodyMap map[string]any
		if err := readJSONBody(r, &bodyMap); err != nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: p.idMissing})
			return
		}
		id, _ := bodyMap[p.idJSON].(string)
		if id == "" {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: p.idMissing})
			return
		}
		if !p.exists(id) {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
			return
		}
		main, _ := bodyMap["main"].(string)
		backup, _ := bodyMap["backup"].(string)
		if err := p.setProxy(id, main, backup); err != nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
			return
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
	}
}

func misakanoRoutingAllHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		var body struct {
			Enabled *bool `json:"enabled"`
		}
		if err := readJSONBody(r, &body); err != nil || body.Enabled == nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "enabled is required"})
			return
		}
		n := p.setRoutingAll(*body.Enabled)
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"updated": n}})
	}
}

func misakanoDeleteHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		if !misakanoRequireSub(w, p) {
			return
		}
		var bodyMap map[string]any
		if err := readJSONBody(r, &bodyMap); err != nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: p.idMissing})
			return
		}
		id, _ := bodyMap[p.idJSON].(string)
		if id == "" {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: p.idMissing})
			return
		}
		if !p.deleteAcct(id) {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
			return
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
	}
}

func misakanoConfigHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !misakanoRequireSub(w, p) {
			return
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: p.configData()})
	}
}

func misakanoConfigUpdateHandler(p *misakanoPlatform) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		if !misakanoRequireSub(w, p) {
			return
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "read body: " + err.Error()})
			return
		}
		var bodyMap map[string]any
		if err := json.Unmarshal(raw, &bodyMap); err != nil || len(bodyMap) == 0 {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON body"})
			return
		}
		var probe struct {
			UseProxies *bool `json:"useProxies"`
			MaxOnly    *bool `json:"maxOnly"`
		}
		_ = json.Unmarshal(raw, &probe)
		applyQuick := func() {
			if probe.UseProxies != nil {
				p.setUseProxies(probe.UseProxies)
			}
			if p.setMaxOnly != nil && probe.MaxOnly != nil {
				p.setMaxOnly(*probe.MaxOnly)
			}
		}
		hasQuick := probe.UseProxies != nil || (p.setMaxOnly != nil && probe.MaxOnly != nil)
		if rest := stripMisakanoQuickKeys(raw, p.quickKeys...); rest != nil {
			raw = rest
		} else {
			if !hasQuick {
				writeAPI(w, http.StatusBadRequest, apiResponse{Error: "empty config patch"})
				return
			}
			applyQuick()
			writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
			return
		}
		restart, err := p.savePatch(raw)
		if err != nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
			return
		}
		applyQuick()
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"restartRequired": restart}})
	}
}

// ---- 27 个命名 handler（audit 方向 A 兼容 + admin.go/测试引用点不变） ----

var (
	handleTraeworkAccounts        = misakanoAccountsHandler(misakanoFamily["traework"])
	handleTraeworkRouting         = misakanoRoutingHandler(misakanoFamily["traework"])
	handleTraeworkAccountEnable   = misakanoEnableHandler(misakanoFamily["traework"])
	handleTraeworkAccountNickname = misakanoNicknameHandler(misakanoFamily["traework"])
	handleTraeworkProxy           = misakanoProxyHandler(misakanoFamily["traework"])
	handleTraeworkRoutingAll      = misakanoRoutingAllHandler(misakanoFamily["traework"])
	handleTraeworkDelete          = misakanoDeleteHandler(misakanoFamily["traework"])
	handleTraeworkConfig          = misakanoConfigHandler(misakanoFamily["traework"])
	handleTraeworkConfigUpdate    = misakanoConfigUpdateHandler(misakanoFamily["traework"])
	handleXhxworkAccounts         = misakanoAccountsHandler(misakanoFamily["xhxwork"])
	handleXhxworkRouting          = misakanoRoutingHandler(misakanoFamily["xhxwork"])
	handleXhxworkAccountEnable    = misakanoEnableHandler(misakanoFamily["xhxwork"])
	handleXhxworkAccountNickname  = misakanoNicknameHandler(misakanoFamily["xhxwork"])
	handleXhxworkProxy            = misakanoProxyHandler(misakanoFamily["xhxwork"])
	handleXhxworkRoutingAll       = misakanoRoutingAllHandler(misakanoFamily["xhxwork"])
	handleXhxworkDelete           = misakanoDeleteHandler(misakanoFamily["xhxwork"])
	handleXhxworkConfig           = misakanoConfigHandler(misakanoFamily["xhxwork"])
	handleXhxworkConfigUpdate     = misakanoConfigUpdateHandler(misakanoFamily["xhxwork"])
	handleLoomyAccounts           = misakanoAccountsHandler(misakanoFamily["loomy"])
	handleLoomyRouting            = misakanoRoutingHandler(misakanoFamily["loomy"])
	handleLoomyAccountEnable      = misakanoEnableHandler(misakanoFamily["loomy"])
	handleLoomyAccountNickname    = misakanoNicknameHandler(misakanoFamily["loomy"])
	handleLoomyProxy              = misakanoProxyHandler(misakanoFamily["loomy"])
	handleLoomyRoutingAll         = misakanoRoutingAllHandler(misakanoFamily["loomy"])
	handleLoomyDelete             = misakanoDeleteHandler(misakanoFamily["loomy"])
	handleLoomyConfig             = misakanoConfigHandler(misakanoFamily["loomy"])
	handleLoomyConfigUpdate       = misakanoConfigUpdateHandler(misakanoFamily["loomy"])
	handleTraeworkReorder         = misakanoReorderHandler(misakanoFamily["traework"])
	handleXhxworkReorder          = misakanoReorderHandler(misakanoFamily["xhxwork"])
	handleLoomyReorder            = misakanoReorderHandler(misakanoFamily["loomy"])
	handleCodeartsAccounts        = misakanoAccountsHandler(misakanoFamily["codearts"])
	handleCodeartsRouting         = misakanoRoutingHandler(misakanoFamily["codearts"])
	handleCodeartsAccountEnable   = misakanoEnableHandler(misakanoFamily["codearts"])
	handleCodeartsAccountNickname = misakanoNicknameHandler(misakanoFamily["codearts"])
	handleCodeartsProxy           = misakanoProxyHandler(misakanoFamily["codearts"])
	handleCodeartsRoutingAll      = misakanoRoutingAllHandler(misakanoFamily["codearts"])
	handleCodeartsDelete          = misakanoDeleteHandler(misakanoFamily["codearts"])
	handleCodeartsConfig          = misakanoConfigHandler(misakanoFamily["codearts"])
	handleCodeartsConfigUpdate    = misakanoConfigUpdateHandler(misakanoFamily["codearts"])
	handleCodeartsReorder         = misakanoReorderHandler(misakanoFamily["codearts"])
)

// handleMisakanoModels 平台段模型目录：与 /v1/models 同口径（平台段 + 封禁/
// 黑名单过滤），但只计算该平台——面板一次请求不该聚合全部平台目录
// （2026-12-02：此前误用 /admin/api/models 的 Cline 专用目录，三平台段恒空）。
// 刷新按钮先预热 vendor 引擎缓存再调本端点。
func handleMisakanoModels(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		models := platformModelEntries(kind)
		if models == nil {
			models = []map[string]any{}
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"models": models}})
	}
}

// handleMisakanoModelsRefresh 强制刷新平台模型目录（POST）。此前前端“刷新模型”
// 实际发 GET 源面板 /panel/api/models，只读缓存（traework 10min / loomy 1h），
// 并不强制拉上游；统一走各域包 RefreshModels。
func handleMisakanoModelsRefresh(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
			return
		}
		var n int
		var err error
		switch kind {
		case "traework":
			n = traework.RefreshModels()
		case "xhxwork":
			n, err = xhxwork.RefreshModels()
		case "loomy":
			n, err = loomy.RefreshModels()
		case "codearts":
			n = codearts.RefreshModels()
		default:
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "unknown platform: " + kind})
			return
		}
		if err != nil {
			// 失败要如实报给前端：此前目录拉不到也回 200 + refreshed:0，
			// 用户只能看到「刷新了 0 个」，分不清是凭据失效还是上游不可达。
			writeAPI(w, http.StatusBadGateway, apiResponse{Error: err.Error()})
			return
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"refreshed": n}})
	}
}

// readJSONBody 限长 JSON 解码（1MB；管理 API 无更大合法体）。
func readJSONBody(r *http.Request, v any) error {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// stripMisakanoQuickKeys 从补丁体剔除平台快捷开关键（S11，2026-12-06）：
// 快捷键（maxOnly/useProxies）应用后，剩余字段仍应透传引擎保存——此前含
// 快捷键的 body 直接短路返回，其余字段静默丢弃（API 直调有坑；前端只发
// 单键所以日常未触发）。
func stripMisakanoQuickKeys(raw []byte, keys ...string) []byte {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || len(m) == 0 {
		return nil
	}
	for _, k := range keys {
		delete(m, k)
	}
	if len(m) == 0 {
		return nil
	}
	out, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	return out
}
