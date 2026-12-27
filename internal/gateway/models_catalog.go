package gateway

// 模型目录聚合/normalize/served gate（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/cline"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/zen"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

func normalizeOpenAIResponse(obj map[string]any) map[string]any {
	out := make(map[string]any)
	for k, v := range obj {
		if k == "provider_metadata" || k == "proxy_metadata" {
			continue
		}
		out[k] = v
	}

	if choices, ok := out["choices"].([]any); ok {
		normalized := make([]any, 0, len(choices))
		for _, ch := range choices {
			if c, ok := ch.(map[string]any); ok {
				nc := make(map[string]any)
				for k, v := range c {
					if k == "provider_metadata" || k == "proxy_metadata" {
						continue
					}
					nc[k] = v
				}
				if msg, ok := nc["message"].(map[string]any); ok {
					nc["message"] = normalizeMessage(msg)
				}
				if delta, ok := nc["delta"].(map[string]any); ok {
					nd := make(map[string]any)
					for k, v := range delta {
						if k == "provider_metadata" || k == "proxy_metadata" {
							continue
						}
						nd[k] = v
					}
					if tc, ok := nd["tool_calls"].([]any); ok && len(tc) > 0 {
						if nd["content"] == nil {
							nd["content"] = ""
						}
					}
					nc["delta"] = nd
				}
				normalized = append(normalized, nc)
			} else {
				normalized = append(normalized, ch)
			}
		}
		out["choices"] = normalized
	}

	return out
}

func normalizeMessage(msg map[string]any) map[string]any {
	out := make(map[string]any)
	for k, v := range msg {
		if k == "provider_metadata" || k == "proxy_metadata" {
			continue
		}
		out[k] = v
	}
	if tc, ok := out["tool_calls"].([]any); ok && len(tc) > 0 {
		if out["content"] == nil {
			out["content"] = ""
		}
		// 非流式聚合路径的兜底修复：上游偶发损坏 arguments 在这里恢复；
		// 空串补 "{}"（严格客户端/上游不接受空 arguments）
		for _, t := range tc {
			if tm, ok := t.(map[string]any); ok {
				if fn, ok := tm["function"].(map[string]any); ok {
					if a, ok := fn["arguments"].(string); ok {
						fn["arguments"] = chatToolArguments(a)
					} else if fn["arguments"] == nil {
						fn["arguments"] = "{}"
					}
				}
			}
		}
	}
	if c, ok := out["content"].(string); ok {
		out["content"] = c
	}
	return out
}

func getNested(obj map[string]any, keys ...any) any {
	current := any(obj)
	for _, key := range keys {
		switch k := key.(type) {
		case string:
			if m, ok := current.(map[string]any); ok {
				current = m[k]
			} else {
				return nil
			}
		case int:
			// k 必须同时满足上下界：只判 k < len(arr) 时，负数下标会直接 panic
			//（数组越界），而本函数是"取不到就 nil"的宽容语义
			if arr, ok := current.([]any); ok && k >= 0 && k < len(arr) {
				current = arr[k]
			} else {
				return nil
			}
		default:
			return nil
		}
	}
	return current
}

// sortModelEntriesByID 按模型 id 升序稳定排序（/v1/models 段内恒序）。
func sortModelEntriesByID(list []map[string]any) {
	sort.SliceStable(list, func(i, j int) bool {
		a, _ := list[i]["id"].(string)
		b, _ := list[j]["id"].(string)
		return a < b
	})
}

// workbuddyModelEntries 返回 /v1/models 的 WorkBuddy 段条目，段内按 id 恒序。
//
// 段内原始顺序来自上游：cn 对话取 /v3/config 返回序（mergeModelInfos 纯拼接），
// 本地无排序保证——上游改序或 v3 探测降级到 enterprise-only 都会让输出漂移。
//
// 出图模型与页面同源过滤（2026-11-03 用户定「只对外路由各平台页列表可见的
// 模型」+ 同日追定「剔除按费率同源，不按模态一刀切」）：wkbd 页列表按「生效
// 倍率 ≤ 阈值」过滤且倍率缺失不透出（缺失 ≠ 免费），媒体生成模型上游目录不给
// credits 牌价，页面自然不显示。这里对 image_generation / video_generation 条目
// 套用与面板前端 wbRate/wbModelMatchesFilter 同构的倍率筛选（wbEntryRate + 阈值
// pool.model_rate_filter）——当前无牌价全部挡住（2026-11-03 生产实测
// /v1/models 曾比 wkbd 页多出 hunyuan-image-alpha/-edit、hy-image-3.5 三条），
// 将来上游给某个媒体生成模型发了牌价且 ≤ 阈值时会自动放行——afree 未挂
// /v1/videos（/v1/images 同未注册），届时放行即重新违反「列出来的必须调得通」，
// 须先挂载对应端点或改回硬排除。
// /v1/models 与请求闸（servedModelGate）同源，一处筛选两边同时收紧；vendor
// 的 /v1/images 端点在网关层未注册（生产实测 404），即使目录放行，专用出图
// 调用入口仍不存在。
//
// 对话条目按 id 稳定排序：前缀 wbcn:/wbgb: 的字典序天然让 cn 在 global 前，
// 与 vendor 原有域序一致。排序放在 afree 侧而非 vendor 目录
// （internal/workbuddy/），避免下次 sync_workbuddy 三方合并冲突。
func workbuddyModelEntries() []map[string]any {
	// 展示门控与请求入口闸同口径（platform_routability.go）：没有可用账号时
	// 整段不出目录。vendor 对话段由 AvailableUIDs 自然门控——在 app 层统一
	// 闸一次，顺带盖住对话缓存短暂 stale 的回放窗口。
	if workbuddy.WorkbuddySub == nil || !platformHasRoutableCredential(platWorkBuddy) {
		return nil
	}
	list := (workbuddy.WorkbuddySub).ModelList()
	chat := make([]map[string]any, 0, len(list))
	// 媒体生成单列条目（vendor generationModelEntries 产出：image_generation /
	// video_generation）与前端 wbModelMatchesFilter 同口径的费率筛选：倍率缺失/
	// 不可解析一律隐藏（缺失 ≠ 免费），生效倍率 ≤ 阈值（含等号，1e-9 容差）才
	// 放行。阈值分域（2026-11-07）：按条目 id 前缀取 CN/国际阈值。
	//
	// video_generation 2026-11-13 补接：vendor 的视频单列（「视频走
	// /v1/videos/generations」）晚于本筛选落地，app 层此前只认 image_generation
	// ——afree 未挂 /v1/videos，视频条目透出对话目录却没有任何可达端点
	//（2026-11-13 审计实测：kling-video-v3/minimax-video-h3 chat 探针上游 11103
	// 「Backend [maas] is not supported」，官方拒绝），违反「列出来的必须调得通」。
	// 目录与请求闸同源消费本函数，此处收紧两边同时生效；newapi 渠道映射里的
	// 同名目标随之 404，属预期（映射应删去这两条）。
	mediaEntry := func(m map[string]any) bool {
		isImage, _ := m["image_generation"].(bool)
		isVideo, _ := m["video_generation"].(bool)
		return isImage || isVideo
	}
	for _, m := range list {
		if mediaEntry(m) {
			id, _ := m["id"].(string)
			if rate, ok := wbEntryRate(m); !ok || rate > (workbuddy.WorkbuddySub).WorkbuddyRateThresholdFor(id)+1e-9 {
				continue
			}
		}
		chat = append(chat, m)
	}
	sortModelEntriesByID(chat)
	return chat
}

// wbEntryRate 把模型条目的倍率字段解析成数值，语义与面板前端 wbRate/wbNumber
// 同构（出图模型费率同源筛选的数据面）：
//   - promo 生效需 promo_factor 与 promo_credits 同时在场且 promo_credits 非
//     空串（前端 promoted 判据同款）；此时只看 promo_credits，解析失败即缺失
//     （不回落 credits，与前端一致）；
//   - 否则取 credits；
//   - 字段缺失/空串/剥掉装饰后无数字（"abc"/"NaN"/"Infinity"）一律 (0,false)。
func wbEntryRate(m map[string]any) (float64, bool) {
	pick := func(v any) (float64, bool) {
		switch x := v.(type) {
		case float64:
			return x, true
		case string:
			cleaned := strings.Map(func(r rune) rune {
				if (r >= '0' && r <= '9') || r == '.' || r == '-' {
					return r
				}
				return -1
			}, x)
			if !strings.ContainsAny(cleaned, "0123456789") {
				return 0, false
			}
			n, err := strconv.ParseFloat(cleaned, 64)
			if err != nil {
				return 0, false
			}
			return n, true
		}
		return 0, false
	}
	pf, hasPf := m["promo_factor"]
	pc, hasPc := m["promo_credits"]
	if hasPf && pf != nil && hasPc && pc != nil {
		if pc != "" {
			return pick(pc)
		}
		return 0, false
	}
	return pick(m["credits"])
}

// servedModelEntries 对外模型目录的单一口径：全平台聚合（cline/zen/wb/
// trae/other/combo 别名）减去平台封禁与模型黑名单，每条目经
// normalizeModelEntry 统一为基础 7 字段（2026-11-28 用户定；HandleModels
// 出口再补 context_length/max_output_tokens 兼容别名）。/v1/models
// 输出与请求路径的服务闸共用，保证「目录里能看到的才能请求到」严格一致。
func servedModelEntries() []map[string]any {
	// 注册表驱动聚合（2026-12-12 审计 P2-11）：按 platform.Default 注册序遍历
	// Catalog 描述符，各段 EntriesFn 已含平台专属门控；隐藏平台整段跳过且不
	// 触发拉取（零上游）。展示段序按产品口径（Cline → FreePI → OpenCode →
	// TraeWork → WorkBuddy → Other，2026-11-21 用户定）而非注册序——注册序只
	// 承载分发链语义，目录展示序单独钉死在此常量中，两者不互相牵引。
	// cline 段预热 ensureModelsFresh（冷缓存拉取）保留在取条目之前按 kind 判定。
	type seg struct{ kind string }
	segs := []seg{
		{platform.KindCline}, {platform.KindFreepi}, {platform.KindZen},
		{platform.KindTraework}, {platform.KindWorkBuddy}, {platform.KindXhxwork},
		{platform.KindLoomy}, {platform.KindCodearts}, {platform.KindOther},
	}
	var data []map[string]any
	for _, sg := range segs {
		if isPlatformHidden(sg.kind) {
			continue
		}
		c, ok := platform.Default.Lookup(sg.kind).(platform.Catalog)
		if !ok {
			continue
		}
		if sg.kind == platform.KindCline {
			ensureModelsFresh()
		}
		segEntries := c.ModelEntries()
		if sg.kind == platform.KindZen {
			nowMs := time.Now().UnixMilli()
			for _, e := range segEntries {
				e["created"] = nowMs
				if _, has := e["cost"]; !has {
					e["cost"] = "free"
				}
			}
		}
		data = append(data, segEntries...)
	}
	// combo 别名模型保持手工拼装：虚拟模型无描述符，展示门控同平台段。
	for _, c := range listCombos() {
		if !platformHasRoutableCredential(c.Platform) {
			continue
		}
		data = append(data, map[string]any{
			"id":      c.ID,
			"object":  "model",
			"created": c.CreatedAt.UnixMilli(),
			"status":  "active",
			"cost":    "free",
		})
	}
	return filterServedEntries(data)
}

// visibleModelEntries 目录可见性过滤：平台封禁 + 模型黑名单。保留 vendor 富字段。
func visibleModelEntries(data []map[string]any) []map[string]any {
	kept := data[:0]
	for _, m := range data {
		if id, _ := m["id"].(string); id != "" {
			if HiddenPlatformOf(id) != "" {
				continue
			}
			if BannedPlatformOf(id) != "" {
				continue
			}
			if IsModelBlacklisted(id) {
				continue
			}
		}
		kept = append(kept, m)
	}
	return kept
}

// filterServedEntries /v1/models 出口：可见性过滤 + 条目归一化（对外 7 字段契约）。
func filterServedEntries(data []map[string]any) []map[string]any {
	nowMs := time.Now().UnixMilli()
	kept := visibleModelEntries(data)
	for i := range kept {
		kept[i] = normalizeModelEntry(kept[i], nowMs)
	}
	return kept
}

// PlatformModelEntries 单平台段目录（面板模型区端点用）：只计算该平台，避免为
// 一次面板请求聚合全部平台（Cline 同步/各平台动态拉取）。可见性口径与
// /v1/models 一致，但**不做 7 字段归一化**——面板要展示倍率/上下文/思考档，
// 与 WorkBuddy 目录同信息密度（2026-12-02）。
// platformCatalogEntriesFor 按 kind 取注册表目录条目（单平台目录唯一出口，
// 2026-12-12 审计 P2-11）：未注册/无目录能力返回 nil；kind 为空同样 nil。
// other 子平台复合键（other:<slug>）同样可查（描述符 EntriesFn 已按 slug 展开）。
func platformCatalogEntriesFor(kind string) []map[string]any {
	if kind == "" {
		return nil
	}
	if c, ok := platform.Default.Lookup(kind).(platform.Catalog); ok {
		return c.ModelEntries()
	}
	return nil
}

func PlatformModelEntries(kind string) []map[string]any {
	// 备用实例上独享平台按「未接入」处理：面板单平台目录也不返回。
	if isPlatformHidden(kind) {
		return nil
	}
	// 单平台目录走注册表 EntriesFn（2026-12-12 审计 P2-11）：此前 switch 只认
	// misakano 三平台、其余恒 nil，与注册表 EntriesFn（8 平台全有）双轨。
	// EntriesFn 已在各描述符内完成平台专属门控（白名单/开关），此处只叠加
	// 通用可见性过滤（封禁/黑名单/独享），与全量目录口径一致。
	data := platformCatalogEntriesFor(kind)
	if data == nil {
		return nil
	}
	return visibleModelEntries(data)
}

// normalizeModelEntry /v1/models 条目归一化（2026-11-28 用户定）：全平台统一
// 基础 7 字段（id/object/created/status/cost/context/output），缺失置 nil
// 不给假信息；数值 0 视为未知（与 vendor 侧「上游未下发 0」同语义）。
// 平台特有富元数据（name/tags/requiresStream/realm/multiplier 等）不再出现在
// 对外目录——管理端点（/admin/api/models、ModelEntriesDetailed）保持原样，
// 面板消费不受影响。各段字段名映射：cline/wb 用 context_length /
// max_output_tokens，trae 用 context_window / max_tokens，zen 原生
// context/output。旧实现逐段 delete(owned_by/source) 的收口职责由本函数
// 重构 map 一并承担。
func normalizeModelEntry(m map[string]any, nowMs int64) map[string]any {
	id, _ := m["id"].(string)
	obj, _ := m["object"].(string)
	if obj == "" {
		obj = "model"
	}
	created := entryInt64(m["created"])
	if created == 0 {
		created = nowMs
	}
	status, _ := m["status"].(string)
	if status == "" {
		status = "active"
	}
	out := map[string]any{
		"id":      id,
		"object":  obj,
		"created": created,
		"status":  status,
		"cost":    entryString(m["cost"]),
		"context": entryPositiveNumber(m, "context", "context_length", "context_window"),
		"output":  entryPositiveNumber(m, "output", "max_output_tokens", "max_tokens"),
	}
	// 图像模型标注生图端点（2026-12-27 loomy）：有标注才透出，
	// 对话模型不带此字段，7 字段口径不变。
	if ep, ok := m["endpoint"].(string); ok && ep != "" {
		out["endpoint"] = ep
	}
	return out
}

// entryInt64 / entryString / entryPositiveNumber：归一化的容错取值助手。
// vendor/本仓各段对同名键的类型不一（int / int64 / float64 / string），统一
// 在这里折算；缺失/空串/非正数一律回落零值语义（nil / 0）。
func entryInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	}
	return 0
}

func entryString(v any) any {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return nil
}

func entryPositiveNumber(m map[string]any, keys ...string) any {
	for _, k := range keys {
		switch x := m[k].(type) {
		case int:
			if x > 0 {
				return x
			}
		case int64:
			if x > 0 {
				return x
			}
		case float64:
			if x > 0 {
				return x
			}
		}
	}
	return nil
}

// gateRefreshMinInterval / gateRefreshLast 见 cline.StrictModelGate（models.go）：
// 目录闪断空窗（zen 目录分钟级同步、prune 后秒回）里的请求不应误拒，
// 节流地强制刷新两份缓存再重查，30 秒窗口内多个未命中只真实刷新一次。

// servedModelGate 请求路径的模型服务闸（2026-10-31 用户定，三入口统一收口）：
//   - 已拉黑模型直接拒（此前拉黑只摘目录不拦请求，重复请求仍打上游）；
//   - 不在对外目录的模型直接拒 —— 与 /v1/models 严格同口径（x/y 平台各自
//     只服务自己目录里的模型，网关整体提供并集；客户端拼错/编造的模型名
//     不再透传上游乱猜）。
//
// 空 model 放行：由既有入口校验（三端点 model 必填 400）负责错误语义。
// 返回 (httpStatus, message)；status 0 = 放行。
func servedModelGate(model string) (int, string) {
	model = strings.TrimSpace(model)
	if model == "" {
		return 0, ""
	}
	// 模型拉黑拒请求：ALLOW_BANNED=true 时跳过（封禁退化为仅目录摘除，
	// 请求照常路由——调试/灰度开关）。被拉黑模型同时被摘出目录，"不在目录"
	// 的兜底拒也会拦它，所以放行必须在 modelIsServed 之前短路。
	if banned := IsModelBlacklisted(model); banned && AllowBanned() {
		return 0, ""
	} else if banned {
		return http.StatusNotFound, "model " + model + " is banned and no longer served by this gateway" +
			" (see the Banned models table in the admin panel)"
	}
	// 平台封禁把整段目录摘掉（servedModelEntries 过滤），modelIsServed 会
	// 因"不在目录"连带拒掉被封禁平台的全部模型——ALLOW_BANNED=true 时这层
	// 连带也放行（该平台的模型 ID 仍可路由），否则开关对平台封禁无效。
	if AllowBanned() && BannedPlatformOf(model) != "" {
		return 0, ""
	}
	if modelIsServed(model) {
		return 0, ""
	}
	// 未命中不立即拒绝：目录按分钟刷新且上游存在闪断空窗（2026-09-27 实测
	// zen 目录 prune 后秒回），请求可能恰好落进空窗。节流地强制同步再重查，
	// 仍找不到才拒——真不存在的模型会在这里被拦住，不再透传上游。
	if cline.ThrottledCatalogRefresh("served gate") {
		if modelIsServed(model) {
			return 0, ""
		}
	}
	// freepi 路由白名单（2026-11-24 用户定 400）：目录内但未勾选的模型区别于
	// "编造/已删模型"的 404——白名单是运营选择而非不存在。非白名单模型已从
	// /v1/models 摘除，必然穿过 modelIsServed 落到这里。
	if bare, ok := freepi.StripPrefix(model); ok {
		bare = strings.TrimSpace(bare)
		if bare != "" {
			if _, inCat := freepi.ResolveModel(bare); inCat && !freepi.Get().ModelRouted(bare) {
				return http.StatusBadRequest, "model " + model + " is not routed — tick it in the FreePI model " +
					"catalog (unchecked models are not served while any tick exists)"
			}
		}
	}
	return http.StatusNotFound, "model " + model + " is not served by this gateway (see /v1/models for the model list)"
}

// modelIsServed 模型是否在对外目录（/v1/models 同口径）。对外 ID 天然带
// 平台前缀（cline: opcd: wbcn: wbgb: twcn:/twgb: stxhx: loomy: freepi:，外加
// 运营自定义的 Other 子平台前缀、combo 别名；2026-11-28 前缀硬切，旧 zen:/
// cline-free/ 不在目录即拒；2026-11-30 TraeWork 换线，旧 tacn:/tagb: 同口径移除），
// 请求侧精确匹配即可（2026-10-31 用户定：不做裸名拼写兼容，
// 不在 models api 输出里的形态一律拒）。
//
// 性能（2026-12-13，收尾 12-07 §九建议1）：不再每请求全平台聚合后线性扫。
// 先按路由归属定平台，只查该平台一段（PlatformModelEntries 与全量共用
// EntriesFn+visible 过滤，口径不变）；combo 别名额外查别名表；裸名归
// Cline、未知前缀/other 动态前缀回落全量（other 子平台靠运行时前缀表，
// 不能静态短路）。cline 段保留 ensureModelsFresh 预热（冷缓存拉取语义）。
func modelIsServed(model string) bool {
	model = strings.TrimSpace(model)
	if model == "" {
		return true
	}
	if servedInPlatformSegment(model) {
		return true
	}
	// combo 别名只在别名表里，不在任一平台段的 EntriesFn 结果中：
	// 全量口径里其可见性 = 平台可路由，路由归属平台即声明平台。
	if c := resolveCombo(model); c != nil && platformHasRoutableCredential(c.Platform) {
		// 别名本身还要过通用可见性（封禁/黑名单在闸前已判，这里只问在册）。
		return HiddenPlatformOf(model) == "" && BannedPlatformOf(model) == "" && !IsModelBlacklisted(model)
	}
	return false
}

// servedInPlatformSegment 按路由归属平台只查一段目录；归属为空（未知/
// 动态 other 前缀）返回 false 由上层全量兜底判定。
func servedInPlatformSegment(model string) bool {
	kind := ModelRoutePlatformKey(model)
	if kind == "" {
		// 无法静态归属（未知前缀/空）：全量同口径兜底，保证不漏 other 动态前缀。
		for _, m := range servedModelEntries() {
			if id, _ := m["id"].(string); id == model {
				return true
			}
		}
		return false
	}
	if isPlatformHidden(kind) {
		return false
	}
	if kind == platform.KindCline {
		ensureModelsFresh()
	}
	for _, m := range visibleModelEntries(platformCatalogEntriesFor(kind)) {
		if id, _ := m["id"].(string); id == model {
			return true
		}
	}
	// zen 目录裁剪宽限期：条目已移出 live 列表但仍在 ZenPruneGrace 内，
	// 请求入口必须与解析侧同口径放行（见 ZenPruneGrace 注释）。
	if kind == platform.KindZen && zen.ZenModelInGrace(strings.TrimPrefix(model, zen.ZenModelPrefix)) {
		return true
	}
	return false
}

// classifyReqRoute 请求日志路由归类（reqlog.RouteClassifier 的装配根实现）：
// 分发判定属网关职责，reqlog 只消费归类结果。route 是统计桶（日志 Route 列
// 展示 labelRoute）。Other 子平台各自带自定义前缀：统计仍归 other 桶（面板
// Other 卡片是一张总卡），但日志展示用子平台前缀本身。
