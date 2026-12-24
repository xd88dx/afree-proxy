package gateway

// stream_mode.go —— 流式模式总闸（2026-12-05 用户定）。
//
// 语义：STREAM_ATTEMPT 非空 = 全平台、全端点的流式请求先完整缓冲、过守卫
// （坏工具调用 / freepi 拒绝 / 纯错误帧）后回放，断流整单重试；为空 =
// 全部真流式，上游逐帧直写客户端，不缓冲、不重试、不做写 200 前的守卫
//（守卫依赖缓冲，二者不可兼得，见 gwconfig.StreamBuffered）。
//
// 本文件只放一件通用工具，供各平台/端点接线：
//   - captureResponse：捕获一个 handler 的完整输出，供缓冲模式的守卫/回放。
//     （逐帧直转由各端点既有转发循环承担，此处不再保留无调用的转发器。）

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/kit"
)

// liveChatAttempt 真流式模式下的单次 chat 尝试：调用一次 attempt，把上游
// SSE 逐帧转发给客户端，同时逐行解析末帧 usage / 帧内 error / 自报 model，
// 记账口径与缓冲模式一致（只记最终这次）。不缓冲、不重试、不做写 200 前的
// 守卫。
func liveChatAttempt(w http.ResponseWriter, r *http.Request, plat, model string, params map[string]any, attempt streamAttemptFn) {
	resp, usageFn, err, cancel := hedgedAttempt(r.Context(), plat, attempt)
	defer cancel()
	if err != nil {
		log.Printf("  %s live stream attempt api error: %v", plat, err)
		writeUpstreamAPIError(w, model, err, zenClientErrorStatus(err))
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// 上游非 200：原样转发状态与错误体（与缓冲模式「非 200 直接透传」同口径）。
		if ct := resp.Header.Get("Content-Type"); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, io.LimitReader(resp.Body, 64<<10))
		return
	}

	flusher := beginSSE(w)

	var lastUsage map[string]any
	var servedModel, frameErr string
	sawFinish := false
	clientGone := false
	reader := bufio.NewReader(resp.Body)
	for {
		line, rerr := reader.ReadString('\n')
		if len(line) > 0 {
			if _, werr := w.Write([]byte(line)); werr != nil {
				clientGone = true
				break
			}
			if flusher != nil {
				flusher.Flush()
			}
			scanLiveSSELine(line, &lastUsage, &servedModel, &frameErr, &sawFinish)
		}
		if rerr != nil {
			break
		}
	}
	if usageFn != nil {
		usageFn(lastUsage)
	}
	if servedModel != "" {
		switch {
		case frameErr != "":
			cline.RecordModelFailure(servedModel, http.StatusOK, frameErr)
		case clientGone:
			// 客户端断开写失败：不记 success 也不记 failure（上游无过错，信号留白）。
		case !sawFinish:
			// 断流无终局（无 finish_reason 也无 [DONE]）：与缓冲模式 complete
			// 判据同口径记失败——真流式已逐帧写给客户端无法重试，但自愈
			// 记账必须能收到“这条线不健康”的信号（2026-12-13 F2）。
			cline.RecordModelFailure(servedModel, http.StatusOK, "stream ended without finish_reason or [DONE]")
		default:
			cline.RecordModelSuccess(servedModel)
		}
	} else if frameErr != "" {
		// 帧内 error 且无自报 model：按请求 model 回查 cline 缓存记账（与缓冲
		// 分支同口径），查不到则不记。
		cline.ModelsMu.Lock()
		if key, ok := cline.ClineListLookupLocked(model); ok {
			cline.RecordModelFailure(key, http.StatusOK, frameErr)
		}
		cline.ModelsMu.Unlock()
	}
}

// scanLiveSSELine 解析一行 SSE，更新 usage / 自报 model / 帧内 error / 终局标记。
func scanLiveSSELine(line string, usage *map[string]any, served *string, errMsg *string, sawFinish *bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "data:") {
		return
	}
	payload := strings.TrimSpace(trimmed[5:])
	if payload == "[DONE]" {
		*sawFinish = true
		return
	}
	if payload == "" {
		return
	}
	var obj map[string]any
	if json.Unmarshal([]byte(payload), &obj) != nil {
		return
	}
	if d, ok := obj["data"].(map[string]any); ok {
		if _, has := d["choices"]; has {
			obj = d
		}
	}
	if u, ok := obj["usage"].(map[string]any); ok && len(u) > 0 {
		*usage = u
	}
	if m, ok := obj["model"].(string); ok && m != "" {
		*served = m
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
			*errMsg = msg
		}
	}
	// 终局标记：choices 任一帧的 finish_reason 非空即视为完整收尾
	// （与 bufferUpstreamSSE 的 complete 判据同口径；解包形态同上）。
	if chs, ok := obj["choices"].([]any); ok {
		for _, c := range chs {
			if cm, ok := c.(map[string]any); ok && cm["finish_reason"] != nil {
				*sawFinish = true
			}
		}
	}
}

// (liveForwardSSE 已删除：无生产调用方，真流式逐帧转发由各端点既有循环承担。)

// serveWorkBuddyChat 的缓冲模式出口：把 vendor 引擎的 SSE 写进捕获 writer，
// 完整拿到 finish/[DONE] 才过守卫回放，断流整单重试（STREAM_ATTEMPT 次）。
// 非缓冲模式直接由调用方直连（见 proxy.go）。
func serveWorkBuddyChatBuffered(w http.ResponseWriter, r *http.Request, params map[string]any, body []byte, serve func(http.ResponseWriter, *http.Request, []byte)) {
	model, _ := params["model"].(string)
	attempts := StreamMaxAttempts()
	for n := 1; n <= attempts; n++ {
		if !kit.ConsumeAttempt(r.Context()) {
			break
		}
		if r.Context().Err() != nil {
			return
		}
		cap := newCaptureResponse()
		serve(cap, r, body)
		if cap.status() != http.StatusOK {
			cap.replayTo(w)
			return
		}
		lines, _, complete, _ := bufferUpstreamSSE(bytes.NewReader(cap.bytes()))
		if complete {
			if bad := guardBadToolCalls(lines, params, nil); bad != "" {
				writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
				return
			}
			if bad := guardFreepiRejectionSSE(r.Context(), lines, params); bad != "" {
				writeAPIError(w, http.StatusBadGateway, bad, "upstream_error")
				return
			}
			cap.replayTo(w)
			return
		}
		log.Printf("  workbuddy chat attempt %d/%d stream broken (model=%s), retrying", n, attempts, model)
	}
	writeAPIError(w, http.StatusBadGateway, "upstream stream interrupted", "upstream_error")
}

// captureResponse 捕获 handler 写出的状态/头/体，不触碰真实客户端。
// 用于缓冲模式：先让原有 handler（真流式实现）把完整 SSE 写进这里，再过
// 守卫、回放；这样不必为每条路径重写一份"缓冲版"。
type captureResponse struct {
	header http.Header
	code   int
	buf    bytes.Buffer
}

// captureBufferLimit 缓冲捕获的内存上限：vendor 引擎异常输出（死循环/巨帧）
// 时中止捕获而不是无界吃内存——与 sseBufferLimit 同一防御口径
// （2026-12-07 审计 #6；此前 Write 无上限）。
const captureBufferLimit = 64 << 20

func newCaptureResponse() *captureResponse {
	return &captureResponse{header: http.Header{}}
}

func (c *captureResponse) Header() http.Header { return c.header }

func (c *captureResponse) WriteHeader(code int) {
	if c.code == 0 {
		c.code = code
	}
}

func (c *captureResponse) Write(b []byte) (int, error) {
	if c.code == 0 {
		c.code = http.StatusOK
	}
	if int64(c.buf.Len())+int64(len(b)) > captureBufferLimit {
		return 0, fmt.Errorf("captured response exceeds %d bytes limit", captureBufferLimit)
	}
	return c.buf.Write(b)
}

// Flush 是空操作：捕获阶段不向真实客户端输出，回放时才一次性写出。
func (c *captureResponse) Flush() {}

func (c *captureResponse) status() int {
	if c.code == 0 {
		return http.StatusOK
	}
	return c.code
}

func (c *captureResponse) bytes() []byte { return c.buf.Bytes() }

// replayTo 把捕获的状态/头/体原样写给真实客户端。
func (c *captureResponse) replayTo(w http.ResponseWriter) {
	for k, vs := range c.header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(c.status())
	_, _ = w.Write(c.buf.Bytes())
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}
