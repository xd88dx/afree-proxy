package other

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
// 事实源：上游 GET {baseURL}/models（OpenAI 兼容，需要 key —— 用池内第一个
// key 认证）。拉取结果整体替换 Fetched；Manual 为手动添加的模型（常驻，
// 供上游不规范或无 models 端点的小平台使用）。Known = Fetched ∪ Manual。
// Selected 勾选表按模型 ID 记录，只勾选的模型对外暴露（/v1/models 列出、
// 网关放行），未勾选显式 400；目录同步后不在 Known 的勾选按过期清掉。

// catalogExit 目录同步的出站解析（主包装配期注入），语义同 Chat 的 exitFn：
// 未绑定 key 走全局规则，绑定 key 走主备 fail-closed，DISABLE_DIRECT 判否。
// 未注入（单测/独立使用）时退回直连默认 client。
var (
	catalogExitMu sync.RWMutex
	catalogExit   func(p *Platform, key string) (string, bool)
)

// SetCatalogExitResolver 注入目录同步的出站解析（主包装配期调用）。
func SetCatalogExitResolver(f func(p *Platform, key string) (string, bool)) {
	catalogExitMu.Lock()
	catalogExit = f
	catalogExitMu.Unlock()
}

func getCatalogExit() func(p *Platform, key string) (string, bool) {
	catalogExitMu.RLock()
	defer catalogExitMu.RUnlock()
	return catalogExit
}

func defaultCatalogClient() *http.Client { return &http.Client{Timeout: 25 * time.Second} }

// catalogClientFor 一次定妥认证 key 与 HTTP client：key 与出口必须配对选取，
// 逐个已启用 key 试出口（停用 key 等同不在池里）；全部不可用即 fail-closed，
// 本轮同步跳过、下轮再试——绝不隐式回落直连（与 tokenharbor 同口径）。
func catalogClientFor(p *Platform, keys []string) (string, *http.Client, error) {
	if len(keys) == 0 {
		return "", nil, fmt.Errorf("no enabled credential: enable a key in the pool, then sync")
	}
	exitFn := getCatalogExit()
	if exitFn == nil {
		return keys[0], defaultCatalogClient(), nil
	}
	for _, k := range keys {
		proxyURL, ok := exitFn(p, k)
		if !ok {
			continue
		}
		if proxyURL == "" {
			// 直连也走注入的出站客户端（指纹/超时与聊天路径一致）。
			return k, httpClientFor(""), nil
		}
		return k, httpClientFor(proxyURL), nil
	}
	return "", nil, fmt.Errorf("no routable exit for catalog sync (keys disabled or DISABLE_DIRECT)")
}

type catalogEntry struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ContextLength int    `json:"context_length"`
	ContextWindow int    `json:"context_window"`
	Tools         bool   `json:"-"`
}

// FetchModels 用平台池内第一个 key 拉取上游模型目录。无 key 时返回错误
// （目录保持现有内容，不清空）。
func FetchModels(p *Platform) ([]Model, error) {
	mu.RLock()
	base := strings.TrimRight(p.BaseURL, "/")
	anyKey := len(p.Keys) > 0
	// 凭据口径与真实会话一致：只取已启用（参与路由）的 key，在锁内连同
	// 出口解析一起取出，避免解锁后再读 p.Keys 产生竞态。
	keys := make([]string, 0, len(p.Keys))
	for _, k := range p.Keys {
		if p.RoutingEnabled(k) {
			keys = append(keys, k)
		}
	}
	mu.RUnlock()
	if !anyKey {
		return nil, fmt.Errorf("no key configured: add a credential first")
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("no enabled credential: enable a key in the pool, then sync")
	}
	if base == "" {
		return nil, fmt.Errorf("base URL is empty")
	}
	authKey, client, err := catalogClientFor(p, keys)
	if err != nil {
		return nil, err
	}
	// 目录拉取带总超时（freepi FetchModels 同口径）：出口 client 无 Timeout，
	// 上游 body 停滞会永久阻塞并让 syncing 标记不复位（2026-12-13 审计）。
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+authKey)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &http.ProtocolError{ErrorString: "catalog status " + resp.Status}
	}
	var payload struct {
		Data []catalogEntry `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	out := make([]Model, 0, len(payload.Data))
	seen := map[string]bool{}
	for _, e := range payload.Data {
		id := strings.TrimSpace(e.ID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		name := strings.TrimSpace(e.Name)
		if name == "" {
			name = id
		}
		ctx := e.ContextLength
		if ctx == 0 {
			ctx = e.ContextWindow
		}
		out = append(out, Model{ID: id, Name: name, Context: ctx})
	}
	if len(out) == 0 {
		// 上游返回空集合：视为无变化，保留现有目录
		return nil, nil
	}
	return out, nil
}

// KnownModels 平台全部已知模型（Fetched ∪ Manual，按 ID 排序）。
func KnownModels(p *Platform) []Model {
	mu.RLock()
	fetched := append([]Model(nil), p.Models.Fetched...)
	manual := append([]string(nil), p.Models.Manual...)
	mu.RUnlock()
	seen := map[string]bool{}
	out := make([]Model, 0, len(fetched)+len(manual))
	for _, m := range fetched {
		if seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		out = append(out, m)
	}
	for _, id := range manual {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, Model{ID: id, Name: id})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ModelSelected 模型是否勾选（对外暴露）。
func ModelSelected(p *Platform, id string) bool {
	mu.RLock()
	defer mu.RUnlock()
	return p.Models.Selected[strings.TrimSpace(id)]
}

// SelectedModels 勾选的已知模型（按 ID 排序）。
func SelectedModels(p *Platform) []Model {
	known := KnownModels(p)
	// 锁内拷贝：解锁后再查共享 map，会与写锁下的 SetFetched（delete）/勾选切换
	// 并发读写——不可恢复的 fatal（2026-12-13 审计）。
	mu.RLock()
	selected := make(map[string]bool, len(p.Models.Selected))
	for id, v := range p.Models.Selected {
		selected[id] = v
	}
	mu.RUnlock()
	out := make([]Model, 0, len(known))
	for _, m := range known {
		if selected[m.ID] {
			out = append(out, m)
		}
	}
	return out
}

// SelectedModelIDs 勾选模型的 ID 列表（按 ID 排序；面板多选框回显用）。
func SelectedModelIDs(p *Platform) []string {
	ids := make([]string, 0)
	for _, m := range SelectedModels(p) {
		ids = append(ids, m.ID)
	}
	return ids
}

// ResolveSelected 解析裸模型 ID：必须已勾选才放行 —— 未勾选/未知模型显式
// 拒绝，不静默改写。
func ResolveSelected(p *Platform, id string) (Model, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Model{}, false
	}
	mu.RLock()
	ok := p.Models.Selected[id]
	mu.RUnlock()
	if !ok {
		return Model{}, false
	}
	for _, m := range KnownModels(p) {
		if m.ID == id {
			return m, true
		}
	}
	// 勾选表里的 ID 已不在 Known（上游下线/手动模型被删）：按过期处理，
	// 不再合成条目放行——过期即弃（2026-12-07 用户定）。
	return Model{}, false
}

// ProbeModel 探测用模型：面板 Probe 优先（须已勾选），否则勾选列表中
// 排序第一个。无勾选模型时返回 false（Test 按钮应提示先勾选）。
func ProbeModel(p *Platform) (Model, bool) {
	mu.RLock()
	probe := strings.TrimSpace(p.Models.Probe)
	mu.RUnlock()
	if probe != "" {
		if m, ok := ResolveSelected(p, probe); ok {
			return m, true
		}
	}
	list := SelectedModels(p)
	if len(list) == 0 {
		return Model{}, false
	}
	return list[0], true
}

// SetFetched 整体替换拉取目录（同步成功时调用）。返回新增/变更条数。
func SetFetched(p *Platform, fetched []Model) int {
	changed := 0
	cur := map[string]Model{}
	for _, m := range p.Models.Fetched {
		cur[m.ID] = m
	}
	for _, m := range fetched {
		if c, ok := cur[m.ID]; !ok || c != m {
			changed++
		}
	}
	p.Models.Fetched = fetched
	// 过期即弃（2026-12-07 用户定）：目录更新后把不在 Known（Fetched ∪
	// Manual）的勾选与探测模型一并清掉，配置里不留永远不可路由的残项。
	known := make(map[string]bool, len(fetched)+len(p.Models.Manual))
	for _, m := range fetched {
		known[m.ID] = true
	}
	for _, id := range p.Models.Manual {
		known[id] = true
	}
	for id := range p.Models.Selected {
		if !known[id] {
			delete(p.Models.Selected, id)
		}
	}
	if p.Models.Probe != "" && !known[p.Models.Probe] {
		p.Models.Probe = ""
	}
	return changed
}

// AddManual 手动添加模型（返回是否新增；重复返回 false）。新增后默认勾选。
func AddManual(p *Platform, id string) bool {
	id = strings.TrimSpace(id)
	if id == "" {
		return false
	}
	for _, m := range p.Models.Manual {
		if m == id {
			return false
		}
	}
	p.Models.Manual = append(p.Models.Manual, id)
	if p.Models.Selected == nil {
		p.Models.Selected = map[string]bool{}
	}
	p.Models.Selected[id] = true
	return true
}

// RemoveManual 移除手动添加的模型（拉取目录里的不受影响）。
func RemoveManual(p *Platform, id string) bool {
	id = strings.TrimSpace(id)
	for i, m := range p.Models.Manual {
		if m == id {
			p.Models.Manual = append(p.Models.Manual[:i], p.Models.Manual[i+1:]...)
			// 手动模型删除同样视为过期：勾选与探测一并清掉。
			delete(p.Models.Selected, id)
			if p.Models.Probe == id {
				p.Models.Probe = ""
			}
			return true
		}
	}
	return false
}

// SetSelected 整体替换勾选表（面板多选框保存时调用；只保留已知模型）。
func SetSelected(p *Platform, ids []string) {
	known := map[string]bool{}
	for _, m := range KnownModels(p) {
		known[m.ID] = true
	}
	sel := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" && known[id] {
			sel[id] = true
		}
	}
	p.Models.Selected = sel
}

// syncMu 串行化每平台的目录同步（面板 Refresh 与周期刷新共用）。
var (
	syncMu  sync.Mutex
	syncing = map[string]bool{}
)

// TrySync 对平台做一次目录同步（无 key / 已在同步中时静默跳过）。
// 返回 (changed, err)；changed>0 表示目录有更新。入口重取活指针，
// 避免对已被 Set 替换掉的旧平台对象写入。
func TrySync(p *Platform) (int, error) {
	live := PlatformBySlug(p.Slug)
	if live == nil {
		return 0, nil // 平台已被删除
	}
	syncMu.Lock()
	if syncing[p.Slug] {
		syncMu.Unlock()
		return 0, nil
	}
	syncing[p.Slug] = true
	syncMu.Unlock()
	defer func() {
		syncMu.Lock()
		delete(syncing, p.Slug)
		syncMu.Unlock()
	}()
	fetched, err := FetchModels(live)
	if err != nil {
		return 0, err
	}
	if fetched == nil {
		return 0, nil
	}
	mu.Lock()
	// FetchModels 最长阻塞 25s，期间面板保存可能已换掉配置；在锁内按 slug
	// 重取当前活平台，避免写到孤儿对象上（目录更新丢失/不落新配置）。
	cur := PlatformBySlugLocked(p.Slug)
	if cur == nil {
		mu.Unlock()
		return 0, nil
	}
	changed := SetFetched(cur, fetched)
	mu.Unlock()
	return changed, nil
}

// PlatformBySlugLocked 持锁版活配置查找（调用方已持 mu）。
func PlatformBySlugLocked(slug string) *Platform {
	for i := range cfg.Platforms {
		if cfg.Platforms[i].Slug == slug {
			return &cfg.Platforms[i]
		}
	}
	return nil
}
