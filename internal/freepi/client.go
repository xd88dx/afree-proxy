package freepi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	mathrand "math/rand"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/kit"
)

// ============ 上游调用（含三道闸门处理）============
//
// 请求体白名单透传与轮转骨架与 internal/other 同构（exitFn 注入出口、
// 限流换 key、网络错误退避）。FreePI 特有：每次上游尝试前打广告曝光对
// （CLI 行为），并按闸门自愈——
//
//	ads_required (403)：账号必须先看完一次广告曝光。重打曝光对后重试一次。
//	concurrent_session (409/429)：四会话槽占满（30 分钟自动释放）。
//		POST /session/reset 后按 250/600/1200/2400ms（±25% 抖动）退避重试。
//	concurrent (429)：单账号同时一个请求。走既有限流路径（短冷却+换 key），
//		选号侧另有在途排他（pool.go）避免无谓 429。
//
// 闸门语义依据 pingmike2/freepi-magpie-plugin（0.3.16 实测注释）。

// HTTPError 类型化上游错误（携带状态码与响应体片段）。
type HTTPError struct {
	Status      int
	Body        string
	RateLimited bool
	// RetryAfter 上游 Retry-After 头的解析结果（0 = 未给，外层用缺省）。
	RetryAfter time.Duration
}

func (e *HTTPError) Error() string { return fmt.Sprintf("freepi api %d: %s", e.Status, e.Body) }

// HTTPStatus 让网关统一提取上游状态码（429 需原样透传给客户端）。
func (e *HTTPError) HTTPStatus() int { return e.Status }

type pinKeyCtx struct{}

// WithPinKey 把固定 key 放进 ctx（面板 Test 用）。
func WithPinKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, pinKeyCtx{}, key)
}

// chatBodyKeys 只保留 OpenAI 兼容白名单字段（上游文档声明的参数集）。
var chatBodyKeys = []string{
	"tools", "tool_choice", "parallel_tool_calls",
	"temperature", "top_p", "stop", "presence_penalty", "frequency_penalty",
	"response_format", "user", "n", "seed", "stream_options",
}

// 逐模型思考形态（2026-12-12 自参考插件实测名单移植）：
//   - noReasoningModels：不做独立思考的一遍（2026-12-11 一词 prompt 全目录
//     采样，其余模型都回 reasoning_content、仅这六个不回）；
//   - effortModels：真正吃 reasoning_effort 档位的只有两个（glm 实测
//     low→0 字思考、high→207 字）；其余会思考的模型固定深度思考。
//
// 名单只影响网关侧兜底（见 BuildBody），不进对外目录声明——对外 7 字段
// 口径（2026-11-28 用户定）没有 reasoning 维度，硬塞会破坏全平台目录契约。
var noReasoningModels = map[string]bool{
	"gemini-4-hydrogen": true,
	"gemini-4-neon":     true,
	"gpt-6.2-astra":     true,
	"solar-mini-4":      true,
	"solar-pro-4":       true,
	"uncensored-1.2":    true,
}

var effortModels = map[string]bool{
	"deepseek-v4.1-flash": true,
	"glm-5.3-flash":       true,
}

// thinkingMinTokens 会思考模型的输出额度下限：思考吃 max_tokens，客户端
// 预留太小会把整个预算烧在思考上、正文为空（上游 502 原文即此形态）。
const thinkingMinTokens = 4096

// BuildBody 构造 chat/completions 请求体：白名单字段透传 + model/messages/
// max_tokens，model 改写为目标模型 ID。
//
// 思考兜底（2026-12-12，插件 1799080e1 同源实测）：会思考的模型若客户端
// 没给 max_tokens（或给得过小），抬到 thinkingMinTokens——两键
// （max_tokens/max_completion_tokens）谁在场抬谁，都不在场补 max_tokens；
// 不思考模型原样。reasoning_effort 只对 effortModels 下发为 reasoning.effort，
// 其余模型（固定深度思考与不思考）一律不下发，避免给不支持的模型塞档位。
func BuildBody(params map[string]any, modelID string, stream bool) map[string]any {
	body := map[string]any{}
	for _, k := range chatBodyKeys {
		if v, ok := params[k]; ok {
			body[k] = v
		}
	}
	if v, ok := params["messages"]; ok {
		body["messages"] = v
	}
	if v, ok := params["max_tokens"]; ok {
		body["max_tokens"] = v
	}
	if v, ok := params["max_completion_tokens"]; ok {
		body["max_completion_tokens"] = v
	}
	body["model"] = modelID
	body["stream"] = stream
	if !noReasoningModels[modelID] {
		floorThinkingBudget(body)
	}
	if effortModels[modelID] {
		if eff, ok := params["reasoning_effort"].(string); ok && eff != "" {
			body["reasoning"] = map[string]any{"effort": eff}
		} else if eff, ok := params["reasoningEffort"].(string); ok && eff != "" {
			body["reasoning"] = map[string]any{"effort": eff}
		}
	}
	return body
}

// floorThinkingBudget 把会思考模型的输出额度抬到下限（就地改 body）。
// 额度来源计数：float64（JSON 数字默认形态）小于下限、或缺失时抬升；
// 非数字形态（如字符串）视为客户端显式值不动。两键都有时各自钳——
// 上游两个键同义以其一为准，双钳不改变谁生效。
func floorThinkingBudget(body map[string]any) {
	floored := false
	for _, k := range []string{"max_tokens", "max_completion_tokens"} {
		v, ok := body[k]
		if !ok {
			continue
		}
		floored = true
		if f, isNum := v.(float64); isNum && f < thinkingMinTokens {
			body[k] = float64(thinkingMinTokens)
		}
	}
	if !floored {
		body["max_tokens"] = thinkingMinTokens
	}
}

// clientProvider 按代理 URL 取 HTTP client 的工厂（由主包注入：Chrome
// 指纹栈 + 出口冷却/健康统计钩子，other 同款口径）。走本包统一的 RWMutex
// 快照模式（2026-12-12 审计 FP-4：此前裸读写，装配后注入/测试直写即 race）。
var (
	clientProviderMu sync.RWMutex
	clientProvider   func(proxyURL string) *http.Client
)

// attemptObserver 请求日志观测钩子（主包注入）：仅观测，不参与路由。
var (
	attemptObserverMu sync.RWMutex
	attemptObserver   func(ctx context.Context, key, proxyURL string)
)

// proxyObserver 出口成败观测钩子（主包注入）：把代理出口的成败与握手耗时
// 回传给网关的代理健康统计（在线率/平均握手延迟）。仅观测，不参与路由。
var (
	proxyObserverMu sync.RWMutex
	proxyObserver   func(proxyURL string, ok bool, err error, hsMs int64)
)

// SetClientProvider 注入 HTTP client 工厂（主包装配期调用）。
func SetClientProvider(f func(proxyURL string) *http.Client) {
	clientProviderMu.Lock()
	clientProvider = f
	clientProviderMu.Unlock()
}

// getClientProvider 快照读工厂（测试另走 SetClientProvider 注入，不直写变量）。
func getClientProvider() func(proxyURL string) *http.Client {
	clientProviderMu.RLock()
	defer clientProviderMu.RUnlock()
	return clientProvider
}

// SetAttemptObserver 注入「命中 key + 出口」观测钩子（主包装配期调用）。
// Chat 每次选定 key 并解析出出口后回调一次，供网关填请求日志的
// 「账号/Key」「代理」两列。key 为明文，由注入方自行转序号与查绑定。
func SetAttemptObserver(f func(ctx context.Context, key, proxyURL string)) {
	attemptObserverMu.Lock()
	attemptObserver = f
	attemptObserverMu.Unlock()
}

// SetProxyObserver 注入出口成败观测钩子（主包装配期调用）。
func SetProxyObserver(f func(proxyURL string, ok bool, err error, hsMs int64)) {
	proxyObserverMu.Lock()
	proxyObserver = f
	proxyObserverMu.Unlock()
}

// observeAttempt 回报一次 key 命中（无钩子时零成本跳过）。
func observeAttempt(ctx context.Context, key, proxyURL string) {
	attemptObserverMu.RLock()
	obs := attemptObserver
	attemptObserverMu.RUnlock()
	if obs != nil {
		obs(ctx, key, proxyURL)
	}
}

// observeProxy 回报一次出口成败（无钩子时零成本跳过）。
func observeProxy(proxyURL string, ok bool, err error, hsMs int64) {
	proxyObserverMu.RLock()
	obs := proxyObserver
	proxyObserverMu.RUnlock()
	if obs != nil {
		obs(proxyURL, ok, err, hsMs)
	}
}

func httpClientFor(proxyURL string) *http.Client {
	if p := getClientProvider(); p != nil {
		return p(proxyURL)
	}
	return http.DefaultClient
}

// streamIdleTimeout 上游响应体流中空闲上限（kit.MonitorBody，300s 同 other；
// 响应头阶段由 client 工厂的 ResponseHeaderTimeout 管，两者不重叠）。
var streamIdleTimeout = 300 * time.Second

// freepiUserAgent 出站 User-Agent：真实 CLI（本机 free-pi-cli 0.6.35 实测）
// 不设 UA，Node fetch 默认发 "node"。Go 不设会发 Go-http-client/1.1，故显式
// 对齐成 "node"。这是 CLI 身份仿真的一部分（上游按客户端身份决定免费层是否
// 追加推广尾注/广告），兜底仍由 promo.go 在出口剥尾注。
const freepiUserAgent = "node"

// applyUserAgent 给 freepi 上游请求统一打 CLI 的默认 UA（所有请求都带）。
func applyUserAgent(req *http.Request) {
	req.Header.Set("User-Agent", freepiUserAgent)
}

// clientOS / clientArch 把 Go 运行平台映射成 CLI（Node process.platform /
// arch()）的取值。
func clientOS() string {
	switch runtime.GOOS {
	case "windows":
		return "win32"
	case "darwin":
		return "darwin"
	default:
		return "linux"
	}
}

func clientArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	case "arm64":
		return "arm64"
	default:
		return runtime.GOARCH
	}
}

// clientLocale / clientTimezone 对齐 CLI 的 Intl 解析结果：locale 取 LANG/
// LC_ALL（zh_CN.UTF-8 → zh-CN），时区取 TZ（IANA 名），缺省 en-US / UTC。
func clientLocale() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" {
			continue
		}
		// 先剥编码后缀再判 C/POSIX（I1）：C.UTF-8 是常见容器默认，
		// 旧序会返回字面 "C" 作为 locale，与真实 CLI 不符。
		if i := strings.IndexByte(v, '.'); i >= 0 {
			v = v[:i]
		}
		if v == "" || v == "C" || v == "POSIX" {
			continue
		}
		return strings.ReplaceAll(v, "_", "-")
	}
	return "en-US"
}

func clientTimezone() string {
	if tz := strings.TrimSpace(os.Getenv("TZ")); tz != "" {
		return tz
	}
	return "UTC"
}

// uuid4 铸 RFC 4122 v4 随机 UUID（session/turn 标识，对齐 plugin 的
// crypto.randomUUID）。
func uuid4() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%036x", mathrand.Int63())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// adsNextHeaders /ads/next 的完整头集（2026-12-11 用本机 free-pi-cli 0.6.35
// 对本地 mock 实抓对齐）：authorization + session/turn + client-version +
// os/arch/locale/timezone + x-ad-context: none + x-ad-trigger + x-ad-layout。
// 其余端点不带这些身份头（/me、/client-version 只有 authorization）。
func adsNextHeaders(token, sessionID, turnID string) map[string]string {
	return map[string]string{
		"authorization":     "Bearer " + token,
		"content-type":      "application/json",
		"user-agent":        freepiUserAgent,
		"x-session-id":      sessionID,
		"x-turn-id":         turnID,
		"x-client-version":  Get().EffectiveClientVersion(),
		"x-client-os":       clientOS(),
		"x-client-arch":     clientArch(),
		"x-client-locale":   clientLocale(),
		"x-client-timezone": clientTimezone(),
		"x-ad-context":      "none",
		"x-ad-trigger":      "user_message",
		"x-ad-layout":       "2",
	}
}

// 广告预热节流状态（2026-12-12 自参考插件同批移植）：CLI 的 banner 一分钟
// 一刷、且从不重叠两次曝光对；闸门只需要「这个账号近期打过曝光」，不必每
// 请求阻塞等曝光对（实测阻塞在每次调用前放 0.6-1.5 秒）。
// adsLastAt 按 key 记上次尝试打曝光的时刻（打完即记，失败也消费窗口——
// 防止上游抖动时每个请求都补打），adsInFlight 防同 key 并发重叠。
var (
	adsThrottleMu sync.Mutex
	adsLastAt     = map[string]time.Time{}
	adsInFlight   = map[string]bool{}
)

const adsMinInterval = 60 * time.Second

// maybeWarmAds 非阻塞预热（请求 goroutine 触发）：60 秒内打过则直接返回；
// 正在打时直接返回。打完即记窗口（失败也记，避免上游抖动时每个请求都补打；
// 真正的 403 ads_required 自愈走同步强打，不受本窗口限制）。
// 调用方须自己起 goroutine（本函数内部不阻塞等待曝光对）。
func maybeWarmAds(client *http.Client, token, sessionID, turnID string, headers map[string]string) {
	adsThrottleMu.Lock()
	if adsInFlight[token] {
		adsThrottleMu.Unlock()
		return
	}
	if last, ok := adsLastAt[token]; ok && time.Since(last) < adsMinInterval {
		adsThrottleMu.Unlock()
		return
	}
	adsInFlight[token] = true
	adsThrottleMu.Unlock()
	warmAdsWithHeaders(client, token, sessionID, turnID, headers)
	noteAdsLanded(token) // 同一临界区释放 adsInFlight，防中途 panic 卡死
}

// noteAdsLanded 记一次曝光对的时刻（force 路径与节流路径共用）。调用方须
// 已在临界区外确认 adsInFlight[token]（见 maybeWarmAds）：本函数是一次曝光
// 对的终点，顺手释放 in-flight，不另设 defer。顺带按 adsMinInterval 清掉
// 过期条目（2026-12-12 审计：两张表按 key 只增不删，删 key 后永久驻留）。
func noteAdsLanded(token string) {
	now := time.Now()
	adsThrottleMu.Lock()
	adsLastAt[token] = now
	delete(adsInFlight, token)
	for k, t := range adsLastAt {
		if now.Sub(t) >= adsMinInterval {
			delete(adsLastAt, k)
		}
	}
	adsThrottleMu.Unlock()
}

// warmAds 同步打一次广告曝光对（403 强打与会话闸重试路径用）：头在当前
// 协程现场取——同步路径无跨协程生命周期问题。
func warmAds(client *http.Client, token, sessionID, turnID string) {
	warmAdsWithHeaders(client, token, sessionID, turnID, adsNextHeaders(token, sessionID, turnID))
}

// warmAdsWithHeaders 同 warmAds，但头集由调用方预先快照传入：异步预热路径
// 必须在请求协程里先取好头（EffectiveClientVersion 读全局配置），后台协程
// 只做网络 IO——否则请求返回后调用方（如测试清理）写 cfg 会与协程读 cfg 竞争。
func warmAdsWithHeaders(client *http.Client, token, sessionID, turnID string, headers map[string]string) {
	defer func() { _ = recover() }() // 纯预热：任何异常不影响主请求
	if client == nil {
		client = http.DefaultClient
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, APIOrigin+"/ads/next?slot=banner", nil)
	if err != nil {
		return
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	var ad struct {
		AdID       string `json:"ad_id"`
		ClickToken string `json:"click_token"`
		ImpURL     string `json:"imp_url"`
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&ad)
	resp.Body.Close()
	if err != nil || ad.AdID == "" || ad.ClickToken == "" {
		return
	}
	// CLI 在 POST 前先打 gravity 曝光像素；0.6.19 闸门校验会话确实加载了广告
	if ad.ImpURL != "" && strings.Contains(ad.ImpURL, "trygravity.") {
		preq, perr := http.NewRequestWithContext(ctx, http.MethodGet, ad.ImpURL, nil)
		if perr == nil {
			if pres, perr := client.Do(preq); perr == nil {
				pres.Body.Close()
			}
		}
	}
	body, _ := json.Marshal(map[string]any{
		"ad_id": ad.AdID, "click_token": ad.ClickToken, "imp_fired": true,
	})
	ireq, err := http.NewRequestWithContext(ctx, http.MethodPost, APIOrigin+"/ads/impression", bytes.NewReader(body))
	if err != nil {
		return
	}
	ireq.Header.Set("Authorization", "Bearer "+token)
	ireq.Header.Set("Content-Type", "application/json")
	ireq.Header.Set("x-session-id", sessionID)
	applyUserAgent(ireq)
	if iresp, err := client.Do(ireq); err == nil {
		iresp.Body.Close()
	}
}

// resetSessions 重置账号的会话槽（concurrent_session 闸门的解法；槽 30 分钟
// 也会自动释放）。best-effort。
func resetSessions(client *http.Client, token string) {
	defer func() { _ = recover() }()
	if client == nil {
		client = http.DefaultClient
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, APIOrigin+"/session/reset", nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
	applyUserAgent(req)
	if resp, err := client.Do(req); err == nil {
		resp.Body.Close()
	}
}

// MeInfo /me 的余额视图（GET {APIOrigin}/me，免费，不打对话额度）。
type MeInfo struct {
	Handle    string
	Remaining int64
	Allowance int64
	RefillAt  string
	// Lane 上游 lane（standard / slow 等），排查用。
	Lane string
	// Slow 上游降级惩罚（slow_tier）：非 nil = 当前处于惩罚期。
	Slow *SlowTier
}

// Me 查询账号信息与今日 credits（Test 验证与刷新额度共用）。token 无效时
// 返回类型化 HTTPError（401）。
func Me(ctx context.Context, client *http.Client, token string) (*MeInfo, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, APIOrigin+"/me", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	applyUserAgent(req)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode != http.StatusOK {
		return nil, &HTTPError{Status: resp.StatusCode, Body: truncate(string(body), 300)}
	}
	return decodeMe(body)
}

// decodeMe 解析 /me 响应体（拆出来便于白盒测试 slow_tier 解析）。
func decodeMe(body []byte) (*MeInfo, error) {
	var payload struct {
		Handle                string `json:"handle"`
		RemainingCreditsToday int64  `json:"remaining_credits_today"`
		AllowanceCredits      int64  `json:"allowance_credits"`
		RefillAt              string `json:"refill_at"`
		Lane                  string `json:"lane"`
		Notice                string `json:"notice"`
		// slow_tier 只在降级惩罚期出现（2026-12-09 生产实测：until 截止 +
		// line 说明，notice 为同文副本）。
		SlowTier *struct {
			Until string `json:"until"`
			Line  string `json:"line"`
		} `json:"slow_tier"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("freepi /me decode: %w", err)
	}
	info := &MeInfo{
		Handle:    payload.Handle,
		Remaining: payload.RemainingCreditsToday,
		Allowance: payload.AllowanceCredits,
		RefillAt:  payload.RefillAt,
		Lane:      payload.Lane,
	}
	if payload.SlowTier != nil {
		notice := payload.SlowTier.Line
		if notice == "" {
			notice = payload.Notice
		}
		info.Slow = &SlowTier{Until: payload.SlowTier.Until, Notice: notice}
	}
	return info, nil
}

// resetWaits 会话闸重试间隔（对齐 plugin RESET_WAITS，总预算约 9s；超出
// 后闸门错误按原样交回外层冷却换 key）。
var resetWaits = []time.Duration{
	250 * time.Millisecond,
	600 * time.Millisecond,
	1200 * time.Millisecond,
	2400 * time.Millisecond,
}

// gateCooldown 闸门重试穷尽后的 key 冷却：会话槽 30 分钟自动释放、ads 窗口
// "停一会儿"即自愈——10 分钟冷却足以等到自愈窗口，不长冷却误伤可用凭据。
const gateCooldown = 10 * time.Minute

// isSessionGate 判定拒绝是否为四会话槽闸（409/429 + concurrent_session；
// 不带 session 的 concurrent 是真排队，reset 无用）。
func isSessionGate(status int, text string) bool {
	if status != http.StatusConflict && status != http.StatusTooManyRequests {
		return false
	}
	return strings.Contains(text, "concurrent_session")
}

// chatAttempt sendChat 的结果包：200 时 resp 非 nil（body 未读，监控由
// attemptWithGates 挂）；非 200 时 status/body/retryIn 携带裁决材料。
type chatAttempt struct {
	resp    *http.Response
	status  int
	body    []byte
	retryIn time.Duration
	err     error
}

// sendChat 发一次 chat 请求（闸门自愈的最小单元）。请求头对齐 free-pi CLI：
// Bearer / x-session-id / x-client-version / x-turn-id（曝光对与 chat 共享
// 同一组 id——闸门按 turn id 对账）。
func sendChat(ctx context.Context, client *http.Client, endpoint string, bodyJSON []byte, key, sessionID, turnID string, stream bool) chatAttempt {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyJSON))
	if err != nil {
		return chatAttempt{err: fmt.Errorf("create request: %w", err)}
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-session-id", sessionID)
	applyUserAgent(req)
	req.Header.Set("x-client-version", Get().EffectiveClientVersion())
	// caller 看起来像广告面时 relay 会给正文append推广尾注（2026-12-23 插件
	// b2c0d169：withHeaders 四个请求点全打 x-ad-context:none，即 CLI
	// AD_CONTEXT_OPT_OUT 本值）。本仓是同一收口 sendChat，首发与三道闸门重试
	// 全走这里，一处即全覆盖；下游出口 promo.go 剥离留作兜底（采样注入概率性，
	// 只靠头降概率不根治，见 promo.go 头注）。
	req.Header.Set("x-ad-context", "none")
	req.Header.Set("x-turn-id", turnID)
	// 流式响应头看门狗（2026-12-24，同 other）：FREEPI_HEADER_TIMEOUT 可调/关。
	stopWatch := func() bool { return false }
	if stream {
		var wctx context.Context
		wctx, stopWatch = kit.HeaderWatchdog(ctx, kit.HeaderTimeoutEnv("FREEPI_HEADER_TIMEOUT", 20*time.Second))
		req = req.WithContext(wctx)
	}
	resp, err := client.Do(req)
	if stopWatch() && err != nil {
		return chatAttempt{err: fmt.Errorf("response header watchdog fired (exit unresponsive): %w", err)}
	}
	if err != nil {
		return chatAttempt{err: err}
	}
	if resp.StatusCode == http.StatusOK {
		return chatAttempt{resp: resp}
	}
	body := readBody(resp)
	resp.Body.Close()
	return chatAttempt{status: resp.StatusCode, body: body, retryIn: parseRetryAfter(resp.Header.Get("Retry-After"))}
}

// attemptWithGates 单次 key 内的闸门感知尝试链：铸 session/turn → 曝光对 →
// 发请求 → 按闸门自愈（ads_required 重打曝光重试一次；concurrent_session
// reset 后按退避链重试，每轮新 session/turn + 新曝光对）。返回 200 响应
// （body 已挂流中空闲监控，attemptCancel 所有权随 body 转移给调用方，
// Close 即取消）或错误：网络/取消原样上抛，闸门穷尽后返回携带状态码与
// 体片段的 *HTTPError（外层据此冷却换 key）。
// heldBody 响应头到达后的持有转移包装（2026-12-13 B5）：Chat 成功返回时
// defer 立即 ReleaseKey/releaseSem 会让流式 body 传输期间该 key 提前变空闲，
// 第二请求同选之撞上游 concurrent 429。成功腿把释放所有权移交本包装——
// body 读尽（EOF）或 Close 时经 sync.Once 触发一次释放；调用方均 defer
// resp.Body.Close()，Close 钩子可达。失败/重试腿不经此包装，走原 defer。
type heldBody struct {
	body    io.ReadCloser
	release func()
	once    sync.Once
}

func (h *heldBody) Read(p []byte) (int, error) {
	n, err := h.body.Read(p)
	if err == io.EOF {
		h.once.Do(h.release)
	}
	return n, err
}

func (h *heldBody) Close() error {
	err := h.body.Close()
	h.once.Do(h.release)
	return err
}

func attemptWithGates(ctx context.Context, endpoint string, bodyJSON []byte, key, proxyURL string, stream bool) (*http.Response, error) {
	client := httpClientFor(proxyURL)
	attemptCtx, attemptCancel := context.WithCancel(ctx)
	sessionID, turnID := uuid4(), uuid4()
	// 预热非阻塞节流：同 key 60 秒内只打一次曝光对（CLI banner 一分钟一刷），
	// 失败不消费窗口（下次请求仍可补打）；403 ads_required 同步强打一次。
	// 头快照必须在请求协程里、起后台协程之前取（读全局配置的
	// Get().EffectiveClientVersion）：后台协程只做网络 IO，不再碰 cfg——
	// 协程存活可横跨请求返回，与调用方后续写 cfg（-race 实测）无竞争面。
	go maybeWarmAds(client, key, sessionID, turnID, adsNextHeaders(key, sessionID, turnID))
	adsLeft := 1
	sessTry := 0
	upgraded := false // 426 只校准重试一次，防死循环
	for {
		at := sendChat(attemptCtx, client, endpoint, bodyJSON, key, sessionID, turnID, stream)
		if at.err != nil {
			attemptCancel()
			return nil, at.err
		}
		if at.resp != nil {
			at.resp.Body = kit.MonitorBody(at.resp.Body, streamIdleTimeout, attemptCancel)
			return at.resp, nil
		}
		text := string(at.body)
		// 426 双因同码（插件 af903eef，2026-12-23 实测）：① pin 版本落后于服务端
		// min；② x-session-id 被 relay 整段拉黑——曾回 426 后，该 id 对所有模型
		// 恒拒，新 uuid 同 body 恒 200。本仓每 key 尝试本就铸新 session/turn
		// （attemptWithGates 入口），故「session 黑名单」在本仓的等价恢复是：
		// 校准版本后铸新 session+turn、用新曝光对重试一次（warmAds 同步强打）。
		// upgraded 一次性闩防死循环不变；旧口径「校准没抬版本就不重试」会把
		// session 拉黑形态直接漏成死 key，故弃。
		if at.status == http.StatusUpgradeRequired && !upgraded {
			upgraded = true
			_, _ = TrySync()
			sessionID, turnID = uuid4(), uuid4()
			warmAds(client, key, sessionID, turnID)
			noteAdsLanded(key)
			continue
		}
		if at.status == http.StatusForbidden && strings.Contains(text, "ads_required") && adsLeft > 0 {
			adsLeft--
			// 曝光对与 chat 共享 session/turn：同 id 同步强打一次再试
			warmAds(client, key, sessionID, turnID)
			noteAdsLanded(key)
			continue
		}
		if isSessionGate(at.status, text) && sessTry < len(resetWaits) {
			resetSessions(client, key)
			if !sleepCtx(attemptCtx, jitter(resetWaits[sessTry])) {
				attemptCancel()
				return nil, fmt.Errorf("client aborted during gate retry wait")
			}
			sessTry++
			sessionID, turnID = uuid4(), uuid4()
			warmAds(client, key, sessionID, turnID)
			continue
		}
		attemptCancel()
		return nil, &HTTPError{Status: at.status, Body: truncate(text, 500), RetryAfter: at.retryIn}
	}
}

// Chat 发一次 chat/completions 请求（内部按配置重试：限流换 key、网络错误
// 退避、闸门自愈在 attemptWithGates 内）。exitFn 给定 key 返回该次尝试的
// 出口 URL 与是否继续（隔离模式下绑定双不可用时 ok=false）。boundRoutable
// 同 key 池平台语义。请求结束后 key 的在途标记经 defer 释放（concurrent
// 闸门对策，pool.go）。
func Chat(ctx context.Context, params map[string]any, modelID string, stream bool, strategy string, boundRoutable func(string) bool, exitFn func(string) (string, bool)) (*http.Response, int, error) {
	// 会话身份与出站任务扰动（2026-12-02 R2-C）：freepi 对共享脚手架前缀
	// 仍按同一会话执法，仅任务级 afree 键分到不同 key 会被判账号共享。sticky
	// 开启时在 system 前缀注入由会话键派生的稳定短标记，让上游看到不同会话。
	// pin（面板 Test 固定 key）不注入，保持测试请求原样。
	var pin string
	if v, ok := ctx.Value(pinKeyCtx{}).(string); ok {
		pin = v
	}
	cfg := Get()
	stickyOn := cfg.StickyEnabled() && pin == ""
	rotateOnCompact := stickyOn && cfg.RotateOnCompactEnabled()
	convKey := ""
	if stickyOn {
		convKey = ConversationKey(ctx, params, "")
	}
	endpoint := APIBase + "/chat/completions"
	// 并发上限：拿到槽位才进入重试循环（槽位持有到本次调用返回，other 同口径）
	sem, ok := acquireSem(ctx, Get().MaxConcurrency)
	if !ok {
		return nil, 0, fmt.Errorf("client aborted: %w", ctx.Err())
	}
	transferred := false // 成功腿已把释放所有权移交 resp.Body（B5）
	defer func() {
		if !transferred {
			releaseSem(sem)
		}
	}()
	// 0 是合法显式值（面板写 0 = 不重试）；负数防御归 3（2026-12-12）。
	retries := Get().Retries
	if retries < 0 {
		retries = 3
	}
	delay := time.Second
	rateLimited := 0
	held := ""
	// S2 兜底状态须在 defer 之前声明（闭包捕获同一变量）。
	var rotateFrom string
	var rotateOld StickyEntry
	rotating := false
	rotateCommitted := false
	thread := ""
	defer func() {
		if held != "" && !transferred {
			ReleaseKey(held)
		}
	}()
	// S2 换号失败兜底：beginMigration 已解绑旧绑定；若本次 Chat 未成功
	// 换号（上游失败/取消/无号），defer 恢复旧绑定并清链，消除 30 分钟
	// 孤儿链与 epoch 跳变。成功时 stickyPut 后置 rotateCommitted=true，
	// 此兜底不再动作。
	defer func() {
		if rotating && !rotateCommitted {
			stickyPut(thread, rotateOld)
			clearMigration(thread)
			log.Printf("  freepi compact rotate rolled back: thread=%q restored key#%d (upstream failed)", thread, KeyIndex(rotateFrom))
		}
	}()

	// 会话粘性（2026-11-25，线程粒度 2026-12-02）：同一线程（会话+模型）
	// 多轮锁定同一把 key。pin（面板 Test 固定 key）不走粘性。
	// 压缩后换 key（2026-12-10，默认关）：检测到客户端压缩/重写上下文时，
	// 把线程迁到另一把 key 并递增任务标记代次；普通续轮仍绝不换 key。
	if stickyOn {
		thread = threadKey(convKey, modelID)
	}
	epoch := 0
	stuckKey := ""
	rotateBlocked := false
	var prevEnt StickyEntry
	var hasPrev bool
	var anchorIn string
	var msgCount int
	if thread != "" {
		valid := map[string]bool{}
		for _, k := range cfg.Keys {
			if cfg.RoutingEnabled(k) {
				valid[k] = true
			}
		}
		anchorIn, msgCount = sessionProgress(params)
		if e, ok := stickyEntry(thread, valid); ok {
			prevEnt, hasPrev = e, true
			epoch = e.Epoch
			stuckKey = e.Key
			// 同锚同条数被拒过就不再换（S4 复合键，条数再降可重试）。
			if rotateOnCompact && !rotateRefusedMatches(e.RotateRefused, anchorIn, msgCount) && compactedSince(e, anchorIn, msgCount) {
				if next := PickKeyExcluding(strategy, boundRoutable, e.Key); next != "" {
					rotateOld = e
					// beginMigration 同临界区记链+解绑（FP-1）：调用方不再单独解绑。
					beginMigration(thread, e, anchorIn, msgCount)
					rotating = true
					rotateFrom = e.Key
					stuckKey = ""
					epoch = e.Epoch + 1
					log.Printf("  freepi compact rotate: thread=%q key#%d -> epoch %d (msgs %d->%d)",
						thread, KeyIndex(e.Key), epoch, e.MsgCount, msgCount)
				} else {
					// 没有第二把可用 key：保留旧绑定，基线不更新，下轮再试。
					rotateBlocked = true
				}
			}
		}
		if !rotating {
			// 锁优先：迁移被迟到拒绝后回滚上锁，owner 冷却期间快速失败；owner
			// 解冻后锁自动释放（Uncool 清理，此处再兜一次惰性清理）。
			if owner, locked := stickyLockOwner(thread); locked {
				if until, cooling := CooldownUntil(owner); cooling && time.Now().Before(until) {
					return nil, rateLimited, fmt.Errorf("freepi sticky thread locked to key#%d cooling until %s; fail fast without switching key", KeyIndex(owner), until.Format(time.RFC3339))
				}
				stickyClearLock(thread)
			}
			if stuckKey != "" {
				if until, cooling := CooldownUntil(stuckKey); cooling && time.Now().Before(until) {
					// 已绑定的线程绝不换 key（2026-12-09 用户定，根因修复）：
					// 上游按「同一会话换 Bearer」判账号共享，换 key 后即使迁移成功，
					// 返回的也是 HTTP 200 + 拒绝正文——客户端把它当正常回答，会话
					// 中途断掉。这里 fail-fast 成可重试 429（绑定保持，key 解冻后
					// 同线程自动续上），宁可让客户端稍后重试，也不让轮换触发拒绝。
					// 首轮（尚无 assistant 轮）没有可迁移的会话历史，仍允许解绑重抽。
					if !hasAssistantTurn(params) {
						stickyUnbind(thread)
						stuckKey = ""
					} else {
						remaining := time.Until(until)
						log.Printf("  freepi sticky pinned: thread=%q key#%d cooling until %s (retryable 429, no key switch)",
							thread, KeyIndex(stuckKey), until.Format(time.RFC3339))
						return nil, rateLimited, &HTTPError{
							Status:      429,
							RateLimited: true,
							RetryAfter:  remaining,
							Body: fmt.Sprintf("freepi session is pinned to key#%d which is cooling until %s; retry after %s (switching keys would be rejected by upstream as account sharing)",
								KeyIndex(stuckKey), until.Format(time.RFC3339), remaining.Round(time.Second)),
						}
					}
				}
			}
		}
	}
	stickyLocked := stuckKey != ""
	body := BuildBody(params, modelID, stream)
	if stickyOn && convKey != "" {
		injectTaskMarker(body, convKey, epoch)
	}
	bodyJSON, err := json.Marshal(body)
	if err != nil {
		return nil, 0, fmt.Errorf("marshal body: %w", err)
	}

	pick := func() string {
		if rotating {
			return PickKeyExcluding(strategy, boundRoutable, rotateFrom)
		}
		return PickKey(strategy, boundRoutable)
	}

	// 换 key 重试的捷径（next != key 即 continue）同样受 retries 预算与 ctx 约束：
	// UNABLE_FORCE 下全池冷却时 pick 的兜底恒返回另一把冷却 key，无预算的
	// continue 是不看 ctx 的忙循环——每轮一次真实上游请求加一次冷却写盘
	// （2026-12-13 审计）。预算耗尽后自然落到各分支原有的「重试耗尽」返回。
	for attempt := 0; ; attempt++ {
		if !kit.ConsumeAttempt(ctx) {
			return nil, rateLimited, kit.ErrAttemptBudgetExhausted
		}
		var key string
		switch {
		case stickyLocked:
			key = stuckKey
		case pin != "":
			key = pin
		default:
			key = pick()
		}
		if key == "" {
			if rotating {
				// 换号中无号可抽：恢复旧绑定（基线一并回退），下轮再试。
				// 置已恢复标志，defer 兜底不再重复写一遍（FP-2 双重恢复）。
				stickyPut(thread, rotateOld)
				clearMigration(thread)
				rotateCommitted = true
				log.Printf("  freepi compact rotate aborted: thread=%q restored key#%d (no alternative routable)",
					thread, KeyIndex(rotateFrom))
			}
			return nil, rateLimited, fmt.Errorf("no freepi key routable: all configured keys are cooling, routing-disabled or bound-exit-blocked")
		}
		if key != held {
			if held != "" {
				ReleaseKey(held)
			}
			AcquireKey(key)
			held = key
		}
		proxyURL := ""
		if exitFn != nil {
			url, ok := exitFn(key)
			if !ok {
				// sticky 与 pin 同语义：不换 key、立即失败。
				if pin != "" || stickyLocked {
					return nil, rateLimited, fmt.Errorf("%s", kit.BoundProbeBlockedMsg(ModelPrefix, key,
						fmt.Sprintf("key#%d bound proxies unavailable (cooling or removed); probe aborted by proxy isolation", KeyIndex(key))))
				}
				// 出口全不可用时计入 retries 预算（FP-3）：未绑定 key 的
				// boundRoutable 恒 true，选号会反复递回同一批 key；无预算
				// 的 continue 在 UNABLE_FORCE 下忙循环且不看 ctx。
				Cooldown(key, 2*time.Minute)
				if attempt >= retries {
					return nil, rateLimited, fmt.Errorf("no usable egress for freepi key#%d (bound exits down or pool exits all cooling)", KeyIndex(key))
				}
				if ctx.Err() != nil {
					return nil, rateLimited, fmt.Errorf("client aborted: %w", ctx.Err())
				}
				continue
			}
			proxyURL = url
		}
		observeAttempt(ctx, key, proxyURL)
		resp, gerr := attemptWithGates(ctx, endpoint, bodyJSON, key, proxyURL, stream)
		if gerr == nil {
			resp.Header.Set("X-Afree-Used-Key", key)
			if stickyOn && thread != "" {
				if rotating {
					// 换号成功：绑定新 key + 本次压缩基线（峰值重置）；
					// 标记已按新 epoch 发出。换代链保留给网关出口守卫：
					// 首个 200 若其实是拒绝正文，守卫回滚并记 refused；
					// 守卫确认正常时再清（ClearRotationMark）。
					ent := StickyEntry{Key: key, Anchor: anchorIn, MsgCount: msgCount, Epoch: epoch}
					stickyPut(thread, ent)
					rotateCommitted = true
				} else if rotateBlocked {
					stickyBind(thread, key) // 无替代 key：保留旧基线，下轮继续尝试换号
				} else {
					ent := StickyEntry{Key: key, Anchor: anchorIn, MsgCount: msgCount, Epoch: epoch}
					if hasPrev {
						ent.RotateRefused = prevEnt.RotateRefused
						// S5 峰值只增不减：渐进裁剪相对峰值累计检出。
						ent.PeakMsgCount = compactionBaseline(prevEnt)
						if msgCount > ent.PeakMsgCount {
							ent.PeakMsgCount = msgCount
						}
					} else {
						ent.PeakMsgCount = msgCount
					}
					stickyPut(thread, ent)
					clearMigration(thread) // 普通续轮：陈旧链不跨成功请求生效
				}
			}
			// 成功腿移交持有（B5）：响应头已到但 body 流式传输才开始——把
			// ReleaseKey/releaseSem 的所有权交给 resp.Body（读尽/Close 触发），
			// 此后 defer 不再释放（held 已置空标记 transferred）。
			{
				k := held
				semCh := sem
				release := func() {
					ReleaseKey(k)
					releaseSem(semCh)
				}
				hb := &heldBody{body: resp.Body, release: release}
				resp.Body = hb
				transferred = true
			}
			return resp, rateLimited, nil
		}
		apiErr, isAPI := gerr.(*HTTPError)
		if !isAPI {
			// 网络错误/取消：sticky 会话快速失败，不等待、不换 key。
			if ctx.Err() != nil {
				return nil, rateLimited, fmt.Errorf("client aborted: %w", gerr)
			}
			if stickyLocked {
				return nil, rateLimited, gerr
			}
			// 非 sticky：交回外层退避矩阵（other 同款）
			if attempt < retries {
				if !sleepCtx(ctx, jitter(delay)) {
					return nil, rateLimited, fmt.Errorf("client aborted during retry wait")
				}
				delay = nextDelay(delay)
				continue
			}
			return nil, rateLimited, gerr
		}
		text := apiErr.Body
		switch {
		// ads_required / concurrent_session：闸门预算在 attemptWithGates 内已
		// 穷尽——短冷却（自愈窗口内）后换 key，不长冷却误伤可用凭据。
		case (apiErr.Status == http.StatusForbidden && strings.Contains(text, "ads_required")) ||
			// concurrent_session 限定 409/429（2026-12-06 审计 S20，与
			// isSessionGate 同口径）——5xx 形态带同文案不应进闸冷却，走普通
			// 限流退避；上游当前实测只发 409/429。
			((apiErr.Status == http.StatusConflict || apiErr.Status == http.StatusTooManyRequests) &&
				strings.Contains(text, "concurrent_session")):
			if pin != "" {
				return nil, rateLimited, apiErr
			}
			Cooldown(key, gateCooldown)
			if stickyLocked {
				return nil, rateLimited, apiErr // 冷却让其他会话避开，本会话不换 key
			}
			if next := pick(); attempt < retries && ctx.Err() == nil && next != "" && next != key {
				continue
			}
			if attempt < retries {
				if !sleepCtx(ctx, jitter(delay)) {
					return nil, rateLimited, fmt.Errorf("client aborted during retry wait")
				}
				delay = nextDelay(delay)
				continue
			}
			return nil, rateLimited, apiErr
		}
		// 限流（含 concurrent 排队与 5xx 限流形态）：短冷却换 key 立即重试
		if isRateLimited(apiErr.Status, text) {
			rateLimited++
			apiErr.RateLimited = true
			d := apiErr.RetryAfter
			if d <= 0 {
				d = time.Minute
			}
			_ = Cooldown(key, d)
			if pin != "" || stickyLocked {
				return nil, rateLimited, apiErr
			}
			// 换一个未冷却的 key 立即重试（不睡眠）
			if next := pick(); attempt < retries && ctx.Err() == nil && next != "" && next != key {
				continue
			}
			if attempt < retries {
				wait := d
				if wait > 30*time.Second {
					wait = 30 * time.Second
				}
				if !sleepCtx(ctx, jitter(wait)) {
					return nil, rateLimited, fmt.Errorf("client aborted during retry wait")
				}
				delay = nextDelay(delay)
				continue
			}
			return nil, rateLimited, apiErr
		}
		// 401/403（非 ads 形态）：key 失效/已轮换，冷却该 key 后换 key 重试
		if apiErr.Status == http.StatusUnauthorized || apiErr.Status == http.StatusForbidden {
			if pin != "" {
				return nil, rateLimited, apiErr
			}
			Cooldown(key, time.Hour)
			if stickyLocked {
				return nil, rateLimited, apiErr
			}
			if next := pick(); attempt < retries && ctx.Err() == nil && next != "" && next != key {
				continue
			}
			return nil, rateLimited, apiErr
		}
		return nil, rateLimited, apiErr
	}
}

// isRateLimited 限流判定（other 同款：429/503 直接成立；502 按关键词）。
func isRateLimited(status int, body string) bool {
	if status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable {
		return true
	}
	if status == http.StatusBadGateway {
		low := strings.ToLower(body)
		for _, kw := range []string{"rate limit", "too many", "overloaded", "busy", "limit reached"} {
			if strings.Contains(low, kw) {
				return true
			}
		}
	}
	return false
}

func parseRetryAfter(header string) time.Duration {
	v := strings.TrimSpace(header)
	if v == "" {
		return time.Minute
	}
	var secs int64
	if _, err := fmt.Sscanf(v, "%d", &secs); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return time.Minute
}

func readBody(resp *http.Response) []byte {
	if resp == nil || resp.Body == nil {
		return nil
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	return b
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// jitter 0~25% 抖动，避免并发请求同时重试。
func jitter(d time.Duration) time.Duration {
	if d <= 0 {
		return d
	}
	return d + time.Duration(float64(d)*mathrand.Float64()*0.25)
}

func nextDelay(d time.Duration) time.Duration {
	if d >= 8*time.Second {
		return 8 * time.Second
	}
	return d * 2
}
