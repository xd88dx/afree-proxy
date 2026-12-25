package gateway

// dispatch_table.go —— 前缀平台分发的单一登记表（R1，2026-12-04）。
//
// 背景：/v1/chat/completions 与 /v1/responses 各自有一串「前缀判断 →
// 工具改名 → 调该平台 handler」的分支。新增平台时若漏加分支，请求会
// 静默落到最后的 Cline 兜底（按裸名处理），表现是「模型明明在目录里，
// 请求却报 Cline 无凭据」——这类失败极难定位。
//
// 这里把「哪些平台由谁处理」收成两张表：
//   - prefixedChatHandlers：chat 端点的原生处理器（每平台一个 serve 函数）
//   - prefixedChatCallers ：responses/messages 端点的 chat 调用器适配
//
// handler 函数本身留在 gateway（它们是 HTTP 层实现，不应进 platform 契约），
// 但「覆盖关系」变成可枚举、可断言的数据。新增平台漏登记时
// TestDispatchTableCoversRegisteredPlatforms 直接红灯。
//
// 顺序无关：前缀互斥已由 platform.PrefixTable + TestPrefixTableIsDisjoint
// 证明，表内顺序只为可读性。
//
// 不在表里的三个平台是**结构不同**、不是遗漏：
//   - workbuddy：原生 anthropic/responses 方言，且必须在 combo 改写前后各判一次
//   - zen      ：routeModel 区分 free/paid（付费要 400 拒绝），不是纯前缀判定
//   - cline    ：兜底分支（裸名），带 StrictModelGate 与冷却闸

import (
	"net/http"
	"strings"

	"afree-proxy/internal/codearts"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// prefixedChatHandler 一个前缀平台在 chat 端点上的原生处理器。
type prefixedChatHandler struct {
	kind   string
	match  func(model string) bool
	handle func(w http.ResponseWriter, r *http.Request, params map[string]any)
}

// prefixedChatHandlers chat 端点的前缀平台处理器表。
var prefixedChatHandlers = []prefixedChatHandler{
	{
		kind:   platform.KindFreepi,
		match:  func(m string) bool { return strings.HasPrefix(m, freepi.ModelPrefix+":") },
		handle: handleFreepiChat,
	},
	{
		kind:   platform.KindTraework,
		match:  traework.IsPlatformModel,
		handle: handleTraeworkChat,
	},
	{
		kind:   platform.KindXhxwork,
		match:  xhxwork.IsPlatformModel,
		handle: handleXhxworkChat,
	},
	{
		kind:   platform.KindLoomy,
		match:  loomy.IsPlatformModel,
		handle: handleLoomyChat,
	},
	{
		kind:   platform.KindCodearts,
		match:  codearts.IsPlatformModel,
		handle: handleCodeartsChat,
	},
	{
		kind: platform.KindOther,
		match: func(m string) bool {
			p, _, ok := other.ResolvePrefix(m)
			return ok && p != nil
		},
		handle: handleOtherChat,
	},
}

// prefixedChatCaller responses/messages 端点的调用器适配表。
// caller 由各平台自己的 <pkg>Caller 构造（内部负责选号/出口/记账）。
type prefixedChatCaller struct {
	kind string
	make func(model string) (platformChatCall, bool)
}

var prefixedChatCallers = []prefixedChatCaller{
	{platform.KindTraework, traeworkCaller},
	{platform.KindXhxwork, xhxworkCaller},
	{platform.KindLoomy, loomyCaller},
	{platform.KindCodearts, codeartsCaller},
	{platform.KindFreepi, freepiCaller},
	{platform.KindOther, otherCaller},
}

// dispatchSpecialCased 结构不同、不走前缀表的分发路径（见文件头注释）。
// 覆盖测试据此区分「故意特殊」与「漏登记」。
var dispatchSpecialCased = map[string]string{
	platform.KindWorkBuddy: "原生 anthropic/responses 方言，combo 改写前后各判一次",
	platform.KindZen:       "routeModel 区分 free/paid，付费需 400 拒绝",
	platform.KindCline:     "裸名兜底，带 StrictModelGate 与冷却闸",
}
