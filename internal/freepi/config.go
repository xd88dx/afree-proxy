package freepi

import (
	"afree-proxy/internal/kit"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ============ 配置与数据模型 ============
//
// FreePI（freepi.ai 免费日额度池）：单平台 key 池，凭据是 free-pi CLI 铸造
// 的 JWT（90 天有效，UTC 零点重置每日 credits）。与 internal/other 同构
// （key 轮转 / 401·429 冷却 / 主备出口绑定 / 暂存编辑 / 昵称表），差异：
// 无子平台维度（前缀与上游端点固定），痕迹表含 credits 余额（/me 免费查询，
// 不打对话额度）。上游三道闸门（ads_required / concurrent_session /
// concurrent）的处理在 client.go——这是与普通 key 池的本质差异。

// 平台常量：上游端点与 CLI 版本指纹，对齐 free-pi CLI 0.6.35（参考
// pingmike2/freepi-magpie-plugin——上游服务端有最低版本闸，版本随参考
// 插件的 CLIENT_VERSION 推进；0.6.31–0.6.34 均纯版本 bump，0.6.35 同）。
// 上游只有一个，BaseURL 不做成配置
// （死配置判据：没有理由改它；真门禁与出口都在网关层）。
const (
	APIOrigin     = "https://api.freepi.ai"
	APIBase       = APIOrigin + "/v1"
	ClientVersion = "0.6.35"
	// ModelPrefix 对外模型前缀：对外模型 ID 形如 "freepi:<model-id>"。
	ModelPrefix = "freepi"
)

// Config 是 FreePI 平台的全部可配置状态（单平台，无子平台维度）。
type Config struct {
	// UseProxies 未绑定 key 是否走共享代理池（Proxy pool 页 Global policy
	// 的 FreePI 列）。nil = 缺省 = 走池。
	UseProxies *bool `json:"useProxies,omitempty"`
	// Keys 多 key 池（JWT），请求按池调度策略轮转。
	Keys []string `json:"keys,omitempty"`
	// KeyRoutingEnabled 路由参与表：key 明文 -> 是否进入请求轮转。
	// nil/缺项 = 参与。新增 key 默认 false（各平台统一口径）。
	KeyRoutingEnabled map[string]bool `json:"keyRoutingEnabled,omitempty"`
	// KeyBindings 出口绑定表：key 明文 -> 主/备用代理。
	KeyBindings map[string]Binding `json:"keyBindings,omitempty"`
	// KeyNicknames key 昵称表（账号列堆叠展示，口径对齐 other 2026-11-19）：
	// key 明文 -> 显示名。仅影响面板展示，不参与路由；空/缺 = 显示掩码 key。
	KeyNicknames map[string]string `json:"keyNicknames,omitempty"`
	// MaxConcurrency 平台最大并发（信号量），默认 8（other 同款）。
	MaxConcurrency int `json:"maxConcurrency"`
	// Retries 限流/网络错误重试次数，默认 3。
	Retries int `json:"retries"`
	// WeightOptimize 额度权重优化开关：开 = PickKey 按剩余额度加权随机（额度
	// 趋平）；关 = 使用网关全局账号轮转策略（round_robin 游标/random/fill）。
	// nil/缺省 = 启用（保留加权趋平行为）。
	WeightOptimize *bool `json:"weightOptimize,omitempty"`
	// WeightIntervalMinutes 自动权重优化（后台 /me 余额快照刷新，免费）间隔
	// 分钟数；<=0 视为默认 30。面板热改，下一周期生效。
	WeightIntervalMinutes int `json:"weightIntervalMinutes,omitempty"`
	// SessionSticky 会话粘性开关（2026-11-25）：同一对话的多轮请求锁定同一把
	// key，避免"同一 messages 换 Bearer"被上游判为账号共享/轮转
	// （"Sharing or rotating accounts isn't allowed"）。nil/缺省 = 启用。
	// 会话标识优先取请求显式 ID（x-freepi-session / session_id），回退首条
	// user 消息指纹。粘住的 key 不可用时快速失败，绝不换 key 重试。
	SessionSticky *bool `json:"sessionSticky,omitempty"`
	// RotateOnCompact 压缩后换 key（2026-12-10 用户定）：检测到客户端压缩/
	// 重写上下文（消息条数骤降或开场任务消息变化）时，把该线程迁到另一把
	// key，并递增任务标记代次让上游把它视为新会话。nil/缺省 = 关——默认
	// 保持「续轮绝不换 key」；开启后只在压缩边界换号，普通续轮不受影响。
	RotateOnCompact *bool `json:"rotateOnCompact,omitempty"`
	// Models 模型目录状态（/client-version 拉取结果整体替换；静态兜底表在
	// models.go）。目录本身始终是上游真值全量展示；对外路由由 RoutedModels
	// 白名单门控（2026-11-24 用户定，取代此前"全量暴露"口径）。
	Models ModelState `json:"models"`
	// RoutedModels 对外路由白名单（2026-11-24 用户定）：勾选的模型 ID 才对外
	// 提供路由（/v1/models 只列勾选项，chat 入口非白名单 400）；空/缺 =
	// 目录全部路由（默认，保持旧行为）。面板即点即存。
	RoutedModels []string `json:"routedModels,omitempty"`
	// KeyTokens（token 记账）/Cool（冷却表）/Credits（余额）是使用痕迹，
	// 拆到 freepi-state.json（usage.go）：随请求/429/查询变化，留在配置
	// 文件会干扰外部对配置变更的监测（*-config 与 *-state 命名铁律）。
	// ClientVersion x-client-version 头的面板覆盖值（2026-11-27）：空/缺 =
	// 用包级默认（config.go ClientVersion 常量，随参考插件同步推进）。上游
	// bump 版本闸但本仓还没同步时，面板改一个值即可恢复，不必走完整同步流程。
	// 格式校验在面板保存入口（app 层），这里只存 trim 后的值。
	ClientVersion string `json:"clientVersion,omitempty"`
}

// Binding 一个 key 的出口绑定：主代理优先、备用代理兜底；双不可用 = 该 key
// 本轮跳过（隔离优先于可用性，绝不回退直连）。空值 = 未绑定 = 走全局规则。
type Binding struct {
	Main   string `json:"main,omitempty"`
	Backup string `json:"backup,omitempty"`
}

// KeyTokenStats 单个 key 的 token 记账：今日/累计消耗（prompt+completion）
// 与跨日日期、最近成功时间。
type KeyTokenStats struct {
	Today      int64     `json:"today,omitempty"`
	Total      int64     `json:"total,omitempty"`
	Date       string    `json:"date,omitempty"`
	LastUsedAt time.Time `json:"lastUsedAt,omitempty"`
}

// ModelState 模型目录：Fetched 为上游 GET /client-version 拉取结果（同步
// 成功时整体替换）。静态兜底表 staticModels 在 models.go，不落盘。
type ModelState struct {
	Fetched []Model `json:"fetched,omitempty"`
}

// Model 一个模型条目（/v1/models 合并与面板展示用）。Name 携带上游目录的
// 倍率标注（如 "Solar Pro 4 · ~0.6x (cheapest)"）。
type Model struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Context  int    `json:"context,omitempty"`
	Output   int    `json:"output,omitempty"`
	ToolCall bool   `json:"toolCall,omitempty"`
}

// DefaultConfig 出厂配置：并发/重试默认值在 normalize 时补齐。
func DefaultConfig() *Config { return &Config{} }

// ============ 规范化 ============

// normalize 常规化：key 去重、并发/重试下限修正。
func (c *Config) normalize() {
	cleaned := make([]string, 0, len(c.Keys))
	seen := map[string]bool{}
	for _, k := range c.Keys {
		k = strings.TrimSpace(k)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		cleaned = append(cleaned, k)
	}
	c.Keys = cleaned
	if c.MaxConcurrency <= 0 {
		c.MaxConcurrency = 8
	}
	if c.Retries < 0 {
		c.Retries = 0
	}
	cleanedRouted := make([]string, 0, len(c.RoutedModels))
	rseen := map[string]bool{}
	for _, m := range c.RoutedModels {
		m = strings.TrimSpace(m)
		if m == "" || rseen[m] {
			continue
		}
		rseen[m] = true
		cleanedRouted = append(cleanedRouted, m)
	}
	c.RoutedModels = cleanedRouted
	c.ClientVersion = strings.TrimSpace(c.ClientVersion)
	// 粘性关闭时压缩换号无意义（B1）：单一事实源收敛到此，后端不再接受
	// 矛盾状态落盘（前端置灰只是展示层，归一在此兜底）。
	if !c.StickyEnabled() && c.RotateOnCompact != nil && *c.RotateOnCompact {
		off := false
		c.RotateOnCompact = &off
	}
}

// ReconcileRouting 整体替换 key 池后对齐路由参与表：新引入的 key 默认不
// 参与路由（面板勾选 "Pool" 后才生效），已有 key 保持原状态，被移除的 key
// 清理表项。cur 为替换前的配置（携带旧 key 池），next 为替换后的配置。
func (next *Config) ReconcileRouting(cur *Config) {
	old := map[string]bool{}
	if cur != nil {
		for _, k := range cur.Keys {
			old[k] = true
		}
	}
	nextSet := map[string]bool{}
	for _, k := range next.Keys {
		nextSet[k] = true
	}
	routing := map[string]bool{}
	for k, v := range next.KeyRoutingEnabled {
		if nextSet[k] {
			routing[k] = v
		}
	}
	for _, k := range next.Keys {
		if !old[k] {
			routing[k] = false
		}
	}
	if len(routing) == 0 {
		next.KeyRoutingEnabled = nil
		return
	}
	next.KeyRoutingEnabled = routing
}

// RoutingEnabled key 是否参与请求路由。nil/缺项 = 参与。
func (c *Config) RoutingEnabled(key string) bool {
	if v, ok := c.KeyRoutingEnabled[key]; ok {
		return v
	}
	return true
}

// maskKey 面板展示的 key 掩码（前 12 位 + 省略号）。
func maskKey(k string) string {
	switch {
	case k == "":
		return "-"
	case len(k) <= 12:
		return k[:4] + "…"
	default:
		return k[:12] + "…"
	}
}

// MaskKey 对外暴露的掩码函数（管理 API 用；key 明文永不出口，明文查询走
// app 层的 /keys/get 端点）。
func MaskKey(k string) string { return maskKey(k) }

// ============ 存储 ============

var (
	mu     sync.RWMutex
	cfg    = DefaultConfig()
	saveMu sync.Mutex
	loaded bool
)

// ConfigPath 数据文件路径（由主包注入，指向 DATA_DIR/freepi-config.json）。
var ConfigPath string

// Load 读取持久化配置（主包装配期调用一次）。文件不存在或损坏时保留默认值
// （损坏文件改名留档，不静默覆盖）。
func Load(path string) {
	ConfigPath = path
	mu.Lock()
	if loaded {
		mu.Unlock()
		return
	}
	loaded = true
	data, err := os.ReadFile(path)
	if err != nil {
		mu.Unlock()
		return
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		stamp := time.Now().Format("20060102-150405")
		if renErr := os.Rename(path, path+".corrupt-"+stamp); renErr == nil {
			fmt.Printf("  freepi config corrupt JSON; moved to %s.corrupt-%s\n", path, stamp)
		}
		mu.Unlock()
		return
	}
	cfg.normalize()
	// 已持 mu 写锁：必须走不重入的 rebuildSemLocked（RWMutex 不可重入）。
	rebuildSemLocked()
	mu.Unlock()
	// 痕迹加载在配置写锁外执行：锁序约定无 mu → keyMu 反向路径（other 同款）。
	loadUsage()
}

// Get 返回活配置指针（调用方遵循写时复制：先 CloneConfig 再改再 Set）。
func Get() *Config {
	mu.RLock()
	defer mu.RUnlock()
	return cfg
}

// CloneConfig 深拷贝整个配置（写时复制用）。KeyRoutingEnabled/KeyBindings/
// KeyNicknames 无并发就地写、无锁拷贝安全；token 记账/冷却/credits 在痕迹
// 文件侧（usage.go），不随 Config 对象拷贝。
func CloneConfig(c *Config) *Config {
	cp := *c
	cp.Keys = append([]string(nil), c.Keys...)
	cp.KeyRoutingEnabled = map[string]bool{}
	for k, v := range c.KeyRoutingEnabled {
		cp.KeyRoutingEnabled[k] = v
	}
	cp.KeyBindings = map[string]Binding{}
	for k, v := range c.KeyBindings {
		cp.KeyBindings[k] = v
	}
	cp.KeyNicknames = map[string]string{}
	for k, v := range c.KeyNicknames {
		cp.KeyNicknames[k] = v
	}
	cp.Models.Fetched = append([]Model(nil), c.Models.Fetched...)
	return &cp
}

// Set 替换配置：normalize → 落盘 → 重建并发信号量。痕迹收敛（key 池缩小时
// 清理已移除 key 的记账/冷却/credits）在 save 之后做——PruneUsage 自拿
// keyMu，不能在 mu 内调（锁序约定：无 mu → keyMu）。
func Set(next *Config) {
	next.normalize()
	mu.Lock()
	cfg = next
	n := next.MaxConcurrency
	mu.Unlock()
	save()
	PruneUsage(next.Keys)
	// rebuildSemLocked 只读包级 cfg 与 semMu，不再取 mu，故无需持 mu；
	// 并发上限以持锁段内取值传入，避免与 SetFetched 等并发替换无锁竞争（R1）。
	rebuildSemWith(n)
}

// save 原子落盘（临时文件 + rename）。marshal 持 keyMu → mu.RLock（锁序
// 固定 keyMu → mu，与 KeyStatus 一致；无任何 mu → keyMu 反向路径）。
func save() {
	saveMu.Lock()
	defer saveMu.Unlock()
	if ConfigPath == "" {
		return
	}
	keyMu.Lock()
	mu.RLock()
	disk := *cfg
	mu.RUnlock()
	data, err := json.MarshalIndent(&disk, "", "  ")
	keyMu.Unlock()
	if err != nil {
		fmt.Printf("  freepi config marshal failed: %v\n", err)
		return
	}
	// 统一走 kit 原子写（2026-12-14 审计）：临时文件唯一命名 + 写后 fsync +
	// rename + 按路径互斥；失败保留原文件、不直写目标——此前 rename 失败
	// 直写 ConfigPath，崩溃窗口内会截断成半截 JSON 毁掉整份配置。
	if err := kit.AtomicWriteFileErr(ConfigPath, data); err != nil {
		fmt.Printf("  freepi config save failed: %v\n", err)
	}
}

// SetConfigUseProxies 改写配置级走池开关并落盘（2026-11-17 配置重组口径：
// 开关住平台自己的配置文件）。写时复制：拷贝顶层 Config 改字段后 Set。
func SetConfigUseProxies(v *bool) {
	next := CloneConfig(Get())
	next.UseProxies = v
	Set(next)
}

// CurrentUseProxies 当前走池开关。nil = 未配置 = 缺省走池。
func CurrentUseProxies() *bool { return Get().UseProxies }

// ProxiesEnabled 未绑定凭据是否走共享代理池：缺省（nil）默认走池。
func ProxiesEnabled() bool {
	up := CurrentUseProxies()
	if up == nil {
		return true
	}
	return *up
}

// WeightOptimizeEnabled 额度权重优化开关（nil/缺省 = 启用——保留加权趋平
// 行为）。关闭时 PickKey 走网关全局账号轮转策略。
func (c *Config) WeightOptimizeEnabled() bool {
	return c.WeightOptimize == nil || *c.WeightOptimize
}

// WeightInterval 自动权重优化间隔分钟（<=0 回落默认 30；上限 1e6 分钟防
// int 溢出成负 time.Duration 导致刷新循环忙转）。
func (c *Config) WeightInterval() int {
	const maxWeightIntervalMinutes = 1_000_000
	if c.WeightIntervalMinutes > 0 {
		if c.WeightIntervalMinutes > maxWeightIntervalMinutes {
			return maxWeightIntervalMinutes
		}
		return c.WeightIntervalMinutes
	}
	return 30
}

// StickyEnabled 会话粘性开关（nil/缺省 = 启用——默认开，2026-11-25 用户定）。
func (c *Config) StickyEnabled() bool {
	return c.SessionSticky == nil || *c.SessionSticky
}

// RotateOnCompactEnabled 压缩后换 key 开关（nil/缺省 = 关，2026-12-10 用户定）。
func (c *Config) RotateOnCompactEnabled() bool {
	return c.RotateOnCompact != nil && *c.RotateOnCompact
}

// serverVersion 服务端 /client-version 回报的版本下限与最新版取到的高水位
// （2026-12-12 自校准）：目录拉取（5 分钟周期）与 chat 426 自愈时更新，
// 只升不降。易失状态同 catalogSyncedAt——重启归零，冷启动首拉即恢复。
var serverVersion atomic.Value // string

// CalibrateClientVersion 把服务端回报的 min/latest 并入高水位（只升不降）。
// min 是版本闸下限、latest 是官方当前版，任一比当前高水位大即抬升；两个都
// 不比当前大时无变化。返回值是校准后的高水位。并发安全：chat 请求协程与
// 目录刷新协程会同时校准，用 CAS 收敛（2026-12-12 审计：先 Load 再 Store
// 是读-改-写，并发时低值可能覆盖高值，违背「只升不降」）。
func CalibrateClientVersion(minV, latestV string) string {
	for {
		cur := ""
		var old any // atomic.Value 未写过时是 nil，CAS 必须按 nil 比较
		if v := serverVersion.Load(); v != nil {
			cur = v.(string)
			old = cur
		}
		next := cur
		for _, cand := range []string{minV, latestV} {
			cand = strings.TrimSpace(cand)
			if cand != "" && compareVersion(cand, next) > 0 {
				next = cand
			}
		}
		if next == cur {
			return cur
		}
		if serverVersion.CompareAndSwap(old, next) {
			return next
		}
	}
}

// EffectiveClientVersion x-client-version 头的生效值：面板覆盖值、包级默认
// 常量、服务端校准高水位三者取**较大者**（2026-12-09 用户定最大值口径，
// 2026-12-12 增服务端校准一路）。面板忘记改框里的旧值压不住新高水位；
// 服务端抬 min 后下一次校准（目录周期拉取或 426 自愈）即顶上，不必等发版。
// 非 x.y.z 形状的候选（仅可能来自手工改文件）按 0 参与比较，不放大畸形值。
// 每次调用读当前快照——面板热改或校准后即下一次请求生效，无需重启。
func (c *Config) EffectiveClientVersion() string {
	best := ClientVersion
	if cand := strings.TrimSpace(c.ClientVersion); cand != "" && compareVersion(cand, best) > 0 {
		best = cand
	}
	if v := serverVersion.Load(); v != nil {
		if cand := v.(string); compareVersion(cand, best) > 0 {
			best = cand
		}
	}
	return best
}

// compareVersion 逐段数值比较 x.y.z 形状的版本号：a<b 返回 -1，a==b 返回 0，
// a>b 返回 1。任一侧某段不是纯数字时该段按 0 计（不解析即不可比，按最小处理）。
func compareVersion(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		av, bv := 0, 0
		if i < len(as) {
			av, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			bv, _ = strconv.Atoi(bs[i])
		}
		if av != bv {
			if av < bv {
				return -1
			}
			return 1
		}
	}
	return 0
}

// ModelRouted 模型是否对外路由（2026-11-24 用户定）：白名单空/缺 = 目录全部
// 路由（默认）；非空 = 仅白名单内的模型提供路由。/v1/models 与 chat 入口
// 同判定——「列出来的必须调得通」的镜像面「没列的必调不到」。
func (c *Config) ModelRouted(id string) bool {
	if len(c.RoutedModels) == 0 {
		return true
	}
	for _, m := range c.RoutedModels {
		if m == id {
			return true
		}
	}
	return false
}

// KeyStatus 面板展示用的每 key 运行时状态（key 值打码，明文不出口）。
// token 记账/冷却/credits 在痕迹表（keyMu 域的就地写活 map），读它们必须
// 持 keyMu（Keys/KeyBindings 走写时复制，无锁读安全）。
func KeyStatus() []map[string]any {
	keyMu.Lock()
	defer keyMu.Unlock()
	now := time.Now()
	c := Get()
	u := usageLocked()
	out := make([]map[string]any, 0, len(c.Keys))
	// 额度权重（wb 权重列同思想）：credits 快照已知 = 剩余额度，未知 = 1；
	// weightShare = 占 Σ权重百分比（面板权重列与优化计划同源）。
	var totalW int64
	ws := make([]int64, len(c.Keys))
	for i, k := range c.Keys {
		ws[i] = effectiveWeightLocked(k)
		totalW += ws[i]
	}
	activeBindings := activeBindingCountsLocked()
	for i, k := range c.Keys {
		st := map[string]any{
			"index":          i,
			"keyMask":        maskKey(k),
			"routingEnabled": c.RoutingEnabled(k),
			// 昵称（账号列堆叠展示）：空 = 显示掩码 key。
			"nickname": c.KeyNicknames[k],
			"weight":   ws[i],
			// 活跃会话（10min 窗口内指向该 key 的线程绑定数）。
			"activeBindings": activeBindings[k],
		}
		if totalW > 0 {
			st["weightShare"] = fmt.Sprintf("%.1f", float64(ws[i])/float64(totalW)*100)
		}
		// JWT 过期时间（状态列小字，照 TraeWork 的 token 过期行）
		if exp, ok := jwtExpFromToken(k); ok {
			st["jwtExpiresAt"] = exp.Format(time.RFC3339)
			st["jwtExpired"] = now.After(exp)
		}
		if u != nil {
			if ts, ok := u.KeyTokens[k]; ok {
				st["tokensToday"] = ts.Today
				st["tokensTotal"] = ts.Total
				if !ts.LastUsedAt.IsZero() {
					st["lastUsed"] = ts.LastUsedAt.Format(time.RFC3339)
				}
			}
			if cr, ok := u.Credits[k]; ok {
				st["creditsLeft"] = cr.Remaining
				st["creditsAllowance"] = cr.Allowance
				if cr.RefillAt != "" {
					st["creditsRefillAt"] = cr.RefillAt
				}
				if cr.Handle != "" {
					st["handle"] = cr.Handle
				}
				// 上游降级惩罚（slow_tier）：面板状态列右侧徽章 + 悬浮详情。
				if cr.Slow != nil {
					st["slowPenalty"] = true
					if cr.Slow.Until != "" {
						st["slowUntil"] = cr.Slow.Until
					}
					if cr.Slow.Notice != "" {
						st["slowNotice"] = cr.Slow.Notice
					}
				}
			}
		}
		if b, ok := c.KeyBindings[k]; ok && (b.Main != "" || b.Backup != "") {
			st["proxyMain"] = b.Main
			st["proxyBackup"] = b.Backup
		}
		if u != nil {
			// 常规冷却与降级惩罚同一判定（coolingUntilLocked）：惩罚期内状态
			// 列显示冷却，右侧另有降级徽章；Until 不可解析时只置冷却标记。
			if until, ok := coolingUntilLocked(k, now); ok {
				st["cooling"] = true
				if !until.IsZero() {
					st["cooldownUntil"] = until.Format(time.RFC3339)
				}
			} else {
				st["cooling"] = false
			}
		} else {
			st["cooling"] = false
		}
		out = append(out, st)
	}
	return out
}

// BindingOf key 的出口绑定；未绑定时 bound=false。
func BindingOf(key string) (main, backup string, bound bool) {
	c := Get()
	b, ok := c.KeyBindings[key]
	if !ok || (b.Main == "" && b.Backup == "") {
		return "", "", false
	}
	return b.Main, b.Backup, true
}

// ============ 并发信号量 ============
//
// 平台级信号量（MaxConcurrency，防瞬时打满上游）。Set/Load 时重建；正在
// 飞行的请求持旧信号量完成，新请求换新信号量。per-key 的单请求排他
// （concurrent 闸门对策）在 pool.go 的 inFlight 表，与本信号量正交。

var semMu sync.Mutex
var sem chan struct{}

// rebuildSemLocked 重建平台并发信号量。调用方必须已持有 mu 写锁或根本未持
// 锁——Go 的 RWMutex 不可重入，持锁者再调 Get() 会在 RLock 上自死锁
// （Load 走的就是这条路径）。上限值经 rebuildSemWith 显式传入，不再在锁外
// 无锁读全局 cfg 指针（R1 数据竞争）。
func rebuildSemLocked() {
	rebuildSemWith(cfg.MaxConcurrency)
}

func rebuildSemWith(n int) {
	semMu.Lock()
	defer semMu.Unlock()
	if n <= 0 {
		n = 8
	}
	sem = make(chan struct{}, n)
}

func semFor(n int) chan struct{} {
	semMu.Lock()
	defer semMu.Unlock()
	if sem == nil || cap(sem) != n {
		sem = make(chan struct{}, n)
	}
	return sem
}

// acquireSem 占一个并发槽位并返回该槽位所属信号量；ctx 取消时不占用。
// 释放必须用这里返回的 channel：Set 会整体重建，重查会释放到新表上永久阻塞。
func acquireSem(ctx context.Context, n int) (chan struct{}, bool) {
	s := semFor(n)
	select {
	case s <- struct{}{}:
		return s, true
	case <-ctx.Done():
		return nil, false
	}
}

func releaseSem(s chan struct{}) {
	if s != nil {
		<-s
	}
}

// ============ 凭据校验（参考 pingmike2/freepi-magpie-plugin 的 cleanToken/jwtShape）============

// CleanToken 清洗粘贴的凭据：剥离整行 env（FREEPI_TOKEN=eyJ…）、export 前缀、
// 引号、Bearer 前缀与空白，只留 JWT 本体。返回空串 = 没有可用的凭据。
func CleanToken(raw string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			text = line
			break
		}
	}
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "export ")
	if i := strings.IndexByte(text, '='); i > 0 && isEnvName(text[:i]) {
		text = text[i+1:]
	}
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "Bearer ")
	text = strings.TrimPrefix(text, "bearer ")
	text = strings.Trim(text, "\"'`")
	text = strings.Join(strings.Fields(text), "")
	return text
}

// isEnvName 判定等号左侧是否形似环境变量名（FREEPI_TOKEN 等）。
func isEnvName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' {
			continue
		}
		if i > 0 && c >= '0' && c <= '9' {
			continue
		}
		return false
	}
	return true
}

// jwtExpFromToken 从 JWT payload 解析 exp（unix 秒）。解析失败/无 exp 返回
// false——过期时间是展示信息，缺失不影响路由，键的真伪仍由 /me 或首次请求裁决。
func jwtExpFromToken(key string) (time.Time, bool) {
	parts := strings.Split(key, ".")
	if len(parts) != 3 {
		return time.Time{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, false
	}
	var payload struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil || payload.Exp <= 0 {
		return time.Time{}, false
	}
	return time.Unix(payload.Exp, 0), true
}

// ValidateJWT 粘贴时先报形状问题再发上游（参考 plugin jwtShape）：三段
// base64url、全 ASCII 可见、HS256 签名段 43 字符。返回 nil = 形状合法
// （内容真伪仍由 /me 或首次请求裁决）。
func ValidateJWT(key string) error {
	parts := strings.Split(key, ".")
	if len(parts) != 3 {
		return fmt.Errorf("that is not a JWT: it has %d parts, a token has 3", len(parts))
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7e {
			return fmt.Errorf("that token has a non-ASCII character at position %d — a dash or quote was mangled on the way; copy it again straight from the CLI output", i+1)
		}
	}
	if len(parts[2]) != 43 {
		return fmt.Errorf("that token's signature is %d characters, a valid one is 43 — part of it was lost; copy it again straight from the CLI output", len(parts[2]))
	}
	return nil
}
