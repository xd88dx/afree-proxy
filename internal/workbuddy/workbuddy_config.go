package workbuddy

import (
	wbbridge "github.com/misakano7545/workbuddy2api-panel"

	"afree-proxy/internal/kit"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"
	"time"
)

// SaveWorkbuddyConfig 与源项目 cmd/server.SaveConfig 同口径：保留磁盘上的
// 未提交键，按同一套 Default+normalize 校验，原子落盘，然后热应用能立即生效
// 的字段。afree-proxy 接管 listen/api_key/auth_dir/state_file 的装配，因此这
// 四项固定回写为当前部署值，避免面板误改后重启把数据搬出统一目录。
func SaveWorkbuddyConfig(
	path string,
	raw []byte,
	live *wbbridge.LivecfgHolder,
	p *wbbridge.Pool,
	up *wbbridge.UpClient,
	sch *wbbridge.Scheduler,
	gw *wbbridge.Handler,
	pn *wbbridge.Panel,
	authDir string,
	stateFile string,
) ([]string, error) {
	cur := map[string]any{}
	var curCfg *wbbridge.WBConfig
	if oldRaw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(oldRaw, &cur)
		// 磁盘旧值即上次生效配置（afree 固定回写部署四项后再落盘），作为
		// restartRequired 的比较基线（上游 PR #104 口径：只报真实变化）。
		// 解析失败退化 curCfg=nil，按保守清单全报。
		curCfg, _ = wbbridge.ConfigParse(oldRaw)
	}
	var incoming map[string]any
	if err := json.Unmarshal(raw, &incoming); err != nil {
		return nil, fmt.Errorf("parse submitted config: %w", err)
	}
	merged := MergeWorkbuddyConfigMaps(cur, incoming)
	merged["api_key"] = ""
	merged["listen"] = ""
	merged["auth_dir"] = authDir
	merged["state_file"] = stateFile
	// 旧单值倍率筛选键（2026-11-07 拆分为 _cn/_global）：磁盘旧值深合并会把
	// 它带回来，解析端虽有 migrateModelRateFilterSplit 兜底，落盘前删掉
	// 避免它在配置文件里永久残留、每次保存都要再迁移一次。
	if poolMap, ok := merged["pool"].(map[string]any); ok {
		delete(poolMap, "model_rate_filter")
	}
	ApplyAccountShareReplace(merged, incoming)

	newCfg, err := wbbridge.ConfigParse(MergedWorkbuddyJSON(merged))
	if err != nil {
		return nil, err
	}
	newCfg.APIKey = ""
	newCfg.Listen = ""

	out, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}
	// 统一走 kit 原子写（2026-12-14 审计，2026-12-13 P2-f 同口径）：唯一临时名 +
	// fsync + rename + 按路径互斥；失败保留原文件——此前 rename 失败直写目标
	// 文件，崩溃窗口内会把配置截断成半截 JSON（且无 fsync，整机断电丢内容）。
	if err := kit.AtomicWriteFileErr(path, out); err != nil {
		return nil, fmt.Errorf("write config: %w", err)
	}

	newAllowedModels, newAllowlistEnabled := wbbridge.LivecfgNormalizeAllowedModels(newCfg.Models.Allowed)
	live.Store(wbbridge.LivecfgSnapshot{
		APIKey:                "",
		SoftCooldown:          newCfg.SoftRateDur,
		SanitizeFingerprints:  newCfg.Features.SanitizeBlacklistFingerprints,
		RecordClientInfo:      newCfg.Logging.RequestClientInfo,
		RecordContext:         newCfg.Logging.RequestArchiveContext,
		ModelRateFilterCN:     newCfg.Pool.ModelRateFilterCN,
		ModelRateFilterGlobal: newCfg.Pool.ModelRateFilterGlobal,
		HiddenModels:          wbbridge.LivecfgNormalizeHiddenModels(newCfg.Models.Hidden),
		// models.allowed 白名单（上游 issue #68，37b3f4c）：与 Hidden 对称的热字段。
		AllowedModels:    newAllowedModels,
		AllowlistEnabled: newAllowlistEnabled,
		// misakano 线新增热字段：模型名映射与 6004 降级路由表。
		ModelAliases:  wbbridge.LivecfgNormalizeModelAliases(newCfg.Models.Aliases),
		ModelFallback: newCfg.Pool.ModelFallback,
		// 思考档位策略镜像：与 up.SetEffortPolicy 同批热更新，面板立即回显新生效值。
		ThinkingEnabled:        newCfg.Thinking.Enabled,
		ThinkingDefaultEffort:  newCfg.Thinking.DefaultEffort,
		ThinkingClientPriority: newCfg.Thinking.ClientPriority,
		ThinkingOverrideScope:  newCfg.Thinking.OverrideScope,
		ThinkingModelDefaults:  newCfg.Thinking.ModelDefaults,
		// 入站 IP 黑名单（上游 #244）热应用：面板保存后立即按新表拦截，
		// 漏填即保存后黑名单静默清零（装配点契约同 Thinking 五镜像）。
		IPBlacklist: wbbridge.LivecfgNormalizeIPBlacklist(newCfg.Security.IPBlacklist),
		// 裸名域偏好热应用（同启动装配点，漏填=面板设置静默失效）。
		BareRealm: newCfg.Models.BareRealm,
		// 统计层模型别名归并开关（上游 2026-12-09）：聚合时读快照，保存即生效。
		MergeAliasesInUsage: newCfg.Models.MergeAliasesInUsage,
		// 模型路由表热应用（同启动装配点，漏填 = 面板改路由保存后不生效）。
		ModelRoutes: newCfg.Models.Routes,
		// 实验特性七开关热应用（同启动装配点，2026-12-13 审计补齐）：漏填 =
		// 面板保存后仍恒回 403 / 救援恒开 / 登录恒绑。取反字段见 livecfg 注释。
		EmbeddingsEnabled:     newCfg.Features.EmbeddingsEnabled,
		WatermarkStripEnabled: newCfg.Features.WatermarkStripEnabled,
		TTSEnabled:            newCfg.Features.TTSEnabled,
		ASREnabled:            newCfg.Features.ASREnabled,
		NarrationOff:          !newCfg.Features.NarrationEnabled,
		WebSearchOff:          !newCfg.Features.HostedWebSearchEnabled,
		ToolOnlyOff:           !newCfg.Features.ToolOnlyEnabled,
		LoginBindOff:          !newCfg.Features.LoginBindProxy,
		ThreeDEnabled:         newCfg.Features.ThreeDEnabled,
		// SessionTuning 热配置（上游 PR #430 同步接线）：Tuner 每轮经 Settings 闭包读快照，
		// 面板保存即生效；漏填 = 智能 TTL 与手动 per-model TTL 静默失效。
		SessionTuning: wbbridge.LivecfgSessionTuning{
			SmartTTL:               newCfg.SessionSticky.SmartTTL,
			GlobalTTL:              newCfg.SessionTTL,
			ModelTTL:               newCfg.SessionModelTTL,
			AutoInterval:           newCfg.SessionAutoInterval,
			EvalInterval:           newCfg.SessionEvalInterval,
			SampleWindow:           newCfg.SessionSampleWindow,
			MinSamples:             newCfg.SessionSticky.MinSamples,
			ChangeThresholdPercent: newCfg.SessionSticky.ChangeThresholdPercent,
		},
	})
	// 上游客户端热字段统一走 applyWorkbuddyUpstream（与启动装配同源单点，
	// 2026-12-16 审计 N1）；思考策略日志单独留一行与启动同口径。
	applyWorkbuddyUpstream(up, newCfg)
	// 3D 临时凭证热生效（上游 saveConfig 同款）：面板保存后整体替换手工凭证表
	// （内容不进日志）；自动签发开关 three_d_auto_token 只在启动装配，改了列重启清单。
	if sc, ok := up.ThreeDCredential.(*wbbridge.StaticThreeDCredentials); ok {
		sc.Replace(newCfg.Features.ThreeDTempTokens)
	}
	if au, ok := up.ThreeDCredential.(*wbbridge.AutoThreeDCredentials); ok {
		au.ReplaceManual(newCfg.Features.ThreeDTempTokens)
	}
	if newCfg.Thinking.Enabled {
		log.Printf("workbuddy: 思考档位策略已热更新（开=%v，默认档=%s，客户端优先=%v，作用域=%s）",
			newCfg.Thinking.Enabled, newCfg.Thinking.DefaultEffort,
			newCfg.Thinking.ClientPriority, newCfg.Thinking.OverrideScope)
	}
	// cn.billing_base / cn.billing_fallback 不在热路径写入（2026-12-12 审计）：
	// vendor 的 billingBases()/billingBase() 在请求 goroutine 无锁读这两个字段，
	// 保存协程裸赋值是 DATA RACE（slice/string 头可能撕裂）。上游 restart 清单
	// 同样把 billing_fallback 列为需重启。两者列入 RestartRequired，保存后
	// 面板提示重启；启动装配（workbuddy.go）在服务开始前一次性写入。

	p.SetBreaker(newCfg.Pool.BreakerThreshold, newCfg.BreakerCooldownDur, newCfg.BreakerCooldownMaxD)
	p.SetMaxInFlight(newCfg.Pool.MaxInFlight)
	p.SetMaxInFlightGlobal(newCfg.Pool.MaxInFlightGlobal)
	p.SetDegrade(newCfg.Pool.DegradeThreshold, newCfg.DegradeCooldownDur, newCfg.DegradeCooldownMaxD)
	p.SetSoftRateMax(newCfg.SoftRateMaxDur)
	p.SetCostExploreInterval(newCfg.CostExploreIntervalDur)
	p.SetCreditFloor(newCfg.Pool.CreditFloor)
	p.SetWeights(newCfg.Pool.IdleWeightPerHour, newCfg.Pool.IdleWeightMax)
	p.SetPreferExpiring(newCfg.Pool.PreferExpiring, newCfg.ExpiringSoonDur)
	p.SetExpiringFirst(newCfg.Pool.ExpiringTodayFirst, newCfg.Pool.ExpiringFirstDays)
	p.SetExpiringFirstPolicy(newCfg.Pool.ExpiringFirstMinTotal, newCfg.Pool.ExpiringFirstBypassSticky)
	_ = p.SetScheduling(newCfg.Pool.Strategy, newCfg.Pool.AccountOrder)
	// misakano 线新增热键：保留积分（normalize 保证非 nil 且 >=0）、账号优先级/
	// 占比（issue #62）、保底倍率上限、补领清扫间隔。
	p.SetReserveCredits(*newCfg.Pool.ReserveCredits)
	p.SetReserveCreditsByRealm(newCfg.Pool.ReserveCreditsByRealm) // 按域覆盖保留积分热生效（issue #147）
	p.SetReserveCreditsByUID(newCfg.Pool.ReserveCreditsByUID)     // 账号级覆盖保留积分热生效（上游 #68）
	p.SetReserveCreditsSoft(newCfg.Pool.ReserveCreditsSoft)       // 保留积分软线热生效（只停新会话，0 = 关闭）
	p.SetAccountPriority(newCfg.Pool.AccountPriority)
	p.SetAccountShare(newCfg.Pool.AccountShare)
	// 权重优化调度热值（住 wkbd-config.json shareOptimize 段，2026-11-17 迁出
	// vendor config 补丁键）：改 cron/开关热生效无需重启——调度 worker 30s tick
	// 从 atomic 读。
	if WorkbuddySub != nil {
		if so := WkbdConfigShareOptimize(); so != nil {
			WorkbuddySub.ShareOptimizeSched.Store(&WbShareSched{Enabled: so.Enabled, Cron: so.Cron})
		}
	}
	p.SetCreditFloorMaxRate(newCfg.Pool.CreditFloorMaxRate)
	p.SetModelQuotaSkipPercent(newCfg.Pool.ModelQuotaSkipPercent)                                            // 模型 24h 窗口百分比阈值热生效（#305，0 关）
	p.SetBalanceWindow(newCfg.BalanceWindowDur)                                                              // 窗口用量调度热生效（0 关停）
	p.SetDailyCreditLimit(newCfg.Pool.DailyCreditLimit)                                                      // 每账号每日积分预算热生效（0 = 关闭）
	p.SetDispatchGate(newCfg.MinDispatchIntervalDur, newCfg.MinDispatchJitterDur, newCfg.DispatchMaxWaitDur) // 出站节拍热生效（缺省关）
	sch.SetTaskSweepInterval(newCfg.TaskSweepInterval)
	// 主动配额扫描周期/条数/阈值热生效（0 = 关闭；开关本身要重启建/销毁状态机）。
	if sch != nil && newCfg.Pool.QuotaScanEnabled {
		wbbridge.SchedSetQuotaScanParams(sch,
			time.Duration(newCfg.Pool.QuotaScanIntervalMinutes)*time.Minute,
			newCfg.Pool.QuotaScanBatch, newCfg.Pool.QuotaScanMaxFails)
	}
	if pn != nil {
		pn.SetGrowthConcurrency(newCfg.Schedule.GrowthConcurrency) // 排程轮次并发热生效
	}
	if gw != nil {
		// 预算三闸（issue #229）：日上限/突发上限/缓存低命中率。<=0 均为关闭。
		gw.SetBudgetLimit(newCfg.Budget.DailyCreditLimit)
		gw.SetBudgetGuards(newCfg.Budget.BurstCreditLimit, newCfg.Budget.CacheLowRate)
	}

	sch.Reconfigure(wbbridge.ScheduleParams{
		CheckinHours:   newCfg.Schedule.CheckinHours,
		TravelHours:    newCfg.Schedule.TravelHours,
		ActivityHours:  newCfg.Schedule.ActivityHours,
		KeepaliveHours: newCfg.Schedule.KeepaliveHours,
		GrowthHours:    newCfg.Schedule.GrowthHours,

		CheckinDisabled:        !newCfg.Schedule.CheckinEnabled,
		TravelDisabled:         !newCfg.Schedule.TravelEnabled,
		ActivityDisabled:       !newCfg.Schedule.ActivityEnabled,
		WebActivityDisabled:    !newCfg.Schedule.WebActivityEnabled,
		KeepaliveDisabled:      !newCfg.Schedule.KeepaliveEnabled,
		GrowthDisabled:         !newCfg.Schedule.GrowthEnabled,
		IncludeDisabledInTasks: newCfg.Schedule.IncludeDisabledInTasks,

		JitterMinutes:              newCfg.Schedule.JitterMinutes,
		AccountSpreadMinutes:       newCfg.Schedule.AccountSpreadMinutes,
		AccountSpreadMinGapSeconds: newCfg.Schedule.AccountSpreadMinGapSeconds,
	})
	sch.SetBalanceInterval(newCfg.BalanceRefreshInterval)
	sch.SetExpiringSoonWindow(newCfg.ExpiringSoonDur)
	// wbbridge.ConfigServerReadTimeoutDur（server.read_timeout）在本项目无消费方：
	// WorkBuddy 无独立 http.Server，主网关刻意不设 ReadTimeout（见 proxy.go，
	// SSE 长连接），源项目 issue #100 的 60s 掐断问题在此天然不存在。
	return RestartRequiredWorkbuddyFields(curCfg, newCfg), nil
}

// RestartRequiredWorkbuddyFields 上游 PR #104 口径：比较「上次生效配置 vs 新配置」，
// 只报告确实变化且无法热生效的字段——未变化不重复提示，改回原值自动清除。
// afree 与上游字段集差异（均为有意）：
//   - listen/auth_dir/state_file/api_key 被 afree 固定回写部署值，永不变化，不列；
//   - upstream.*（UA/版本/超时/tls_fingerprint 等）、global.*、cn.chat_base、
//     models.hidden、pool.balance_window、prompt.keep_recent_rounds、
//     logging.request_archive_context、schedule.web_activity_enabled 在
//     SaveWorkbuddyConfig 中热应用，不列；cn.billing_base/cn.billing_fallback
//     不热写（请求路径无锁读），列入重启清单；
//   - admin/alerting 在 afree 部署中无消费方（未接线，重启也不生效），不列，
//     避免诱导用户无效重启。
func RestartRequiredWorkbuddyFields(cur, next *wbbridge.WBConfig) []string {
	if cur == nil {
		// 读盘/解析失败时保守全报（等同旧行为的可重启面）。
		return []string{
			"upstash.url", "upstash.token",
			"session_sticky.Enabled", "session_sticky.ttl", "session_sticky.gc_interval",
			"prompt.mode", "prompt.text",
			"metrics",
			"logging.request_archive_enabled", "logging.request_retention_days", "logging.request_archive_max_mb",
			"pool.quota_scan_enabled", "pool.quota_scan_models",
			"server.pseudo_stream", "cn.billing_base", "cn.billing_fallback", "features.three_d_auto_token", "upstream.client_platform",
		}
	}
	var out []string
	changed := func(name string, before, after any) {
		if !reflect.DeepEqual(before, after) {
			out = append(out, name)
		}
	}
	// upstash：store 启动时创建（workbuddy.go wbbridge.RedisNew）。
	changed("upstash.url", cur.Upstash.URL, next.Upstash.URL)
	changed("upstash.token", cur.Upstash.Token, next.Upstash.Token)
	// 会话粘性：Router 启动时创建（enabled=false 时 sess 为 nil）。
	changed("session_sticky.Enabled", cur.SessionSticky.Enabled, next.SessionSticky.Enabled)
	changed("session_sticky.ttl", cur.SessionTTL, next.SessionTTL)
	changed("session_sticky.gc_interval", cur.SessionGCInterval, next.SessionGCInterval)
	// 提示词：wbbridge.Handler 启动时装配，无热应用路径。
	changed("prompt.mode", cur.Prompt.Mode, next.Prompt.Mode)
	changed("prompt.text", cur.PromptText, next.PromptText)
	// metrics：/metrics 端点在 NewHandler 时按开关注册，无热摘除。
	changed("metrics", cur.Metrics, next.Metrics)
	// 请求归档：reqlog 目录/句柄启动时装配。
	changed("logging.request_archive_enabled", cur.Logging.RequestArchiveEnabled, next.Logging.RequestArchiveEnabled)
	changed("logging.request_retention_days", cur.Logging.RequestRetentionDays, next.Logging.RequestRetentionDays)
	changed("logging.request_archive_max_mb", cur.Logging.RequestArchiveMaxMB, next.Logging.RequestArchiveMaxMB)
	// 余额后台刷新：enabled=false 时 vendor 的 StartBalanceRefresh 不建消费循环
	// （interval<=0 直接 return），热更新的 SetBalanceInterval 只 poke 不补建——
	// 关闭后再勾选并保存，循环永不启动且面板原本不提示重启（2026-11-09 审计修复）。
	changed("schedule.balance_refresh_enabled", cur.Schedule.BalanceRefreshEnabled, next.Schedule.BalanceRefreshEnabled)
	changed("schedule.balance_refresh_minutes", cur.Schedule.BalanceRefreshMinutes, next.Schedule.BalanceRefreshMinutes)
	// 主动配额扫描：开关与模型白名单只在启动装配期读取（建/销毁状态机与扫描目标集），
	// 周期/条数/失败阈值是热项。上游 PR #343 已把开关列入其 restartRequiredFields，
	// afree 侧自有一份清单（面板 namespace 不同），漏列的表现是「提示已生效但没扫」。
	changed("pool.quota_scan_enabled", cur.Pool.QuotaScanEnabled, next.Pool.QuotaScanEnabled)
	changed("pool.quota_scan_models", cur.Pool.QuotaScanModels, next.Pool.QuotaScanModels)
	// 伪流式：ServerConfig 装配期读取（NewHandler），无热改路径——改动需重启。
	changed("server.pseudo_stream", cur.Server.PseudoStream, next.Server.PseudoStream)
	// CN billing 主机：请求路径无锁读（upstream.report/mp_events），热写是
	// DATA RACE；与上游 restart 清单同口径，保存后提示重启。
	changed("cn.billing_base", cur.CN.BillingBase, next.CN.BillingBase)
	changed("cn.billing_fallback", cur.CN.BillingFallback, next.CN.BillingFallback)
	// 3D 自动签发开关只在启动装配（configureThreeDCredentials），热替换只换手工表。
	changed("features.three_d_auto_token", cur.Features.ThreeDAutoToken, next.Features.ThreeDAutoToken)
	// client_platform 只在启动装配期写入（请求路径无锁读），改动需重启。
	changed("upstream.client_platform", cur.Upstream.ClientPlatform, next.Upstream.ClientPlatform)
	return out
}

func MergeWorkbuddyConfigMaps(cur, incoming map[string]any) map[string]any {
	for k, v := range incoming {
		if inMap, ok := v.(map[string]any); ok {
			if curMap, ok := cur[k].(map[string]any); ok {
				cur[k] = MergeWorkbuddyConfigMaps(curMap, inMap)
				continue
			}
		}
		cur[k] = v
	}
	return cur
}

// ApplyAccountShareReplace pool.account_share 整体替换特例（2026-11-18 修复）：
// 占比表语义是「当前生效的完整集合」，MergeWorkbuddyConfigMaps 对 map 键只增
// 不删——已删/掉出优化集合的号残留旧占比继续独占抽签、空表「清空占比」完全
// 不生效。凡 incoming 带了 account_share 键（含空表=清空）即整体替换；未带
// （普通配置表单保存不含该键）保留 merged 现值。incoming.pool 存在时 merged
// .pool 必已存在（深合并会把 incoming 节整体挂进 cur），本函数不再判空重复。
func ApplyAccountShareReplace(merged, incoming map[string]any) {
	inPool, ok := incoming["pool"].(map[string]any)
	if !ok {
		return
	}
	share, ok := inPool["account_share"]
	if !ok {
		return
	}
	poolMap := merged["pool"].(map[string]any)
	if m, isMap := share.(map[string]any); isMap && len(m) == 0 {
		delete(poolMap, "account_share")
		return
	}
	poolMap["account_share"] = share
}

func MergedWorkbuddyJSON(m map[string]any) []byte {
	b, err := json.Marshal(m)
	if err != nil {
		return []byte("{}")
	}
	return b
}

// EffortPolicyOf 把 config thinking 节转成 upstream 运行时策略（同上游
// cmd/server.EffortPolicyOf）。nil 配置返回 nil，SetEffortPolicy 对 nil 记
// 「无策略」，即完全不碰出站档位；Enabled=false 的策略同样不生效。
func EffortPolicyOf(cfg *wbbridge.WBConfig) *wbbridge.EffortPolicy {
	if cfg == nil {
		return nil
	}
	return &wbbridge.EffortPolicy{
		Enabled:        cfg.Thinking.Enabled,
		DefaultEffort:  cfg.Thinking.DefaultEffort,
		ClientPriority: cfg.Thinking.ClientPriority,
		OverrideScope:  cfg.Thinking.OverrideScope,
		ModelDefaults:  cfg.Thinking.ModelDefaults,
	}
}
