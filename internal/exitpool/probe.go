package exitpool

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"afree-proxy/internal/kit"
)

// ============================================================================
// 代理出口延迟测试（面板「代理测试」按钮，2026-11-03 用户定方案一）
//
// 全握手测延迟：每条出口对测速目标（默认 www.gstatic.com/generate_204，面板
// 健康表输入框可改、落盘 proxy-config.json）发 N 次 HTTPS GET（CONNECT/SOCKS
// 隧道 + TLS + 请求），统计成功样本的最小值与中位数。默认目标选 anycast CDN
// 的理由：全球就近接入，读数反映「出口本地链路质量」，出口之间横向可比性最
// 好；204 空响应、零配额、零鉴权（AGENTS.md §10 实测候选代理通 gstatic 全部
// 可达）。
//
// 与真实请求同路径：拨号走 dialViaProxy、TLS 走 buildTransport 的 utls 指纹，
// 读数与真实上游请求出自同一拨号栈——这是"参考价值"的一部分。
//
// 红线（与被动统计口径一致）：**纯测量**——不进 attempts/successes 统计、
// 不记 strike、不触发任何冷却（RecordProxyOutcome 一概不调）。测试失败绝不
// 毒化路由；要不要摘出轮转由人看着结果手动「冷却」。
//
// 落盘：随 proxy-state.json 的 tests 段持久化，沿用健康统计「编辑池即清零」
// 语义（resetProxyHealthStats 一并清空）；批量完成后立即落盘，60s 周期落盘
// 复用既有 flush 循环。
// ============================================================================

const (
	// TestTargetDefault 默认测速目标。
	TestTargetDefault = "https://www.gstatic.com/generate_204"
	// proxyTestSamples 每出口采样次数：3 次取最小值滤掉单次抖动（ping 惯例），
	// 中位数一并给出供参考。
	proxyTestSamples = 3
	// TestTimeout 单次采样超时（覆盖拨号+隧道+TLS+往返全程）。
	TestTimeout = 5 * time.Second
	// proxyTestSampleGap 同出口两次采样间隔，避免背靠背互相污染读数。
	proxyTestSampleGap = 200 * time.Millisecond
	// proxyTestConcurrency 并发出口数：典型 30 条池子最坏 ~3 波 × 15s 内跑完。
	proxyTestConcurrency = 8
	// proxyTestOverall 单次批量测试的总兜底超时。
	proxyTestOverall = 120 * time.Second
	// proxyTestSingleOverall 行内单出口测试的总兜底：3 样本最坏 3×5s+2×0.2s
	// ≈ 16s，留一倍余量。
	proxyTestSingleOverall = 30 * time.Second
)

// TestEntry 单条出口最近一次批量测试的读数。
type TestEntry struct {
	At       time.Time `json:"at"`
	Ok       bool      `json:"ok"`
	MinMs    int64     `json:"minMs,omitempty"`
	MedianMs int64     `json:"medianMs,omitempty"`
	Samples  int       `json:"samples"` // 成功样本数（0..N，ok=false 恒为 0）
	Err      string    `json:"err,omitempty"`
}

var (
	testMu    sync.Mutex
	testStats = map[string]*TestEntry{} // 键 = RuleKeyOf(URL)（无备注=URL，有备注=备注名）
	// testRunning 防重入：一批没跑完时拒绝再次触发（前端按钮也会禁用，
	// 这里兜底多标签页/脚本直调）。
	testRunning atomic.Bool
)

// testTarget 生效的测速目标：池配置里有就用池里的（面板输入框写的），
// 否则回默认。字符串不改任何内容——保存时已校验过 http(s) 形态。
// EffectiveTestTarget 生效测速目标（池配置优先，回默认）。
func EffectiveTestTarget() string {
	t := strings.TrimSpace(GetPool().TestTarget)
	if t != "" {
		return t
	}
	return TestTargetDefault
}

func testTarget() string {
	t := GetPool().TestTarget
	if t = strings.TrimSpace(t); t != "" {
		return t
	}
	return TestTargetDefault
}

// NormalizeTestTarget 校验面板提交的测速目标：空 = 回默认；否则必须是
// 可解析的 http(s) URL（ host 非空）。返回入库形态（trim 后原样）。
func NormalizeTestTarget(raw string) (string, error) {
	t := strings.TrimSpace(raw)
	if t == "" {
		return "", nil
	}
	u, err := url.Parse(t)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("must be an http(s) URL (e.g. %s)", TestTargetDefault)
	}
	return t, nil
}

// probeOnce 单次采样：新建临时 transport（禁 keep-alive，保证每次都是完整
// 握手而非连接复用），经代理 GET 测速目标。延迟口径 = 响应头到达（Do 返回
// 时刻），与真实流量 RecordProxyOutcome 的 hsMs 同口径；收到任意 HTTP 响应
// 都算样本（自定义目标可能 401/404——隧道和 TLS 已走通，读数有效），不做
// 状态码过滤；响应体直接丢弃（测延迟不需要内容，也避免大页面拖慢采样轮）。
func probeOnce(ctx context.Context, raw string) (int64, error) {
	transport := BuildTransport(func(c context.Context, network, addr string) (net.Conn, error) {
		return DialViaProxy(c, raw, network, addr)
	})
	transport.DisableKeepAlives = true
	transport.ResponseHeaderTimeout = TestTimeout
	transport.TLSHandshakeTimeout = TestTimeout
	client := &http.Client{Transport: transport, Timeout: TestTimeout}
	defer transport.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, testTarget(), nil)
	if err != nil {
		return 0, err
	}
	t0 := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	d := time.Since(t0).Milliseconds()
	resp.Body.Close()
	return d, nil
}

// recordProxyTestOutcome 手动测试样本计入面板统计（2026-11-03 用户定：测试
// 数据加入在线率/最近在线率/平均握手延迟）。与 RecordProxyOutcome 写同一份
// healthStats（Recent 窗口、LastOK/LastFail、HS 均值口径同为 Do 返回
// 时刻），但**没有 strike 计数与冷却**——测试失败只反映在统计里，绝不摘出
// 口（摘不摘由人看着结果手动「冷却」）。批量 ctx 中止的样本在调用方就被
// 丢弃，不会到达这里。
func RecordProxyTestOutcome(proxyURL string, ok bool, err error, elapsedMs int64) {
	if proxyURL == "" {
		return
	}
	// 无备注名的行不记账（2026-11-27 审计 C：落实口径，原 key=="" 恒假死守卫；
	// 直连哨兵无备注但属合法统计键，显式豁免）。
	if a := AliasOf(proxyURL); a == "" && proxyURL != ProxyRuleDirectKey {
		return
	}
	key := RuleKeyOf(proxyURL)
	EnsureHealthLoaded()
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
		if elapsedMs > 0 {
			e.HSCount++
			e.HSSumMs += elapsedMs
		}
	}
	e.Recent = append(e.Recent, ok)
	if len(e.Recent) > RecentN {
		e.Recent = e.Recent[len(e.Recent)-RecentN:]
	}
	healthDirty = true
	healthMu.Unlock()
}

// ProbeProxyLatency 对单条出口采 proxyTestSamples 次。全部失败 → ok=false
// 带最后一次错误；部分失败不报错（samples 数即成功数，读数只来自成功样本——
// 失败样本的秒级超时若混入统计会污染最小值）。每个样本计入面板统计
// （recordProxyTestOutcome，2026-11-03 用户定），但绝不触发冷却。
func ProbeProxyLatency(ctx context.Context, raw string) *TestEntry {
	var ms []int64
	var lastErr string
	for i := 0; i < proxyTestSamples; i++ {
		if ctx.Err() != nil {
			break
		}
		if i > 0 {
			select {
			case <-time.After(proxyTestSampleGap):
			case <-ctx.Done():
			}
		}
		d, err := probeOnce(ctx, raw)
		if ctx.Err() != nil {
			// 批次被中止（总兜底超时）：与"客户端放弃不计"口径一致，
			// 该样本不计入统计。
			break
		}
		RecordProxyTestOutcome(raw, err == nil, err, d)
		if err != nil {
			lastErr = err.Error()
			continue
		}
		ms = append(ms, d)
	}
	ent := &TestEntry{Samples: len(ms)}
	if len(ms) == 0 {
		if lastErr == "" {
			lastErr = "aborted"
		}
		ent.Err = kit.Truncate(lastErr, 200)
		return ent
	}
	sort.Slice(ms, func(i, j int) bool { return ms[i] < ms[j] })
	ent.Ok = true
	ent.MinMs = ms[0]
	ent.MedianMs = ms[len(ms)/2]
	return ent
}

// testRow 面板响应行构造（批量与单测共用），proxy 与健康表同键（打码）。
func testRow(raw string, ent *TestEntry) map[string]any {
	return map[string]any{
		"proxy":    kit.MaskProxyURL(raw),
		"ok":       ent.Ok,
		"minMs":    ent.MinMs,
		"medianMs": ent.MedianMs,
		"samples":  ent.Samples,
		"err":      ent.Err,
		"at":       ent.At.UTC().Format(time.RFC3339),
	}
}

// runProxyLatencyBatch 对当前池内全部出口做一轮延迟测试（并发
// proxyTestConcurrency、单样本 TestTimeout、总兜底 proxyTestOverall），
// 结果按池内顺序写入 testStats 并立即落盘，返回面板行（URL 打码）。
// 纯测量：不触碰冷却/统计（见文件头红线）。
func RunProxyLatencyBatch(ctx context.Context) []map[string]any {
	// 总兜底超时此前只定义了常量从未接线：池子大/出口全挂时批量测试
	// 可远超 120s。父 ctx 取消（面板关页）与超时都经此收口。
	ctx, cancel := context.WithTimeout(ctx, proxyTestOverall)
	defer cancel()
	cfg := GetPool()
	type result struct {
		idx int
		ent *TestEntry
	}
	results := make(chan result, len(cfg.Proxies))
	// 固定 worker 数而非每出口一 goroutine：池子有上千条时旧写法
	// 先起上千个 goroutine 堵在信号量上，纯属浪费。
	jobs := make(chan result, proxyTestConcurrency)
	var wg sync.WaitGroup
	start := time.Now()
	workers := proxyTestConcurrency
	if workers > len(cfg.Proxies) {
		workers = len(cfg.Proxies)
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				raw := cfg.Proxies[job.idx]
				if ctx.Err() != nil {
					results <- result{job.idx, &TestEntry{Err: "aborted"}}
					continue
				}
				results <- result{job.idx, ProbeProxyLatency(ctx, raw)}
			}
		}()
	}
	for idx := range cfg.Proxies {
		jobs <- result{idx: idx}
	}
	close(jobs)
	wg.Wait()
	close(results)

	byIdx := make(map[int]*TestEntry, len(cfg.Proxies))
	for res := range results {
		byIdx[res.idx] = res.ent
	}
	now := time.Now()
	testMu.Lock()
	rows := make([]map[string]any, 0, len(cfg.Proxies))
	for idx, raw := range cfg.Proxies {
		ent := byIdx[idx]
		if ent == nil {
			ent = &TestEntry{Err: "aborted"}
		}
		ent.At = now
		// 批次被取消（面板关页/超时）时不覆盖上一轮结果：
		// aborted 不是测量结论，写进去等于把好数据冲掉。
		if ent.Err != "aborted" {
			testStats[RuleKeyOf(raw)] = ent
		}
		rows = append(rows, testRow(raw, ent))
	}
	testMu.Unlock()
	healthMu.Lock()
	healthDirty = true
	healthMu.Unlock()
	if FlushHealthHook != nil {
		FlushHealthHook()
	}
	log.Printf("[proxy-test] batch done: %d exit(s) in %v", len(rows), time.Since(start).Round(time.Millisecond))
	return rows
}

// RunProxyLatencyOne 对健康表里的一条出口做单测（面板行内 Test）。入参是
// 打码 URL/原始 URL/备注名，经 IdxByPanelID 解析回池内原始条目；找不到
// 返回 ok=false，不触发任何网络请求。结果写 testStats 并刷健康统计。
func RunProxyLatencyOne(ctx context.Context, panelID string) ([]map[string]any, bool) {
	idx := IdxByPanelID(panelID)
	if idx < 0 {
		return nil, false
	}
	cfg := GetPool()
	if idx >= len(cfg.Proxies) {
		return nil, false
	}
	raw := cfg.Proxies[idx]
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, proxyTestSingleOverall)
	defer cancel()
	start := time.Now()
	ent := ProbeProxyLatency(ctx, raw)
	ent.At = time.Now()
	if parent.Err() == nil {
		testMu.Lock()
		testStats[RuleKeyOf(raw)] = ent
		testMu.Unlock()
	}
	healthMu.Lock()
	healthDirty = true
	healthMu.Unlock()
	if FlushHealthHook != nil {
		FlushHealthHook()
	}
	log.Printf("[proxy-test] single done: %s in %v", kit.MaskProxyURL(raw), time.Since(start).Round(time.Millisecond))
	return []map[string]any{testRow(raw, ent)}, true
}

// FlushHealthHook 延迟测试批次完成后刷健康统计落盘（装配根注入；health 域
// 的 flushProxyHealth 留本包与否随 ②-b 拆分，此处解耦避免包内互持）。
var FlushHealthHook func()

// TestMu 延迟测试锁指针（测试白盒）。
func TestMu() *sync.Mutex { return &testMu }

// SetTestStatsForTest 测试替换统计真身。
func SetTestStatsForTest(stats map[string]*TestEntry) {
	testMu.Lock()
	testStats = stats
	testMu.Unlock()
}

// TestStatsForTest 统计真身读（测试白盒）。
func TestStatsForTest() map[string]*TestEntry {
	testMu.Lock()
	defer testMu.Unlock()
	return testStats
}
