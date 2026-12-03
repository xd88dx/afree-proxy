// Package traework TraeWork 平台域层（2026-11-30 换基线：XCool-603/trae2api
// vendor 线移除，改接 misakano7545/traework2api-panel，wb 同族面板形态）。
//
// 装配：vendored server+panel 进程内启动（不占额外端口），config 落
// DATA_DIR/traework/config.json，运行态同目录（auths/ 凭据、data/state.json
// 池状态、usage 台账）。afree 特色接线经门面钩子注入：出口接管（upstream
// 客户端整体替换）、反代开关选号过滤、新增身份默认禁用、APIKey 恒空。
// 网关分发：对外 twcn:/twgb: 前缀翻译为引擎 cn:/intl: 进进程内管道。
package traework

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

	twbridge "traework2api"
)

// Version vendored 引擎版本（与上游 go.mod / 面板 Version 字段对应）。
const Version = "traework2api-panel"

// DataDir 子系统目录：DATA_DIR/traework/。
func DataDir() string { return kit.ResolveDataPath("traework") }

// ConfigPath 配置落 data/traework/config.json。
func ConfigPath() string { return filepath.Join(DataDir(), "config.json") }

// Subsystem 进程内子系统（装配根唯一实例）。
type Subsystem struct {
	Mu     sync.Mutex
	Cfg    *twbridge.TWConfig
	Pool   *twbridge.Pool
	Up     *twbridge.UpClient
	Srv    *twbridge.Handler
	Pnl    *twbridge.Panel
	Usage  *twbridge.UsageRec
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

// ============ 前缀协议（对外 twcn:/twgb: ↔ 引擎 cn:/intl:）============

const (
	// PrefixCN / PrefixGB 对外网关前缀（2026-11-30 用户定，区别于旧引擎 tacn:/tagb:）。
	PrefixCN = "twcn"
	PrefixGB = "twgb"
	// engineRealmCN/GB 引擎侧 realm 前缀（[realm:]model 协议，见 resolve_model.go）。
	engineRealmCN = "cn"
	engineRealmGB = "intl"
)

// ToEngineModel 对外 ID（twcn:x / twgb:x）→ 引擎 ID（cn:x / intl:x）。
// 非本平台前缀返回原值与 false。
func ToEngineModel(id string) (string, bool) {
	if rest, ok := strings.CutPrefix(id, PrefixCN+":"); ok {
		return engineRealmCN + ":" + rest, true
	}
	if rest, ok := strings.CutPrefix(id, PrefixGB+":"); ok {
		return engineRealmGB + ":" + rest, true
	}
	return id, false
}

// FromEngineModel 引擎 ID（cn:x / intl:x）→ 对外 ID（twcn:x / twgb:x）。
func FromEngineModel(id string) (string, bool) {
	if rest, ok := strings.CutPrefix(id, engineRealmCN+":"); ok {
		return PrefixCN + ":" + rest, true
	}
	if rest, ok := strings.CutPrefix(id, engineRealmGB+":"); ok {
		return PrefixGB + ":" + rest, true
	}
	return id, false
}

// IsPlatformModel 报告 id 是否本平台对外 ID（twcn:/twgb: 前缀）。
func IsPlatformModel(id string) bool {
	return strings.HasPrefix(id, PrefixCN+":") || strings.HasPrefix(id, PrefixGB+":")
}

// ============ 出口接管 ============

// egressHTTPClient 组装 afree 解析的出站 HTTP 客户端（代理绑定/走池/
// DISABLE_DIRECT fail-closed 均在 afree 侧解析；引擎不再自建直连）。
// stream=false 短 JSON 请求（120s 兜底），stream=true SSE 长流（无总超时）。
// 子系统未装配或引擎未启动时返回 nil（引擎回落自建直连——装配前的本地探活）。
// discoveryResolver app 层注入的 host 发现出口客户端构造器（nil = 引擎回落
// 直连）。chat/续期/签到等主出站由 app 层整体替换 upstream.HTTP/StreamHTTP/
// BalanceCli 字段接管，无需域包钩子；发现客户端是私有字段自建，走本钩子。
var discoveryResolver func() *http.Client

// SetDiscoveryHTTP app 装配点注入（internal/app/traework_egress.go）。
func SetDiscoveryHTTP(f func() *http.Client) { discoveryResolver = f }

// ============ 路由参与表（tw-config.json 的 routing 段）============

// twConfigData afree 侧平台配置（相对引擎 config.json 独立落盘）：
// 反代开关表（缺项 = 参与，存量兼容；新增身份经 AccountAddedHook 显式落 false）
// 与走池开关。2026-11-17 配置重组同款口径：平台意志住自己的配置文件。
type twConfigData struct {
	UseProxies *bool           `json:"useProxies,omitempty"`
	Routing    map[string]bool `json:"routing,omitempty"`
	// MaxOnly 模型目录「筛选Max模型」开关（2026-12-03 用户定，对齐 Cline
	// catalogFeedOnly）：开 = 对外目录只提供 id 以 max 结尾的模型（后缀匹配），
	// /v1/models、面板目录与请求闸同源；关 = 全部模型。
	MaxOnly bool `json:"maxOnly,omitempty"`
	// Bindings per-账号出口绑定(2026-12-02 L2,wb wkbd-config.json bindings 同款)。
	// 键 = uid;读写经 egress_binding.go 的绑定层(twProxyMu)。
	Bindings map[string]TraeworkProxyBinding `json:"bindings,omitempty"`
}

var (
	twCfgMu     sync.Mutex
	twCfgLoaded bool
	twCfg       twConfigData
)

// twConfigPath 平台意志文件落**顶层** trae-config.json(2026-12-02 用户定命名口径:
// cline/zen/freepi/wkbd/trae/xhx/loomy 接 -config.json;与 wb 顶层 wkbd-config.json
// 同款——顶层 glob 自动进 config-manifest)。旧子目录落点 tw-config.json 由
// MigrateDataFile 搬迁;顶层若存在旧 TraeWork 线(2026-11-30 下线)残留的同名
// 旧文件,先归档为 .bak-traeline 再搬迁(现役子目录数据优先)。
func twConfigPath() string { return kit.ResolveDataPath("trae-config.json") }

// XConfigPath 平台意志文件路径（afree 备份/数据清理共用，单一事实源）。
func XConfigPath() string { return twConfigPath() }

// ResetRoutingForDataDelete 清空 routing/bindings（清空数据端点专用）：保留
// useProxies/maxOnly 等平台行为设置，并同步落盘——此前把整份内存结构清零
// 但不写盘，下一次 SetRouting* 可能把 useProxies 写成 nil（行为设置被误复位）。
func ResetRoutingForDataDelete() {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	twCfg.Routing = map[string]bool{}
	twCfg.Bindings = nil
	saveTwConfigLocked()
}

func loadTwConfigLocked() {
	if twCfgLoaded {
		return
	}
	// 旧子目录落点 → 顶层 trae-config.json(2026-12-02 L1+命名统一)。
	// 顶层若残留旧 TraeWork 线(2026-11-30 下线)的同名文件且子目录仍有现役数据,
	// 先归档为 .bak-traeline(残留是换线遗漏,现役数据优先);子目录已迁完时顶层
	// 就是现役文件,绝不能再归档。
	legacySub := filepath.Join(DataDir(), "tw-config.json")
	newCfg := twConfigPath()
	if _, err := os.Stat(newCfg); err == nil {
		if _, err2 := os.Stat(legacySub); err2 == nil {
			_ = os.Rename(newCfg, newCfg+".bak-traeline")
			log.Printf("  archived legacy TraeWork-line %s (2026-11-30 offline; current bindings live in traework/tw-config.json)", newCfg)
		}
	}
	kit.MigrateDataFile(legacySub, newCfg)
	twCfgLoaded = true
	raw, err := os.ReadFile(twConfigPath())
	if err != nil {
		return
	}
	_ = json.Unmarshal(raw, &twCfg)
}

func saveTwConfigLocked() {
	raw, _ := json.MarshalIndent(&twCfg, "", "  ")
	_ = os.MkdirAll(DataDir(), 0o700)
	_ = os.WriteFile(twConfigPath(), raw, 0o600)
}

// RoutingEnabled 报告 uid 是否参与路由（查表缺失 = 启用兼容）。
func RoutingEnabled(uid string) bool {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	if v, ok := twCfg.Routing[uid]; ok {
		return v
	}
	return true
}

// ReloadXConfig 丢弃内存缓存，下次读取从落盘的意志文件重建。
// 备份导入直接写 xconfig 后必须调用：twCfgLoaded 是一次性 latch，
// 不重置会让内存保留导入前的 routing（表现为 routable=0、目录被隐藏）。
func ReloadXConfig() {
	twCfgMu.Lock()
	twCfgLoaded = false
	twCfg = twConfigData{}
	twCfgMu.Unlock()
}

// SetRoutingEnabled 改写单个 uid 的反代开关并落盘。
func SetRoutingEnabled(uid string, enabled bool) {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	if twCfg.Routing == nil {
		twCfg.Routing = map[string]bool{}
	}
	twCfg.Routing[uid] = enabled
	saveTwConfigLocked()
}

// SetRoutingAll 批量设置并落盘，返回受影响 uid 数。
// 锁序铁律：先取池快照、再锁配置锁——vendor 选号路径持 p.mu 回调 RoutingAllowed
// （抢 twCfgMu），若这里先持 twCfgMu 再走 Pool.List()（抢 p.mu）会构成 ABBA
// 环，chat 在途 + 管理端点并发即死锁（2026-12-02 审计修复）。
func SetRoutingAll(enabled bool) int {
	s := Current()
	if s == nil {
		return 0
	}
	uids := make([]string, 0)
	for _, st := range s.Pool.List() {
		uids = append(uids, st.UID)
	}
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	n := 0
	for _, uid := range uids {
		if twCfg.Routing[uid] != enabled {
			n++
		}
		twCfg.Routing[uid] = enabled
	}
	saveTwConfigLocked()
	return n
}

// UseProxies 走池开关（nil = 缺省走池）。
func UseProxies() *bool {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	if twCfg.UseProxies == nil {
		v := true
		return &v
	}
	copied := *twCfg.UseProxies
	return &copied
}

// SetUseProxies 改走池开关并落盘。
func SetUseProxies(v *bool) {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	twCfg.UseProxies = v
	saveTwConfigLocked()
}

// MaxOnlyEnabled 报告「筛选Max模型」开关（缺省 false = 全量模型）。
func MaxOnlyEnabled() bool {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	return twCfg.MaxOnly
}

// SetMaxOnly 改「筛选Max模型」开关并落盘。
func SetMaxOnly(v bool) {
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	twCfg.MaxOnly = v
	saveTwConfigLocked()
}

// IsMaxModel 模型 id 是否以 max 结尾（「筛选Max模型」唯一口径：网关目录、
// 面板目录与请求闸共用，避免三处各写一份后缀判断而漂移）。
func IsMaxModel(id string) bool {
	return strings.HasSuffix(strings.ToLower(strings.TrimSpace(id)), "max")
}

// accountAdded 新增身份钩子：显式落 false（新增身份默认禁用铁律）。
func accountAdded(uid string) {
	// 仅当 routing 表无既有记录时落 false（新增身份默认禁用铁律）；重启重放
	// （池从 auths 目录重新 Add）时保留用户既有设置（2026-12-01 修）。
	twCfgMu.Lock()
	defer twCfgMu.Unlock()
	loadTwConfigLocked()
	if twCfg.Routing == nil {
		twCfg.Routing = map[string]bool{}
	}
	if _, exists := twCfg.Routing[uid]; !exists {
		twCfg.Routing[uid] = false
		saveTwConfigLocked()
	}
	log.Printf("[traework] account added (routing disabled by default): %s", uid)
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

// Stop 停掉调度与 usage 落盘（配置导入需要先停旧池再写盘，避免旧池把
// 导入的 state/usage 覆盖回去）。进程内无监听端口，无需摘除路由。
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

// RefreshModels 强制重拉上游模型目录（后台定时刷新/面板刷新共用），返回条目数。
func RefreshModels() int {
	s := Current()
	if s == nil || s.Srv == nil {
		return 0
	}
	return len(s.Srv.RefreshModels())
}

// ============ 装配 ============

// Start 装配子系统：config 装载/缺省生成 → 池 → 引擎 server → 调度器 → 面板。
// 失败返回 error（装配根打日志，平台闸按 nil 子系统 503）。
func Start() (*Subsystem, error) {
	subMu.Lock()
	defer subMu.Unlock()
	if sub != nil {
		return sub, nil
	}
	dir := DataDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("traework: mkdir data dir: %w", err)
	}
	authDir := filepath.Join(dir, "auths")
	if err := os.MkdirAll(authDir, 0o700); err != nil {
		return nil, fmt.Errorf("traework: mkdir auth dir: %w", err)
	}
	stateFile := filepath.Join(dir, "data", "state.json")
	if err := os.MkdirAll(filepath.Dir(stateFile), 0o700); err != nil {
		return nil, fmt.Errorf("traework: mkdir state dir: %w", err)
	}
	cfgPath := ConfigPath()

	cfg := twbridge.ConfigDefault()
	if _, err := os.Stat(cfgPath); err == nil {
		loaded, err := twbridge.ConfigLoad(cfgPath)
		if err != nil {
			return nil, fmt.Errorf("traework: load config: %w", err)
		}
		cfg = loaded
	} else {
		_ = twbridge.ConfigSaveFile(cfgPath, cfg)
	}
	// afree 鉴权分层：引擎 APIKey 恒空（真门禁在 afree 网关）；监听/凭据目录/
	// 状态文件由装配决定，不从配置读。
	cfg.APIKey = ""
	cfg.AuthDir = authDir
	cfg.StateFile = stateFile
	cfg.Listen = ""

	// 钩子注入（须在 SyncToDir 之前：新增身份默认禁用）。
	twbridge.SetAccountAddedHook(accountAdded)
	twbridge.SetPoolRoutingAllowed(RoutingEnabled)

	p := twbridge.PoolNew(stateFile)
	applyLimits(p, cfg)

	auths, err := twbridge.AuthLoadDir(cfg.AuthDir)
	if err != nil {
		log.Printf("traework: load auth dir: %v", err)
	}
	p.SyncToDir(auths)

	up := twbridge.UpstreamNew()
	applyUpstream(up, cfg)

	sess := twbridge.SessionNew(twbridge.SessionCfg{
		Enabled:    cfg.SessionSticky.Enabled,
		TTL:        cfg.SessionTTL,
		GCInterval: cfg.SessionGCInterval,
	})

	usageRec := twbridge.UsageNew(filepath.Join(dir, "usage.jsonl"))
	usageRec.Start()

	srv := twbridge.ServerNewHandler(twbridge.ServerCfg{
		Pool:         p,
		Upstream:     up,
		APIKey:       "",
		DefaultModel: cfg.DefaultModel,
		PromptMode:   cfg.Prompt.Mode,
		PromptText:   cfg.PromptText,
		MaxFunction:  cfg.Upstream.MaxFunction,
		Session:      sess,
		Usage:        usageRec,
	})

	sch := twbridge.SchedNew(twbridge.SchedCfg{
		Pool:                   p,
		Upstream:               up,
		CheckinHours:           cfg.Schedule.CheckinHours,
		KeepaliveHours:         cfg.Schedule.KeepaliveHours,
		CheckinEnabled:         cfg.Schedule.CheckinEnabled,
		KeepaliveEnabled:       cfg.Schedule.KeepaliveEnabled,
		BalanceRefreshInterval: cfg.BalanceRefreshInt,
	})

	logs := twbridge.PanelNewRing(400)
	pn := twbridge.PanelNew(twbridge.PanelConfig{
		Pool:       p,
		Upstream:   up,
		Scheduler:  sch,
		AuthDir:    authDir,
		APIKey:     "",
		BindAll:    false,
		Version:    Version,
		Logs:       logs,
		Models:     srv.Models,
		Usage:      usageRec,
		RequestLog: nil,
		ConfigPath: cfgPath,
		LoadConfig: func() (any, error) {
			subMu.Lock()
			defer subMu.Unlock()
			return sub.Cfg.Clone(), nil
		},
		SaveConfig: func(raw []byte) ([]string, error) {
			return saveConfig(raw)
		},
	})
	// 面板挂引擎（上游 main 同款：panel 住引擎 mux 的 /panel/ 路径下）。
	srv.MountPanel(pn)

	ctx, cancel := context.WithCancel(context.Background())
	go sch.Run(ctx)

	s := &Subsystem{Cfg: cfg, Pool: p, Up: up, Srv: srv, Pnl: pn, Usage: usageRec, Cancel: cancel}
	sub = s
	return s, nil
}

// applyLimits 配置 → 池参数（上游 main.limitsOf 同款转换）。
func applyLimits(p *twbridge.Pool, c *twbridge.TWConfig) {
	p.ApplyLimits(twbridge.TWLimit{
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
		// 倍率筛选阈值（2026-12-01 afree 集成）：分域热改，wb pool.model_rate_filter_* 同款。
		ModelRateFilterCN:     c.Pool.ModelRateFilterCN,
		ModelRateFilterGlobal: c.Pool.ModelRateFilterGlobal,
	})
}

// applyUpstream 出站身份与超时（上游 main.applyUpstream 同款，装配点）。
func applyUpstream(up *twbridge.UpClient, c *twbridge.TWConfig) {
	up.SetTimeouts(
		time.Duration(c.Upstream.TimeoutSeconds)*time.Second,
		time.Duration(c.Upstream.HeaderTimeoutSeconds)*time.Second,
		time.Duration(c.Upstream.IdleTimeoutSeconds)*time.Second,
	)
	twbridge.UpSetIdentity(c.Upstream.UserAgent, c.Upstream.ClientVersion)
	twbridge.UpSetDevice(c.Upstream.DeviceBrand, c.Upstream.OsVersion)
}

// SaveConfigPatch 管理API（/admin/api/traework/config/update）保存引擎配置
// 补丁：ParseBody → 落盘 → 热生效，返回 restartRequired 字段列表。
func SaveConfigPatch(raw []byte) ([]string, error) { return saveConfig(raw) }

// saveConfig 面板保存配置：ParseBody → 落盘 → 热生效（池参数/运行期身份/
// 超时/会话粘性）。restartRequired 上游 RestartFields 语义如实透传。
func saveConfig(raw []byte) ([]string, error) {
	subMu.Lock()
	defer subMu.Unlock()
	if sub == nil {
		return nil, fmt.Errorf("traework: subsystem not started")
	}
	// 先克隆基线再落盘/热生效：若先 *sub.Cfg = *next 再比较，bound 与 next
	// 指向同一份值，RestartFields 永远为空（2026-12-02 修复）。
	bound := sub.Cfg.Clone()
	next, err := twbridge.ConfigParseBody(bound, raw)
	if err != nil {
		return nil, err
	}
	next.APIKey = ""
	if err := twbridge.ConfigSaveFile(ConfigPath(), next); err != nil {
		return nil, err
	}
	*sub.Cfg = *next
	applyLimits(sub.Pool, next)
	applyUpstream(sub.Up, next)
	sub.Srv.ApplyRuntime(twbridge.TWRuntime{
		DefaultModel: next.DefaultModel,
		PromptMode:   next.Prompt.Mode,
		PromptText:   next.PromptText,
		MaxFunction:  next.Upstream.MaxFunction,
	})
	return twbridge.ConfigRestart(bound, next), nil
}

// AdminHandler 把源面板挂到 /admin/traework/ 下（wb 同款路径重写）。
func (s *Subsystem) AdminHandler() http.HandlerFunc {
	if s == nil || s.Pnl == nil {
		return func(rw http.ResponseWriter, r *http.Request) {
			http.NotFound(rw, r)
		}
	}
	h := s.Pnl.ServeHTTP
	return func(rw http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/admin/traework")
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

// ServeChat 进程内转发：body 已读，model 前缀翻译后进引擎 /v1/chat/completions。
func (s *Subsystem) ServeChat(rw http.ResponseWriter, r *http.Request, body []byte) {
	if s == nil || s.Srv == nil {
		writeErr(rw, http.StatusServiceUnavailable, "TraeWork subsystem unavailable")
		return
	}
	var obj map[string]any
	_ = json.Unmarshal(body, &obj)
	model, _ := obj["model"].(string)
	engineModel, ok := ToEngineModel(model)
	if !ok {
		writeErr(rw, http.StatusBadRequest, "model must carry the twcn:/twgb: prefix")
		return
	}
	obj["model"] = engineModel
	// OpenAI 契约：stream 缺省 = false（引擎把缺省当 true，wb/zen 修复同款）。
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
	// 引擎错误是普通 JSON 信封（带 HTTP 状态码），原样透传状态与体。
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
		// 长思考不设总超时；上游 SSE 由引擎自身看门狗管。
		Timeout: 0,
	}
	inprocessBase = "http://traework-inprocess"
)

type inprocessRoundTripper struct{}

func (inprocessRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	s := Current()
	if s == nil || s.Srv == nil {
		return nil, fmt.Errorf("traework subsystem unavailable")
	}
	rec := &captureResponse{}
	s.Srv.ServeHTTP(rec, req)
	return rec.response(req), nil
}

// captureResponse 捕获引擎写出的状态/头/体，包装成 *http.Response。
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
