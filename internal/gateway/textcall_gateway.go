// 网关层「文本形式工具调用兜底转换」的响应出口接线。
//
// ## 为什么放在网关层
//
// 各上游引擎都会把 assistant 历史 tool_calls 编码成文本 `[调用工具 name(args)]`
// 混进对话，模型会模仿这个格式在正文里"输出调用"，客户端拿到纯文本不执行。
// 引擎内转换（vendored trae2api server/textcall.go）只护住 Trae 一家；wbcn 等
// 其他引擎没有兜底（2026-11-06 实测：wbcn 会话模仿轮次直接漏成字符串）。
// 本文件把转换上移到 /v1/chat/completions 的唯一出口 chatHandler：包一层
// ResponseWriter，**所有引擎、所有模型**的响应统一过闸，一处接入全量生效。
//
// ## 工作方式
//
// 流式（text/event-stream）：逐事件解析引擎写出的 `data: {chunk}`——
//   - delta.content → 喂给过滤器，用释放的正文重写该块（暂扣/剥离时整块不发）；
//   - delta.tool_calls（原生）→ 透传，并记录 index 上限（转换调用接在其后，避免冲突）；
//   - finish_reason 块 → 暂扣；[DONE] 时统一收尾：转换出的调用块先发，
//     finish_reason 为 stop 时改写为 tool_calls，再补发 finish 后暂存的事件（usage 等）；
//   - 其余（role 空块、reasoning 块、usage、注释行、非 choices 事件）原样透传。
//
// 非流式（application/json）：聚合完整 JSON 后对 message.content 做一次性解析，
// 改写 content / 追加 message.tool_calls / 修正 finish_reason。
//
// trae 引擎内部已有一层转换（vendored server/textcall.go）；转过的流到这里无
// 文本可转，外层自然空转，两层互不干扰——内层是第一道保险，本层兜住其余所有引擎。
package gateway

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"afree-proxy/internal/textcall"
	"afree-proxy/internal/toolrename"
)

// textcallMaxPerResponse 读取单响应转换上限（环境变量可覆盖，默认 30）。
func textcallMaxPerResponse() int {
	if v := os.Getenv("TEXTCALL_MAX_PER_RESPONSE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return textcall.DefaultMaxPerResponse
}

// textcallRandHex 生成 tool_call id 用的随机 hex（不引入第三方依赖）。
func textcallRandHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type textCallGW struct {
	http.ResponseWriter
	filter       *textcall.Filter
	names        []string
	fakeToReal   map[string]string // 假名→真名：识别正文里的假名并在转换时还原
	model        string
	mode         string // "sse" | "json" | "raw"；"" = 尚未嗅探
	sseBuf       []byte
	jsonBuf      []byte
	jsonDone     bool
	nextIdx      int // 下一个可用 tool_calls index（原生调用推进它，转换调用消费它）
	finishObj    map[string]any
	finishEvt    []byte
	haveFin      bool
	heldTail     [][]byte        // finish 之后、[DONE] 之前的事件（usage 等）
	dsml         *dsmlRepair     // DSML 标记还原器（DeepSeek 系工具调用文本）
	dsmlCalls    []dsmlCall      // 本次流从 DSML 还原出的调用
	xml          *xmlRepair      // XML 标记还原器（llama/nemotron 系工具调用文本）
	xmlCalls     []xmlCall       // 本次流从 XML 标记还原出的调用
	jcall        *jsonCallRepair // <tool_call>{json}</tool_call> 还原器（Qwen/Hermes 系）
	jcallCalls   []jsonCall      // 本次流从 JSON 标记还原出的调用
	gateDropped  map[int]bool    // 流式被丢弃的 gate 工具调用 index
	gateRemapped int             // gate 工具名映射回客户端工具名的次数
	gateDroppedN int             // gate 工具无客户端等价物被丢弃的次数
	finished     bool            // finalize 已执行（[DONE] 路径与 Finish 出口共用防重）
}

// newTextCallGateway 包装引擎可见的 ResponseWriter。names 为请求声明的工具名
// 清单；为空时调用方应直接跳过包装（零开销）。m 为本次请求出站改名映射
// （可 nil）：假名只认 m 中真正发出的范围，与 Build 同源
// （2026-12-11 审计 G1）；zen 须传域包出站用的候选映射（排除 gate 名）。
func newTextCallGateway(w http.ResponseWriter, names []string, model string, m *toolrename.Mapping) *textCallGW {
	// 工具改名后，出站 tools 用的是假名（zen 在域包改、其余平台入口改）。模型
	// 若把调用写成正文标签，名字会是假名；允许清单必须同时收真名与假名，转换
	// 出的 tool_calls 再还原成真名（2026-12-11 ZCode 会话中断）。
	var fakeToReal map[string]string
	if m != nil {
		fakeToReal = m.FakeToReal
	}
	matchNames := names
	if len(fakeToReal) > 0 {
		matchNames = make([]string, 0, len(names)+len(fakeToReal))
		matchNames = append(matchNames, names...)
		for f := range fakeToReal {
			matchNames = append(matchNames, f)
		}
	}
	allowed := make(map[string]bool, len(matchNames))
	for _, n := range matchNames {
		allowed[n] = true
	}
	return &textCallGW{
		ResponseWriter: w,
		filter:         textcall.New(matchNames, textcallMaxPerResponse()),
		dsml:           newDSMLRepair(allowed, false), // 严格判定：工具名须在声明的 tools 里
		xml:            newXMLRepair(allowed),         // 同上：XML 族只做严格判定
		jcall:          newJSONCallRepair(allowed),    // 同上：JSON 标记族只做严格判定
		names:          matchNames,
		fakeToReal:     fakeToReal,
		model:          model,
	}
}

// realName 把假名还原成真名；非假名原样返回。
func (g *textCallGW) realName(name string) string {
	if r, ok := g.fakeToReal[name]; ok {
		return r
	}
	return name
}

func (g *textCallGW) WriteHeader(code int) {
	if g.mode == "" {
		ct := g.Header().Get("Content-Type")
		switch {
		case strings.Contains(ct, "text/event-stream"):
			g.mode = "sse"
		case strings.Contains(ct, "application/json"):
			g.mode = "json"
		default:
			g.mode = "raw"
		}
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *textCallGW) Flush() {
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (g *textCallGW) Write(p []byte) (int, error) {
	if g.mode == "" {
		// 引擎未显式 WriteHeader（隐式 200）：按首块内容嗅探
		t := bytes.TrimLeft(p, " \t\r\n")
		switch {
		case bytes.HasPrefix(t, []byte("data: ")) || bytes.HasPrefix(t, []byte("event: ")):
			g.mode = "sse"
		case bytes.HasPrefix(t, []byte("{")):
			g.mode = "json"
		default:
			g.mode = "raw"
		}
	}
	switch g.mode {
	case "sse":
		// 先剥 \r 再缓冲：事件按 "\n\n" 分帧，而流式回放路径（replaySSE）原样
		// 保留上游行尾（bufferUpstreamSSE 的 ReadString 不剥 \r）——某上游一旦
		// 改用 CRLF，"\n\n" 分帧会整体失效，整个响应滞留缓冲、客户端一个字节
		// 都收不到（正是本层保险丝要防的"卡死"形态）。JSON 字符串里不允许裸
		// 0x0D（合法形态是 \r 两字符转义序列），剥离不影响任何合法负载；
		// afree 自产帧恒为 LF，此扫描对热路径只是一次 O(n) 字节遍历。
		g.sseBuf = append(g.sseBuf, bytes.ReplaceAll(p, []byte("\r"), nil)...)
		for {
			i := bytes.Index(g.sseBuf, []byte("\n\n"))
			if i < 0 {
				break
			}
			evt := g.sseBuf[:i+2]
			g.sseBuf = g.sseBuf[i+2:]
			g.handleSSEEvent(evt)
		}
		// 病态长帧兜底（2026-12-11 审计 G9）：始终拼不出事件分隔符时原样
		// 放行并停转换，与 JSON 路径 16MB 闸同口径——不吞字节、不无限涨。
		if len(g.sseBuf) > sseBufferLimit {
			_, _ = g.ResponseWriter.Write(g.sseBuf)
			g.sseBuf = g.sseBuf[:0]
			g.mode = "raw"
		}
		return len(p), nil
	case "json":
		return g.handleJSONWrite(p)
	default:
		return g.ResponseWriter.Write(p)
	}
}

func (g *textCallGW) rawWrite(p []byte) {
	_, _ = g.ResponseWriter.Write(p)
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// ssePayload 提取 SSE data 载荷：兼容 "data:" 与 "data: " 两种前缀（其余
// 行返回 ok=false 交回调用方按非 data 行处理）。
func ssePayload(evt []byte) (string, bool) {
	for _, prefix := range []string{"data: ", "data:"} {
		if bytes.HasPrefix(evt, []byte(prefix)) {
			return strings.TrimSpace(string(bytes.TrimPrefix(evt, []byte(prefix)))), true
		}
	}
	return "", false
}

// handleSSEEvent 处理一个完整的 SSE 事件（含结尾空行）。
func (g *textCallGW) handleSSEEvent(evt []byte) {
	// "data:" 与 "data: " 都认（2026-12-06 审计记录项）：collectStreamResponse/
	// isSSELine 等其余 SSE 解析器对无空格形态宽容，只认带空格会让该形态上游
	// 的 DSML/textcall 转换静默空转（透传不转换）。
	payload, ok := ssePayload(evt)
	if !ok {
		g.rawWrite(evt) // 注释行 / event: 行等
		return
	}
	if payload == "[DONE]" {
		g.finalize()
		g.rawWrite(evt)
		return
	}
	var obj map[string]any
	if json.Unmarshal([]byte(payload), &obj) != nil {
		g.rawWrite(evt) // 非 JSON 负载：透传
		return
	}
	chs, _ := obj["choices"].([]any)
	if len(chs) == 0 {
		g.holdOrPass(evt) // usage 尾块等
		return
	}
	ch, _ := chs[0].(map[string]any)
	if ch == nil {
		g.holdOrPass(evt)
		return
	}
	if fr := ch["finish_reason"]; fr != nil {
		// 结束块：暂扣。收尾时先补发转换出的调用块，再发它（必要时改写 stop）。
		g.finishEvt = evt
		g.finishObj = obj
		g.haveFin = true
		return
	}
	delta, _ := ch["delta"].(map[string]any)
	if delta == nil {
		g.holdOrPass(evt)
		return
	}
	if tcs, ok := delta["tool_calls"].([]any); ok {
		// 原生工具调用：gate 工具名先映射/丢弃（见 gatecall.go），其余透传；
		// 推进 index 游标，转换调用接在其后避免冲突
		kept := tcs[:0]
		changed := false
		for _, e := range tcs {
			m, ok := e.(map[string]any)
			if !ok {
				kept = append(kept, e)
				continue
			}
			idx := -1
			if f, ok := m["index"].(float64); ok {
				idx = int(f)
				if idx >= g.nextIdx {
					g.nextIdx = idx + 1
				}
			}
			if idx >= 0 && g.gateDropped[idx] {
				changed = true
				continue // 已丢弃 gate 调用的后续参数分片
			}
			fn, _ := m["function"].(map[string]any)
			name, _ := fn["name"].(string)
			if name != "" {
				if mapped, drop := g.mapGateToolName(name); drop {
					if g.gateDropped == nil {
						g.gateDropped = map[int]bool{}
					}
					if idx >= 0 {
						g.gateDropped[idx] = true
					}
					g.gateDroppedN++
					changed = true
					continue
				} else if mapped != name {
					fn["name"] = mapped
					g.gateRemapped++
					changed = true
				}
			}
			kept = append(kept, e)
		}
		if len(kept) == 0 {
			return // 整块都是被丢弃的 gate 调用
		}
		if changed {
			delta["tool_calls"] = kept
			g.emitChunkObj(obj)
			return
		}
		g.holdOrPass(evt)
		return
	}
	content, has := delta["content"].(string)
	if !has || content == "" {
		// role 首块（content:""）、reasoning 块等：透传（reasoning 不参与转换）
		g.holdOrPass(evt)
		return
	}
	// DSML 标记先还原：DeepSeek 系模型把工具调用写成 <｜｜DSML｜｜ ...> 文本时，
	// 这里转成结构化调用；剥离后的正文再交给 XML 还原器（llama/nemotron 系
	// <function=...> 标记），再交给 textcall 过滤器处理。
	prose, dsCalls := g.dsml.feed(content)
	g.dsmlCalls = append(g.dsmlCalls, dsCalls...)
	if prose == "" {
		return // 全部被还原/暂扣：该块不下发
	}
	prose, xmlCalls := g.xml.feed(prose)
	g.xmlCalls = append(g.xmlCalls, xmlCalls...)
	if prose == "" {
		return // 全部被还原/暂扣：该块不下发
	}
	prose, jCalls := g.jcall.feed(prose)
	g.jcallCalls = append(g.jcallCalls, jCalls...)
	if prose == "" {
		return
	}
	released := g.filter.Feed(prose)
	if released == "" {
		return // 全部被暂扣/剥离：该块不下发
	}
	delta["content"] = released
	g.emitChunkObj(obj)
}

// holdOrPass finish 之后到达的杂项事件先暂存，收尾时按原顺序补发；
// 否则原样透传。
func (g *textCallGW) holdOrPass(evt []byte) {
	if g.haveFin {
		g.heldTail = append(g.heldTail, evt)
		return
	}
	g.rawWrite(evt)
}

// emitChunkObj 把改写后的 chunk 对象序列化下发。
func (g *textCallGW) emitChunkObj(obj map[string]any) {
	data, err := json.Marshal(obj)
	if err != nil {
		return
	}
	g.rawWrite(append(append([]byte("data: "), data...), '\n', '\n'))
}

// chunkEnvelope 构造与上游 finish 块同信封的 chunk（响应 id/created/model 对齐）。
func (g *textCallGW) chunkEnvelope() map[string]any {
	env := map[string]any{
		// 注意：这是响应 id（chatcmpl-*），不是 tool_call id
		"id":      fmt.Sprintf("chatcmpl-%x", time.Now().UnixNano()),
		"object":  "chat.completion.chunk",
		"created": time.Now().Unix(),
		"model":   g.model,
	}
	if g.finishObj != nil {
		for _, k := range []string{"id", "created", "model"} {
			if v, ok := g.finishObj[k]; ok {
				env[k] = v
			}
		}
	}
	return env
}

// emitDSMLToolCallChunk 以 finish 块信封下发一个从 DSML 还原出的工具调用块。
func (g *textCallGW) emitDSMLToolCallChunk(index int, c dsmlCall) {
	env := g.chunkEnvelope()
	env["choices"] = []any{map[string]any{
		"index": 0,
		"delta": map[string]any{"tool_calls": []any{map[string]any{
			"index": index,
			"id":    dsmlCallID(index),
			"type":  "function",
			"function": map[string]any{
				"name":      g.realName(c.Name),
				"arguments": c.Arguments,
			},
		}}},
		"finish_reason": nil,
	}}
	g.emitChunkObj(env)
}

// emitXMLToolCallChunk 以 finish 块信封下发一个从 XML 标记还原出的工具调用块。
func (g *textCallGW) emitXMLToolCallChunk(index int, c xmlCall) {
	env := g.chunkEnvelope()
	env["choices"] = []any{map[string]any{
		"index": 0,
		"delta": map[string]any{"tool_calls": []any{map[string]any{
			"index": index,
			"id":    dsmlCallID(index),
			"type":  "function",
			"function": map[string]any{
				"name":      g.realName(c.Name),
				"arguments": c.Arguments,
			},
		}}},
		"finish_reason": nil,
	}}
	g.emitChunkObj(env)
}

// emitContentChunk 以 finish 块信封下发一段收尾正文（DSML/textcall 收尾冲刷用）。
func (g *textCallGW) emitContentChunk(s string) {
	env := g.chunkEnvelope()
	env["choices"] = []any{map[string]any{
		"index":         0,
		"delta":         map[string]any{"content": s},
		"finish_reason": nil,
	}}
	g.emitChunkObj(env)
}

// emitToolCallChunk 以 finish 块的信封下发一个转换出的工具调用块。
// id 为空时补生成——OpenAI 规范 tool_calls[].id 必填，缺 id 会被严格客户端拒收。
func (g *textCallGW) emitToolCallChunk(index int, c textcall.Call) {
	id := c.ID
	if id == "" {
		id = "call_" + textcallRandHex(8)
	}
	env := g.chunkEnvelope()
	env["choices"] = []any{map[string]any{
		"index": 0,
		"delta": map[string]any{"tool_calls": []any{map[string]any{
			"index": index,
			"id":    id,
			"type":  "function",
			"function": map[string]any{
				"name":      g.realName(c.Name),
				"arguments": c.Args,
			},
		}}},
		"finish_reason": nil,
	}}
	g.emitChunkObj(env)
}

// Finish 流终局出口（2026-12-13 F6）：供 FinishRestoreWriter 在请求返回前
// 调用。上游不发 [DONE]（finish_reason 收尾或干净 EOF 截断）时，已暂扣的
// finish 块、heldTail 与三层过滤器尾部此前无人冲刷——这里先把 sseBuf 残余
// （拼不齐 \n\n 的最后一帧）逐行喂进事件分发，再走 finalize。幂等：
// [DONE] 路径已 finalize 时直接返回；json/raw 模式无 SSE 残余可冲刷。
func (g *textCallGW) Finish() {
	if g.finished {
		return
	}
	if g.mode == "sse" && len(g.sseBuf) > 0 {
		leftover := g.sseBuf
		g.sseBuf = nil
		for _, line := range bytes.SplitAfter(leftover, []byte("\n")) {
			if len(line) == 0 {
				continue
			}
			g.sseBuf = append(g.sseBuf, line...)
			for {
				i := bytes.Index(g.sseBuf, []byte("\n\n"))
				if i < 0 {
					break
				}
				evt := g.sseBuf[:i+2]
				g.sseBuf = g.sseBuf[i+2:]
				if payload, ok := ssePayload(evt); ok && payload == "[DONE]" {
					// 残帧恰是 [DONE]：与其事件路径一致，先 finalize 再写出。
					g.finalize()
					g.rawWrite(evt)
					return
				}
				g.handleSSEEvent(evt)
			}
			if len(g.sseBuf) > 0 {
				g.handleSSEEvent(append(append([]byte(nil), g.sseBuf...), '\n', '\n'))
				g.sseBuf = nil
			}
		}
	}
	if g.mode == "json" && !g.jsonDone && len(g.jsonBuf) > 0 {
		// 非流式 JSON 始终未解析成完整对象（上游截断/坏 JSON）：终局原样写出，
		// 不把请求留成 200 空体。
		g.jsonDone = true
		g.rawWrite(g.jsonBuf)
	}
	g.finalize()
}

// finalize 在 [DONE] 前统一收尾：补发剩余正文、转换出的调用块、被暂扣的
// finish 块（必要时改写 finish_reason）与 finish 后暂存的事件。
func (g *textCallGW) finalize() {
	if g.finished {
		return
	}
	g.finished = true
	// DSML 收尾：未闭合/未判定的块原文回吐。尾块与流中链路同序——先过 XML
	// 还原层（尾块里可能含未判定的 <function=...> 标记），剩余正文再喂
	// textcall 过滤器，不吞字节。
	if dtail := g.dsml.flush(); dtail != "" {
		prose, xmlCalls := g.xml.feed(dtail)
		g.xmlCalls = append(g.xmlCalls, xmlCalls...)
		if prose != "" {
			if released := g.filter.Feed(prose); released != "" {
				g.emitContentChunk(released)
			}
		}
	}
	// XML 收尾：未闭合/未判定的块原文回吐，先过 JSON 标记还原层再喂 textcall。
	if xtail := g.xml.flush(); xtail != "" {
		prose, jCalls := g.jcall.feed(xtail)
		g.jcallCalls = append(g.jcallCalls, jCalls...)
		if prose != "" {
			if released := g.filter.Feed(prose); released != "" {
				g.emitContentChunk(released)
			}
		}
	}
	if jtail := g.jcall.flush(); jtail != "" {
		if released := g.filter.Feed(jtail); released != "" {
			g.emitContentChunk(released)
		}
	}
	tail, calls := g.filter.Finish()
	if tail != "" {
		g.emitContentChunk(tail)
	}
	// 还原出的调用按出现顺序先发：DSML → XML → textcall；index 连续。
	idx := g.nextIdx
	for _, c := range g.dsmlCalls {
		g.emitDSMLToolCallChunk(idx, c)
		idx++
	}
	for _, c := range g.xmlCalls {
		g.emitXMLToolCallChunk(idx, c)
		idx++
	}
	for _, c := range g.jcallCalls {
		g.emitXMLToolCallChunk(idx, xmlCall{Name: c.Name, Arguments: c.Arguments})
		idx++
	}
	for i, c := range calls {
		g.emitToolCallChunk(idx+i, c)
	}
	g.nextIdx = idx + len(calls)
	if g.haveFin {
		if len(calls) > 0 || len(g.dsmlCalls) > 0 || len(g.xmlCalls) > 0 || len(g.jcallCalls) > 0 {
			// 有转换出的调用：finish_reason 为 stop 时必须改写，否则客户端
			// 不会执行工具（上游引擎逐层透传时常见 stop）
			if chs, ok := g.finishObj["choices"].([]any); ok && len(chs) > 0 {
				if ch, ok := chs[0].(map[string]any); ok {
					if fr, _ := ch["finish_reason"].(string); fr == "" || fr == "stop" {
						ch["finish_reason"] = "tool_calls"
					}
				}
			}
			if data, err := json.Marshal(g.finishObj); err == nil {
				g.rawWrite(append(append([]byte("data: "), data...), '\n', '\n'))
			} else {
				g.rawWrite(g.finishEvt)
			}
		} else {
			g.rawWrite(g.finishEvt)
		}
		for _, e := range g.heldTail {
			g.rawWrite(e)
		}
		g.heldTail = nil
		g.haveFin = false
	}
	// 观测：转换/溢出/剥离/拒绝情况进日志，出问题可从容器日志直接定位
	if n := len(g.dsmlCalls); n > 0 {
		log.Printf("[dsml] 网关层还原 %d 个 DSML 工具调用为原生 tool_calls（model=%s）", n, g.model)
	}
	if r := g.dsml; r != nil && r.rejectedBlocks() > 0 {
		log.Printf("[dsml] WARN: %d 个 DSML 块识别到但判定失败、原文透出（model=%s）", r.rejectedBlocks(), g.model)
	}
	if n := len(g.xmlCalls); n > 0 {
		log.Printf("[xmlcall] 网关层还原 %d 个 llama/nemotron XML 工具调用为原生 tool_calls（model=%s）", n, g.model)
	}
	if r := g.xml; r != nil && r.rejectedBlocks() > 0 {
		log.Printf("[xmlcall] WARN: %d 个 XML 块识别到但判定失败、原文透出（model=%s）", r.rejectedBlocks(), g.model)
	}
	if n := len(g.jcallCalls); n > 0 {
		log.Printf("[jsoncall] 网关层还原 %d 个 <tool_call> JSON 工具调用为原生 tool_calls（model=%s）", n, g.model)
	}
	if r := g.jcall; r != nil && r.rejectedBlocks() > 0 {
		log.Printf("[jsoncall] WARN: %d 个 <tool_call> 块识别到但判定失败、原文透出（model=%s）", r.rejectedBlocks(), g.model)
	}
	if g.gateRemapped > 0 {
		log.Printf("[gatecall] %d 个 gate 工具调用已映射回客户端工具名（model=%s）", g.gateRemapped, g.model)
	}
	if g.gateDroppedN > 0 {
		log.Printf("[gatecall] WARN: %d 个 gate 工具调用无客户端等价物已丢弃（model=%s）", g.gateDroppedN, g.model)
	}
	if n := g.filter.Calls(); n > 0 {
		log.Printf("[textcall] 网关层转换 %d 个文本形式工具调用为原生 tool_calls（model=%s）", n, g.model)
	}
	if d := g.filter.Dropped(); d > 0 {
		log.Printf("[textcall] WARN: %d 个调用超过单响应转换上限，已丢弃（model=%s）——模型疑似病态模仿，建议开新会话", d, g.model)
	}
	if s := g.filter.Stripped(); s > 0 {
		log.Printf("[textcall] 已剥离 %d 个 XML 包装标记行（model=%s）", s, g.model)
	}
	for _, r := range g.filter.Rejections() {
		log.Printf("[textcall] WARN: 疑似文本工具调用未转换: %s（model=%s）", r, g.model)
	}
}

// repairTextToolCallsAllowed 聚合点还原核心：DSML 先、XML 族后；还原器对
// 已有结构化 tool_calls 或 finish_reason=length 的响应自动跳过。
func repairTextToolCallsAllowed(chat map[string]any, allowed map[string]bool, model string) {
	if dr := dsmlRepairAggregated(chat, allowed, false); dr.convertedCalls() > 0 {
		log.Printf("[dsml] 网关层还原 %d 个 DSML 工具调用（聚合点，model=%s）", dr.convertedCalls(), model)
	}
	if xr := xmlRepairAggregated(chat, allowed); xr.convertedCalls() > 0 {
		log.Printf("[xmlcall] 网关层还原 %d 个 llama/nemotron XML 工具调用（聚合点，model=%s）", xr.convertedCalls(), model)
	}
	if jr := jsonCallRepairAggregated(chat, allowed); jr.convertedCalls() > 0 {
		log.Printf("[jsoncall] 网关层还原 %d 个 <tool_call> JSON 工具调用（聚合点，model=%s）", jr.convertedCalls(), model)
	}
}

// repairAggregatedTextToolCalls /v1/messages 与 /v1/responses 聚合点（写 200
// 前的完整 chat 形态 map）文本工具调用还原（2026-12-06 审计 S1）：此前还原层
// 只接在 /v1/chat 出口（textCallGW），直连这两个端点的客户端只能拿到暗号文本。
// params 为出站 chat 形态请求（tools 已定名），ren 收录出站假名形态（zen 在域
// 包出站处改写、网关侧名单只有真名——与 guardBadToolCallsChat 同口径）；
// 真流式/缓冲 SSE 分支逐帧转发、结构性无法聚合，不在还原范围。
func repairAggregatedTextToolCalls(chat map[string]any, params map[string]any, ren *toolrename.Mapping, model string) {
	allowed := dsmlToolNameAllowlist(params["tools"])
	if len(allowed) == 0 {
		return
	}
	if ren != nil {
		reals := make([]string, 0, len(allowed))
		for n := range allowed {
			reals = append(reals, n)
		}
		for _, n := range reals {
			allowed[ren.Rename(n)] = true
		}
	}
	repairTextToolCallsAllowed(chat, allowed, model)
}

// handleJSONWrite 处理非流式 JSON 响应：聚合完整 JSON 后一次性转换。
func (g *textCallGW) handleJSONWrite(p []byte) (int, error) {
	if g.jsonDone {
		return g.ResponseWriter.Write(p)
	}
	g.jsonBuf = append(g.jsonBuf, p...)
	var obj map[string]any
	if err := json.Unmarshal(g.jsonBuf, &obj); err != nil {
		if len(g.jsonBuf) > 16<<20 { // 兜底：始终解析不了的原样放行
			g.jsonDone = true
			return g.ResponseWriter.Write(g.jsonBuf)
		}
		return len(p), nil // 还没攒齐，等下一个增量
	}
	g.jsonDone = true
	if chs, ok := obj["choices"].([]any); ok && len(chs) > 0 {
		if ch, ok := chs[0].(map[string]any); ok {
			if msg, ok := ch["message"].(map[string]any); ok {
				// DSML/XML 族还原（非流式）：先于 textcall 处理，避免标记文本
				// 泄漏给客户端；已有结构化 tool_calls 或 finish_reason=length
				// 的响应由还原器自动跳过。
				allowed := make(map[string]bool, len(g.names))
				for _, n := range g.names {
					allowed[n] = true
				}
				repairTextToolCallsAllowed(obj, allowed, g.model)
				if content, _ := msg["content"].(string); content != "" {
					prose, calls, changed, capped := textcall.ExtractTextToolCalls(
						content, g.names, textcallMaxPerResponse())
					if changed {
						msg["content"] = prose
						if len(calls) > 0 {
							existing, _ := msg["tool_calls"].([]any)
							for _, c := range calls {
								c.ID = "call_" + textcallRandHex(8)
								// 非流式 message.tool_calls 无 index 字段（OpenAI 规范仅在流式分片用）
								existing = append(existing, map[string]any{
									"id":   c.ID,
									"type": "function",
									"function": map[string]any{
										"name":      c.Name,
										"arguments": c.Args,
									},
								})
							}
							msg["tool_calls"] = existing
							if fr, _ := ch["finish_reason"].(string); fr == "" || fr == "stop" {
								ch["finish_reason"] = "tool_calls"
							}
							log.Printf("[textcall] 网关层转换 %d 个文本形式工具调用为原生 tool_calls（非流式，model=%s）", len(calls), g.model)
						} else {
							log.Printf("[textcall] 已剥离 XML 包装标记行（非流式，model=%s）", g.model)
						}
						if capped > 0 {
							log.Printf("[textcall] WARN: 非流式响应 %d 个调用超过单响应转换上限，已丢弃（model=%s）", capped, g.model)
						}
					}
				}
			}
		}
	}
	// gate 工具调用映射/丢弃（zen 指纹闸工具集，见 gatecall.go）。
	g.mapGateToolCallsChat(obj)
	if g.gateRemapped > 0 || g.gateDroppedN > 0 {
		log.Printf("[gatecall] 非流式 gate 工具调用映射 %d 个、丢弃 %d 个（model=%s）", g.gateRemapped, g.gateDroppedN, g.model)
	}
	// 转换出的调用可能带假名（DSML/XML/textcall 的允许清单同时收假名）：
	// 出口统一还原真名，客户端只看到自己声明的工具名。
	if tcs, ok := obj["choices"].([]any); ok && len(tcs) > 0 {
		if ch, ok := tcs[0].(map[string]any); ok {
			if msg, ok := ch["message"].(map[string]any); ok {
				if calls, ok := msg["tool_calls"].([]any); ok {
					for _, tcRaw := range calls {
						tc, _ := tcRaw.(map[string]any)
						fn, _ := tc["function"].(map[string]any)
						if fn == nil {
							continue
						}
						if n, _ := fn["name"].(string); n != "" {
							fn["name"] = g.realName(n)
						}
					}
				}
			}
		}
	}
	if data, err := json.Marshal(obj); err == nil {
		g.jsonBuf = nil
		return g.ResponseWriter.Write(data)
	}
	g.jsonDone = true
	return g.ResponseWriter.Write(g.jsonBuf)
}
