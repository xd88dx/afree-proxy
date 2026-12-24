package gateway

// jsoncall.go 网关侧「<tool_call>{json}</tool_call> 文本工具调用」还原层。
//
// 背景（2026-12-24 现网审计）：wbcn:hy4.1-flash-paid 非流式把工具调用以
// Qwen/Hermes 系 chat template 的原生形态吐在正文里：
//   <tool_call>{"name": "get_weather", "arguments": {"city": "Beijing"}}</tool_call>
// 上游引擎没有解析回 OpenAI tool_calls，finish_reason=stop，客户端只收到
// 文本、工具不执行，agent 回合终止。与 dsml.go/xmlcall.go 同构：流式/非流式
// 共用状态机，挂在 textCallGW 出口，位置在 XML 还原之后、textcall 之前。
//
// 判定 conservative：块完美闭合、块内是单个 JSON 对象、name 在请求声明的
// tools 清单里、arguments 是对象或可解析的 JSON 对象字符串，才还原；
// 任何拿不准原文回吐，绝不吞字节。

import (
	"encoding/json"
	"strings"
)

const (
	jsonCallOpen  = "<tool_call>"
	jsonCallClose = "</tool_call>"
)

const jsonCallMaxBlockBytes = 256 * 1024

type jsonCall struct {
	Name      string
	Arguments string
}

type jsonCallRepair struct {
	allowed   map[string]bool
	hold      string
	inBlock   bool
	seen      int
	rejected  int
	converted int
}

func newJSONCallRepair(allowed map[string]bool) *jsonCallRepair {
	return &jsonCallRepair{allowed: allowed}
}

func (r *jsonCallRepair) enabled() bool { return r != nil && len(r.allowed) > 0 }
func (r *jsonCallRepair) seenBlocks() int {
	if r == nil {
		return 0
	}
	return r.seen
}
func (r *jsonCallRepair) rejectedBlocks() int {
	if r == nil {
		return 0
	}
	return r.rejected
}
func (r *jsonCallRepair) convertedCalls() int {
	if r == nil {
		return 0
	}
	return r.converted
}

func (r *jsonCallRepair) feed(text string) (string, []jsonCall) {
	if !r.enabled() {
		return text, nil
	}
	s := r.hold + text
	r.hold = ""
	var emit strings.Builder
	var calls []jsonCall
	for {
		if !r.inBlock {
			i, truncated := jsonCallStartCandidate(s)
			if i < 0 {
				emit.WriteString(s)
				break
			}
			emit.WriteString(s[:i])
			if truncated {
				r.hold = s[i:]
				break
			}
			s = s[i+len(jsonCallOpen):]
			r.inBlock = true
			continue
		}
		k := strings.Index(s, jsonCallClose)
		if k < 0 {
			if len(s) > jsonCallMaxBlockBytes {
				emit.WriteString(jsonCallOpen)
				emit.WriteString(s)
				r.inBlock = false
				break
			}
			r.hold = s
			break
		}
		inner := s[:k]
		s = s[k+len(jsonCallClose):]
		r.inBlock = false
		r.seen++
		if call, ok := parseJSONCallBlock(inner, r.allowed); ok {
			calls = append(calls, call)
			r.converted++
			continue
		}
		r.rejected++
		emit.WriteString(jsonCallOpen)
		emit.WriteString(inner)
		emit.WriteString(jsonCallClose)
	}
	return emit.String(), calls
}

func (r *jsonCallRepair) flush() string {
	if !r.enabled() {
		return ""
	}
	out := r.hold
	if r.inBlock {
		out = jsonCallOpen + r.hold
	}
	r.hold = ""
	r.inBlock = false
	return out
}

func jsonCallStartCandidate(s string) (int, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			continue
		}
		rest := s[i:]
		if strings.HasPrefix(rest, jsonCallOpen) {
			return i, false
		}
		if len(rest) < len(jsonCallOpen) && strings.HasPrefix(jsonCallOpen, rest) {
			return i, true
		}
	}
	return -1, false
}

// parseJSONCallBlock 解析块内 JSON：{"name":..., "arguments":{...}|"{...}"}
// 也接受 parameters 键与 function 包裹形态 {"function":{"name":...}}。
func parseJSONCallBlock(inner string, allowed map[string]bool) (jsonCall, bool) {
	inner = strings.TrimSpace(inner)
	if inner == "" || inner[0] != '{' {
		return jsonCall{}, false
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(inner), &obj); err != nil {
		return jsonCall{}, false
	}
	if fn, ok := obj["function"].(map[string]any); ok {
		obj = fn
	}
	name, _ := obj["name"].(string)
	canon, ok := canonicalToolName(allowed, strings.TrimSpace(name))
	if !ok {
		return jsonCall{}, false
	}
	rawArgs, has := obj["arguments"]
	if !has {
		rawArgs, has = obj["parameters"]
	}
	if !has || rawArgs == nil {
		return jsonCall{Name: canon, Arguments: "{}"}, true
	}
	switch a := rawArgs.(type) {
	case map[string]any:
		b, err := json.Marshal(a)
		if err != nil {
			return jsonCall{}, false
		}
		return jsonCall{Name: canon, Arguments: string(b)}, true
	case string:
		a = strings.TrimSpace(a)
		if a == "" {
			return jsonCall{Name: canon, Arguments: "{}"}, true
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(a), &m); err != nil {
			return jsonCall{}, false
		}
		return jsonCall{Name: canon, Arguments: a}, true
	}
	return jsonCall{}, false
}

// jsonCallRepairAggregated 非流式聚合点还原：与 dsml/xml 聚合点同口径，
// 已有结构化 tool_calls 或 finish_reason=length 时跳过。
func jsonCallRepairAggregated(chat map[string]any, allowed map[string]bool) *jsonCallRepair {
	r := newJSONCallRepair(allowed)
	if !r.enabled() {
		return r
	}
	msg, _ := getNested(chat, "choices", 0, "message").(map[string]any)
	if msg == nil {
		return r
	}
	if tcs, _ := msg["tool_calls"].([]any); len(tcs) > 0 {
		return r
	}
	ch, _ := getNested(chat, "choices", 0).(map[string]any)
	if fr, _ := ch["finish_reason"].(string); fr == "length" {
		return r
	}
	content, _ := msg["content"].(string)
	if !strings.Contains(content, jsonCallOpen) {
		return r
	}
	prose, calls := r.feed(content)
	prose += r.flush()
	if len(calls) == 0 {
		return r
	}
	msg["content"] = strings.TrimSpace(prose)
	tcs := make([]any, 0, len(calls))
	for i, c := range calls {
		tcs = append(tcs, map[string]any{
			"id":   dsmlCallID(i),
			"type": "function",
			"function": map[string]any{
				"name":      c.Name,
				"arguments": c.Arguments,
			},
		})
	}
	msg["tool_calls"] = tcs
	if fr, _ := ch["finish_reason"].(string); fr == "" || fr == "stop" {
		ch["finish_reason"] = "tool_calls"
	}
	return r
}
