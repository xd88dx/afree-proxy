package zen

// zen 多 key 轮转/停泊/冷却/挑选（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/keypool"
	"afree-proxy/internal/kit"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ============ zen 多 key 轮转（round_robin 默认策略） ============

// MaskZenKey 管理面板与 mint 结果里展示 key 的掩码形式。
// 不复用 kit.Truncate：它对短于上限的串原样返回，短 key 会被整只打印出来。
func MaskZenKey(k string) string {
	switch {
	case k == "":
		return "-"
	case len(k) <= 6:
		return "…" // 太短，连前缀都不给
	default:
		return k[:6] + "…"
	}
}

var (
	zenKeyMu  sync.Mutex
	ZenKeyIdx int
	// zenKeyTokens 每 key token 记账（内存态）：今日/累计消耗与最近使用。
	// （上游的 zenKeyUsage 成功计数在本地由本表替代，声明一并省去。）
	zenKeyTokens = map[string]ZenKeyTokenStats{}
	zenKeyCool   = map[string]time.Time{}
	// zenKeyPark 日额度耗尽（FreeUsageLimitError）的 key 停放状态。
	// 与 zenKeyCool 分开：cool 是"等一会再说"（瞬时节流），park 是
	// "今天没了，别再逐请求打上游"——两者在面板/日志里语义不同，
	// 混用一个 map 会让排查时分不清"抖动"和"额度用完"。
	zenKeyPark = map[string]ZenParkState{}
)

// ZenParkState 一个被停放的 key：到 NextProbe 之前完全不参与轮转；
// 到期后放行**一次**探针，若仍 429 则间隔翻倍（MaxBackoff 封顶）。
type ZenParkState struct {
	Until     time.Time // 停放截止；此前 PickZenKey 直接跳过
	NextProbe time.Time // 下一个探针时刻（== Until，保留可读性）
	Backoff   time.Duration
	Probes    int    // 已发出的探针次数（面板展示"试过几次了"）
	Day       string // 触发停放的 UTC 日期（跨日自动失效）
	Reason    string // 上游错误摘要（面板展示）
}

// ZenDailyExhausted 判断一次限流回包是否是"当天免费额度已耗尽"，
// 而不是可等待恢复的瞬时节流。
//
// 判据来自实测（2026-10-30/31）：
//   - 错误体 type 是 FreeUsageLimitError，消息形如
//     "Free usage limit reached. Free models work in OpenCode ... subscribe to
//     OpenCode Go to keep going"，这是日额度耗尽的固定文案；
//   - FreeTierError（403）是门禁/策略拒绝，完全不同的类别，不能被当成额度耗尽；
//   - Retry-After 恰好指向 00:00 UTC（误差容忍几分钟）。
//
// 三者都满足才判定"日额度耗尽"。只靠 Retry-After 指向午夜是不够的：
// 一个瞬时节流恰好发生在 23:50 时，其 RA 也会指向午夜。
func ZenDailyExhausted(status int, body string, retryAfter time.Duration) bool {
	if status != http.StatusTooManyRequests {
		return false
	}
	low := strings.ToLower(body)
	// 必须是"用量额度"类错误；显式排除门禁类
	if strings.Contains(low, "freetiererror") {
		return false
	}
	if !strings.Contains(low, "freeusagelimiterror") &&
		!strings.Contains(low, "free usage limit") {
		return false
	}
	// RA 须指向下一个 00:00 UTC（容差 30 分钟：上游按秒倒计时，
	// 且我们从收到响应到计算的延迟会让值略小）。
	if retryAfter <= 0 {
		return false
	}
	now := time.Now().UTC()
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Add(24 * time.Hour)
	delta := midnight.Sub(now.Add(retryAfter))
	if delta < 0 {
		delta = -delta
	}
	return delta <= 30*time.Minute
}

// zenFingerprintSuspectTokens 判定"疑似指纹闸"的当日用量上限：一把当天几乎
// 没用过（≤100 tokens，覆盖一次最小冒烟的消耗）的 key 吃到"日额度耗尽"形态
// 的 429，更可能是免费层身份指纹闸按请求内容命中（见 zen_toolshape.go 机制
// 注释），而非真额度耗尽。写死不做成配置：这是排障判据不是调优参数。
const zenFingerprintSuspectTokens = 100

// zenKeyTokensToday key 当日已记账 tokens（无记录或跨日=0）。
// 指纹闸自愈判据用；zenKeyMu 短临界区，调用方不得已持锁。
func zenKeyTokensToday(key string) int64 {
	if key == "" {
		return 0
	}
	zenKeyMu.Lock()
	defer zenKeyMu.Unlock()
	st, ok := zenKeyTokens[key]
	if !ok || st.Date != time.Now().Format("2006-01-02") {
		return 0
	}
	return st.Today
}

// zenClientToolNameList 客户端工具名清单（保持原顺序）。工具改名映射构建与
// 指纹闸自愈日志共用。
//
// 两种形态都要认：chat 是 tools[].function.name（嵌套），responses 是
// tools[].name（扁平）。2026-12-11 生产事故：只认嵌套形态时，Muse 流式走
// responses 形态 → 候选清单为空 → 改名不生效 → 上游以「工具名最多一个点号」
// 400 拒绝（客户端工具集里的 mcp.server.tool 这类名字）。
func zenClientToolNameList(params map[string]any) []string {
	names := make([]string, 0, 8)
	appendTool := func(t any) {
		tm, ok := t.(map[string]any)
		if !ok {
			return
		}
		// chat 形态：tools[].function.name
		if fn, ok := tm["function"].(map[string]any); ok {
			if n, ok := fn["name"].(string); ok && n != "" {
				names = append(names, n)
			}
			return
		}
		// responses 形态：tools[].name
		if n, ok := tm["name"].(string); ok && n != "" {
			names = append(names, n)
		}
	}
	if ts, ok := params["tools"].([]any); ok {
		for _, t := range ts {
			appendTool(t)
		}
	}
	// 旧版 functions 形态（与 ZenClientTools 的兼容口径一致）。
	if fns, ok := params["functions"].([]any); ok {
		for _, f := range fns {
			appendTool(map[string]any{"function": f})
		}
	}
	return names
}

// ZenRenameCandidates 网关侧改名候选导出：与域包出站改名同源（排除 gate
// 占位名），供文本层与守卫映射共用同一范围（2026-12-11 审计 G1）。
func ZenRenameCandidates(params map[string]any) []string {
	return zenRenameCandidateNames(params)
}

// zenRenameCandidateNames 改名候选 = 客户端工具名 − gate 占位名。客户端与
// gate 同名时（ZenMergeTools 客户端优先），同名工具改名会让出站 tools 缺失
// gate 名、FreeTier 直接 403——同名工具保持真名出站，闸与还原两侧同时自洽
// （2026-11-27 审计 S3）。
func zenRenameCandidateNames(params map[string]any) []string {
	gate := make(map[string]bool, len(ZenGateToolSpecs))
	for _, g := range ZenGateToolSpecs {
		gate[g.name] = true
	}
	out := make([]string, 0, len(gate))
	for _, n := range zenClientToolNameList(params) {
		if gate[n] {
			continue
		}
		out = append(out, n)
	}
	return out
}

// zenClientToolNames 客户端工具名清单（逗号连接），指纹闸自愈日志用——命中
// 后靠它做二分定位（哪个工具的名字/描述是指纹）。
func zenClientToolNames(params map[string]any) string {
	return strings.Join(zenClientToolNameList(params), ",")
}

// ParkZenKey 把 key 停放起来（日额度耗尽）。返回本次的停放时长，
// 0 表示没有停放（单 key 的 public 哨兵，语义同 CooldownZenKey）。
//
// 指数退避：首次 ZenParkInitial（30m），之后每次探针仍耗尽则翻倍，
// 上限 ZenParkMaxBackoff（6h）。这样即便额度整天不恢复，一天也只消耗
// 不到 6 个探针；而万一上游提前恢复（实测确实会提前），最多 30 分钟
// 后就能自己发现——不需要人手动解封。
func ParkZenKey(key string, reason string) time.Duration {
	if key == "" {
		return 0
	}
	if key == "public" && len(GetZenConfig().Keys) <= 1 {
		return 0
	}
	zenKeyMu.Lock()
	defer zenKeyMu.Unlock()
	st := zenKeyPark[key]
	day := time.Now().UTC().Format("2006-01-02")
	if st.Day != day {
		// 新的一天：退避从头开始（跨日必须重置，否则昨天的 6h 会
		// 让今天的第一个探针白等半天）
		st = ZenParkState{}
	}
	// 重入守卫（2026-12-13 Z3）：停放未到期时并发/重复探针直接返回现有退避，
	// 不翻倍、不计数。此前无守卫时同一 key 的并发探针可把退避 2^N 次直冲
	// 6h 上限，顺序流量下无此问题是因为两次探针间隔必然已过 Until。
	if st.Backoff > 0 && time.Now().Before(st.Until) {
		return st.Backoff
	}
	if st.Backoff <= 0 {
		st.Backoff = ZenParkInitial
	} else {
		st.Backoff *= 2
		if st.Backoff > ZenParkMaxBackoff {
			st.Backoff = ZenParkMaxBackoff
		}
	}
	st.Probes++
	st.Day = day
	st.Reason = kit.Truncate(reason, 200)
	until := time.Now().Add(st.Backoff)
	st.Until = until
	st.NextProbe = until
	zenKeyPark[key] = st
	// 冷却表里的同类项清掉：park 已经表达"更久的不可用"，
	// 留着 20m 的 cool 会让面板同时显示两个截止时刻。
	delete(zenKeyCool, key)
	return st.Backoff
}

// ZenKeyParked 查询 key 是否处于停放期（未到探针时刻）。
func ZenKeyParked(key string) (time.Time, bool) {
	zenKeyMu.Lock()
	defer zenKeyMu.Unlock()
	st, ok := zenKeyPark[key]
	if !ok {
		return time.Time{}, false
	}
	if st.Day != time.Now().UTC().Format("2006-01-02") {
		delete(zenKeyPark, key) // 跨日自动失效
		return time.Time{}, false
	}
	if time.Now().Before(st.Until) {
		return st.Until, true
	}
	return time.Time{}, false
}

// zenKeyParkState 快照（面板用），不改变状态。
func ZenKeyParkSnapshot(key string) (ZenParkState, bool) {
	zenKeyMu.Lock()
	defer zenKeyMu.Unlock()
	st, ok := zenKeyPark[key]
	if !ok || st.Day != time.Now().UTC().Format("2006-01-02") {
		return ZenParkState{}, false
	}
	return st, true
}

// ZenAllParkedUntil 当池内每个 key 都在停放期时，返回最早的探针时刻。
// ok=false 表示至少有一个 key 可用（含"有 key 但没停放"的常态）。
//
// 与 AnyZenKeyParked 的差别：这个函数返回"还要等多久"，供拒绝错误和
// 日志使用；AnyZenKeyParked 只回答布尔问题。
func ZenAllParkedUntil() (time.Time, bool) {
	keys := GetZenConfig().Keys
	if len(keys) == 0 {
		return time.Time{}, false
	}
	var earliest time.Time
	for _, k := range keys {
		if k == "" {
			continue
		}
		// public 哨兵在单 key 池里从不被停放（ParkZenKey 直接返回 0），
		// 因此这里自然跳过它、判定为"有可用 key"。
		until, parked := ZenKeyParked(k)
		if !parked {
			return time.Time{}, false
		}
		if earliest.IsZero() || until.Before(earliest) {
			earliest = until
		}
	}
	return earliest, !earliest.IsZero()
}

// ZenParkProbeCount 已发出的探针次数（日志用；未停放时为 0）。
func ZenParkProbeCount(key string) int {
	st, ok := ZenKeyParkSnapshot(key)
	if !ok {
		return 0
	}
	return st.Probes
}

// UnparkZenKey 解除停放（面板"Test"成功、或配置变更时调用）。
func UnparkZenKey(key string) {
	if key == "" {
		return
	}
	zenKeyMu.Lock()
	delete(zenKeyPark, key)
	zenKeyMu.Unlock()
}

// AnyZenKeyParked 池内是否所有 key 都在停放期（用于给出明确的
// "今日免费额度已用完，预计 <时间> 恢复"错误，而不是反复 429）。
func AnyZenKeyParked() bool {
	keys := GetZenConfig().Keys
	if len(keys) == 0 {
		return false
	}
	for _, k := range keys {
		if _, parked := ZenKeyParked(k); !parked {
			return false
		}
	}
	return true
}

// PickZenKey round-robin 选取一个未冷却的 key；全部冷却时按轮转顺序返回下一个。
// 隔离模式（proxy_binding.go）下，绑定主备用出口都不可用的 key 被排除出所有
// 候选轮 —— 隔离优先于可用性；全部 key 都被挡住时返回 ""，调用方报
// "无可用出口"而不是静默直连。返回 "" 也表示未配置任何 key。
//
// egress 钉定层（3758eb7，egress.go）：显式 KeyBindings 之下，未绑定 key 在
// pinProxyPerKey 开启且代理池非空时自动分配一个稳定出口（重启不变），代理比
// key 少时多出来的 key 被过滤——它们的流量若继续发出（直连或借用别人的出口），
// 上游就会把"一个 key 多个 IP"的指纹重新打上，这正是要消除的。
// ZenKeyGate key 参与轮转前的三层门（PickZenKey 的过滤与 ZenNoKeyError 的
// 报错共用同一实现，保证错误口径与真实过滤一致）：blocked = 隔离模式下显式
// 绑定主备出口都不可用；routingOff = 面板"启用"列关闭（这类 key 也不参与
// 自动铸造，见 KeyRoutingEnabled 字段注释：路由启用是铸造的前提）；
// noEgress = egress 钉定生效（开关开 + 池非空）却没分到自动出口——直连或
// 借用别人的出口都会重新打上"一 key 多 IP"指纹，整体过滤。不含 parked 层
// （zenKeyMu 锁内状态，PickZenKey 的 buildCandidates 自行过滤）。
func ZenKeyGate(keys []string) (blocked, routingOff, noEgress map[string]bool) {
	blocked = map[string]bool{}
	routingOff = map[string]bool{}
	noEgress = map[string]bool{}
	if exitpool.IsolationEnabled() {
		for _, k := range keys {
			if main, backup, bound := Host.KeyBindingOf(k); bound && !exitpool.BoundProxiesRoutableFor(exitpool.KindZen, main, backup) {
				blocked[k] = true
			}
		}
	}
	for _, k := range keys {
		if !ZenKeyRoutingEnabled(k) {
			routingOff[k] = true
		}
	}
	if EgressBindingActive() {
		for _, k := range keys {
			if _, ok := EgressProxyForZen(k); !ok {
				noEgress[k] = true
			}
		}
	}
	return blocked, routingOff, noEgress
}

// ZenNoKeyError 轮转取不到 key 时的错误：按真实拒绝层给出可操作原因——
// parked（免费日配额耗尽）、显式绑定出口隔离阻断、路由关闭、钉定层没分到
// 出口四层分开报（2026-11-05 生产实证：20 个 key 白天全部因免费配额 parked，
// 旧文案却恒报 "add proxies, or turn off pinProxyPerKey"，把官方配额限制
// 误导成代理池容量问题）。
func ZenNoKeyError() error {
	keys := GetZenConfig().Keys
	if len(keys) == 0 {
		return fmt.Errorf("no zen key configured: add an enabled key in the admin panel")
	}
	total := len(keys)
	// 全部停放（日配额耗尽）：直接给配额语义与恢复时刻——这是官方免费层
	// 限制，与代理池无关，别让人去查代理。
	if until, ok := ZenAllParkedUntil(); ok {
		return fmt.Errorf("zen free daily quota exhausted: all %d key(s) parked; earliest auto-probe at %s UTC",
			total, until.UTC().Format("15:04 MST"))
	}
	blocked, routingOff, noEgress := ZenKeyGate(keys)
	parkedN := 0
	for _, k := range keys {
		if _, p := ZenKeyParked(k); p {
			parkedN++
		}
	}
	parts := make([]string, 0, 4)
	if parkedN > 0 {
		parts = append(parts, fmt.Sprintf("%d parked (daily quota exhausted)", parkedN))
	}
	if n := len(blocked); n > 0 {
		parts = append(parts, fmt.Sprintf("%d bound-exit-blocked (bound exits cooling or removed)", n))
	}
	if n := len(routingOff); n > 0 {
		parts = append(parts, fmt.Sprintf("%d routing-disabled", n))
	}
	if n := len(noEgress); n > 0 {
		parts = append(parts, fmt.Sprintf("%d without an auto-assigned egress (%d proxies configured)", n, len(exitpool.GetPool().Proxies)))
	}
	if len(parts) == 0 {
		return fmt.Errorf("no zen key routable: all %d key(s) are cooling — wait for cooldown expiry", total)
	}
	return fmt.Errorf("no zen key routable (%d keys): %s", total, strings.Join(parts, "; "))
}

// ZenBlockedExitErr 固定 key（pinKey 面板 Test / ZEN_PIN_KEY）出口不可用时
// 的错误：显式绑定 = 主备都冷却/被删（隔离口径文案）；无显式绑定 = egress
// 自动钉定没分到出口（池容量不足，容量口径文案）。
func ZenBlockedExitErr(key string) error {
	if main, backup, bound := Host.KeyBindingOf(key); bound {
		return errors.New(Host.BlockedExitMessage(
			fmt.Sprintf("key#%d bound proxies unavailable (cooling or removed); probe aborted by proxy isolation", KeyIndex(key)),
			main, backup))
	}
	return EgressShortfallError("zen", egressNSZen, GetZenConfig().Keys)
}

func PickZenKey() string {
	keys := GetZenConfig().Keys
	if len(keys) == 0 {
		return ""
	}
	// 三层门一次算好（ZenKeyGate 与 ZenNoKeyError 共用，保证报错口径与真实
	// 过滤一致）；绑定可用性只依赖叶子锁，先在循环外批量算好，三轮选择零
	// 额外加锁。
	blocked, routingOff, noEgress := ZenKeyGate(keys)
	alive := 0
	for _, k := range keys {
		if !blocked[k] && !routingOff[k] && !noEgress[k] {
			alive++
		}
	}
	if alive == 0 {
		return ""
	}
	// live 会话优先轮已删除（2026-11-05）：粘性会话时代"未 mint 的 key 必
	// 403"是成立的（首用即铸造才有条目）；现铸模式（2026-10-27 起）下每次
	// 调用现铸会话、zenSessions 不再随首用增长，live 集合退化为"老 key 化石
	// 集合"——live 优先轮把此后添加的 key 永久挡在轮转外（生产实证：5 条
	// 新 key 一天零流量恒"待启用"）。现铸下所有可路由 key 平等参与轮转。
	zenKeyMu.Lock()
	defer zenKeyMu.Unlock()
	now := time.Now()
	// 先清理过期冷却
	for k, until := range zenKeyCool {
		if now.After(until) {
			delete(zenKeyCool, k)
		}
	}
	// 清理跨日的停放记录：昨日的额度状态对今天没有意义，留着会让
	// 今天第一个请求就吃到昨天退避到的 6h。
	today := now.UTC().Format("2006-01-02")
	for k, st := range zenKeyPark {
		if st.Day != today {
			delete(zenKeyPark, k)
		}
	}
	// parked 停放期内的 key（日额度耗尽）完全不参与轮转。
	// 这是与"冷却"的关键区别：冷却期满会主动再试，停放期满同样放行，
	// 但停放期内的请求**一次都不发**——IDE 的重试风暴不该逐个撞上游。
	parked := func(k string) bool {
		st, ok := zenKeyPark[k]
		if !ok || st.Day != today {
			return false
		}
		// 到期（Until 已过）即视为可放行一次探针
		return now.Before(st.Until)
	}

	// 两轮候选：未冷却 → 全冷却时兜底（UNABLE_FORCE=true，保持请求流动）。
	// 每轮候选按轮转顺序生成，最终由账号调度策略（round_robin/fill/random，
	// 与 Cline 账号池共用同一配置）挑选。两轮都带着 blocked/routingOff/
	// noEgress 过滤——没出口的 key 连"冷却重试"都不该发出去。
	buildCandidates := func(ignoreCooling bool) []string {
		var out []string
		for i := 0; i < len(keys); i++ {
			k := keys[(ZenKeyIdx+i)%len(keys)]
			if blocked[k] || routingOff[k] || noEgress[k] || parked(k) {
				continue
			}
			if !ignoreCooling {
				if _, cooling := zenKeyCool[k]; cooling {
					continue
				}
			}
			out = append(out, k)
		}
		return out
	}
	candidates := buildCandidates(false)
	fallback := false
	if len(candidates) == 0 && kit.UnableForce() {
		candidates = buildCandidates(true) // 全冷却兜底（UNABLE_FORCE=true：保持请求流动）
		fallback = true
	}
	if len(candidates) == 0 {
		return ""
	}
	if fallback {
		// 全平台统一的顶班语义：选最早解冻的 key，而不是继续按调度策略轮转。
		// Cool 缺项返回零值 time 会恒早于真实冷却——安全性依赖「能走到兜底 ⇒
		// 候选全为冷却 key」这一上游推导；若未来在兜底前增加候选来源，须先对
		// 缺项 key 显式处理。
		picked := candidates[0]
		for _, k := range candidates[1:] {
			if zenKeyCool[k].Before(zenKeyCool[picked]) {
				picked = k
			}
		}
		return picked
	}

	var picked string
	switch Host.Strategy() {
	case "fill":
		// 池序第一个候选（与 Cline 账号池 fill 语义一致：用满一个再换）
		set := map[string]bool{}
		for _, k := range candidates {
			set[k] = true
		}
		for _, k := range keys {
			if set[k] {
				picked = k
				break
			}
		}
		if picked == "" {
			picked = candidates[0]
		}
	case "random":
		// rand.IntN：并发安全的真随机源。不能用 time.Now().UnixNano()%n ——
		// Windows 墙钟是粗粒度中断时钟（0.5~15.6ms 一跳），同一跳内的连续
		// 请求拿到相同时间戳，random 会退化成固定选一个。
		picked = candidates[rand.IntN(len(candidates))]
	default:
		// round_robin：健康分排序后取头（最近失败的排后面，见 keypool/health.go），
		// 游标推进到它之后
		keypool.SortByHealth("zen", candidates)
		picked = candidates[0]
		for i, k := range keys {
			if k == picked {
				ZenKeyIdx = (i + 1) % len(keys)
				break
			}
		}
	}
	return picked
}

// ZenKeyTokenStats 单个 key 的 token 记账：今日/累计消耗（prompt+completion）
// 与跨日日期、最近成功时间。仅内存态。
type ZenKeyTokenStats struct {
	Today      int64
	Total      int64
	Date       string
	LastUsedAt time.Time
}

// RecordZenKeyTokens 记录 key 本次请求消耗的 token，自动处理跨日重置，
// 累计值不重置；同时刷新最近使用时间。tokens<=0 时忽略。
func RecordZenKeyTokens(key string, tokens int64) {
	if key == "" || tokens <= 0 {
		return
	}
	zenKeyMu.Lock()
	today := time.Now().Format("2006-01-02")
	st := zenKeyTokens[key]
	if st.Date != today {
		st.Date = today
		st.Today = 0
	}
	st.Today += tokens
	st.Total += tokens
	st.LastUsedAt = time.Now()
	zenKeyTokens[key] = st
	// 200 是"该 key 现在确实可用"的最强证据：解除停放并清掉退避。
	// 停放到期后的第一次探针若成功，走的正是这里——不停用重试路径，
	// 上游提前恢复时最多 30 分钟就能自动回到轮转。
	delete(zenKeyPark, key)
	zenKeyMu.Unlock()
	MarkZenTokensDirty() // 合批落盘：不在这里同步写文件（热路径）
}

// zen token 记账落盘：记账在每个请求的热路径上，逐请求重写 zen-config.json
// 太重，故只打脏标记，由后台 flusher 合批写盘（kit.DirtyFlusher，与 cline
// 账号池的 markPoolDirtyLocked + startPoolFlusher 同思路）。
// SaveZenConfig 自身会取 zenKeyMu，故 Mark 必须在 zenKeyMu 之外调用。
var zenTokensFlush = kit.NewDirtyFlusher(10*time.Second, SaveZenUsage)

func MarkZenTokensDirty() { zenTokensFlush.Mark() }

// CooldownZenKey 将 key 置为冷却，冷却期内 round-robin 跳过它。
// 返回实际生效的冷却时长（0 = 空 key 未冷却）——
// 调用点的日志必须打印这个值而不是原始解析值，否则"缺头默认 1 分钟 / 24h 上限"
// 的换算不会体现在日志里。
func CooldownZenKey(key string, d time.Duration) time.Duration {
	if key == "" {
		return 0
	}
	if d <= 0 {
		d = time.Minute
	}
	// Retry-After 不可信，必须封顶（2026-10-30 实测）。
	//
	// zen 的 Retry-After 恒等于"距下一个 00:00 UTC 的秒数"（实测 75020/74810/
	// 73790…，全部落在同日 23:59:5x），它是每日窗口的复位倒计时，不是这次限流
	// 的真实恢复时间。实际观测：最后一个 429（RA=20h46m）之后 **18 分钟**就恢复
	// 正常 200 了——按 RA 冷藏 key 会让 6 key 池里的 5 个 key 白停一整天，而池子
	// 其实已经可用。
	//
	// 因此 zen key 的冷却以 ZenRateLimitCooldown 封顶：够久到把流量让给别的 key，
	// 又不至于让一次瞬时节流把整池停到午夜。若整个池都在冷却，PickZenKey 仍会
	// 轮转返回一个 key 继续试探，所以封顶不会造成"无 key 可用"。
	if d > ZenRateLimitCooldown {
		d = ZenRateLimitCooldown
	}
	zenKeyMu.Lock()
	zenKeyCool[key] = time.Now().Add(d)
	zenKeyMu.Unlock()
	keypool.RecordFail("zen", key)
	SaveZenUsage() // 冷却落盘持久化（2026-10-28）：重启后冷却保留
	return d
}

// ZenKeyCooling 查询 key 是否处于冷却期。
func ZenKeyCooling(key string) bool {
	zenKeyMu.Lock()
	defer zenKeyMu.Unlock()
	until, ok := zenKeyCool[key]
	if !ok {
		return false
	}
	if time.Now().After(until) {
		delete(zenKeyCool, key)
		return false
	}
	return true
}

// ZenKeyCooldownUntil 只读查询冷却截止时刻（不清理过期项）。
// 管理面板"Test"命中 429 后用它回报预计恢复时间——上游的 Retry-After 决定
// 冷却时长（上限 24h），不写进日志的话面板是唯一能看到的观测点。
func ZenKeyCooldownUntil(key string) (time.Time, bool) {
	zenKeyMu.Lock()
	defer zenKeyMu.Unlock()
	until, ok := zenKeyCool[key]
	return until, ok
}

// UncoolZenKey 清除 key 的冷却。管理面板"Test"探测成功后调用，语义与 cline
// 账号的"测试成功即复位"一致：一次真实的 2xx 是"该 key 现在能用"的最强证据，
// 比干等 Retry-After 更可信。对未冷却/无关 key 是无害 no-op。
func UncoolZenKey(key string) {
	if key == "" {
		return
	}
	zenKeyMu.Lock()
	delete(zenKeyCool, key)
	zenKeyMu.Unlock()
	SaveZenUsage() // 解除冷却同步落盘：否则重启后 LoadZenUsage 会把盘上的冷却复活
}

// ZenCallOpts 单次上游调用的可选参数（变参：既有 CallZenAPI/CallZenResponsesAPI
// 调用点零改动）。目前只有 pinKey：把本次调用的**所有**尝试固定在一个 key 上。
// 与 ZEN_PIN_KEY 环境变量的区别：那是进程级排障开关，会影响所有并发请求；
// pinKey 只作用于这一次调用（管理面板的 per-key "Test" 按钮），绝不影响正常轮转。
type ZenCallOpts struct {
	PinKey string
}

// ZenKeyStatus 每个 key 的运行时状态（管理面板展示用，key 值打码）。
func ZenKeyStatus() []map[string]any {
	cfg := GetZenConfig()
	keys := cfg.Keys
	nickOf := cfg.KeyNicknames
	// 出口绑定先快照：egress 路径取 zenConfigMu/egressMu，不能与 zenKeyMu 嵌套。
	// （会话快照已随面板会话区块拆除移除：现铸模式下无粘性会话可展示，
	// zenSessions 表仅剩 403 换新闸门在用，见 zen_session.go。）
	egress := ZenEgressSnapshotOf(keys)
	// 每 key 组织 ID 也先快照（zenOrgMu），同样不与 zenKeyMu 嵌套。
	orgs := ZenKeyOrgMap(keys)
	zenKeyMu.Lock()
	defer zenKeyMu.Unlock()
	now := time.Now()
	out := make([]map[string]any, 0, len(keys))
	for i, k := range keys {
		st := map[string]any{
			"index":   i,
			"keyMask": MaskZenKey(k),
			"current": i == ZenKeyIdx%max(len(keys), 1),
			// 路由参与状态（面板"启用"列勾选，勾掉 = 不进入请求轮转）。
			"routingEnabled": ZenKeyRoutingEnabled(k),
			// 昵称（账号列堆叠展示，2026-11-19）：空 = 显示掩码 key。
			"nickname": nickOf[k],
		}
		if ts, ok := zenKeyTokens[k]; ok {
			st["tokensToday"] = ts.Today
			st["tokensTotal"] = ts.Total
			if !ts.LastUsedAt.IsZero() {
				st["lastUsed"] = ts.LastUsedAt.Format(time.RFC3339)
			}
		}
		// 代理绑定（隔离模式，面板编辑用）。stale = 绑定的代理已不在当前
		// 代理池里（被删除/改写），该 key 会被隔离一直跳过，必须提示。
		// 直连哨兵不参与 stale 判定。
		if main, backup, bound := Host.KeyBindingOf(k); bound {
			st["proxyMain"] = main
			st["proxyBackup"] = backup
			st["proxyStale"] = (main != "" && !Host.IsDirect(main) && exitpool.IdxInPool(main) < 0) ||
				(backup != "" && !Host.IsDirect(backup) && exitpool.IdxInPool(backup) < 0)
		}
		// 出口绑定：面板必须能看出"这个 key 为什么不在轮转里"。
		// 没有绑定的 key 在绑定策略下等于停用（见 PickZenKey）。
		// 快照已在进 zenKeyMu 之前算好（egress.go 的锁不与 zenKeyMu 嵌套）。
		if e := egress[i]; e.proxy != "" {
			st["proxy"] = kit.MaskProxyURL(e.proxy)
			st["ProxyIndex"] = e.index
		} else if k == "public" {
			st["proxy"] = "rotating (no key)"
		} else if e.bound {
			st["proxy"] = ""
			st["noEgress"] = true
		}
		// 每 key 组织 ID（x-opencode-org-id 的来源）。空 = 未解析（该头省略）。
		// 面板必须能看出来，否则"为什么这个 key 的请求不带 org 头"无从判断。
		if o := orgs[i]; o.OrgID != "" {
			st["orgID"] = o.OrgID
			st["orgSource"] = o.Source
		}
		if until, cooling := zenKeyCool[k]; cooling && now.Before(until) {
			st["cooling"] = true
			st["cooldownUntil"] = until.Format(time.RFC3339)
		} else {
			st["cooling"] = false
		}
		// 停放状态（日额度耗尽）与冷却分开表达：两者都让 key 退出轮转，
		// 但原因和持续时间差一个量级，面板混在一起会让人误判"抖动"。
		if ps, ok := zenKeyPark[k]; ok && ps.Day == now.UTC().Format("2006-01-02") {
			st["parked"] = true
			st["parkedUntil"] = ps.Until.Format(time.RFC3339)
			st["parkProbes"] = ps.Probes
			st["parkReason"] = ps.Reason
		} else {
			st["parked"] = false
		}
		out = append(out, st)
	}
	return out
}

// PinnedZenKey 取 ZEN_PIN_KEY 指定的固定 key（1-based 序号，如 "2"）。
// 排障/单 key 直测用：所有 attempt 都用该 key，避免轮换污染归因。
// 未设置或越界时返回 ""（正常轮转）。
func PinnedZenKey() string {
	n, err := strconv.Atoi(strings.TrimSpace(os.Getenv("ZEN_PIN_KEY")))
	if err != nil || n < 1 {
		return ""
	}
	keys := GetZenConfig().Keys
	if n > len(keys) {
		return ""
	}
	return keys[n-1]
}
