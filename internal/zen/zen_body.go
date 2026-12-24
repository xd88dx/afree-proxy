package zen

// zen 上游请求体构造与 gate 工具（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"os"
	"strings"
)

// ============ zen 上游调用 ============

// ZenGateToolSpecs 免费层两个端点必须携带的 opencode 工具集（工具名与官方
// CLI 一致）。校验规则 2026-10-15 在新 inference 后端重新实测：缺工具 →
// 403；工具在但 parameters 为空 schema → 403；描述文本、tool_choice、UA
// 均不参与校验。注入的定义（描述+schema）统一取 zen_gate_tools.go 的官方
// CLI 2.1.4 原文（2026-10-26 认证抓包），本表只保留名字与精简描述作兜底/名录用途。
// v2 与 v1 的区别：bash/task/todowrite 被移除，新增 question/subagent/
// execute，顺序为 CLI 发送顺序。单一来源：改名/增删必须同时满足两个
// 端点的校验，只改这里。
var ZenGateToolSpecs = []struct{ name, desc string }{
	{"edit", "Edit a file"},
	{"glob", "Find files by glob pattern"},
	{"grep", "Search file contents"},
	{"question", "Ask the user a question"},
	{"read", "Read a file"},
	{"shell", "Execute a shell command"},
	{"skill", "Load a skill"},
	{"subagent", "Run a subagent"},
	{"webfetch", "Fetch a web page"},
	{"websearch", "Search the web"},
	{"write", "Write a file"},
	{"execute", "Run JavaScript in a confined Code Mode runtime"},
}

// ZenToolChoiceAutoOnly 个别免费模型只接受 tool_choice:"auto"（2026-11-05
// 实测 crouton-alpha-free 400 拒 none/required）。恒 none 的 gate 过闸策略
// 对它们降级为 auto。命中判据用模型 ID 精确匹配（含别名解析前后的形态）。
func ZenToolChoiceAutoOnly(reqModel string) bool {
	m, ok := ResolveZenModel(reqModel)
	if !ok {
		return false
	}
	switch m.ID {
	case "crouton-alpha-free":
		return true
	}
	return false
}

// ZenGateTools chat 端点形态：tools[].{type,function:{name,description,parameters}}。
// 返回 []any 与客户端解码出来的 tools 同型（下游要拼接两者）。
// parameters 必须是官方真实 schema（空 schema 会被新后端 403，见
// zen_gate_tools.go）；嵌入定义缺失时才退回精简描述+空 schema 兜底。
func ZenGateTools() []any {
	defs := ZenGateToolDefs()
	out := make([]any, 0, len(ZenGateToolSpecs))
	if len(defs) > 0 {
		for _, d := range defs {
			out = append(out, map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        d.Name,
					"description": d.Description,
					"parameters":  d.ParametersChat,
					// CLI 2.1.4 抓包：12 个 gate 工具的 function 里都带
					// "strict": false。responses 路径一直有该字段
					// （ZenMergeResponsesTools），chat 路径漏了——同一份工具集
					// 在两条路径上形态不一致，补齐。语义上 strict 缺省即 false，
					// 这里是形态对齐而非行为改变。
					"strict": false,
				},
			})
		}
		return out
	}
	for _, s := range ZenGateToolSpecs {
		out = append(out, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        s.name,
				"description": s.desc,
				"parameters":  ZenEmptySchema(),
				"strict":      false,
			},
		})
	}
	return out
}

// BuildZenBody 构造 zen 请求体:只带 OpenAI 兼容字段,改写模型为 zen ID
func BuildZenBody(params map[string]any, stream bool) map[string]any {
	body := map[string]any{}
	for _, key := range Host.PassThroughKeys {
		if val, ok := params[key]; ok {
			body[key] = val
		}
	}
	for _, key := range []string{"model", "messages", "max_tokens", "max_completion_tokens", "stream"} {
		if val, ok := params[key]; ok {
			body[key] = val
		}
	}
	if stream {
		body["stream"] = true
		// CLI 2.1.4 在 chat 路径恒发 {"include_usage":true}（2026-10-30 抓包）。
		// 上游只有收到该字段才会在 SSE 末尾补一帧纯 usage 块——不发的话网关的
		// 流式 token 统计恒为 0（onUsage 从来收不到数据）。这一帧不带 choices，
		// 客户端的 OpenAI 解析器会忽略它，形态安全。
		//
		// 在客户端给的对象上合并而不是整体替换：客户端若传了别的
		// stream_options 子键，不该因为网关要统计就丢掉。客户端显式写
		// include_usage:false 时仍改为 true —— 网关需要该帧做统计，而下发时
		// 会按客户端的原始意愿吞掉它（见 clientWantsStreamUsage）。
		so := map[string]any{"include_usage": true}
		if cs, ok := params["stream_options"].(map[string]any); ok {
			for k, v := range cs {
				if k != "include_usage" {
					so[k] = v
				}
			}
		}
		body["stream_options"] = so
	} else {
		// 非流式路径不该带上流式专有字段（Host.PassThroughKeys 会原样搬过来）。
		delete(body, "stream_options")
	}
	if model, ok := params["model"].(string); ok {
		if m, ok := ResolveZenModel(model); ok {
			body["model"] = m.ID
			// 输出上限默认值：CLI 2.1.4 对 big-pickle 发 max_completion_tokens
			// =32000，正是目录里该模型的 limit.output（2026-10-30 抓包 + 目录
			// 核对一致）。网关此前完全不发该字段——上游用自己更大的缺省值，
			// 与真实客户端形态不同。客户端显式给了就尊重客户端的值。
			if _, has := body["max_completion_tokens"]; !has {
				if _, hasTok := body["max_tokens"]; !hasTok && m.Output > 0 {
					body["max_completion_tokens"] = m.Output
				}
			}
		}
	}
	// reasoning_effort：2026-11-11 桌面端 2.2.7 实测抓包推翻了此前"客户端
	// 不发该字段"的结论。真实行为是"按模型能力决定"：
	//   - deepseek-v4.1-flash-free（目录 capabilities.reasoning.effort =
	//     ["low","high","max"]）→ 客户端发 reasoning_effort:"high"。
	//   - big-pickle（capabilities.reasoning 只有 supported，无 effort）→
	//     客户端完全不发。
	// 也就是说 effort 由客户端的模型变体选择决定，不是网关该猜的东西。
	// 故这里改为纯透传：客户端给就原样转发（驼峰统一成下划线），不给就
	// 绝不补默认值——凭空造一个 "high" 反而会让非 reasoning 模型收到非法字段。
	if eff, ok := params["reasoning_effort"]; ok && eff != nil {
		body["reasoning_effort"] = eff
	} else if eff, ok := params["reasoningEffort"]; ok && eff != nil {
		body["reasoning_effort"] = eff
	}
	// FreeTier gate（2026-09-18 实测解码）：zen 免费层 chat 端点校验请求体
	// 是否携带 opencode 工具集，缺失则 403（"can only be used from within
	// OpenCode"）。恒注入 12 个 v2 规范工具名保证过闸。
	// tool_choice：CLI v2 在 chat 路径完全不发该字段（2026-10-26 认证
	// 抓包，body keys 无 tool_choice），上游缺省即 auto，简单问答仍
	// 回文本（CLI hi 实测）。旧网关的 none/auto 强制值是 v1 遗留指纹，
	// 2026-10-26 实验：TLS/UA/头/工具全部对齐后仍 429，tool_choice 是
	// 剩余差异之一，故改为：客户端显式指定时原样透传，否则省略。
	delete(body, "functions")
	delete(body, "function_call")
	clientTools := ZenClientTools(params)
	// 描述 NBSP 整形（恒定开启）：免费层闸按顶层描述字面子串匹配（2026-11-21
	// 实测，见 zen_toolshape.go 对策注释），整形必须在合并之前。
	clientTools = zenShapeClientToolDescriptionsChat(clientTools)
	if len(clientTools) == 0 {
		body["tools"] = ZenGateTools()
	} else {
		body["tools"] = ZenMergeTools(clientTools, ZenGateTools())
	}
	// tool_choice 分流（客户端必须拿到它声明的语义）：
	//  - 客户端无工具（纯文本问答）：恒定 none，即使客户端传了 auto/required。
	//    此时 tools[] 里只有 gate 占位 stub，客户端没有执行层；让上游按
	//    auto/required 处理会让模型返回 read/shell/execute 这类客户端从未
	//    声明的调用，IDE 解析失败（required 更会强制成一次必失败的工具调用）。
	//    这是**故意**偏离官方客户端的唯一一处：官方客户端永远带着自己真实的
	//    工具集，不存在"有 gate stub 但无执行层"的状态，所以它可以直接省略。
	//  - 客户端有工具但没指定：省略该字段（上游 82abe7f）。2026-11-11 桌面端 2.2.7
	//    抓包证实官方客户端在 chat 路径不发 tool_choice（上游缺省即 auto）。
	//    此前网关补 "auto" 是多余字段——语义相同，但形态与真实客户端不同。
	//  - 客户端显式指定且有工具：原样透传。旧版 function_call 语义等价于
	//    tool_choice，转换 tools[] 后同样透传（否则老客户端的 "required"
	//    会在转换中丢失）。
	//  例外：个别免费模型只接受 "auto"（2026-11-05 实测 crouton-alpha-free：
	//  400 "only \"auto\" is supported for tool_choice"，none/required 一律
	//  拒）。这类模型降级为 auto——tools[] 里只有 gate 占位 stub，即便被
	//  调用也只是格式门无副作用，好过整个请求 400。
	if len(clientTools) == 0 {
		if reqModel, _ := params["model"].(string); ZenToolChoiceAutoOnly(reqModel) {
			body["tool_choice"] = "auto"
		} else {
			body["tool_choice"] = "none"
		}
	} else if tc, ok := params["tool_choice"]; ok {
		body["tool_choice"] = tc
	} else if tc, ok := params["function_call"]; ok {
		body["tool_choice"] = tc
	} else {
		delete(body, "tool_choice")
	}
	EnsureZenEnvMarkerChat(body)
	return body
}

// ZenEnvBlock returns the CLI's <env> marker block. 2026-10-26 ablation
// (raw uTLS call, same IP/account/TLS/headers/tools, body varied one
// element at a time): removing the system prompt -> 429; truncating it
// to 8000 chars -> 429; last 1000 chars alone -> 200; env block alone
// -> 200; env block without "Working directory:" -> 429; "Working
// directory:" outside <env> -> 429; fake directory value -> 200.
// Upstream therefore checks, in a system message, for a line
// "Working directory:" inside <env>...</env> — the CLI always injects
// this block (working directory, platform, git status, date) at the
// end of its system prompt, and a generic OpenAI client does not.
// The value itself is not validated, so the gateway uses its own
// working directory (truthful for the gateway process) rather than
// fabricating a client's directory.
func ZenEnvBlock() string {
	wd, err := os.Getwd()
	if err != nil || wd == "" {
		wd = "/tmp/opencode"
	}
	return "<env>\n  Working directory: " + wd + "\n</env>"
}

func ZenTextHasEnvMarker(s string) bool {
	return strings.Contains(s, "<env>") && strings.Contains(s, "Working directory:")
}

// ZenContentText 取出 message content 的纯文本，兼容三种客户端形态：
// 裸字符串、parts 数组 [{"type":"text","text":...}]（IDE 常见）、
// 单 part 对象。仅用于 marker 检测，不做内容改写。
func ZenContentText(content any) string {
	switch c := content.(type) {
	case string:
		return c
	case []any:
		var b strings.Builder
		for _, p := range c {
			pm, ok := p.(map[string]any)
			if !ok {
				continue
			}
			if s, ok := pm["text"].(string); ok {
				b.WriteString(s)
				b.WriteString("\n")
			}
		}
		return b.String()
	case map[string]any:
		if s, ok := c["text"].(string); ok {
			return s
		}
	}
	return ""
}

// EnsureZenEnvMarkerChat appends the env block to the first system
// message (or prepends a system message with just the block) when no
// system/developer message already carries the marker. It never
// removes or rewrites client content; it only appends the marker the
// free tier checks for, at the end, mirroring CLI's layout.
//
// 两点必须成立，否则会伤到客户端：
//  1. marker 检测必须看得懂 parts 数组形态。只认 string 时，已带
//     marker 的数组 system 会被判为"没有"，于是又 prepend 一个
//     system 消息，产生两条相邻 system。
//  2. 不得就地改写调用方的 messages。body["messages"] 与
//     params["messages"] 同底层切片（BuildZenBody 只做浅拷贝），
//     就地改 map 会把 marker 写进客户端参数，端点自适应重试、
//     日志、token 估算随后读到的都是被污染的版本。
func EnsureZenEnvMarkerChat(body map[string]any) {
	msgs, ok := body["messages"].([]any)
	if !ok || len(msgs) == 0 {
		return
	}
	for _, m := range msgs {
		mm, ok := m.(map[string]any)
		if !ok {
			continue
		}
		role, _ := mm["role"].(string)
		if role != "system" && role != "developer" {
			continue
		}
		if ZenTextHasEnvMarker(ZenContentText(mm["content"])) {
			return
		}
	}
	// 先复制消息 map（以及 parts 切片），再在副本上加 marker。
	out := make([]any, len(msgs))
	for i, m := range msgs {
		mm, ok := m.(map[string]any)
		if !ok {
			out[i] = m
			continue
		}
		cp := make(map[string]any, len(mm)+1)
		for k, v := range mm {
			cp[k] = v
		}
		if parts, ok := cp["content"].([]any); ok {
			nc := make([]any, len(parts), len(parts)+1)
			copy(nc, parts)
			cp["content"] = nc
		}
		out[i] = cp
	}
	for _, m := range out {
		mm, ok := m.(map[string]any)
		if !ok {
			continue
		}
		role, _ := mm["role"].(string)
		if role != "system" && role != "developer" {
			continue
		}
		switch c := mm["content"].(type) {
		case string:
			mm["content"] = c + "\n\n" + ZenEnvBlock()
		case []any:
			// 数组形态：追加一个 text part，保持客户端原有结构。
			mm["content"] = append(c, map[string]any{"type": "text", "text": ZenEnvBlock()})
		default:
			mm["content"] = ZenEnvBlock()
		}
		body["messages"] = out
		return
	}
	body["messages"] = append([]any{map[string]any{"role": "system", "content": ZenEnvBlock()}}, out...)
}

func EnsureZenEnvMarkerResponses(body map[string]any) {
	if s, ok := body["instructions"].(string); ok && ZenTextHasEnvMarker(s) {
		return
	}
	if s, ok := body["instructions"].(string); ok && s != "" {
		body["instructions"] = s + "\n\n" + ZenEnvBlock()
		return
	}
	body["instructions"] = ZenEnvBlock()
}

// ZenClientTools 提取客户端工具（chat 嵌套形态 tools[]，兼容已废弃的
// functions[] 形态），返回可直接发给 chat 端点的嵌套定义。
func ZenClientTools(params map[string]any) []any {
	var out []any
	if ct, ok := params["tools"].([]any); ok {
		for _, t := range ct {
			tm, ok := t.(map[string]any)
			if !ok {
				continue
			}
			fn, ok := tm["function"].(map[string]any)
			if !ok {
				continue
			}
			n, _ := fn["name"].(string)
			if n == "" {
				continue
			}
			if fn["parameters"] == nil {
				fn["parameters"] = ZenEmptySchema() // null schema 上游判非法
			}
			out = append(out, tm)
		}
	}
	if len(out) > 0 {
		return out
	}
	if fns, ok := params["functions"].([]any); ok {
		for _, f := range fns {
			fm, ok := f.(map[string]any)
			if !ok {
				continue
			}
			n, _ := fm["name"].(string)
			if n == "" {
				continue
			}
			fn := map[string]any{"name": n}
			if d, ok := fm["description"].(string); ok {
				fn["description"] = d
			}
			if p, ok := fm["parameters"]; ok && p != nil {
				fn["parameters"] = p
			} else {
				fn["parameters"] = ZenEmptySchema()
			}
			out = append(out, map[string]any{"type": "function", "function": fn})
		}
	}
	return out
}

// ZenMergeTools 合并客户端工具与 gate 占位工具：客户端定义优先，同名 gate
// stub 跳过。gate 只校验工具名是否存在，带真实 schema 的客户端定义同样过闸，
// 而 stub 抢先会让模型拿到空参数结构（如客户端 read 的 file_path 丢失）。
func ZenMergeTools(clientTools []any, gateTools []any) []any {
	merged := make([]any, 0, len(clientTools)+len(gateTools))
	provided := map[string]bool{}
	for _, t := range clientTools {
		tm, ok := t.(map[string]any)
		if !ok {
			continue
		}
		fn, _ := tm["function"].(map[string]any)
		if fn == nil {
			continue
		}
		n, _ := fn["name"].(string)
		if n == "" || provided[n] {
			continue
		}
		provided[n] = true
		merged = append(merged, tm)
	}
	for _, gt := range gateTools {
		tm, ok := gt.(map[string]any)
		if !ok {
			continue
		}
		fn, _ := tm["function"].(map[string]any)
		n, _ := fn["name"].(string)
		if n == "" || provided[n] {
			continue
		}
		provided[n] = true
		merged = append(merged, tm)
	}
	return merged
}

func ZenEmptySchema() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
