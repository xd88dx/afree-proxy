package gateway

// 网关流式缓冲转发/聚合/非流式收尾（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/cline"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/reqlog"
	"afree-proxy/internal/toolrename"
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

// ---- cline 流式缓冲转发 + 中断重试 ----
// 背景：上游 cline 流中断率极高（实测 24h 内 61%），旧直通路径把截断流发
// 给下游后，error 事件被 newapi→openai SDK 链路吞掉，客户端（hermes 等
// agent）把半截文本当正常完成 → "伪完成"、任务静默停止。
// 方案：上游 SSE 先完整缓冲、拿到 finish/[DONE] 才整体回放；中途断流则
// 换账号重试整个请求（沿用现有 failover 通道，每账号仍走自己的绑定出口，
// 隔离语义不变）。代价：免费账号 prompt 重复计费 + 每次重试数秒延迟。

var reqIDSeq atomic.Uint64

func newReqID() string {
	return fmt.Sprintf("%x-%d", time.Now().UnixNano()&0xffffff, reqIDSeq.Add(1))
}

// sseBufferLimit 单次尝试的上游 SSE 缓冲上限。cline 响应通常 <100KB，
// 16MB 是极端防御值：超限说明响应异常巨大，重试无意义。
const sseBufferLimit = 16 << 20

// readBodyBounded 带上限的全量读：超过 limit 视为上游异常输出，返回错误
// 而不是把请求内存吃穿——与 bufferUpstreamSSE 的 sseBufferLimit 同一防御，
// 供各缓冲分支统一使用（2026-12-07 审计 #6：此前 io.ReadAll 无界）。
func readBodyBounded(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("upstream body exceeds %d bytes limit", limit)
	}
	return b, nil
}

// decodeUpstreamJSON 有界解码上游 JSON：与 readBodyBounded 同口径，防止无界
// 响应体把进程内存吃穿。
func decodeUpstreamJSON(r io.Reader, limit int64, out any) error {
	b, err := readBodyBounded(r, limit)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

// cappedSSEReader 读前计数限幅（F4）：累计读满 left 后返回错误，单行拼装
// 在 ReadString 层面即被拦住。left 取 limit+1 与 readBodyBounded 同口径。
type cappedSSEReader struct {
	r    io.Reader
	left int64
}

func (c *cappedSSEReader) Read(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, fmt.Errorf("sse buffer limit %d exceeded", sseBufferLimit)
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	return n, err
}

// upstreamJSONError 非流式上游 JSON 的 error 键上抛（2026-12-13 F1）：
// 与 collectStreamResponse 的非 SSE 分支同口径——否则上游 200 回
// {"error":{...}} 会被原样当成功下发。解包后/解包前双查：外层 obj 与
// 内层 data 都查。返回非空即错误文案。
func upstreamJSONError(obj map[string]any) string {
	check := func(m map[string]any) string {
		if m == nil {
			return ""
		}
		e, ok := m["error"]
		if !ok || e == nil {
			return ""
		}
		if em, ok := e.(map[string]any); ok {
			if msg, _ := em["message"].(string); msg != "" {
				return msg
			}
		}
		return strings.TrimSpace(fmt.Sprint(e))
	}
	if msg := check(obj); msg != "" {
		return msg
	}
	if d, ok := obj["data"].(map[string]any); ok {
		return check(d)
	}
	return ""
}

// bufferUpstreamSSE 完整读一份上游 SSE，不向客户端写任何字节。
// 返回：原始行（保持逐字透传的回放保真度）、usage（成功时记账用）、
// complete（看到 finish_reason 非空或 [DONE]）、中断错误。
// bufferedSSEComplete 对已缓冲（[]byte/[]string）的 SSE 体判终局完整性：
// 见到 finish_reason 非空或 [DONE] 且无帧内 error 才算 complete。与
// bufferUpstreamSSE 的流式判据同口径，供“先 readBodyBounded 再写的缓冲分支”
// 在写头前上抛截断/错误帧（2026-12-13 F1）。
func bufferedSSEComplete(lines []string) (complete bool, frameErr string) {
	_, frameErr = scanBufferedSSE(lines)
	for _, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		payload := strings.TrimSpace(trimmed[5:])
		if payload == "[DONE]" {
			complete = true
			continue
		}
		if payload == "" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		if d, ok := obj["data"].(map[string]any); ok {
			if _, has := d["choices"]; has {
				obj = d
			}
		}
		if chs, ok := obj["choices"].([]any); ok {
			for _, c := range chs {
				if cm, ok := c.(map[string]any); ok && cm["finish_reason"] != nil {
					complete = true
				}
			}
		}
	}
	if frameErr != "" {
		complete = false
	}
	// 非 SSE 首行（纯 JSON 错误体/垃圾）无任何 complete 信号 → incomplete，
	// 由调用方按上游错误改判 502（与 collectStreamResponse 首行判据同口径）。
	return complete, frameErr
}

func bufferUpstreamSSE(body io.Reader) (lines []string, usage map[string]any, complete bool, brk error) {
	total := 0
	// 读前限幅（2026-12-13 F4）：计数 reader 在拼行前拦截——单行无换行时
	// ReadString 会先把整行拼进内存，事后判 total 拦不住无界单行。
	reader := bufio.NewReader(&cappedSSEReader{r: body, left: sseBufferLimit + 1})
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				// 干净 EOF：若已看到 finish/[DONE] 即完整；否则视为中断
				if strings.TrimSpace(line) != "" {
					lines = append(lines, line)
					total += len(line)
				}
				if !complete {
					brk = io.ErrUnexpectedEOF
				}
				return lines, usage, complete, brk
			}
			// 真实读错误（连接重置/取消等）
			return lines, usage, false, err
		}
		total += len(line)
		if total > sseBufferLimit {
			return lines, usage, false, fmt.Errorf("sse buffer limit %d exceeded", sseBufferLimit)
		}
		lines = append(lines, line)

		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		payload := strings.TrimSpace(trimmed[5:])
		switch {
		case payload == "[DONE]":
			complete = true
		case payload != "":
			var obj map[string]any
			if json.Unmarshal([]byte(payload), &obj) != nil {
				continue
			}
			// 部分 cline 响应包 {data:{...}}，与直通路径同款解包
			if d, ok := obj["data"].(map[string]any); ok {
				if _, has := d["choices"]; has {
					obj = d
				}
			}
			if u, ok := obj["usage"].(map[string]any); ok && len(u) > 0 {
				usage = u
			}
			if choices, ok := obj["choices"].([]any); ok {
				for _, c := range choices {
					cm, ok := c.(map[string]any)
					if !ok {
						continue
					}
					if fr := cm["finish_reason"]; fr != nil {
						complete = true
					}
				}
			}
		}
	}
}

// streamAttemptFn 一次上游尝试：返回响应与该次尝试的记账回调（绑定本次
// 实际服务的账号/key，由各平台 attempt 闭包构造）。
type streamAttemptFn func(ctx context.Context) (*http.Response, func(map[string]any), error)

// scanBufferedSSE 从缓冲的 SSE 行里提取自愈记账所需的两件事：
// 上游自报的 model（取最后一个非空值，{data:{...}} 包裹形态先解包）与
// 帧内 error 事件的 message（流式路径错误帧会原样转发给客户端，这里只负责
// 让记账知道它发生过）。都不存在时返回空串。
func scanBufferedSSE(lines []string) (servedModel, frameErr string) {
	for _, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		payload := strings.TrimSpace(trimmed[5:])
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		if d, ok := obj["data"].(map[string]any); ok {
			if _, has := d["choices"]; has {
				obj = d
			}
		}
		if m, ok := obj["model"].(string); ok && m != "" {
			servedModel = m
		}
		if e, ok := obj["error"]; ok && e != nil {
			msg := ""
			if em, ok := e.(map[string]any); ok {
				msg, _ = em["message"].(string)
			}
			if msg == "" {
				msg = strings.TrimSpace(fmt.Sprint(e))
			}
			if msg != "" && msg != "<nil>" {
				frameErr = msg
			}
		}
	}
	return servedModel, frameErr
}

// bufferedSSEHasContent 判断缓冲 SSE 里是否吐过客户端可见的正文（文本/推理/
// 工具调用）。纯 error 帧缓冲（心跳注释 + error 帧 + [DONE]，连 role 占位都
// 没有）不算内容——网关据此把伪成功改判 502（见 handleStreamBufferedGeneric）。
// role 占位块（content 为空串）与 usage 帧不算；anthropic 形态按 content_block
// 帧判定。
func bufferedSSEHasContent(lines []string) bool {
	for _, ln := range lines {
		trimmed := strings.TrimSpace(ln)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		payload := strings.TrimSpace(trimmed[5:])
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		if d, ok := obj["data"].(map[string]any); ok {
			if _, has := d["choices"]; has {
				obj = d
			}
		}
		if choices, ok := obj["choices"].([]any); ok {
			for _, c := range choices {
				cm, ok := c.(map[string]any)
				if !ok {
					continue
				}
				if sseDeltaHasContent(cm["delta"]) || sseDeltaHasContent(cm["message"]) {
					return true
				}
			}
		}
		if t, _ := obj["type"].(string); strings.HasPrefix(t, "content_block") {
			return true
		}
	}
	return false
}

// sseDeltaHasContent 判定单个 delta/message 对象是否携带非空正文/推理/工具调用。
func sseDeltaHasContent(v any) bool {
	dm, ok := v.(map[string]any)
	if !ok {
		return false
	}
	if s, _ := dm["content"].(string); s != "" {
		return true
	}
	if s, _ := dm["reasoning_content"].(string); s != "" {
		return true
	}
	if tc, ok := dm["tool_calls"].([]any); ok && len(tc) > 0 {
		return true
	}
	return false
}

// handleStreamBufferedGeneric 流式出口（2026-12-05 改为模式闸）：
//   - STREAM_ATTEMPT 非空（StreamBuffered）：上游 SSE 先完整缓冲、拿 finish/
//     [DONE] 才回放；中途断流整单重试；写 200 前过守卫（坏工具调用 / freepi
//     拒绝 / 纯错误帧）。
//   - 为空：单次尝试、真流式逐帧转发，不缓冲、不重试、不做前置守卫。
func handleStreamBufferedGeneric(w http.ResponseWriter, r *http.Request, plat string, params map[string]any, attempt streamAttemptFn, forceBuffer ...bool) {
	model, _ := params["model"].(string)
	forced := len(forceBuffer) > 0 && forceBuffer[0]
	if !StreamBuffered() && !forced {
		liveChatAttempt(w, r, plat, model, params, attempt)
		return
	}
	rid := newReqID()
	toolCount := 0
	if tools, ok := params["tools"].([]any); ok {
		toolCount = len(tools)
	}
	log.Printf("  [%s] client(%s): stream=true (buffered) tools=%d model=%s", rid, plat, toolCount, model)

	var lastBrk error
	for n := 1; n <= StreamMaxAttempts(); n++ {
		if r.Context().Err() != nil {
			log.Printf("  [%s] client gone before attempt %d, abort", rid, n)
			return
		}
		resp, usageFn, err, cancel := hedgedAttempt(r.Context(), plat, attempt)
		if err != nil {
			cancel()
			log.Printf("  [%s] %s attempt %d/%d api error: %v", rid, plat, n, StreamMaxAttempts(), err)
			// zen 的 429 透传给客户端退避；cline 等平台错误非 zenHTTPError，仍回 502；
			// 上下文溢出签名统一改写 400 context_length_exceeded（见 context_overflow.go）
			writeUpstreamAPIError(w, model, err, zenClientErrorStatus(err))
			return
		}
		lines, usage, complete, brk := bufferUpstreamSSE(resp.Body)
		resp.Body.Close()
		cancel()
		if complete {
			// 只把成功这次的上游消耗记账（中断的尝试不重复记账）。
			// usage 为 nil 时也要调用：usageTokens 会退回入站请求估算兜底，
			// 上游末帧没给 usage 不能记成 0（2026-10-29）。
			if usageFn != nil {
				usageFn(usage)
			}
			if n > 1 {
				log.Printf("  [%s] %s attempt %d/%d recovered after %d break(s)", rid, plat, n, StreamMaxAttempts(), n-1)
				reqlog.SetUpstreamNote(r.Context(), fmt.Sprintf("%d次中断已重试", n-1))
			}
			// 模型级自愈记账（上游 2026-11-08 修复的本地等价实现）：流式是
			// 客户端主力路径，success 只在非流式聚合分支记的话，一个到过阈值
			// 的模型 streak 永远清不掉——之后每次模型级错误都再冷却 30 分钟。
			// 优先帧内自报 model（上游真实服务的模型）；帧内缺失时按两种键
			// 形态回查 cline 缓存（zen 等其他平台不在该缓存，no-op）。帧内
			// error 事件已随流原样转发给客户端，此处按模型级失败记账。
			served, frameErr := scanBufferedSSE(lines)
			if served == "" {
				cline.ModelsMu.Lock()
				if key, ok := cline.ClineListLookupLocked(model); ok {
					served = key
				}
				cline.ModelsMu.Unlock()
			}
			if served != "" {
				if frameErr != "" {
					cline.RecordModelFailure(served, http.StatusOK, frameErr)
				} else {
					cline.RecordModelSuccess(served)
				}
			}
			// 纯 error 帧缓冲（无任何正文，2026-11-11 用户定）：afree 尚未向
			// 客户端提交任何字节，直接改判 502——日志/agent 拿到真实失败语义
			//（与"全部尝试中断"同款响应形态），不再出现"200+error 帧"伪成功。
			// 先吐过正文才断流的残余形态仍回放 200 + error 帧（半截结果对
			// 客户端仍有价值，Error 列已如实标记、面板琥珀色）。
			if frameErr != "" && !bufferedSSEHasContent(lines) {
				log.Printf("  [%s] %s buffered stream error-only (no content), returning 502: %s",
					rid, plat, kit.Truncate(frameErr, 200))
				writeAPIError(w, http.StatusBadGateway, kit.Truncate(frameErr, 300), "upstream_error")
				return
			}
			// DSML / 空参数坏工具调用兜底（2026-11-25）：响应已完整缓冲、尚未向
			// 客户端写任何字节，可以在这里直接改判 502。此前 200 + 坏 tool_use
			// 被 new-api 记为成功交给 agent，Claude Code 因 command 缺失校验失败、
			// 任务静默终止；改成真实错误后 agent 可重试/报错。
			// zen 走域包出站 body 改名，判据须认假名（2026-11-27 审计 G2）。
			var ren *toolrename.Mapping
			if plat == toolrename.KindZen {
				ren = zenGuardMapping(params)
			}
			if bad := guardBadToolCalls(lines, params, ren); bad != "" {
				log.Printf("  [%s] %s buffered stream bad tool call, returning 502: %s",
					rid, plat, kit.Truncate(bad, 200))
				reqlog.SetUpstreamNote(r.Context(), "工具调用参数破损")
				writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
				return
			}
			// freepi 账号共享/轮转拒绝以 200 正文返回，结构性 error 检测抓不到；
			// 同一位置按文案判一次，命中 502 让 agent 停下而不是当正常回答收尾。
			if bad := guardFreepiRejectionSSE(r.Context(), lines, params); bad != "" {
				log.Printf("  [%s] %s buffered stream freepi rejection, returning 502: %s", rid, plat, bad)
				reqlog.SetUpstreamNote(r.Context(), "freepi 账号共享拒绝")
				writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
				return
			}
			replaySSE(w, lines, clientWantsStreamUsage(params))
			return
		}
		// 中断归因：ctx 已取消 = 下游先断开连带取消上游读，非上游故障
		if r.Context().Err() != nil {
			log.Printf("  [%s] %s attempt %d/%d stream broken, cause=client_gone (ctx canceled), %d lines buffered, no retry",
				rid, plat, n, StreamMaxAttempts(), len(lines))
			reqlog.SetUpstreamNote(r.Context(), "客户端断开")
			return
		}
		log.Printf("  [%s] %s attempt %d/%d stream broken, cause=upstream_break (%v), %d lines buffered, retrying",
			rid, plat, n, StreamMaxAttempts(), brk, len(lines))
		lastBrk = brk
	}
	// 全部尝试中断：尚未向客户端写过任何字节（缓冲模式），直接 502——
	// 语义正确（newapi 记为真实错误、openai SDK 抛异常走客户端重试）、
	// 面板 Error 列可见，不再伪造 200 + SSE error 事件。
	log.Printf("  [%s] %s all %d attempts broken, returning 502", rid, plat, StreamMaxAttempts())
	reqlog.SetUpstreamNote(r.Context(), fmt.Sprintf("%d次尝试均中断", StreamMaxAttempts()))
	msg := "upstream stream interrupted"
	if lastBrk != nil {
		msg = kit.Truncate("upstream stream interrupted: "+lastBrk.Error(), 300)
	}
	writeAPIError(w, http.StatusBadGateway, msg, "upstream_error")
}

// handleClineStreamBuffered cline 路由入口（账号 failover 在 callClineAPI 内，
// 每次 attempt 由 callClineAPI 自选账号并走其绑定出口）。
func handleClineStreamBuffered(w http.ResponseWriter, r *http.Request, params map[string]any, useProxies bool) {
	handleStreamBufferedGeneric(w, r, "cline", params, func(ctx context.Context) (*http.Response, func(map[string]any), error) {
		resp, acc, _, err := cline.CallAutoStream(ctx, params, true, useProxies)
		if err != nil {
			return nil, nil, err
		}
		// 注意：cline.CallAutoStream 对流式请求恒返回 streamed=false（直通语义），
		// 不能用它判断响应体形态——stream=true 时上游永远回 SSE，直接缓冲。
		return resp, cline.AccountUsageFn(acc, params), nil
	})
}

// replaySSE 逐字回放缓冲的上游 SSE（保真度与旧直通路径一致）。
// clientWantsStreamUsage 客户端是否自己要求了流式 usage 帧
// （stream_options.include_usage）。zen 路径为统计恒向上游要该帧，只有客户端
// 要了才原样透传（见 replaySSE）。
func clientWantsStreamUsage(params map[string]any) bool {
	so, ok := params["stream_options"].(map[string]any)
	if !ok {
		return false
	}
	v, _ := so["include_usage"].(bool)
	return v
}

// isUsageOnlyChunk 判断一帧是否为 stream_options.include_usage 产生的纯 usage 帧：
// choices 为空数组（或缺失）且带 usage。
func isUsageOnlyChunk(obj map[string]any) bool {
	u, ok := obj["usage"].(map[string]any)
	if !ok || len(u) == 0 {
		return false
	}
	raw, present := obj["choices"]
	if !present || raw == nil {
		return true
	}
	choices, _ := raw.([]any)
	return len(choices) == 0
}

// replaySSE 逐字回放缓冲的上游 SSE（保真度与旧直通路径一致）。
// keepUsageOnly=false 时吞掉纯 usage 收尾帧：zen 路径为拿 token 统计恒向上游
// 要 stream_options.include_usage，上游因此在末尾补一帧 choices=[]；客户端自己
// 没要 usage 时这帧是网关引入的额外数据，不下发。
func replaySSE(w http.ResponseWriter, lines []string, keepUsageOnly bool) {
	beginSSE(w)
	var sb strings.Builder
	for _, ln := range lines {
		if !keepUsageOnly {
			trimmed := strings.TrimSpace(ln)
			if strings.HasPrefix(trimmed, "data:") {
				var obj map[string]any
				if json.Unmarshal([]byte(strings.TrimSpace(trimmed[5:])), &obj) == nil && isUsageOnlyChunk(obj) {
					continue
				}
			}
		}
		sb.WriteString(ln)
		if !strings.HasSuffix(ln, "\n") {
			sb.WriteString("\n")
		}
	}
	w.Write([]byte(sb.String()))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func handleNonStreamResponseWithUsage(w http.ResponseWriter, upstream *http.Response, onUsage func(map[string]any), stops []string) {
	var raw map[string]any
	if err := decodeUpstreamJSON(upstream.Body, sseBufferLimit, &raw); err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error(), "parse_error")
		return
	}

	// Some Cline responses wrap in {data: {...}}
	// 必须先解包再取 usage（2026-10-29）：部分 cline 账号的非流式响应是
	// {data:{...Usage...}} 包装形态，此前在解包前取 raw["usage"] 取不到，
	// 该次消耗就完全记不上（面板"今日 token"恒为 0）。
	out := raw
	if data, ok := raw["data"]; ok {
		if d, ok := data.(map[string]any); ok {
			out = d
		}
	}
	if msg := upstreamJSONError(raw); msg != "" {
		writeAPIError(w, http.StatusBadGateway, "upstream error: "+msg, "upstream_error")
		return
	}

	if onUsage != nil {
		// u 可能为 nil/空：usageTokens 会退回入站请求估算兜底，因此无论上游
		// 给没给 usage 都要调用一次——否则兜底形同虚设，缺失时记为 0。
		u, _ := out["usage"].(map[string]any)
		onUsage(u)
	}

	out = normalizeOpenAIResponse(out)
	truncateAtStopSequences(out, stops)

	if msg, ok := getNested(out, "choices", 0, "message").(map[string]any); ok {
		tc, _ := msg["tool_calls"].([]any)
		content, _ := msg["content"].(string)
		log.Printf("  nonstream finish=%v tool_calls=%d content_len=%d",
			getNested(out, "choices", 0, "finish_reason"),
			len(tc), len(content))
	}

	writeJSON(w, http.StatusOK, out)
}

// stopSequencesFrom 从客户端请求中提取 stop 序列（OpenAI 允许 string 或 string[]）。
// json.RawMessage 也是 string 的底层类型但不能直接断言成 string —— Anthropic
// 转换路径写入的 stop 就是 RawMessage，漏掉它会让 /v1/messages 的
// stop_sequences 截断兜底整个失效。
func stopSequencesFrom(params map[string]any) []string {
	var stops []string
	addString := func(s string) {
		if s != "" {
			stops = append(stops, s)
		}
	}
	switch v := params["stop"].(type) {
	case string:
		addString(v)
	case json.RawMessage:
		var one string
		if json.Unmarshal(v, &one) == nil {
			addString(one)
			break
		}
		var many []string
		if json.Unmarshal(v, &many) == nil {
			for _, s := range many {
				addString(s)
			}
		}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok {
				addString(s)
			}
		}
	}
	return stops
}

// truncateAtStopSequences 在网关侧兜底执行 OpenAI 语义的 stop 截断：
// cline 上游对 stop 的执行不可靠（实测时而不截断、时而整体吞掉内容），
// 因此对非流式响应在返回前做确定性截断（截到最早出现的 stop 序列之前）。
// 流式透传路径不做缓冲截断，避免破坏 SSE 的逐块转发。
func truncateAtStopSequences(out map[string]any, stops []string) {
	if len(stops) == 0 {
		return
	}
	choices, ok := out["choices"].([]any)
	if !ok || len(choices) == 0 {
		return
	}
	choice, ok := choices[0].(map[string]any)
	if !ok {
		return
	}
	msg, ok := choice["message"].(map[string]any)
	if !ok {
		return
	}
	content, ok := msg["content"].(string)
	if !ok || content == "" {
		return
	}
	cut := -1
	for _, s := range stops {
		if i := strings.Index(content, s); i >= 0 && (cut < 0 || i < cut) {
			cut = i
		}
	}
	if cut >= 0 {
		msg["content"] = content[:cut]
	}
}

// toolAccum 流式工具调用累积器（按上游 index 分桶）
type toolAccum struct {
	call map[string]any
	args strings.Builder
}

// isSSELine 判断一行是否属于 SSE 语法（字段名 + 冒号，或注释行 ":..."）。
// 上游心跳（": keep-alive"）、event:/id:/retry: 行都与 data: 同属一个流。
func isSSELine(line string) bool {
	if strings.HasPrefix(line, ":") {
		return true // 注释/心跳
	}
	for _, f := range []string{"data:", "event:", "id:", "retry:"} {
		if strings.HasPrefix(line, f) {
			return true
		}
	}
	return false
}

// servedModelOf 取上游自报的模型名，取不到才回退到请求里的模型。
// 自愈记账必须记"真正干活的模型"：cline.NormalizeRequestModel 在缓存 miss 时会
// 返回默认模型，用它记账会把成功/失败记到别的模型头上。
func servedModelOf(resp map[string]any, requested string) string {
	if m, ok := resp["model"].(string); ok && m != "" {
		return m
	}
	return requested
}

// collectStreamResponse 把上游 chat SSE 聚合成一条 chat JSON。
//
// hintModel 用于自愈记账：上游可能在**发出任何帧之前**就报错（provider 整个
// 挂掉时就是这样，0 字节就 error 帧），此时帧里没有 model 字段可用，只能靠
// 调用方传入的模型名。传空串则退化为"只信帧内的 model"。
func collectStreamResponse(upstream *http.Response, hintModel ...string) (map[string]any, error) {
	// 自己关掉响应体：本函数把 body 整个读完，所有权理应在此结束。兄弟函数
	// responsesSSEToChat 一直这么做；这里不关会让连接既不回收也不复用，在长跑
	// 容器里按请求数泄漏（压缩路径每次摘要都走这条）。
	defer upstream.Body.Close()
	var (
		model        string
		content      strings.Builder
		reasoning    strings.Builder
		finishReason string
		sawDone      bool
		usage        map[string]any
		// 并行工具调用按上游 index 分桶累积（与 chatStreamToResponses 一致），
		// 上游交错下发 index 0/1/0/1 片段时单桶会互相污染
		pendingTools = map[int]*toolAccum{}
	)

	// 整段缓冲再逐行解析：能区分"真 SSE 流"与"上游 200 但返回 JSON 错误体"
	//（后者以单行 JSON 到达，无 data: 前缀；按 SSE 解析会得到空 200，把
	// 上游错误伪装成空成功）。
	// 有界全量读（2026-12-12 审计 P1）：此前 io.ReadAll 无界，异常上游
	// 可用巨型 body 吃穿内存；与 bufferUpstreamSSE/readBodyBounded 同一
	// 16MB 缓冲口径，超限按上游错误上抛由调用方重试/502。
	raw, readErr := readBodyBounded(upstream.Body, sseBufferLimit)
	if readErr != nil {
		return nil, fmt.Errorf("upstream read failed: %w", readErr)
	}
	body := string(raw)
	firstNonEmpty := ""
	for _, l := range strings.Split(body, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			firstNonEmpty = t
			break
		}
	}
	// 非 SSE：整段按 JSON 错误体处理（error/data/普通对象都透传给调用方）。
	// 判据是"首个非空行是否为 SSE 行"，而不是只看 data: —— 上游常在首个
	// data 块之前发心跳注释（mimo 实测 ": keep-alive"），把它当非 SSE 会让
	// 正常流被误判成 500 parse_error。
	if firstNonEmpty != "" && !isSSELine(firstNonEmpty) {
		var obj map[string]any
		if err := json.Unmarshal(raw, &obj); err == nil {
			// 带 error 的 JSON 是上游错误体：必须上抛。原样透传会让调用方把它
			// 当成功响应下发（无 choices → 客户端收到"空 200"，错误被吞掉）。
			if e, ok := obj["error"]; ok && e != nil {
				msg := ""
				if em, ok := e.(map[string]any); ok {
					msg, _ = em["message"].(string)
				}
				if msg == "" {
					msg = kit.Truncate(fmt.Sprint(e), 300)
				}
				return nil, fmt.Errorf("upstream error: %s", msg)
			}
			return obj, nil
		}
		if strings.Contains(strings.ToLower(body), "error") {
			return nil, fmt.Errorf("upstream returned non-SSE error body: %s", kit.Truncate(body, 300))
		}
		return nil, fmt.Errorf("upstream returned non-SSE body: %s", kit.Truncate(body, 300))
	}

	reader := bufio.NewReader(strings.NewReader(body))
	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			// 真实读错误（连接中断等）：把部分内容当成功返回会让客户端拿到
			// 截断的代码/工具参数还毫无察觉 —— 上抛由调用方返回 500 重试
			return nil, fmt.Errorf("upstream stream read failed after %d bytes: %w", content.Len(), err)
		}
		line = strings.TrimRight(line, "\r\n")

		if strings.HasPrefix(line, "data:") {
			payload := strings.TrimSpace(line[5:])
			if payload == "[DONE]" {
				sawDone = true
			}
			if payload == "" || payload == "[DONE]" {
				if err == io.EOF {
					break
				}
				continue
			}
			var obj map[string]any
			if json.Unmarshal([]byte(payload), &obj) != nil {
				continue
			}
			if data, ok := obj["data"]; ok {
				if d, ok := data.(map[string]any); ok {
					obj = d
				}
			}
			if m, ok := obj["model"].(string); ok && m != "" {
				model = m
			}
			if u, ok := obj["usage"].(map[string]any); ok && len(u) > 0 {
				usage = u
			}
			// SSE 帧里的 error 事件必须上抛：只凭"没有 choices"就 continue 会把
			// 上游故障静默成空成功（客户端收到 200 + 空内容）。无 choices 本身是
			// 合法的（纯 usage 收尾帧），所以判定条件是 error 键存在且渲染后非空。
			if e, ok := obj["error"]; ok && e != nil {
				msg := ""
				if em, ok := e.(map[string]any); ok {
					msg, _ = em["message"].(string)
				}
				if msg == "" {
					msg = strings.TrimSpace(fmt.Sprint(e))
				}
				if msg != "" && msg != "<nil>" {
					// 模型级自愈：provider 挂掉时上游仍然回 200，错误藏在 SSE
					// 帧里（2026-11-08 实测 laguna 就是这样，API 层完全看不出问题）。
					// 优先用帧内自报的 model；0 字节即报错时帧里没有 model，
					// 退回调用方给的 hintModel。
					failModel := model
					if failModel == "" && len(hintModel) > 0 {
						failModel = hintModel[0]
					}
					if failModel != "" {
						cline.RecordModelFailure(failModel, http.StatusOK, msg)
					}
					return nil, fmt.Errorf("upstream stream error after %d bytes: %s", content.Len(), msg)
				}
			}
			choices, _ := getNested(obj, "choices").([]any)
			if len(choices) == 0 {
				continue
			}
			choice, _ := choices[0].(map[string]any)
			if choice == nil {
				continue
			}
			delta, _ := choice["delta"].(map[string]any)
			if delta == nil {
				delta = choice
			}
			if fr, ok := choice["finish_reason"].(string); ok && fr != "" {
				finishReason = fr
			}
			if c, ok := delta["content"].(string); ok && c != "" {
				content.WriteString(c)
			}
			// 推理内容一并聚合（reasoning_content / reasoning）：Anthropic
			// 出口据此生成 thinking 块（2026-12-05）。
			if r, ok := delta["reasoning_content"].(string); ok && r != "" {
				reasoning.WriteString(r)
			} else if r, ok := delta["reasoning"].(string); ok && r != "" {
				reasoning.WriteString(r)
			}
			if tcRaw, ok := delta["tool_calls"].([]any); ok {
				for _, tc := range tcRaw {
					tcMap, _ := tc.(map[string]any)
					if tcMap == nil {
						continue
					}
					idx := 0
					if i, ok := tcMap["index"].(float64); ok {
						idx = int(i)
					}
					acc := pendingTools[idx]
					if acc == nil {
						acc = &toolAccum{call: map[string]any{
							"id":       tcMap["id"],
							"type":     "function",
							"function": map[string]any{"name": "", "arguments": ""},
						}}
						pendingTools[idx] = acc
					} else if id, ok := tcMap["id"].(string); ok && id != "" {
						// 后续分片才带到 id（部分上游首片 id 为空）——补齐，
						// 否则工具结果回传时 tool_call_id 对不上
						acc.call["id"] = id
					}
					if fn, ok := tcMap["function"].(map[string]any); ok {
						if n, ok := fn["name"].(string); ok && n != "" {
							acc.call["function"].(map[string]any)["name"] = n
						}
						// cline 上游在工具调用的起始分片发送 "arguments":""（空字符串）。
						// 空串必须整体跳过：若走对象分支会把空串序列化成字面量 ""
						// 追加进参数，最终得到 "\"\"\"\"{\"city\":...}" 这样的坏 JSON。
						if a, ok := fn["arguments"].(string); ok {
							if a != "" {
								acc.args.WriteString(a)
							}
						} else if aRaw, ok := fn["arguments"]; ok && aRaw != nil {
							// 某些上游一次性下发完整对象 —— 序列化后追加，不能丢弃
							if bts, merr := json.Marshal(aRaw); merr == nil {
								acc.args.WriteString(string(bts))
							}
						}
					}
				}
			}
		}
		if err == io.EOF {
			break
		}
	}
	// 按 index 顺序汇出工具调用。按 map 键排序而不是 i++ 递增：上游 index
	// 从 1 起跳（或缺号）时，递增式遍历会当场断链，后面的调用全部丢失。
	toolCalls := make([]any, 0, len(pendingTools))
	if len(pendingTools) > 0 {
		idxs := make([]int, 0, len(pendingTools))
		for i := range pendingTools {
			idxs = append(idxs, i)
		}
		sort.Ints(idxs)
		for _, i := range idxs {
			acc := pendingTools[i]
			acc.call["function"].(map[string]any)["arguments"] = chatToolArguments(acc.args.String())
			if id, ok := acc.call["id"].(string); !ok || id == "" {
				acc.call["id"] = fmt.Sprintf("call_%x_%d", time.Now().UnixNano(), i)
			}
			toolCalls = append(toolCalls, acc.call)
		}
	}

	message := map[string]any{
		"role":    "assistant",
		"content": content.String(),
	}
	if reasoning.Len() > 0 {
		message["reasoning_content"] = reasoning.String()
	}
	if len(toolCalls) > 0 {
		message["tool_calls"] = toolCalls
	}
	if finishReason == "" {
		if sawDone {
			// 上游以 [DONE] 收尾但从未给 finish_reason：终止形态完整，
			// 补合法值（空串对 OpenAI 方言客户端非法），与既有口径一致。
			finishReason = "stop"
		} else {
			// EOF 截断：既无 finish_reason 也无 [DONE]——上游中途断流。
			// （2026-12-12 审计 P1）此前静默 mend 成 stop，把半截文本/
			// 半截工具参数当正常完成下发，agent 静默终止且不知情。
			// 与 bufferUpstreamSSE 的 complete 判据同口径：上抛错误，
			// 由调用方走既有失败通道（重试/502），不在聚合层伪成功。
			return nil, fmt.Errorf("upstream stream ended without finish_reason or [DONE] after %d bytes (truncated)", content.Len())
		}
	}
	if len(toolCalls) == 0 && finishReason == "tool_calls" {
		// 反向 mend（2026-11-06，采纳自 magpie #4944 同款场景）：流中没有任何
		// delta 携带过工具调用，末帧却报 tool_calls——某些上游对纯文本回合也
		// 这样收尾，agent 客户端会把每个这样的回合当成"调用被丢弃"而重新
		// prompt（Cline/Claude Code 实测三连重发）。改判 stop，纯文本回合照常
		// 收尾；有调用的回合不受影响，下方正向 mend 照常工作。
		finishReason = "stop"
	}
	if len(toolCalls) > 0 && finishReason == "stop" {
		// 有工具调用却报 stop：agent 循环会把它当普通回复收尾，不再执行工具。
		// length（被截断）保持原样，客户端应丢弃半截调用。
		finishReason = "tool_calls"
	}
	choice := map[string]any{
		"index":         0,
		"message":       message,
		"finish_reason": finishReason,
	}
	out := map[string]any{
		"id":      "chatcmpl_" + fmt.Sprintf("%x", time.Now().UnixMilli()),
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   model,
		"choices": []any{choice},
	}
	if usage != nil {
		out["usage"] = usage
	}
	return out, nil
}

// clineHeaderWatchdog 给单次上游尝试加“响应头看门狗”：派生一个可取消 ctx + 定时
// 取消。返回的 stop 必须在 client.Do 返回后立刻调用（成功/失败都要），它停掉定时器
// 并回报看门狗是否已经触发。
//
// 为什么不能直接用 context.WithTimeout：请求 ctx 控制整个请求（含 body 读取），
// 超时到达会把已建立的长流也掐断。此处的定时器只在“响应头还没到”时取消，头一到
// 就 Stop，SSE 之后跑多久都不受它影响。
// withStreamUsage 我们（而非客户端）替上游打开流式时补 stream_options
// .include_usage：不带该参数的上游 SSE 不吐 usage，聚合回 JSON 后 usage 缺失，
// 账号记账与请求日志的 token 列会整体空掉。客户端自己带了 stream_options 时
// 原样尊重，不覆盖。
func withStreamUsage(params map[string]any) {
	if params == nil {
		return
	}
	if _, ok := params["stream_options"]; ok {
		return
	}
	params["stream_options"] = map[string]any{"include_usage": true}
}

// finishZenChatNonStream 非流式 zen 应答收尾（chat 形态）：上游已被强制
// stream=true，此处把 chat SSE 聚合回 chat JSON 再呈现。handleZenChat /
// handleZenChatDirect 共用同一序列，避免 copy-paste 漂移。ren 为 zen 出站改名
// 映射（zen 调用方传 zenGuardMapping(params)；freepi/other 复用方 params 已
// 就地改写，传 nil——2026-11-27 审计 G2）。
func finishZenChatNonStream(ctx context.Context, w http.ResponseWriter, resp *http.Response, zm *ZenModel, params map[string]any, usageFn func(map[string]any), ren *toolrename.Mapping) {
	chat, aerr := collectStreamResponse(resp)
	if aerr != nil {
		writeUpstreamAPIError(w, zm.ID, aerr, http.StatusInternalServerError)
		return
	}
	if usageFn != nil {
		// usage 缺失也要调（usageTokens 会回落入站估算兜底），与其余出口同口径。
		u, _ := chat["usage"].(map[string]any)
		usageFn(u)
	}
	chat["model"] = zm.ID
	chat = normalizeOpenAIResponse(chat)
	truncateAtStopSequences(chat, stopSequencesFrom(params))
	// 非流式出口同样拦下坏工具调用（2026-11-25）：此处尚未写 200，
	// 与流式路径共用判据，避免 new-api 把 200 + 空 tool_use 记为成功。
	if bad := guardBadToolCallsChat(chat, params, ren); bad != "" {
		log.Printf("  nonstream bad tool call, returning 502: %s", kit.Truncate(bad, 200))
		writeAPIError(w, http.StatusBadGateway, kit.Truncate(bad, 300), "upstream_error")
		return
	}
	// freepi 账号共享/轮转拒绝是 200 + 正文，结构性检测抓不到；写 200 前按
	// 文案判一次，命中 502 让 agent 停下而不是把拒绝当正常回答收尾。
	if bad := guardFreepiRejectionChat(ctx, chat, params); bad != "" {
		log.Printf("  nonstream freepi rejection, returning 502: %s", bad)
		writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
		return
	}
	writeJSON(w, http.StatusOK, chat)
}

// Anthropic Messages API support
