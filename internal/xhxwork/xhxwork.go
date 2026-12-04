// Package xhxwork xhxwork 平台域层（2026-11-30 立项：misakano7545/
// xiaohuanxiong2api-panel，workbuddy2api 严格派生——只把上游适配层换成商汤
// 小浣熊；wb 同族面板形态）。
//
// 装配：vendored server+panel 进程内启动（不占额外端口），config 落
// DATA_DIR/xhxwork/config.json，运行态同目录（auths/ 凭据、data/state.json
// 池状态、usage 台账）。afree 特色接线经门面钩子注入：出口接管（upstream
// 客户端整体替换）、反代开关选号过滤、新增身份默认禁用、APIKey 恒空。
// 网关分发：对外 stxhx: 前缀翻译为引擎 cn: 前缀（引擎 realm 协议保留，
// 小浣熊只有国内站点，Realm 恒 "cn"）进进程内管道。
package xhxwork

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/kit"

	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

// Version vendored 引擎版本（面板 Version 字段展示用）。
const Version = "xhx2api-panel"

// DataDir 子系统目录：DATA_DIR/xhxwork/。
func DataDir() string { return kit.ResolveDataPath("xhxwork") }

// ConfigPath 配置落 data/xhxwork/config.json。
func ConfigPath() string { return filepath.Join(DataDir(), "config.json") }

// Subsystem 进程内子系统（装配根唯一实例）。
type Subsystem struct {
	Mu     sync.Mutex
	Cfg    *xhbridge.XHXConfig
	Pool   *xhbridge.Pool
	Up     *xhbridge.UpClient
	Srv    *xhbridge.Handler
	Pnl    *xhbridge.Panel
	Usage  *xhbridge.UsageRec
	Cancel context.CancelFunc
}

var (
	subMu sync.Mutex
	sub   *Subsystem
)

// Current 返回当前子系统（未装配返回 nil）。
func Current() *Subsystem {
	subMu.Lock()
	defer subMu.Unlock()
	return sub
}

// ============ 前缀协议（对外 stxhx: ↔ 引擎 cn:）============

const (
	// Prefix 对外网关前缀（2026-11-30 用户定）。
	Prefix = "stxhx"
	// engineRealm 引擎侧 realm 前缀（小浣熊单站点恒 "cn"）。
	engineRealm = "cn"
)

// ToEngineModel 对外 ID（stxhx:x）→ 引擎 ID（cn:x）。
func ToEngineModel(id string) (string, bool) {
	rest, ok := strings.CutPrefix(id, Prefix+":")
	if !ok {
		return id, false
	}
	return engineRealm + ":" + rest, true
}

// FromEngineModel 引擎 ID（cn:x）→ 对外 ID（stxhx:x）。
func FromEngineModel(id string) (string, bool) {
	rest, ok := strings.CutPrefix(id, engineRealm+":")
	if !ok {
		return id, false
	}
	return Prefix + ":" + rest, true
}

// IsPlatformModel 报告 id 是否本平台对外 ID。
func IsPlatformModel(id string) bool { return strings.HasPrefix(id, Prefix+":") }

// ============ 路由参与表（xhx-config.json 的 routing 段）============

type xhxConfigData struct {
	UseProxies *bool           `json:"useProxies,omitempty"`
	Routing    map[string]bool `json:"routing,omitempty"`
	// Bindings per-账号出口绑定(2026-12-02 L2,wb wkbd-config.json bindings 同款)。
	// 键 = uid;读写经 egress_binding.go 的绑定层(XhProxyMu)。
	Bindings map[string]XhxworkProxyBinding `json:"bindings,omitempty"`
}

var (
	xhCfgMu     sync.Mutex
	xhCfgLoaded bool
	xhCfg       xhxConfigData
)

// xhConfigPath 平台意志文件落**顶层** xhxwork-config.json（2026-12-02 L1 布局统一，
// 与 wb 顶层 wkbd-config.json 同款）。旧子目录落点由 MigrateDataFile 一次性搬迁。
func xhConfigPath() string { return kit.ResolveDataPath("xhx-config.json") }

// XConfigPath 平台意志文件路径（afree 备份/数据清理共用，单一事实源）。
func XConfigPath() string { return xhConfigPath() }

// ResetRoutingForDataDelete 清空 routing/bindings（清空数据端点专用）：保留
// useProxies 等平台行为设置，并同步落盘（避免下一次 SetRouting* 把内存零值
// 写成 useProxies=nil）。
func ResetRoutingForDataDelete() {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	xhCfg.Routing = map[string]bool{}
	xhCfg.Bindings = nil
	saveXhConfigLocked()
}

func loadXhConfigLocked() {
	if xhCfgLoaded {
		return
	}
	// 旧子目录落点 → 顶层（2026-12-02 L1，一次性搬迁）。
	kit.MigrateDataFile(filepath.Join(DataDir(), "xhx-config.json"), xhConfigPath())
	xhCfgLoaded = true
	raw, err := os.ReadFile(xhConfigPath())
	if err != nil {
		return
	}
	_ = json.Unmarshal(raw, &xhCfg)
}

func saveXhConfigLocked() {
	raw, _ := json.MarshalIndent(&xhCfg, "", "  ")
	_ = os.MkdirAll(DataDir(), 0o700)
	_ = os.WriteFile(xhConfigPath(), raw, 0o600)
}

// RoutingEnabled 报告 uid 是否参与路由（查表缺失 = 启用兼容）。
func RoutingEnabled(uid string) bool {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	if v, ok := xhCfg.Routing[uid]; ok {
		return v
	}
	return true
}

// ReloadXConfig 丢弃内存缓存，下次读取从落盘的意志文件重建。
// 备份导入直接写 xconfig 后必须调用：xhCfgLoaded 是一次性 latch，
// 不重置会让内存保留导入前的 routing（表现为 routable=0、目录被隐藏）。
func ReloadXConfig() {
	xhCfgMu.Lock()
	xhCfgLoaded = false
	xhCfg = xhxConfigData{}
	xhCfgMu.Unlock()
}

// SetRoutingEnabled 改写单个 uid 的反代开关并落盘。
func SetRoutingEnabled(uid string, enabled bool) {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	if xhCfg.Routing == nil {
		xhCfg.Routing = map[string]bool{}
	}
	xhCfg.Routing[uid] = enabled
	saveXhConfigLocked()
}

// SetRoutingAll 批量设置并落盘，返回受影响 uid 数。
// 锁序铁律：先取池快照、再锁配置锁——vendor 选号路径持池锁回调 RoutingAllowed
// （抢 xhCfgMu），反向持配置锁再走池遍历（抢池锁）构成 ABBA 环，chat 在途 +
// 管理端点并发即死锁（2026-12-02 审计修复）。
func SetRoutingAll(enabled bool) int {
	s := Current()
	if s == nil {
		return 0
	}
	uids := make([]string, 0)
	for _, st := range s.Pool.List() {
		uids = append(uids, st.UID)
	}
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	n := 0
	for _, uid := range uids {
		if xhCfg.Routing[uid] != enabled {
			n++
		}
		xhCfg.Routing[uid] = enabled
	}
	saveXhConfigLocked()
	return n
}

// UseProxies 走池开关（nil = 缺省走池）。
func UseProxies() *bool {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	if xhCfg.UseProxies == nil {
		v := true
		return &v
	}
	copied := *xhCfg.UseProxies
	return &copied
}

// SetUseProxies 改走池开关并落盘。
func SetUseProxies(v *bool) {
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	xhCfg.UseProxies = v
	saveXhConfigLocked()
}

// accountAdded 新增身份钩子：显式落 false（新增身份默认禁用铁律）。
func accountAdded(uid string) {
	// 仅当 routing 表无既有记录时落 false（新增身份默认禁用铁律）；重启重放
	// （池从 auths 目录重新 Add）时保留用户既有设置（2026-12-01 修）。
	xhCfgMu.Lock()
	defer xhCfgMu.Unlock()
	loadXhConfigLocked()
	if xhCfg.Routing == nil {
		xhCfg.Routing = map[string]bool{}
	}
	if _, exists := xhCfg.Routing[uid]; !exists {
		xhCfg.Routing[uid] = false
		saveXhConfigLocked()
	}
	log.Printf("[xhxwork] account added (routing disabled by default): %s", uid)
}

// RoutableCount 参与路由的账号数（registry Routable / 请求闸共用）。
func RoutableCount() int {
	s := Current()
	if s == nil || s.Pool == nil {
		return 0
	}
	n := 0
	for _, st := range s.Pool.List() {
		if st.Disabled {
			continue
		}
		if RoutingEnabled(st.UID) {
			n++
		}
	}
	return n
}

// ReloadAccounts 重新扫描 auths 并对齐活池（配置导入后立即生效，无需重启）。
// Stop 停掉调度与 usage 落盘（配置导入需要先停旧池再写盘，避免旧池把
// 导入的 state/usage 覆盖回去）。
func Stop() {
	subMu.Lock()
	old := sub
	sub = nil
	subMu.Unlock()
	if old == nil {
		return
	}
	if old.Cancel != nil {
		old.Cancel()
	}
	if old.Usage != nil {
		old.Usage.Stop()
	}
}

// refreshSkew 目录刷新前的令牌预刷新窗口（与 vendor chat 路径同口径：
// access token 在窗口内即将到期就先换一张再拉目录）。
const refreshSkew = 10 * time.Minute

// RefreshModels 强制重拉上游模型目录（后台定时刷新/面板刷新共用），返回条目数与错误。
// 面板查询只读 Catalog()，catalog 冷时回落静态兜底表——必须显式 RefreshModels。
func RefreshModels() (int, error) {
	s := Current()
	if s == nil || s.Pool == nil || s.Up == nil {
		return 0, nil
	}
	a := s.Pool.PeekExcluding(nil)
	if a == nil {
		return 0, nil
	}
	// 拉目录前先换票：catalog 端点只认 access_token，与 chat 路径同口径预刷新。
	// 此前目录刷新从不换票，access_token 一旦过期/被上游提前吊销，目录就每轮
	// 401 空转，而 chat 能靠 attempt 里的预刷新自愈——同一份凭证两条路径行为
	// 不一致（2026-12-04 生产排查：catalog 恒 401、chat 侧无流量无从比对）。
	refreshed, err := s.Up.RefreshTokenIfNeeded(a, refreshSkew)
	if err != nil {
		return 0, fmt.Errorf("token refresh: %w", err)
	}
	if refreshed {
		// refresh_token 每次换票都轮换：新值只有落盘成功才算真到手，否则重启
		// 后拿旧票去换会被上游判失效（与 vendor chat 路径的注释同源）。
		if serr := a.SaveAtomic(); serr != nil {
			log.Printf("[xhxwork] token 落盘失败 uid=%s（重启后需重新登录该账号）: %v", a.UID, serr)
		}
	}
	if _, err := s.Up.RefreshModels(a, true); err != nil {
		return 0, err
	}
	return len(s.Up.Catalog()), nil
}

// ============ 出口接管 ============

// ============ 装配 ============

// Start 装配子系统。失败返回 error（装配根打日志，平台闸按 nil 子系统 503）。
func Start() (*Subsystem, error) {
	subMu.Lock()
	defer subMu.Unlock()
	if sub != nil {
		return sub, nil
	}
	dir := DataDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("xhxwork: mkdir data dir: %w", err)
	}
	authDir := filepath.Join(dir, "auths")
	if err := os.MkdirAll(authDir, 0o700); err != nil {
		return nil, fmt.Errorf("xhxwork: mkdir auth dir: %w", err)
	}
	stateFile := filepath.Join(dir, "data", "state.json")
	if err := os.MkdirAll(filepath.Dir(stateFile), 0o700); err != nil {
		return nil, fmt.Errorf("xhxwork: mkdir state dir: %w", err)
	}
	cfgPath := ConfigPath()

	cfg := xhbridge.ConfigDefault()
	if _, err := os.Stat(cfgPath); err == nil {
		loaded, err := xhbridge.ConfigLoad(cfgPath)
		if err != nil {
			return nil, fmt.Errorf("xhxwork: load config: %w", err)
		}
		cfg = loaded
	} else {
		_ = xhbridge.ConfigSaveFile(cfgPath, cfg)
	}
	// afree 鉴权分层：引擎 APIKey 恒空（真门禁在 afree 网关）。
	cfg.APIKey = ""
	cfg.AuthDir = authDir
	cfg.StateFile = stateFile
	cfg.Listen = ""

	// 钩子注入（须在 SyncToDir 之前：新增身份默认禁用）。
	xhbridge.SetAccountAddedHook(accountAdded)
	xhbridge.SetPoolRoutingAllowed(RoutingEnabled)

	p := xhbridge.PoolNew(stateFile)
	applyLimits(p, cfg)

	auths, err := xhbridge.AuthLoadDir(cfg.AuthDir)
	if err != nil {
		log.Printf("xhxwork: load auth dir: %v", err)
	}
	p.SyncToDir(auths)

	up := xhbridge.UpstreamNew()
	up.SetTimeouts(
		time.Duration(cfg.Upstream.TimeoutSeconds)*time.Second,
		time.Duration(cfg.Upstream.HeaderTimeoutSeconds)*time.Second,
		time.Duration(cfg.Upstream.IdleTimeoutSeconds)*time.Second,
	)
	up.SetIdentity(cfg.Upstream.UserAgent, cfg.Upstream.ClientVersion)

	sess := xhbridge.SessionNew(xhbridge.SessionCfg{
		Enabled:    cfg.SessionSticky.Enabled,
		TTL:        cfg.SessionTTL,
		GCInterval: cfg.SessionGCInterval,
	})

	usageRec := xhbridge.UsageNew(filepath.Join(dir, "usage.jsonl"))
	usageRec.Start()

	srv := xhbridge.ServerNewHandler(xhbridge.ServerCfg{
		Pool:         p,
		Upstream:     up,
		APIKey:       "",
		DefaultModel: cfg.DefaultModel,
		PromptMode:   cfg.Prompt.Mode,
		PromptText:   cfg.PromptText,
		Session:      sess,
		Usage:        usageRec,
	})

	sch := xhbridge.SchedNew(xhbridge.SchedCfg{
		Pool:                   p,
		Upstream:               up,
		CheckinHours:           cfg.Schedule.CheckinHours,
		KeepaliveHours:         cfg.Schedule.KeepaliveHours,
		CheckinEnabled:         cfg.Schedule.CheckinEnabled,
		KeepaliveEnabled:       cfg.Schedule.KeepaliveEnabled,
		BalanceRefreshInterval: cfg.BalanceRefreshInt,
	})

	logs := xhbridge.PanelNewRing(400)
	pn := xhbridge.PanelNew(xhbridge.PanelConfig{
		Pool:      p,
		Upstream:  up,
		Scheduler: sch,
		AuthDir:   authDir,
		APIKey:    "",
		BindAll:   false,
		Version:   Version,
		// 浏览器 OAuth 环回回调基址（2026-12-02）：afree 进程内托管面板，引擎
		// 自身不监听（Listen=""），但官方授权页只认 http://127.0.0.1:<port>/
		// auth/callback 这一精确形状。取 afree 实际监听端口，回调路由由
		// MountMisakanoPanels 在根路径单独转发给本面板（见 ServeAuthCallback）。
		CallbackBase: fmt.Sprintf("http://127.0.0.1:%d", kit.ProxyPort()),
		Logs:         logs,
		Models:       srv.Models,
		Usage:        usageRec,
		ConfigPath:   cfgPath,
		LoadConfig: func() (any, error) {
			subMu.Lock()
			defer subMu.Unlock()
			return sub.Cfg.Clone(), nil
		},
		SaveConfig: func(raw []byte) ([]string, error) {
			return saveConfig(raw)
		},
	})
	srv.MountPanel(pn)

	ctx, cancel := context.WithCancel(context.Background())
	go sch.Run(ctx)

	s := &Subsystem{Cfg: cfg, Pool: p, Up: up, Srv: srv, Pnl: pn, Usage: usageRec, Cancel: cancel}
	sub = s
	return s, nil
}

// applyLimits 配置 → 池参数（上游 main.limitsOf 同款转换）。
func applyLimits(p *xhbridge.Pool, c *xhbridge.XHXConfig) {
	p.ApplyLimits(xhbridge.XHXLimit{
		MaxInFlight:        c.Pool.MaxInFlight,
		BreakerThreshold:   c.Pool.BreakerThreshold,
		BreakerCooldown:    c.BreakerCooldownDur,
		BreakerCooldownMax: c.BreakerCooldownMaxD,
		DegradeThreshold:   c.Pool.DegradeThreshold,
		DegradeCooldown:    c.DegradeCooldownDur,
		DegradeCooldownMax: c.DegradeCooldownMaxD,
		IdleWeightPerHour:  c.Pool.IdleWeightPerHour,
		IdleWeightMax:      c.Pool.IdleWeightMax,
		ExpiringSoon:       c.ExpiringSoonDur,
		PlanCooldown:       c.PlanCreditDur,
		SoftCooldown:       c.SoftRateDur,
		SoftCooldownMax:    c.SoftRateMaxDur,
		ModelRateFilter:    c.Pool.ModelRateFilter,
	})
}

// SaveConfigPatch 管理API（/admin/api/xhxwork/config/update）保存引擎配置
// 补丁：ParseBody → 落盘 → 热生效，返回 restartRequired 字段列表。
func SaveConfigPatch(raw []byte) ([]string, error) { return saveConfig(raw) }

// saveConfig 面板保存配置：ParseBody → 落盘 → 热生效。
func saveConfig(raw []byte) ([]string, error) {
	subMu.Lock()
	defer subMu.Unlock()
	if sub == nil {
		return nil, fmt.Errorf("xhxwork: subsystem not started")
	}
	bound := sub.Cfg.Clone()
	next, err := xhbridge.ConfigParseBody(bound, raw)
	if err != nil {
		return nil, err
	}
	next.APIKey = ""
	if err := xhbridge.ConfigSaveFile(ConfigPath(), next); err != nil {
		return nil, err
	}
	*sub.Cfg = *next
	applyLimits(sub.Pool, next)
	sub.Up.SetTimeouts(
		time.Duration(next.Upstream.TimeoutSeconds)*time.Second,
		time.Duration(next.Upstream.HeaderTimeoutSeconds)*time.Second,
		time.Duration(next.Upstream.IdleTimeoutSeconds)*time.Second,
	)
	sub.Up.SetIdentity(next.Upstream.UserAgent, next.Upstream.ClientVersion)
	sub.Srv.ApplyRuntime(xhbridge.XHXRuntime{
		DefaultModel: next.DefaultModel,
		PromptMode:   next.Prompt.Mode,
		PromptText:   next.PromptText,
	})
	return xhbridge.ConfigRestart(bound, next), nil
}

// AdminHandler 把源面板挂到 /admin/xhxwork/ 下（wb 同款路径重写）。
func (s *Subsystem) AdminHandler() http.HandlerFunc {
	if s == nil || s.Pnl == nil {
		return func(rw http.ResponseWriter, r *http.Request) {
			http.NotFound(rw, r)
		}
	}
	h := s.Pnl.ServeHTTP
	return func(rw http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/admin/xhxwork")
		if rest == "" {
			rest = "/"
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/panel" + rest
		r2.URL.RawPath = ""
		// 挂载点在 afree /admin 会话门禁之后，vendor 面板自身的
		// 「空密钥 = 仅本机」闸在此冗余；容器网络下真实 RemoteAddr 是
		// Docker 网桥地址（非环回），统一补环回地址让该闸按本机语义放行。
		r2.RemoteAddr = "127.0.0.1:0"
		h(rw, r2)
	}
}

// ServeAuthCallback 把浏览器 OAuth 回调转给 vendor 面板的 GET /auth/callback
// （2026-12-02）。官方授权页只认 http://127.0.0.1:<port>/auth/callback 这个
// 精确根路径；AdminHandler 的重写只覆盖 /admin/xhxwork/* → /panel/*，够不到
// vendor 的根路由，因此由 afree 根 mux 单独挂载并调用本方法。
// 无鉴权是 vendor 的设计：state 是 32 字节随机数、15 分钟内一次性有效。
func (s *Subsystem) ServeAuthCallback(rw http.ResponseWriter, r *http.Request) {
	if s == nil || s.Pnl == nil {
		http.NotFound(rw, r)
		return
	}
	r2 := r.Clone(r.Context())
	r2.URL.Path = "/auth/callback"
	r2.URL.RawPath = ""
	r2.RemoteAddr = "127.0.0.1:0"
	s.Pnl.ServeHTTP(rw, r2)
}

// ServeChat 进程内转发：body 已读，model 前缀翻译后进引擎 /v1/chat/completions。
func (s *Subsystem) ServeChat(rw http.ResponseWriter, r *http.Request, body []byte) {
	if s == nil || s.Srv == nil {
		writeErr(rw, http.StatusServiceUnavailable, "xhxwork subsystem unavailable")
		return
	}
	var obj map[string]any
	_ = json.Unmarshal(body, &obj)
	model, _ := obj["model"].(string)
	engineModel, ok := ToEngineModel(model)
	if !ok {
		writeErr(rw, http.StatusBadRequest, "model must carry the stxhx: prefix")
		return
	}
	obj["model"] = engineModel
	if _, has := obj["stream"]; !has {
		obj["stream"] = false
	}
	body, err := json.Marshal(obj)
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, "marshal: "+err.Error())
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost,
		inprocessBase+"/v1/chat/completions", io.NopCloser(strings.NewReader(string(body))))
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, "request: "+err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := inprocessHTTP.Do(req)
	if err != nil {
		writeErr(rw, http.StatusBadGateway, "engine call: "+err.Error())
		return
	}
	defer resp.Body.Close()
	rw.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	rw.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(rw, resp.Body)
}

// inprocess 管道 client：请求直接进引擎 Handler（无网络环回）。
// InprocessHTTP / InprocessBase 网关跨端点路径复用的进程内管道。
var (
	InprocessHTTP = inprocessHTTP
	InprocessBase = inprocessBase
)

var (
	inprocessHTTP = &http.Client{
		Transport: inprocessRoundTripper{},
		Timeout:   0,
	}
	inprocessBase = "http://xhxwork-inprocess"
)

type inprocessRoundTripper struct{}

func (inprocessRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	s := Current()
	if s == nil || s.Srv == nil {
		return nil, fmt.Errorf("xhxwork subsystem unavailable")
	}
	rec := &captureResponse{}
	s.Srv.ServeHTTP(rec, req)
	return rec.response(req), nil
}

type captureResponse struct {
	code    int
	header  http.Header
	buf     strings.Builder
	flushed bool
}

func (c *captureResponse) Header() http.Header {
	if c.header == nil {
		c.header = http.Header{}
	}
	return c.header
}

func (c *captureResponse) Write(b []byte) (int, error) { return c.buf.Write(b) }

func (c *captureResponse) WriteHeader(code int) { c.code = code }

func (c *captureResponse) Flush() { c.flushed = true }

func (c *captureResponse) response(req *http.Request) *http.Response {
	if c.code == 0 {
		c.code = http.StatusOK
	}
	return &http.Response{
		StatusCode: c.code,
		Status:     fmt.Sprintf("%d %s", c.code, http.StatusText(c.code)),
		Header:     c.header,
		Body:       io.NopCloser(strings.NewReader(c.buf.String())),
		Request:    req,
	}
}

func writeErr(rw http.ResponseWriter, code int, msg string) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	_ = json.NewEncoder(rw).Encode(map[string]any{
		"error": map[string]string{"message": msg, "type": "api_error"},
	})
}
