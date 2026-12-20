package exitpool

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/kit"
)

// ============================================================================
// 代理出口健康度统计（afree 本地功能）
//
// 纯被动口径：只记录真实上游请求的"出口成败"，不做任何后台探活。成败判定与
// CooldownUpstreamProxy 完全同源 —— 传输层成功（拨号 + CONNECT/SOCKS + TLS）
// 算在线，传输层报错算失败；上游 4xx/5xx 是上游的问题，不扣代理的分；客户端
// 取消（context 取消/截止）不计入任何一端。
//
// 2026-11-03 用户定：面板「代理测试」的手动探测样本（proxy_probe.go 的
// recordProxyTestOutcome）也计入本统计（在线率/最近在线率/平均握手延迟），
// 但**不带 strike 计数与冷却**——统计归统计，路由归人。
//
// 键是备注名（RuleKeyOf，2026-11-26 用户定备注名唯一主键）：订阅换端口
// 统计不失配；代理被删除（别名不在池）时随池清理剪除。不再沿用旧"编辑池
// 即整体清零"口径——那正是订阅刷新丢统计的根源。
//
// 落盘独立的 proxy-state.json（2026-10-31 从 proxy-config.json 的 health 段
// 拆出——它是随请求高频变化的使用痕迹，留在配置文件里会干扰外部对配置变更
// 的监测）：内存记账 + 脏标记 + 60s 周期原子落盘，重启续算。（旧文件 health
// 段的一次性迁移已随清理移除；从旧版升级的部署改用「升级前导出含统计的备份
// → 新版导入」路径还原。）
// ============================================================================

const (
	// RecentN 最近窗口大小：最近 N 次尝试的成败环形样本。
	RecentN = 50
	// proxyHealthFlushInterval 落盘周期。进程被 kill 时最多丢这个窗口的数据。
	proxyHealthFlushInterval = 60 * time.Second
	// proxyTransportCooldown 传输层失败后该出口退出轮转的时长（**全局层**：
	// 建连阶段失败 60s 窗口 N-strike 后触发，2026-10-31 用户定 2-strike、
	// 2026-11-08 用户定阈值改 PROXY_COOLDOWN_STRIKES 可配默认 3——单次网络
	// 抖动（如唯一凭据的一次拨号失败）不再把出口对全部平台冷却；短冷却能跳过
	// 真死节点又快速自愈，长冷却会让几次慢请求毒化整个池。
	proxyTransportCooldown = 2 * time.Minute
	// proxyPlatformCooldown 平台级冷却时长（2026-10-30 用户定 10 分钟）：隧道后
	// 流错误 N-strike 触发。封禁（如 codebuddy 封出口 IP）存续期以小时/天计，
	// 10 分钟显著减少循环期的无效重试；代价是解封后最多 10 分钟才恢复，可接受。
	proxyPlatformCooldown = 10 * time.Minute
)

// IsTransportLayerFailure err 是否为传输层失败（拨号 / CONNECT / SOCKS / TLS
// 握手、连接被重置或 EOF）。判定口径与 cline/zen 的冷却同源：
//
//   - 传输层失败 → 出口不可用，该代理应退出轮转；
//   - 各平台的 HTTP 状态类错误（429/5xx/4023）→ 上游返回了响应，出口是通的，
//     冷却好节点正是 09-16「stop poisoning exits on upstream-side failures」
//     要避免的事。
//
// 各平台包有各自的 HTTPError 类型（字段一致、类型不同），这里按类型排除；
// 其余（网络级）一律视为传输层失败。
// TitleMethod 把 HTTP 方法标题化为 net/http *url.Error 的形态（"POST"→"Post"）。
// 自有实现替代已弃用的 strings.Title（2026-12-14 治理）：仅 ASCII 方法名，
// 首字母大写、其余小写，空串原样返回。与 IsUpstreamSideStreamFailure 的
// 前缀判别同形——改此处必须保证输出形态不变，判别侧改归一后双认该形态。
func TitleMethod(method string) string {
	if method == "" {
		return method
	}
	b := []byte(strings.ToLower(method))
	if b[0] >= 'a' && b[0] <= 'z' {
		b[0] -= 'a' - 'A'
	}
	return string(b)
}

// IsUpstreamSideStreamFailure err 是否为"隧道已建通之后"的流错误。
//
// 判据：Go 的 *url.Error 形如 `Post "https://host/path": <cause>` —— 出现
// 「方法 + URL」前缀，说明拨号 + CONNECT/SOCKS + TLS 已经走通、请求已发出，
// 出口隧道本身是好的；失败发生在隧道之后的流上（上游主动关连接 / 对端重置 /
// 空闲连接被掐）。这类错误的责任在上游或链路中段，**不能判定为出口代理不可用**。
//
// 反例（仍要冷却，不含这些关键词）：`dial tcp …: i/o timeout`、
// `proxyconnect tcp: …`、`socks5 …` —— 都发生在建连阶段。
//
// TLS 归平台级（2026-10-31 用户定）：端到端 TLS 握手发生在 CONNECT/SOCKS
// 隧道建立**之后**——`net/http: TLS handshake timeout`、`tls: handshake
// failure` 等说明隧道本身是通的，超时多半是链路中段或目标侧抖动，不是出口
// 死了，不该全局冷却。
//
// 2026-10-30 用户报：`Post "https://www.codebuddy.ai/v2/chat/completions": EOF`
// 把一直在线的 10106 出口冷却了 2 分钟，而绑同一出口的其它凭据照常通。
func IsUpstreamSideStreamFailure(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	// 前缀归一加固（2026-12-14）：方法部分提取后与大写常量 EqualFold 比较，
	// Title 形态（"Post"）与原始大写形态（"POST"）双认——观测副本若误用
	// 原始方法名构造也不再静默 miss。原硬编码六前缀改为同一判据。
	space := strings.IndexByte(msg, ' ')
	if space <= 0 {
		return false
	}
	switch {
	case strings.EqualFold(msg[:space], "POST"),
		strings.EqualFold(msg[:space], "GET"),
		strings.EqualFold(msg[:space], "PUT"),
		strings.EqualFold(msg[:space], "HEAD"),
		strings.EqualFold(msg[:space], "PATCH"),
		strings.EqualFold(msg[:space], "DELETE"):
	default:
		return false
	}
	if !strings.HasPrefix(msg[space:], " \"") {
		return false
	}
	_, cause, ok := strings.Cut(msg, "\": ")
	if !ok {
		return false
	}
	// 建连阶段的关键词优先命中：隧道还没建起来就失败，责任在出口（要冷却），
	// 即使 cause 里恰好带着 EOF（例如 `proxyconnect tcp: EOF`）。注意 TLS
	// 不在此列——见上方注释，端到端 TLS 错误归平台级。
	for _, s := range []string{
		"dial tcp", "dial unix", "proxyconnect", "socks", "no such host",
		"connect:", "connection refused", "network is unreachable",
		"no route to host", "i/o timeout", "context deadline exceeded",
	} {
		if strings.Contains(cause, s) {
			return false
		}
	}
	for _, s := range []string{
		"EOF", "connection reset by peer", "broken pipe",
		"http: server closed idle connection", "server closed the connection", "stream closed",
		"tls", "TLS", "handshake",
	} {
		if strings.Contains(cause, s) {
			return true
		}
	}
	return false
}

// ============================================================================
// 失败 strike 计数（2026-10-31 重构）：
//
//   - 计数键 failKey(kind, proxyURL)：平台层 kind 为平台标识；全局层 kind 为
//     空串——全局失败与平台失败天然不互相凑数。
//   - **只在 RecordProxyOutcome 一处记账**（RecordExitFailure）。cline/zen 的
//     请求循环里也调 ShouldCooldownExit，但那是**纯查询**（算上本次是否达
//     阈值），不写计数——否则同一次失败会被循环 + RecordProxyOutcome 记两次，
//     2-strike 退化为 1-strike（2026-10-31 修复的存量 bug）。
//   - 全局层（建连失败）与平台层（隧道后流错误）都是窗口内 N-strike 触发
//     （N 由 PROXY_COOLDOWN_STRIKES 控制，默认 3）。
//     （2026-10-31 用户定）：单次网络抖动不再把唯一可用出口全局冷却 2 分钟。
//
// ============================================================================
const (
	StreamFailWindow = 60 * time.Second
	// proxyStreamFailThresholdDefault 触发冷却所需的失败次数默认值（60s 窗口内）。
	// 由 PROXY_COOLDOWN_STRIKES 覆盖，默认 3（2026-11-08 用户定）——单次偶发
	// 抖动后还有两次机会再试，避免出口被两次紧邻抖动判死。
	proxyStreamFailThresholdDefault = 3
)

// proxyCooldownStrikes 冷却触发的失败次数：读 PROXY_COOLDOWN_STRIKES，
// 非法值（<1）回落默认 3。启动期读一次即可，热改不影响在途计数。
func proxyCooldownStrikes() int {
	if n, ok := kit.EnvInt("PROXY_COOLDOWN_STRIKES"); ok && n >= 1 {
		return n
	}
	return proxyStreamFailThresholdDefault
}

var (
	streamFailMu sync.Mutex
	streamFails  = map[string][]time.Time{}
)

// failKey strike 计数键：kind 为空 = 全局层。
func failKey(kind, proxyURL string) string { return kind + "\x00" + proxyURL }

// ProxyFailStrike 记一次失败，返回是否达到冷却门限（达到即清零，避免窗口内
// 反复冷却）。只在 RecordExitFailure 中调用——记账单点，防双计。
func ProxyFailStrike(key string) bool {
	now := time.Now()
	streamFailMu.Lock()
	defer streamFailMu.Unlock()
	return proxyFailStrikeLocked(key, now)
}

// proxyFailStrikeLocked 已持锁的记录+判定。
func proxyFailStrikeLocked(key string, now time.Time) bool {
	threshold := proxyCooldownStrikes()
	kept := make([]time.Time, 0, threshold+1)
	for _, t := range streamFails[key] {
		if now.Sub(t) <= StreamFailWindow {
			kept = append(kept, t)
		}
	}
	kept = append(kept, now)
	if len(kept) >= threshold {
		delete(streamFails, key) // 触发即清零，避免窗口内反复冷却
		return true
	}
	streamFails[key] = kept
	return false
}

// ProxyFailStrikePending 非变异查询：算上"本次"失败是否达到门限。供请求
// 循环里先于 RecordProxyOutcome 的判定使用（只判不记，见 failKey 注释）。
func ProxyFailStrikePending(key string) bool {
	now := time.Now()
	threshold := proxyCooldownStrikes()
	streamFailMu.Lock()
	defer streamFailMu.Unlock()
	n := 0
	for _, t := range streamFails[key] {
		if now.Sub(t) <= StreamFailWindow {
			n++
		}
	}
	return n+1 >= threshold
}

// ClearFailStrikes 清掉某出口的全部失败计数（全局 + 各平台）。手动解禁用。
func ClearFailStrikes(proxyURL string) {
	suffix := "\x00" + proxyURL
	streamFailMu.Lock()
	defer streamFailMu.Unlock()
	for k := range streamFails {
		if strings.HasSuffix(k, suffix) {
			delete(streamFails, k)
		}
	}
}

// RecordExitFailure 记一次出口失败（唯一记账点），达到门限时返回冷却作用域
// （"global"/"platform"），否则空串。
func RecordExitFailure(kind, proxyURL string, err error) string {
	if err == nil || !IsTransportLayerFailure(err) {
		return ""
	}
	if IsUpstreamSideStreamFailure(err) {
		if ProxyFailStrike(failKey(kind, proxyURL)) {
			return "platform"
		}
		return ""
	}
	if ProxyFailStrike(failKey("", proxyURL)) {
		return "global"
	}
	return ""
}

// ShouldCooldownExit err 是否应当让该出口退出轮转，以及**冷却的作用范围**。
// 返回 (scope, ok)：scope = "global"（建连失败 N-strike，出口对谁都死）或
// "platform"（隧道后流错误达成 N-strike，大概率是目标封了出口 IP）；
// ok=false = 不冷却（上游响应类错误、未达门限的失败）。
//
// **本函数不写任何计数**：cline/zen 请求循环用它做即时判定（本次算第 N 次，
// 随后的 RecordProxyOutcome 才真正记账并触发冷却），二者对同一次失败的结论
// 一致，冷却动作幂等。
func ShouldCooldownExit(kind, proxyURL string, err error) (string, bool) {
	if err == nil || !IsTransportLayerFailure(err) {
		return "", false
	}
	if IsUpstreamSideStreamFailure(err) {
		if ProxyFailStrikePending(failKey(kind, proxyURL)) {
			return "platform", true
		}
		return "", false
	}
	if ProxyFailStrikePending(failKey("", proxyURL)) {
		return "global", true
	}
	return "", false
}

func IsTransportLayerFailure(err error) bool {
	if err == nil {
		return false
	}
	if IsTransportFailureExtras != nil && !IsTransportFailureExtras(err) {
		return false
	}
	return true
}

// IsTransportFailureExtras 平台错误类型的传输层判定钩子（装配根注入：
// cline.StatusError / other.HTTPError 等平台语义错误非传输层失败；nil = 全按传输层）。
var IsTransportFailureExtras func(err error) bool

// StreamFailMuPtr 流失败 strike 锁指针（测试白盒）。
var StreamFailMuPtr = &streamFailMu

// StreamFailsPtr strike 表指针（测试白盒）。
var StreamFailsPtr = &streamFails

// HealthEntry 单个代理的累计 + 最近窗口记账。键 = 备注名（RuleKeyOf）。
type HealthEntry struct {
	Attempts  int64     `json:"attempts"`
	Successes int64     `json:"successes"`
	Recent    []bool    `json:"recent"` // 最近 N 次结果，旧→新
	LastOK    time.Time `json:"lastOk,omitempty"`
	// HSCount/HSSumMs 握手延迟累计（仅成功尝试）：Do 返回时刻减调用时刻，
	// 口径=TCP+TLS+CONNECT 隧道建立耗时，不含上游首字节/任务时长。
	// 失败尝试不记——超时熔断的秒级耗时会污染平均值，失败已有在线率覆盖。
	HSCount int64 `json:"hsCount,omitempty"`
	HSSumMs int64 `json:"hsSumMs,omitempty"`
}

func (e *HealthEntry) RecentOK() int {
	n := 0
	for _, ok := range e.Recent {
		if ok {
			n++
		}
	}
	return n
}

var (
	healthMu    sync.Mutex
	healthStats = map[string]*HealthEntry{}
	healthDirty bool
	healthSeq   uint64 // 每次置脏自增；Flush 只在自己捕获的序号未变时清脏位
	healthOnce  sync.Once
	// proxyHealthFileMu 串行化对 proxy-state.json 的写（flush 循环与
	// ResetHealthStats 的同步 flush 可能并发进入写文件段）。
	proxyHealthFileMu sync.Mutex
)

type HealthFile struct {
	SavedAt time.Time               `json:"savedAt"`
	Proxies map[string]*HealthEntry `json:"proxies"`
	// Tests 面板「代理测试」按钮的最近读数（proxy_probe.go，2026-11-03）。
	// 与统计同文件同清零语义：编辑池即随 ResetHealthStats 清空。
	Tests map[string]*TestEntry `json:"tests,omitempty"`
	// ManualCooled 手动冷却出口表（键=池内完整 URL，2026-11-04 用户定持久化）：
	// 内存真相是 proxyManualCooled（按索引），落盘换 URL 键——索引随池编辑位移，
	// URL 键在池回归后仍能对上。编辑池时随 ResetHealthStats 清空。
	ManualCooled map[string]bool `json:"manualCooled,omitempty"`
}

// healthPath 独立健康统计文件（使用痕迹，不进配置监测集合）。
func healthPath() string { return kit.ResolveDataPath("proxy-state.json") }

// RecordProxyOutcome 记一次出口成败。kind 为平台标识（cline/zen/or/th/
// other/trae/wb，见各调用点），决定平台级冷却的作用范围。proxyURL 为空 = 直连
// 出口，不是代理，不记。err 非空且源自 context 取消/截止（客户端放弃）时同样
// 不记 —— 与现有冷却判据的"ctx 取消不冷却"口径一致。
// hsMs 握手耗时（毫秒）：调用方 Do 前后 time.Since；仅 ok=true 时记入平均，
// 失败/直连/取消路径传 0 即可。
func RecordProxyOutcome(kind, proxyURL string, ok bool, err error, hsMs int64) {
	if proxyURL == "" {
		return
	}
	if err != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
		return
	}
	// 传输层失败：按归因决定冷却范围（2026-10-30 平台粒度；2026-10-31 全局层
	// 也 2-strike）。strike 记账只在这一处发生——cline/zen 请求循环的
	// ShouldCooldownExit 是纯查询，同一次失败不会被记两次。
	//   - 建连阶段失败 2-strike → 全局冷却：出口本身不可用，对谁都死；
	//   - 隧道后流错误达成 2-strike → 只冷却失败发生的平台：大概率是目标封了
	//     出口 IP（如 codebuddy 封 Oracle 段），绑同一出口的其它平台无感。
	if !ok {
		if scope := RecordExitFailure(kind, proxyURL, err); scope != "" {
			if poolURL, idx := PoolRowByRaw(proxyURL); idx >= 0 {
				if scope == "global" {
					CooldownUpstreamProxy(idx, proxyTransportCooldown)
					log.Printf("[exit-cooldown] %s exit %s cooled %v globally (transport failure: %v)",
						kind, kit.MaskProxyURL(proxyURL), proxyTransportCooldown, err)
				} else {
					CooldownUpstreamProxyFor(kind, idx, proxyPlatformCooldown)
					log.Printf("[exit-cooldown] %s exit %s cooled %v platform-scoped (upstream-side stream error: %v)",
						kind, kit.MaskProxyURL(proxyURL), proxyPlatformCooldown, err)
				}
				// 差分自动故障转移（2026-11-24 用户定）：平台级与全局冷却均
				// 触发异步判定——出口死仅改绑不排除，目标风控排除+改绑。
				// 开关关/kind 无映射在入口直接返回；strike 门控天然限频。
				go OnExitFailure(kind, poolURL, err)
			}
		}
	}
	EnsureHealthLoaded()

	// 无备注名的行不记账（2026-11-26 用户定口径，2026-11-27 审计 C 落实：
	// 原 `key == ""` 守卫恒假——RuleKeyOf 对无备注输入原样返回非空，注释与
	// 行为相反）。订阅/面板保存已拒绝无备注行，此守卫只拦手改配置的存量行；
	// 直连哨兵无备注但属合法统计键，显式豁免。
	if a := AliasOf(proxyURL); a == "" && proxyURL != ProxyRuleDirectKey {
		return
	}
	key := RuleKeyOf(proxyURL)
	healthMu.Lock()
	e := healthStats[key]
	if e == nil {
		e = &HealthEntry{}
		healthStats[key] = e
	}
	e.Attempts++
	if ok {
		e.Successes++
		e.LastOK = time.Now()
		if hsMs > 0 {
			e.HSCount++
			e.HSSumMs += hsMs
		}
	}
	e.Recent = append(e.Recent, ok)
	if len(e.Recent) > RecentN {
		e.Recent = e.Recent[len(e.Recent)-RecentN:]
	}
	healthDirty = true
	healthSeq++
	healthMu.Unlock()
}

// ResetHealthStats 整体清空统计（保留给测试与"清空统计"面板按钮）。
// 同步落盘空文件，避免崩溃后旧统计复活。延迟测试读数同键、同语义，一并
// 清空（2026-11-03）。
func ResetHealthStats() {
	EnsureHealthLoaded()
	healthMu.Lock()
	healthStats = map[string]*HealthEntry{}
	healthDirty = true
	healthSeq++
	healthMu.Unlock()
	testMu.Lock()
	testStats = map[string]*TestEntry{}
	testMu.Unlock()
	FlushHealth()
}

// PruneHealthForPool 按池剪除统计（2026-11-26 用户定备注名主键）：键的备注
// 名仍在池内 → 保留（订阅换端口统计连续）；已删除代理的条目剪除。替代旧
// "编辑池即整体清零"口径。延迟测试读数同键同剪。
func PruneHealthForPool(pool []string) {
	EnsureHealthLoaded()
	healthMu.Lock()
	for k := range healthStats {
		if !ruleKeyInPool(k, pool) {
			delete(healthStats, k)
		}
	}
	healthDirty = true
	healthSeq++
	healthMu.Unlock()
	testMu.Lock()
	for k := range testStats {
		if !ruleKeyInPool(k, pool) {
			delete(testStats, k)
		}
	}
	testMu.Unlock()
}

func EnsureHealthLoaded() {
	healthOnce.Do(func() {
		loadHealth()
		go StartHealthFlushLoop()
	})
}

// HealthBackupSnapshot 统计快照（配置备份 state 段，2026-11-01）。
func HealthBackupSnapshot() *HealthFile {
	EnsureHealthLoaded()
	healthMu.Lock()
	out := HealthFile{
		SavedAt: time.Now(),
		Proxies: make(map[string]*HealthEntry, len(healthStats)),
	}
	for k, e := range healthStats {
		if e == nil {
			continue
		}
		cp := *e
		out.Proxies[k] = &cp
	}
	healthMu.Unlock()
	testMu.Lock()
	if len(testStats) > 0 {
		out.Tests = make(map[string]*TestEntry, len(testStats))
		for k, t := range testStats {
			cp := *t
			out.Tests[k] = &cp
		}
	}
	testMu.Unlock()
	// 手动冷却表随备份带出（URL 键）。
	out.ManualCooled = SnapshotManualCooled()
	return &out
}

// ImportHealthBackup 统计导入（配置备份还原）：整体替换真身并立即落盘。
// 导入键统一 rekey 到备注名主键（2026-11-27 审计 E2）：旧版备份是 URL 键，
// 原样入库后与新版写入的备注名键并存——快照/重排按 RuleKeyOf 查询全部落空，
// 成为不可见孤儿。同名（RuleKeyOf 相同）多键合并，与 loadHealth 同口径。
func ImportHealthBackup(f *HealthFile) {
	EnsureHealthLoaded()
	healthMu.Lock()
	next := make(map[string]*HealthEntry, len(f.Proxies))
	for k, e := range f.Proxies {
		if e == nil {
			continue
		}
		cp := *e
		nk := RuleKeyOf(k)
		if exist, ok := next[nk]; ok {
			exist.Attempts += cp.Attempts
			exist.Successes += cp.Successes
			exist.HSCount += cp.HSCount
			exist.HSSumMs += cp.HSSumMs
			if len(cp.Recent) > len(exist.Recent) {
				exist.Recent = cp.Recent
			}
			continue
		}
		next[nk] = &cp
	}
	healthStats = next
	healthDirty = true
	healthSeq++
	healthMu.Unlock()
	testMu.Lock()
	nextTests := make(map[string]*TestEntry, len(f.Tests))
	for k, t := range f.Tests {
		if t == nil {
			continue
		}
		cp := *t
		nk := RuleKeyOf(k)
		if _, dup := nextTests[nk]; !dup {
			nextTests[nk] = &cp
		}
	}
	testStats = nextTests
	testMu.Unlock()
	// 手动冷却表随备份还原（URL 键 → 索引键）。导入语义是整体替换不是合并
	// （2026-12-06 审计 E3 落实）：先清空本机表再按备份恢复——备份没带该段
	// （旧备份）= 清空；此前 RestoreManualCooled 只加不减，旧标记跨导入存活。
	ClearManualCooled()
	RestoreManualCooled(f.ManualCooled)
	FlushHealth()
}
func loadHealth() {
	path := healthPath()
	raw, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("proxy health: read %s: %v (starting empty)", path, err)
			return
		}
		// 首启无文件（审计记录项）：raw 为 nil，直接空表启动——不该走下面的
		// Unmarshal(nil) 打 "parse failed" 噪声日志，也没有可改名留证的文件。
		return
	}
	var f HealthFile
	if err := json.Unmarshal(raw, &f); err != nil {
		// 坏文件防护与各 config 文件同款：改名留证，空表启动。
		stamp := time.Now().Format("20060102-150405")
		if renErr := os.Rename(path, path+".corrupt-"+stamp); renErr == nil {
			log.Printf("proxy health: corrupt JSON at %s; moved to %s.corrupt-%s", path, path, stamp)
		}
		log.Printf("proxy health: parse failed: %v (starting empty)", err)
		return
	}
	absorbHealthStats(f.Proxies, path)
	// tests 段（延迟测试读数）随同恢复；旧文件无该段 → 空表。
	testMu.Lock()
	nextTests := make(map[string]*TestEntry, len(f.Tests))
	for k, t := range f.Tests {
		if t == nil {
			continue
		}
		nextTests[k] = t
	}
	// 存量 URL 键 rekey 为备注名（与统计段同口径，2026-11-26 主键迁移）。
	rekeyed := make(map[string]*TestEntry, len(nextTests))
	for k, t := range nextTests {
		nk := RuleKeyOf(k)
		if _, dup := rekeyed[nk]; !dup {
			rekeyed[nk] = t
		}
	}
	testStats = rekeyed
	testMu.Unlock()
	if len(rekeyed) > 0 {
		log.Printf("proxy health: restored %d latency test entry(s) from %s", len(rekeyed), path)
	}
	// 手动冷却表随同恢复（URL 键 → 内存索引键；池内不存在的 URL 丢弃）。
	RestoreManualCooled(f.ManualCooled)
}

// absorbHealthStats 把读出的统计表灌入内存（Recent 截断 + 存量 URL 键迁移
// 为备注名键 + 日志）。同备注名多键（迁移期遗留）合并进首条。
func absorbHealthStats(stats map[string]*HealthEntry, from string) {
	next := make(map[string]*HealthEntry, len(stats))
	for _, e := range stats {
		if e == nil {
			continue
		}
		if len(e.Recent) > RecentN {
			e.Recent = e.Recent[len(e.Recent)-RecentN:]
		}
	}
	for k, e := range stats {
		if e == nil {
			continue
		}
		nk := RuleKeyOf(k)
		// 同名合并不做 nk != k 限制（2026-11-27 审计 E2）：旧 URL 键与备注名
		// 键并存时，map 迭代先到者占位、后到者若 nk==k 会整体覆盖先合并的
		// 条目（Attempts/HS 随机丢失）。统一"已有同名键就合并"，nk==k 时
		// next[nk] 必然是本次尚未写入的同源条目（map 迭代每键恰一次）。
		if exist, ok := next[nk]; ok {
			// 同名合并：累计字段相加，Recent 取更长一条。
			exist.Attempts += e.Attempts
			exist.Successes += e.Successes
			exist.HSCount += e.HSCount
			exist.HSSumMs += e.HSSumMs
			if len(e.Recent) > len(exist.Recent) {
				exist.Recent = e.Recent
			}
			continue
		}
		next[nk] = e
	}
	healthStats = next
	log.Printf("proxy health: restored %d proxy stat(s) from %s", len(healthStats), from)
}

func StartHealthFlushLoop() {
	ticker := time.NewTicker(proxyHealthFlushInterval)
	for range ticker.C {
		FlushHealth()
	}
}

// flushHealth 脏标记落盘；无变化时是 no-op。调用方可在锁外并发调用。
func FlushHealth() {
	healthMu.Lock()
	if !healthDirty {
		healthMu.Unlock()
		return
	}
	seq := healthSeq
	out := HealthFile{
		SavedAt: time.Now(),
		Proxies: make(map[string]*HealthEntry, len(healthStats)),
	}
	for k, e := range healthStats {
		cp := *e
		out.Proxies[k] = &cp
	}
	// 脏位在落盘成功后才清（2026-12-14 P2-b）：此前先清后写、无错误感知，
	// 磁盘满/rename 被拒时本批健康变更在无新变更时永久丢失。
	testMu.Lock()
	if len(testStats) > 0 {
		out.Tests = make(map[string]*TestEntry, len(testStats))
		for k, t := range testStats {
			cp := *t
			out.Tests[k] = &cp
		}
	}
	testMu.Unlock()
	// 手动冷却表随同落盘（内存索引键 → URL 键；越界索引忽略）。
	out.ManualCooled = SnapshotManualCooled()
	healthMu.Unlock()

	// 直接原子写独立文件，不再经过 proxy-config.json（配置文件保持"仅用户
	// 操作才变"，外部监测配置变更不被健康统计噪声淹没）。
	proxyHealthFileMu.Lock()
	defer proxyHealthFileMu.Unlock()
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		log.Printf("proxy health: marshal: %v", err)
		return
	}
	if err := kit.AtomicWriteFileErr(healthPath(), raw); err != nil {
		log.Printf("proxy health: write: %v (dirty retained)", err)
		return
	}
	healthMu.Lock()
	if healthSeq == seq {
		healthDirty = false
	}
	healthMu.Unlock()
}

// proxyHealthSnapshot 面板用的每代理统计表。以当前代理池为基准逐行输出
// （没被用过/没数据的代理也在列，读数为 null），已删除代理的孤儿条目不出现。
// URL 一律打码（凭据 → ***），别名保留在 fragment 里由前端 egLabel 提取。
func HealthSnapshot() []map[string]any {
	EnsureHealthLoaded()
	cfg := GetPool()
	cooldowns := CooldownStatus()

	healthMu.Lock()
	defer healthMu.Unlock()

	out := make([]map[string]any, 0, len(cfg.Proxies))
	for _, raw := range cfg.Proxies {
		row := map[string]any{
			"proxy":   kit.MaskProxyURL(raw),
			"cooling": false,
		}
		if until, cooling := cooldowns[raw]; cooling {
			row["cooling"] = true
			row["coolingUntil"] = until
		}
		// 平台级冷却（kind -> 截止）：随行输出，前端把在线率徽章换成 ∞。
		if idx := IdxInPool(raw); idx >= 0 {
			var pcList []map[string]any
			for _, pc := range PlatformCooldowns(idx) {
				pcList = append(pcList, map[string]any{"kind": pc.Kind, "until": pc.Until.UTC().Format(time.RFC3339)})
			}
			if len(pcList) > 0 {
				row["platformCooling"] = pcList
			}
		}
		if e := healthStats[RuleKeyOf(raw)]; e != nil {
			row["attempts"] = e.Attempts
			row["successes"] = e.Successes
			if e.Attempts > 0 {
				row["rate"] = float64(e.Successes) / float64(e.Attempts)
			}
			if e.HSCount > 0 {
				row["avgHsMs"] = float64(e.HSSumMs) / float64(e.HSCount)
				row["hsCount"] = e.HSCount
			}
			row["recentTotal"] = len(e.Recent)
			row["recentOK"] = e.RecentOK()
			if len(e.Recent) > 0 {
				row["recentRate"] = float64(e.RecentOK()) / float64(len(e.Recent))
			}
			if !e.LastOK.IsZero() {
				row["lastOk"] = e.LastOK.UTC().Format(time.RFC3339)
			}
		}
		// 延迟测试最近读数随行输出（proxy_probe.go，2026-11-03）。零样本行
		// 也要带——它正是「冷却显示冻结」事故里最需要跟随后端的那类行。
		testMu.Lock()
		te := testStats[RuleKeyOf(raw)]
		testMu.Unlock()
		if te != nil {
			row["test"] = map[string]any{
				"ok":       te.Ok,
				"minMs":    te.MinMs,
				"medianMs": te.MedianMs,
				"samples":  te.Samples,
				"err":      te.Err,
				"at":       te.At.UTC().Format(time.RFC3339),
			}
		}
		out = append(out, row)
	}
	return out
}

// idxByPanelID 面板健康表行 → 池内索引。健康表里的 proxy 是打码 URL
// （凭据不可回传给前端），所以这里按"打码后相等"匹配；也兼容原始 URL 与
// 备注名（IdxInPool）。找不到返回 -1。
func IdxByPanelID(id string) int {
	_, idx := PanelRowByID(id)
	return idx
}

// PanelRowByID 在**同一份池快照**里按面板行 ID 解析出当前 URL 与下标
// （打码 URL / 原始 URL / 备注名均可）。分两步各取一次池快照在缩池窗口内
// 会下标越界或清错出口（2026-12-13 审计）。
func PanelRowByID(id string) (string, int) {
	if id == "" {
		return "", -1
	}
	poolLock.Lock()
	defer poolLock.Unlock()
	cfg := pool
	if cfg == nil {
		return "", -1
	}
	for i, p := range cfg.Proxies {
		if kit.MaskProxyURL(p) == id {
			return p, i
		}
	}
	idx := idxInPoolConfig(cfg, id)
	if idx < 0 {
		return "", -1
	}
	return cfg.Proxies[idx], idx
}

// ClearByPanelID 手动解禁某出口：清全局冷却、全部平台的平台级冷却、
// 全部失败 strike 计数。2026-10-31 用户定：单次网络抖动误冷却（尤其出口是
// 唯一可用出口时）应可即时恢复，不必干等冷却到期。
// 入参支持面板健康表的打码 URL、原始 URL 与备注名——strike 计数键是原始
// URL，所以先解析回池内原始条目再清。
func ClearByPanelID(id string) string {
	raw := id
	if row, idx := PanelRowByID(id); idx >= 0 {
		raw = row
		ClearCooldownsAt(idx)
	}
	ClearFailStrikes(raw)
	// 解禁即同步落盘（manualCooled 段少一条；无论 idx 命中与否都刷——幂等）。
	FlushHealthManual()
	return raw
}

// FlushHealthManual 手动冷却/解禁的同步落盘：不受 healthDirty 门控
// （手动标记不产生统计脏位），直接组装全量快照原子写 proxy-state.json。
// 与统计共用文件与文件锁，写频极低（仅面板按钮触发），无性能顾虑。
func FlushHealthManual() {
	proxyHealthFileMu.Lock()
	defer proxyHealthFileMu.Unlock()
	EnsureHealthLoaded()
	healthMu.Lock()
	out := HealthFile{
		SavedAt: time.Now(),
		Proxies: make(map[string]*HealthEntry, len(healthStats)),
	}
	for k, e := range healthStats {
		if e == nil {
			continue
		}
		cp := *e
		out.Proxies[k] = &cp
	}
	healthMu.Unlock()
	testMu.Lock()
	if len(testStats) > 0 {
		out.Tests = make(map[string]*TestEntry, len(testStats))
		for k, t := range testStats {
			cp := *t
			out.Tests[k] = &cp
		}
	}
	testMu.Unlock()
	out.ManualCooled = SnapshotManualCooled()
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		log.Printf("proxy health: marshal (manual): %v", err)
		return
	}
	// P2-b 同口径：手动落盘失败靠日志感知（无脏位门控，靠面板操作重试语义）。
	if err := kit.AtomicWriteFileErr(healthPath(), raw); err != nil {
		log.Printf("proxy health: write (manual): %v", err)
	}
}

// handleProxyCooldownSet POST /admin/api/proxypool/cooldown/set
// body: {"proxy": "<打码 URL/原始 URL/备注名>", "kind": "global"|"cline"|"zen"|...（空=global）,
//
//	"minutes": 10} 或 {"manual": true}
//

// HealthMu 健康统计锁指针（测试白盒）。
func HealthMu() *sync.Mutex { return &healthMu }

// SetHealthStatsForTest 测试替换统计真身。
func SetHealthStatsForTest(stats map[string]*HealthEntry) {
	healthMu.Lock()
	healthStats = stats
	healthMu.Unlock()
}

// HealthStatsForTest 统计真身读（测试白盒）。
func HealthStatsForTest() map[string]*HealthEntry {
	healthMu.Lock()
	defer healthMu.Unlock()
	return healthStats
}

// HealthDirtyFlag dirty 位读数（测试恢复用）。
func HealthDirtyFlag() bool { return healthDirty }

// SetHealthDirtyForTest dirty 位写入（测试恢复用）。
func SetHealthDirtyForTest(v bool) { healthDirty = v }

var HealthOncePtr = &healthOnce
