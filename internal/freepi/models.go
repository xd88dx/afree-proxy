package freepi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// ============ 模型目录 ============
//
// 事实源：上游 GET {APIOrigin}/client-version（注意在根域，不在 /v1 下；
// 需要 key 认证）。响应 {models:[{id,name,unavailable?}]}，name 自带倍率
// 标注（如 "Solar Pro 4 · ~0.6x (cheapest)"）。拉取结果整体替换 Fetched；
// 拉不到回落 staticModels（2026-11-10 目录快照，参考 plugin MODELS）。
// 勾选暴露机制刻意没有（other 有）：目录即上游真值，全量暴露。

// 上下文/输出声明与参考插件同口径（2026-12-12 起，2026-12-14 移植 625a6898）：
// CLI 自行配置 CONTEXT_WINDOW=420000、MAX_OUTPUT_TOKENS=32768，且对 live relay
// 实测不在 200K 截断（savant-1.4 吃下 993657 tokens、glm-5.3-flash 248408 且
// 针找回正确）。目录端点不暴露逐模型窗口；插件 2026-12-14 以 filler 压测到
// relay 413 context_too_long 逐模型实测后改为声明表（见 modelWindow）：默认
// 450000（379446-380805 accepted at 420K target → 450K ceiling），例外：
// savant-1.4=1000000（813016 accepted、700K+ 仍 fine）、gemma 族 65536
// （59253 accepted、200K→413）、solar-pro-4=32000（便宜档，MODELS 已声明）。
const (
	modelContextLimit = 450000
	modelOutputLimit  = 32768
)

// staticModels 静态兜底目录（plugin 2026-11-10 抓取的 17 条）。窗口字段不在此
// 重复声明：统一由 modelWindow 给出（2026-12-12 审计，避免静态表与 fetched
// 目录两套口径——静态表曾把 128K 写死，目录拉取失败时对外声明回退）。
var staticModels = []Model{
	{ID: "particle", Name: "Particle · ~1x"},
	{ID: "deepseek-v4-flash", Name: "DeepSeek V4 Flash · 1x"},
	{ID: "glm-5.3-flash", Name: "GLM 5.3 Flash · ~1.5x"},
	{ID: "gpt-6-luna", Name: "GPT-6 Luna · ~2x"},
	{ID: "gpt-6-luna-flex", Name: "GPT-6 Luna Flex · ~2x · slower"},
	{ID: "mimo-v2.6-flash", Name: "MiMo V2.6 Flash · ~2.8x"},
	{ID: "qwen3.5-35b-darkbloom", Name: "Qwen3.5 35B Darkbloom · ~2.9x"},
	{ID: "deepseek-v4.1-flash", Name: "DeepSeek V4.1 Flash · ~3x"},
	{ID: "gpt-oss-120b-speed", Name: "GPT-OSS 120B · ~3x"},
	{ID: "muse-spark-1.3-contributor", Name: "Muse Spark 1.3 Contributor (trains on your data) · ~2x"},
	{ID: "solar-pro-4", Name: "Solar Pro 4 · ~0.6x (cheapest)"},
	{ID: "laguna-s-2.1", Name: "Laguna S 2.1 · free preview then ~1.8x"},
	{ID: "deepseek-v4-pro", Name: "DeepSeek V4 Pro · ~18x"},
	{ID: "gpt-6.1-terra", Name: "GPT-6.1 Terra · ~20x"},
	{ID: "gpt-6.1-terra-flex", Name: "GPT-6.1 Terra Flex · ~20x · slower"},
	{ID: "gpt-6.1-sol-flex", Name: "GPT-6.1 Sol Flex · ~41x"},
	{ID: "kimi-k3.1-pro", Name: "Kimi K3.1 Pro · daily limit · ~41x"},
}

// modelWindow 逐模型上下文/输出声明（单一事实源，2026-12-12 起；
// 2026-12-14 移植插件 625a6898 的 CONTEXT_BY_MODEL 实测表）：fetched 目录、
// 静态兜底与旧落盘目录的归一都走这里。例外为 relay 413 实测天花板
// （最高 200 探针值），不是猜测值；solar-pro-4 输出仍按其便宜档 8192。
func modelWindow(id string) (ctx, out int) {
	switch id {
	case "solar-pro-4":
		return 32000, 8192
	case "savant-1.4":
		return 1000000, modelOutputLimit
	case "gemma-4-uncensored", "uncensored-1.2":
		return 65536, modelOutputLimit
	}
	return modelContextLimit, modelOutputLimit
}

// catalogExit 目录同步的出站解析（主包装配期注入），语义同 Chat 的 exitFn：
// 未绑定 key 走全局规则，绑定 key 走主备 fail-closed，DISABLE_DIRECT 判否。
// 未注入（单测/独立使用）时退回直连默认 client。
var (
	catalogExitMu sync.RWMutex
	catalogExit   func(key string) (string, bool)
)

// SetCatalogExitResolver 注入目录同步的出站解析（主包装配期调用）。
func SetCatalogExitResolver(f func(key string) (string, bool)) {
	catalogExitMu.Lock()
	catalogExit = f
	catalogExitMu.Unlock()
}

func getCatalogExit() func(key string) (string, bool) {
	catalogExitMu.RLock()
	defer catalogExitMu.RUnlock()
	return catalogExit
}

func defaultCatalogClient() *http.Client { return &http.Client{Timeout: 25 * time.Second} }

// catalogClientFor 一次定妥认证 key 与 HTTP client：key 与出口必须配对选取，
// 逐个已启用 key 试出口（停用 key 等同不在池里）；全部不可用即 fail-closed，
// 本轮同步跳过、下轮再试——绝不隐式回落直连（2026-11-09 补齐的 other 同款）。
func catalogClientFor(keys []string) (string, *http.Client, error) {
	if len(keys) == 0 {
		return "", nil, fmt.Errorf("no enabled credential: enable a key in the pool, then sync")
	}
	exitFn := getCatalogExit()
	if exitFn == nil {
		return keys[0], defaultCatalogClient(), nil
	}
	for _, k := range keys {
		proxyURL, ok := exitFn(k)
		if !ok {
			continue
		}
		if proxyURL == "" {
			return k, defaultCatalogClient(), nil
		}
		return k, httpClientFor(proxyURL), nil
	}
	return "", nil, fmt.Errorf("no routable exit for catalog sync (keys disabled or DISABLE_DIRECT)")
}

// FetchModels 用池内已启用 key 拉取上游模型目录（GET /client-version）。
// 无 key/无启用 key 时返回错误（目录保持现有内容，不清空）。
func FetchModels() ([]Model, error) {
	mu.RLock()
	keys := make([]string, 0, len(cfg.Keys))
	for _, k := range cfg.Keys {
		if cfg.RoutingEnabled(k) {
			keys = append(keys, k)
		}
	}
	anyKey := len(cfg.Keys) > 0
	mu.RUnlock()
	if !anyKey {
		return nil, fmt.Errorf("no key configured: add a credential first")
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("no enabled credential: enable a key in the pool, then sync")
	}
	authKey, client, err := catalogClientFor(keys)
	if err != nil {
		return nil, err
	}
	// 目录拉取带总超时：出口 client 是池内共享缓存对象（无 Timeout），上游响应
	// 头到了但 body 停滞时会永久阻塞，syncing 标记不复位，TrySync（含 426 版本
	// 自愈）此后恒被跳过直到重启（2026-12-13 审计）。
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, APIOrigin+"/client-version", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+authKey)
	applyUserAgent(req)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &http.ProtocolError{ErrorString: "catalog status " + resp.Status}
	}
	var payload struct {
		// Min/Latest 为版本闸：min = 最低可用版本、latest = 官方当前版
		// （2026-12-12 自校准顺带取，不另发请求）。
		Min    string `json:"min"`
		Latest string `json:"latest"`
		Models []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Unavailable bool   `json:"unavailable"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	// 版本高水位只升不降：旧服务端不带这两个字段时为空串、无动作。
	CalibrateClientVersion(payload.Min, payload.Latest)
	out := make([]Model, 0, len(payload.Models))
	seen := map[string]bool{}
	for _, e := range payload.Models {
		id := strings.TrimSpace(e.ID)
		if id == "" || e.Unavailable || seen[id] {
			continue
		}
		seen[id] = true
		name := strings.TrimSpace(e.Name)
		if name == "" {
			name = id
		}
		// 目录端点不暴露窗口，统一按 modelWindow 声明。
		ctxLim, outLim := modelWindow(id)
		out = append(out, Model{ID: id, Name: name, Context: ctxLim, Output: outLim})
	}
	if len(out) == 0 {
		// 上游返回空集合：视为无变化，保留现有目录
		return nil, nil
	}
	return out, nil
}

// KnownModels 全部已知模型（Fetched ∪ 静态兜底，按 ID 排序）。静态表兜底
// 刻意参与：/client-version 拉不到时 /v1/models 与请求判定仍有完整目录。
func KnownModels() []Model {
	mu.RLock()
	fetched := append([]Model(nil), cfg.Models.Fetched...)
	mu.RUnlock()
	seen := map[string]bool{}
	out := make([]Model, 0, len(fetched)+len(staticModels))
	for _, m := range fetched {
		if seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		// 旧落盘目录无 Output/零 Context：展示层按当前声明口径补齐
		// （与 SetFetched 的 normModelWindow 判定同源）。
		out = append(out, normModelWindow(m))
	}
	for _, m := range staticModels {
		if seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		// 静态表不再写死窗口（2026-12-12）：与 fetched 目录同源归一，
		// 目录拉取失败时对外声明仍是当前口径，而不是 2026-11-10 的 128K。
		out = append(out, normModelWindow(m))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ResolveModel 解析裸模型 ID：必须已知（目录成员判定，与「列出来的必须
// 调得通」对称）——未知模型显式拒绝，不静默改写。
func ResolveModel(id string) (Model, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Model{}, false
	}
	for _, m := range KnownModels() {
		if m.ID == id {
			return m, true
		}
	}
	return Model{}, false
}

// ProbeModel 探测用模型：glm-5.3-flash（plugin 的 provider test 同款）优先，
// 否则目录排序第一个。目录恒非空（静态兜底），false 仅在目录异常时出现。
func ProbeModel() (Model, bool) {
	list := KnownModels()
	if m, ok := ResolveModel("glm-5.3-flash"); ok {
		return m, true
	}
	if len(list) == 0 {
		return Model{}, false
	}
	return list[0], true
}

// SetFetched 整体替换拉取目录（同步成功时调用）。返回新增/变更条数。
// 顺带记 catalogSyncedAt：本函数是唯一的有效目录写点（TrySync 只在拉到
// 非空目录时调用），pill 的「同步于」语义即「上次成功拉到上游目录」。
// 写时复制（2026-11-27 审计 F1）：Get() 返回活指针后锁即释放，CloneConfig 与
// 备份导出都无锁读 cfg——本函数曾是全包唯一的就地突变，与无锁读构成数据
// 竞争（切片头三字非原子，torn read 最坏 append 越界）。改为浅拷贝 Config、
// 仅替换 Models.Fetched 切片头；其余字段与旧 cfg 共享底层（无并发就地写者，
// 与 CloneConfig 注释的前提一致）。
func SetFetched(fetched []Model) int {
	mu.Lock()
	defer mu.Unlock()
	cur := map[string]Model{}
	for _, m := range cfg.Models.Fetched {
		cur[m.ID] = m
	}
	changed := 0
	for _, m := range fetched {
		// 旧落盘目录无 Output/Context 字段：按当前声明口径归一后再比对，
		// 否则每次同步都会误判「变更」并多走一次白名单修剪（窗口声明升级）。
		curM, existed := cur[m.ID]
		if !existed {
			changed++
			continue
		}
		if normModelWindow(curM) != normModelWindow(m) {
			changed++
		}
	}
	next := *cfg
	next.Models.Fetched = fetched
	// 过期即弃（2026-12-07 用户定）：目录更新后清掉已不在 Known（Fetched ∪
	// staticModels）的路由白名单项，面板不再展示过期勾选。
	known := make(map[string]bool, len(fetched)+len(staticModels))
	for _, m := range fetched {
		known[m.ID] = true
	}
	for _, m := range staticModels {
		known[m.ID] = true
	}
	if len(next.RoutedModels) > 0 {
		kept := make([]string, 0, len(next.RoutedModels))
		for _, id := range next.RoutedModels {
			if known[id] {
				kept = append(kept, id)
			}
		}
		next.RoutedModels = kept
	}
	cfg = &next
	catalogSyncedAt = time.Now()
	return changed
}

// normModelWindow 把目录条目的窗口字段归一到当前声明口径：上游拉取与
// 静态表都已填好声明值，旧落盘目录（无 Output/零 Context）在此补齐，使
// SetFetched 的变更判定与 KnownModels 的展示口径一致。
func normModelWindow(m Model) Model {
	ctxLim, outLim := modelWindow(m.ID)
	if m.Context <= 0 {
		m.Context = ctxLim
	}
	if m.Output <= 0 {
		m.Output = outLim
	}
	return m
}

// catalogSyncedAt 最近一次成功拉到上游目录的时刻（易失，重启归零——启动
// 即重同步，pill 只反映本次运行态）。上游返回空集合不算：目录未更新，
// 时间戳保持旧值。mu 保护与 cfg 同锁。
var catalogSyncedAt time.Time

// CatalogSyncedAt 目录最近一次成功同步时刻（零值 = 本次运行尚未拉到目录）。
func CatalogSyncedAt() time.Time {
	mu.RLock()
	defer mu.RUnlock()
	return catalogSyncedAt
}

// syncMu 串行化目录同步（面板 Refresh 与周期刷新共用）。
var (
	syncMu  sync.Mutex
	syncing bool
)

// TrySync 做一次目录同步（无 key/已在同步中时静默跳过）。返回 (changed, err)；
// changed>0 表示目录有更新。写回与其他 key 池平台同款：SetFetched 在 mu 内
// 改活 cfg 即可——目录是易失缓存（启动即重同步），落盘跟随下一次任意面板
// Set，无独立保存路径。
func TrySync() (int, error) {
	syncMu.Lock()
	if syncing {
		syncMu.Unlock()
		return 0, nil
	}
	syncing = true
	syncMu.Unlock()
	defer func() {
		syncMu.Lock()
		syncing = false
		syncMu.Unlock()
	}()
	fetched, err := FetchModels()
	if err != nil {
		return 0, err
	}
	if fetched == nil {
		return 0, nil
	}
	changed := SetFetched(fetched)
	return changed, nil
}
