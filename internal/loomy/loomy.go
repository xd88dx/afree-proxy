// Package loomy loomy 平台域层（2026-11-30 立项：misakano7545/loomy2api-panel，
// 讯飞 Loomy 多账号网关，wb 同族面板形态但配置/账号协议自研）。
//
// 装配：vendored server+panel 进程内启动（不占额外端口），config 落
// DATA_DIR/loomy/config.json，运行态同目录（auths/ 凭据、state.json 池状态、
// usage.jsonl 台账）。afree 特色接线经门面钩子注入：出口接管（upstream.HTTP
// 整体替换）、反代开关选号过滤、新增身份默认禁用、api_keys 恒空（鉴权归
// afree 网关）。
// 网关分发：对外 loomy: 前缀剥掉后进引擎 /v1/chat/completions（引擎模型名
// 原样透传上游，imodel/ provider 前缀是上游目录自身形态）。
package loomy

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

	lmbridge "github.com/misakano7545/loomy2api-panel"
)

// Version vendored 引擎版本（面板 Version 字段展示用）。
const Version = "loomy2api-panel"

// Prefix 对外网关前缀（2026-11-30 用户定）。
const Prefix = "loomy"

// DataDir 子系统目录：DATA_DIR/loomy/。
func DataDir() string { return kit.ResolveDataPath("loomy") }

// ConfigPath 配置落 data/loomy/config.json。
func ConfigPath() string { return filepath.Join(DataDir(), "config.json") }

// authsDir 账号凭据目录（auths/<name>.json）。
func authsDir() string { return filepath.Join(DataDir(), "auths") }

// SetAccountEnabled 账号总开关（vendor 池 Enabled）：关闭后不参与选号，签到等
// 维护任务按 vendor 既有语义跳过；改动即落盘（与源面板 toggle 同口径）。
func SetAccountEnabled(name string, enabled bool) bool {
	s := Current()
	if s == nil {
		return false
	}
	a := s.Pool.Get(name)
	if a == nil {
		return false
	}
	a.Enabled = enabled
	_ = lmbridge.PoolSaveAccount(authsDir(), a)
	return true
}

// SetAccountRemark 账号备注（落 auths/<name>.json 的 remark 键）：纯展示，不
// 参与选号/计费/鉴权。空串 = 清除。
func SetAccountRemark(name, remark string) bool {
	s := Current()
	if s == nil {
		return false
	}
	a := s.Pool.Get(name)
	if a == nil {
		return false
	}
	a.Remark = remark
	_ = lmbridge.PoolSaveAccount(authsDir(), a)
	return true
}

// UpClient vendored upstream.Client 类型别名（app 层 egress rebind 回调签名用）。
type UpClient = lmbridge.UpClient

// Subsystem 进程内子系统（装配根唯一实例）。
type Subsystem struct {
	Mu     sync.Mutex
	Cfg    *lmbridge.LMConfig
	Pool   *lmbridge.Pool
	Up     *lmbridge.UpClient
	Acc    *lmbridge.AccClient // 账号服务客户端(余额/配额维护流量);afree 侧挂动态出口(2026-12-02 L4)
	Srv    *lmbridge.Handler
	Pnl    *lmbridge.Panel
	Ledger *lmbridge.UsageLedger
	// QuotaStop 停掉额度定时刷新协程（Stop 调用；配置导入会重启子系统）。
	QuotaStop func()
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

// StripModel 对外 ID（loomy:x）→ 引擎裸名（x）。非本平台前缀返回原值与 false。
func StripModel(id string) (string, bool) {
	return strings.CutPrefix(id, Prefix+":")
}

// PrefixedModel 引擎裸名 → 对外 ID。
func PrefixedModel(id string) string { return Prefix + ":" + id }

// IsPlatformModel 报告 id 是否本平台对外 ID。
func IsPlatformModel(id string) bool { return strings.HasPrefix(id, Prefix+":") }

// ============ 路由参与表（loomy-config.json 的 routing 段）============

type lmConfigData struct {
	UseProxies *bool           `json:"useProxies,omitempty"`
	Routing    map[string]bool `json:"routing,omitempty"`
	// Bindings per-账号出口绑定(2026-12-02 L2c,wb wkbd-config.json bindings 同款)。
	// 键 = 账号名;读写经 egress_binding.go 的绑定层(LmProxyMu)。
	Bindings map[string]LoomyProxyBinding `json:"bindings,omitempty"`
}

var (
	lmCfgMu     sync.Mutex
	lmCfgLoaded bool
	lmCfg       lmConfigData
)

// lmConfigPath 平台意志文件落**顶层** loomy-config.json（2026-12-02 L1 布局统一，
// 与 wb 顶层 wkbd-config.json 同款）。旧子目录落点由 MigrateDataFile 一次性搬迁。
func lmConfigPath() string { return kit.ResolveDataPath("loomy-config.json") }

// XConfigPath 平台意志文件路径（afree 备份/数据清理共用，单一事实源）。
func XConfigPath() string { return lmConfigPath() }

// ResetRoutingForDataDelete 清空 routing/bindings（清空数据端点专用）：保留
// useProxies 等平台行为设置，并同步落盘（避免下一次 SetRouting* 把内存零值
// 写成 useProxies=nil）。
func ResetRoutingForDataDelete() {
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	lmCfg.Routing = map[string]bool{}
	lmCfg.Bindings = nil
	saveLmConfigLocked()
}

func loadLmConfigLocked() {
	if lmCfgLoaded {
		return
	}
	// 旧子目录落点 → 顶层（2026-12-02 L1，一次性搬迁）。
	kit.MigrateDataFile(filepath.Join(DataDir(), "loomy-config.json"), lmConfigPath())
	lmCfgLoaded = true
	raw, err := os.ReadFile(lmConfigPath())
	if err != nil {
		return
	}
	_ = json.Unmarshal(raw, &lmCfg)
}

func saveLmConfigLocked() {
	raw, _ := json.MarshalIndent(&lmCfg, "", "  ")
	_ = os.MkdirAll(DataDir(), 0o700)
	_ = os.WriteFile(lmConfigPath(), raw, 0o600)
}

// RoutingEnabled 报告账号名是否参与路由（查表缺失 = 启用兼容）。
func RoutingEnabled(name string) bool {
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	if v, ok := lmCfg.Routing[name]; ok {
		return v
	}
	return true
}

// ReloadXConfig 丢弃内存缓存，下次读取从落盘的意志文件重建。
// 备份导入直接写 xconfig 后必须调用：lmCfgLoaded 是一次性 latch，
// 不重置会让内存保留导入前的 routing（表现为 routable=0、目录被隐藏）。
func ReloadXConfig() {
	lmCfgMu.Lock()
	lmCfgLoaded = false
	lmCfg = lmConfigData{}
	lmCfgMu.Unlock()
}

// SetRoutingEnabled 改写单个账号的反代开关并落盘。
func SetRoutingEnabled(name string, enabled bool) {
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	if lmCfg.Routing == nil {
		lmCfg.Routing = map[string]bool{}
	}
	lmCfg.Routing[name] = enabled
	saveLmConfigLocked()
}

// SetRoutingAll 批量设置并落盘，返回受影响账号数。
// 锁序铁律：先取池快照、再锁配置锁——vendor 池 Add/SyncToDir 持池锁回调
// AccountAddedHook（抢 lmCfgMu），反向持配置锁再走池遍历（抢池锁）构成
// ABBA 环（2026-12-02 审计修复）。
func SetRoutingAll(enabled bool) int {
	s := Current()
	if s == nil {
		return 0
	}
	names := make([]string, 0)
	for _, a := range s.Pool.All() {
		names = append(names, a.Name)
	}
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	n := 0
	for _, name := range names {
		if lmCfg.Routing[name] != enabled {
			n++
		}
		lmCfg.Routing[name] = enabled
	}
	saveLmConfigLocked()
	return n
}

// UseProxies 走池开关（nil = 缺省走池）。
func UseProxies() *bool {
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	if lmCfg.UseProxies == nil {
		v := true
		return &v
	}
	copied := *lmCfg.UseProxies
	return &copied
}

// SetUseProxies 改走池开关并落盘。
func SetUseProxies(v *bool) {
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	lmCfg.UseProxies = v
	saveLmConfigLocked()
}

// accountAdded 新增身份钩子：显式落 false（新增身份默认禁用铁律）。
func accountAdded(name string) {
	// 仅当 routing 表无既有记录时落 false（新增身份默认禁用铁律）；loomy 池
	// 每次启动从 auths 目录重新 Add，钩子会重放——无记录才设默认，重启不
	// 覆盖用户既有设置（2026-12-01 修）。
	lmCfgMu.Lock()
	defer lmCfgMu.Unlock()
	loadLmConfigLocked()
	if lmCfg.Routing == nil {
		lmCfg.Routing = map[string]bool{}
	}
	if _, exists := lmCfg.Routing[name]; !exists {
		lmCfg.Routing[name] = false
		saveLmConfigLocked()
	}
	log.Printf("[loomy] account added (routing disabled by default): %s", name)
}

// RoutableCount 参与路由的账号数（registry Routable / 请求闸共用）。
func RoutableCount() int {
	s := Current()
	if s == nil || s.Pool == nil {
		return 0
	}
	n := 0
	for _, a := range s.Pool.All() {
		if !a.Enabled {
			continue
		}
		if RoutingEnabled(a.Name) {
			n++
		}
	}
	return n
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
		return nil, fmt.Errorf("loomy: mkdir data dir: %w", err)
	}
	authDir := filepath.Join(dir, "auths")
	if err := os.MkdirAll(authDir, 0o700); err != nil {
		return nil, fmt.Errorf("loomy: mkdir auth dir: %w", err)
	}
	stateFile := filepath.Join(dir, "state.json")
	cfgPath := ConfigPath()

	cfg := lmbridge.ConfigDefaults()
	if _, err := os.Stat(cfgPath); err == nil {
		loaded, err := lmbridge.ConfigLoad(cfgPath)
		if err != nil {
			return nil, fmt.Errorf("loomy: load config: %w", err)
		}
		cfg = loaded
	} else {
		_ = os.WriteFile(cfgPath, []byte(defaultConfigJSON(cfg)), 0o600)
	}
	// afree 鉴权分层：引擎 api_keys 恒空（真门禁在 afree 网关）；监听/目录/
	// 状态文件由装配决定。
	cfg.APIKeys = nil
	cfg.AuthDir = authDir
	cfg.StateFile = stateFile
	cfg.Listen = ""
	cfg.LogDir = filepath.Join(dir, "logs")

	// 钩子注入（须在 SyncToDir 之前：新增身份默认禁用）。
	lmbridge.SetAccountAddedHook(accountAdded)
	lmbridge.SetPoolRoutingAllowed(RoutingEnabled)

	p := lmbridge.PoolNew(stateFile)

	if accounts, err := lmbridge.PoolLoadAccs(authDir); err == nil && len(accounts) > 0 {
		p.SyncToDir(accounts)
	} else if err != nil {
		log.Printf("loomy: load auth dir: %v", err)
	}
	p.SetOptions(lmbridge.PoolOptions(cfg))

	upTimeout := time.Duration(cfg.TimeoutSecond) * time.Second
	up := lmbridge.UpstreamNew(cfg.Upstream, cfg.LoomyVersion, cfg.Proxy, upTimeout)

	akID, akSecret := cfg.AccessKey()
	accClient := lmbridge.AccountNew(cfg.AccountBase, cfg.AccountAppID, akID, akSecret, cfg.Proxy)

	ledger := lmbridge.UsageNew(filepath.Join(dir, "usage.jsonl"), cfg.UsageMaxEntries)
	ledger.Prune(30)

	h := lmbridge.ServerNew(cfg, p, up, ledger)

	pn := lmbridge.PanelNew(cfg, p, accClient, up, ledger, h.Models, Version)

	s := &Subsystem{Cfg: cfg, Pool: p, Up: up, Acc: accClient, Srv: h, Pnl: pn, Ledger: ledger}
	// 启动预热目录：冷缓存下严格模型校验会拿 7 条兜底表判“模型不存在”，
	// 真实模型被 404。拿到 session 就同步拉一次（失败仍回退兜底表）。
	if a := anyAccount(s); a != nil {
		cctx, ok := withAccountEgress(context.Background(), a.Name)
		if !ok {
			log.Printf("loomy: startup model catalog refresh skipped, no usable egress for %s", a.Name)
		} else {
			ctx, cancel := context.WithTimeout(cctx, 15*time.Second)
			_ = h.Models.Get(ctx, a.Session)
			cancel()
		}
	}
	s.QuotaStop = startQuotaRefresher()
	sub = s
	return s, nil
}

// defaultConfigJSON 缺省配置落盘（第一次启动生成可编辑文件；不写 api_key——
// 鉴权归 afree 网关，引擎侧无需密钥）。
func defaultConfigJSON(c *lmbridge.LMConfig) string {
	raw, _ := json.MarshalIndent(c, "", "  ")
	return string(raw)
}

// SaveConfigPatch 管理API（/admin/api/loomy/config/update）保存引擎配置
// 补丁：走 vendor Config.Save（merge 补丁 → validate → 落盘 → 热生效 →
// 返回真正变更的 restartKeys 键），afree 侧补充池参数热改与 upstream 重建
// （新 Up 要重新挂动态出口）。此前自行 load+unmarshal 绕过了 vendor Save，
// 重启语义丢失且注释「热生效」言过其实——2026-12-02 审计修复。
func SaveConfigPatch(raw []byte) ([]string, error) {
	subMu.Lock()
	defer subMu.Unlock()
	if sub == nil {
		return nil, fmt.Errorf("loomy: subsystem not started")
	}
	var patch map[string]any
	if err := json.Unmarshal(raw, &patch); err != nil {
		return nil, err
	}
	restart, err := lmbridge.ConfigSaveRestart(sub.Cfg, patch)
	if err != nil {
		return nil, err
	}
	// 热生效补充：池参数与上游客户端重建（结构体字段替换；与
	// applyPlatformEgress 协同——新 Up 对象要重新挂动态出口）。upstream/
	// proxy 属 restartKeys，变更时调用方已收到重启提示；此处仍重建保证
	// 重启前新客户端也生效（与既有行为一致）。
	sub.Pool.SetOptions(lmbridge.PoolOptions(sub.Cfg))
	upTimeout := time.Duration(sub.Cfg.TimeoutSecond) * time.Second
	sub.Up = lmbridge.UpstreamNew(sub.Cfg.Upstream, sub.Cfg.LoomyVersion, sub.Cfg.Proxy, upTimeout)
	if egressRebind != nil {
		egressRebind(sub.Up)
	}
	return restart, nil
}

// egressRebind app 层注入：配置热更新后把新 upstream client 重新挂动态出口。
var egressRebind func(*lmbridge.UpClient)

// SetEgressRebind app 装配点注入。
func SetEgressRebind(f func(*lmbridge.UpClient)) { egressRebind = f }

// AdminHandler 把源面板挂到 /admin/loomy/ 下（wb 同款路径重写：面板路由
// 固定 /panel/ 前缀）。
func (s *Subsystem) AdminHandler() http.HandlerFunc {
	if s == nil || s.Pnl == nil {
		return func(rw http.ResponseWriter, r *http.Request) {
			http.NotFound(rw, r)
		}
	}
	h := s.Pnl.ServeHTTP
	return func(rw http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/admin/loomy")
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

// ServeChat 进程内转发：body 已读，loomy: 前缀剥掉后进引擎 /v1/chat/completions。
// 引擎自身做选号/冷却/粘性/错误分类，模型名原样透传上游。
func (s *Subsystem) ServeChat(rw http.ResponseWriter, r *http.Request, body []byte) {
	if s == nil || s.Srv == nil {
		writeErr(rw, http.StatusServiceUnavailable, "loomy subsystem unavailable")
		return
	}
	var obj map[string]any
	_ = json.Unmarshal(body, &obj)
	model, _ := obj["model"].(string)
	bare, ok := StripModel(model)
	if !ok {
		writeErr(rw, http.StatusBadRequest, "model must carry the loomy: prefix")
		return
	}
	obj["model"] = bare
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

// inprocess 管道 client：请求直接进引擎 Routes mux（无网络环回）。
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
	inprocessBase = "http://loomy-inprocess"
)

type inprocessRoundTripper struct{}

func (inprocessRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	s := Current()
	if s == nil || s.Srv == nil {
		return nil, fmt.Errorf("loomy subsystem unavailable")
	}
	rec := &captureResponse{}
	s.Srv.Routes().ServeHTTP(rec, req)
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

// ============ 模型目录（afree /v1/models loomy 段）============

// anyAccount 取任一可用账号（只读目录/额度查询用；nil = 无可用账号）。
func anyAccount(s *Subsystem) *lmbridge.Account {
	if s == nil || s.Pool == nil {
		return nil
	}
	for _, a := range s.Pool.All() {
		if a.Enabled && a.SessionValid() {
			return a
		}
	}
	return nil
}

// ReloadAccounts 重新扫描 auths 并对齐活池（配置导入后立即生效，无需重启）。
// Stop 停掉池落盘与 usage 台账（配置导入需要先停旧池再写盘，避免旧池把
// 导入的 state/usage 覆盖回去）。
func Stop() {
	subMu.Lock()
	old := sub
	sub = nil
	subMu.Unlock()
	if old == nil {
		return
	}
	if old.QuotaStop != nil {
		old.QuotaStop()
	}
	if old.Pool != nil {
		old.Pool.Close()
	}
	if old.Ledger != nil {
		old.Ledger.Close()
	}
}

// withAccountEgress 把账号绑定出口挂进 ctx（fail-closed 时返回 false）。
// 与 chat 路径同源：LoomyEgressRT 解析绑定 → WithUpstreamEgressRT 挂载；
// tr=nil（未绑定/隔离关）不挂，vendor 回落平台级走池。afree 自己的只读
// 调用（目录/额度刷新）此前不带出口，绑定 direct 的账号也被迫走池。
func withAccountEgress(ctx context.Context, name string) (context.Context, bool) {
	tr, ok := LoomyEgressRT(name)
	if !ok {
		return ctx, false
	}
	if tr != nil {
		ctx = lmbridge.WithUpstreamEgressRT(ctx, tr)
	}
	return ctx, true
}

// RefreshModels 强制重拉上游模型目录（后台定时刷新/面板刷新共用），返回条目数与错误。
//
// 错误必须透出：此前调用 ModelCache.Get（只回兜底表、错误仅写日志），
// 上游 401/超时时目录刷新器看不到任何失败（2026-12-04 生产排查实测）。
func RefreshModels() (int, error) {
	s := Current()
	if s == nil || s.Srv == nil {
		return 0, nil
	}
	a := anyAccount(s)
	if a == nil {
		return 0, nil
	}
	ctx, ok := withAccountEgress(context.Background(), a.Name)
	if !ok {
		return 0, fmt.Errorf("loomy: no usable egress for %s (fail-closed)", a.Name)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	list, err := s.Srv.Models.RefreshNow(ctx, a.Session)
	if err != nil {
		return 0, err
	}
	return len(list), nil
}

// ModelEntries 引擎模型缓存 → afree 目录条目（loomy: 前缀化）。
// 无可用账号凭据时返回 nil（"列出来的必须调得通"）。
func ModelEntries() []map[string]any {
	s := Current()
	if s == nil || s.Srv == nil || RoutableCount() == 0 {
		return nil
	}
	a := anyAccount(s)
	if a == nil {
		return nil
	}
	ctx, ok := withAccountEgress(context.Background(), a.Name)
	if !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	models := s.Srv.Models.Cached()
	if len(models) == 0 {
		// 缓存冷：同步拉一次。必须带有效 session——空 session 会被上游拒绝，
		// 引擎随即回退到 7 条无免费标签的 FallbackModels，面板/网关目录
		// 就会长期缺免费标签，直到人工点“刷新模型”。
		models = s.Srv.Models.Get(ctx, a.Session)
	}
	out := make([]map[string]any, 0, len(models))
	for _, m := range models {
		if s.Pool != nil && s.Pool.ModelDead(m.ID) {
			continue
		}
		// 倍率筛选（2026-12-01 afree 集成，与 vendored listModels 同判定）：
		// 高于阈值的模型同样不出 afree /v1/models 目录；无 "(xN)" 标注 =
		// 倍率 0 = 免费语义，恒放行。Cfg 与引擎共享指针，面板热改即时生效。
		// 2026-12-02 用户定：Loomy 无倍率概念，总开关默认关；字段与过滤链路
		// 保留，上游将来提供真实倍率时置 model_rate_filter_enabled=true 即恢复。
		if s.Cfg.ModelRateFilterEnabled && m.Multiplier > s.Cfg.ModelRateFilter+1e-9 {
			continue
		}
		// 面板模型区要展示倍率/上下文/思考档（与 WorkBuddy 目录同信息密度）。
		// multiplier=0 是项目既有语义（上游未标注 → 免费）；/v1/models 仍由
		// normalizeModelEntry 收口，不会把这些富字段暴露给对外目录。
		e := map[string]any{
			"id":         PrefixedModel(m.ID),
			"object":     "model",
			"created":    time.Now().UnixMilli(),
			"status":     "active",
			"multiplier": m.Multiplier,
		}
		// 倍率 > 0 的模型不能对外标 free（与面板渲染判定一致）。
		if m.IsFree || m.Multiplier <= 0 {
			e["cost"] = "free"
		}
		if m.ContextLength > 0 {
			e["context_length"] = m.ContextLength
		}
		if m.MaxOutput > 0 {
			e["max_output_tokens"] = m.MaxOutput
		}
		if m.DefaultReasoning != "" {
			e["default_effort"] = m.DefaultReasoning
		}
		if len(m.ReasoningTiers) > 0 {
			e["reasoning_efforts"] = m.ReasoningTiers
		}
		if m.IsFree {
			e["free"] = true
		}
		out = append(out, e)
	}
	return out
}
