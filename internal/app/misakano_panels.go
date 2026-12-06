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
	"strings"
	"time"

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
	applyPlatformEgress()
	// 目录同步已并入 startPlatformCatalogRefreshers（catalog_refreshers.go）。
}

// MountMisakanoPanels 把三块源面板挂到指定 mux（proxy.go 装配点调用）。
func MountMisakanoPanels(mux *http.ServeMux) {
	mux.Handle("/admin/traework/", panel.AdminAuthMiddleware(traeworkAdminHandler()))
	mux.Handle("/admin/xhxwork/", panel.AdminAuthMiddleware(xhxworkAdminHandler()))
	mux.Handle("/admin/loomy/", panel.AdminAuthMiddleware(loomyAdminHandler()))
	// xhxwork 浏览器 OAuth 回调：官方授权页只认 127.0.0.1:<port>/auth/callback
	// 这个精确根路径；/admin/xhxwork/ 的前缀重写够不到 vendor 的根路由，必须
	// 单独暴露（2026-12-02）。state 随机一次性，vendor 设计为无会话鉴权。
	mux.HandleFunc("/auth/callback", func(w http.ResponseWriter, r *http.Request) {
		s := xhxwork.Current()
		if s == nil {
			http.NotFound(w, r)
			return
		}
		s.ServeAuthCallback(w, r)
	})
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

// ---- traework ----

func handleTraeworkAccounts(w http.ResponseWriter, r *http.Request) {
	s := traework.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "TraeWork subsystem unavailable"})
		return
	}
	bindings := traework.TraeworkProxyBindingsSnapshot()
	usages := traework.AccountUsage()
	rows := make([]misakanoAccountRow, 0, 16)
	for _, st := range s.Pool.List() {
		row := misakanoAccountRow{
			ID:         st.UID,
			Nickname:   st.Nickname,
			Disabled:   st.Disabled,
			Cooling:    st.Cooling || st.ErrCount >= 3 || st.Degraded > 0,
			Routing:    traework.RoutingEnabled(st.UID),
			Detail:     st,
			CheckinDay: st.CheckinDay,
			CheckinOK:  st.CheckinOK,
		}
		if st.Cooling && !st.Until.IsZero() {
			row.CoolingUntil = st.Until.Format(time.RFC3339)
		}
		if u, ok := usages[st.UID]; ok {
			row.TokensToday, row.TokensTotal = u.Today, u.Total
			if !u.LastUsed.IsZero() {
				row.LastUsed = u.LastUsed.Format(time.RFC3339)
			}
		}
		if b, bound := bindings[st.UID]; bound && (b.Main != "" || b.Backup != "") {
			row.ProxyMain = b.Main
			row.ProxyBackup = b.Backup
		}
		rows = append(rows, row)
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{
		"accounts": rows,
		"routable": traework.RoutableCount(),
	}})
}

func handleTraeworkRouting(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UID     string `json:"uid"`
		Enabled *bool  `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid and enabled are required"})
		return
	}
	traework.SetRoutingEnabled(body.UID, *body.Enabled)
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleTraeworkAccountEnable 账号总开关（与反代开关分离：关 = 账号不存在，
// 签到/保活等维护任务与选号一起停；开 = 恢复）。vendor 池状态机自带落盘。
func handleTraeworkAccountEnable(w http.ResponseWriter, r *http.Request) {
	s := traework.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "TraeWork subsystem unavailable"})
		return
	}
	var body struct {
		UID     string `json:"uid"`
		Enabled *bool  `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid and enabled are required"})
		return
	}
	if *body.Enabled {
		if !s.Pool.Enable(body.UID) {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
			return
		}
	} else {
		if _, ok := s.Pool.Status(body.UID); !ok {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
			return
		}
		s.Pool.Disable(body.UID, "disabled from afree panel")
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleTraeworkAccountNickname 账号备注（存 auth 文件 account.nickname）：
// 面板展示名，不参与选号/计费/鉴权。空串 = 清除，显示回落 uid。
func handleTraeworkAccountNickname(w http.ResponseWriter, r *http.Request) {
	s := traework.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "TraeWork subsystem unavailable"})
		return
	}
	var body struct {
		UID      string `json:"uid"`
		Nickname string `json:"nickname"`
	}
	if err := readJSONBody(r, &body); err != nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid is required"})
		return
	}
	nick := strings.TrimSpace(body.Nickname)
	if len([]rune(nick)) > 64 {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "nickname too long (max 64)"})
		return
	}
	a := s.Pool.AuthByUID(body.UID)
	if a == nil {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	a.Lock()
	a.Nickname = nick
	a.Unlock()
	if err := a.SaveAtomic(); err != nil {
		writeAPI(w, http.StatusInternalServerError, apiResponse{Error: "save credential: " + err.Error()})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleTraeworkProxy 保存/清除单账号出口绑定(2026-12-02 L2,wb 同款):
// main/backup 空串对 = 清除绑定;direct = 显式直连哨兵;其余 = 池内备注名。
func handleTraeworkProxy(w http.ResponseWriter, r *http.Request) {
	s := traework.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "TraeWork subsystem unavailable"})
		return
	}
	var body struct {
		UID    string `json:"uid"`
		Main   string `json:"main"`
		Backup string `json:"backup"`
	}
	if err := readJSONBody(r, &body); err != nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid is required"})
		return
	}
	if _, ok := s.Pool.Status(body.UID); !ok {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	if err := traework.SetTraeworkProxyBinding(body.UID, body.Main, body.Backup); err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

func handleTraeworkRoutingAll(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "enabled is required"})
		return
	}
	n := traework.SetRoutingAll(*body.Enabled)
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"updated": n}})
}

func handleTraeworkDelete(w http.ResponseWriter, r *http.Request) {
	s := traework.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "TraeWork subsystem unavailable"})
		return
	}
	var body struct {
		UID string `json:"uid"`
	}
	if err := readJSONBody(r, &body); err != nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid is required"})
		return
	}
	if _, ok := s.Pool.Remove(body.UID); !ok {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	_ = traework.SetTraeworkProxyBinding(body.UID, "", "") // 删除账号同步清出口绑定(2026-12-02 L2)
	// 凭据文件落盘（auths/ 里删文件；引擎 Save 由 flusher 兜底，这里显式触发）。
	_ = os.Remove(traework.DataDir() + string(os.PathSeparator) + "auths" + string(os.PathSeparator) + body.UID + ".json")
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

func handleTraeworkConfig(w http.ResponseWriter, r *http.Request) {
	s := traework.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "TraeWork subsystem unavailable"})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{
		"config":     s.Cfg,
		"routable":   traework.RoutableCount(),
		"accounts":   len(s.Pool.List()),
		"useProxies": traework.UseProxies(),
		"maxOnly":    traework.MaxOnlyEnabled(),
	}})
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

func handleTraeworkConfigUpdate(w http.ResponseWriter, r *http.Request) {
	s := traework.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "TraeWork subsystem unavailable"})
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "read body: " + err.Error()})
		return
	}
	// 两种形态：{"useProxies": bool} / {"maxOnly": bool}（平台开关快捷保存）
	// 或整份引擎 config 补丁。
	var probe struct {
		UseProxies *bool `json:"useProxies"`
		MaxOnly    *bool `json:"maxOnly"`
	}
	_ = json.Unmarshal(raw, &probe)
	responded := false
	if probe.MaxOnly != nil {
		// 模型目录「筛选Max模型」（2026-12-03）：落平台意志文件 trae-config.json，
		// 目录与请求闸由 gateway 侧同源过滤，无需重启。
		traework.SetMaxOnly(*probe.MaxOnly)
		responded = true
	}
	if probe.UseProxies != nil {
		traework.SetUseProxies(probe.UseProxies)
		responded = true
	}
	// S11：快捷键应用后剩余字段继续透传引擎（不再短路丢弃）。
	if rest := stripMisakanoQuickKeys(raw, "maxOnly", "useProxies"); rest != nil {
		raw = rest
	} else {
		if responded {
			writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
		}
		return
	}
	restart, err := traework.SaveConfigPatch(raw)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"restartRequired": restart}})
}

// ---- xhxwork（与 traework 同构）----

func handleXhxworkAccounts(w http.ResponseWriter, r *http.Request) {
	s := xhxwork.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "xhxwork subsystem unavailable"})
		return
	}
	bindings := xhxwork.XhxworkProxyBindingsSnapshot()
	usages := xhxwork.AccountUsage()
	rows := make([]misakanoAccountRow, 0, 16)
	for _, st := range s.Pool.List() {
		row := misakanoAccountRow{
			ID:         st.UID,
			Nickname:   st.Nickname,
			Disabled:   st.Disabled,
			Cooling:    st.Cooling || st.ErrCount >= 3 || st.Degraded > 0,
			Routing:    xhxwork.RoutingEnabled(st.UID),
			Detail:     st,
			CheckinDay: st.CheckinDay,
			CheckinOK:  st.CheckinOK,
		}
		if st.Cooling && !st.Until.IsZero() {
			row.CoolingUntil = st.Until.Format(time.RFC3339)
		}
		if u, ok := usages[st.UID]; ok {
			row.TokensToday, row.TokensTotal = u.Today, u.Total
			if !u.LastUsed.IsZero() {
				row.LastUsed = u.LastUsed.Format(time.RFC3339)
			}
		}
		if b, bound := bindings[st.UID]; bound && (b.Main != "" || b.Backup != "") {
			row.ProxyMain = b.Main
			row.ProxyBackup = b.Backup
		}
		rows = append(rows, row)
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{
		"accounts": rows,
		"routable": xhxwork.RoutableCount(),
	}})
}

func handleXhxworkRouting(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UID     string `json:"uid"`
		Enabled *bool  `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid and enabled are required"})
		return
	}
	xhxwork.SetRoutingEnabled(body.UID, *body.Enabled)
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleXhxworkAccountEnable 账号总开关（与 traework 同构）。
func handleXhxworkAccountEnable(w http.ResponseWriter, r *http.Request) {
	s := xhxwork.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "xhxwork subsystem unavailable"})
		return
	}
	var body struct {
		UID     string `json:"uid"`
		Enabled *bool  `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid and enabled are required"})
		return
	}
	if *body.Enabled {
		if !s.Pool.Enable(body.UID) {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
			return
		}
	} else {
		if _, ok := s.Pool.Status(body.UID); !ok {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
			return
		}
		s.Pool.Disable(body.UID, "disabled from afree panel")
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleXhxworkAccountNickname 账号备注（与 traework 同构）。
func handleXhxworkAccountNickname(w http.ResponseWriter, r *http.Request) {
	s := xhxwork.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "xhxwork subsystem unavailable"})
		return
	}
	var body struct {
		UID      string `json:"uid"`
		Nickname string `json:"nickname"`
	}
	if err := readJSONBody(r, &body); err != nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid is required"})
		return
	}
	nick := strings.TrimSpace(body.Nickname)
	if len([]rune(nick)) > 64 {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "nickname too long (max 64)"})
		return
	}
	a := s.Pool.AuthByUID(body.UID)
	if a == nil {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	a.Lock()
	a.Nickname = nick
	a.Unlock()
	if err := a.SaveAtomic(); err != nil {
		writeAPI(w, http.StatusInternalServerError, apiResponse{Error: "save credential: " + err.Error()})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleXhxworkProxy 保存/清除单账号出口绑定(2026-12-02 L2b,traework 同构)。
func handleXhxworkProxy(w http.ResponseWriter, r *http.Request) {
	s := xhxwork.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "xhxwork subsystem unavailable"})
		return
	}
	var body struct {
		UID    string `json:"uid"`
		Main   string `json:"main"`
		Backup string `json:"backup"`
	}
	if err := readJSONBody(r, &body); err != nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid is required"})
		return
	}
	if _, ok := s.Pool.Status(body.UID); !ok {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	if err := xhxwork.SetXhxworkProxyBinding(body.UID, body.Main, body.Backup); err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

func handleXhxworkRoutingAll(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "enabled is required"})
		return
	}
	n := xhxwork.SetRoutingAll(*body.Enabled)
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"updated": n}})
}

func handleXhxworkDelete(w http.ResponseWriter, r *http.Request) {
	s := xhxwork.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "xhxwork subsystem unavailable"})
		return
	}
	var body struct {
		UID string `json:"uid"`
	}
	if err := readJSONBody(r, &body); err != nil || body.UID == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "uid is required"})
		return
	}
	if _, ok := s.Pool.Remove(body.UID); !ok {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	_ = xhxwork.SetXhxworkProxyBinding(body.UID, "", "") // 删除账号同步清出口绑定(2026-12-02 L2b)
	_ = os.Remove(xhxwork.DataDir() + string(os.PathSeparator) + "auths" + string(os.PathSeparator) + body.UID + ".json")
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

func handleXhxworkConfig(w http.ResponseWriter, r *http.Request) {
	s := xhxwork.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "xhxwork subsystem unavailable"})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{
		"config":     s.Cfg,
		"routable":   xhxwork.RoutableCount(),
		"accounts":   len(s.Pool.List()),
		"useProxies": xhxwork.UseProxies(),
	}})
}

func handleXhxworkConfigUpdate(w http.ResponseWriter, r *http.Request) {
	s := xhxwork.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "xhxwork subsystem unavailable"})
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "read body: " + err.Error()})
		return
	}
	var probe struct {
		UseProxies *bool `json:"useProxies"`
	}
	_ = json.Unmarshal(raw, &probe)
	if probe.UseProxies != nil {
		xhxwork.SetUseProxies(probe.UseProxies)
	}
	if rest := stripMisakanoQuickKeys(raw, "useProxies"); rest != nil {
		raw = rest
	} else {
		if probe.UseProxies != nil {
			writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
		}
		return
	}
	restart, err := xhxwork.SaveConfigPatch(raw)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"restartRequired": restart}})
}

// ---- loomy ----

func handleLoomyAccounts(w http.ResponseWriter, r *http.Request) {
	s := loomy.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "loomy subsystem unavailable"})
		return
	}
	bindings := loomy.LoomyProxyBindingsSnapshot()
	usages := loomy.AccountUsage()
	rows := make([]misakanoAccountRow, 0, 16)
	for _, a := range s.Pool.All() {
		// 积分口径与 vendor 面板一致：available = 当前可用总额（缺失回落 balance）；
		// realm 恒 cn（引擎只有国内站）。此前 loomy 行不带 detail/绑定，保存后
		// 重拉账号表读回空值，界面表现为"改代理/昵称丢失"（2026-12-02）。
		detail := map[string]any{"realm": "cn", "credit_unit": "points"}
		if a.Available != nil {
			detail["credits"] = *a.Available
		} else if a.Balance != nil {
			detail["credits"] = *a.Balance
		}
		checkinDone := a.CheckinDone()
		detail["checkin_done"] = checkinDone
		row := misakanoAccountRow{
			ID:       a.Name,
			Nickname: a.Remark,
			Disabled: !a.Enabled,
			Cooling:  a.Paused,
			Routing:  loomy.RoutingEnabled(a.Name),
			Detail:   detail,
		}
		if checkinDone {
			row.CheckinDay = time.Now().Format("2006-01-02")
			row.CheckinOK = true
		}
		if u, ok := usages[a.Name]; ok {
			row.TokensToday, row.TokensTotal = u.Today, u.Total
			if !u.LastUsed.IsZero() {
				row.LastUsed = u.LastUsed.Format(time.RFC3339)
			}
		}
		if b, bound := bindings[a.Name]; bound && (b.Main != "" || b.Backup != "") {
			row.ProxyMain = b.Main
			row.ProxyBackup = b.Backup
		}
		rows = append(rows, row)
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{
		"accounts": rows,
		"routable": loomy.RoutableCount(),
	}})
}

func handleLoomyRouting(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Enabled *bool  `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil || body.Name == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "name and enabled are required"})
		return
	}
	loomy.SetRoutingEnabled(body.Name, *body.Enabled)
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleLoomyAccountEnable 账号总开关（vendor Account.Enabled；落 auths 文件）。
func handleLoomyAccountEnable(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Enabled *bool  `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil || body.Name == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "name and enabled are required"})
		return
	}
	if !loomy.SetAccountEnabled(body.Name, *body.Enabled) {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleLoomyAccountNickname 账号备注（vendor Account.Remark，落 auths 文件）。
func handleLoomyAccountNickname(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Nickname string `json:"nickname"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Name == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "name is required"})
		return
	}
	nick := strings.TrimSpace(body.Nickname)
	if len([]rune(nick)) > 64 {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "nickname too long (max 64)"})
		return
	}
	if !loomy.SetAccountRemark(body.Name, nick) {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

// handleLoomyProxy 保存/清除单账号出口绑定(2026-12-02 L2c,name 键)。
func handleLoomyProxy(w http.ResponseWriter, r *http.Request) {
	s := loomy.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "loomy subsystem unavailable"})
		return
	}
	var body struct {
		Name   string `json:"name"`
		Main   string `json:"main"`
		Backup string `json:"backup"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Name == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "name is required"})
		return
	}
	if s.Pool.Get(body.Name) == nil {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	if err := loomy.SetLoomyProxyBinding(body.Name, body.Main, body.Backup); err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

func handleLoomyRoutingAll(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Enabled == nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "enabled is required"})
		return
	}
	n := loomy.SetRoutingAll(*body.Enabled)
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"updated": n}})
}

func handleLoomyDelete(w http.ResponseWriter, r *http.Request) {
	s := loomy.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "loomy subsystem unavailable"})
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSONBody(r, &body); err != nil || body.Name == "" {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "name is required"})
		return
	}
	// 先校验池成员再删：vendor Remove 无返回值，未命中也 200 会把任意输入当
	// 成功；同时把凭据文件名约束到池内既有名（防路径段注入逃出 auths 目录，
	// 2026-12-02 审计修复）。traework/xhxwork 版经 Pool.Remove 的 ok 判定同效。
	if s.Pool.Get(body.Name) == nil {
		writeAPI(w, http.StatusNotFound, apiResponse{Error: "account not found"})
		return
	}
	// 删除账号同步清出口绑定（traework/xhxwork 已有；loomy 此前漏了，
	// 绑定表按账号名残留）。必须在 Pool.Remove 之前清——清空绑定要过
	// ValidateBinding 与 SaveLmProxyBindingsLocked，与池成员无关但语义上
	// 先清更安全。
	_ = loomy.SetLoomyProxyBinding(body.Name, "", "")
	s.Pool.Remove(body.Name)
	_ = os.Remove(filepath.Join(loomy.DataDir(), "auths", body.Name+".json"))
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
}

func handleLoomyConfig(w http.ResponseWriter, r *http.Request) {
	s := loomy.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "loomy subsystem unavailable"})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{
		"config":     s.Cfg,
		"routable":   loomy.RoutableCount(),
		"accounts":   s.Pool.Count(),
		"useProxies": loomy.UseProxies(),
	}})
}

func handleLoomyConfigUpdate(w http.ResponseWriter, r *http.Request) {
	s := loomy.Current()
	if s == nil {
		writeAPI(w, http.StatusServiceUnavailable, apiResponse{Error: "loomy subsystem unavailable"})
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "read body: " + err.Error()})
		return
	}
	var probe struct {
		UseProxies *bool `json:"useProxies"`
	}
	_ = json.Unmarshal(raw, &probe)
	if probe.UseProxies != nil {
		loomy.SetUseProxies(probe.UseProxies)
	}
	if rest := stripMisakanoQuickKeys(raw, "useProxies"); rest != nil {
		raw = rest
	} else {
		if probe.UseProxies != nil {
			writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"ok": true}})
		}
		return
	}
	restart, err := loomy.SaveConfigPatch(raw)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	// traework/xhxwork 同构：透传 vendor RestartFields 语义的重启提示。
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"restartRequired": restart}})
}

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
