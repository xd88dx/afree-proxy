package zen

// zen 模型目录/registry 同步（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

func ZenModelList() []map[string]any {
	// 展示门控：与请求入口的可路由性闸同判定——没有启用的具名 key 时
	// 平台不可路由，目录继续展示只会让用户选中必失败的模型。
	if !Host.ZenRoutable() {
		return nil
	}
	// 别名表与死标记先快照（DepMu 不与 zenModelsMu 嵌套）。死标记来自上游
	// 400 unavailable（1h）与 403 区域门「所有出口都不通」（10min，见
	// zen_region.go）——目录同步成功或 TTL 到期自动解除；列出来的必须调得通，
	// 标记期内不进目录。
	depAliases := map[string]string{}
	deadIDs := map[string]bool{}
	now := time.Now().Unix()
	DepMu.Lock()
	for dead, e := range DepAliasesVar {
		depAliases[dead] = e.Replacement
	}
	for id, since := range ZenDeadModels {
		if now-since <= int64(ZenDeadTTL/time.Second) {
			deadIDs[id] = true
		}
	}
	for id, since := range ZenRegionDeadModels {
		if now-since <= int64(ZenRegionDeadTTL/time.Second) {
			deadIDs[id] = true
		}
	}
	DepMu.Unlock()
	zenModelsMu.RLock()
	out := make([]map[string]any, 0, len(zenModels))
	for _, m := range zenModels {
		if !IsZenFreeModel(m) || deadIDs[m.ID] {
			continue
		}
		cp := *m
		entry := map[string]any{
			// 网关前缀（zen:<id>）：客户端必须按列表 ID 调用——请求闸 servedModelGate
			// 精确匹配目录，裸 ID 直连按 strict-gate 404；旧形态只在 combo target
			// 与内部解析里仍被接受。
			"id":        ZenPrefixedID(cp.ID),
			"context":   cp.Context,
			"output":    cp.Output,
			"source":    cp.Source,
			"upstream":  cp.Upstream,
			"toolCall":  cp.ToolCall,
			"reasoning": cp.Reasoning,
			"attach":    cp.Attach,
		}
		if repl, dep := depAliases[cp.ID]; dep {
			entry["replacedBy"] = repl
		}
		out = append(out, entry)
	}
	zenModelsMu.RUnlock()
	// map 迭代序随机：输出前按 id 排序（与 wb global 的 sortGlobalCatalog 同因
	// 同修）。zen 段无缓存——不排序的话 /v1/models 每次请求都是一套新随机序，
	// 下游 newapi 等按序消费方每次看到的顺序都不同。
	sort.Slice(out, func(i, j int) bool {
		a, _ := out[i]["id"].(string)
		b, _ := out[j]["id"].(string)
		return a < b
	})
	return out
}

// OpencodeModelsRegistry 公共模型目录（官方 CLI 同源，无需认证；
// 替代需要有效 key 才能访问的 zen /v1/models）。
const OpencodeModelsRegistry = "https://models.opencode.ai/api.json"

// MaxRegistryBytes 目录响应体积上限（8 MiB）。正常目录约几百 KB，设置上限
// 只为防止异常响应把内存吃穿；超限按"不可达"处理。
const MaxRegistryBytes = 8 << 20

// ZenRegistryURL 可测试覆写：默认指向公共目录，测试指向 httptest 服务。
var ZenRegistryURL = OpencodeModelsRegistry

// ZenModelOverlay 公共目录里比 zen 真源多的限额/旗标字段。
type ZenModelOverlay struct {
	Context, Output     int
	ToolCall, Reasoning bool
	Attachment          bool
	// NPM 该模型的 SDK 包名（per-model provider.npm；解析规则与官方 CLI
	// fromModelsDevModel 一致：model.provider?.npm ?? provider.npm ?? 默认）。
	// 端点路由的种子信号，见 ZenNPMToUpstream。
	NPM string
}

// FetchZenRegistry 拉取公共目录 api.json，返回（限额 overlay、价格门集合、
// provider 级 api 基地址、是否可达）。价格门 = cost.input==0 && cost.output==0
// 且 status 非 deprecated。模型 ID 以条目内 id 优先、map key 兜底。目录不可达
// 返回 (空, 空, "", false)，调用方按 fail-open 处理。
// providerAPI 是 opencode provider 的 api 字段——免费层真正的上游基地址。
// 它此前只存在于一次人工观测里（见 ZenAPIBase 的注释），现在每次目录同步都
// 重新取一遍，供 ApplyZenRegistryBase 校正默认值。
// 唯一实现：SyncZenModels 使用（会话铸造改本地后不再有第二消费者），
// 避免两处价格门逻辑漂移。

// ZenSyncClient zen 目录同步（models.opencode.ai，无凭据的公开元数据请求）
// 的出口解析，与会话请求同语义（boundExitFor：显式绑定 > egress 钉定 > 走池
// 开关）——遍历参与路由的 key 取第一个可用出口；无 key/全不可用时按走池
// 开关走池或直连，DISABLE_DIRECT 恒拦。此前是裸直连（2026-11-05 审计实测）：
// 直连不可达的部署上 zen 免费目录自重启起每轮 "registry unreachable"，
// 目录冻结在种子/旧表。
func ZenSyncClient() (*http.Client, error) {
	cfg := GetZenConfig()
	for _, key := range cfg.Keys {
		if !ZenKeyRoutingEnabled(key) {
			continue
		}
		if proxyURL, _, ok := Host.BoundExitFor(key); ok {
			return WithSyncTimeout(exitpool.ClientFor(proxyURL)), nil
		}
	}
	if ZenProxiesEnabled() {
		proxyURL, _, exitOK := exitpool.UpstreamForKind(exitpool.KindZen)
		if !exitOK {
			return nil, fmt.Errorf("every pool exit is manually cooled")
		}
		if proxyURL == "" && kit.DisableDirect() {
			return nil, fmt.Errorf("pool empty and direct egress disabled by DISABLE_DIRECT")
		}
		return WithSyncTimeout(exitpool.ClientFor(proxyURL)), nil
	}
	if kit.DisableDirect() {
		return nil, fmt.Errorf("direct egress disabled by DISABLE_DIRECT")
	}
	return WithSyncTimeout(kit.HTTPClient), nil
}

func FetchZenRegistry() (map[string]ZenModelOverlay, map[string]bool, string, bool) {
	overlay := map[string]ZenModelOverlay{}
	freeGate := map[string]bool{}
	oreq, err := http.NewRequest("GET", ZenRegistryURL, nil)
	if err != nil {
		return overlay, freeGate, "", false
	}
	oreq.Header.Set("User-Agent", "opencode/latest/cli")
	client, err := ZenSyncClient()
	if err != nil {
		return overlay, freeGate, "", false
	}
	oresp, err := client.Do(oreq)
	if err != nil {
		return overlay, freeGate, "", false
	}
	defer oresp.Body.Close()
	if oresp.StatusCode != 200 {
		return overlay, freeGate, "", false
	}
	var payload map[string]struct {
		NPM    string `json:"npm"`
		API    string `json:"api"`
		Models map[string]struct {
			ID         string `json:"id"`
			Status     string `json:"status"`
			ToolCall   bool   `json:"tool_call"`
			Reasoning  bool   `json:"reasoning"`
			Attachment bool   `json:"attachment"`
			NPM        string `json:"npm"`
			Provider   struct {
				NPM string `json:"npm"`
			} `json:"provider"`
			Limit struct {
				Context int `json:"context"`
				Output  int `json:"output"`
			} `json:"limit"`
			// Cost 用指针以区分"cost 键缺失"与"cost 全为 0"：缺失时不能当作
			// 免费（fail-closed），否则目录漏填价格字段的模型会被误判入免费池。
			Cost *struct {
				Input  float64 `json:"input"`
				Output float64 `json:"output"`
			} `json:"cost"`
		} `json:"models"`
	}
	// 体积上限：目录正常约几百 KB，恶意/异常响应不应无界读入内存。
	// 超限即视为不可达（fail-open 的调用方保留上次目录）。
	if json.NewDecoder(io.LimitReader(oresp.Body, MaxRegistryBytes+1)).Decode(&payload) != nil {
		return overlay, freeGate, "", false
	}
	prov, ok := payload["opencode"]
	if !ok {
		return overlay, freeGate, "", false
	}
	for id, m := range prov.Models {
		if m.ID != "" {
			id = m.ID
		}
		// npm 解析优先级 = 官方 CLI fromModelsDevModel：
		// 模型 provider.npm > 模型顶层 npm > 提供方 npm > 默认（openai-compatible）。
		npm := m.Provider.NPM
		if npm == "" {
			npm = m.NPM
		}
		if npm == "" {
			npm = prov.NPM
		}
		if npm == "" {
			npm = "@ai-sdk/openai-compatible"
		}
		overlay[id] = ZenModelOverlay{
			Context: m.Limit.Context, Output: m.Limit.Output,
			ToolCall: m.ToolCall, Reasoning: m.Reasoning, Attachment: m.Attachment,
			NPM: npm,
		}
		if m.Cost != nil && m.Cost.Input == 0 && m.Cost.Output == 0 &&
			!strings.Contains(strings.ToLower(m.Status), "deprecat") {
			freeGate[id] = true
		}
	}
	return overlay, freeGate, strings.TrimRight(strings.TrimSpace(prov.API), "/"), true
}

// ApplyZenRegistryBase 用目录里的 provider.api 校正 zen 上游基地址。
//
// 背景：ZenAPIBase 是编译期常量，而免费层的路径已经改过一次（/zen/v1 →
// /inference/v1 → /inference/openai/v1），每次都靠人工观测再改代码，期间网关
// 一直打在已经不存在的旧路径上。目录本身就是这个地址的唯一权威（真实 CLI
// 也读同一份数据），所以每次目录同步都拿它校正一次。
//
// 三条纪律：
//   - 只在基地址仍等于"本项目的默认值"时校正。用户在面板里显式填过别的
//     地址（自建中转、抓包代理）就绝不动它——那是明确的意图，不是过时的
//     观测。
//   - 只接受 https://opencode.ai/inference/... 的值。目录是远端数据，不能让
//     一个被污染或中间人改写的响应把带 Authorization 的流量导去任意主机，也
//     不能把它指回已失效的 /zen/v1（匿名流量在那里恒 403）。
//   - 写盘时走 SetZenConfig 的既有路径（含 SaveZenConfig 的原子写），并留日志。
//
// 返回是否发生校正。
func ApplyZenRegistryBase(registryAPI string, current string) bool {
	want := strings.TrimRight(strings.TrimSpace(registryAPI), "/")
	if want == "" {
		return false
	}
	// 目录给的是顶级 provider api；免费模型都在 /inference/openai/v1 下。
	// 只接受 https://opencode.ai/inference/...：既避免把凭据送去别处，也避免
	// 被篡改的目录把基地址指回已失效的 /zen/v1（匿名流量在那里恒 403）。
	u, err := url.Parse(want)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "opencode.ai") ||
		!strings.HasPrefix(u.Path, "/inference/") {
		log.Printf("zen registry api ignored (not https://opencode.ai/inference/...): %q", kit.Truncate(want, 120))
		return false
	}
	cur := strings.TrimRight(strings.TrimSpace(current), "/")
	// 只覆盖"仍是当前默认值"的情形；用户显式改过的地址不碰。
	if cur != ZenAPIBase {
		return false
	}
	if cur == want {
		return false
	}
	cfg := *GetZenConfig()
	cfg.BaseURL = want
	SetZenConfig(&cfg)
	log.Printf("zen baseURL corrected from registry: %s -> %s", cur, want)
	return true
}

// ZenDesiredFromLive 推导可服务的免费模型集（纯函数，便于测试）：
// 目录可达时以价格门为唯一权威（= 官方 CLI `opencode models` 读的同一份
// 数据的 cost 0/0 子集）；目录不可达时退回 CLI 成员表 + "-free" 启发式
// （fail-open，离线也能列出免费模型）。两者都拿不到时返回错误，调用方保留旧表。
func ZenDesiredFromLive(registryOK bool, freeGate map[string]bool) (map[string]bool, error) {
	desired := map[string]bool{}
	if registryOK && len(freeGate) > 0 {
		for id := range freeGate {
			desired[id] = true
		}
		return desired, nil
	}
	// 收割机时代的 CLI 成员表兜底已随内嵌 CLI 一起移除——离线启动不再有
	// 第三方成员表来源，目录不可达就返回错误、调用方保留旧表（种子条目
	// 在首次成功同步前仍可服务）。
	return nil, fmt.Errorf("model catalog unavailable: registry unreachable")
}

// SyncZenModels 同步免费模型（live 为准）。判定链：
//  1. 免费资格（唯一权威）：公共目录 models.opencode.ai 的 opencode 条目
//     cost.input==0 && cost.output==0 且 status 无 deprecated 字样。无 free
//     后缀但价格为 0 的模型（big-pickle）因此入选；status=deprecated 的
//     *-free 条目即使价格为 0 也排除（上游已报 Model unavailable）。
//     官方 CLI `opencode models` 读的是同一份目录（实测 2026-09-18：CLI 7 个
//     = 目录中 opencode 提供方 cost 0/0 非 deprecated 的 7 个），所以价格门
//     就是"真实模型列表"本身。
//  2. 限额 overlay：目录 limit.context/output + tool_call / reasoning /
//     attachment 旗标 + per-model provider.npm（端点种子，见 ApplyZenCatalog）。
//  3. 上游基地址：目录 provider.api 与"仍是默认值"的配置不符时自动校正
//     （见 ApplyZenRegistryBase）——免费层路径改过一次，不该再靠人工观测。
//
// 目录不可达时返回错误并保留旧表（收割机时代的 CLI 成员表兜底已随内嵌 CLI
// 移除，离线启动不再有第三方成员表来源，见 ZenDesiredFromLive）。冷启动不再
// 注入种子快照（2026-11-11 用户定）：
// 表为空直到首次成功同步，宁空勿过期。
// 返回新增模型数。
func SyncZenModels() (int, error) {
	overlay, freeGate, registryAPI, registryOK := FetchZenRegistry()
	desired, derr := ZenDesiredFromLive(registryOK, freeGate)
	if derr != nil {
		return 0, derr
	}
	// 基地址先校正：后面 ApplyZenCatalog 之后马上可能有请求进来。
	ApplyZenRegistryBase(registryAPI, GetZenConfig().BaseURL)
	added := ApplyZenCatalog(desired, overlay)
	pruned := PruneZenModelsTo(desired)
	// 目录刷新成功：解除上游 400 "Model is unavailable" 的死亡标记（此前可能
	// 只是目录滞后），并清理指向已不存在模型的别名/标记。
	ZenClearDeadModels()
	PruneZenDeadAndAliases(desired)
	if added > 0 {
		log.Printf("zen model sync: %d new free model(s) from live catalog", added)
	}
	if pruned > 0 {
		log.Printf("zen model sync: pruned %d model(s) no longer free/online", pruned)
	}
	return added, nil
}

// ZenNPMToUpstream 把 SDK 包名映射到上游路由种子（与官方 CLI 的 resolveSDK
// 语义一致）。返回 (upstream, known)：
//   - "@ai-sdk/openai"          → "responses"（原生 POST {base}/responses）
//   - "@ai-sdk/openai-compatible" → ""（默认 POST {base}/chat/completions）
//   - "@ai-sdk/anthropic" / "@ai-sdk/google" → ("", false)：免费层目前没有
//     存活的这类模型；映射记下来但不做原生分发，交端点学习器自行纠正，
//     日志留 warning（将来出现原生模型再补真分发）。
//   - 其他未知值 → ("", false)：绝不猜，让学习器用上游拒绝信号决定。
func ZenNPMToUpstream(npm string) (string, bool) {
	switch npm {
	case "@ai-sdk/openai":
		return "responses", true
	case "@ai-sdk/openai-compatible":
		return "", true
	case "@ai-sdk/anthropic", "@ai-sdk/google":
		return "", false
	default:
		return "", false
	}
}

// ApplyZenCatalog 把 live 结果写进模型表：存量条目就地更新（保留已定端的
// Upstream 提示），新条目按 overlay 限额建立。返回新增数量。
func ApplyZenCatalog(desired map[string]bool, overlay map[string]ZenModelOverlay) int {
	zenModelsMu.Lock()
	defer zenModelsMu.Unlock()
	added := 0
	for id := range desired {
		ov := overlay[id]
		if cur, ok := zenModels[id]; ok {
			// 存量条目：overlay 限额覆盖上次估算；已定端的 Upstream 提示
			// 沿用，Source 升级为 live。
			// 改副本再挂回（copy-on-write）：ResolveZenModel 返回的指针在释放
			// RLock 后仍被请求路径读取，就地改写会与其裸读竞争。
			next := *cur
			if ov.Context > 0 {
				next.Context = ov.Context
			}
			if ov.Output > 0 {
				next.Output = ov.Output
			}
			if ov != (ZenModelOverlay{}) {
				next.ToolCall, next.Reasoning, next.Attach = ov.ToolCall, ov.Reasoning, ov.Attachment
			}
			// npm 路由重播种：仅当该模型尚无明确端点决策时按目录 npm 刷新。
			// "决策"= Upstream 非空，或学习器已定论（Source=learned，含 chat
			// 定论：learning 后 Upstream 归零但不得再被 npm 播回 responses）。
			if next.Upstream != "" || next.Source == "learned" {
				// 已有决策，保持
			} else if ov.NPM != "" {
				if up, known := ZenNPMToUpstream(ov.NPM); known && up != "" {
					next.Upstream = up
				}
			}
			// Source 保留"learned"标记：它表示"学习器已定论，npm 不得重播种"，
			// 且 IsZenFreeModel 靠它认无 -free 后缀的模型。若无条件抹成 "live"，
			// 本函数结束前并发的请求刚学到的端点结论会被目录同步回翻。保留标记
			// 使进程内契约显式成立（学习结论不落盘，标记随进程消亡）。
			if next.Source != "learned" {
				next.Source = "live"
			}
			zenModels[id] = &next
			continue
		}
		ctxN, outN := ov.Context, ov.Output
		if ctxN <= 0 {
			ctxN = 200000
		}
		if outN <= 0 {
			outN = 32768
		}
		// 端点种子：按目录 npm 确定性路由（muse-spark 类 responses 模型不再
		// 靠名字启发式）。未知/暂不支持的原生 npm 交给端点学习器，绝不猜。
		upstream := ""
		if npm := ov.NPM; npm != "" {
			if up, known := ZenNPMToUpstream(npm); known {
				upstream = up
			} else {
				log.Printf("zen catalog: model=%s has unsupported provider npm %q; endpoint learner will decide", id, npm)
			}
		}
		zenModels[id] = &ZenModel{
			ID:        id,
			Context:   ctxN,
			Output:    outN,
			Source:    "live",
			Upstream:  upstream,
			ToolCall:  ov.ToolCall,
			Reasoning: ov.Reasoning,
			Attach:    ov.Attachment,
		}
		// 模型回到 live 列表：若它此前在裁剪宽限表中，原样回活
		delete(zenGraceModels, id)
		added++
	}
	return added
}

// PruneZenModelsTo 修剪掉不在 live 结果中的条目：同步成功后以 live 为准，
// 避免已下线/已转付费的模型继续挂出。防御：live 残表（接口抖动/改版）不清空
// 本地列表 —— 非空小列表（收缩超过一半）视为降级同步：只把条目转入宽限表
// （请求仍可解析、目录不挂出），不删除 live 条目，避免目录整体消失。
// 完整列表（收缩在半数内）照常权威修剪。返回移除数量。
func PruneZenModelsTo(desired map[string]bool) int {
	zenModelsMu.Lock()
	defer zenModelsMu.Unlock()
	current := len(zenModels)
	if len(desired) == 0 {
		if current > 0 {
			log.Printf("zen model sync: empty live list (%d known), skipping prune", current)
		}
		return 0
	}
	// 小列表降级：正常目录有数十条，单轮突然只剩零星几条更可能是上游
	// 残缺响应而非真实大规模下线。此时只进宽限（可解析、目录仍在），
	// 避免 /v1/models 与面板整体缺项；连续多轮仍小则宽限到期后自然清除。
	if len(desired)*2 < current {
		now := time.Now()
		kept := 0
		for id, m := range zenModels {
			if desired[id] {
				kept++
				continue
			}
			if _, inGrace := zenGraceModels[id]; !inGrace {
				zenGraceModels[id] = ZenGraceEntry{m: m, prunedAt: now}
			}
		}
		for id, e := range zenGraceModels {
			if now.Sub(e.prunedAt) > ZenPruneGrace {
				delete(zenGraceModels, id)
			}
		}
		log.Printf("zen model sync: degraded small live list (%d live vs %d known), grace-only prune (%d kept live)", len(desired), current, kept)
		return 0
	}
	pruned := 0
	now := time.Now()
	for id, m := range zenModels {
		if desired[id] {
			continue
		}
		// 转入宽限表而非直接删除：上游目录闪断时客户端请求仍可解析、照发
		// 上游（见 ZenPruneGrace 注释）。宽限期内不回 live 列表（面板不挂出）。
		zenGraceModels[id] = ZenGraceEntry{
			m:        m,
			prunedAt: now,
		}
		delete(zenModels, id)
		pruned++
	}
	// 宽限到期（历经多轮同步仍未回到 live 列表）：真下线，彻底清除
	for id, e := range zenGraceModels {
		if now.Sub(e.prunedAt) > ZenPruneGrace {
			delete(zenGraceModels, id)
		}
	}
	return pruned
}

// ZenHeaderTimeout zen 上游响应头看门狗超时（ZEN_HEADER_TIMEOUT 覆盖，缺省 20s）。
func ZenHeaderTimeout() time.Duration {
	if n, ok := kit.EnvInt("ZEN_HEADER_TIMEOUT"); ok {
		if n <= 0 {
			return 0
		}
		return time.Duration(n) * time.Second
	}
	return 20 * time.Second
}

// ZenProxiesEnabled OpenCode 上游是否走共享代理池：配置缺省（nil）默认开启
// （走池）；面板下拉可显式选择走池/直连。配置住 zen-config.json（2026-11-17
// 迁回平台文件）。
func ZenProxiesEnabled() bool {
	if zup := ZenConfigUseProxies(); zup != nil {
		return *zup
	}
	return true
}

// WithSyncTimeout 目录同步 HTTP client：同步是低频后台操作，响应头超时取
// ZenHeaderTimeout 的 2 倍（目录接口偶发慢），不做长连接复用。
func WithSyncTimeout(c *http.Client) *http.Client {
	t := c.Transport.(*http.Transport)
	clone := t.Clone()
	clone.ResponseHeaderTimeout = ZenHeaderTimeout() * 2
	return &http.Client{Transport: clone, Timeout: c.Timeout}
}

// ModelEntriesDetailed 面板模型表（zen 域出包后整段迁入）：仅免费模型，
// 输出与 /v1/models 同口径（zen:<id> 网关前缀）。
func ModelEntriesDetailed() ([]map[string]any, bool) {
	credentialsEnabled := ZenHasRoutableKey()
	zenModelsMu.RLock()
	models := make([]map[string]any, 0, len(zenModels))
	if credentialsEnabled {
		for _, m := range zenModels {
			if !IsZenFreeModel(m) {
				continue
			}
			models = append(models, map[string]any{
				"id":        ZenPrefixedID(m.ID),
				"context":   m.Context,
				"output":    m.Output,
				"source":    m.Source,
				"upstream":  m.Upstream,
				"toolCall":  m.ToolCall,
				"reasoning": m.Reasoning,
				"attach":    m.Attach,
			})
		}
	}
	zenModelsMu.RUnlock()
	return models, credentialsEnabled
}

// NewPinKeyOpts 面板 Test 指定 key 的调用选项（pinKey 字段未导出，经构造器）。
func NewPinKeyOpts(key string) []ZenCallOpts {
	return []ZenCallOpts{{PinKey: key}}
}
