package app

import (
	"afree-proxy/internal/panel"
	"afree-proxy/internal/reqlog"

	"afree-proxy/internal/kit"
	"afree-proxy/internal/other"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// ============ Other 平台装配 ============
//
// Other 页下挂多个子平台（小企业上游，自定义前缀）：每子平台独立 key 池 +
// 模型勾选目录，请求按 "<prefix>:<model-id>" 路由到对应 BaseURL。key 池语义
// 与 zen 页同构（key 轮转 / 401·429 冷却 / 主备代理绑定 / 面板暂存编辑），
// 区别是平台数量动态，管理 API 全部带 slug。

// otherConfigPath Other 配置文件路径（DATA_DIR/other-config.json）。
func otherConfigPath() string { return kit.ResolveDataPath("other-config.json") }

// initOther 加载配置 + 注入 HTTP client 工厂 + 启动周期同步。StartProxy 早期调用一次。
func initOther() {
	other.UsagePath = kit.ResolveDataPath("other-state.json")
	other.Load(otherConfigPath())
	migrateOtherSlugPrefix()
	ReconcileOtherPlatforms()   // 子平台注册进 platform registry（2026-11-17 P3）
	migrateProxyExclusionsAll() // 存量推断式全局规则一次性迁移（2026-11-24，需先有子平台清单）
	other.SetClientProvider(otherClientFor)
	// 目录同步与 chat 同链路（2026-11-09 审计修复）：此前 FetchModels 走裸直连
	// 默认 client，DISABLE_DIRECT / 绑定出口对同步全不生效——凭据与出口 IP 会
	// 从宿主机直连泄漏。复用 otherExitFn，逐 key 解析出口，全部不可用即
	// fail-closed 跳过本轮。
	other.SetCatalogExitResolver(func(p *other.Platform, key string) (string, bool) {
		return otherExitFn(p)(key)
	})
	// 出口成败/握手延迟回传（此前无任何观测钩子）。
	other.SetProxyObserver(func(u string, ok bool, e error, ms int64) {
		recordProxyOutcome(pkOther, u, ok, e, ms)
	})
	other.SetAttemptObserver(otherAttemptObserver)
	go startOtherModelsRefresher()
}

// otherAttemptObserver 是 other 的 SetAttemptObserver 实现。多子平台共用一
// 个注入点，故按 scope（子平台 slug）现查平台再走 keyPoolAttemptObserver 的
// 同款逻辑。slug 查不到（请求途中被删）时只记 key 序号，代理列留空。
func otherAttemptObserver(ctx context.Context, scope, key, proxyURL string) {
	if ctx == nil || key == "" {
		return
	}
	p := other.PlatformBySlug(scope)
	if p == nil {
		reqlog.SetUpstreamInfo(ctx, fmt.Sprintf("key#%d", other.KeyIndex(&other.Platform{}, key)))
		return
	}
	keyPoolAttemptObserver(
		func(k string) int { return other.KeyIndex(p, k) },
		func(k string) (string, string, bool) { return other.BindingOf(p, k) },
	)(ctx, key, proxyURL)
}

// startOtherModelsRefresher 每 5 分钟同步一次全部有 key 的子平台目录。上游偶发
// TLS EOF（与 zen 注册表同现象），失败重试两次再放弃本轮。
func startOtherModelsRefresher() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		for _, p := range other.Get().Platforms {
			if len(p.Keys) > 0 {
				syncOtherPlatform(p.Slug, 2)
			}
		}
	}
}

// syncOtherPlatform 同步单个子平台目录；attempts 为额外重试次数（不含首次）。
func syncOtherPlatform(slug string, attempts int) {
	for i := 0; i <= attempts; i++ {
		p := other.PlatformBySlug(slug)
		if p == nil {
			return
		}
		changed, err := other.TrySync(p)
		if err == nil {
			if changed > 0 {
				log.Printf("other model sync (%s): %d model(s) updated", slug, changed)
			}
			return
		}
		if i < attempts {
			time.Sleep(time.Duration(i+1) * 2 * time.Second)
		} else {
			log.Printf("other model sync (%s) failed: %v", slug, err)
		}
	}
}

// ============ 管理 API ============

// GET /admin/api/other/config —— 全量状态（含每子平台 key 状态与模型目录）。
func handleOtherConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	platforms := make([]map[string]any, 0)
	for _, p := range other.Get().Platforms {
		platforms = append(platforms, platformAPI(&p))
	}
	data := map[string]any{
		"useProxies":              other.ProxiesEnabled(),
		"platforms":               platforms,
		"proxyIsolation":          proxyIsolationEnabled(),
		"proxyIsolationEnvLocked": proxyIsolationEnvLocked(),
		"backupProxyEnabled":      backupProxyEnabled(),
	}
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Data: data})
}

// platformAPI 单个子平台的面板视图（key 明文永不出口；keyStates 用 index
// 定位，与 zen key 表的协议一致）。
func platformAPI(p *other.Platform) map[string]any {
	models := make([]string, 0)
	for _, m := range other.KnownModels(p) {
		models = append(models, m.ID)
	}
	return map[string]any{
		"slug":           p.Slug,
		"name":           p.Name,
		"prefix":         p.Prefix,
		"baseURL":        p.BaseURL,
		"keyStates":      other.KeyStatus(p),
		"maxConcurrency": p.MaxConcurrency,
		"retries":        p.Retries,
		"models":         models,
		"selectedModels": other.SelectedModelIDs(p),
		"manualModels":   append([]string(nil), p.Models.Manual...),
		"probeModel":     p.Models.Probe,
	}
}

// POST /admin/api/other/config/update —— 全局开关或平台字段补丁。
// body: { useProxies? } 或 { slug, name?, prefix?, baseURL?, maxConcurrency?, retries? }
func handleOtherConfigUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var patch struct {
		UseProxies     *bool   `json:"useProxies"`
		Slug           string  `json:"slug"`
		Name           *string `json:"name"`
		Prefix         *string `json:"prefix"`
		BaseURL        *string `json:"baseURL"`
		MaxConcurrency *int    `json:"maxConcurrency"`
		Retries        *int    `json:"retries"`
		Probe          *string `json:"probe"`
		ProbeModel     *string `json:"probeModel"` // probeModel 与 probe 同义（面板传 probeModel）
	}
	if err := json.Unmarshal(body, &patch); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	if patch.Slug == "" {
		// 全局开关（Proxy pool 页 Other 列）
		if patch.UseProxies == nil {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "slug or useProxies is required"})
			return
		}
		// 走池开关存在 proxy-config.json 的代理池段，不写进平台文件。
		setPlatformUseProxies("other", patch.UseProxies)
		WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: "Other config saved"})
		return
	}
	cur := other.PlatformBySlug(patch.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + patch.Slug})
		return
	}
	next := other.ClonePlatform(cur)
	if patch.Name != nil {
		name := strings.TrimSpace(*patch.Name)
		if name == "" {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "name is required"})
			return
		}
		next.Name = name
	}
	if patch.Prefix != nil {
		p := other.NormalizePrefix(*patch.Prefix)
		if err := other.ValidatePrefix(p); err != nil {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
			return
		}
		c := other.Get()
		if name, conflict := c.PrefixConflict(p, next.Slug); conflict {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: fmt.Sprintf("prefix %q conflicts with platform %q", p, name)})
			return
		}
		next.Prefix = p
	}
	if patch.BaseURL != nil {
		base := strings.TrimRight(strings.TrimSpace(*patch.BaseURL), "/")
		if base == "" {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "base URL is required"})
			return
		}
		next.BaseURL = base
	}
	if patch.MaxConcurrency != nil && *patch.MaxConcurrency > 0 {
		next.MaxConcurrency = *patch.MaxConcurrency
	}
	if patch.Retries != nil && *patch.Retries >= 0 {
		next.Retries = *patch.Retries
	}
	if patch.Probe != nil {
		probe := strings.TrimSpace(*patch.Probe)
		if probe != "" && !other.ModelSelected(next, probe) {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "probe model must be an enabled model"})
			return
		}
		next.Models.Probe = probe
	} else if patch.ProbeModel != nil {
		probe := strings.TrimSpace(*patch.ProbeModel)
		if probe != "" && !other.ModelSelected(next, probe) {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "probe model must be an enabled model"})
			return
		}
		next.Models.Probe = probe
	}
	_, full := otherCloneConfig()
	for i := range full.Platforms {
		if full.Platforms[i].Slug == next.Slug {
			full.Platforms[i] = *next
			break
		}
	}
	other.Set(full)
	ReconcileOtherPlatforms()
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: "Platform config saved"})
}

// POST /admin/api/other/platforms —— 新增子平台。
// body: { name, prefix, baseURL }
func handleOtherPlatformCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		Name    string `json:"name"`
		Prefix  string `json:"prefix"`
		BaseURL string `json:"baseURL"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "name is required"})
		return
	}
	prefix := other.NormalizePrefix(req.Prefix)
	if err := other.ValidatePrefix(prefix); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	// baseURL 允许创建后补配（配置区可改）；空值时同步/转发会显式报错
	base := strings.TrimRight(strings.TrimSpace(req.BaseURL), "/")
	cur := other.Get()
	if _, conflict := cur.PrefixConflict(prefix, ""); conflict {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: fmt.Sprintf("prefix %q already in use", prefix)})
		return
	}
	_, next := otherCloneConfig()
	next.Platforms = append(next.Platforms, other.Platform{
		Slug:           "other_" + kit.RandHex(4),
		Name:           name,
		Prefix:         prefix,
		BaseURL:        base,
		MaxConcurrency: 8,
		Retries:        3,
	})
	other.Set(next)
	ReconcileOtherPlatforms()
	// 新建子平台继承「全平台禁用」的代理（2026-11-19 用户定）：所有叶子都
	// 已排除的代理对新平台保持排除；排除直连不继承。
	if len(next.Platforms) > 0 {
		inheritProxyExclusionsForNewPlatform(next.Platforms[len(next.Platforms)-1].Slug)
	}
	var created *other.Platform
	if len(next.Platforms) > 0 {
		created = &next.Platforms[len(next.Platforms)-1] // 刚追加的那个
	}
	WriteAPI(w, http.StatusOK, apiResponse{
		Success: true,
		Message: "Platform created",
		Data:    map[string]any{"platform": platformAPI(created)},
	})
}

// migrateOtherSlugPrefix slug 前缀 op_→other_ 存量迁移（2026-11-20 用户定
// 方案 B）：配置 Platforms[].Slug、痕迹表 usage.Platforms 键、代理排除表
// kind（other:op_xxx→other:other_xxx）三处同步。幂等：仅处理 op_ 前缀且
// 目标 slug 未被占用；initOther 装配早期（ReconcileOtherPlatforms 之前）
// 一次性执行，随容器启动生效。KeyRoutingEnabled/KeyBindings 按 key 明文
// 挂靠、随平台对象整体落盘，无需单独迁移。
func migrateOtherSlugPrefix() {
	_, next := otherCloneConfig()
	renames := map[string]string{}
	for _, p := range next.Platforms {
		if !strings.HasPrefix(p.Slug, "op_") {
			continue
		}
		newSlug := "other_" + strings.TrimPrefix(p.Slug, "op_")
		if other.PlatformBySlug(newSlug) != nil {
			log.Printf("other slug 迁移跳过 %s：目标 %s 已被占用", p.Slug, newSlug)
			continue
		}
		renames[p.Slug] = newSlug
	}
	if len(renames) > 0 {
		for i := range next.Platforms {
			if to, ok := renames[next.Platforms[i].Slug]; ok {
				next.Platforms[i].Slug = to
			}
		}
		other.Set(next)
		for from, to := range renames {
			other.RenamePlatformUsage(from, to)
		}
		log.Printf("other slug 前缀迁移完成: %d 个子平台 op_→other_", len(renames))
	}
	// 代理绑定规则两张表的 kind 前缀同步（proxyExclusions 的 kind 列表 +
	// proxyBindCaps 的键）。与 config 迁移解耦判定：config 已是 other_ 前缀
	// 而 binding 里仍残留 other:op_*（上一版迁移漏了 caps 键）时也要补齐。
	binding := getProxyBindingConfig()
	remapKind := func(k string) string {
		if slug, ok := strings.CutPrefix(k, "other:op_"); ok {
			return "other:other_" + slug
		}
		return k
	}
	changed := false
	nextB := *binding
	nextB.ProxyExclusions = make(map[string][]string, len(binding.ProxyExclusions))
	for u, kinds := range binding.ProxyExclusions {
		out := make([]string, 0, len(kinds))
		for _, k := range kinds {
			nk := remapKind(k)
			if nk != k {
				changed = true
			}
			out = append(out, nk)
		}
		nextB.ProxyExclusions[u] = out
	}
	if len(binding.ProxyBindCaps) > 0 {
		nextB.ProxyBindCaps = make(map[string]int, len(binding.ProxyBindCaps))
		for k, v := range binding.ProxyBindCaps {
			nk := remapKind(k)
			if nk != k {
				changed = true
			}
			nextB.ProxyBindCaps[nk] = v
		}
	}
	if changed {
		setProxyBindingConfig(&nextB)
		log.Printf("other slug 前缀迁移: 代理绑定规则 kind 已同步")
	}
}

// POST /admin/api/other/platforms/delete —— 删除子平台（连带 key/绑定/目录）。
// body: { slug }
func handleOtherPlatformDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug string `json:"slug"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	cur, next := otherCloneConfig()
	idx := -1
	for i := range cur.Platforms {
		if cur.Platforms[i].Slug == req.Slug {
			idx = i
			break
		}
	}
	if idx < 0 {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	name := cur.Platforms[idx].Name
	keys := len(cur.Platforms[idx].Keys)
	next.Platforms = append(next.Platforms[:idx], next.Platforms[idx+1:]...)
	other.Set(next)
	other.PrunePlatform(req.Slug) // 痕迹表按 slug 独立存放，删除平台要一并清掉
	ReconcileOtherPlatforms()
	WriteAPI(w, http.StatusOK, apiResponse{
		Success: true,
		Message: fmt.Sprintf("Platform %q deleted (%d key(s) removed)", name, keys),
	})
}

// POST /admin/api/other/platforms/reorder —— 按给定 slug 顺序重排子平台。
// body: { slugs: ["op_a", "op_b", ...] }
// slug 集合必须与当前子平台集合完全一致（不新增、不遗漏、不重复），否则 400。
// 顺序直接落在 Config.Platforms 数组里，落盘即持久，无需额外 order 字段。
func handleOtherPlatformReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slugs []string `json:"slugs"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	cur, next := otherCloneConfig()
	if len(req.Slugs) != len(cur.Platforms) {
		WriteAPI(w, http.StatusBadRequest, apiResponse{
			Error: fmt.Sprintf("slug count mismatch: got %d, want %d", len(req.Slugs), len(cur.Platforms)),
		})
		return
	}
	bySlug := make(map[string]other.Platform, len(cur.Platforms))
	for i := range cur.Platforms {
		bySlug[cur.Platforms[i].Slug] = cur.Platforms[i]
	}
	ordered := make([]other.Platform, 0, len(req.Slugs))
	seen := make(map[string]bool, len(req.Slugs))
	for _, s := range req.Slugs {
		p, ok := bySlug[s]
		if !ok || seen[s] {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "unknown or duplicate slug: " + s})
			return
		}
		seen[s] = true
		ordered = append(ordered, p)
	}
	next.Platforms = ordered
	other.Set(next)
	apis := make([]map[string]any, 0, len(ordered))
	for i := range ordered {
		apis = append(apis, platformAPI(&next.Platforms[i]))
	}
	WriteAPI(w, http.StatusOK, apiResponse{
		Success: true,
		Message: "Platform order saved",
		Data:    map[string]any{"platforms": apis},
	})
}

// POST /admin/api/other/keys/update —— 追加 API key（面板"添加凭据"弹窗：
// 每行一个，按明文去重；新 key 默认不参与路由）。body: { slug, add: [key,...] }
func handleOtherKeysUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		Slug string   `json:"slug"`
		Add  []string `json:"add"`
		// 账号列点击编辑（2026-11-19）：nicknames = key 明文 -> 昵称（随本次
		// 提交整体生效）；renames = key 明文变更（index 定位旧 key——面板不
		// 持有明文），迁移路由/绑定/昵称表。冷却与 token 记账不迁移（新 key
		// 是上游新身份；旧 key 统计归档）。
		Nicknames map[string]string `json:"nicknames"`
		// NickEdits 编辑弹窗的昵称改动（按 index 定位——面板不持 key 明文）。
		// 空昵称 = 清除该 key 的昵称。
		NickEdits []struct {
			Index    int    `json:"index"`
			Nickname string `json:"nickname"`
		} `json:"nickEdits"`
		Renames []struct {
			Index int    `json:"index"`
			To    string `json:"to"`
		} `json:"renames"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	hadKeys := len(cur.Keys) > 0
	next := other.ClonePlatform(cur)
	// key 改名先于追加：迁移路由/绑定/昵称表，再按新明文参与去重
	for _, rn := range req.Renames {
		to := strings.TrimSpace(rn.To)
		if rn.Index < 0 || rn.Index >= len(next.Keys) || to == "" {
			continue
		}
		from := next.Keys[rn.Index]
		if from == to {
			continue
		}
		idx := rn.Index
		next.Keys[idx] = to
		if en, ok := next.KeyRoutingEnabled[from]; ok {
			next.KeyRoutingEnabled[to] = en
			delete(next.KeyRoutingEnabled, from)
		}
		if b, ok := next.KeyBindings[from]; ok {
			next.KeyBindings[to] = b
			delete(next.KeyBindings, from)
		}
		if nick, ok := next.KeyNicknames[from]; ok {
			next.KeyNicknames[to] = nick
			delete(next.KeyNicknames, from)
		}
	}
	// 编辑弹窗的昵称改动（index 定位，先于追加——索引对应改名后的旧列表）
	for _, ne := range req.NickEdits {
		if ne.Index < 0 || ne.Index >= len(next.Keys) {
			continue
		}
		k := next.Keys[ne.Index]
		if v := strings.TrimSpace(ne.Nickname); v != "" {
			next.KeyNicknames[k] = v
		} else {
			delete(next.KeyNicknames, k)
		}
	}
	added := 0
	existing := map[string]bool{}
	for _, k := range next.Keys {
		existing[k] = true
	}
	for _, k := range req.Add {
		k = strings.TrimSpace(k)
		if k == "" || existing[k] {
			continue
		}
		existing[k] = true
		next.Keys = append(next.Keys, k)
		added++
	}
	if req.Nicknames != nil {
		for k, v := range req.Nicknames {
			if v = strings.TrimSpace(v); v != "" && existing[k] {
				next.KeyNicknames[k] = v
			}
		}
	}
	next.ReconcileRouting(cur)
	otherReplacePlatform(next)
	// 首次配 key 后立即同步目录（面板不必再点 Refresh；失败静默，5 分钟
	// 周期刷新与手动按钮仍可重试）
	if !hadKeys && len(next.Keys) > 0 {
		go syncOtherPlatform(req.Slug, 2)
	}
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: "Keys saved", Data: map[string]any{"added": added}})
}

// POST /admin/api/other/keys/get —— 编辑弹窗眼睛/复制用：按 slug+index 返回
// key 明文（面板信任模型与代理池页同口径，2026-11-20）。body: { slug, index }
func handleOtherKeyGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug  string `json:"slug"`
		Index int    `json:"index"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	if req.Index < 0 || req.Index >= len(cur.Keys) {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "key index out of range"})
		return
	}
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"key": cur.Keys[req.Index]}})
}

// POST /admin/api/other/keys/routing  body: { slug, index, enabled }
func handleOtherKeySetRouting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug    string `json:"slug"`
		Index   int    `json:"index"`
		Enabled bool   `json:"enabled"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	if req.Index < 0 || req.Index >= len(cur.Keys) {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "key index out of range"})
		return
	}
	next := other.ClonePlatform(cur)
	next.KeyRoutingEnabled[cur.Keys[req.Index]] = req.Enabled
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: fmt.Sprintf("key #%d routing enabled=%v", req.Index+1, req.Enabled)})
}

// POST /admin/api/other/keys/routing/all  body: { slug, enabled }
func handleOtherKeySetRoutingAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug    string `json:"slug"`
		Enabled bool   `json:"enabled"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	next := other.ClonePlatform(cur)
	n := 0
	for _, k := range next.Keys {
		next.KeyRoutingEnabled[k] = req.Enabled
		n++
	}
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: fmt.Sprintf("routing enabled=%v on %d key(s)", req.Enabled, n)})
}

// POST /admin/api/other/keys/reorder  body: { slug, order: [oldIndex,...] }
func handleOtherKeysReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		Slug  string `json:"slug"`
		Order []int  `json:"order"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	n := len(cur.Keys)
	if len(req.Order) == 0 {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "order is required"})
		return
	}
	nextKeys := make([]string, 0, n)
	seen := make(map[int]bool, n)
	for _, idx := range req.Order {
		if idx < 0 || idx >= n {
			WriteAPI(w, http.StatusBadRequest, apiResponse{Error: fmt.Sprintf("key index out of range: %d", idx)})
			return
		}
		if seen[idx] {
			continue
		}
		seen[idx] = true
		nextKeys = append(nextKeys, cur.Keys[idx])
	}
	if len(nextKeys) != n {
		for i, k := range cur.Keys {
			if !seen[i] {
				nextKeys = append(nextKeys, k)
			}
		}
	}
	next := other.ClonePlatform(cur)
	next.Keys = nextKeys
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: "Order saved", Data: map[string]any{"updated": len(req.Order)}})
}

// POST /admin/api/other/keys/delete  body: { slug, index }
func handleOtherKeyDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug  string `json:"slug"`
		Index int    `json:"index"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	if req.Index < 0 || req.Index >= len(cur.Keys) {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "key index out of range"})
		return
	}
	next := other.ClonePlatform(cur)
	key := next.Keys[req.Index]
	next.Keys = append(next.Keys[:req.Index], next.Keys[req.Index+1:]...)
	delete(next.KeyBindings, key)
	delete(next.KeyRoutingEnabled, key)
	// 昵称表同 key 明文键，删除 key 时必须一起清（2026-12-03 补齐，
	// 与 freepi 删除保持一致）。
	delete(next.KeyNicknames, key)
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: fmt.Sprintf("key #%d deleted", req.Index+1)})
}

// POST /admin/api/other/keys/proxy  body: { slug, index, main, backup }
func handleOtherKeySetProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug   string `json:"slug"`
		Index  int    `json:"index"`
		Main   string `json:"main"`
		Backup string `json:"backup"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	main := strings.TrimSpace(req.Main)
	backup := strings.TrimSpace(req.Backup)
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	if req.Index < 0 || req.Index >= len(cur.Keys) {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "key index out of range"})
		return
	}
	key := cur.Keys[req.Index]
	backup = resolveBackupSlot(backup, cur.KeyBindings[key].Backup)
	if err := validateProxyBinding(main, backup); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	next := other.ClonePlatform(cur)
	if main == "" && backup == "" {
		delete(next.KeyBindings, key)
	} else {
		next.KeyBindings[key] = other.Binding{Main: main, Backup: backup}
	}
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: "Key proxy binding saved"})
}

// POST /admin/api/other/keys/proxy/clear  body: { slug }
func handleOtherKeyClearProxies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug string `json:"slug"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	next := other.ClonePlatform(cur)
	n := len(next.KeyBindings)
	next.KeyBindings = map[string]other.Binding{}
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"cleared": n}})
}

// POST /admin/api/other/keys/test  body: { slug, index, model }
func handleOtherKeyTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug  string `json:"slug"`
		Index int    `json:"index"`
		Model string `json:"model"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	result, status := otherTestKey(req.Slug, req.Index, req.Model)
	result["status"] = status
	log.Printf("Test other key %s#%d: status=%s model=%v reason=%v", req.Slug, req.Index+1, status, result["model"], result["reason"])
	WriteAPI(w, http.StatusOK, apiResponse{
		Success: status == "active",
		Message: status,
		Data:    result,
	})
}

// POST /admin/api/other/models/refresh  body: { slug }
// 2026-10-31：改走全平台统一的刷新契约（见 admin_models_refresh.go）——此前
// 只回一句没有数量的 "Catalog refreshed"。
func handleOtherModelsRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug string `json:"slug"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	p := other.PlatformBySlug(req.Slug)
	if p == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	// 该子平台无启用 key 时拒绝同步并给出提示
	//（前端 refreshOtherModels 已有同判定，此处兜底防直连 API）。
	if !otherPlatformHasRoutableKey(p) {
		panel.WriteCatalogNoCredential(w, platOther)
		return
	}
	before := len(other.KnownModels(p))
	added, err := other.TrySync(p)
	if err != nil {
		panel.WriteCatalogSyncFailed(w, platOther, err)
		return
	}
	// TrySync 可能内部换掉服务商条目，按 slug 重取活对象再统计。
	live := other.PlatformBySlug(req.Slug)
	if live == nil {
		live = p
	}
	total := len(other.KnownModels(live))
	if added <= 0 {
		// 上游没给数量时退回长度差（遗漏 motives 的新增也不算错报）
		added = total - before
	}
	// Other 靠这份平台快照即时重绘模型勾选区，其余平台无需带。
	panel.WriteCatalogResultExtra(w, platOther, added, total, map[string]any{"sub": platformAPI(live)})
}

// POST /admin/api/other/models/manual  body: { slug, model }
func handleOtherModelsManualAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug  string `json:"slug"`
		Model string `json:"model"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	model := strings.TrimSpace(req.Model)
	if model == "" {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "model id is required"})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	next := other.ClonePlatform(cur)
	if !other.AddManual(next, model) {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "model already known: " + model})
		return
	}
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{
		Success: true,
		Message: "Model added and enabled",
		Data:    map[string]any{"platform": platformAPI(other.PlatformBySlug(req.Slug))},
	})
}

// POST /admin/api/other/models/manual/delete  body: { slug, model }
func handleOtherModelsManualDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug  string `json:"slug"`
		Model string `json:"model"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	next := other.ClonePlatform(cur)
	if !other.RemoveManual(next, strings.TrimSpace(req.Model)) {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "not a manual model"})
		return
	}
	delete(next.Models.Selected, strings.TrimSpace(req.Model))
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{
		Success: true,
		Message: "Manual model removed",
		Data:    map[string]any{"platform": platformAPI(other.PlatformBySlug(req.Slug))},
	})
}

// POST /admin/api/other/models/selected  body: { slug, selected: [modelId,...] }
func handleOtherModelsSelected(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		Slug     string   `json:"slug"`
		Selected []string `json:"selected"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	cur := other.PlatformBySlug(req.Slug)
	if cur == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + req.Slug})
		return
	}
	next := other.ClonePlatform(cur)
	other.SetSelected(next, req.Selected)
	if next.Models.Probe != "" && !other.ModelSelected(next, next.Models.Probe) {
		next.Models.Probe = ""
	}
	otherReplacePlatform(next)
	WriteAPI(w, http.StatusOK, apiResponse{
		Success: true,
		Message: "Model selection saved",
		Data:    map[string]any{"platform": platformAPI(other.PlatformBySlug(req.Slug))},
	})
}

// ============ 备助 ============

// otherCloneConfig 写时复制：深拷贝全部子平台（含运行时表）。
func otherCloneConfig() (*other.Config, *other.Config) {
	cur := other.Get()
	next := &other.Config{}
	for i := range cur.Platforms {
		next.Platforms = append(next.Platforms, *other.ClonePlatform(&cur.Platforms[i]))
	}
	return cur, next
}

// otherReplacePlatform 把改过的平台克隆体放回全量配置并 Set。
func otherReplacePlatform(p *other.Platform) {
	_, full := otherCloneConfig()
	for i := range full.Platforms {
		if full.Platforms[i].Slug == p.Slug {
			full.Platforms[i] = *p
			break
		}
	}
	other.Set(full)
}

// otherTestKey 对单个 key 发一个极小探测请求（与 zen 的 Test 同语义）：
// 真实 2xx = 成功并清除冷却；401/403 = key 失效；429 = 限流。
func otherTestKey(slug string, index int, modelID string) (map[string]any, string) {
	result := map[string]any{"slug": slug, "index": index}
	p := other.PlatformBySlug(slug)
	if p == nil {
		result["reason"] = "platform not found"
		return result, "error"
	}
	if index < 0 || index >= len(p.Keys) {
		result["reason"] = "key index out of range"
		return result, "error"
	}
	key := p.Keys[index]
	result["keyMask"] = other.MaskKey(key)
	bare := strings.TrimSpace(modelID)
	if bare != "" {
		if _, ok := other.ResolveSelected(p, bare); !ok {
			result["reason"] = "model not enabled on this platform: " + bare
			return result, "error"
		}
	} else if pm, ok := other.ProbeModel(p); ok {
		bare = pm.ID
	} else {
		result["reason"] = "no enabled model to probe — tick models in the selector first"
		return result, "error"
	}
	result["model"] = bare

	params := map[string]any{
		"model":      p.Prefix + ":" + bare,
		"messages":   []any{map[string]any{"role": "user", "content": "Reply with exactly: OK"}},
		"max_tokens": 16,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	ctx = other.WithPinKey(ctx, key)
	start := time.Now()
	resp, _, err := other.Chat(ctx, p, params, bare, true, "fill", otherBoundRoutable(p), otherExitFn(p))
	result["latencyMs"] = time.Since(start).Milliseconds()
	var he *other.HTTPError
	if err != nil && errors.As(err, &he) {
		result["httpStatus"] = he.Status
		if he.RateLimited {
			result["reason"] = fmt.Sprintf("rate limited (HTTP %d): %s", he.Status, he.Body)
			if until, ok := other.CooldownUntil(p, key); ok {
				result["cooldownUntil"] = until.UTC().Format(time.RFC3339)
				result["remaining"] = formatDuration(time.Until(until))
			}
			return result, "cooldown"
		}
		result["reason"] = fmt.Sprintf("API %d: %s", he.Status, he.Body)
		return result, "error"
	}
	if err != nil {
		result["reason"] = "upstream call failed: " + err.Error()
		return result, "error"
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		result["httpStatus"] = resp.StatusCode
		result["reason"] = fmt.Sprintf("API %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
		return result, "error"
	}
	// 2026-11-26 事故加固（凭据 11 实案）：200 不再直接判成功——绑定出口故障时
	// 链路中间层截胡返回 200 + HTML 拦截页，请求没到上游，只看状态码会
	// "测试通过但 token 不动"。判定升级为响应体验证（与 freepi/trae 的
	// 结构化验证同原则），失败不 Uncool、不记账。
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	bodyStr := string(bodyBytes)
	if ok, vr := probeBodyVerdict(bodyStr); !ok {
		result["httpStatus"] = resp.StatusCode
		result["reason"] = fmt.Sprintf("HTTP 200 but not an API response: %s", vr)
		return result, "error"
	}
	other.Uncool(p, key)
	// Test 也是真实上游消耗：记账口径与 /v1 业务流量统一（2026-10-27 用户定）。
	// usage 从已读 body 提取（与 zen 同模式），不再二次读取响应。
	if u := usageFromChatPayload(bodyStr); len(u) > 0 {
		if n := usageTokens(u, nil); n > 0 {
			other.RecordKeyTokens(p, key, n)
		}
	}
	result["reason"] = "ok"
	return result, "active"
}

// clearOtherKeysForDataDelete 清空全部子平台的 key 池与绑定/路由表
// （保留平台本身、baseURL、前缀与模型勾选配置）；token 记账与冷却表一并
// 清空（ClearAllUsage 即时落盘痕迹文件）。
func clearOtherKeysForDataDelete() int {
	_, next := otherCloneConfig()
	n := 0
	for i := range next.Platforms {
		n += len(next.Platforms[i].Keys)
		next.Platforms[i].Keys = nil
		next.Platforms[i].KeyBindings = map[string]other.Binding{}
		next.Platforms[i].KeyRoutingEnabled = map[string]bool{}
		// KeyNicknames 按 key 明文键——重加同 key 时旧昵称会复活（2026-11-27
		// 审计 S11），与 freepi 清理口径（连昵称一并清）对齐。
		next.Platforms[i].KeyNicknames = map[string]string{}
	}
	other.Set(next)
	other.ClearAllUsage()
	return n
}

// ============ 真实会话（Other 页"真实请求"按钮） ============
//
// 与 keys/test 的区别：test 固定 pin 单个 key、只发一句 "Reply with exactly:
// OK"、只看成功与否；这里用第一个已启用凭据发用户自定义内容，并把上游
// 回复文本回传给面板，便于人工确认模型行为。

// handleOtherLiveRequest POST /admin/api/other/chat  body: { slug, model?, prompt }
func handleOtherLiveRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Slug   string `json:"slug"`
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
		return
	}
	otherLiveRequest(w, req.Slug, req.Model, req.Prompt)
}

// otherLiveRequest 执行一次真实会话并写回 JSON。三类前置条件缺失各自返回
// 明确 code，供面板给出对应中文提示（而不是笼统的失败）。
func otherLiveRequest(w http.ResponseWriter, slug, modelID, prompt string) {
	p := other.PlatformBySlug(slug)
	if p == nil {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "platform not found: " + slug, Data: map[string]any{"code": "no_platform"}})
		return
	}
	// 模型：显式指定则须已勾选，否则取第一个已勾选模型。
	bare := strings.TrimSpace(modelID)
	if bare != "" {
		if _, ok := other.ResolveSelected(p, bare); !ok {
			WriteAPI(w, http.StatusBadRequest, apiResponse{
				Error: "model not enabled on this platform: " + bare,
				Data:  map[string]any{"code": "no_model"},
			})
			return
		}
	} else if pm, ok := other.ProbeModel(p); ok {
		bare = pm.ID
	} else {
		WriteAPI(w, http.StatusBadRequest, apiResponse{
			Error: "no enabled model — tick models in the selector first",
			Data:  map[string]any{"code": "no_model"},
		})
		return
	}
	// 凭据：第一个已启用（参与路由）的 key。
	key := ""
	for i, k := range p.Keys {
		if p.RoutingEnabled(k) {
			key = k
			_ = i
			break
		}
	}
	if key == "" {
		WriteAPI(w, http.StatusBadRequest, apiResponse{
			Error: "no enabled credential — enable a key in the pool first",
			Data:  map[string]any{"code": "no_key"},
		})
		return
	}

	msg := strings.TrimSpace(prompt)
	if msg == "" {
		msg = "Reply with exactly: OK"
	}
	params := map[string]any{
		"model":      p.Prefix + ":" + bare,
		"messages":   []any{map[string]any{"role": "user", "content": msg}},
		"max_tokens": 256,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	ctx = other.WithPinKey(ctx, key)
	start := time.Now()
	resp, _, err := other.Chat(ctx, p, params, bare, false, "fill", otherBoundRoutable(p), otherExitFn(p))
	latency := time.Since(start).Milliseconds()

	result := map[string]any{
		"model": bare, "keyMask": other.MaskKey(key), "latencyMs": latency,
	}
	if err != nil {
		var he *other.HTTPError
		if errors.As(err, &he) {
			result["httpStatus"] = he.Status
			result["reason"] = fmt.Sprintf("API %d: %s", he.Status, he.Body)
		} else {
			result["reason"] = "upstream call failed: " + err.Error()
		}
		log.Printf("Other live request %s model=%s key=%s: failed: %v", p.Slug, bare, other.MaskKey(key), err)
		WriteAPI(w, http.StatusBadGateway, apiResponse{Success: false, Error: "upstream call failed", Data: result})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		result["httpStatus"] = resp.StatusCode
		result["reason"] = fmt.Sprintf("API %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
		WriteAPI(w, http.StatusBadGateway, apiResponse{Success: false, Error: "upstream call failed", Data: result})
		return
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Delta struct {
				Content string `json:"content"`
			} `json:"delta"`
		} `json:"choices"`
	}
	_ = json.Unmarshal(body, &parsed)
	text := ""
	if len(parsed.Choices) > 0 {
		text = parsed.Choices[0].Message.Content
		if text == "" {
			text = parsed.Choices[0].Delta.Content
		}
	}
	other.Uncool(p, key)
	result["reason"] = "ok"
	result["reply"] = strings.TrimSpace(text)
	log.Printf("Other live request %s model=%s key=%s: ok in %dms", p.Slug, bare, other.MaskKey(key), latency)
	WriteAPI(w, http.StatusOK, apiResponse{Success: true, Message: "ok", Data: result})
}
