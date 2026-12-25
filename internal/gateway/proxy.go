package gateway

// 网关入口：路由归类/API key 鉴权/三端点 handler（2026-12-24 上帝文件拆分后保留段）。

import (
	"afree-proxy/internal/cline"
	"afree-proxy/internal/codearts"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/reqlog"
	"afree-proxy/internal/toolrename"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/xhxwork"
	"afree-proxy/internal/zen"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

func classifyReqRoute(r *http.Request, model string) (route, labelRoute string) {
	route, labelRoute = "unclassified", ""
	otherPlatform, _, otherHit := other.ResolvePrefix(model)
	switch {
	case strings.HasPrefix(r.URL.Path, "/admin") || strings.Contains(r.URL.Path, "health"):
		route = "admin"
	case strings.HasPrefix(model, zen.ZenModelPrefix) || strings.HasPrefix(model, "opencode/") || strings.HasPrefix(model, "zen/"):
		route = "zen"
	case shouldServeWorkBuddy(model):
		route = "workbuddy"
	case strings.HasPrefix(model, freepi.ModelPrefix+":"):
		route = "freepi"
	case traework.IsPlatformModel(model):
		route = "traework"
	case xhxwork.IsPlatformModel(model):
		route = "xhxwork"
	case loomy.IsPlatformModel(model):
		route = "loomy"
	case codearts.IsPlatformModel(model):
		route = "codearts"
	case otherHit:
		route = "other"
		labelRoute = otherPlatform.Prefix
	case model != "":
		route = "cline"
	case strings.Contains(r.URL.Path, "models"):
		route = "meta"
	}
	if labelRoute == "" {
		labelRoute = route
	}
	return route, labelRoute
}

// ============ /v1 端点导出面（装配根注册用）============

// RequestAPIKeyHeader 从请求头提取网关 API key（x-api-key 优先，其次
// Authorization: Bearer 大小写不敏感）。P1-3 预检与正鉴权共用同一提取口径。
func RequestAPIKeyHeader(r *http.Request) string {
	key := r.Header.Get("x-api-key")
	if key == "" {
		if b := r.Header.Get("Authorization"); len(b) > 7 && strings.EqualFold(b[:7], "Bearer ") {
			key = b[7:]
		}
	}
	return key
}

// APIKeyValid header-only 鉴权判定（不读请求体）：API_KEY env 优先，其次
// 动态 key 列表；列表为空放行（本地模式）。P1-3 鉴权预检复用本判定——
// 预检只是「是否值得读满 body」的门，正鉴权仍由 APIKeyAuth 在内层执行并
// 回 401，预检不通过时中间件跳过 ReadAll 直接放行内层回 401。
func APIKeyValid(r *http.Request) bool {
	key := RequestAPIKeyHeader(r)
	if envKey := APIKeyEnv(); envKey != "" {
		return kit.SecretEqual(key, envKey)
	}
	keys := poolKeysSnapshot()
	if len(keys) == 0 {
		return true
	}
	for _, k := range keys {
		if k == "" {
			// 空 key 条目视同未配置，绝不能匹配空 Authorization。
			continue
		}
		if kit.SecretEqual(key, k) {
			return true
		}
	}
	return false
}

// APIKeyAuth /v1 三端点共享的 API key 鉴权中间件。
func APIKeyAuth(next http.HandlerFunc) http.HandlerFunc {
	return CORSHandler(func(w http.ResponseWriter, r *http.Request) {
		// 会话粘性（2026-11-25）：显式会话 ID 注入 ctx，供 freepi.Chat 把同一
		// 对话锁定在同一把 key（避免同 messages 换 Bearer 触发上游风控）。
		// 三条 /v1 路径（chat/responses/messages）统一经此中间件，无需逐入口改。
		sid := r.Header.Get("x-freepi-session")
		if sid == "" {
			sid = r.Header.Get("x-opencode-session")
		}
		if sid = strings.TrimSpace(sid); sid != "" {
			r = r.WithContext(freepi.WithStickySession(r.Context(), sid))
		}
		key := r.Header.Get("x-api-key")
		if key == "" {
			// RFC 7235: "Bearer" 前缀大小写不敏感（客户端可能发 "bearer"）。
			if b := r.Header.Get("Authorization"); len(b) > 7 && strings.EqualFold(b[:7], "Bearer ") {
				key = b[7:]
			}
		}

		// API_KEY 环境变量优先：设置后它是 /v1 唯一有效凭证（无状态部署模式）
		if envKey := APIKeyEnv(); envKey != "" {
			if !kit.SecretEqual(key, envKey) {
				writeAPIError(w, http.StatusUnauthorized, "invalid API key (server requires the API_KEY env value)", "auth_error")
				return
			}
			next(w, r)
			return
		}

		// 未设置 API_KEY：沿用管理面板生成的动态 key 列表；列表为空则放行（本地模式）
		keys := poolKeysSnapshot()
		if len(keys) == 0 {
			next(w, r)
			return
		}

		valid := false
		for _, k := range keys {
			if kit.SecretEqual(key, k) {
				valid = true
				break
			}
		}

		if !valid {
			writeAPIError(w, http.StatusUnauthorized, "invalid API key. Generate one at /admin/ or set x-api-key header", "auth_error")
			return
		}
		next(w, r)
	})
}

// HandleModels /v1/models 输出（servedModelEntries + 兼容别名补齐）。
func HandleModels(w http.ResponseWriter, r *http.Request) {
	data := servedModelEntries()
	if data == nil {
		// OpenAI 兼容口径：空目录必须是 [] 而非 null，客户端普遍直接
		// 迭代 data，null 会让其崩溃（新装未加任何凭据时必现）。
		data = []map[string]any{}
	}
	// servedModelEntries 已把每条目收口为基础 7 字段（id/object/created/
	// status/cost/context/output，见 normalizeModelEntry）。这里再补一对
	// 兼容别名：context_length / max_output_tokens（业内聚合器惯例命名，
	// newapi 渠道映射与 IDE 客户端在读这两个名）。来源字段名不一的归一
	// 已在 normalizeModelEntry 完成（cline/wb 的 *_length、trae 的
	// context_window、zen 的 context/output 各自映射）。零值不透出——
	// 与 vendor 侧「不透出假 131072」同哲学；上游无数据不编造。
	//（2026-12-07 审计 #10：原注释描述的重构前透传行为已不存在。）
	for _, m := range data {
		normalizeModelEntryFields(m)
	}
	writeJSON(w, http.StatusOK, map[string]any{"object": "list", "data": data})
}

// HandleChat /v1/chat/completions 分发链。
func HandleChat(w http.ResponseWriter, r *http.Request) {
	r = r.WithContext(kit.WithAttemptBudget(r.Context()))
	// G3 终局：任一分发返回前冲刷外层还原出口扣留字节（finishRestoreWriter
	// 对非还原出口 no-op）；包装在各平台分支内完成，defer 统一收尾。
	defer func() { FinishRestoreWriter(w) }()
	if r.Method != "POST" {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed", "invalid_request_error")
		return
	}

	body, err := reqlog.ReadBodyBounded(r.Body)
	if err != nil {
		if errors.Is(err, reqlog.ErrBodyTooLarge) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, err.Error(), "invalid_request_error")
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error(), "parse_error")
		return
	}

	var params map[string]any
	if err := json.Unmarshal(body, &params); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error(), "parse_error")
		return
	}

	isStream, _ := params["stream"].(bool)
	toolCount := 0
	if tools, ok := params["tools"].([]any); ok {
		toolCount = len(tools)
	}
	// 复用共享提取器（嵌套+扁平兜底，2026-12-11 审计 G7）：此前内联只认
	// function.name，扁平形态文本层零包装。
	toolNames := toolNamesOfChat(params)
	model, _ := params["model"].(string)
	log.Printf("  client: stream=%v tools=%d model=%s", isStream, toolCount, model)
	// 无 model 请求一律 400：现代客户端 model 必填，静默兜底只会掩盖
	// 调用方配置错误（fail-closed）
	if strings.TrimSpace(model) == "" {
		writeAPIError(w, http.StatusBadRequest, "model is required", "invalid_request_error")
		return
	}

	// 网关层文本工具调用兜底（internal/textcall，2026-11-07）：请求带 tools
	// 时包一层响应改写器——所有引擎（wbcn/trae/zen/...）的
	// 响应出口统一在此把模型模仿历史编码格式输出的 `[调用工具 ...]` 转回
	// 结构化 tool_calls。trae 引擎内部已有同样一层（vendored
	// trae2api/server/textcall.go），转过的流到这里无文本可转、自然空转；
	// 本层兜住其余全部引擎。无 tools 请求不包装，零开销。
	// 假名范围与出站改名同源（2026-12-11 审计 G1）：zen 传域包候选映射
	// （排除 gate），其余平台按路由键现算 Build；两者都只认真正发出的假名。
	if len(toolNames) > 0 {
		var ren *toolrename.Mapping
		if toolRenameKind(ModelRoutePlatformKey(model)) == toolrename.KindZen {
			ren = toolrename.Build(toolrename.KindZen, zen.ZenRenameCandidates(params))
		} else {
			ren = toolrename.Build(toolRenameKind(ModelRoutePlatformKey(model)), toolNames)
		}
		w = newTextCallGateway(w, toolNames, model, ren)
	}

	// WorkBuddy 路由：只接管源项目定义的 realm 前缀（cn:/global:），
	// 裸模型名仍走现有 Cline/OpenCode 目录，避免静默改路由。
	if shouldServeWorkBuddy(model) {
		// 工具改名二期：改写 params 后重序列化（wb 引擎从该 JSON 构建出站）。
		if m := toolrename.Build(toolrename.KindWorkbuddy, toolNames); m != nil {
			toolrename.RewriteChatForm(params, m)
			w = toolrename.NewRestoreWriter(w, m)
			if b2, err2 := json.Marshal(params); err2 == nil {
				body = b2
			}
		}
		stream, _ := params["stream"].(bool)
		if stream && StreamBuffered() {
			serveWorkBuddyChatBuffered(w, r, params, body, (workbuddy.WorkbuddySub).ServeWorkBuddyChat)
			return
		}
		(workbuddy.WorkbuddySub).ServeWorkBuddyChat(w, r, body)
		return
	}

	// combo 别名模型：改写为平台上游真实模型后按平台路由;
	// combo 可声明 useProxies 让该别名走出口代理池
	useProxies := clineProxiesEnabled()
	if c := resolveCombo(model); c != nil {
		log.Printf("  combo %q -> %s model %q (useProxies=%v)", model, c.Platform, c.Target, c.UseProxies)
		params["model"] = c.Target
		model = c.Target
		if c.UseProxies {
			useProxies = true
		}
	}
	if shouldServeWorkBuddy(model) {
		// 工具改名二期：同上，combo 改写 model 后的 wb 分支。
		if m := toolrename.Build(toolrename.KindWorkbuddy, toolNames); m != nil {
			toolrename.RewriteChatForm(params, m)
			w = toolrename.NewRestoreWriter(w, m)
		}
		rewritten, err := json.Marshal(params)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, err.Error(), "api_error")
			return
		}
		stream, _ := params["stream"].(bool)
		if stream && StreamBuffered() {
			serveWorkBuddyChatBuffered(w, r, params, rewritten, (workbuddy.WorkbuddySub).ServeWorkBuddyChat)
			return
		}
		(workbuddy.WorkbuddySub).ServeWorkBuddyChat(w, r, rewritten)
		return
	}

	// 前缀平台（freepi/traework/xhxwork/loomy/other）：分发按登记表遍历
	// （R1，见 dispatch_table.go）。新增平台加一行即可，漏加由
	// TestDispatchTableCoversRegisteredPlatforms 红灯。
	for _, ph := range prefixedChatHandlers {
		if !ph.match(model) {
			continue
		}
		w = toolRenameApplyChat(ph.kind, params, w)
		ph.handle(w, r, params)
		return
	}

	// Override system prompt from override.md for OpenAI format
	applyOverride(params)

	// zen 免费模型路由
	if route := routeModel(model); route == "zen" {
		// zen 的改写在域包出站 body 处，这里只包还原出口。
		if m := toolrename.Build(toolrename.KindZen, zen.ZenRenameCandidates(params)); m != nil {
			w = toolrename.NewRestoreWriter(w, m)
		}
		handleZenChat(w, r, params)
		return
	} else if route == "reject" {
		writeAPIError(w, http.StatusBadRequest, fmt.Sprintf("model %q is a paid zen model; only free zen models are proxied", model), "invalid_request_error")
		return
	}

	// 走到这说明是 cline 路由：未知模型名显式拒绝，而不是静默替换成默认模型
	if msg := cline.StrictModelGate(model); msg != "" {
		writeAPIError(w, http.StatusBadRequest, msg, "invalid_request_error")
		return
	}

	// 冷却中的模型显式 503（上游 2026-11-08 自愈修复的本地落地）：列表里
	// 藏掉不够——IDE 把模型名钉在配置里从不看 /v1/models，继续路由会让
	// 每次失败把冷却无限续期。宁弃请求不撞已知坏模型。
	if clineModelCooling(model) {
		writeAPIError(w, http.StatusServiceUnavailable, "model "+model+" is temporarily cooling down after repeated failures, retry later", "temporarily_unavailable")
		return
	}

	upstreamStream := isStream
	if !isStream {
		model := cline.NormalizeRequestModel(model)
		if cline.UpstreamNeedsStream(model) {
			upstreamStream = true
			// 我们替客户端开了流式：补 include_usage，否则聚合后 usage 缺失
			withStreamUsage(params)
			log.Printf("  model %s requires stream: forcing upstream stream, will aggregate", model)
		}
	}

	// cline 出站工具改名（方案二一期）：在严格门/冷却闸之后、池检查之前——
	// 这些闸不依赖工具名。BuildUpstreamBody 从 params 拷贝工具，改写随行。
	w = toolRenameApplyChat(toolrename.KindCline, params, w)

	// cline 路由需要账号池；zen 免费模型不需要账号池，
	// 因此该检查放在路由之后而不是函数开头
	if poolAccountCount() == 0 {
		writeAPIError(w, http.StatusUnauthorized, "No accounts in pool. Run with --add-account or add via /admin/.", "auth_error")
		return
	}

	// 客户端要流式：走"缓冲+中断重试"路径（上游断流对客户端不可见，
	// 杜绝下游把截断流当正常结束的"伪完成"）。必须放在 cline.CallAutoStream
	// 之前——每次重试都要重新调它。非流式路径保持原样。
	if isStream {
		handleClineStreamBuffered(w, r, params, useProxies)
		return
	}

	resp, acc, streamed, err := cline.CallAutoStream(r.Context(), params, upstreamStream, useProxies)
	if err != nil {
		log.Printf("  api error: %v", err)
		writeUpstreamAPIError(w, model, err, upstreamErrorStatus(err, http.StatusInternalServerError))
		return
	}
	defer resp.Body.Close()

	// 当场改流式重试过：上游那份是 SSE，即便客户端要的是非流式也要走聚合
	upstreamStream = upstreamStream || streamed

	usageFn := cline.AccountUsageFn(acc, params)

	if upstreamStream {
		// 传真实模型名给自愈记账：上游 0 字节即报错时帧里没有 model，
		// 只能靠这里。用 cline.NormalizeRequestModel 保证与实际调用的名字一致。
		out, err := collectStreamResponse(resp, cline.NormalizeRequestModel(model))
		if err != nil {
			// collectStreamResponse 内部已经按帧内 model（拿不到时用我们传的
			// hint）记过失败了。这里**不能**再记一次：两条路径在"帧内 model
			// 等于请求 model"这个最常见的形态下同时命中，FailStreak 一次失败
			// 就 +2，阈值 3 实际两次就触发。
			writeUpstreamAPIError(w, model, err, http.StatusInternalServerError)
			return
		}
		// 流聚合成功 = 这个模型真的能干活，此时才清失败计数。
		// 用响应里自报的 model 记账，不要用 cline.NormalizeRequestModel：
		// 它对未知 id 原样透传（不保证是实际服务的模型），等于拿 A 的成功
		// 去清 B 的失败计数（真模型 streak 不变，而健康模型被莫名"复活"）。
		cline.RecordModelSuccess(servedModelOf(out, model))
		if usageFn != nil {
			u, _ := out["usage"].(map[string]any)
			usageFn(u)
		}
		out = normalizeOpenAIResponse(out)
		truncateAtStopSequences(out, stopSequencesFrom(params))
		contentStr, _ := getNested(out, "choices", 0, "message", "content").(string)
		finishReason := getNested(out, "choices", 0, "finish_reason")
		log.Printf("  nonstream (aggregated): model=%v content_len=%d finish=%v",
			out["model"], len(contentStr), finishReason)
		// 坏 tool_call 闸（2026-11-27 审计 G3）：聚合分支此前无闸，写 200 前补上。
		if bad := guardBadToolCallsChat(out, params, nil); bad != "" {
			log.Printf("  nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
			writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
			return
		}
		writeJSON(w, http.StatusOK, out)
		return
	}

	// 纯非流式上游（cline 直返 JSON）：d8fbb8f1 出包重构丢失了本尾行，导致该
	// 分支无任何写出、Go http 层回隐式 200 空响应体（2026-11-27 审计 G1）。
	// 补回写出（写前过坏 tool_call 闸）。
	finishClineChatNonStream(w, resp, params, usageFn)
}

// finishClineChatNonStream cline 纯非流式收尾：读上游 JSON → 坏 tool_call 闸 →
// 既有 usage 记账/stop 截断/写出。抽函数供 G1 回归测试（2026-11-27）。
func finishClineChatNonStream(w http.ResponseWriter, resp *http.Response, params map[string]any, usageFn func(map[string]any)) {
	rawBody, rerr := readBodyBounded(resp.Body, sseBufferLimit)
	if rerr != nil {
		m, _ := params["model"].(string)
		writeUpstreamAPIError(w, m, rerr, http.StatusInternalServerError)
		return
	}
	var chatObj map[string]any
	if jerr := json.Unmarshal(rawBody, &chatObj); jerr == nil && chatObj != nil {
		out := chatObj
		if data, ok := chatObj["data"].(map[string]any); ok {
			out = data
		}
		if bad := guardBadToolCallsChat(out, params, nil); bad != "" {
			log.Printf("  nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
			writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
			return
		}
	}
	handleNonStreamResponseWithUsage(w, &http.Response{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       io.NopCloser(bytes.NewReader(rawBody)),
	}, usageFn, stopSequencesFrom(params))
}

// HandleAnthropic /v1/messages。
func HandleAnthropic(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed", "invalid_request_error")
		return
	}
	handleAnthropicMessages(w, r)
}
