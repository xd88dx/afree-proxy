package server

// afree_magpie_logic.go —— CodeArts 过滤话术的流式扣留与终局处置
// （afree 自有文件，2026-12-27；re-vendor 由 vendor_codearts.py 的
// LIVE_PRESERVE 整文件保留）。逻辑语义参考 magpie：过滤话术不是成功
// 回答，先换下一个候选账号，全部拒绝才把拒绝如实回给客户端。
//
// 流式难点：话术是逐字流出的，写出去就收不回。扣留 writer 只在正文
// 累积仍是话术前缀时缓冲（话术整句约 40 字，正常回答首帧即分叉放行，
// TTFT 不受影响）；流结束时整句命中则整包丢弃、由 handler 换号，
// 否则原样回放缓冲。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"codearts2api/internal/upstream"
)

// cannedHoldWriter 扣留可能是过滤话术前缀的 SSE 输出。
type cannedHoldWriter struct {
	w        http.ResponseWriter
	buf      bytes.Buffer
	released bool // 已判定不是话术，后续直通
	content  strings.Builder
	finish   string
	sawOther bool   // 见过 reasoning_content/tool_calls，必非话术
	pending  string // 未凑满一行的残片
}

func newCannedHoldWriter(w http.ResponseWriter) *cannedHoldWriter {
	return &cannedHoldWriter{w: w}
}

func (h *cannedHoldWriter) Header() http.Header { return h.w.Header() }

func (h *cannedHoldWriter) WriteHeader(status int) {
	if h.released {
		h.w.WriteHeader(status)
	}
	// 扣留期不下发状态码：终局可能是换号重来，状态码必须留给下一轮。
}

func (h *cannedHoldWriter) Flush() {
	if h.released {
		if fl, ok := h.w.(http.Flusher); ok {
			fl.Flush()
		}
	}
}

func (h *cannedHoldWriter) Write(p []byte) (int, error) {
	if h.released {
		return h.w.Write(p)
	}
	h.buf.Write(p)
	h.scan(p)
	// reasoning/tool_calls 出现即不是话术（话术只有正文一句）：
	// 立即放行，思考流首帧 TTFT 不被扣留拖住。
	if h.sawOther || !upstream.CannedPrefixPossible(h.content.String()) {
		if err := h.release(); err != nil {
			return len(p), err
		}
	}
	return len(p), nil
}

// scan 从新写入的 SSE 文本里累积 delta content 与 finish_reason。
func (h *cannedHoldWriter) scan(p []byte) {
	h.pending += string(p)
	for {
		i := strings.IndexByte(h.pending, '\n')
		if i < 0 {
			return
		}
		line := strings.TrimSpace(h.pending[:i])
		h.pending = h.pending[i+1:]
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content          string          `json:"content"`
					ReasoningContent string          `json:"reasoning_content"`
					ToolCalls        json.RawMessage `json:"tool_calls"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		for _, c := range chunk.Choices {
			h.content.WriteString(c.Delta.Content)
			if c.Delta.ReasoningContent != "" || len(c.Delta.ToolCalls) > 0 {
				h.sawOther = true
			}
			if c.FinishReason != "" {
				h.finish = c.FinishReason
			}
		}
	}
}

// release 判定不是话术后回放缓冲并转直通。
func (h *cannedHoldWriter) release() error {
	h.released = true
	if h.buf.Len() == 0 {
		return nil
	}
	_, err := h.w.Write(h.buf.Bytes())
	h.buf.Reset()
	if fl, ok := h.w.(http.Flusher); ok {
		fl.Flush()
	}
	return err
}

// verdict 流结束时调用：整句话术命中返回 true（缓冲已丢弃、什么都没
// 下发，handler 可换号）；否则回放缓冲返回 false。
func (h *cannedHoldWriter) verdict() bool {
	if h.released {
		return false
	}
	if upstream.IsCannedRefusal(h.content.String(), h.finish) {
		h.buf.Reset()
		return true
	}
	_ = h.release()
	return false
}
