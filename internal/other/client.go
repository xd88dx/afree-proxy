package other

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/kit"
)

// ============ 上游调用 ============
//
// 与 internal/tokenharbor 同构：请求体白名单透传，key 选择在平台池内轮转，出口
// （直连/代理池/绑定主备）由主包每次调用通过 exitFn 注入（闭包捕获平台，
// 避免多平台下 key 不唯一带来的全局解析歧义）。上游限流语义：
// 429（Retry-After）/ 401（key 失效或已轮换）。

// HTTPError 类型化上游错误（携带状态码与响应体片段）。
type HTTPError struct {
	Status      int
	Body        string
	RateLimited bool
}

func (e *HTTPError) Error() string { return fmt.Sprintf("other api %d: %s", e.Status, e.Body) }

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

// BuildBody 构造 chat/completions 请求体：白名单字段透传 + model/messages/
// max_tokens，model 改写为目标模型 ID。reasoning_effort 映射为上游
// reasoning 字段（与 key 池平台同口径）。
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
	if eff, ok := params["reasoning_effort"].(string); ok && eff != "" {
		body["reasoning"] = map[string]any{"effort": eff}
	} else if eff, ok := params["reasoningEffort"].(string); ok && eff != "" {
		body["reasoning"] = map[string]any{"effort": eff}
	}
	return body
}

// clientProvider 按代理 URL 取 HTTP client 的工厂（由主包注入，复用主包的
// proxyClientFor 缓存，含代理冷却/健康统计钩子）。走本包统一 RWMutex
// 快照模式（2026-12-12 审计 FP-4 同类收口）。
var (
	clientProviderMu sync.RWMutex
	clientProvider   func(proxyURL string) *http.Client
)

// attemptObserver 请求日志观测钩子（主包注入）：仅观测，不参与路由。
var (
	attemptObserverMu sync.RWMutex
	attemptObserver   func(ctx context.Context, scope, key, proxyURL string)
)

// proxyObserver 出口成败观测钩子（afree 本地扩展，主包注入）：把代理出口的
// 成败与握手耗时回传给网关的代理健康统计（在线率 / 平均握手延迟）。
// 仅观测，不参与路由。re-vendor 同步上游代码时如被冲掉，需重新加回。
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
// Chat 每次选定 key 并解析出出口后回调一次（scope = 子平台 slug），供网关
// 填请求日志的「账号/Key」「代理」两列。key 为明文，由注入方自行转序号与
// 查绑定。仅观测，不参与任何路由决策。
func SetAttemptObserver(f func(ctx context.Context, scope, key, proxyURL string)) {
	attemptObserverMu.Lock()
	attemptObserver = f
	attemptObserverMu.Unlock()
}

// observeAttempt 回报一次 key 命中（无钩子时零成本跳过）。
func observeAttempt(ctx context.Context, p *Platform, key, proxyURL string) {
	attemptObserverMu.RLock()
	obs := attemptObserver
	attemptObserverMu.RUnlock()
	if obs != nil {
		obs(ctx, p.Slug, key, proxyURL)
	}
}

// SetProxyObserver 注入出口成败观测钩子（afree 本地扩展，主包装配期调用）。
// Chat 每次真实 Do 之后回调一次（成败都回调）；proxyURL 为空表示直连出口，
// 由实现方自行忽略。hsMs = TCP+TLS+CONNECT 握手耗时（毫秒）。
func SetProxyObserver(f func(proxyURL string, ok bool, err error, hsMs int64)) {
	proxyObserverMu.Lock()
	proxyObserver = f
	proxyObserverMu.Unlock()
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

// streamIdleTimeout 上游响应体流中空闲上限（kit.MonitorBody，默认 300s 同
// workbuddy 缺省；响应头阶段由 proxyClientFor ResponseHeaderTimeout 管，两者
// 不重叠）。测试直接改此变量缩短阈值。与 internal/tokenharbor/client.go 同构。
var streamIdleTimeout = 300 * time.Second

// Chat 发一次 chat/completions 请求（内部按配置重试：限流换 key、网络错误
// 退避）。exitFn 给定 key 返回该次尝试的出口 URL 与是否继续（隔离模式下
// 绑定双不可用时 ok=false）；nil = 直连。boundRoutable 同 key 池平台语义。
func Chat(ctx context.Context, p *Platform, params map[string]any, modelID string, stream bool, strategy string, boundRoutable func(string) bool, exitFn func(string) (string, bool)) (*http.Response, int, error) {
	bodyJSON, err := json.Marshal(BuildBody(params, modelID, stream))
	if err != nil {
		return nil, 0, fmt.Errorf("marshal body: %w", err)
	}
	endpoint := p.BaseURL + "/chat/completions"
	// 并发上限：拿到槽位才进入重试循环（槽位持有到本次调用返回，与 tokenharbor 同口径）
	sem, ok := acquireSem(ctx, p.Slug, p.MaxConcurrency)
	if !ok {
		return nil, 0, fmt.Errorf("client aborted: %w", ctx.Err())
	}
	defer releaseSem(sem)
	// 0 是合法显式值（面板写 0 = 不重试）；负数防御归 3（2026-12-12）。
	retries := p.Retries
	if retries < 0 {
		retries = 3
	}
	delay := time.Second
	rateLimited := 0
	var pin string
	if v, ok := ctx.Value(pinKeyCtx{}).(string); ok {
		pin = v
	}
	// 出口不可用与换 key 重试的捷径都计入 retries 预算并看 ctx（freepi FP-3
	// 同源）：无预算的 continue 在 UNABLE_FORCE 下是不看 ctx 的忙循环，每轮一次
	// 真实上游请求加一次冷却写盘（2026-12-13 审计）。
	for attempt := 0; ; attempt++ {
		if !kit.ConsumeAttempt(ctx) {
			return nil, rateLimited, kit.ErrAttemptBudgetExhausted
		}
		var key string
		if pin != "" {
			key = pin
		} else {
			key = PickKey(p, strategy, boundRoutable)
		}
		if key == "" {
			return nil, rateLimited, fmt.Errorf("no %s key routable: all configured keys are cooling, routing-disabled or bound-exit-blocked", p.Slug)
		}
		proxyURL := ""
		if exitFn != nil {
			url, ok := exitFn(key)
			if !ok {
				if pin != "" {
					return nil, rateLimited, fmt.Errorf("%s", kit.BoundProbeBlockedMsg(p.Slug, key,
						fmt.Sprintf("key#%d bound proxies unavailable (cooling or removed); probe aborted by proxy isolation", KeyIndex(p, key))))
				}
				Cooldown(p, key, 2*time.Minute)
				if attempt >= retries {
					return nil, rateLimited, fmt.Errorf("no usable egress for %s key#%d (bound exits down or pool exits all cooling)", p.Slug, KeyIndex(p, key))
				}
				if ctx.Err() != nil {
					return nil, rateLimited, fmt.Errorf("client aborted: %w", ctx.Err())
				}
				continue
			}
			proxyURL = url
		}
		observeAttempt(ctx, p, key, proxyURL)
		// attemptCtx 子上下文仅圈住本次上游调用：body 空闲监控触发 cancel 时只
		// 打断上游读，客户端 r.Context() 原样存活——网关缓冲聚合器据此归因
		// upstream_break 并换号重试（与 internal/tokenharbor/client.go 同构）。
		attemptCtx, attemptCancel := context.WithCancel(ctx)
		req, err := http.NewRequestWithContext(attemptCtx, http.MethodPost, endpoint, bytes.NewReader(bodyJSON))
		if err != nil {
			attemptCancel()
			return nil, rateLimited, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		// hsStart 拨号前打点（与 cline/zen/workbuddy 同口径）：Do 返回即隧道
		// 建立（首字节未回），差值=TCP+TLS+CONNECT 握手耗时。此前本平台没有
		// 出口观测钩子，代理健康面板的在线率与握手延迟永远无样本。
		hsStart := time.Now()
		// 流式响应头看门狗（2026-12-24）：黑洞出口 20s 内转网络错误进换 key 链，
		// 不等 transport 5 分钟兜底。OTHER_HEADER_TIMEOUT 可调/关。
		doReq := req
		stopWatch := func() bool { return false }
		if stream {
			var wctx context.Context
			wctx, stopWatch = kit.HeaderWatchdog(attemptCtx, kit.HeaderTimeoutEnv("OTHER_HEADER_TIMEOUT", 20*time.Second))
			doReq = req.WithContext(wctx)
		}
		resp, err := httpClientFor(proxyURL).Do(doReq)
		if stopWatch() && err != nil {
			err = fmt.Errorf("response header watchdog fired (exit unresponsive): %w", err)
		}
		observeProxy(proxyURL, err == nil, err, time.Since(hsStart).Milliseconds())
		if err != nil {
			attemptCancel()
			if ctx.Err() != nil {
				return nil, rateLimited, fmt.Errorf("client aborted: %w", err)
			}
			if attempt < retries {
				if !sleepCtx(ctx, jitter(delay)) {
					return nil, rateLimited, fmt.Errorf("client aborted during retry wait")
				}
				delay = nextDelay(delay)
				continue
			}
			return nil, rateLimited, fmt.Errorf("other request: %w", err)
		}
		// 200 与非 200 都包流中空闲监控（kit.MonitorBody，口径 300s 同 tokenharbor）：
		// 上游发完头后 body 永久停滞时打断阻塞读。200 返回后 attemptCancel
		// 的所有权随 body 转移给调用方（Close 即取消）。
		resp.Body = kit.MonitorBody(resp.Body, streamIdleTimeout, attemptCancel)
		if resp.StatusCode == http.StatusOK {
			resp.Header.Set("X-Afree-Used-Key", key)
			return resp, rateLimited, nil
		}
		bodyBytes := readBody(resp)
		resp.Body.Close()
		apiErr := &HTTPError{Status: resp.StatusCode, Body: truncate(string(bodyBytes), 500)}
		if isRateLimited(resp.StatusCode, string(bodyBytes)) {
			rateLimited++
			apiErr.RateLimited = true
			raw := resp.Header.Get("Retry-After")
			_ = Cooldown(p, key, parseRetryAfter(raw))
			if pin != "" {
				return nil, rateLimited, apiErr
			}
			// 换一个未冷却的 key 立即重试（不睡眠）
			if next := PickKey(p, strategy, boundRoutable); attempt < retries && ctx.Err() == nil && next != "" && next != key {
				continue
			}
			if attempt < retries {
				wait := delay
				if ra := parseRetryAfter(raw); ra > wait {
					wait = ra
				}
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
		// 401/403：key 失效/已轮换，冷却该 key 后换 key 重试
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			if pin != "" {
				return nil, rateLimited, apiErr
			}
			Cooldown(p, key, time.Hour)
			if next := PickKey(p, strategy, boundRoutable); attempt < retries && ctx.Err() == nil && next != "" && next != key {
				continue
			}
			return nil, rateLimited, apiErr
		}
		return nil, rateLimited, apiErr
	}
}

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
	return d + time.Duration(float64(d)*rand.Float64()*0.25)
}

func nextDelay(d time.Duration) time.Duration {
	if d >= 8*time.Second {
		return 8 * time.Second
	}
	return d * 2
}
