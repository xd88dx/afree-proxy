// Package twbridge 是 afree 桥接层（internal/traework*.go）消费 vendored
// traework2api-panel 的唯一门面。vendor 树是独立 Go module（module 路径与
// 上游一致，import 零改写），Go 的 internal 可见性规则禁止主 module 直接
// import 本 module 的 internal/*——本文件就是那个被刻意收窄的消费契约：
// 桥接层需要的类型/函数/钩子在此显式列出，上游重构漂移在编译期暴露。
//
// 命名规则：类型取「域前缀 + 符号」避免跨包撞名（config.Config→TWConfig），
// 函数统一 var 别名保持签名逐字节精确；钩子用 setter 收口（vendor 侧为包级
// var，var 别名会拷贝初值、后续赋值不回传）。
//
// 本文件是 afree 自有文件（vendor 脚本 EXTRA_ROOT_PRESERVE 登记项），上游
// 没有它；re-vendor 不丢。新增消费面时先在这里补导出，再改桥接层。
package twbridge

import (
	"context"
	"net/http"

	"traework2api/internal/auth"
	"traework2api/internal/billing"
	"traework2api/internal/config"
	"traework2api/internal/egresslimit"
	"traework2api/internal/panel"
	"traework2api/internal/pool"
	"traework2api/internal/reqlog"
	"traework2api/internal/scheduler"
	"traework2api/internal/server"
	"traework2api/internal/session"
	"traework2api/internal/upstream"
	"traework2api/internal/usage"
)

// ---- 类型别名（alias 携带全部方法与字段）----

type (
	Auth          = auth.Auth
	TWConfig      = config.Config
	Panel         = panel.Panel
	PanelConfig   = panel.Config
	Pool          = pool.Pool
	SessionCfg    = session.Config
	SessionRouter = session.Router
	UsageRec      = usage.Recorder
	SchedCfg      = scheduler.Config
	Handler       = server.Handler
	ServerCfg     = server.Config
	// PoolCircuitBreaker / CircuitConfig 池级 4011 短熔断（2026-12-25 agent-v3 同步）：
	// 宿主按上游 cmd/server 同款在启动时构造并注入 ServerCfg.PoolCircuit。
	PoolCircuitBreaker = server.PoolCircuitBreaker
	CircuitConfig      = server.CircuitConfig
	UpClient           = upstream.Client
	ReqlogCfg          = reqlog.Config
	ReqlogRec          = reqlog.Recorder
	TWRuntime          = server.Runtime
	TWLimit            = pool.Limits
	TWBalance          = pool.Balance
	// BillingClient 计费账单回查客户端（2026-12-11 审计）：按 enabled 构造
	// 并注入聚合限流，此前 afree 从不装配——billing.enabled 是静默假开关。
	BillingClient = billing.Client
	// EgressLimitTransport 聚合出站速率闸的 RoundTripper 包装：afree 替换
	// HTTP/StreamHTTP/BalanceCli 后须自行包一层，否则面板 egress_rpm 是死配置。
	EgressLimitTransport = egresslimit.Transport
	// EgressLimiter 聚合出站速率闸本体：平台级动态出口按真实出口键
	// 取令牌时需要其类型声明（2026-12-12 出口分桶修复）。
	EgressLimiter = egresslimit.Limiter
)

// ---- 哨兵别名（同一错误实例，errors.Is 链靠它命中）----
// ErrEgressLimited 本机出口速率闸哨兵（upstream 包内 var 的同一实例）：
// app 层动态出口内层取令牌失败须让 vendor 的 doJSON/ChatStream 翻译为它，
// handler 才能 errors.Is 命中并直回 429、不罚号不轮转。
// ErrEgressLimitWait 令牌层哨兵（egresslimit.ErrLimited）：内层取令牌
// 超时（ctx 未取消）时返回它，与 Transport 同口径。
var (
	ErrEgressLimited   = upstream.ErrEgressLimited
	ErrEgressLimitWait = egresslimit.ErrLimited
)

// ---- 函数（var 别名保持签名逐字节精确）----

var (
	AuthLoadDir                 = auth.LoadDir
	ConfigDefault               = config.Default
	ConfigLoad                  = config.Load
	ConfigParseBody             = config.ParseBody
	ConfigSaveFile              = config.SaveFile
	PanelNew                    = panel.New
	PanelNewRing                = panel.NewRing
	PoolNew                     = pool.New
	ReqlogNew                   = reqlog.New
	BillingNew                  = billing.New
	SessionNew                  = session.New
	UsageNew                    = usage.New
	SchedNew                    = scheduler.New
	ServerNewHandler            = server.NewHandler
	ServerNewPoolCircuitBreaker = server.NewPoolCircuitBreaker
	UpstreamNew                 = upstream.New
	// UpNewAfreeWireTransport 构造 afree 动态出口使用的 vendor wire transport
	// （保留 h2/头名大小写/头序/utls 指纹；2026-12-20 审计续修）。
	UpNewAfreeWireTransport = upstream.NewAfreeWireTransport
	UpSetIdentity           = upstream.SetIdentity
	UpSetDevice             = upstream.SetDevice
	UpSetTLSFingerprint     = upstream.SetTLSFingerprint
	UpTLSFingerprintName    = upstream.TLSFingerprintName
	// UpSetHeaderPolicy 注入逐模型首字节策略（vendor 请求级裁决，2026-12-20 审计续修补接）：
	// 此前 afree 只调 SetTimeouts，面板 model_header_timeout_seconds 恒不生效。
	ConfigRestart = config.RestartFields
)

// ---- 钩子注入口（vendor 侧 nil = 上游原样行为）----

// SetPoolRoutingAllowed 注入反代开关钩子（pool.RoutingAllowed）：返回 false
// 的账号不参与选号。装配时挂接 afree 侧 routing 表（新增身份默认禁用）。
func SetPoolRoutingAllowed(f func(uid string) bool) { pool.RoutingAllowed = f }

// SetAccountAddedHook 注入新增身份钩子（pool.AccountAddedHook）：auth 文件
// 入池成功后回调宿主——新增身份默认禁用的初始落点。
func SetAccountAddedHook(f func(uid string)) { pool.AccountAddedHook = f }

// SetPanelOnlyRouter 注入维护任务开关（panel.OnlyRouter）：ONLY_ROUTER=true
// 时签到/保活/余额刷新等面板维护端点统一拒绝（2026-12-05 全平台统一）。
func SetPanelOnlyRouter(f func() bool) { panel.OnlyRouter = f }

// SetPoolUnableForce 注入全冷却兜底开关（pool.UnableForce）：UNABLE_FORCE=true
// 时全冷却选号回落到最早到期的冷却账号；nil/false = 拒绝（2026-12-05 统一）。
func SetPoolUnableForce(f func() bool) { pool.UnableForce = f }

// SetUpstreamDiscoveryHTTP 注入发现出站钩子：host 发现请求经宿主解析的
// 出口客户端发出。转发到 upstream.SetDiscoveryHTTPClient（原子存储，
// 消除注入写与 discoveryHTTP 读的 DATA RACE，2026-12-13）。
func SetUpstreamDiscoveryHTTP(f func() *http.Client) { upstream.SetDiscoveryHTTPClient(f) }

// SetAfreeAccountObserver 注入选号观测钩子（server.AfreeAccountObserver）：
// 每次选中账号后回调宿主，填统一请求日志的账号/出口列。nil = 上游原样。
func SetAfreeAccountObserver(f func(ctx context.Context, a *auth.Auth)) {
	server.AfreeAccountObserver = f
}
