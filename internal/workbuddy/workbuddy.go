package workbuddy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/exitpool"

	"afree-proxy/internal/kit"
	wbbridge "github.com/misakano7545/workbuddy2api-panel"
)

// 版本口径：misakano 线不跟语义化版本（CI 用日期版本注入），此处记录上游来源
// 与同步日期；基线 misakano/main a3bf457（2026-12-25 同步，脚本 seal）。
const WorkbuddyVersion = "2026.12.28-misakano+afree"

// WorkbuddySubsystem 把源项目的账号池/熔断/调度/面板/兼容接口作为独立子系统
// 挂在现有 afree-proxy 上。账号凭证与状态落在 data/workbuddy/ 下，不与 Cline
// 池或 OpenCode key 混用；cn:/global: 路由由 WorkbuddySubsystem 接管。
type WorkbuddySubsystem struct {
	CfgPath string
	Dir     string
	Cfg     *wbbridge.WBConfig

	Pool       *wbbridge.Pool
	Upstream   *wbbridge.UpClient
	Scheduler  *wbbridge.Scheduler
	Panel      *wbbridge.Panel
	Server     WorkbuddyServer
	Usage      *wbbridge.UsageRecorder
	RequestLog *wbbridge.ReqlogRecorder
	Session    *wbbridge.SessionRouter
	Live       *wbbridge.LivecfgHolder
	Store      wbbridge.RedisStore

	// 原版面板观测记录器（2026-12-10 审计）：Balance 有后台采样 goroutine，
	// TaskHist/QuotaScan 有缓冲写盘——Stop 必须显式关闭，否则运行期隐藏
	// 平台后它们仍在写本地文件。CreditHistory 是纯被动 Observe，无后台。
	Balance   *wbbridge.BalanceRecorder
	TaskHist  *wbbridge.TaskhistStore
	QuotaScan *wbbridge.QuotascanRecorder
	// CacheStatsTuner 模型缓存时间统计调参器（上游 PR #430）：后台评估协程按
	// EvalInterval 落盘 cache-stats.json，Stop 必须显式 Stop（与 Balance 同理由）。
	CacheStatsTuner *wbbridge.CachestatTuner

	// ModelLimits 模型限流映射 tracker（上游 PR #300）；ModelLimitsPath 是其
	// 落盘策略文件（与 state.json 同目录）。备份导出/导入读它（model_limits.json
	// 属配置态，导出 = 容器全部数据）。
	ModelLimits     *wbbridge.RatelimitTracker
	ModelLimitsPath string

	// saveConfig 与面板 SaveConfig 同源（SaveWorkbuddyConfig 闭包，workbuddy.go
	// 构造时赋值）：权重优化写入 account_share 复用同一条落盘+热更新链，
	// 避免两处配置保存口径漂移。
	SaveConfig func(raw []byte) ([]string, error)

	// shareOptimizeSched 权重优化定时调度热值（schedule.share_optimize_*，
	// afree 补丁字段随 config.go PRESERVE 登记）：SaveWorkbuddyConfig 热应用段
	// 写入，调度 worker 30s tick 读——改 cron 无需重启。
	ShareOptimizeSched atomic.Value

	Cancel context.CancelFunc
	// Bg 后台循环（调度器/预热/权重优化 worker）的 join 点：Stop 先取消 ctx
	// 再最多等 5s，避免导入/重启期间旧池协程继续写盘（2026-12-20 审计续修）。
	Bg *sync.WaitGroup

	Mu      sync.Mutex
	Stopped bool
}

// WorkbuddyServer keeps the subsystem decoupled from the concrete
// workbuddy/wbbridge.Handler only far enough to exercise the gateway adapters
// in unit tests. Production still constructs *wbbridge.Handler.
type WorkbuddyServer interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
	ModelList() []map[string]any
}

var WorkbuddySub *WorkbuddySubsystem

// replayWbDisplayOrder 把 wkbd-config.json displayOrder 回放到 vendor 池
// （pool.SetOrder 仅影响展示顺序，不参与选号路由）。wkbd 侧未记录顺序时做
// 一次升级播种：把 vendor state.json 的 order（旧落盘位置，运行态不进同步
// 面）搬进 wkbd-config，此后顺序意志随配置同步面走。
func replayWbDisplayOrder(p *wbbridge.Pool, stateFile string) {
	order := WkbdConfigDisplayOrder()
	if len(order) == 0 {
		if seeded := wbStateOrderSeed(stateFile); len(seeded) > 0 {
			WkbdSetDisplayOrder(seeded)
			order = seeded
			log.Printf("workbuddy: display order seeded from state.json into wkbd-config (%d uids)", len(seeded))
		}
	}
	if len(order) > 0 {
		if n := p.SetOrder(order); n > 0 {
			log.Printf("workbuddy: display order replayed (%d accounts)", n)
		}
	}
}

// wbStateOrderSeed 从 vendor state.json 读取 order 字段（升级播种用）。
// 文件缺失、损坏或无 order 时返回 nil——不猜写。
func wbStateOrderSeed(stateFile string) []string {
	raw, err := os.ReadFile(stateFile)
	if err != nil {
		return nil
	}
	var snap struct {
		Order []string `json:"order"`
	}
	if json.Unmarshal(raw, &snap) != nil {
		return nil
	}
	return snap.Order
}

// applyWorkbuddyUpstream 上游客户端配置单点（2026-12-16 审计 N1）：启动装配
// 与面板热更新共用同一份字段集——此前两处手工镜像（超时/idle 覆盖/脱敏/
// 思考策略/身份字段），新增热键漏补一处即静默失效（tls_fingerprint、
// thinking 五镜像均踩过）。仅启动字段（ProxyFor/钩子/DNS/billing 回落序）
// 不在此函数：它们只在启动装配期写一次，热更新不碰。调用方串行约定：
// 启动期单线程、热更新经 SaveWorkbuddyConfig 入口，无并发共写。
func applyWorkbuddyUpstream(up *wbbridge.UpClient, cfg *wbbridge.WBConfig) {
	if up == nil || cfg == nil {
		return
	}
	up.HTTP.Timeout = time.Duration(cfg.Upstream.TimeoutSeconds) * time.Second
	up.HeaderTimeout = time.Duration(cfg.Upstream.HeaderTimeoutSeconds) * time.Second
	if tr, ok := up.ChatHTTP.Transport.(*http.Transport); ok {
		tr.ResponseHeaderTimeout = up.HeaderTimeout
	}
	up.IdleTimeout = time.Duration(cfg.Upstream.IdleTimeoutSeconds) * time.Second
	// 按模型/档位覆盖空闲上限（上游 3cd9f52）。
	up.SetModelIdleTimeouts(cfg.ModelIdleTimeoutDurations())
	// 出站 prompt 双向脱敏（上游 a3123b8 / #378）：包级配置，enabled=false 即关。
	wbbridge.UpSetRedact(cfg.Features.RedactEnabled, cfg.Features.RedactWords, cfg.Features.RedactAllow)
	up.SanitizeFingerprints.Store(cfg.Features.SanitizeBlacklistFingerprints)
	up.SanitizeBrandScope.Store(cfg.Features.SanitizeBrandScope)
	// 出站 TLS 指纹档位（上游 80e275e / PR #135）：缺省 "node" 复刻官方
	// ClientHello（JA3/JA4 对齐真机），空值等价 node；配错保持 node 档不致命。
	if err := up.SetTLSFingerprint(cfg.Upstream.TLSFingerprint); err != nil {
		log.Printf("workbuddy: tls_fingerprint 配置无效，保持 node 档: %v", err)
	}
	// 派生代理 Transport 仍指向旧拨号闭包：指纹/DNS 热改后必须丢弃重建
	// （2026-12-20 审计续修）。
	up.ResetProxyTransports()
	// keep_recent_rounds（上游 issue #99）：出站前只保留最近 N 轮对话，0=全量透传。
	up.KeepRecentRounds.Store(int64(cfg.Prompt.KeepRecentRounds))
	// 思考档位策略（thinking 节）：缺省启用（default_effort=max），不接则
	// 客户端缺档时网关不再补档——上游默认行为会静默丢失。
	up.SetEffortPolicy(EffortPolicyOf(cfg))
	if cfg.Thinking.Enabled {
		log.Printf("workbuddy: 思考档位策略开，默认档 %s（客户端优先=%v，作用域=%s）",
			cfg.Thinking.DefaultEffort, cfg.Thinking.ClientPriority, cfg.Thinking.OverrideScope)
	} else {
		log.Printf("workbuddy: 思考档位策略关（不补档、不改写客户端档位）")
	}
	up.UserAgent = cfg.Upstream.UserAgent
	up.ClientVersion = cfg.Upstream.ClientVersion
	up.CliVersion = cfg.Upstream.CliVersion
	up.ClientName = cfg.Upstream.ClientName
	// 设备令牌（上游 364e667..4ea2c16）：静态/文件或按号目录/intl 开关走
	// SetDeviceTokenConfig 热生效，内置 SDK 供给器配置走 ConfigureDeviceTokenFeeder
	// （默认关，sdk_dir 非空才拉起子进程，循环在 StartWorkBuddy 后台段启动）；
	// 保存时清文件热读缓存与推送快照，与上游 saveConfig 同口径。
	up.SetDeviceTokenConfig(cfg.Upstream.DeviceToken, cfg.Upstream.DeviceTokenFile, cfg.Upstream.DeviceTokenIntl)
	up.SetDeviceTokenMaxLen(cfg.Upstream.DeviceTokenMaxLen)
	up.ConfigureDeviceTokenFeeder(cfg.Upstream.DeviceTokenSDKDir, cfg.Upstream.DeviceTokenNode)
	up.InvalidateDeviceTokenCaches()
	up.PassthroughIP = cfg.Upstream.PassthroughIP
	up.GlobalEnabled = cfg.Global.Enabled
	up.ChatBaseGlobal = cfg.Global.ChatBase
	up.BillingBaseGlobal = cfg.Global.BillingBase
	// cn.chat_base 空值不覆盖（chatBase() 无空值回退，空串会打断 CN 上游）。
	if cfg.CN.ChatBase != "" {
		up.ChatBaseCN = cfg.CN.ChatBase
	}
	wbbridge.AuthSetGlobalEnabled(cfg.Global.Enabled)
}

// StartWorkBuddy 装配子系统。返回错误时调用方只记录日志并继续启动 afree-proxy，
// 保证现有 Cline/OpenCode 链路不受 WorkBuddy 配置故障影响。
func StartWorkBuddy() (*WorkbuddySubsystem, error) {
	stateFile := kit.ResolveDataPath(filepath.Join("workbuddy", "state.json"))
	dir := filepath.Dir(stateFile)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir workbuddy dir: %w", err)
	}
	authDir := filepath.Join(dir, "auths")
	if err := os.MkdirAll(authDir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir workbuddy auth dir: %w", err)
	}
	cfgPath := filepath.Join(dir, "config.json")

	cfg, err := EnsureWorkbuddyConfig(cfgPath, authDir, stateFile)
	if err != nil {
		return nil, err
	}
	// 面板认证由 afree-proxy 的 /admin/* 会话统一负责；WorkBuddy 自己的 api_key
	// 不参与鉴权，避免同一部署出现两套互不相干的密钥门。
	cfg.APIKey = ""
	cfg.AuthDir = authDir
	cfg.StateFile = stateFile
	cfg.Listen = ""

	wbbridge.AuthSetGlobalEnabled(cfg.Global.Enabled)
	wbbridge.UpSetModelCatalogPath(filepath.Join(dir, "model.json"))

	store := wbbridge.RedisNew(cfg.Upstash.URL, cfg.Upstash.Token)
	// 账号意志钩子必须在 AuthLoadDir（auth 文件解析）之前注册——解析完成时
	// AccountPrefProvider 回填内存意志（真身住 wkbd-config.json accountPrefs，
	// 2026-11-17 外置，auth 文件回归纯凭据）。
	wbbridge.SetAuthAccountPrefProvider(WkbdAccountPrefProvider)
	wbbridge.SetAuthAccountPrefObserver(WorkbuddyAccountPrefObserver)
	p := wbbridge.PoolNew(cfg.StateFile)
	p.SetStore(store)
	p.RestoreFromSnapshot()
	auths, err := wbbridge.AuthLoadDir(cfg.AuthDir)
	if err != nil {
		log.Printf("workbuddy: load auth dir %s: %v", cfg.AuthDir, err)
	}
	p.SyncToDir(auths)
	// 账号显示顺序回放（2026-11-21 顺序意志外置到 wkbd-config.json
	// displayOrder 段）：有自定义顺序时覆盖 RestoreFromSnapshot 带回的
	// state.json order（同步源 iStore 意志优先）；空 = 未记录 = 保持 vendor
	// 原序。首次升级时从 state.json order 播种一份进 wkbd-config，此后随
	// 配置同步面走，两环境不再各自漂移。
	replayWbDisplayOrder(p, stateFile)
	p.SetBreaker(cfg.Pool.BreakerThreshold, cfg.BreakerCooldownDur, cfg.BreakerCooldownMaxD)
	p.SetMaxInFlight(cfg.Pool.MaxInFlight)
	p.SetMaxInFlightGlobal(cfg.Pool.MaxInFlightGlobal)
	p.SetDegrade(cfg.Pool.DegradeThreshold, cfg.DegradeCooldownDur, cfg.DegradeCooldownMaxD)
	p.SetSoftRateMax(cfg.SoftRateMaxDur)
	p.SetCostExploreInterval(cfg.CostExploreIntervalDur)
	p.SetCreditFloor(cfg.Pool.CreditFloor)
	p.SetWeights(cfg.Pool.IdleWeightPerHour, cfg.Pool.IdleWeightMax)
	p.SetPreferExpiring(cfg.Pool.PreferExpiring, cfg.ExpiringSoonDur)
	p.SetExpiringFirst(cfg.Pool.ExpiringTodayFirst, cfg.Pool.ExpiringFirstDays)
	p.SetExpiringFirstPolicy(cfg.Pool.ExpiringFirstMinTotal, cfg.Pool.ExpiringFirstBypassSticky)
	_ = p.SetScheduling(cfg.Pool.Strategy, cfg.Pool.AccountOrder)
	// misakano 线新增：保留积分（normalize 保证非 nil 且 >=0）、账号优先级/占比
	//（issue #62）、保底倍率上限——与 SaveWorkbuddyConfig 热应用同键。
	p.SetReserveCredits(*cfg.Pool.ReserveCredits)
	p.SetReserveCreditsByRealm(cfg.Pool.ReserveCreditsByRealm) // 按域覆盖保留积分（issue #147）
	p.SetReserveCreditsByUID(cfg.Pool.ReserveCreditsByUID)     // 账号级覆盖保留积分（上游 #68，空表 = 不启用）
	p.SetReserveCreditsSoft(cfg.Pool.ReserveCreditsSoft)       // 保留积分软线：只停新会话（442d190，0 = 关闭）
	p.SetAccountPriority(cfg.Pool.AccountPriority)
	p.SetAccountShare(cfg.Pool.AccountShare)
	p.SetCreditFloorMaxRate(cfg.Pool.CreditFloorMaxRate)
	// 模型 24h 窗口已用百分比阈值（上游 833fee87 / #305）：上游下发 usage.quota
	// 的模型（免费/促销档）达到阈值即停该 (账号, 模型) 到窗口重置，不必先撞 6004。
	// 0 = 关闭（与旧版同行为）；面板保存热应用同键（workbuddy_config.go）。
	p.SetModelQuotaSkipPercent(cfg.Pool.ModelQuotaSkipPercent)
	// 窗口用量调度（上游 40d98f9 / issue #112）：按 (账号, 模型) 窗口消费 token
	// 反比降权打散热点；缺省 1h，"0" 关停。热路径同键。
	p.SetBalanceWindow(cfg.BalanceWindowDur)
	// 每账号每日积分预算（上游 PR #364，pool.daily_credit_limit，默认关）：
	// 当日实扣跨模型求和达阈值即停选号，次日（CST）自动恢复。热路径同键。
	p.SetDailyCreditLimit(cfg.Pool.DailyCreditLimit)
	// 每账号出站最小间隔节拍（上游 PR #348，默认关）：同一账号两次出站的
	// 最小间隔 + 抖动 + 单次排队上限。热路径同键。
	p.SetDispatchGate(cfg.MinDispatchIntervalDur, cfg.MinDispatchJitterDur, cfg.DispatchMaxWaitDur)

	up := wbbridge.UpNew()
	// 出站节拍钩子（上游 PR #348）：BeforeDispatch 在 vendor do() 的每个账号
	// 出站点调用，上游默认 nil = 不节流，必须由装配层注入才生效（2026-12-12
	// 审计：此前 SetDispatchGate 只写参数、钩子从未接线，面板三项是死配置）。
	// 参数快照由 DispatchWait 每次读取，SetDispatchGate 热改即时生效。
	up.BeforeDispatch = p.DispatchWait
	applyWorkbuddyUpstream(up, cfg)
	// client_platform（上游 6557831 实验性 Linux 身份，仅 CN）：请求路径无锁读
	// up.ClientPlatform，只在启动装配期写一次，面板改动列重启清单（与上游
	// restartRequiredFields 同口径），不进 applyWorkbuddyUpstream 热路径。
	up.ClientPlatform = cfg.Upstream.ClientPlatform
	// 3D 临时云凭证（上游 configureThreeDCredentials 同款）：手工表优先，自动签发兜底；
	// 自动开关只在启动时装配，面板改 three_d_auto_token 需重启（热替换见 SaveWorkbuddyConfig）。
	{
		static3D := wbbridge.NewStaticThreeDCredentials(cfg.Features.ThreeDTempTokens)
		if cfg.Features.ThreeDAutoToken {
			up.ThreeDCredential = wbbridge.NewAutoThreeDCredentials(up.FetchClientTempKey, static3D)
		} else {
			up.ThreeDCredential = static3D
		}
		if static3D.Empty() && cfg.Features.ThreeDEnabled {
			if cfg.Features.ThreeDAutoToken {
				log.Printf("[3d] 已开启 features.three_d_enabled：临时凭证将用账号 access token 自动签发（features.three_d_auto_token=true）")
			} else {
				log.Printf("[3d] 已开启 features.three_d_enabled，但没有配置 features.three_d_temp_tokens 且自动签发已关闭；3D 请求会回 503 three_d_credential_missing")
			}
		}
	}
	// cn.chat_base 国内版 base 覆盖（上游 7c30d43）：空 = 回落内置默认
	// copilot.tencent.com。海外出口被该域 TLS 复位时可改 www.workbuddy.cn。
	// 仅在显式非空时覆盖：vendored chatBase() **没有空值回退**（只有 globalChatBase 有），
	// 内置默认 copilot.tencent.com 由 wbbridge.UpNew() 写入 Client.ChatBaseCN，空串覆盖会让
	// CN 模型目录与对话全部报 "unsupported protocol scheme \"\""（2026-10-22 部署实测）。
	if cfg.CN.ChatBase != "" {
		up.ChatBaseCN = cfg.CN.ChatBase
	}
	// cn.billing_base 国内 billing/growth 上游 base 覆盖（上游 9ca34c2，5.9.3
	// 客户端默认 www.workbuddy.cn）：与 cn.chat_base 同口径——vendored
	// billingBase() 对 CN **没有空值回退**，仅在显式非空时覆盖，退回旧域
	// codebuddy.cn 时手工填该键。
	if cfg.CN.BillingBase != "" {
		up.BillingBaseCN = cfg.CN.BillingBase
	}
	// cn.billing_fallback 主域 401 时的备用 billing 主机序列（上游 PR #360）：
	// 默认空 = 不换域（把 token 发到另一台官方主机须运维显式决定）；显式指定了
	// billing_base（自建/反代）时关掉换域（上游 applyCNChatBase 同款语义）。
	if len(cfg.CN.BillingFallback) > 0 {
		up.BillingFallbackCN = cfg.CN.BillingFallback
	}
	if cfg.CN.BillingBase != "" {
		up.BillingFallbackCN = nil
	}
	// dns_servers / WB2A_DNS（上游 eacee47）：仅作用于 WorkBuddy 出站解析。
	// 不动 http.DefaultTransport——afree 多平台共进程，改全局会波及其他平台出站。
	if len(cfg.DNSServers) > 0 {
		up.SetDNSDialer(wbbridge.UpNewDNSDialer(cfg.DNSServers))
		log.Printf("workbuddy: DNS 出站解析用 %v", cfg.DNSServers)
	}
	up.BillingBaseGlobal = cfg.Global.BillingBase
	up.ProxyFor = WorkbuddyProxyFor
	// kit 全局开关进 vendor 的两个判据点改钩子注入（vendor 树零外部依赖，
	// 独立 module 化前置）：UNABLE_FORCE 全冷却兜底放行 / ONLY_ROUTER 维护
	// 任务禁用。nil = 上游语义（默认拒绝兜底 / 允许补跑）。
	wbbridge.SetPoolUnableForce(kit.UnableForce)
	wbbridge.SetServerOnlyRouter(func() bool { return kit.OnlyRouter() || exclusive.IsHidden("workbuddy") })
	// 请求日志的「账号/Key」「代理」两列：vendor 选号后把命中的账号与
	// 实际出口回报，网关侧据此填日志槽位（workerbuddyObserveAccount）。
	up.ObserveAccount = WorkbuddyObserveAccount
	// 出口成败观测（代理在线率统计）：WB 路径的拨号在 vendor 树内完成，成败
	// 只能靠这个钩子透出。直连出口与 ctx 取消由钩子/filter 各自忽略。
	up.ObserveProxy = func(u string, ok bool, e error, ms int64) {
		exitpool.RecordProxyOutcome(exitpool.KindWb, u, ok, e, ms)
	}
	// 积分保底的「收费」兜底判据：接上游模型目录的积分倍率表。本地实测台账无
	// 观测时用它判收费；倍率表由探测下发，闭包每次调用读实时快照。
	p.SetModelRateOf(up.ModelRate)
	// 模型 exclusive 闸（上游 7a48d72）：目录 modelTiers accessMode=exclusive 且账号
	// 付费状态已知为免费时事前不派单。付费状态由 billing summary 自动记录
	// （NotePaidUser），两项注入任缺其一闸门即关闭（缺数据宁放行不误杀）。
	p.SetExclusiveModels(up.ModelExclusive, up.PaidUser)

	var sess *wbbridge.SessionRouter
	if cfg.SessionSticky.Enabled {
		sess = wbbridge.SessionNew(wbbridge.SessionConfig{
			TTL:        cfg.SessionTTL,
			GCInterval: cfg.SessionGCInterval,
			Store:      store,
			Available:  p.AvailableUIDs,
			AvailableForModel: func(model string) []string {
				realm, bare := wbbridge.ServerResolveModel(model)
				return p.WeightedAvailableUIDsForModelRealm(bare, realm)
			},
		})
		sess.LoadFromStore()
		sess.StartGC()
	}
	stickyCount := func() int {
		if sess != nil {
			return sess.Count()
		}
		return 0
	}

	// quotascan/taskhist 装配（2026-12-07 审计，上游 cmd/server/main.go 形态）：
	// 扫描默认关（opt-in，真计费请求）；任务历史恒开（一行一次真实尝试落盘）。
	var quotaScan *wbbridge.QuotascanRecorder
	if cfg.Pool.QuotaScanEnabled {
		quotaScan = wbbridge.QuotascanOpen(filepath.Join(dir, "quota_scan.json"))
	}
	taskHist := wbbridge.TaskhistOpen(filepath.Join(dir, "task-history"),
		wbbridge.TaskhistDefaultDays, wbbridge.TaskhistDefaultMaxLines)

	// 余额趋势 / 积分历史（上游 cmd/server/main.go 同款装配）：只服务原版面板
	// /admin/workbuddy/ 的两个视图与 API。afree 自己的面板不展示这两块 UI
	// （2026-12-06 决策），但原版入口要与上游一致、能正常用——不装配会让
	// /panel/api/balance_history、/panel/api/credit_history 恒 501。
	bal := wbbridge.BalanceNew(filepath.Join(dir, "balance_history.json"))
	bal.Start()
	creditHist := wbbridge.CredithistNew(filepath.Join(dir, "credit-history.json"), 2000)
	up.SetCreditObserver(creditHist.Observe)

	sch := wbbridge.SchedNew(wbbridge.SchedConfig{
		Pool:               p,
		Upstream:           up,
		CheckinHours:       cfg.Schedule.CheckinHours,
		TravelHours:        cfg.Schedule.TravelHours,
		ActivityHours:      cfg.Schedule.ActivityHours,
		KeepaliveHours:     cfg.Schedule.KeepaliveHours,
		GrowthHours:        cfg.Schedule.GrowthHours,
		ExpiringSoonWindow: cfg.ExpiringSoonDur,
		CheckinDisabled:    !cfg.Schedule.CheckinEnabled,
		TravelDisabled:     !cfg.Schedule.TravelEnabled,
		ActivityDisabled:   !cfg.Schedule.ActivityEnabled,
		// 国际版「网页通道」每日活跃腿（上游 issue #111）：缺省关，显式 true 才跑。
		WebActivityDisabled: !cfg.Schedule.WebActivityEnabled,
		KeepaliveDisabled:   !cfg.Schedule.KeepaliveEnabled,
		GrowthDisabled:      !cfg.Schedule.GrowthEnabled,
		// 保号类四任务是否覆盖禁用账号（缺省 false = 禁用即跳过，与源项目同口径）。
		IncludeDisabledInTasks: cfg.Schedule.IncludeDisabledInTasks,
		// 任务历史（PR #326）：一行一次真实尝试，调度器统一落账。
		Tasks: taskHist,
		// 余额采样（上游 balance.Recorder）：余额刷新后顺手记一点，供原版面板
		// 的「余额趋势」视图；与 usage（流量）刻意分开。
		Balance: bal,
		// 主动配额扫描（PR #323）：nil = 关闭；批量上限透传配置。
		QuotaScan:      quotaScan,
		QuotaScanBatch: cfg.Pool.QuotaScanBatch,
		// 积分到期提醒去重记账（上游 PR #361）：与 state.json 同目录，重启不重发。
		CreditReminderFile: filepath.Join(filepath.Dir(stateFile), "credit-reminders.json"),
	})
	if quotaScan != nil {
		sch.SetQuotaScanParams(
			time.Duration(cfg.Pool.QuotaScanIntervalMinutes)*time.Minute,
			cfg.Pool.QuotaScanBatch, cfg.Pool.QuotaScanMaxFails)
	}

	allowedModels, allowlistEnabled := wbbridge.LivecfgNormalizeAllowedModels(cfg.Models.Allowed)
	live := wbbridge.LivecfgNew(wbbridge.LivecfgSnapshot{
		APIKey:                "",
		SoftCooldown:          cfg.SoftRateDur,
		SanitizeFingerprints:  cfg.Features.SanitizeBlacklistFingerprints,
		RecordClientInfo:      cfg.Logging.RequestClientInfo,
		RecordContext:         cfg.Logging.RequestArchiveContext,
		ModelRateFilterCN:     cfg.Pool.ModelRateFilterCN,
		ModelRateFilterGlobal: cfg.Pool.ModelRateFilterGlobal,
		HiddenModels:          wbbridge.LivecfgNormalizeHiddenModels(cfg.Models.Hidden),
		// models.allowed 白名单（上游 issue #68，37b3f4c）：与 Hidden 对称的热字段。
		AllowedModels:    allowedModels,
		AllowlistEnabled: allowlistEnabled,
		// misakano 线新增热字段：模型名映射与 6004 降级路由表（见 wbbridge.LivecfgSnapshot）。
		ModelAliases:  wbbridge.LivecfgNormalizeModelAliases(cfg.Models.Aliases),
		ModelFallback: cfg.Pool.ModelFallback,
		// 思考档位策略镜像（上游 thinking 节）：模型页的「网关档位」列据此
		// 显示当前生效值，缺了这几项面板一律显示「策略关闭」。
		ThinkingEnabled:        cfg.Thinking.Enabled,
		ThinkingDefaultEffort:  cfg.Thinking.DefaultEffort,
		ThinkingClientPriority: cfg.Thinking.ClientPriority,
		ThinkingOverrideScope:  cfg.Thinking.OverrideScope,
		ThinkingModelDefaults:  cfg.Thinking.ModelDefaults,
		// 入站 IP 黑名单（上游 #244）：vendor handler.ipBlocked 走 loadLive()
		// 读本快照——装配点漏填即保存/启动后黑名单静默清零（Thinking 五镜像同款事故）。
		IPBlacklist: wbbridge.LivecfgNormalizeIPBlacklist(cfg.Security.IPBlacklist),
		// 裸名域偏好（上游 issue #320，models.bare_realm 三档）：vendor
		// bareRealmRoute 走 loadLive().BareRealm——漏填则面板设置静默失效
		//（2026-12-07 审计：cn/global/auto 下拉会保存但恒按 cn 路由）。
		BareRealm: cfg.Models.BareRealm,
		// 统计层模型别名归并（上游 models.merge_aliases_in_usage，默认关）：
		// 聚合时才读快照，开关与 aliases 改动都热生效。漏填=面板开关静默失效。
		MergeAliasesInUsage: cfg.Models.MergeAliasesInUsage,
		// 模型路由表（上游 PR #350，models.routes）：顺序即优先级，只作用于裸名请求；
		// 漏填 = 路由表恒为空（面板配置静默失效）。热更新同键（workbuddy_config.go）。
		ModelRoutes: cfg.Models.Routes,
		// 实验特性七开关（2026-12-13 审计补装配）：此前 afree 两处快照均未填，
		// 面板保存恒不生效（Embeddings/TTS/ASR/水印/3D 恒回 403、narration 救援
		// 恒开、login_bind_proxy 恒绑）。注意两取反字段的零值语义见 livecfg：
		// NarrationOff = !narration_enabled、LoginBindOff = !login_bind_proxy。
		EmbeddingsEnabled:     cfg.Features.EmbeddingsEnabled,
		WatermarkStripEnabled: cfg.Features.WatermarkStripEnabled,
		TTSEnabled:            cfg.Features.TTSEnabled,
		ASREnabled:            cfg.Features.ASREnabled,
		NarrationOff:          !cfg.Features.NarrationEnabled,
		WebSearchOff:          !cfg.Features.HostedWebSearchEnabled,
		ToolOnlyOff:           !cfg.Features.ToolOnlyEnabled,
		LoginBindOff:          !cfg.Features.LoginBindProxy,
		ThreeDEnabled:         cfg.Features.ThreeDEnabled,
		// SessionTuning 热配置（上游 PR #430 同步接线）：Tuner 每轮经 Settings 闭包读快照，
		// 面板保存即生效；漏填 = 智能 TTL 与手动 per-model TTL 静默失效。
		SessionTuning: wbbridge.LivecfgSessionTuning{
			SmartTTL:               cfg.SessionSticky.SmartTTL,
			GlobalTTL:              cfg.SessionTTL,
			ModelTTL:               cfg.SessionModelTTL,
			AutoInterval:           cfg.SessionAutoInterval,
			EvalInterval:           cfg.SessionEvalInterval,
			SampleWindow:           cfg.SessionSampleWindow,
			MinSamples:             cfg.SessionSticky.MinSamples,
			ChangeThresholdPercent: cfg.SessionSticky.ChangeThresholdPercent,
		},
	})
	// 用量台账落 wkbd-state.json（2026-11-17 配置重组：afree 自有状态迁出
	// vendor 子目录 workbuddy/usage.json 到 data 根，与 trae2api/tokens.json 同（README 曾误记 trae-state.json，2026-11-27 勘误）
	// 命名铁律——afree 层状态不落 vendor 目录）。
	rec := wbbridge.UsageNew(kit.ResolveDataPath("wkbd-state.json"))
	rec.Start()
	// 统计层模型别名归并（上游 models.merge_aliases_in_usage，默认关）：聚合时
	// 才读快照，开关与 aliases 的改动都热生效。只做一跳——A→B、B→C 时报表
	// 显示 B（别名表本身一跳语义，不做传递闭包，免得报表链路与路由链路口径分叉）。
	rec.SetAliasMerge(func(realm, model string) string {
		s := live.Load()
		if !s.MergeAliasesInUsage || s.ModelAliases == nil {
			return ""
		}
		k := strings.ToLower(strings.TrimSpace(model))
		dst, ok := s.ModelAliases[realm+":"+k]
		if !ok {
			if dst, ok = s.ModelAliases[k]; !ok {
				return ""
			}
		}
		_, bare := wbbridge.UpstreamSplitRealmPrefix(dst)
		return bare
	})

	// 请求指标与脱敏 JSONL 归档（落 state.json 同级 request-logs/）。开关关闭时
	// 仍保留内存指标（面板摘要可用），只是不落盘；归档配置改动需重启生效。
	requestLog := wbbridge.ReqlogNew(wbbridge.ReqlogConfig{
		Dir:           filepath.Join(dir, "request-logs"),
		Enabled:       cfg.Logging.RequestArchiveEnabled,
		RetentionDays: cfg.Logging.RequestRetentionDays,
		MaxBytes:      int64(cfg.Logging.RequestArchiveMaxMB) << 20,
	})
	if cfg.Logging.RequestArchiveEnabled {
		log.Printf("[reqlog] 请求指标已启用;JSONL 归档 %s (保留 %d 天, 上限 %d MiB)",
			filepath.Join(dir, "request-logs"), cfg.Logging.RequestRetentionDays, cfg.Logging.RequestArchiveMaxMB)
	}

	// 模型缓存时间统计（上游 PR #430）：从请求事件推断每模型前缀缓存存活时长，
	// 给出会话粘性 TTL 建议；smart_ttl 开启时自动应用。Settings 闭包读 live 快照
	// （SessionTuning 已在启动/热更新两处快照装配），面板保存即热生效。
	cacheStatsTuner := wbbridge.CachestatNew(wbbridge.CachestatConfig{
		Path: filepath.Join(dir, "cache-stats.json"),
		Settings: func() wbbridge.CachestatSettings {
			st := live.Load().SessionTuning
			return wbbridge.CachestatSettings{
				SmartTTL:               st.SmartTTL,
				GlobalTTL:              st.GlobalTTL,
				ModelTTL:               st.ModelTTL,
				AutoInterval:           st.AutoInterval,
				EvalInterval:           st.EvalInterval,
				SampleWindow:           st.SampleWindow,
				MinSamples:             st.MinSamples,
				ChangeThresholdPercent: st.ChangeThresholdPercent,
			}
		},
	})
	requestLog.SetObserver(cacheStatsTuner.Observe)
	if sess != nil {
		sess.SetTTLFor(cacheStatsTuner.TTLFor)
	}
	cacheStatsTuner.Start()
	log.Printf("[cachestat] 模型缓存时间统计已启用: %s（智能设定会话粘性=%v）",
		filepath.Join(dir, "cache-stats.json"), cfg.SessionSticky.SmartTTL)

	redisMode := "noop"
	if _, ok := store.(wbbridge.RedisNoop); !ok {
		redisMode = "upstash"
	}
	// gwRef/pnRef 在创建后回填（SaveConfig 闭包定义早于 h/pn 声明完成，Go 闭包
	// 要求变量先声明）；SaveWorkbuddyConfig 里 gw/pn 为 nil 时跳过对应热应用段。
	var gwRef *wbbridge.Handler
	var pnRef *wbbridge.Panel
	modelLimits := newModelLimitsTracker(p, up, rec, live, stateFile)
	pn := wbbridge.PanelNew(wbbridge.PanelConfig{
		Pool:        p,
		Usage:       rec,
		Upstream:    up,
		Scheduler:   sch,
		RequestLog:  requestLog,
		AuthDir:     cfg.AuthDir,
		APIKey:      "",
		RedisMode:   redisMode,
		StickyCount: stickyCount,
		// 成长任务排程总闸（上游 cmd/server/main.go 同款装配）：缺了它
		// RunGrowthQueueNow 恒被"成长任务未启用"死闸吃掉，任务中心的
		// 待办扫描/自动 accept/动作/领奖排程轮全部静默空转（2026-12-06 审计 W1）。
		AutoTasksEnabled: sch.GrowthEnabled,
		// 任务历史/额度扫描面板视图（上游 PR #323/#326 配套）。
		Tasks:     taskHist,
		QuotaScan: quotaScan,
		// 余额趋势 / 积分历史（原版面板视图需要；afree 自己的面板不展示）。
		Balance:       bal,
		CreditHistory: creditHist,
		RunQuotaScan: func() int {
			return sch.RunQuotaScanOnce(context.Background())
		},
		QuotaScanEnabled:         func() bool { return quotaScan != nil },
		QuotaScanIntervalMinutes: cfg.Pool.QuotaScanIntervalMinutes,
		QuotaScanBatch:           cfg.Pool.QuotaScanBatch,
		Version:                  WorkbuddyVersion,
		// 上游新增的 panel.poll_interval_sec（前端自动刷新间隔；0 = 缺省 5s，
		// 负值 = 关闭自动刷新）。panel.Config 是构造期静态值，与上游独立部署
		// 同语义：改动在重启后生效。
		PollIntervalSec: cfg.Panel.PollIntervalSec,
		Live:            live,
		// 面板「立即解除」11140 风控连坐暂停（上游 2026-12-09）：gate 在
		// server.Handler 里，面板只拿闭包；h 在 PanelNew 之后构造，走 gwRef。
		// 不填 = 面板按钮 501（可见但无效的控件，违反死配置判据）。
		ReleaseRestriction: func() map[string]string {
			if gwRef == nil {
				return nil
			}
			return gwRef.ReleaseRestriction()
		},
		// 模型限流映射 tracker（上游 PR #300，与网关共用同一实例）。
		ModelLimits: modelLimits,
		// 模型降级路由表（上游 cmd/server/main.go 同款装配，2026-12-06 审计 W3）：
		// 缺了它 overview 的 model_fallback 恒 null，限流页"⤳ 已路由至 X"
		// 标注不出现。tracker 的 Deps.Fallback 已接，此处补 overview 回显环。
		ModelFallback: func() map[string]string { return live.Load().ModelFallback },
		ProbeFile:     filepath.Join(dir, "output_probes.json"),
		// 错误汇总「确认」状态（服务端持久化，上游 main.go 同款落点）。
		ErrorAckFile: filepath.Join(dir, "panel-error-acks.json"),
		// 模型缓存时间统计快照（上游 PR #430）：未接线时端点恒 501。
		CacheStats: func() any { return cacheStatsTuner.Snapshot() },
		ConfigPath: cfgPath,
		LoadConfig: func() (any, error) {
			c, err := EnsureWorkbuddyConfig(cfgPath, authDir, stateFile)
			if err != nil {
				return nil, err
			}
			c.APIKey = ""
			c.AuthDir = authDir
			c.StateFile = stateFile
			c.Listen = ""
			return c, nil
		},
		SaveConfig: func(raw []byte) ([]string, error) {
			return SaveWorkbuddyConfig(cfgPath, raw, live, p, up, sch, gwRef, pnRef, authDir, stateFile)
		},
	})
	pnRef = pn
	sch.SetGrowthRunner(pn.RunGrowthQueueNow)
	// 补领清扫（misakano 新增）：分钟级周期，只 accept 待接受的、只 claim 已
	// 达标未领的；执行体在面板，间隔由 config schedule.task_sweep_* 控制。
	sch.SetSweepRunner(pn.RunTaskSweepNow)
	pn.SetGrowthConcurrency(cfg.Schedule.GrowthConcurrency)
	// 面板「刷新模型」同时失效 /v1/models 的动态目录缓存（单向依赖：
	// 装配层把 server 侧失效函数注入 panel）。
	wbbridge.PanelSetModelsCacheInvalidator(wbbridge.ServerInvalidateModelsCache)

	h := wbbridge.ServerNewHandler(wbbridge.ServerConfig{
		Pool:         p,
		Upstream:     up,
		APIKey:       "",
		Session:      sess,
		StickyCount:  stickyCount,
		RedisMode:    redisMode,
		SoftCooldown: cfg.SoftRateDur,
		Panel:        nil,
		Live:         live,
		Usage:        rec,
		RequestLog:   requestLog,
		// 模型限流映射 tracker：本地强制（选号前判定）与 6004 降级链都走它
		//（nil = 未启用）。与 Panel 共用同一实例。
		ModelLimits: modelLimits,
		PromptMode:  cfg.Prompt.Mode,
		PromptText:  cfg.PromptText,
		// 来源记录开关经 livecfg 热生效；此处同时填静态字段，供 Live 为 nil 的
		// 裸用/测试路径拿到同一缺省值。
		RecordClientInfo: cfg.Logging.RequestClientInfo,
		RecordContext:    cfg.Logging.RequestArchiveContext,
		GlobalEnabled:    cfg.Global.Enabled,
		// 模型黑名单原始条目（config models.hidden）；运行期以 livecfg 快照为准
		//（热生效），此处供 Live 为 nil 的裸用/测试路径。
		ModelsHidden:  cfg.Models.Hidden,
		ModelsAliases: cfg.Models.Aliases,
		// 倍率筛选同样双填（2026-11-07 分域）：Live 热改优先，静态字段兜底（同款理由）。
		ModelRateFilterCN:     cfg.Pool.ModelRateFilterCN,
		ModelRateFilterGlobal: cfg.Pool.ModelRateFilterGlobal,
		// /metrics 端点开关（缺省关）：注册在装配期，改动需重启。
		MetricsEnabled: cfg.Metrics.Enabled,
		// 预算三闸（issue #229）初始值：SaveWorkbuddyConfig 后续热改。
		BudgetLimit:      cfg.Budget.DailyCreditLimit,
		BurstCreditLimit: cfg.Budget.BurstCreditLimit,
		CacheLowRate:     cfg.Budget.CacheLowRate,
		// 11140 风控连坐的全池暂停时长（upstream.restriction_hold_seconds，
		// 缺省 1800s；0 = 关闭该闸）。此前漏填 → 该保护在 afree 恒不生效，
		// 面板设置成死配置（2026-12-09 连同「一键解除」端点一并接线）。
		RestrictionHold: time.Duration(cfg.Upstream.RestrictionHoldSeconds) * time.Second,
		// 伪流式（上游 PR #359，server.pseudo_stream，默认关）：装配期读取，
		// 改动需重启——面板不暴露开关（本仓无该配置面，键只走手写 JSON）。
		PseudoStream: cfg.Server.PseudoStream,
		// 3D 静态回退（Live 非 nil 时快照优先，同 Watermark 口径）：漏填则 Live 为 nil 的裸用路径恒关。
		ThreeDEnabled: cfg.Features.ThreeDEnabled,
		// 大请求体图片整形（上游 2.3.x shape.ts）：上游由 cmd/server 调
		// ShapeOptionsFromEnv 装配，afree 无该入口（2026-12-12 审计：此前
		// 恒零值 = 整形永不生效）。默认关（未设 WB2A_SHAPE_MAX_BYTES）。
		Shape: wbbridge.ShapeOptionsFromEnv(),
	})
	gwRef = h

	ctx, cancel := context.WithCancel(context.Background())
	bg := &sync.WaitGroup{}
	// ONLY_ROUTER=true（2026-10-28 用户定）：仅会话路由——签到/保活/余额巡检/
	// 补领清扫等维护任务一律不启动，面板调度开关被强制覆盖；token 续期、
	// 积分倍率预热等请求路径支撑保留。
	// BACKUP_NODE=true 且本平台在独享列表：备用实例上完全不存在，零上游调用。
	hidden := exclusive.IsHidden("workbuddy")
	if kit.OnlyRouter() || hidden {
		if hidden {
			log.Printf("[backup-node] workbuddy hidden on backup node: maintenance/upstream warmup disabled")
		} else {
			log.Printf("[only-router] ONLY_ROUTER=true: workbuddy 签到/保活/余额巡检等维护任务已禁用（仅会话路由）")
		}
	} else {
		bg.Add(1)
		go func() { defer bg.Done(); sch.Run(ctx) }()
		sch.StartBalanceRefresh(ctx, cfg.BalanceRefreshInterval)
		// 补领清扫周期启动（task_sweep_enabled=false 时 interval<=0，函数内部不启动）。
		sch.StartTaskSweep(ctx, cfg.TaskSweepInterval)
	}
	// 启动即预热模型积分倍率表（供积分保底的目录兜底判定）：倍率只在
	// FetchModels/FetchGlobalModelInfos 成功时填充且均为懒触发，重启后的空窗期
	// 里 ModelRate 恒为空串，触底号会被当成「收费未知」放行并打穿。异步执行，
	// 失败仅记日志。备用实例隐藏平台时不预热（零上游调用）。
	if !hidden {
		bg.Add(1)
		go func() { defer bg.Done(); WarmModelRates(ctx, up, p) }()
		// 内置设备令牌供给器循环（上游 4ea2c16）：sdk_dir 未配置时 tick 为空转，
		// 热改配置后下一 tick 即生效；ONLY_ROUTER 仍服务请求故照常启动，
		// 独享隐藏平台零上游调用不启动。随 ctx 取消、bg join。
		bg.Add(1)
		go func() { defer bg.Done(); up.RunDeviceTokenFeeder(ctx) }()
	}
	Host.AttachLogSink(pn.Logs())

	sub := &WorkbuddySubsystem{
		CfgPath:         cfgPath,
		Dir:             dir,
		Cfg:             cfg,
		Pool:            p,
		Upstream:        up,
		Scheduler:       sch,
		Panel:           pn,
		Server:          h,
		Usage:           rec,
		RequestLog:      requestLog,
		Session:         sess,
		Live:            live,
		Store:           store,
		Balance:         bal,
		TaskHist:        taskHist,
		QuotaScan:       quotaScan,
		CacheStatsTuner: cacheStatsTuner,
		Cancel:          cancel,
		Bg:              bg,
		// 模型限流映射 tracker 与其落盘路径（备份段读）。
		ModelLimits:     modelLimits,
		ModelLimitsPath: modelLimitsPath(stateFile),
		// 与面板 SaveConfig 同源闭包：权重优化写入 account_share 复用同一条
		// 落盘+热更新链（SaveWorkbuddyConfig），两处保存口径不会漂移。
		SaveConfig: func(raw []byte) ([]string, error) {
			return SaveWorkbuddyConfig(cfgPath, raw, live, p, up, sch, gwRef, pnRef, authDir, stateFile)
		},
	}
	// 权重优化调度热值初值（住 wkbd-config.json shareOptimize 段，2026-11-17
	// 迁出 vendor config 的 schedule.share_optimize_* 补丁键）+ worker 启动
	// （随 ctx 取消，与 subsystem 同生命周期）。
	if so := WkbdConfigShareOptimize(); so != nil {
		sub.ShareOptimizeSched.Store(&WbShareSched{Enabled: so.Enabled, Cron: so.Cron})
	}
	if !hidden && !kit.OnlyRouter() && Host.StartShareOptimizeLoop != nil {
		bg.Add(1)
		go func() { defer bg.Done(); Host.StartShareOptimizeLoop(ctx) }()
	}
	log.Printf("WorkBuddy subsystem ready: accounts=%d auth_dir=%s", len(auths), cfg.AuthDir)
	return sub, nil
}

// WkbdAccountPrefProvider 账号意志回填钩子（vendor auth 解析完成时回调）：
// 从 wkbd-config.json accountPrefs 取该 UID 的反代/账号开关与昵称锁。
func WkbdAccountPrefProvider(uid string) (poolEnabled, accountEnabled *bool, nicknameLocked bool) {
	return WkbdConfigAccountPref(uid)
}

// WorkbuddyAccountPrefObserver 账号意志变更通知（vendor auth 三 setter 锁外
// 异步回调）：从池里取当前内存值落 wkbd-config.json accountPrefs——回调发生
// 时内存已改、凭据文件已落（SaveAtomic），这里只补意志持久化。
func WorkbuddyAccountPrefObserver(uid string) {
	if WorkbuddySub == nil || WorkbuddySub.Pool == nil {
		return
	}
	a := WorkbuddySub.Pool.AuthByUID(uid)
	if a == nil {
		return
	}
	poolEnabled := a.PoolEnabled()
	accountEnabled := a.AccountEnabled()
	locked := a.NicknameLocked()
	WkbdSetAccountPref(uid, &poolEnabled, &accountEnabled, locked)
}

// EnsureWorkbuddyConfig 首次运行时写一份默认配置；已存在时按源项目规则加载。
func EnsureWorkbuddyConfig(path, authDir, stateFile string) (*wbbridge.WBConfig, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		c := wbbridge.ConfigDefault()
		c.APIKey = ""
		c.Listen = ""
		c.AuthDir = authDir
		c.StateFile = stateFile
		raw, merr := json.MarshalIndent(c, "", "  ")
		if merr != nil {
			return nil, fmt.Errorf("marshal workbuddy default config: %w", merr)
		}
		if werr := kit.AtomicWriteFileErr(path, raw); werr != nil {
			return nil, fmt.Errorf("write workbuddy default config: %w", werr)
		}
	}
	cfg, err := wbbridge.ConfigLoad(path)
	if err != nil {
		return nil, fmt.Errorf("load workbuddy config %s: %w", path, err)
	}
	return cfg, nil
}
func (w *WorkbuddySubsystem) Stop() {
	if w == nil {
		return
	}
	w.Mu.Lock()
	if w.Stopped {
		w.Mu.Unlock()
		return
	}
	w.Stopped = true
	w.Mu.Unlock()

	if w.Cancel != nil {
		w.Cancel()
	}
	// 等后台循环退出（最多 5s，避免在途网络/写盘把 Stop 永久挂住），再关资源。
	// 真 join：ctx 已取消，后台循环应快速收尾；等待窗口 5s 兜底防在途网络永久挂住。
	// 超时只记日志后继续关池（与旧行为同语义），但正常路径是等到协程真正退出。
	joinCtx, joinCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer joinCancel()
	if w.Bg != nil {
		done := make(chan struct{})
		go func() { w.Bg.Wait(); close(done) }()
		select {
		case <-done:
		case <-joinCtx.Done():
			log.Printf("workbuddy: Stop wait background loops timeout (5s)")
		}
	}
	if w.Scheduler != nil && !w.Scheduler.WaitBackgroundCtx(joinCtx) {
		log.Printf("workbuddy: Stop wait scheduler loops timeout (5s)")
	}
	if w.Upstream != nil {
		w.Upstream.CloseIdleConnections()
	}
	if w.Pool != nil {
		w.Pool.Flush()
		w.Pool.Close()
	}
	if w.Session != nil {
		w.Session.StopGC()
	}
	if w.Usage != nil {
		w.Usage.Stop()
	}
	if w.CacheStatsTuner != nil {
		w.CacheStatsTuner.Stop()
	}
	if w.RequestLog != nil {
		w.RequestLog.Close()
	}
	// 原版面板观测记录器（2026-12-10 审计）：余额采样 goroutine / 任务历史
	// 与额度扫描的缓冲写盘必须随子系统停止，否则隐藏平台后仍在写本地文件。
	if w.Balance != nil {
		w.Balance.Stop()
	}
	if w.TaskHist != nil {
		_ = w.TaskHist.Close()
	}
	if w.QuotaScan != nil {
		w.QuotaScan.Close()
	}
	if w.Store != nil {
		_ = w.Store.Close()
	}
}

// WorkBuddy 网关前缀（v2）：wbcn: → CN 域、wbgb: → global 域。
// 对应源项目 vendor 树内部的 cn:/global: realm 前缀 —— vendor 是同步上游的
// 代码，手改会被 re-vendor 冲掉，因此在 afree 隔离层做双向翻译：
//   - 出站（/v1/models 列表、日志分类）：vendor 的 cn:/global: → wbcn:/wbgb:；
//   - 入站（请求路由、combo target 校验）：wbcn:/wbgb: → vendor 的 cn:/global:。
//
// 旧的 cn:/global: 前缀同样接受（存量 IDE 配置与 combo target 不破坏）。
const (
	WbRealmPrefixCN     = "wbcn:"
	WbRealmPrefixGlobal = "wbgb:"
	// VendorRealmPrefixCN / VendorRealmPrefixGlobal 是源项目协议前缀，
	// 仅在翻译边界出现。
	VendorRealmPrefixCN     = "cn:"
	VendorRealmPrefixGlobal = "global:"
)

// WbRealmToVendor 把网关前缀翻译成 vendor realm 前缀（入站方向）。
// 无前缀（旧裸名按 vendor 语义 = cn 域）原样返回，由 vendor resolveModel 处理。
func WbRealmToVendor(model string) string {
	switch {
	case strings.HasPrefix(model, WbRealmPrefixCN):
		return VendorRealmPrefixCN + strings.TrimPrefix(model, WbRealmPrefixCN)
	case strings.HasPrefix(model, WbRealmPrefixGlobal):
		return VendorRealmPrefixGlobal + strings.TrimPrefix(model, WbRealmPrefixGlobal)
	}
	return model
}

// WbVendorToRealm 把 vendor realm 前缀翻译成网关前缀（出站方向）。
func WbVendorToRealm(model string) string {
	switch {
	case strings.HasPrefix(model, VendorRealmPrefixCN):
		return WbRealmPrefixCN + strings.TrimPrefix(model, VendorRealmPrefixCN)
	case strings.HasPrefix(model, VendorRealmPrefixGlobal):
		return WbRealmPrefixGlobal + strings.TrimPrefix(model, VendorRealmPrefixGlobal)
	}
	return model
}

// IsWorkBuddyModel 判定网关前缀形态：wbcn:/wbgb:（新）或 vendor 的 cn:/global:
// （旧，兼容）。裸模型名继续走 Cline/OpenCode，避免与上游目录静默冲突。
func IsWorkBuddyModel(model string) bool {
	model = strings.TrimSpace(model)
	return strings.HasPrefix(model, WbRealmPrefixCN) ||
		strings.HasPrefix(model, WbRealmPrefixGlobal) ||
		strings.HasPrefix(model, VendorRealmPrefixCN) ||
		strings.HasPrefix(model, VendorRealmPrefixGlobal)
}

// ShouldServeWorkBuddy 汇总路由前置条件：子系统已装载且模型带 WorkBuddy realm
// 前缀。把条件集中在这里，路由测试无需启动真实子系统的调度器与上游连接。
func ShouldServeWorkBuddy(model string) bool {
	return WorkbuddySub != nil && IsWorkBuddyModel(model)
}
func WorkbuddyRewriteModel(body []byte) []byte {
	var probe struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(body, &probe); err != nil || probe.Model == "" {
		return body
	}
	translated := WbRealmToVendor(probe.Model)
	if translated == probe.Model {
		return body
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil || raw == nil {
		return body
	}
	enc, err := json.Marshal(translated)
	if err != nil {
		return body
	}
	raw["model"] = enc
	out, err := json.Marshal(raw)
	if err != nil {
		return body
	}
	return out
}

// workbuddyModelList 返回给 /v1/models 合并的 WorkBuddy 模型条目；无账号/拉取
// 失败时源实现返回空列表。vendor 输出的 cn:/global: 前缀在这里翻译成网关
// 前缀（wbcn:/wbgb:），客户端按列表 ID 直接调用。
func (w *WorkbuddySubsystem) ModelList() []map[string]any {
	if w == nil || w.Server == nil {
		return nil
	}
	src := w.Server.ModelList()
	out := make([]map[string]any, 0, len(src))
	for _, e := range src {
		if id, ok := e["id"].(string); ok {
			cp := make(map[string]any, len(e))
			for k, v := range e {
				cp[k] = v
			}
			cp["id"] = WbVendorToRealm(id)
			out = append(out, cp)
			continue
		}
		out = append(out, e)
	}
	return out
}

// WorkbuddyRateThresholdFor 返回模型条目适用的倍率筛选阈值（2026-11-07 分域）：
// pool.model_rate_filter_cn / _global，缺省各 0.2（与 vendor Load 的缺省一致）。
// 域由条目 id 前缀判定——wbgb:（vendor global:）走国际阈值，其余（wbcn: 或
// 裸 ID）走国内阈值（vendor 语义裸 ID = CN 域，见 panel.ProbeModel 同款判定）。
// cfg 未装配（部分测试桩）时同样回退缺省。
func (w *WorkbuddySubsystem) WorkbuddyRateThresholdFor(entryID string) float64 {
	if w == nil || w.Cfg == nil {
		return 0.2
	}
	if strings.HasPrefix(entryID, "wbgb:") || strings.HasPrefix(entryID, "global:") {
		return w.Cfg.Pool.ModelRateFilterGlobal
	}
	return w.Cfg.Pool.ModelRateFilterCN
}

// workbuddyAdminHandler 把源面板挂到 /admin/workbuddy/ 下：把外部路径重写到
// 面板内部固定的 /panel/ 前缀。挂在 /admin 下是为了让管理会话 Cookie
// （Path=/admin）随 iframe 与 api 请求一起发送；面板前端已改为相对 api 路径。
func (w *WorkbuddySubsystem) AdminHandler() http.HandlerFunc {
	if w == nil || w.Panel == nil {
		return func(rw http.ResponseWriter, r *http.Request) {
			http.NotFound(rw, r)
		}
	}
	h := w.Panel.ServeHTTP
	return func(rw http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/admin/workbuddy")
		if rest == "" {
			rest = "/"
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/panel" + rest
		r2.URL.RawPath = ""
		h(rw, r2)
	}
}

// WarmModelRates 启动预热各域模型积分倍率表（供积分保底的目录兜底判定）。
// 单域失败只记 WARN（不阻塞、不致命——后续懒触发仍会补上）；global 域仅在
// 路由开关开启时预热。ctx 取消（进程退出）时立刻放弃剩余域。
func WarmModelRates(ctx context.Context, up *wbbridge.UpClient, p *wbbridge.Pool) {
	if ctx.Err() != nil {
		return
	}
	// CN：有可用 CN 账号才拉（与面板 models 同口径，避免无谓上游调用；首号失败顺延）。
	if accts := p.RealmAuths("cn", wbbridge.CatalogProbeAccounts); len(accts) > 0 {
		if _, _, err := up.FetchModelsFirstOK(accts); err != nil {
			log.Printf("WARN: [upstream] warm model rates (cn): %v", err)
		} else {
			log.Printf("[upstream] warm model rates: cn ok")
		}
	}
	// global：独立目录端点，倍率按 "global" 域键存储。
	if up.GlobalEnabled && ctx.Err() == nil {
		if accts := p.RealmAuths("global", wbbridge.CatalogProbeAccounts); len(accts) > 0 {
			// FetchGlobalModelInfosAny 无错误返回（内部负缓存自行节流），
			// 仅按结果条数判断是否拿到目录。
			if infos, _ := up.FetchGlobalModelInfosAny(accts); len(infos) == 0 {
				log.Printf("WARN: [upstream] warm model rates (global): empty model list")
			} else {
				log.Printf("[upstream] warm model rates: global ok (%d models)", len(infos))
			}
		}
	}
}

// ServeWorkBuddyChat 把已读取的请求体原样交给 WorkBuddy 兼容 handler。
// 请求体里的模型 ID 先从网关前缀翻译回 vendor realm 前缀（wbcn:/wbgb: →
// cn:/global:）——vendor 树只认自己的协议。
func (w *WorkbuddySubsystem) ServeWorkBuddyChat(rw http.ResponseWriter, r *http.Request, body []byte) {
	if w == nil || w.Server == nil {
		Host.WriteJSON(rw, http.StatusServiceUnavailable, map[string]any{
			"error": map[string]string{"message": "WorkBuddy subsystem unavailable", "type": "api_error"},
		})
		return
	}
	body = WorkbuddyRewriteModel(body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	w.Server.ServeHTTP(rw, r)
}

// modelLimitsPath 模型限流映射策略文件路径：与 state.json 同目录。
func modelLimitsPath(stateFile string) string {
	return filepath.Join(filepath.Dir(stateFile), "model_limits.json")
}

// newModelLimitsTracker 模型限流映射 tracker（上游 PR #300，cmd/server/wiring.go
// newModelLimitsTracker 的 afree 装配）：策略文件与 state.json 同目录，面板与网关
// 注入同一实例——面板改完策略，请求路径立即按新策略判定。闭包全是活读：每次
// Refresh 重读池状态/倍率表/降级表，快照喂进去会把刷新间隔固化成装配时刻。
func newModelLimitsTracker(p *wbbridge.Pool, up *wbbridge.UpClient, rec *wbbridge.UsageRecorder, live *wbbridge.LivecfgHolder, stateFile string) *wbbridge.RatelimitTracker {
	path := modelLimitsPath(stateFile)
	return wbbridge.RatelimitNewTracker(wbbridge.RatelimitTrackerConfig{
		Path: path,
		// EventPath 限流事件账本（上游记录真实 6004/429 事件，面板限流页取数）；
		// 空串只在内存，重启即丢——与策略文件同目录持久化。
		EventPath: filepath.Join(filepath.Dir(stateFile), "limit_events.json"),
		Deps: wbbridge.RatelimitDeps{
			// 窗口内 (域, 账号, 模型) 的消耗：配额按账号发，必须保留账号维度。
			Usage: func(d time.Duration) []wbbridge.RatelimitUsageRow {
				var w wbbridge.UsageWindow
				if d > 0 {
					w.Hours = int(math.Ceil(d.Hours()))
					if w.Hours < 1 {
						w.Hours = 1
					}
				}
				rows := rec.ModelWindow(w)
				out := make([]wbbridge.RatelimitUsageRow, 0, len(rows))
				for _, r := range rows {
					out = append(out, wbbridge.RatelimitUsageRow{
						Realm: r.Realm, UID: r.UID, Model: r.Model,
						Tokens: r.Tokens, Requests: r.Requests, Errors: r.Errors, Credits: r.Credits,
						CreditSamples: r.CreditSamples,
						FirstAt:       r.FirstAt,
					})
				}
				return out
			},
			// 账号状态：额度分摊与「可路由账号数」都按它算（禁用/暂停/冷却的号不摊）。
			Accounts: func() []wbbridge.RatelimitAccount {
				list := p.List()
				out := make([]wbbridge.RatelimitAccount, 0, len(list))
				for _, s := range list {
					a := wbbridge.RatelimitAccount{
						UID: s.UID, Nickname: s.Nickname, Realm: s.Realm,
						Credits:  float64(s.Credits),
						Cooling:  s.Cooling,
						Disabled: s.Disabled,
						Paused:   s.Paused,
					}
					if n := len(s.RateLimitedModels); n > 0 {
						a.RateLimited = make([]wbbridge.RatelimitRateLimit, 0, n)
						for _, rl := range s.RateLimitedModels {
							a.RateLimited = append(a.RateLimited, wbbridge.RatelimitRateLimit{
								Model: rl.Model, Kind: rl.Kind, Reason: rl.Reason,
								Until: rl.Until, ResetAt: rl.ResetAt,
							})
						}
					}
					out = append(out, a)
				}
				return out
			},
			// 域集合：静态两域 + 池里实际出现过的域（企业号/未来新域自动纳入）。
			Realms: func() []string {
				seen := map[string]bool{"cn": true, "global": true}
				for _, s := range p.List() {
					if s.Realm != "" {
						seen[s.Realm] = true
					}
				}
				out := make([]string, 0, len(seen))
				for r := range seen {
					out = append(out, r)
				}
				sort.Strings(out)
				return out
			},
			// 倍率表：与请求路径 ModelRate 同一来源（upstream 的实时快照）。
			Rates: func(realm string) map[string]string {
				if up == nil {
					return nil
				}
				return up.ModelRatesSnapshot(realm)
			},
			// 可用模型：取该域倍率表的键（上游实际报过价的模型 = 该域真的能跑）。
			Models: func(realm string) []string {
				if up == nil {
					return nil
				}
				snap := up.ModelRatesSnapshot(realm)
				if len(snap) == 0 {
					return nil
				}
				out := make([]string, 0, len(snap))
				for m := range snap {
					out = append(out, m)
				}
				sort.Strings(out)
				return out
			},
			// 老降级表：view 里与策略链并排显示，方便核对两条来源是否打架。
			Fallback: func() map[string]string {
				if live == nil {
					return nil
				}
				return live.Load().ModelFallback
			},
			// 模型黑名单：与网关 hiddenModel() 读同一份 livecfg.HiddenModels，
			// 拉黑的模型不出现在限流页、不进降级链、不参与请求路径判定。
			Hidden: func(realm string) map[string]bool {
				if live == nil {
					return nil
				}
				liveSnap := live.Load()
				if len(liveSnap.HiddenModels) == 0 {
					return nil
				}
				out := make(map[string]bool)
				for key := range liveSnap.HiddenModels {
					r, bare, ok := strings.Cut(key, ":")
					if !ok || r != realm {
						continue
					}
					out[bare] = true
				}
				if len(out) == 0 {
					return nil
				}
				return out
			},
			Now: time.Now,
		},
		Logf: log.Printf,
	})
}
