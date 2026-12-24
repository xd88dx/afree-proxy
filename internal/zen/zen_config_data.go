package zen

// zen 配置数据结构与存取（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
)

// ============ zen 配置 ============

type ZenCompactConfig struct {
	Auto         bool   `json:"auto"`         // 官方风格摘要压缩开关
	Buffer       int    `json:"buffer"`       // 预留输出缓冲 token,默认 20000
	KeepTokens   int    `json:"keepTokens"`   // 尾部保留 token 预算,默认 8000
	SummaryModel string `json:"summaryModel"` // 摘要模型,空=用请求模型
	MaxSummary   int    `json:"maxSummary"`   // 摘要最大输出 token,默认 4096
}

type ZenConfigData struct {
	Keys []string `json:"keys,omitempty"` // zen 多 key 池，请求按 round-robin 轮转
	// （旧单 key 兼容字段 Key 已随 2026-11-05 清理移除：现网配置均为 keys 数组
	// 形态，旧文件残留的 "key" 键按 JSON 未知字段忽略。）
	// OrgID：OAuth 账户的组织 ID（x-opencode-org-id）。CLI v2 在 OAuth
	// 账户流量中发该头，原始 API key 流量中没有。网关无法从 key 字符串
	// 推导它，空值即省略（正确）；使用 OAuth token 作 key 时，应从
	// 账户元数据填入，否则上游看到 OAuth token 却无 org 头，与官方
	// 客户端形态不一致。绝不编造。
	OrgID          string           `json:"orgID,omitempty"`
	BaseURL        string           `json:"baseURL"`
	MaxConcurrency int              `json:"maxConcurrency"` // zen 上游最大并发,防 worker 瞬时超限,默认 8
	Retries        int              `json:"retries"`        // 限流/网络错误重试次数,默认 3
	Compaction     ZenCompactConfig `json:"compaction"`
	// KeyBindings 反过来留在这里:它的键是 key 明文,属于 key 自己的数据。放进
	// proxy-config.json 会让同一批明文 key 在 zen-config.json 的 keys 数组和
	// 代理文件里各存一份,冗余且容易写不一致。其他平台(or/other)的绑定
	// 表同理留在各自配置文件里。
	KeyBindings map[string]exitpool.Binding `json:"keyBindings,omitempty"`
	//
	// zen key 的路由参与表：key 明文 -> 是否进入请求轮转（面板"启用"列勾选）。
	// nil/缺项 = 参与。路由启用是铸造的前提（父集语义）：禁用路由的 key 不参与
	// 选号，收割机也不再为它铸造会话（ZenKeyAutoHarvestEnabled）。
	KeyRoutingEnabled map[string]bool `json:"keyRoutingEnabled,omitempty"`
	// KeyNicknames zen key 昵称表（账号列堆叠展示，2026-11-19）：key 明文 ->
	// 显示名。仅影响面板展示，不参与路由；空/缺 = 显示掩码 key。
	KeyNicknames map[string]string `json:"keyNicknames,omitempty"`
	// SessionRotateMinutes 已删除（2026-11-15 死配置清理）：后台粘性会话
	// rotator 已废弃（2026-11-08 随 a8fe356 吸收上游移除），旧 config 键经
	// JSON 未知字段自然忽略。
	// PinProxyPerKey 每个 key/账号固定一个出口代理（默认 true）。指针类型：
	// nil = 旧配置文件没有该键 → 按默认开启处理（见 PinProxyPerKeyEnabled）。
	// 关闭后恢复按请求轮转（zen 按 key 的 IP 指纹会重新出现，仅排障用）。
	PinProxyPerKey *bool `json:"pinProxyPerKey,omitempty"`
	// Cool（key 冷却表）与 KeyTokens（key token 记账）已拆出到独立
	// zen-state.json（zen_usage.go，2026-10-31）：它们是随请求/429 变化的
	// 使用痕迹，留在配置文件里会干扰外部对配置变更的监测。运行时真身仍是
	// 包级 zenKeyCool/zenKeyTokens（zenKeyMu 保护），冷却落盘持久化语义不变。
}

// ProxyRuleKinds 等代理规则 kind 白名单与排除表清理原语已迁
// internal/exitpool/binding.go（2026-11-22：消费方全在 app 层，与 zen 平台
// 调度无关，语义归属代理规则域）；app 侧经 zen_bridge 改指 exitpool。

// ZenKeyAutoHarvestEnabled 报告 key 是否参与自动铸造（启动补缺 / 403 触发 /
// 周期巡检 / 面板 Mint）。铸造跟随路由启用：路由关 = 该 key 不出请求，无需
// 会话，也不铸造；空 key 不铸造。
func ZenKeyAutoHarvestEnabled(key string) bool {
	if key == "" {
		return false
	}
	return ZenKeyRoutingEnabled(key)
}

// ZenKeyRoutingEnabled key 是否参与请求路由（"启用"列）。nil/缺项 = 参与；
// 空 key 不参与（配置池里不会有空项，这里只做防御）。
func ZenKeyRoutingEnabled(key string) bool {
	if key == "" {
		return false
	}
	cfg := GetZenConfig()
	if v, ok := cfg.KeyRoutingEnabled[key]; ok {
		return v
	}
	return true
}

// ZenHasRoutableKey 是否存在参与路由的启用 key（面板模型目录/刷新的展示
// 门控，与 platformHasRoutableCredential 的 zen 分支同判定）。
func ZenHasRoutableKey() bool {
	for _, k := range GetZenConfig().Keys {
		if ZenKeyRoutingEnabled(k) {
			return true
		}
	}
	return false
}

// ReconcileZenKeyRouting 整体替换 key 池后对齐"参与路由"表（面板保存 key 列表
// 时调用）。统一口径：新引入的 key 默认不参与路由（面板勾选"启用"后才生效，
// 与 Cline/WorkBuddy 的新增身份默认禁用一致）；已有 key 保持原状态；被移除的
// key 清理表项，避免陈旧数据。
func ReconcileZenKeyRouting(next, cur *ZenConfigData) {
	oldKeys := map[string]bool{}
	for _, k := range cur.Keys {
		oldKeys[k] = true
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
		if !oldKeys[k] && k != "" {
			routing[k] = false // 新 key 强制默认禁用（覆盖可能的陈旧表项）
		}
	}
	if len(routing) == 0 {
		next.KeyRoutingEnabled = nil
		return
	}
	next.KeyRoutingEnabled = routing
}

// ReorderZenKeys 按旧 index 置换重排 zen key 池（管理面板拖拽排序）。
// order[i] = 重排后第 i 个位置上的原 index；面板只见掩码不见 key 明文，
// 因此协议用 index 置换而非 key 值。order 必须覆盖全部 key（缺失的按原相对
// 顺序追加在尾部，重复 index 幂等跳过；越界 index 整体拒绝）。
// 持久化、Key=Keys[0] 兼容字段同步、轮转游标归零都由 SetZenConfig 统一处理
// ——重排后 round-robin 从第一个 key 重新开始，与新顺序的语义一致。
// 冷却/token/会话粘性都按 key 明文存储，与顺序无关，重排零影响。
func ReorderZenKeys(order []int) error {
	cfg := GetZenConfig()
	n := len(cfg.Keys)
	if len(order) == 0 {
		return fmt.Errorf("order is required")
	}
	next := make([]string, 0, n)
	seen := make(map[int]bool, n)
	for _, idx := range order {
		if idx < 0 || idx >= n {
			return fmt.Errorf("key index out of range: %d", idx)
		}
		if seen[idx] {
			continue
		}
		seen[idx] = true
		next = append(next, cfg.Keys[idx])
	}
	if len(next) != n {
		for i, k := range cfg.Keys {
			if !seen[i] {
				next = append(next, k)
			}
		}
	}
	nc := *cfg
	nc.Keys = next
	SetZenConfig(&nc)
	return nil
}

func DefaultZenConfig() *ZenConfigData {
	return &ZenConfigData{
		// 不再有匿名 "public" 兜底：没有 key 就是空池，平台不可路由。
		Keys:           nil,
		BaseURL:        ZenAPIBase,
		MaxConcurrency: 8,
		Retries:        3,
		// 每 key 固定出口：2026-10-21 起 zen 按 key 记录出口 IP，轮转会
		// 让整池 key 被判可疑，故默认开启（无代理时自动退回直连）。
		PinProxyPerKey: BoolPtr(true),
		Compaction: ZenCompactConfig{
			Auto:       true,
			Buffer:     DefaultCompactBuffer,
			KeepTokens: 8000,
			MaxSummary: 4096,
		},
	}
}

var (
	ZenConfig   = LoadZenConfig()
	zenConfigMu sync.Mutex
)

// 并发信号量：zen 上游最大并发（maxConcurrency 配置，RebuildZenSem 重建）。
var (
	zenSem     chan struct{}
	zenStateMu sync.Mutex
)

func init() {
	RebuildZenSem()
	// 冷却/记账从独立痕迹文件回填（zen_usage.go，2026-10-31 拆分；原从
	// ZenConfig .Cool/KeyTokens 回填的路径随字段一并移除）。
	LoadZenUsage()
}

func RebuildZenSem() {
	cfg := GetZenConfig()
	n := cfg.MaxConcurrency
	if n <= 0 {
		n = 8
	}
	zenStateMu.Lock()
	zenSem = make(chan struct{}, n)
	zenStateMu.Unlock()
}

// ZenClientErrorStatus 把 zen 上游的错误映射成回给客户端的 HTTP 状态码。
//
// 默认 502：网关确实没能从上游拿到 2xx，语义是"坏网关"。
// 限流例外：上游 429 是"我这个 key 用完了，你等会再来"，原因在客户端可以
// 应对的一侧（退避重试、换模型）。回 502 会让 IDE 认为网关坏了——实测
// OpenCode/Claude 系客户端对 502 的处置是标记服务不可用，而对 429 会按
// Retry-After 退避重试。故 429 原样透传状态码。
func ZenClientErrorStatus(err error) int {
	// 2026-11-09 起 429 透传判定由 upstreamErrorStatus 全平台共用,本函数保留为
	// zen 调用点的可读别名(行为不变:429 → 429,其余 → 502)。
	return Host.UpstreamErrorStatus(err, http.StatusBadGateway)
}

// IsRateLimited 限流信号识别: 429/503 直接命中; 502/403 按错误体关键词。
// 关键词含配额耗尽类措辞——它们与限流同样应触发冷却/换 key，而不是当作
// 普通错误立刻回给客户端。
func IsRateLimited(status int, body string) bool {
	if status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable {
		return true
	}
	if status == http.StatusBadGateway || status == http.StatusForbidden {
		low := strings.ToLower(body)
		for _, kw := range []string{
			"resourceexhausted", "limit reached", "rate limit", "too many", "overloaded", "busy",
			"quota", "exceeded", "insufficient",
		} {
			if strings.Contains(low, kw) {
				return true
			}
		}
	}
	return false
}

// NormalizeZenKeys 规范 key 池：去空去重、剔除遗留的匿名哨兵 "public"
// （2026-10-26 起不再支持匿名访问）。允许空池：没有 key 时 zen 平台不可路由
// （目录隐藏、请求明确报错），不再回退到无凭据的 "public"。
func NormalizeZenKeys(cfg *ZenConfigData) {
	cleaned := make([]string, 0, len(cfg.Keys))
	seen := map[string]bool{}
	for _, k := range cfg.Keys {
		k = strings.TrimSpace(k)
		if k == "" || k == "public" || seen[k] {
			continue
		}
		seen[k] = true
		cleaned = append(cleaned, k)
	}
	cfg.Keys = cleaned
}

func LoadZenConfig() *ZenConfigData {
	// 配置本体与 sessions 同住 zen-config.json，
	// 这里只取 zen 段（损坏留档与迁移逻辑都在 LoadZenConfigFileLocked 里）。
	zenFileMu.Lock()
	file := LoadZenConfigFileLocked()
	zenFileMu.Unlock()
	cfg := &file.ZenConfigData
	// ZEN_ORG_ID：OAuth 账户的组织 ID，写入 x-opencode-org-id 头。原始 API key
	// 里没有这个信息，无法推导；只有用 OAuth token 作 key 时才需要显式配置。
	// 未设置即沿用配置文件里的值（空 = 省略该头，上游对原始 key 流量也不发）。
	if org := kit.EnvStr("ZEN_ORG_ID"); org != "" {
		cfg.OrgID = org
		log.Printf("zen org id set from env: %s", org)
	}
	NormalizeZenKeys(cfg)
	NormalizeZenRetries(cfg)
	if cfg.BaseURL == "" {
		cfg.BaseURL = ZenAPIBase
	}
	// PinProxyPerKey 缺省物化（上游 3758eb7）：旧配置文件没有该键时按"开启"
	// 落定为显式值。使用侧 PinProxyPerKeyEnabled 本就把 nil 解释为开启，这里
	// 物化让缺省语义在读取后即可见、下次保存即写回配置文件。
	if cfg.PinProxyPerKey == nil {
		cfg.PinProxyPerKey = BoolPtr(true)
	}
	// 配置文件是外部可编辑的，也要过同一把校验锁：否则绕过管理面板的校验
	//（改文件即可）就能把 zen key 发去内网。非法值就地回退到默认，不阻断启动
	// —— zen 只是可选上游，不该因为它启动失败。
	if err := ValidateZenUpstreamBase(cfg.BaseURL); err != nil {
		log.Printf("zen baseURL rejected from config file (%v), falling back to %s", err, ZenAPIBase)
		cfg.BaseURL = ZenAPIBase
	}
	return cfg
}

func SaveZenConfig() {
	zenConfigMu.Lock()
	next := *ZenConfig
	zenConfigMu.Unlock()
	// 只覆盖 zen 段，sessions 原样保留。冷却/记账
	// 已拆到 zen-state.json（zen_usage.go），不再随配置落盘。
	MutateZenConfigFile(func(f *ZenConfigFileData) {
		f.ZenConfigData = next
	})
}

// RawZenConfig 池真身指针访问（测试白盒替换）。
func RawZenConfig() *ZenConfigData { return ZenConfig }

// GetZenConfig 活配置读。
func GetZenConfig() *ZenConfigData {
	zenConfigMu.Lock()
	defer zenConfigMu.Unlock()
	return ZenConfig
}

// SetZenKeyBindings 只替换 zen key 的代理绑定段并落盘。不走 SetZenConfig ——
// 那条路会重建信号量、重置轮转游标、按 key 列表清理各种状态,对"只改绑定"
// 是过度副作用。
func SetZenKeyBindings(m map[string]exitpool.Binding) {
	zenConfigMu.Lock()
	next := *ZenConfig
	next.KeyBindings = m
	ZenConfig = &next
	zenConfigMu.Unlock()
	SaveZenConfig()
}

// ReloadKeyBindings 绑定段热重载（2026-12-24 主备同步）：同步脚本把新
// zen-config.json 原子写到备机后调用，只重读绑定段（KeyBindings +
// EgressBindings），不重启、不中断在途请求、不清冷却/记账/游标、不回写
// 落盘。只读解析，不走 LoadZenConfigFileLocked——那条路对损坏文件会改名
// 隔离并回落默认，半截/损坏文件时绝不能动当前有效配置，直接返回 error。
func ReloadKeyBindings() (int, error) {
	raw, err := os.ReadFile(ZenConfigPath())
	if err != nil {
		return 0, fmt.Errorf("reload zen bindings: read: %w", err)
	}
	var f ZenConfigFileData
	if err := json.Unmarshal(raw, &f); err != nil {
		return 0, fmt.Errorf("reload zen bindings: parse: %w", err)
	}
	zenConfigMu.Lock()
	next := *ZenConfig
	next.KeyBindings = f.KeyBindings
	ZenConfig = &next
	zenConfigMu.Unlock()
	if f.EgressBindings != nil {
		EgressMu.Lock()
		EgressBindings = f.EgressBindings
		EgressLoaded = true
		EgressMu.Unlock()
	}
	return len(f.KeyBindings), nil
}

func SetZenConfig(c *ZenConfigData) {
	NormalizeZenKeys(c)
	valid := map[string]bool{}
	for _, k := range c.Keys {
		valid[k] = true
	}
	// 路由参与表随 key 列表清理必须在发布新配置指针**之前**完成：读者拿到
	// 指针后无锁读该 map，发布后再原地 delete 会形成 concurrent map write。
	if len(c.KeyRoutingEnabled) > 0 {
		for k := range c.KeyRoutingEnabled {
			if !valid[k] {
				delete(c.KeyRoutingEnabled, k)
			}
		}
		if len(c.KeyRoutingEnabled) == 0 {
			c.KeyRoutingEnabled = nil
		}
	}
	zenConfigMu.Lock()
	ZenConfig = c
	zenConfigMu.Unlock()
	RebuildZenSem()
	zenKeyMu.Lock()
	// 冷却/记账真身保留运行期现值（2026-10-31 拆分：痕迹不再随配置回填，
	// 备份导入不还原冷却/记账，与 or/other 口径一致）；已移除 key 的
	// 条目清理掉。
	for k := range zenKeyCool {
		if !valid[k] {
			delete(zenKeyCool, k)
		}
	}
	for k := range zenKeyTokens {
		if !valid[k] {
			delete(zenKeyTokens, k)
		}
	}
	ZenKeyIdx = 0
	zenKeyMu.Unlock()
	// 会话粘性与收割计数同样按 key 存储，移除的 key 必须一并清掉：否则长跑容器
	// 上轮换 key 会让 .zen-sessions.json 与两个收割表单调增长，被删掉的旧 key
	// 的粘性身份还留在盘上。
	PruneZenKeyState(valid)
	// key 列表变化都要重算 egress 绑定：新 key 分配空闲代理、被移除的 key
	// 释放代理（代理池变化侧的挂钩在 setProxyPool，本地代理池不在 zen 配置里）。
	ReconcileEgressBindings()
	// 落盘放最后：配置写 zen-config.json；冷却/记账的现值落痕迹文件
	// （zen-state.json，key 移除后的清理结果随本次落盘持久化）。
	SaveZenConfig()
	SaveZenUsage()
}

// ValidateZenUpstreamBase 校验管理面板设置的 zen 上游基地址。
//
// BaseURL 是"把 zen key 发到哪里"的开关，所以它既是 SSRF 入口也是凭据外泄
// 入口。目录同步那条路径只接受 https://opencode.ai/inference/...；管理面板
// 则必须放行自建中转/抓包代理（这是文档化的用法），不能套用同一把锁。折中：
// 要求绝对 URL + http/https + 有 host，并显式拒绝回环/链路本地/私网地址 ——
// 一个"上游中转"没有任何理由指向 127.0.0.1 或 169.254.169.254。
//
// ZEN_ALLOW_PRIVATE_BASE=true 可放行私网（本地跑 mock 上游测试用）。
func ValidateZenUpstreamBase(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("baseURL 无法解析: %v", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("baseURL 必须是 http:// 或 https:// 开头，得到 %q", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("baseURL 缺少主机名")
	}
	if ZenAllowPrivateBase() {
		return nil
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
			ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return fmt.Errorf("baseURL 指向内网/回环地址 %q 被拒绝（如需本地测试请设 ZEN_ALLOW_PRIVATE_BASE=true）", host)
		}
		return nil
	}
	lower := strings.ToLower(host)
	if lower == "localhost" || strings.HasSuffix(lower, ".localhost") ||
		strings.HasSuffix(lower, ".local") || strings.HasSuffix(lower, ".internal") {
		return fmt.Errorf("baseURL 指向内网主机 %q 被拒绝（如需本地测试请设 ZEN_ALLOW_PRIVATE_BASE=true）", host)
	}
	return nil
}

func ZenAllowPrivateBase() bool {
	v, ok := kit.EnvBool("ZEN_ALLOW_PRIVATE_BASE")
	return ok && v
}

// ValidateProxyList 校验代理列表格式: 支持 http/https/socks5/socks5h, 必须包含 host:port。
func ValidateProxyList(proxies []string) error {
	for _, p := range proxies {
		line := strings.TrimSpace(p)
		if line == "" {
			continue
		}
		u, err := url.Parse(line)
		if err != nil {
			return fmt.Errorf("invalid proxy line %q: %v", line, err)
		}
		switch u.Scheme {
		case "http", "https", "socks5", "socks5h":
		default:
			return fmt.Errorf("proxy %q: unsupported scheme (supported: http/https/socks5/socks5h)", line)
		}
		if u.Host == "" {
			return fmt.Errorf("代理 %q 缺少 host:port", line)
		}
		if _, _, err := net.SplitHostPort(u.Host); err != nil {
			return fmt.Errorf("代理 %q 缺少端口: %v", line, err)
		}
	}
	return nil
}
