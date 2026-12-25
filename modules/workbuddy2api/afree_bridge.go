// Package wbbridge 是 afree 桥接层（internal/app/workbuddy*.go、admin_backup.go）
// 消费 vendored workbuddy2api-panel 的唯一门面。vendor 树是独立 Go module
// （module 路径与上游一致，import 零改写），Go 的 internal 可见性规则禁止主
// module 直接 import 本 module 的 internal/*——本文件就是那个被刻意收窄的
// 消费契约：桥接层需要的类型/函数/钩子在此显式列出，上游重构漂移在编译期
// 暴露。
//
// 命名规则：类型取「域前缀 + 符号」避免跨包撞名（config.Config→WBConfig），
// 函数统一 var 别名保持签名逐字节精确；钩子用 setter 收口（vendor 侧为包级
// var，var 别名会拷贝初值、后续赋值不回传）。
//
// 本文件是 afree 自有文件（vendor 脚本 PRESERVE 登记项），上游没有它；
// re-vendor 不丢。新增消费面时先在这里补导出，再改桥接层。
package wbbridge

import (
	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/balance"
	"github.com/misakano7545/workbuddy2api-panel/internal/cachestat"
	"github.com/misakano7545/workbuddy2api-panel/internal/config"
	"github.com/misakano7545/workbuddy2api-panel/internal/credithist"
	"github.com/misakano7545/workbuddy2api-panel/internal/livecfg"
	"github.com/misakano7545/workbuddy2api-panel/internal/panel"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/quotascan"
	"github.com/misakano7545/workbuddy2api-panel/internal/ratelimit"
	"github.com/misakano7545/workbuddy2api-panel/internal/redisstore"
	"github.com/misakano7545/workbuddy2api-panel/internal/reqlog"
	"github.com/misakano7545/workbuddy2api-panel/internal/scheduler"
	"github.com/misakano7545/workbuddy2api-panel/internal/server"
	"github.com/misakano7545/workbuddy2api-panel/internal/session"
	"github.com/misakano7545/workbuddy2api-panel/internal/taskhist"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
	"github.com/misakano7545/workbuddy2api-panel/internal/usage"
	"time"
)

// ---- 类型别名（alias 携带全部方法与字段）----

type (
	Auth = auth.Auth
	// config 域
	WBConfig = config.Config
	// panel 域
	Panel       = panel.Panel
	PanelConfig = panel.Config

	// quotascan/taskhist（上游 PR #323/#326，2026-12-07 审计装配）：
	// 额度主动扫描状态机与账号任务历史。afree 按上游 cmd/server 形态
	// 装配（默认关，面板旋钮 opt-in）。
	QuotascanRecorder = quotascan.Recorder

	// pool 域
	Pool             = pool.Pool
	PoolStatus       = pool.Status
	PoolExpiryBucket = pool.ExpiryBucket
	// PoolCreditsSnapshot 余额查询完整快照（额度同步导入用；2026-12-07）。
	PoolCreditsSnapshot = pool.CreditsSnapshot
	// session 域
	SessionRouter = session.Router
	SessionConfig = session.Config
	// usage 域
	UsageRecorder = usage.Recorder
	UsageDelta    = usage.Delta
	UsageWindow   = usage.Window
	// ratelimit 域（2026-11-29 上游 PR #300：模型限流映射页与请求路径限流）
	RatelimitTracker       = ratelimit.Tracker
	RatelimitTrackerConfig = ratelimit.TrackerConfig
	RatelimitDeps          = ratelimit.Deps
	RatelimitUsageRow      = ratelimit.UsageRow
	RatelimitAccount       = ratelimit.Account
	RatelimitRateLimit     = ratelimit.RateLimit
	RatelimitPolicy        = ratelimit.Policy
	// livecfg 域
	LivecfgHolder        = livecfg.Holder
	LivecfgSnapshot      = livecfg.Snapshot
	LivecfgSessionTuning = livecfg.SessionTuning
	// cachestat 域（上游 PR #430，2026-12-24 同步）：按模型缓存时间统计与会话粘性 TTL 智能设定。
	CachestatTuner    = cachestat.Tuner
	CachestatConfig   = cachestat.Config
	CachestatSettings = cachestat.Settings
	// upstream 混元 3D 临时云凭证（features.three_d_*，2026-12-24 三字段补齐后接线）：
	// 手工表优先、自动签发兜底；宿主只经此门面构造/热替换，凭证内容不进日志。
	StaticThreeDCredentials = upstream.StaticThreeDCredentials
	AutoThreeDCredentials   = upstream.AutoThreeDCredentials
	// balance / credithist 域（原版面板 /admin/workbuddy/ 的余额趋势与积分历史
	// 视图；afree 自己的面板不展示，但原版入口必须完整可用）
	BalanceRecorder = balance.Recorder
	// quotascan/taskhist 存储类型（Stop 时显式关闭后台写盘）
	TaskhistStore = taskhist.Store
	// redisstore 域
	RedisStore = redisstore.Store
	RedisNoop  = redisstore.Noop
	// reqlog 域
	ReqlogConfig   = reqlog.Config
	ReqlogRecorder = reqlog.Recorder
	// scheduler 域
	Scheduler      = scheduler.Scheduler
	SchedConfig    = scheduler.Config
	ScheduleParams = scheduler.ScheduleParams
	// server 域
	Handler      = server.Handler
	ServerConfig = server.Config
	// upstream 域
	UpClient = upstream.Client

	EffortPolicy = upstream.EffortPolicy
)

// CatalogProbeAccounts 模型目录探测最多尝试账号数（上游 2026-12-25 首号失败顺延）。
const CatalogProbeAccounts = upstream.CatalogProbeAccounts

// ---- 函数（var 别名保持签名逐字节精确）----

var (
	AuthLoadDir                    = auth.LoadDir
	AuthSetGlobalEnabled           = auth.SetGlobalEnabled
	ConfigLoad                     = config.Load
	ConfigDefault                  = config.Default
	ConfigParse                    = config.ParseConfig
	PanelNew                       = panel.New
	PoolNew                        = pool.New
	SessionNew                     = session.New
	UsageNew                       = usage.New
	LivecfgNew                     = livecfg.New
	RatelimitNewTracker            = ratelimit.NewTracker
	LivecfgNormalizeAllowedModels  = livecfg.NormalizeAllowedModels
	LivecfgNormalizeHiddenModels   = livecfg.NormalizeHiddenModels
	LivecfgNormalizeIPBlacklist    = livecfg.NormalizeIPBlacklist
	LivecfgNormalizeModelAliases   = livecfg.NormalizeModelAliases
	RedisNew                       = redisstore.New
	ReqlogNew                      = reqlog.New
	SchedNew                       = scheduler.New
	ServerNewHandler               = server.NewHandler
	ServerResolveModel             = server.ResolveModel
	ServerSetChatLogOutput         = server.SetChatLogOutput
	ServerInvalidateModelsCache    = server.InvalidateDynamicModelsCache
	ShapeOptionsFromEnv            = server.ShapeOptionsFromEnv
	PanelSetModelsCacheInvalidator = panel.SetServerModelsCacheInvalidator
	UpNew                          = upstream.New
	UpNewDNSDialer                 = upstream.NewDNSDialer
	// UpSetRedact 出站 prompt 双向脱敏装载（上游 a3123b8 / #378）：包级配置，
	// enabled=false 即关闭（出站零改写）。装配点在 internal/workbuddy 启动/热更新。
	UpSetRedact           = upstream.SetRedact
	UpSetModelCatalogPath = upstream.SetModelCatalogPath
	// UpstreamSplitRealmPrefix 拆 realm 前缀（2026-12-09 统计层别名归并装配用）。
	UpstreamSplitRealmPrefix = upstream.SplitRealmPrefix
	// CachestatNew 模型缓存时间统计调参器（上游 PR #430）：宿主在会话路由器就绪后构造，
	// 经 SetObserver/SetTTLFor 接线，Stop 时显式 Stop 落盘。
	CachestatNew = cachestat.New
	// NewStaticThreeDCredentials / NewAutoThreeDCredentials：3D 凭证来源构造器
	// （同上游 cmd/server.configureThreeDCredentials 形态，自动开关只在启动装配）。
	NewStaticThreeDCredentials = upstream.NewStaticThreeDCredentials
	NewAutoThreeDCredentials   = upstream.NewAutoThreeDCredentials
)

// ---- 钩子注入口（vendor 侧 nil = 上游原样行为）----

// SetPoolUnableForce 注入全冷却兜底开关（pool.UnableForce）：UNABLE_FORCE=true
// 时才允许在「全部账号冷却」时按兜底策略选用冷却凭据（2026-10-28 用户定）。
// quotascan/taskhist 值别名（2026-12-07 审计装配，上游 cmd/server 形态）。
var (
	QuotascanOpen           = quotascan.Open
	TaskhistOpen            = taskhist.Open
	TaskhistDefaultDays     = taskhist.DefaultDays
	TaskhistDefaultMaxLines = taskhist.DefaultMaxLines
	BalanceNew              = balance.New
	CredithistNew           = credithist.New
)

func SetPoolUnableForce(f func() bool) { pool.UnableForce = f }

// SchedSetQuotaScanParams 周期 + 每轮条数 + 连续失败阈值一起热改（上游 PR #343）。
// 只调周期时，面板改 batch/maxFails 会「保存成功但不生效」。
func SchedSetQuotaScanParams(sch *Scheduler, d time.Duration, batch, maxFails int) {
	sch.SetQuotaScanParams(d, batch, maxFails)
}

// SetServerOnlyRouter 注入维护任务开关（server.OnlyRouter）：ONLY_ROUTER=true
// 时面板「立即执行」的手动补跑以 503 拒绝（备用实例不得手动打上游）。
func SetServerOnlyRouter(f func() bool) { server.OnlyRouter = f }

// SetAuthAccountPrefProvider 注入账号意志回填钩子（auth.AccountPrefProvider）：
// auth 文件解析完成后按 UID 取宿主侧意志（反代/账号开关、昵称锁）——意志的
// 唯一持久层在宿主平台配置（wkbd-config.json accountPrefs），auth 文件回归
// 纯凭据（2026-11-17 外置）。
func SetAuthAccountPrefProvider(f func(uid string) (poolEnabled, accountEnabled *bool, nicknameLocked bool)) {
	auth.AccountPrefProvider = f
}

// SetAuthAccountPrefObserver 注入账号意志变更通知钩子（auth.AccountPrefObserver）：
// SetPoolEnabled/SetAccountEnabled/SetLocalNickname 改动内存后回调（锁外、
// 异步），宿主据此落自己的持久层。
func SetAuthAccountPrefObserver(f func(uid string)) {
	auth.AccountPrefObserver = f
}
