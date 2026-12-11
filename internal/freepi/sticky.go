package freepi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ============ 会话粘性（2026-11-25，线程粒度 2026-12-02）============
//
// 背景：freepi 上游把「同一段对话历史（messages）+ 不同 Bearer token」判定为
// 账号共享/轮转，回模型文本 "This conversation belongs to another free-pi
// account. Sharing or rotating accounts isn't allowed"。
//
// 2026-12-02 实证修正（此前注释的绝对化表述已删除）：
//   - 执法是间歇的，不是每次跨 key 都拒绝；
//   - 所有权按「线程 = (会话标识, 模型)」粒度执法——同指纹 glm 8 拒、
//     deepseek 12 接，说明不同模型各有独立所有权；
//   - 同一 key 续轮恒安全；首轮跨 key 恒安全（无历史归属）。
//
// 因此映射键 = convKey + "\x00" + bareModelID：同一会话换模型不会互相覆盖。
// 会话标识优先显式 ID（ctx 头 > body session_id > conversation_id > user），
// 回退指纹 = 开场任务消息（最早 assistant 之前的最后一条 user；无 assistant
// 取最后一条 user）。zcode 每轮 157KB 脚手架逐字节相同，首条 user 恒同会把
// 全部任务熔成一条（2026-12-02 抓包实锤）；尾条任务文本出生即区分、跨轮稳定。
// 压缩改写历史时 afree 键与 freepi 归属判定同为内容派生、同生同灭，换 key 是
// 对齐路径而非风险路径。指纹按调用方 apiKey 做 namespace 防撞；当前唯一调用点
// （Chat）没有调用方 key 上下文，传空 = 所有调用方共用一个 namespace。
//
// 分配策略（v2）：新会话避让「在用」key（stickyBusyWindow 内有绑定指向的
// key），线程内部紧着自己的 key 用到死。粘住的 key 不可用时：
//   - 首轮（尚无 assistant 轮）：任意冷却都可解绑重抽（上游还没建立会话归属）；
//   - 续轮：**绝不换 key**（2026-12-09 用户定，根因修复）——上游把「同会话
//     换 Bearer」判账号共享，返回 200 + 拒绝正文，客户端会把它当正常回答、
//     会话中途断掉。这里保持绑定并返回可重试 429（Retry-After=剩余冷却），
//     key 解冻后同一线程自动续上；宁可让客户端稍后重试，也不让轮换触发拒绝。
//
// 唯一例外：**压缩后换 key**（2026-12-10 用户定，面板开关 rotateOnCompact，
// 默认关）。客户端压缩上下文会重写历史，上游按内容归属判定天然把它算作新
// 会话；此时把线程迁到另一把 key 并递增任务标记代次（Epoch），让上游看到
// 一致的「新任务」——一个账号的日额度（4000 credits）不够长会话用，压缩是
// 唯一被上游认可的可换号边界。标记换代与换 key 必须成对，否则上游仍按旧
// 任务归属判共享。
//
// 迁移链与锁：旧版（≤2026-12-08）冷却迁移的原语保留，现在只服务压缩换号：
// 换号后的首个 200 若仍是拒绝文案，回滚旧 key 并把该锚点记为「拒绝换号」，
// 同一锚点不再重试。迁移链/锁是内存态（重启清空）；「拒绝换号」记在
// StickyEntry 里随 state 落盘，重启后同一锚点仍不会再试。
//
// 映射落盘在 freepi-state.json 的 stickySessions 段，与 Cool/KeyTokens 同域
// （keyMu 保护），重启沿用。条数上限 500 LRU（按 LastSeen 最旧淘汰）。
// 2026-11-25 用户定：不再按空闲时长淘汰——实测同一会话隔一天换 key 仍报
// 归属错误，按时间淘汰无意义；仅保留条数上限与 key 移除清理。

const (
	stickyMaxEntries = 500
	// stickyBusyWindow 「在用」窗口：LastSeen 在窗口内的绑定指向的 key 视为
	// 正在服务活跃线程，新会话/迁移会话选号时避让（分配级摊开）。
	stickyBusyWindow = 10 * time.Minute
	// stickyMigrationTTL 迁移链有效期：超过即视为陈旧，迟到拒绝不再回滚
	// （避免把早已正常迁移的线程拉回旧 key）。
	stickyMigrationTTL = 30 * time.Minute
	// stickyKeyVersion 会话键语义版本（2026-12-02 R2）：指纹从「首条 user」
	// 改为「开场任务消息」。版本升级时 loadUsage 清空全部旧绑定——旧键无一
	// 可沿用，按格式挑选清除不可靠。
	stickyKeyVersion = 2
)

// StickyEntry 一条会话映射（落盘形态）。Key 为 key 明文，与 Cool/KeyTokens
// 同口径（明文存 state；面板展示另走掩码）。
//
// 后三字段（2026-12-10）只服务「压缩后换 key」：Anchor=开场任务消息指纹，
// MsgCount=上次绑定时的消息条数，Epoch=任务标记代次。都是追加字段，旧条目
// 读出零值 = 尚未记录基线，不触发压缩判定、标记沿用旧形态（Epoch 0）。
type StickyEntry struct {
	Key      string    `json:"key"`
	LastSeen time.Time `json:"lastSeen"`
	Anchor   string    `json:"anchor,omitempty"`
	MsgCount int       `json:"msgCount,omitempty"`
	Epoch    int       `json:"epoch,omitempty"`
	// RotateRefused 上次尝试换号却被上游判共享的拒绝键（anchor\x00msgCount，
	// 2026-12-11 审计 S4）：同锚纯条数压缩须比对条数基线，不再一拒永久封禁。
	RotateRefused string `json:"rotateRefused,omitempty"`
	// PeakMsgCount 历史峰值消息条数（2026-12-11 审计 S5）：压缩判定基线取
	// 峰值而非上一轮成功条数，客户端分步渐进裁剪也能被检出。
	PeakMsgCount int `json:"peakMsgCount,omitempty"`
}

// migrationMark 换号链（内存态，不落盘）：解绑前记下旧绑定与本次请求的
// 压缩后基线，换号后的首个 200 若仍是拒绝文案，则回滚到旧 key 并上锁。
type migrationMark struct {
	OldKey       string
	OldEpoch     int
	Anchor       string
	MsgCount     int
	PeakMsgCount int
	At           time.Time
}

// lockMark 锁 owner + 建锁时刻：错误路径不清锁，靠容量上限 + TTL 兜底
// （2026-12-07 审计 #8：此前 stickyLocks/stickyMigrations 无界累积）。
type lockMark struct {
	Owner string
	At    time.Time
}

// stickyMapCap 迁移链/线程锁的容量上限：超限即清扫过期（迁移链按 TTL、
// 锁按同款 30min 窗），清扫后仍超限的按建龄淘汰最旧——内存兜底而非精确
// LRU。两表都是「请求路径旁路记账」，淘汰的代价只是少一次快速失败/回滚。
const stickyMapCap = 512

var (
	// stickyLocks 线程锁（内存态）：threadKey -> owner key。回滚后上锁，
	// owner 冷却期间该线程快速失败；owner 解冻后自动释放。
	stickyLocks = map[string]lockMark{}
	// stickyMigrations 迁移链（内存态，TTL stickyMigrationTTL）。
	stickyMigrations = map[string]migrationMark{}
)

// stickyCtxKey 显式会话标识的 ctx 键（gateway 从请求头注入；internal 可见）。
type stickyCtxKey struct{}

// WithStickySession 把显式会话标识放进 ctx（gateway 入口调用）。
func WithStickySession(ctx context.Context, id string) context.Context {
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, stickyCtxKey{}, id)
}

// stickySessionID 取 ctx 里的显式会话标识。
func stickySessionID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(stickyCtxKey{}).(string)
	return strings.TrimSpace(id)
}

// strField 从 params 取非空字符串字段（与 zen.StrField 同语义，本地最小化）。
func strField(m map[string]any, key string) string {
	if s, ok := m[key].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

// threadKey 线程键 = 会话标识 + NUL + 裸模型 ID。NUL 不会出现在模型 ID 或
// 会话标识里，作为分隔符无碰撞；旧格式（无分隔符）在 loadUsage 一次性清除。
func threadKey(convKey, modelID string) string {
	if convKey == "" {
		return ""
	}
	if bare, ok := StripPrefix(modelID); ok {
		modelID = bare
	}
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		return ""
	}
	return convKey + "\x00" + modelID
}

// taskMarker 由会话键 + 代次派生 8 位短标记：稳定、不可逆，不泄露原始会话
// ID/内容。epoch=0 与旧形态逐字一致（存量会话不因升级被换标记）；压缩换号
// 时 epoch 递增，标记随之变化——换 key 与换标记必须成对，否则上游仍按旧任务
// 归属判账号共享。
func taskMarker(convKey string, epoch int) string {
	seed := "afree-task\x00" + convKey
	if epoch > 0 {
		seed += "\x00" + strconv.Itoa(epoch)
	}
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:4])
}

// injectTaskMarker 在出站 messages 的 system 前缀注入任务级标记，让 freepi
// 把共享脚手架的不同任务视为不同会话（2026-12-02 R2-C 实证：system 前缀
// 变化即可解除前缀式归属匹配）。没有 system 时退到首条 user 前缀。只改
// body 的浅拷贝与目标消息的副本，绝不就地修改调用方 params。
func injectTaskMarker(body map[string]any, convKey string, epoch int) {
	if body == nil || convKey == "" {
		return
	}
	msgs, ok := body["messages"].([]any)
	if !ok || len(msgs) == 0 {
		return
	}
	marker := "[afree-task:" + taskMarker(convKey, epoch) + "]"
	cp := append([]any(nil), msgs...)
	// 优先 system/developer，其次首条 user。
	for _, want := range []string{"system", "developer"} {
		for i, m := range cp {
			mm, ok := m.(map[string]any)
			if !ok || mm["role"] != want {
				continue
			}
			if content, ok := prependTaskMarker(mm["content"], marker); ok {
				clone := make(map[string]any, len(mm)+1)
				for k, v := range mm {
					clone[k] = v
				}
				clone["content"] = content
				cp[i] = clone
				body["messages"] = cp
				return
			}
		}
	}
	for i, m := range cp {
		mm, ok := m.(map[string]any)
		if !ok || mm["role"] != "user" {
			continue
		}
		if content, ok := prependTaskMarker(mm["content"], marker); ok {
			clone := make(map[string]any, len(mm)+1)
			for k, v := range mm {
				clone[k] = v
			}
			clone["content"] = content
			cp[i] = clone
			body["messages"] = cp
			return
		}
	}
}

// prependTaskMarker 把标记加到文本内容最前（保持前缀差异）。数组内容优先
// 改首个 text 分段；没有 text 分段则前置一个新 text 分段。
func prependTaskMarker(content any, marker string) (any, bool) {
	switch c := content.(type) {
	case string:
		return marker + "\n" + c, true
	case []any:
		cp := append([]any(nil), c...)
		for i, p := range cp {
			pm, ok := p.(map[string]any)
			if !ok {
				continue
			}
			if text, ok := pm["text"].(string); ok {
				clone := make(map[string]any, len(pm)+1)
				for k, v := range pm {
					clone[k] = v
				}
				clone["text"] = marker + "\n" + text
				cp[i] = clone
				return cp, true
			}
		}
		return append([]any{map[string]any{"type": "text", "text": marker}}, cp...), true
	}
	return content, false
}

// StickyThreadKey 供 gateway 守卫钩子使用：从请求 ctx/params 推导线程键。
// sticky 关闭时调用方自行判断；本函数只做纯计算。
func StickyThreadKey(ctx context.Context, params map[string]any) string {
	conv := ConversationKey(ctx, params, "")
	model, _ := params["model"].(string)
	return threadKey(conv, model)
}

// ConversationKey 计算会话标识：显式 ID 优先（ctx 头 > body 字段），回退
// 开场任务消息指纹。返回空串 = 无法识别会话（messages 缺失/无可用 user 条）。
//
// 显式 ID 次序：ctx 头 > session_id > conversation_id > user。
// footgun：body.user 是调用方自定义的稳定值（有些 SDK 恒定填同一 user），
// 恒定 user 会把所有会话熔成一条线程——只在调用方确实按会话变化时使用。
//
// 指纹取材（2026-12-02 R2）：最早 assistant 之前的最后一条 user；若历史里
// 没有任何 assistant，取最后一条 user。性质：
//   - 第 1 轮无 assistant → 尾条任务文本，出生即区分（zcode 脚手架不再融合）；
//   - 第 2 轮起历史只追加，最早 assistant 之前的最后一条 user 恒为开场任务；
//   - 经典单 user 客户端新旧规则同值，零迁移扰动；
//   - 独立一次性请求各自成键。
//
// 指纹 = sha256(apiKey + "\x00" + content)，apiKey namespace 保留。多模态
// content 沿用 JSON 序列化（顺序稳定）。
func ConversationKey(ctx context.Context, params map[string]any, apiKey string) string {
	if id := stickySessionID(ctx); id != "" {
		return "id:" + id
	}
	if id := strField(params, "session_id"); id != "" {
		return "id:" + id
	}
	if id := strField(params, "conversation_id"); id != "" {
		return "id:" + id
	}
	// body.user 作为显式 ID 源（2026-12-02）：OpenAI 兼容客户端常把稳定
	// 用户/租户标识放这里。恒定 user 值会熔会话（见上方 footgun）。
	if id := strField(params, "user"); id != "" {
		return "id:" + id
	}
	content, ok := openingMessage(params)
	if !ok {
		return ""
	}
	sum := sha256.Sum256([]byte(apiKey + "\x00" + content))
	return "fp:" + hex.EncodeToString(sum[:16])
}

// openingMessage 取开场任务消息正文（最早 assistant 之前的最后一条 user；
// 无 assistant 取最后一条 user）。多模态 content 按 JSON 序列化（顺序稳定）。
func openingMessage(params map[string]any) (string, bool) {
	msgs, _ := params["messages"].([]any)
	// 最早 assistant 的下标：只在其之前找 user；没有 assistant 则扫全量。
	end := len(msgs)
	for i, m := range msgs {
		if mm, ok := m.(map[string]any); ok && mm["role"] == "assistant" {
			end = i
			break
		}
	}
	for i := end - 1; i >= 0; i-- {
		mm, ok := msgs[i].(map[string]any)
		if !ok || mm["role"] != "user" {
			continue
		}
		switch c := mm["content"].(type) {
		case string:
			return c, true
		default:
			b, _ := json.Marshal(c)
			return string(b), true
		}
	}
	return "", false
}

// sessionProgress 取本次请求的压缩基线：开场消息指纹（本地短哈希）+ 消息
// 条数。指纹为空（没有可用 user 条）时返回空锚点，调用方不做压缩判定。
func sessionProgress(params map[string]any) (anchor string, msgCount int) {
	msgs, _ := params["messages"].([]any)
	msgCount = len(msgs)
	content, ok := openingMessage(params)
	if !ok {
		return "", msgCount
	}
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:16]), msgCount
}

// compactedSince 判断客户端是否压缩/重写了上下文：条数骤降（少 ≥4 条且
// ≤70%）或开场任务消息变化。两种形态分别对应「摘要替换历史」与「摘要插入
// 到开头」。prev 无基线（旧条目/首次绑定）时不判，避免升级即误迁移。
func compactedSince(prev StickyEntry, anchor string, msgCount int) bool {
	base := compactionBaseline(prev)
	if base <= 0 {
		return false
	}
	if msgCount >= 0 && base-msgCount >= 4 && msgCount*100 <= base*70 {
		return true
	}
	return prev.Anchor != "" && anchor != "" && prev.Anchor != anchor
}

// compactionBaseline 历史峰值（S5）：PeakMsgCount 只增不减至换号成功后
// 重置；旧条目无 Peak 时回落 MsgCount，保证升级不丢判定。
func compactionBaseline(e StickyEntry) int {
	if e.PeakMsgCount > 0 {
		return e.PeakMsgCount
	}
	return e.MsgCount
}

// rotateRefusedKey 换号拒绝键（S4）：锚点+条数基线复合。同锚条数再降
// 视为新尝试机会，不再一拒永久封禁；空锚时回落纯条数避免空键中毒。
func rotateRefusedKey(anchor string, msgCount int) string {
	return anchor + "\x00" + strconv.Itoa(msgCount)
}

func rotateRefusedMatches(refused, anchor string, msgCount int) bool {
	if refused == "" {
		return false
	}
	if refused == rotateRefusedKey(anchor, msgCount) {
		return true
	}
	// 旧形态（仅锚点）：条数与拒绝时不一致则放行新尝试。
	if !strings.Contains(refused, "\x00") {
		return refused == anchor && msgCount == 0
	}
	return false
}

// stickyEntry 读一条映射并刷新 LastSeen（值拷贝必须写回）。key 已不在池内
// 时顺手删除并返回 false。自持 keyMu——调用方不要持锁。
func stickyEntry(thread string, keys map[string]bool) (StickyEntry, bool) {
	if thread == "" {
		return StickyEntry{}, false
	}
	keyMu.Lock()
	defer keyMu.Unlock()
	e, ok := usage.StickySessions[thread]
	if !ok {
		return StickyEntry{}, false
	}
	if !keys[e.Key] {
		delete(usage.StickySessions, thread)
		return StickyEntry{}, false
	}
	e.LastSeen = time.Now()
	usage.StickySessions[thread] = e
	return e, true
}

// stickyLookup 查映射：key 仍在池内 → 返回 key（并刷新 LastSeen）。
// 2026-12-12 审计复核：现仅测试使用（生产走 stickyEntry.bindings 避开
// ... 段二次查表），保留为白盒原语——改它须同步 sticky_test/sticky_v2。
// 现仅测试使用——Chat 走 stickyEntry 取完整条目（含压缩基线字段）。
func stickyLookup(thread string, keys map[string]bool) string {
	e, ok := stickyEntry(thread, keys)
	if !ok {
		return ""
	}
	return e.Key
}

// stickyBind 写映射并刷新 LastSeen，保留既有压缩基线（Anchor/MsgCount/
// Peak/Epoch/refused）。单临界区完成读-改-写（S1）：此前锁外 stickyPut
// 曾以旧快照覆写并发写入。
func stickyBind(thread, key string) {
	if thread == "" || key == "" {
		return
	}
	keyMu.Lock()
	e := usage.StickySessions[thread]
	e.Key = key
	e.LastSeen = time.Now()
	if usage.StickySessions == nil {
		usage.StickySessions = map[string]StickyEntry{}
	}
	usage.StickySessions[thread] = e
	evictStickyLocked()
	keyMu.Unlock()
	markTokensDirty()
}

// evictStickyLocked 超限按 LastSeen 升序淘汰最旧条目（调用方已持 keyMu）。
// stickyBind 与 stickyPut 共用，保证单临界区写入同样受上限约束。
func evictStickyLocked() {
	if len(usage.StickySessions) <= stickyMaxEntries {
		return
	}
	type kv struct {
		k string
		t time.Time
	}
	list := make([]kv, 0, len(usage.StickySessions))
	for k, ent := range usage.StickySessions {
		list = append(list, kv{k, ent.LastSeen})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].t.Before(list[j].t) })
	for _, item := range list[:len(list)-stickyMaxEntries] {
		delete(usage.StickySessions, item.k)
	}
}

// stickyPut 整体写入一条映射（LastSeen 由本函数刷新）；超出上限按 LastSeen
// 最旧淘汰（LRU）。自持 keyMu——调用方不要持锁。无论是否触发淘汰都标记落盘
// （修复绑定滞后几个刷盘周期的问题，2026-12-02 实证）。
func stickyPut(thread string, e StickyEntry) {
	if thread == "" || e.Key == "" {
		return
	}
	e.LastSeen = time.Now()
	keyMu.Lock()
	if usage.StickySessions == nil {
		usage.StickySessions = map[string]StickyEntry{}
	}
	usage.StickySessions[thread] = e
	evictStickyLocked()
	keyMu.Unlock()
	markTokensDirty() // 合并到既有 flusher（10 秒合批落盘）
}

// stickyUnbind 删除一条线程映射（迁移/首轮冷却解绑重抽用）。自持 keyMu，
// Mark 在锁外——saveUsage 锁序为 saveMu → keyMu，持锁 Mark 有重入风险。
func stickyUnbind(thread string) {
	if thread == "" {
		return
	}
	keyMu.Lock()
	_, ok := usage.StickySessions[thread]
	if ok {
		delete(usage.StickySessions, thread)
	}
	keyMu.Unlock()
	if ok {
		markTokensDirty()
	}
}

// hasAssistantTurn 判断历史里是否已含 assistant 条（=续轮）。首轮（无
// assistant）跨 key 不会触发上游归属校验，是可安全解绑重抽的时机。
// messages 缺失或形态异常按续轮处理（保守：宁可快速失败也不乱换 key）。
func hasAssistantTurn(params map[string]any) bool {
	msgs, ok := params["messages"].([]any)
	if !ok || len(msgs) == 0 {
		return true
	}
	for _, m := range msgs {
		if mm, ok := m.(map[string]any); ok && mm["role"] == "assistant" {
			return true
		}
	}
	return false
}

// stickySweepLocked 容量兜底清扫（调用方已持 keyMu）：迁移链按 TTL 过期、
// 锁按同款 30min 窗过期；清扫后仍超限的按建龄淘汰最旧（2026-12-07 审计 #8）。
func stickySweepLocked() {
	now := time.Now()
	if len(stickyMigrations) > stickyMapCap {
		for thread, m := range stickyMigrations {
			if now.Sub(m.At) > stickyMigrationTTL {
				delete(stickyMigrations, thread)
			}
		}
	}
	if len(stickyLocks) > stickyMapCap {
		for thread, lm := range stickyLocks {
			if now.Sub(lm.At) > stickyMigrationTTL {
				delete(stickyLocks, thread)
			}
		}
	}
	for len(stickyLocks) > stickyMapCap {
		var oldestT time.Time
		var oldestK string
		first := true
		for thread, lm := range stickyLocks {
			if first || lm.At.Before(oldestT) {
				oldestT, oldestK, first = lm.At, thread, false
			}
		}
		if oldestK == "" {
			break
		}
		delete(stickyLocks, oldestK)
	}
	for len(stickyMigrations) > stickyMapCap {
		var oldestT time.Time
		var oldestK string
		first := true
		for thread, m := range stickyMigrations {
			if first || m.At.Before(oldestT) {
				oldestT, oldestK, first = m.At, thread, false
			}
		}
		if oldestK == "" {
			break
		}
		delete(stickyMigrations, oldestK)
	}
}

// stickyForgetKey key 从池中移除时清掉所有指向它的映射、锁与迁移链
// （PruneUsage 调用）。调用方必须已持 keyMu。
func stickyForgetKey(valid map[string]bool) {
	for k, e := range usage.StickySessions {
		if !valid[e.Key] {
			delete(usage.StickySessions, k)
		}
	}
	for thread, lm := range stickyLocks {
		if !valid[lm.Owner] {
			delete(stickyLocks, thread)
		}
	}
	for thread, m := range stickyMigrations {
		if !valid[m.OldKey] {
			delete(stickyMigrations, thread)
		}
	}
}

// stickyBusyKeysLocked 返回「在用」key 集合（LastSeen 在 stickyBusyWindow
// 内的绑定）。调用方必须已持 keyMu（PickKey 路径）。
func stickyBusyKeysLocked() map[string]bool {
	out := map[string]bool{}
	now := time.Now()
	for _, e := range usage.StickySessions {
		if e.Key != "" && now.Sub(e.LastSeen) < stickyBusyWindow {
			out[e.Key] = true
		}
	}
	return out
}

// stickyBusyKeys 供测试/只读路径使用（自持 keyMu）。
func stickyBusyKeys() map[string]bool {
	keyMu.Lock()
	defer keyMu.Unlock()
	return stickyBusyKeysLocked()
}

// activeBindingCountsLocked 每个 key 当前活跃绑定数（LastSeen <
// stickyBusyWindow）。调用方必须已持 keyMu。
func activeBindingCountsLocked() map[string]int {
	out := map[string]int{}
	now := time.Now()
	for _, e := range usage.StickySessions {
		if e.Key != "" && now.Sub(e.LastSeen) < stickyBusyWindow {
			out[e.Key]++
		}
	}
	return out
}

// ActiveBindingCounts 每个 key 当前活跃绑定数（面板「活跃会话」列用）。
// 自持 keyMu。
func ActiveBindingCounts() map[string]int {
	keyMu.Lock()
	defer keyMu.Unlock()
	return activeBindingCountsLocked()
}

// stickyLockOwner 查线程锁（自持 keyMu）。
func stickyLockOwner(thread string) (string, bool) {
	keyMu.Lock()
	defer keyMu.Unlock()
	lm, ok := stickyLocks[thread]
	if !ok {
		return "", false
	}
	return lm.Owner, true
}

// stickyClearLock 清线程锁（自持 keyMu）。
func stickyClearLock(thread string) {
	keyMu.Lock()
	delete(stickyLocks, thread)
	keyMu.Unlock()
}

// beginMigration 记录换号链并解绑旧绑定（同一临界区，2026-12-12 审计
// FP-1）：迁移后的首个 200 若仍被拒，StickyRevertOnRejection 据此回滚到旧
// 绑定。old 是换号前的完整条目（回滚要恢复旧 Epoch，否则旧 key 会看到换过
// 的任务标记）；anchor/msgCount 是本次压缩后的基线，回滚后写回并记为该锚点
// 已拒绝换号。同时清掉旧锁。此前记链与解绑是两个临界区，同线程并发请求可
// 在窗口内读到旧绑定并重复换号（同 epoch 双发、双 Bearer）。
func beginMigration(thread string, old StickyEntry, anchor string, msgCount int) {
	if thread == "" || old.Key == "" {
		return
	}
	keyMu.Lock()
	if stickyMigrations == nil {
		stickyMigrations = map[string]migrationMark{}
	}
	stickyMigrations[thread] = migrationMark{
		OldKey: old.Key, OldEpoch: old.Epoch, Anchor: anchor, MsgCount: msgCount,
		PeakMsgCount: old.PeakMsgCount, At: time.Now(),
	}
	delete(stickyLocks, thread)
	delete(usage.StickySessions, thread)
	stickySweepLocked()
	keyMu.Unlock()
	markTokensDirty()
}

// clearMigration 解除迁移链（迁移成功或被后续请求覆盖时）。
func clearMigration(thread string) {
	if thread == "" {
		return
	}
	keyMu.Lock()
	delete(stickyMigrations, thread)
	keyMu.Unlock()
}

// ClearRotationMark 网关出口守卫确认本轮 200 不是拒绝正文时调用：清掉压缩
// 换号的换代链（否则陈旧链会在后续任意一次拒绝时误回滚）。无链时 no-op。
func ClearRotationMark(thread string) {
	clearMigration(thread)
}

// StickyRevertOnRejection 迁移后的 200 仍是拒绝文案时调用：链新鲜则把绑定
// 回滚到旧 key 并上锁（后续请求快速失败，避免反复迁移/反复被拒）；链不存在
// 或过期则 no-op。返回是否回滚。
func StickyRevertOnRejection(thread string) bool {
	if thread == "" {
		return false
	}
	keyMu.Lock()
	m, ok := stickyMigrations[thread]
	if !ok {
		keyMu.Unlock()
		return false
	}
	delete(stickyMigrations, thread)
	if time.Since(m.At) > stickyMigrationTTL || m.OldKey == "" {
		keyMu.Unlock()
		return false
	}
	if usage.StickySessions == nil {
		usage.StickySessions = map[string]StickyEntry{}
	}
	usage.StickySessions[thread] = StickyEntry{
		Key: m.OldKey, LastSeen: time.Now(),
		Anchor: m.Anchor, MsgCount: m.MsgCount, Epoch: m.OldEpoch,
		PeakMsgCount:  m.PeakMsgCount,
		RotateRefused: rotateRefusedKey(m.Anchor, m.MsgCount),
	}
	stickyLocks[thread] = lockMark{Owner: m.OldKey, At: time.Now()}
	stickySweepLocked()
	keyMu.Unlock()
	markTokensDirty()
	return true
}

// ClearStickySessions 清空全部粘性绑定、迁移链与线程锁并立即落盘（面板救援
// 按钮：清掉 probe/指纹撞车污染条目，从干净状态重新分配）。
func ClearStickySessions() {
	keyMu.Lock()
	usage.StickySessions = nil
	stickyLocks = map[string]lockMark{}
	stickyMigrations = map[string]migrationMark{}
	keyMu.Unlock()
	saveUsage()
}
