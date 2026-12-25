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
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/inprocpipe"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/xconfig"

	twbridge "traework2api"
)

// Version vendored 引擎版本（与上游 go.mod / 面板 Version 字段对应）。
const Version = "traework2api-panel"

// EgressLimitTransport 聚合出站速率闸包装（2026-12-11 上游同步）。
// afree 整体替换了 upstream.HTTP/StreamHTTP/BalanceCli 与发现客户端，
// 引擎自建的 egresslimit.Transport 会被绕开；平台级改由动态出口
// 解析真实 URL 后以 Limiter.Acquire 按出口键取令牌（2026-12-12），
// 绑定路径仍经 SetEgressWrap 外包本类型。
type EgressLimitTransport = twbridge.EgressLimitTransport

// EgressLimiter 聚合出站速率闸本体别名，供 app 层动态出口字段声明。
type EgressLimiter = twbridge.EgressLimiter

// NewAfreeWireTransport 构造 vendor 同形态的 wire transport（h2/头名大小写/
// 头序/utls 指纹），只把裸 TCP 拨号交给宿主出口域（2026-12-20 审计续修）。
func NewAfreeWireTransport(dial func(context.Context, string, string) (net.Conn, error), idle, header time.Duration) http.RoundTripper {
	return twbridge.UpNewAfreeWireTransport(dial, idle, header)
}

// ErrEgressLimited / ErrEgressLimitWait 见门面注释：app 层内层取令牌
// 失败返回 ErrEgressLimitWait（≠取消），上层 vendor 翻译/识别统一走
// upstream.ErrEgressLimited。直接用门面 var，勿另建 errors.New。
var (
	ErrEgressLimited   = twbridge.ErrEgressLimited
	ErrEgressLimitWait = twbridge.ErrEgressLimitWait
)

// DataDir 子系统目录：DATA_DIR/traework/。
func DataDir() string { return kit.ResolveDataPath("traework") }

// ConfigPath 配置落 data/traework/config.json。
func ConfigPath() string { return filepath.Join(DataDir(), "config.json") }

// Subsystem 进程内子系统（装配根唯一实例）。
type Subsystem struct {
	Mu      sync.Mutex
	Cfg     *twbridge.TWConfig
	Pool    *twbridge.Pool
	Up      *twbridge.UpClient
	Srv     *twbridge.Handler
	Pnl     *twbridge.Panel
	Usage   *twbridge.UsageRec
	Rlog    *twbridge.ReqlogRec
	Billing *twbridge.BillingClient
	// Sess 会话粘性 Router（2026-12-13 B4）：此前只存局部变量，Stop 从不
	// 调其 Stop，每次 Stop→Start 泄漏一个 gcLoop 协程+ ticker。
	Sess   *twbridge.SessionRouter
	Cancel context.CancelFunc
	// Bg 调度器后台循环的 join 点（2026-12-20 审计续修）。
	Bg *sync.WaitGroup
	// discoveryCtx/discoveryPending 存 host 发现待启动参数（2026-12-13）：
	// Start 时 SetUpstreamDiscoveryHTTP 尚未注入（接管在 Start 之后由
	// initMisakanoPanels 的 applyPlatformEgress 完成），若立即启动首轮
	// 发现会绕开出口闸。改为注入到达时由 SetDiscoveryHTTP 据此启动一次。
	discoveryCtx     context.Context
	discoveryEnabled bool
	discoveryHours   int
	discoveryStarted atomic.Bool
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

// RequestsArchiveDir 请求归档目录（stateFile 同目录 requests/ 子目录）。
// 与 Start 内 ReqlogNew 的归档接线同一推导，删除全部数据时一并清理
// （2026-12-11 审计 V3：归档含 ClientIP/UA，此前删后仍留盘）。
func RequestsArchiveDir() string {
	return filepath.Join(DataDir(), "requests")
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
// SetDiscoveryHTTP app 层注入的 host 发现出口客户端构造器（nil = 引擎回落
// 直连）：直接转发到 vendor 门面变量 upstream.DiscoveryHTTPClient
// （discoveryHTTP() 的唯一消费点），并补启动 Start 推迟的 host 发现（见
// Subsystem.discoveryCtx 注）。chat/续期/签到等主出站由 app 层整体替换
// upstream.HTTP/StreamHTTP/BalanceCli 字段接管，无需域包钩子；发现客户端是
// 私有字段自建，走本钩子。2026-12-14 审计：此前另存一份只写不读的域包变量
// （自带注释承认是孤儿），已删——只留一条转发链。
func SetDiscoveryHTTP(f func() *http.Client) {
	twbridge.SetUpstreamDiscoveryHTTP(f)
	startPendingDiscovery()
}

// startPendingDiscovery 若 Start 已把 host 发现推迟，注入到达后启动一次；
// 子系统未装配/已启动/已停止均无操作。多次调用幂等（atomic 竞争）。
func startPendingDiscovery() {
	startDiscoveryFor(Current())
}

// startDiscoveryFor 在已拿到子系统指针时启动推迟的 host 发现（幂等）。
// Start 末尾持 subMu 调用 Current() 会自死锁（Mutex 非重入），故 Start
// 内直接传 s 走本函数，ctx 生命周期仍以子系统为准。
func startDiscoveryFor(s *Subsystem) {
	if s == nil || s.discoveryCtx == nil {
		return
	}
	if !s.discoveryStarted.CompareAndSwap(false, true) {
		return
	}
	if !s.discoveryEnabled {
		log.Printf("[domains] 自动跟进已关闭（upstream.host_discovery=false），agent 基址用常量/显式配置")
		return
	}
	// 2026-12-20 审计续修：afree 自管发现协程并纳入 Subsystem.Bg，Stop 可显式等待；
	// 逻辑与 vendor StartHostDiscovery 同口径（首轮立即跑，之后按 interval 循环）。
	interval := time.Duration(s.discoveryHours) * time.Hour
	if interval < time.Minute {
		interval = time.Minute
	}
	ctx := s.discoveryCtx
	if s.Bg != nil {
		s.Bg.Add(1)
	}
	go func() {
		if s.Bg != nil {
			defer s.Bg.Done()
		}
		if err := s.Up.DiscoverHosts(ctx); err != nil {
			log.Printf("[domains] 首轮发现未完全成功（已回退常量）：%v", err)
		}
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := s.Up.DiscoverHosts(ctx); err != nil {
					log.Printf("[domains] 周期刷新未完全成功（沿用现有基址）：%v", err)
				}
			}
		}
	}()
}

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
	// 键 = uid;读写经 egress_binding.go 的绑定层(exitpool.BindingStore)。
	Bindings map[string]TraeworkProxyBinding `json:"bindings,omitempty"`
	// DisplayOrder 账号显示顺序（uid 列表，2026-12-12 补齐拖拽排序）：
	// 与 wkbd-config.json displayOrder 同构——仅影响面板列表展示顺序，
	// 不参与选号路由。空 = 跟随引擎池 List() 的 UID 排序原序。
	DisplayOrder []string `json:"displayOrder,omitempty"`
}

// twStore 平台意志文件机（2026-12-06 抽象重构 B3 收敛，xhx/loomy 同源）：
// latch/旧子目录落点迁移/顶层旧 TraeWork 线归档(.bak-traeline)/落盘格式
// 单点化。routing/useProxies/maxOnly/bindings 的类型化存取是本包包装；
// map 引用不逃逸出 Use 回调（并发 Mutate 原位改写，逃逸引用有数据竞态）。
var twStore = xconfig.New[twConfigData](
	func() string { return kit.ResolveDataPath("trae-config.json") },
	func() string { return filepath.Join(DataDir(), "tw-config.json") },
	archiveLegacyTraeline)

// archiveLegacyTraeline 旧 TraeWork 线(2026-11-30 下线)顶层残留归档钩子：
// 顶层已有现役文件且子目录仍残留旧文件时先备份再迁（残留是换线遗漏，现役
// 数据优先）；子目录已迁完时顶层就是现役文件，绝不能归档。测试锁定
// config_migrate_test.go。
func archiveLegacyTraeline(newCfg string) {
	legacySub := filepath.Join(DataDir(), "tw-config.json")
	if _, err := os.Stat(newCfg); err == nil {
		if _, err2 := os.Stat(legacySub); err2 == nil {
			_ = os.Rename(newCfg, newCfg+".bak-traeline")
			log.Printf("  archived legacy TraeWork-line %s (2026-11-30 offline; current bindings live in traework/tw-config.json)", newCfg)
			log.Printf("  [warn] 子目录 tw-config.json 在迁移完成后重新出现——若非预期，检查是否有旧版本二进制仍在运行，现役配置已备份到 %s.bak-traeline", newCfg)
		}
	}
}

// XConfigPath 平台意志文件路径（afree 备份/数据清理共用，单一事实源）。
func XConfigPath() string { return twStore.Path() }

// ResetRoutingForDataDelete 清空 routing/bindings（清空数据端点专用）：保留
// useProxies/maxOnly 等平台行为设置，并同步落盘——此前把整份内存结构清零
// 但不写盘，下一次 SetRouting* 可能把 useProxies 写成 nil（行为设置被误复位）。
// DisableAllRoutingForImport 导入护栏专用（2026-12-12 审计 P1-8）：把 ids
// 逐个显式落 false 并同步落盘——清表语义下缺项=参与路由（RoutingEnabled
// 缺项兼容），护栏必须写显式假值而非删记录。引擎停机时经意志文件直写，
// 不依赖活池枚举；ids 由导入侧按 auth 文件名派生（见 misakano_backup）。
func DisableAllRoutingForImport(ids []string) {
	twStore.Mutate(func(c *twConfigData) {
		if c.Routing == nil {
			c.Routing = map[string]bool{}
		}
		for _, id := range ids {
			if id != "" {
				c.Routing[id] = false
			}
		}
		c.Bindings = nil
	})
}

func ResetRoutingForDataDelete() {
	twStore.Mutate(func(c *twConfigData) {
		c.Routing = map[string]bool{}
		c.Bindings = nil
		c.DisplayOrder = nil
	})
}

// DisplayOrder 账号显示顺序副本（2026-12-12 拖拽排序）；nil/空 = 未记录 =
// 跟随引擎 List() 的 UID 排序原序。
func DisplayOrder() []string {
	var out []string
	twStore.Use(func(c *twConfigData) {
		if len(c.DisplayOrder) > 0 {
			out = append([]string(nil), c.DisplayOrder...)
		}
	})
	return out
}

// SetDisplayOrder 整体替换账号显示顺序并落盘（面板拖拽重排唯一写入口）。
// 仅影响面板列表展示顺序，不参与选号路由。空列表 = 清除自定义顺序。
func SetDisplayOrder(ids []string) {
	twStore.Mutate(func(c *twConfigData) {
		if len(ids) == 0 {
			c.DisplayOrder = nil
		} else {
			c.DisplayOrder = append([]string(nil), ids...)
		}
	})
}

// RoutingEnabled 报告 uid 是否参与路由（查表缺失 = 启用兼容）。
func RoutingEnabled(uid string) bool {
	var out bool
	twStore.Use(func(c *twConfigData) {
		if v, ok := c.Routing[uid]; ok {
			out = v
		} else {
			out = true
		}
	})
	return out
}

// ReloadXConfig 丢弃内存缓存，下次读取从落盘的意志文件重建。
// 备份导入直接写 xconfig 后必须调用：latch 不重置会让内存保留导入前的
// routing（表现为 routable=0、目录被隐藏）。
func ReloadXConfig() { twStore.Reload() }

// SetRoutingEnabled 改写单个 uid 的反代开关并落盘。
func SetRoutingEnabled(uid string, enabled bool) {
	twStore.Mutate(func(c *twConfigData) {
		if c.Routing == nil {
			c.Routing = map[string]bool{}
		}
		c.Routing[uid] = enabled
	})
}

// SetRoutingAll 批量设置并落盘，返回受影响 uid 数。
// 锁序铁律：先取池快照、再进意志机——vendor 选号路径持 p.mu 回调
// RoutingAllowed（抢机锁），反向会构成 ABBA 环，chat 在途 + 管理端点并发即
// 死锁（2026-12-02 审计修复）。
func SetRoutingAll(enabled bool) int {
	s := Current()
	if s == nil {
		return 0
	}
	uids := make([]string, 0)
	for _, st := range s.Pool.List() {
		uids = append(uids, st.UID)
	}
	n := 0
	twStore.Mutate(func(c *twConfigData) {
		for _, uid := range uids {
			if c.Routing[uid] != enabled {
				n++
			}
			c.Routing[uid] = enabled
		}
	})
	return n
}

// UseProxies 走池开关（nil = 缺省走池）。
func UseProxies() *bool {
	var out *bool
	twStore.Use(func(c *twConfigData) {
		if c.UseProxies != nil {
			copied := *c.UseProxies
			out = &copied
		}
	})
	return out
}

// SetUseProxies 改走池开关并落盘。
func SetUseProxies(v *bool) {
	twStore.Mutate(func(c *twConfigData) { c.UseProxies = v })
}

// MaxOnlyEnabled 报告「筛选Max模型」开关（缺省 false = 全量模型）。
func MaxOnlyEnabled() bool {
	var out bool
	twStore.Use(func(c *twConfigData) { out = c.MaxOnly })
	return out
}

// SetMaxOnly 改「筛选Max模型」开关并落盘。
func SetMaxOnly(v bool) {
	twStore.Mutate(func(c *twConfigData) { c.MaxOnly = v })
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
	exists := false
	twStore.Use(func(c *twConfigData) {
		if c.Routing == nil {
			c.Routing = map[string]bool{}
		}
		_, exists = c.Routing[uid]
	})
	if !exists {
		twStore.Mutate(func(c *twConfigData) {
			if c.Routing == nil {
				c.Routing = map[string]bool{}
			}
			c.Routing[uid] = false
		})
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
	// 等调度器循环退出（ctx 已取消，正常毫秒级；5s 兜底防在途网络永久挂住），
	// 避免导入/重建时旧池继续出站。超时只记日志后继续关池。
	if old.Bg != nil {
		joinCtx, joinCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer joinCancel()
		done := make(chan struct{})
		go func() { old.Bg.Wait(); close(done) }()
		select {
		case <-done:
		case <-joinCtx.Done():
			log.Printf("[traework] Stop wait scheduler timeout (5s)")
		}
	}
	if old.Sess != nil {
		old.Sess.Stop()
	}
	if old.Usage != nil {
		old.Usage.Stop()
	}
	if old.Rlog != nil {
		old.Rlog.Close()
	}
	// 异步落盘关闭并排空（若开启过）：不关会让 writer goroutine 在导入/重启
	// 期间用旧池写 state，覆盖新配置。
	if old.Pool != nil {
		if err := old.Pool.Close(); err != nil {
			log.Printf("[traework] pool close: %v", err)
		}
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
	stripEgressProxies(cfg)
	cfg.AuthDir = authDir
	cfg.StateFile = stateFile
	cfg.Listen = ""

	// 钩子注入（须在 SyncToDir 之前：新增身份默认禁用）。
	twbridge.SetAccountAddedHook(accountAdded)
	twbridge.SetPoolRoutingAllowed(RoutingEnabled)
	twbridge.SetPanelOnlyRouter(func() bool { return kit.OnlyRouter() || exclusive.IsHidden("traework") })
	twbridge.SetPoolUnableForce(kit.UnableForce)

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

	// 请求记录（原版面板「运行日志 / 请求事件」两页的取数源）：上游 main
	// 同款装配。归档目录缺省与 state.json 同级；未开归档时仍记进程内最近
	// 100 条——否则两页恒 501，看起来像功能没做。
	archiveDir := cfg.Logging.RequestArchiveDir
	if archiveDir == "" {
		archiveDir = filepath.Join(filepath.Dir(stateFile), "requests")
	}
	rlog := twbridge.ReqlogNew(twbridge.ReqlogCfg{
		Dir:           archiveDir,
		Enabled:       cfg.Logging.RequestArchiveEnabled,
		RetentionDays: cfg.Logging.RequestArchiveRetentionDays,
		MaxBytes:      int64(cfg.Logging.RequestArchiveMaxMB) << 20,
	})

	// Billing 回查（2026-12-11 审计）：enabled=true 才构造并注入——此前
	// afree 从不装配，billing.enabled=true 完全无效（静默假开关）。回查与
	// 聊天共用同一 Limiter（多算不漏算，见 billing.SetEgressLimiter 口径）。
	var bill *twbridge.BillingClient
	if cfg.Billing.Enabled {
		timeout := time.Duration(cfg.Billing.TimeoutSeconds) * time.Second
		bill = twbridge.BillingNew(timeout)
		if up.EgressLimiter != nil {
			bill.SetEgressLimiter(up.EgressLimiter)
		}
	}

	// 池级 4011 短熔断 + agent-v3（T2）传输装配（2026-12-25 上游同步，上游
	// cmd/server 同款）：不接线则 pool_circuit_*/transport_priority 等新键全是
	// 死配置、T2 永不启用。熔断器启动时构造（上游同口径，改参重启生效）。
	var poolCircuit *twbridge.PoolCircuitBreaker
	if cfg.Pool.PoolCircuitEnabled == nil || *cfg.Pool.PoolCircuitEnabled {
		cc := twbridge.CircuitConfig{
			Enabled:   true,
			Threshold: cfg.Pool.PoolCircuitThreshold,
			Window:    cfg.PoolCircuitWindowDur,
		}
		poolCircuit = twbridge.ServerNewPoolCircuitBreaker(&cc)
	}
	srv := twbridge.ServerNewHandler(twbridge.ServerCfg{
		Pool:                     p,
		PoolCircuit:              poolCircuit,
		Upstream:                 up,
		APIKey:                   "",
		DefaultModel:             cfg.DefaultModel,
		PromptMode:               cfg.Prompt.Mode,
		PromptText:               cfg.PromptText,
		MaxFunction:              cfg.Upstream.MaxFunction,
		Session:                  sess,
		Usage:                    usageRec,
		RequestLog:               rlog,
		RequestClientInfo:        cfg.Logging.RequestClientInfo,
		Billing:                  bill,
		BillingMaxConcurrency:    cfg.Billing.MaxConcurrency,
		CreditsEnabled:           cfg.Billing.Enabled && cfg.Billing.CreditsEnabled,
		CreditWaitStream:         time.Duration(cfg.Billing.CreditsWaitStreamMS) * time.Millisecond,
		CreditWaitBody:           time.Duration(cfg.Billing.CreditsWaitBodyMS) * time.Millisecond,
		ForceTransport:           cfg.ForceTransport,
		T2FallbackEnabled:        cfg.T2FallbackEnabled == nil || *cfg.T2FallbackEnabled,
		T2FallbackModels:         cfg.T2FallbackModels,
		TransportPriority:        cfg.TransportPriority,
		T2Models:                 cfg.T2Models,
		T2ExcludeModels:          cfg.T2ExcludeModels,
		T2NormalizeDeviceHeaders: cfg.T2NormalizeDeviceHeaders == nil || *cfg.T2NormalizeDeviceHeaders,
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
		RequestLog: rlog,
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
	bg := &sync.WaitGroup{}
	// host 发现装配（2026-12-07 审计：StartHostDiscovery 此前仅上游 cmd/server
	// 调用，afree 无入口——面板 host_discovery 旋钮是死配置、SetDiscoveryHTTP
	// 注入链悬空。真装配：引擎 Client 上启动周期发现，ctx 随子系统生命周期）。
	// 备用实例隐藏平台时不启动（零上游调用）。
	// 时序（2026-12-13）：出站接管（applyPlatformEgress→SetDiscoveryHTTP）
	// 在 Start 之后执行，若这里立即启动，首轮发现会用直连客户端绕过出口闸；
	// 故只存待启动参数，由 SetDiscoveryHTTP 注入到达时补启动（见其注）。
	hidden := exclusive.IsHidden("traework")
	pendingDiscovery := !hidden && !kit.OnlyRouter()
	if kit.OnlyRouter() || hidden {
		if hidden {
			log.Printf("[backup-node] traework hidden on backup node: maintenance/upstream discovery disabled")
		} else {
			log.Printf("[only-router] ONLY_ROUTER=true: traework 签到/保活/余额刷新调度已禁用（仅会话路由）")
		}
	} else {
		bg.Add(1)
		go func() { defer bg.Done(); sch.Run(ctx) }()
	}

	s := &Subsystem{Cfg: cfg, Pool: p, Up: up, Srv: srv, Pnl: pn, Usage: usageRec, Rlog: rlog, Billing: bill, Sess: sess, Cancel: cancel, Bg: bg}
	if pendingDiscovery {
		s.discoveryCtx = ctx
		s.discoveryEnabled = cfg.Upstream.HostDiscovery
		s.discoveryHours = cfg.Upstream.HostDiscoveryHours
	}
	sub = s
	// 若接管已先行注入（重入 Start 路径），立即补启动推迟的发现。
	// Start 持 subMu（defer 解锁在本函数返回时），不能走 Current() 取锁版，
	// 直接传 s 给 startDiscoveryFor（2026-12-13 自死锁修复）。
	startDiscoveryFor(s)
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
		// 账号池限流（2026-12-11 上游同步）：两项都是「>= 0 覆盖」语义，
		// 必须如实传原值（含 0），不能省——省了就是面板开关在 afree 恒关闭。
		MaxActiveAccounts: c.Pool.MaxActiveAccounts,
		AccountRPM:        c.Pool.AccountRPM,
	})
	// pool.async_state_save 此前只有 vendor 解析、afree 从不接线（面板可填但
	// 恒无效）。启动与保存都走本函数 → 热开关真正生效。
	p.SetAsyncStateSave(c.Pool.AsyncStateSave)
}

// applyUpstream 出站身份与超时（上游 main.applyUpstream 同款，装配点）。
// 出口代理池不接线（2026-12-16 审计 T1/D1 裁决，纠正 2026-12-16「随树进仓
// 不接线」留下的死配置）：upstream.SetEgress 出口池在 headerCaseTransport
// 里消费，而 afree 运行时已整体替换 HTTP/StreamHTTP/BalanceCli 三公开
// 客户端字段（见 traework_egress.go），再调 SetEgress 恒不被走到——面板
// textarea 可填可存、校验通过、运行时却恒直连，是本仓明文禁止的死配置。
// 两套出口模型（afree 动态出口 + per-账号绑定 vs 上游自拨号分片池）同时
// 生效 = 双拨号源头，架构上不可叠加；出站统一归 afree 出口域。
// 因此：①保存路径强制清空 cfg.Egress.Proxies（存量配置里的值在下次保存时
// 被洗掉，不静默保留一个永远不生效的字段）；②启动/保存时若检测到非空，
// 打一条 WARN 明说「该配置在 afree 运行时不生效，出站走 afree 出口域」。
// egress 其余段（回退图 edges/mappings、catalog_ttl 等）是上游 server 域
// 消费面，afree 侧透传不变——本裁决只关 proxies 一项。
func stripEgressProxies(c *twbridge.TWConfig) {
	if c != nil && len(c.Egress.Proxies) > 0 {
		log.Printf("[traework] egress.proxies 配置非空但在 afree 运行时不接线（%d 条已忽略）：出站统一走 afree 出口域（traework_egress.go），勿在此填代理", len(c.Egress.Proxies))
		c.Egress.Proxies = nil
	}
}

func applyUpstream(up *twbridge.UpClient, c *twbridge.TWConfig) {
	up.SetTimeouts(
		time.Duration(c.Upstream.TimeoutSeconds)*time.Second,
		time.Duration(c.Upstream.HeaderTimeoutSeconds)*time.Second,
		time.Duration(c.Upstream.IdleTimeoutSeconds)*time.Second,
	)
	twbridge.UpSetIdentity(c.Upstream.UserAgent, c.Upstream.ClientVersion)
	twbridge.UpSetDevice(c.Upstream.DeviceBrand, c.Upstream.OsVersion)
	// 逐模型首字节策略（2026-12-20 审计续修补接）：请求级裁决必须经此入口，
	// 仅 SetTimeouts 的 Transport 兜底口径不一致且逐模型表恒为空。
	up.SetHeaderPolicy(time.Duration(c.Upstream.HeaderTimeoutSeconds)*time.Second, c.ModelHeaderTimeoutDurations())
	// TLS 指纹（2026-12-20 审计续修）：上游 cmd/server/main.go 有消费点，afree
	// 未装配导致面板 tls_fingerprint 是死配置。值非法只记日志不拦启动。
	if err := twbridge.UpSetTLSFingerprint(c.Upstream.TLSFingerprint); err != nil {
		log.Printf("[upstream] TLS 指纹配置无效，沿用当前档位（%s）: %v", twbridge.UpTLSFingerprintName(), err)
	}
	// 聚合出站速率闸（2026-12-11 上游同步）：limiter 由 upstream.New 一次建好，
	// 这里只热改速率；afree 替换了 HTTP/StreamHTTP/BalanceCli，故实际取令牌
	// 由 internal/app/traework_egress.go 外包一层 egresslimit.Transport 完成。
	up.SetEgressRate(c.Pool.EgressRPM, c.Pool.EgressBurst)
	// T2 设备头归一化（2026-12-25 agent-v3 同步）：缺省 true，显式 false 才关。
	up.SetT2NormalizeDeviceHeaders(c.T2NormalizeDeviceHeaders == nil || *c.T2NormalizeDeviceHeaders)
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
	stripEgressProxies(next)
	next.APIKey = ""
	if err := twbridge.ConfigSaveFile(ConfigPath(), next); err != nil {
		return nil, err
	}
	*sub.Cfg = *next
	applyLimits(sub.Pool, next)
	applyUpstream(sub.Up, next)
	sub.Srv.ApplyRuntime(twbridge.TWRuntime{
		DefaultModel:             next.DefaultModel,
		PromptMode:               next.Prompt.Mode,
		PromptText:               next.PromptText,
		MaxFunction:              next.Upstream.MaxFunction,
		ForceTransport:           next.ForceTransport,
		T2FallbackEnabled:        next.T2FallbackEnabled == nil || *next.T2FallbackEnabled,
		T2FallbackModels:         next.T2FallbackModels,
		TransportPriority:        next.TransportPriority,
		T2Models:                 next.T2Models,
		T2ExcludeModels:          next.T2ExcludeModels,
		T2NormalizeDeviceHeaders: next.T2NormalizeDeviceHeaders == nil || *next.T2NormalizeDeviceHeaders,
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
		// 公网反代会带 X-Forwarded-For；vendor 的「空密钥只信本机」会因此
		// 判成非本机并 401。afree 的 /admin 会话门禁已在外层完成，这里剥掉
		// 转发头后再交给 vendor，避免 Test 等源面板 API 在公网失效。
		r2.Header.Del("X-Forwarded-For")
		r2.Header.Del("X-Real-Ip")
		r2.Header.Del("Forwarded")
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
	// 直连引擎 Handler（2026-12-05）：引擎边写边 Flush，SSE 逐帧真流式下发。
	// 此前经 inprocessHTTP + captureResponse 整包缓冲，客户端首字节要等完整
	// 生成结束。聊天主路径没有断流重试/坏调用闸依赖这块缓冲；跨端点路径仍走
	// inprocessHTTP（外层 bufferedStreamCaller 负责缓冲重试）。
	s.Srv.ServeHTTP(rw, req)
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
	return inprocpipe.RoundTrip(req, s.Srv)
}

func writeErr(rw http.ResponseWriter, code int, msg string) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	_ = json.NewEncoder(rw).Encode(map[string]any{
		"error": map[string]string{"message": msg, "type": "api_error"},
	})
}

// StickyEnabled 会话粘性当前是否真启用（读平台 config.json 的
// session_sticky.enabled，缺文件按引擎缺省）。对冲闸用：有配置项但
// 未启用时不算粘性。
func StickyEnabled() bool {
	cfg := twbridge.ConfigDefault()
	if loaded, err := twbridge.ConfigLoad(ConfigPath()); err == nil {
		cfg = loaded
	}
	return cfg.SessionSticky.Enabled
}
