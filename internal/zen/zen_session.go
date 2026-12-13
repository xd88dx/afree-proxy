package zen

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"afree-proxy/internal/kit"
)

// ============ zen 会话（2026-10-27 起：每次 API 调用全新） ============
//
// 背景（2026-10-09 实测结论，已被 2026-10-27 观察取代）：zen 免费层的
// 会话门曾被认为是无状态的格式检查——会话 ID 匹配
// ^ses_[0-9a-f]{12}[0-9A-Za-z]{14}$ 即放行。服务端既不检查"见过此 ID"，
// 也不检查时间戳新鲜度：本地铸造的合法格式 ID 三次直连通过（含复用），
// 而旧 sess_ 随机占位因格式不符必然 403 FreeTierError。
// （早期"只有 CLI 收割的会话能用"的结论是被占位 ID 的坏格式混淆了。)
//
// UPDATE 2026-10-27: that stateless conclusion no longer holds for
// repeated traffic. Official CLI multi-observation
// (cline-proxy-audit/cli-multi-observation-2026-10-27.md) shows a
// session reused across unrelated history-less requests gets flagged
// to midnight UTC after the first call passes, while a fresh session
// per CLI run does not. Upstream calls therefore use ZenCallIdentity
// (fresh per API call) below; the sticky store below is legacy,
// kept only for admin snapshot / rotator / tests.
//
// 因此每个 zen key 绑定一个稳定的本地铸造 ses_ ID（kit.MintZenSessionID，
// 结构与 CLI 铸造字节兼容）+ 固定的 ai-sdk 形态 UA；msg_ 请求 ID 仍每次
// 随机。会话表持久化到 zen-config.json 的 sessions 段，重启后沿用同一身份。
//
// 会话失效（FreeTier 403）时本地直接换新：RefreshZenSession（连续 2 次
// 403 触发，1 分钟 key 级退避防热循环）。若 zen 未来收紧门禁（合法格式
// 也被拒），日志里的换新频率会先于用户感知升高——这就是 tripwire。

type ZenSessionEntry struct {
	Session string `json:"session"`
	UA      string `json:"ua"`
	Updated int64  `json:"updated"`
	// CreatedAt 会话创建时间（unix 秒），日志/面板展示年龄用。旧文件曾经的
	// minted/harvestedAt 字段已随 2026-11-05 兼容清理移除（存量部署迁移完毕，
	// 文件里残留的旧键按 JSON 未知字段忽略）。
	CreatedAt int64 `json:"createdAt,omitempty"`
	// RefreshedAt 最近一次"因 403 而被动换新会话"的时间（unix 秒）。
	// 后台巡检/轮换铸造不写它（那是计划内换新），只有 403 触发的换新才写。
	// 用途：识别"换新后很快又 403"的持续性故障——这种 403 换会话救不回来，
	// 继续铸会话只会每次请求白跑一次上游（见 zenForbiddenEscalateWindow）。
	RefreshedAt int64 `json:"refreshedAt,omitempty"`
}

var (
	zenSessMu     sync.Mutex
	zenSessions   = map[string]*ZenSessionEntry{} // zen key -> sticky identity
	zenSessLoaded bool
	// zenSessSaveBlocked 会话文件读取失败（非 ENOENT）时置位：此时内存表是空的，
	// 任何 save 都会把磁盘上读不到的原文件覆盖掉。宁可本次运行不落盘，也不能
	// 销毁可能有价值的数据（重启后重试读取）。
	zenSessSaveBlocked bool
	// zenNativeUA 官方 CLI v2 的 UA（会话粘性与轮换列表共用）。
	// 2026-10-26 上游实测（3758eb7）：CLI v2 在 chat 与 responses 两条路径
	// 都发 opencode/latest/<版本>/cli；旧 ai-sdk 形态 UA（1.18.35/1.19.3）已不是
	// 官方客户端的 UA，与 v2 TLS 指纹（tls_bun.go）组合会被识别为旧客户端。
	//
	// 2026-11-11 升到 2.2.7（上游 82abe7f）—— 桌面端（Electron UI +
	// opencode-cli.exe 边车）捆绑的运行时版本。安全性依据：两个二进制的
	// Bun 版本完全相同（v1.4.4 / 38afee6c8，strings 逐字核对），
	// 所以 2.2.7 与既有 Bun TLS 指纹（tls_bun.go 采集自 2.1.4）不冲突。
	zenNativeUA = "opencode/latest/2.2.7/cli"
)

// LoadZenSessions 启动时/首次使用时加载持久化会话（只读一次，失败则空跑）。
// 2026-11-15 起会话表迁入 zen-state.json 的 sessions 段（与 Cool/KeyTokens
// 同为运行时状态，不再污染配置文件——配置文件恢复"仅面板操作才变"）：
// state 有值即回填；旧部署的迁移一次性完成——config 里残留的 sessions 段
// 合入（state 没有的 key 才用 config 值）后从 config 清除并写回两个文件。
func LoadZenSessions() {
	zenSessMu.Lock()
	defer zenSessMu.Unlock()
	if zenSessLoaded {
		return
	}
	zenSessLoaded = true

	stateM := func() map[string]*ZenSessionEntry {
		zenStateWriteMu.Lock()
		defer zenStateWriteMu.Unlock()
		return ReadZenUsageFile().Sessions
	}()
	cfgM := func() map[string]*ZenSessionEntry {
		zenFileMu.Lock()
		defer zenFileMu.Unlock()
		return LoadZenConfigFileLocked().Sessions
	}()

	migrated := false
	for k, e := range stateM {
		if e == nil || e.Session == "" {
			continue
		}
		zenSessions[k] = e
	}
	if len(cfgM) > 0 {
		for k, e := range cfgM {
			if e == nil || e.Session == "" {
				continue
			}
			if _, ok := zenSessions[k]; !ok {
				zenSessions[k] = e
			}
		}
		// config 清空 sessions 段（一次性迁移；之后旧键按 JSON 未知字段忽略）
		MutateZenConfigFile(func(f *ZenConfigFileData) {
			f.Sessions = nil
		})
		migrated = true
	}
	if migrated {
		SaveZenSessionsLocked() // 合入结果落 state
		log.Printf("zen sessions: migrated %d legacy config entry(s) into zen-state.json", len(cfgM))
	}
	log.Printf("zen sessions loaded: %d key(s) with sticky identity", len(zenSessions))
}

// SaveZenSessionsLocked 持久化当前会话表（调用方持有 zenSessMu）。
// 只覆盖 zen-state.json 的 sessions 段，Cool/KeyTokens 两段读现文件原样
// 保留（文件级互斥 zenStateWriteMu，与 SaveZenUsage 两个写方互不覆盖）。
func SaveZenSessionsLocked() {
	if zenSessSaveBlocked {
		return
	}
	zenStateWriteMu.Lock()
	defer zenStateWriteMu.Unlock()
	f := ReadZenUsageFile()
	next := make(map[string]*ZenSessionEntry, len(zenSessions))
	for k, v := range zenSessions {
		next[k] = v
	}
	f.Sessions = next
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		log.Printf("zen sessions: marshal: %v", err)
		return
	}
	kit.AtomicWriteFile(ZenUsagePath(), raw)
}

// SaveZenSessions 对外持久化入口（内部写已在锁外调用）。
func SaveZenSessions() {
	zenSessMu.Lock()
	defer zenSessMu.Unlock()
	SaveZenSessionsLocked()
}

// ZenSessionLive 该 key 是否有一个格式合法的粘性会话。本地铸造后所有条目
// 生而合法；保留批量/单点两个入口是为了 PickZenKey 的两段轮转语义不变。
func ZenSessionLive(key string) bool {
	if key == "" {
		return false
	}
	LoadZenSessions()
	zenSessMu.Lock()
	defer zenSessMu.Unlock()
	e := zenSessions[key]
	return e != nil && kit.ValidZenSessionID(e.Session)
}

// ZenSessionSnapshot 每个 key 的会话状态（管理面板展示；session 截断显示）。
type ZenSessionSnapshot struct {
	Minted    bool
	Live      bool
	Session   string
	CreatedAt int64
}

func ZenSessionSnapshotOf(key string) ZenSessionSnapshot {
	LoadZenSessions()
	zenSessMu.Lock()
	defer zenSessMu.Unlock()
	e := zenSessions[key]
	if e == nil {
		return ZenSessionSnapshot{}
	}
	live := kit.ValidZenSessionID(e.Session)
	return ZenSessionSnapshot{
		Minted:    live, // 格式合法即视为 minted（本地铸造是唯一来源）
		Live:      live,
		Session:   kit.Truncate(e.Session, 12),
		CreatedAt: e.CreatedAt,
	}
}

// ZenSessionDesc 供日志使用的会话描述：展示会话年龄——合法格式会话 403
// 意味着寿命/额度窗口到期或门禁收紧，换新频率是门禁变化的 tripwire。
func ZenSessionDesc(key string) string {
	s := ZenSessionSnapshotOf(key)
	switch {
	case s.Session == "":
		return "no session"
	case s.CreatedAt <= 0:
		return "minted (age unknown)"
	default:
		age := time.Since(time.Unix(s.CreatedAt, 0)).Round(time.Minute)
		return fmt.Sprintf("minted %v ago (local)", age)
	}
}

// MintZenSessionEntryLocked 就地刷新条目的会话：新 ID + 新创建时间，
// 并在 UA 缺失时补上客户端指纹。调用方须持有 zenSessMu。
// 请求路径与后台巡检共用，避免两处铸造逻辑漂移。
func MintZenSessionEntryLocked(e *ZenSessionEntry, now time.Time) {
	e.Session = kit.MintZenSessionID()
	e.CreatedAt = now.Unix()
	// 主动铸造＝计划内换新（轮换/首铸），不是对 403 的反应：清掉被动换新
	// 时间戳，让下一次真正的 403 仍能获得一次换新机会。
	e.RefreshedAt = 0
	if e.UA == "" {
		e.UA = zenNativeUA
	}
}

// ZenCallIdentity is the per-API-call identity used by upstream calls
// since 2026-10-27. It mints one fresh session per user API call
// (Cursor, ZCode, OpenClaw, Hermes, Test, compact, Anthropic — all go
// through CallZenAPI/CallZenResponsesAPI, so all get this behaviour),
// reuses that session only for retries of the SAME call, and mints a
// new one if the key switches mid-call or a 403 forces a refresh.
//
// Why fresh per call, not sticky: official CLI v2.1.4 creates a fresh
// session per `run` invocation; within a session it always sends full
// history, and its first turn always includes title calls for that
// session (see cline-proxy-audit/cli-multi-observation-2026-10-27.md).
// The gateway's old sticky session (120 min, persisted, reused across
// unrelated history-less requests) therefore never looks like a real
// CLI session's 2nd call, and upstream flags that pattern to midnight
// UTC after the first call passes — a shadow ban that costs a whole
// day, for zero benefit, since IDEs/agents already send full history
// in every request themselves. Fresh per call costs no extra upstream
// calls (unlike title-call replication, which would triple traffic
// against the free allowance), and it is compatible with stateless
// OpenAI-style clients: history lives in messages, not in the session ID.
// The request ID is still fresh per attempt (CLI semantics: many msg_
// per session), while session/UA stay stable within one call.
type ZenCallIdentity struct {
	byKey map[string][3]string // key -> (session, request, ua); request refreshed per attempt below
}

func NewZenCallIdentity() *ZenCallIdentity {
	return &ZenCallIdentity{byKey: map[string][3]string{}}
}

func (c *ZenCallIdentity) forKey(key string) (sess, req, ua string) {
	if v, ok := c.byKey[key]; ok {
		// Same call, same key: same session, fresh request ID per attempt.
		return v[0], kit.MintZenRequestID(), v[2]
	}
	sess, req, ua = kit.FreshZenIdentity()
	c.byKey[key] = [3]string{sess, req, ua}
	return sess, req, ua
}

// refresh drops the cached identity for key so the next attempt of
// this call mints a fresh session (403 path). It does not touch the
// legacy sticky store.
func (c *ZenCallIdentity) refresh(key string) {
	delete(c.byKey, key)
	// 盖被动换新戳（2026-12-13 Z4 接线）：此前 403 路径只删本请求缓存、
	// 不写 legacy 条目的 RefreshedAt，持续性闸门 ZenSessionRefreshedRecently
	// 在生产恒 false（仅测试直调 RefreshZenSession 才盖戳）。这里与
	// RefreshZenSession 同口径补戳：条目不存在则不建（避免 prune 后复活），
	// 存在则盖戳并落盘。
	LoadZenSessions()
	zenSessMu.Lock()
	if e, ok := zenSessions[key]; ok {
		e.RefreshedAt = time.Now().Unix()
		SaveZenSessionsLocked()
	}
	zenSessMu.Unlock()
}

// PruneZenKeyState 配置变更后清理已移除 key 的运行时状态（会话粘性 + 403 印记）。
// valid 为当前有效 key 集合。
func PruneZenKeyState(valid map[string]bool) {
	zenSessFailedMu.Lock()
	for k := range zenSessFailed {
		if !valid[k] {
			delete(zenSessFailed, k)
		}
	}
	zenSessFailedMu.Unlock()

	zenSessMu.Lock()
	removed := 0
	for k := range zenSessions {
		if !valid[k] {
			delete(zenSessions, k)
			removed++
		}
	}
	if removed > 0 {
		SaveZenSessionsLocked()
	}
	zenSessMu.Unlock()
	if removed > 0 {
		log.Printf("zen sessions pruned: %d removed key(s)", removed)
	}
}

// ============ 403 恢复：本地换新会话 ============
//
// 语义（重构后，替代旧的"连续 2 次 403 + 后台异步换新"）：
//   - 请求路径收到 FreeTier 403 后同步换一次会话（本请求内至多一次，由调用点的
//     sessionRetried 标志保证），随后在**同一 key** 上重试——不再跨 key 扇出。
//     跨 key 扇出是错的：403 针对的是 key/会话，换到别的 key 只会把同一批坏
//     状态扩散到全池，而不是绕过它。
//   - 同 key 换新后仍 403 ⇒ 该 key 会话/额度窗口确实不可用，短暂冷却该 key 并
//     快速失败，不发第三种请求形态。
//   - pinKey（面板 Test）探测完全不触碰会话状态、不冷却、不重试：探测结论只属于
//     那次点击，绝不能污染生产 key 状态。
//
// 若 zen 收紧门禁（合法格式也被拒），冷却+快速失败会让 403 更早浮现，而换新
// 频率仍是日志里的门禁变化信号。

// ZenSessionMarkSuccess 2xx 后清除该 key 的 403 印记（成功即该 key 现在可用，
// 后续偶发 403 重新按"本请求内换新一次"处理）。调用点在两条上游调用路径的 200
// 分支；对未标记的 key 是无害 no-op。
func ZenSessionMarkSuccess(key string) {
	if key == "" {
		return
	}
	zenSessFailedMu.Lock()
	delete(zenSessFailed, key)
	zenSessFailedMu.Unlock()
	// 同时清掉"被动换新"时间戳：这一跳 200 说明该 key+出口当前可用，将来
	// 偶发的一次 403 理应仍能获得一次换新机会（不能被历史失败永久封死）。
	// zenSessions 未加载时无需处理——条目本来就不存在。
	zenSessMu.Lock()
	if e, ok := zenSessions[key]; ok && e.RefreshedAt != 0 {
		e.RefreshedAt = 0
		SaveZenSessionsLocked()
	}
	zenSessMu.Unlock()
}

// zenSessFailedMu/zenSessFailed 记录"换新后仍 403"的 key（tripwire/面板观测）。
// 计数本身不参与决策；跨请求的限流决策看 ZenSessionEntry.RefreshedAt
// （见 ZenSessionRefreshedRecently），单请求内的看调用点的 sessionRetried 标志。
var (
	zenSessFailedMu sync.Mutex
	zenSessFailed   = map[string]int{}
)

// ZenSessionFailed 记录该 key 在最近一次请求里"换新后仍 403"的失败印记，
// 供面板/日志观测（tripwire）。无返回值——次数累积在 zenSessFailed 里。
func ZenSessionFailed(key string) {
	if key == "" {
		return
	}
	zenSessFailedMu.Lock()
	zenSessFailed[key]++
	zenSessFailedMu.Unlock()
}

// RefreshZenSession 同步把该 key 的粘性会话换成本地铸造的新 ID（新会话、保留 UA）。
// 幂等且零成本（无子进程、无额度消耗）：FreeTier 403 的调用点在本请求内至多调用
// 一次，然后同 key 重试。key 为空或无 key 配置时不动；已从配置移除的 key
// 也不重建——否则 PruneZenKeyState 刚清掉的条目会被这里复活，让
// .zen-sessions.json 单调增长。空池在取 key 阶段就会明确报错，不会走到这里。
func RefreshZenSession(key string) {
	if key == "" {
		return
	}
	if !ZenKeyConfigured(key) {
		return
	}
	LoadZenSessions()
	zenSessMu.Lock()
	e, ok := zenSessions[key]
	if !ok {
		// key 未在会话表里（例如首次即 403）：建一个新条目即可，下次请求复用。
		e = &ZenSessionEntry{}
		zenSessions[key] = e
	}
	MintZenSessionEntryLocked(e, time.Now())
	// 这是"因 403 被动换新"：记下时间戳，供持续性故障闸门判断
	// （换新后窗口内再次干净 403 ⇒ 换会话救不回来，见 ZenSessionRefreshedRecently）。
	e.RefreshedAt = time.Now().Unix()
	SaveZenSessionsLocked()
	sess := e.Session
	zenSessMu.Unlock()
	log.Printf("zen session refreshed locally for key#%d: %s", KeyIndex(key), kit.Truncate(sess, 24))
}

// ============ 持续性 403 闸门（跨请求记忆） ============
//
// 为什么需要：单请求内的 sessionRetried 只能保证"一次请求最多换一次会话"，
// 对跨请求的持续性 403 毫无记忆。线上实测（2026-10-20）：key#4 三天 70 次上游
// 尝试里 38 次 403（54%），被拒会话年龄全部在 2~30 分钟之间——每次请求都新铸
// 一个会话、每次都 403，日志上一行行"refreshing session locally"看起来像在自愈，
// 实际每次都是白铸会话 + 白打一次上游（约 1.5s 延迟 + 一次失败重试）。
//
// 归因实测（同一会话同一个 key，只换出口）：
//
//	key#4 + northflank-NL → 403 ；key#4 + Mikrus → 200
//	key#3 + Mikrus        → 200 ；key#3 + northflank-NL → 403
//
// 即：这类"干净 403"跟着出口走，不跟着 key/会话走——换会话救不回来，冷却才是
// 正确动作（冷却后 PickZenKey 会跳过该 key，其流量转给健康 key，客户端无感）。
const (
	// zenForbiddenEscalateWindow 被动换新后仍算"同一故障"的观察窗口。
	zenForbiddenEscalateWindow = 10 * time.Minute
	// zenForbiddenCooldown 持续性干净 403 的冷却时长。比单次 403 的 5 分钟长：
	// 这类故障是持续型的，冷却太短只会让该 key 每隔几分钟回来白试一次。
	zenForbiddenCooldown = 15 * time.Minute
)

// ZenSessionRefreshedRecently 该 key 是否在窗口内因 403 被动换过会话。
// 返回 true 表示"刚换新还会 403"，调用方应冷却而非再铸会话。zenSessions
// 未加载时返回 false(无从判断，保守放行一次换新)。
func ZenSessionRefreshedRecently(key string, now time.Time) bool {
	if key == "" {
		return false
	}
	if zenForbiddenEscalateWindow <= 0 {
		return false
	}
	zenSessMu.Lock()
	defer zenSessMu.Unlock()
	e, ok := zenSessions[key]
	if !ok || e.RefreshedAt == 0 {
		return false
	}
	return now.Sub(time.Unix(e.RefreshedAt, 0)) <= zenForbiddenEscalateWindow
}

// ZenKeyConfigured key 是否仍在当前 zen key 池中。
func ZenKeyConfigured(key string) bool {
	for _, k := range GetZenConfig().Keys {
		if k == key {
			return true
		}
	}
	return false
}

// SessionsSnapshot 会话表快照（备份导出；深拷贝防并发改写）。
func SessionsSnapshot() map[string]*ZenSessionEntry {
	zenSessMu.Lock()
	defer zenSessMu.Unlock()
	out := make(map[string]*ZenSessionEntry, len(zenSessions))
	for k, e := range zenSessions {
		if e != nil {
			cp := *e
			out[k] = &cp
		}
	}
	return out
}

// ClearSessionsForDataDelete 清空 zen 粘性会话（内存+落盘），返回清除条数。
func ClearSessionsForDataDelete() int {
	LoadZenSessions()
	zenSessMu.Lock()
	n := len(zenSessions)
	zenSessions = map[string]*ZenSessionEntry{}
	zenSessLoaded = true
	SaveZenSessionsLocked()
	zenSessMu.Unlock()
	return n
}

// SetSessionsForTest 会话表整体替换（测试白盒）。
func SetSessionsForTest(in map[string]*ZenSessionEntry) {
	zenSessMu.Lock()
	zenSessions = in
	zenSessMu.Unlock()
}

// SetSessLoadedForTest loaded 位写入（测试白盒）。
func SetSessLoadedForTest(v bool) { zenSessLoaded = v }
