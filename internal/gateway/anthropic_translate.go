package gateway

// anthropic↔openai 翻译（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/kit"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"
)

type anthropicMsg struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type toolAccumulator struct {
	index   int
	id      string
	name    string
	args    strings.Builder
	emitted bool
}

type anthropicReq struct {
	Model       string          `json:"model"`
	MaxTokens   int             `json:"max_tokens"`
	Messages    []anthropicMsg  `json:"messages"`
	System      json.RawMessage `json:"system,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
	TopP        *float64        `json:"top_p,omitempty"`
	TopK        *int            `json:"top_k,omitempty"`
	Stop        json.RawMessage `json:"stop_sequences,omitempty"`
	Tools       json.RawMessage `json:"tools,omitempty"`
	ToolChoice  json.RawMessage `json:"tool_choice,omitempty"`
	// Thinking extended thinking 请求（2026-12-06 审计 S2 落地，用户定）：
	// {"type":"enabled","budget_tokens":N}——此前被静默丢弃，直连客户端开
	// extended thinking 上游不进推理模式。映射为 reasoning_effort 档位透传。
	Thinking json.RawMessage `json:"thinking,omitempty"`
}

func loadOverrideContent() string {
	data, err := os.ReadFile("override.md")
	if err != nil {
		// override.md 是可选功能，文件不存在时静默使用客户端自带提示词
		return ""
	}
	content := strings.TrimSpace(string(data))
	if content != "" {
		log.Printf("  using override.md as system prompt (%d bytes)", len(content))
	} else {
		log.Printf("  override.md is empty, using client system prompt")
	}
	return content
}

func extractStringContent(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	// Try string first
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	// Try array of content blocks
	var blocks []map[string]any
	if err := json.Unmarshal(raw, &blocks); err == nil {
		parts := []string{}
		for _, b := range blocks {
			if b["type"] == "text" {
				if t, ok := b["text"].(string); ok {
					parts = append(parts, t)
				}
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

func anthropicToolsToOpenAI(tools []any) []any {
	out := make([]any, 0, len(tools))
	for _, t := range tools {
		if tMap, ok := t.(map[string]any); ok {
			// Already in OpenAI format
			if tMap["type"] == "function" {
				out = append(out, t)
				continue
			}
			// Convert Anthropic format to OpenAI
			oai := map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        tMap["name"],
					"description": tMap["description"],
					"parameters":  tMap["input_schema"],
				},
			}
			out = append(out, oai)
		}
	}
	return out
}

// reasoningEffortFromThinking Anthropic thinking.budget_tokens → 网关 effort
// 档位。档位界线取各推理系模型常见的预算分档（<2k 轻量 / <8k 标准 / <16k 深
// 度 / ≥16k 极深）；disabled/空/非数字一律返回 ""（不透传，维持按模型默认）。
func reasoningEffortFromThinking(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var t struct {
		Type         string `json:"type"`
		BudgetTokens int64  `json:"budget_tokens"`
	}
	if err := json.Unmarshal(raw, &t); err != nil || t.Type != "enabled" || t.BudgetTokens <= 0 {
		return ""
	}
	switch {
	case t.BudgetTokens < 2048:
		return "low"
	case t.BudgetTokens < 8192:
		return "medium"
	case t.BudgetTokens < 16384:
		return "high"
	default:
		return "xhigh"
	}
}

func anthropicToOpenAI(req anthropicReq) map[string]any {
	openAI := map[string]any{
		"model":      req.Model,
		"max_tokens": req.MaxTokens,
		"stream":     req.Stream,
		"messages":   []any{},
	}
	// 指针字段：temperature=0（确定性输出）与未设置必须区分开
	if req.Temperature != nil {
		openAI["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		openAI["top_p"] = *req.TopP
	}
	// stop_sequences 是合法的 OpenAI stop 参数，之前被静默丢弃会导致
	// 依赖停止序列的 Agent 生成失控
	if len(req.Stop) > 0 && string(req.Stop) != "null" {
		openAI["stop"] = json.RawMessage(req.Stop)
	}
	// thinking → reasoning_effort（2026-12-06 审计 S2，用户定）：budget_tokens
	// 分四档映射到网关 effort 词汇（与 CLINE_FORCE_STREAM 无关，纯请求语义）。
	// 映射点只在这里一处——流式/非流式共用 anthropicToOpenAI。
	if eff := reasoningEffortFromThinking(req.Thinking); eff != "" {
		openAI["reasoning_effort"] = eff
	}
	// Convert Anthropic tools to OpenAI format
	if req.Tools != nil {
		var toolsArr []any
		if err := json.Unmarshal(req.Tools, &toolsArr); err == nil {
			openAI["tools"] = anthropicToolsToOpenAI(toolsArr)
		}
	}
	if req.ToolChoice != nil {
		// Anthropic 形状 {"type":"any"}/{"type":"tool","name":x} 映射为
		// OpenAI 形状 "required"/{"type":"function",...}，原样透传会被上游 400
		var tc map[string]any
		if json.Unmarshal(req.ToolChoice, &tc) == nil {
			switch tc["type"] {
			case "auto":
				openAI["tool_choice"] = "auto"
			case "none":
				openAI["tool_choice"] = "none"
			case "any":
				openAI["tool_choice"] = "required"
			case "tool":
				if n, _ := tc["name"].(string); n != "" {
					openAI["tool_choice"] = map[string]any{
						"type":     "function",
						"function": map[string]any{"name": n},
					}
				}
			default:
				openAI["tool_choice"] = req.ToolChoice
			}
		}
	}

	msgs := []any{}

	// System prompt: 默认用请求自带的 system；仅 APPLY_SYSTEM_PROMPT_OVERRIDE=true
	// 时才用 override.md 替换（与 chat 路径 applyOverride 行为一致）
	sysContent := ""
	if SystemPromptOverrideEnabled() {
		sysContent = loadOverrideContent()
	}
	if sysContent == "" && req.System != nil {
		sysContent = extractStringContent(req.System)
	}
	if sysContent != "" {
		msgs = append(msgs, map[string]any{"role": "system", "content": sysContent})
	}

	for _, m := range req.Messages {
		switch c := m.Content.(type) {
		case string:
			msgs = append(msgs, map[string]any{"role": m.Role, "content": c})
		case []any:
			textParts := []string{}
			var toolCalls []any
			var toolResults []map[string]any

			for _, block := range c {
				if b, ok := block.(map[string]any); ok {
					switch b["type"] {
					case "text":
						if t, ok := b["text"].(string); ok {
							textParts = append(textParts, t)
						}
					case "image":
						// skip images
					case "tool_use":
						argsStr := "{}"
						if input, ok := b["input"]; ok && input != nil {
							if s, ok := input.(string); ok {
								argsStr = s
							} else if bts, err := json.Marshal(input); err == nil {
								argsStr = string(bts)
							}
						}
						tc := map[string]any{
							"id":   b["id"],
							"type": "function",
							"function": map[string]any{
								"name":      b["name"],
								"arguments": argsStr,
							},
						}
						toolCalls = append(toolCalls, tc)
					case "tool_result":
						toolCallID, _ := b["tool_use_id"].(string)
						if toolCallID == "" {
							continue
						}
						toolResults = append(toolResults, map[string]any{
							"role":         "tool",
							"content":      anthropicContentToString(b["content"]),
							"tool_call_id": toolCallID,
						})
					}
				}
			}

			if m.Role == "assistant" && len(toolCalls) > 0 {
				msg := map[string]any{
					"role":       "assistant",
					"content":    strings.Join(textParts, "\n"),
					"tool_calls": toolCalls,
				}
				msgs = append(msgs, msg)
				log.Printf("  anthropic req: assistant tool_calls=%d", len(toolCalls))
			} else if m.Role == "user" && len(toolResults) > 0 {
				for _, tr := range toolResults {
					msgs = append(msgs, tr)
					content, _ := tr["content"].(string)
					id, _ := tr["tool_call_id"].(string)
					log.Printf("  anthropic req: tool_result id=%s content_len=%d", id, len(content))
				}
				// 混合块中 tool_result 与 text 并存时，text 不能丢
				//（Claude Code 在工具执行期间允许用户输入）
				if len(textParts) > 0 {
					msgs = append(msgs, map[string]any{"role": "user", "content": strings.Join(textParts, "\n")})
				}
			} else {
				content := strings.Join(textParts, "\n")
				msgs = append(msgs, map[string]any{"role": m.Role, "content": content})
			}
		}
	}

	openAI["messages"] = msgs
	return openAI
}

// repairToolArguments 修复上游偶发的损坏 tool arguments（杂散 "" 前缀、
// 整体被字符串包裹、截断 JSON —— parseToolArgs 注释记录的已知怪癖）。
// 参数本身合法时原样返回；可修复时重新序列化为规范 JSON 字符串；
// 修复失败时原样返回（不吞掉上游原始值）。
func repairToolArguments(args string) string {
	if args == "" || json.Valid([]byte(args)) {
		return args
	}
	v, err := parseToolArgs(args)
	if err != nil {
		return args
	}
	b, err := json.Marshal(v)
	if err != nil {
		return args
	}
	return string(b)
}

// chatToolArguments chat 方言 tool_calls.arguments 归一化：空串补 "{}"
// （OpenAI 方言要求合法 JSON 字符串，空串会让严格客户端/上游解析失败），
// 其余交给 repairToolArguments。
func chatToolArguments(args string) string {
	if strings.TrimSpace(args) == "" {
		return "{}"
	}
	return repairToolArguments(args)
}

// mergeConcatenatedJSON 合并粘连的多个 JSON 对象（上游把两次工具调用的参数
// 串成一段时产生）。全部为对象时按键合并，后到的非空值覆盖；出现数组/非
// 对象/截断则失败，交回上层兜底。
func mergeConcatenatedJSON(raw string) (any, bool) {
	dec := json.NewDecoder(strings.NewReader(raw))
	merged := map[string]any{}
	count := 0
	for {
		var v any
		err := dec.Decode(&v)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, false
		}
		m, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		for k, val := range m {
			if s, isStr := val.(string); isStr && s == "" {
				continue // 空值不覆盖已累积内容
			}
			merged[k] = val
		}
		count++
	}
	if count < 2 {
		return nil, false // 单个对象不归这里管
	}
	return merged, true
}

// parseToolArgs 解析工具调用参数 JSON，带容错修复
func parseToolArgs(raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]any{}, nil
	}
	// 清理杂散引号前缀：上游流式输出偶发 "" 前缀（如 ""{"file_path":...}）
	for strings.HasPrefix(raw, `""`) {
		raw = strings.TrimPrefix(raw, `""`)
	}
	raw = strings.TrimSpace(raw)
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err == nil {
		if v == nil {
			return map[string]any{}, nil
		}
		return v, nil
	}
	// 整体被 JSON 字符串包裹（"{\"file_path\": ...}"）时，解包字符串后再解析
	if strings.HasPrefix(raw, `"`) && strings.HasSuffix(raw, `"`) && len(raw) >= 2 {
		var s string
		if json.Unmarshal([]byte(raw), &s) == nil {
			var v2 any
			if json.Unmarshal([]byte(s), &v2) == nil && v2 != nil {
				return v2, nil
			}
		}
	}
	fixed := raw
	if strings.HasPrefix(fixed, "{") && !strings.HasSuffix(fixed, "}") {
		fixed += "}"
	} else if strings.HasPrefix(fixed, "[") && !strings.HasSuffix(fixed, "]") {
		fixed += "]"
	}
	if strings.HasSuffix(fixed, ",") {
		fixed = strings.TrimRight(fixed, ",") + "}"
	}
	if err := json.Unmarshal([]byte(fixed), &v); err == nil && v != nil {
		return v, nil
	}
	// 粘连的多对象：上游把两次工具调用的参数串成一段
	//（实测 spark 并行调用产出 {"query":...}{"url":...}）。
	// 按键合并 —— 按"取首个对象"的兜底会把后一个调用的参数整段丢掉。
	if v2, ok := mergeConcatenatedJSON(raw); ok {
		return v2, nil
	}
	// 最终兜底：从杂散内容中提取首个 JSON 对象/数组
	if i := strings.IndexAny(raw, "{["); i >= 0 {
		openCh := raw[i]
		closeCh := byte('}')
		if openCh == '[' {
			closeCh = ']'
		}
		if j := strings.LastIndex(raw, string(closeCh)); j > i {
			sub := raw[i : j+1]
			if json.Unmarshal([]byte(sub), &v) == nil && v != nil {
				return v, nil
			}
		}
	}
	return nil, fmt.Errorf("invalid json: %s", kit.Truncate(raw, 120))
}

// extractToolSchemas 从 Anthropic 请求的 tools 定义中解析每个工具的 input_schema 属性集合，
// 用于转发 tool_use 时裁剪 input，避免多余字段触发客户端校验失败。
func extractToolSchemas(tools json.RawMessage) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	if len(tools) == 0 {
		return out
	}
	var arr []map[string]any
	if err := json.Unmarshal(tools, &arr); err != nil {
		return out
	}
	for _, t := range arr {
		name, _ := t["name"].(string)
		if name == "" {
			continue
		}
		schema, _ := t["input_schema"].(map[string]any)
		props, _ := schema["properties"].(map[string]any)
		var propNames []string
		for k := range props {
			propNames = append(propNames, k)
		}
		var required []string
		if req, ok := schema["required"].([]any); ok {
			for _, r := range req {
				if s, ok := r.(string); ok {
					required = append(required, s)
				}
			}
		}
		log.Printf("  tool schema: name=%s properties=%v required=%v", name, propNames, required)
		if len(props) == 0 {
			continue
		}
		allowed := map[string]bool{}
		for k := range props {
			allowed[k] = true
		}
		out[name] = allowed
	}
	return out
}

// filterToolInput 将工具参数裁剪到客户端 schema 允许的字段内；
// 找不到 schema 或过滤后为空时保留原参数，避免丢参数。
func filterToolInput(name string, input map[string]any, schemas map[string]map[string]bool) map[string]any {
	allowed, ok := schemas[name]
	if !ok || len(allowed) == 0 {
		return input
	}
	out := map[string]any{}
	for k, v := range input {
		if allowed[k] {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return input
	}
	return out
}

// anthropicContentToString 将 Anthropic content（字符串或块数组）转为纯文本
func anthropicContentToString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	if arr, ok := v.([]any); ok {
		parts := []string{}
		for _, it := range arr {
			if b, ok := it.(map[string]any); ok {
				if t, ok := b["text"].(string); ok {
					parts = append(parts, t)
				}
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

func openAIToAnthropic(openAI map[string]any) map[string]any {
	out := map[string]any{
		"id":    "msg_" + fmt.Sprintf("%x", time.Now().UnixMilli()),
		"type":  "message",
		"role":  "assistant",
		"model": getNested(openAI, "model"),
	}

	choices := getNested(openAI, "choices")
	if choices == nil {
		out["content"] = []any{map[string]any{"type": "text", "text": ""}}
		out["stop_reason"] = "end_turn"
		out["usage"] = map[string]any{"input_tokens": 0, "output_tokens": 0}
		return out
	}

	text := ""
	choice0, ok := getNested(openAI, "choices", 0).(map[string]any)
	if !ok {
		out["content"] = []any{map[string]any{"type": "text", "text": text}}
		out["stop_reason"] = "end_turn"
		out["usage"] = map[string]any{"input_tokens": 0, "output_tokens": 0}
		return out
	}
	msg, _ := choice0["message"].(map[string]any)
	if msg == nil {
		msg, _ = choice0["delta"].(map[string]any)
	}
	if msg != nil {
		if c, ok := msg["content"].(string); ok {
			text = c
		}
	}

	// 推理内容（reasoning_content / reasoning）映射为 Anthropic thinking 块，
	// 与流式路径同口径（2026-12-05 用户定）。
	reasoning := ""
	if msg != nil {
		if r, ok := msg["reasoning_content"].(string); ok {
			reasoning = r
		}
		if reasoning == "" {
			if r, ok := msg["reasoning"].(string); ok {
				reasoning = r
			}
		}
	}

	contentBlocks := []any{}
	if reasoning != "" {
		contentBlocks = append(contentBlocks, map[string]any{
			"type":      "thinking",
			"thinking":  reasoning,
			"signature": "",
		})
	}

	// Convert tool_calls to Anthropic tool_use blocks
	if msg != nil {
		if tc, ok := msg["tool_calls"].([]any); ok && len(tc) > 0 {
			if text != "" {
				contentBlocks = append(contentBlocks, map[string]any{"type": "text", "text": text})
			}
			for _, tcItem := range tc {
				if tcMap, ok := tcItem.(map[string]any); ok {
					funcData, _ := tcMap["function"].(map[string]any)
					if funcData == nil {
						continue
					}
					input := funcData["arguments"]
					// OpenAI arguments is a JSON string; Anthropic expects an object
					if argsStr, ok := input.(string); ok {
						var argsObj any
						if json.Unmarshal([]byte(argsStr), &argsObj) == nil {
							input = argsObj
						}
					}
					if input == nil {
						input = map[string]any{}
					}
					id, _ := tcMap["id"].(string)
					if id == "" {
						id = fmt.Sprintf("toolu_%x_%d", time.Now().UnixMilli(), len(contentBlocks))
					}
					name, _ := funcData["name"].(string)
					if name == "" {
						continue
					}
					block := map[string]any{
						"type":  "tool_use",
						"id":    id,
						"name":  name,
						"input": input,
					}
					contentBlocks = append(contentBlocks, block)
				}
			}
		} else {
			contentBlocks = append(contentBlocks, map[string]any{"type": "text", "text": text})
		}
	} else {
		contentBlocks = append(contentBlocks, map[string]any{"type": "text", "text": text})
	}

	out["content"] = contentBlocks

	switch getNested(openAI, "choices", 0, "finish_reason") {
	case "stop":
		out["stop_reason"] = "end_turn"
	case "length":
		out["stop_reason"] = "max_tokens"
	case "tool_calls":
		out["stop_reason"] = "tool_use"
	default:
		out["stop_reason"] = "end_turn"
	}

	// usage 字段必须有确定数值：缺 key 时置 0，null 会炸掉 Anthropic 客户端
	// 的整数断言（上下文预估 / 费用统计）
	usage := map[string]any{"input_tokens": 0, "output_tokens": 0}
	if u := getNested(openAI, "usage"); u != nil {
		if um, ok := u.(map[string]any); ok {
			if pt, ok := um["prompt_tokens"].(float64); ok {
				usage["input_tokens"] = int(pt)
			}
			if ct, ok := um["completion_tokens"].(float64); ok {
				usage["output_tokens"] = int(ct)
			}
		}
	}
	out["usage"] = usage

	return out
}
