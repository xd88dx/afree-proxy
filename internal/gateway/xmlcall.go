// xmlcall.go 通用网关侧的「llama/nemotron 系原生工具调用标记」还原层。
//
// 背景（2026-11-29 生产排查 zcode 会话意外中断时确认）：链路 zcode → new-api →
// afree /v1/chat/completions（afree/nv-super → opcd:nemotron-3.5-super-vl-free →
// zen 引擎 → ZenMux）。Nemotron/Llama 3.x 系 chat template 把工具调用写成 XML
// 标记文本（<function=NAME><parameter=K>V</parameter></function>，常带 <tool_call>
// 包裹），ZenMux 侧没有把它解析回 OpenAI JSON tool_calls 且 finish_reason=stop，
// 标记文本以正文泄漏给客户端；客户端解析不到合法 tool_calls，把整段当普通
// 助手文本显示，工具链断掉，agent 回合就此终止。
//
// 本文件与 dsml.go 同构：一个流式/非流式共用的还原状态机，挂在 textCallGW
// 出口，位置在 DSML 还原之后、textcall 过滤器之前。
//
// 判定原则与 dsml.go 一致，conservative 优先：
//   - 只有块结构完美闭合、块内除 parameter 外无正文、工具名在请求声明的 tools
//     清单里，才还原成 tool_calls；
//   - 任何拿不准的分支原文回吐，绝不吞字节；
//   - <tool_call> / </tool_call> 包裹标记不做块处理——textcall 过滤器的
//     wrapperTagLines 会剥离独立成行的包裹标记（转换成功时清理残留包裹行，
//     转换失败原文回吐时也不残留）；
//   - 只认 <function= 紧凑形态（llama template 原生序列化），<function NAME>
//     等漂移形态等生产实据再加，不臆造形态。
package gateway

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// xmlOpen 块开锚：<function=NAME> 的固定前缀（锚定即入块态，NAME 与块体在
// 块态内解析）。xmlClose 块收锚。部分模型漂移为只写 </tool_call> 不写
// </function>——不完美闭合按保守原则原文回吐，不认 </tool_call> 当收尾。
const (
	xmlOpen  = "<function="
	xmlClose = "</function>"
)

// xmlMaxBlockBytes 单块累积上限（对齐 dsmlMaxBlockBytes）；xmlMaxNameBytes
// 名字段等不到 '>' 的畸形保险丝。
const (
	xmlMaxBlockBytes = 256 * 1024
	xmlMaxNameBytes  = 256
)

var (
	xmlParamRe    = regexp.MustCompile(`<parameter[ \t]*=[ \t]*([^>\n]+)>`)
	xmlParamClose = "</parameter>"
)

// xmlCall 是从正文还原出的一次工具调用（与 dsmlCall 同构、互不复用的原因：
// 两族解析器独立演进，观测日志按类型分别计数）。
type xmlCall struct {
	Name      string
	Arguments string // JSON 对象文本
}

// xmlRepair 是流式/非流式共用的还原状态机。非并发安全：一条响应流一个实例。
// 只做严格判定（allowed 为空即整体禁用）——textCallGW 仅在请求声明 tools 时
// 才构造本层，弱判定（形态检查）没有使用场景。
type xmlRepair struct {
	allowed   map[string]bool
	hold      string
	inBlock   bool
	seen      int
	rejected  int
	converted int
}

func newXMLRepair(allowed map[string]bool) *xmlRepair {
	return &xmlRepair{allowed: allowed}
}

func (r *xmlRepair) enabled() bool {
	return r != nil && len(r.allowed) > 0
}

func (r *xmlRepair) seenBlocks() int {
	if r == nil {
		return 0
	}
	return r.seen
}

func (r *xmlRepair) rejectedBlocks() int {
	if r == nil {
		return 0
	}
	return r.rejected
}

func (r *xmlRepair) convertedCalls() int {
	if r == nil {
		return 0
	}
	return r.converted
}

// feed 吃进一段正文增量，返回「应作为正文透出的部分」与「还原出的工具调用」。
// 不变量与 dsml.feed 相同：所有 feed 入参拼接 == 所有返回正文 + flush() +
// 被转换块的原文。
func (r *xmlRepair) feed(text string) (string, []xmlCall) {
	if !r.enabled() {
		return text, nil
	}
	s := r.hold + text
	r.hold = ""
	var emit strings.Builder
	var calls []xmlCall
	for {
		if !r.inBlock {
			i, truncated := xmlStartCandidate(s)
			if i < 0 {
				emit.WriteString(s)
				break
			}
			emit.WriteString(s[:i])
			if truncated {
				// 起点被增量边界截断：留到下一片再判定。
				r.hold = s[i:]
				break
			}
			s = s[i+len(xmlOpen):]
			r.inBlock = true
			continue
		}
		// 块态：先等 NAME 段闭合 '>'（NAME 不含 '>'，第一个 '>' 即段尾），
		// 再等块收锚 </function>。
		gt := strings.IndexByte(s, '>')
		if gt < 0 {
			if len(s) > xmlMaxNameBytes {
				// 名字段超长未闭合：畸形，原文回吐并退出块态。
				emit.WriteString(xmlOpen)
				emit.WriteString(s)
				r.inBlock = false
				break
			}
			r.hold = s
			break
		}
		name := strings.TrimSpace(s[:gt])
		rest := s[gt+1:]
		k := strings.Index(rest, xmlClose)
		if k < 0 {
			if len(rest) > xmlMaxBlockBytes {
				// 超长未闭合：不是标记，原文回吐并退出块态。
				emit.WriteString(xmlOpen)
				emit.WriteString(name)
				emit.WriteString(">")
				emit.WriteString(rest)
				r.inBlock = false
				break
			}
			r.hold = s
			break
		}
		inner := rest[:k]
		s = rest[k+len(xmlClose):]
		r.inBlock = false
		r.seen++
		if args, canon, ok := parseXMLBlock(name, inner, r.allowed); ok {
			calls = append(calls, xmlCall{Name: canon, Arguments: args})
			r.converted++
			continue
		}
		// 块内不是纯调用（含名单外工具名）：原文回吐，绝不吞字节。
		r.rejected++
		emit.WriteString(xmlOpen)
		emit.WriteString(name)
		emit.WriteString(">")
		emit.WriteString(inner)
		emit.WriteString(xmlClose)
	}
	return emit.String(), calls
}

// flush 在流结束时把未判定的尾部原文交还（未闭合块连同锚一起回吐，保持原文
// 形态——hold 内容是 xmlOpen 之后的部分，不含锚）。
func (r *xmlRepair) flush() string {
	if !r.enabled() {
		return ""
	}
	out := r.hold
	if r.inBlock {
		out = xmlOpen + r.hold
	}
	r.hold = ""
	r.inBlock = false
	return out
}

// xmlStartCandidate 返回 s 中最早「可能是 xmlOpen 起点」的下标：该位置之后
// 要么是完整的 "<function="（truncated=false），要么是其前缀——被增量边界
// 截断（truncated=true，调用方只 hold 不消耗）。没有候选返回 -1。
func xmlStartCandidate(s string) (int, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			continue
		}
		rest := s[i:]
		if strings.HasPrefix(rest, xmlOpen) {
			return i, false
		}
		if len(rest) < len(xmlOpen) && strings.HasPrefix(xmlOpen, rest) {
			return i, true
		}
	}
	return -1, false
}

// parseXMLBlock 解析 <function=NAME> 之后到 </function> 之前的块体。成功要求：
// 块内除 parameter 标记与空白外无别的字节；每个 parameter 闭合；工具名在名单里
// （含空名/畸形名拒绝）。参数值与 parseDSMLParams 同策略：先按 JSON 解析，
// 失败退化为原文字符串（保留换行——多行命令/代码正是字符串值本意）。
func parseXMLBlock(name, body string, allowed map[string]bool) (string, string, bool) {
	canon, ok := canonicalToolName(allowed, name)
	if !ok {
		return "", "", false
	}
	name = canon // 规范为声明名（与 textcall/DSML 同口径，G8）
	args := map[string]any{}
	pos := 0
	for {
		loc := xmlParamRe.FindStringSubmatchIndex(body[pos:])
		if loc == nil {
			break
		}
		if strings.TrimSpace(body[pos:pos+loc[0]]) != "" {
			return "", "", false // parameter 之前夹带正文
		}
		key := strings.TrimSpace(body[pos+loc[2] : pos+loc[3]])
		valStart := pos + loc[1]
		end := strings.Index(body[valStart:], xmlParamClose)
		if end < 0 || key == "" {
			return "", "", false // parameter 未闭合 / 空键
		}
		raw := body[valStart : valStart+end]
		pos = valStart + end + len(xmlParamClose)
		var v any
		if json.Unmarshal([]byte(strings.TrimSpace(raw)), &v) == nil {
			args[key] = v
		} else {
			args[key] = raw
		}
	}
	if strings.TrimSpace(body[pos:]) != "" {
		return "", "", false // 最后一个 parameter 之后夹带正文
	}
	out, err := json.Marshal(args)
	if err != nil {
		return "", "", false
	}
	return string(out), name, true
}

// xmlMessageToolCalls 把还原出的调用转成非流式 message.tool_calls（无 index）。
func xmlMessageToolCalls(calls []xmlCall) []any {
	out := make([]any, 0, len(calls))
	for i, call := range calls {
		out = append(out, map[string]any{
			"id":   fmt.Sprintf("call_%d_%d", time.Now().UnixNano(), i),
			"type": "function",
			"function": map[string]any{
				"name":      call.Name,
				"arguments": call.Arguments,
			},
		})
	}
	return out
}

// xmlRepairAggregated 在非流式聚合响应里把正文中的 XML 标记还原为 tool_calls。
// 只在「该 choice 没有结构化 tool_calls」且「finish_reason 为 stop」时生效；
// 与 dsmlRepairAggregated 的先后互斥由此条件天然保证（先跑的一旦改写，
// 后跑的一方自动跳过）。返回使用的修复器，调用方据 converted 记观测。
func xmlRepairAggregated(chat map[string]any, allowed map[string]bool) *xmlRepair {
	r := newXMLRepair(allowed)
	if !r.enabled() {
		return r
	}
	choices, ok := chat["choices"].([]any)
	if !ok {
		return r
	}
	for _, ci := range choices {
		c, ok := ci.(map[string]any)
		if !ok {
			continue
		}
		msg, ok := c["message"].(map[string]any)
		if !ok {
			continue
		}
		if tcs, ok := msg["tool_calls"].([]any); ok && len(tcs) > 0 {
			continue
		}
		if fr, _ := c["finish_reason"].(string); fr != "stop" {
			continue
		}
		text, _ := msg["content"].(string)
		if text == "" || !strings.Contains(text, xmlOpen) {
			continue
		}
		emit, calls := r.feed(text)
		emit += r.flush()
		if len(calls) == 0 {
			continue
		}
		msg["content"] = emit
		msg["tool_calls"] = xmlMessageToolCalls(calls)
		c["finish_reason"] = "tool_calls"
	}
	return r
}
