package server

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"codearts2api/internal/upstream"
)

func sseChunk(content, finish string) string {
	fin := "null"
	if finish != "" {
		fin = fmt.Sprintf("%q", finish)
	}
	return fmt.Sprintf("data: {\"choices\":[{\"delta\":{\"content\":%q},\"finish_reason\":%s}]}\n\n", content, fin)
}

// 整句话术逐字流出：扣留到底、verdict 命中、下游零字节。
func TestCannedHoldWriterRefusal(t *testing.T) {
	rec := httptest.NewRecorder()
	h := newCannedHoldWriter(rec)
	line := upstream.CannedRefusalLine
	for _, r := range line {
		_, _ = h.Write([]byte(sseChunk(string(r), "")))
	}
	_, _ = h.Write([]byte(sseChunk("", "content_filter")))
	_, _ = h.Write([]byte("data: [DONE]\n\n"))
	if rec.Body.Len() != 0 {
		t.Fatalf("canned stream leaked %d bytes before verdict", rec.Body.Len())
	}
	if !h.verdict() {
		t.Fatal("whole canned line must verdict refusal")
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("refusal verdict must discard buffer, leaked %d bytes", rec.Body.Len())
	}
}

// 正常回答首帧分叉：立即放行，后续直通，verdict 不命中。
func TestCannedHoldWriterNormal(t *testing.T) {
	rec := httptest.NewRecorder()
	h := newCannedHoldWriter(rec)
	_, _ = h.Write([]byte(sseChunk("好的，", "")))
	if rec.Body.Len() == 0 {
		t.Fatal("diverged content must release immediately")
	}
	_, _ = h.Write([]byte(sseChunk("这是答案。", "stop")))
	_, _ = h.Write([]byte("data: [DONE]\n\n"))
	if h.verdict() {
		t.Fatal("normal answer must not verdict refusal")
	}
	if !strings.Contains(rec.Body.String(), "这是答案") {
		t.Fatal("released stream lost content")
	}
}

// reasoning 首帧（正文为空）立即放行，不拖思考流 TTFT。
func TestCannedHoldWriterReasoningReleases(t *testing.T) {
	rec := httptest.NewRecorder()
	h := newCannedHoldWriter(rec)
	_, _ = h.Write([]byte("data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"checking\"}}]}\n\n"))
	if rec.Body.Len() == 0 {
		t.Fatal("reasoning chunk must release immediately")
	}
	if h.verdict() {
		t.Fatal("reasoning stream must not verdict refusal")
	}
}

// 以话术开头但有更多内容：分叉后放行全文。
func TestCannedHoldWriterLinePlusMore(t *testing.T) {
	rec := httptest.NewRecorder()
	h := newCannedHoldWriter(rec)
	_, _ = h.Write([]byte(sseChunk(upstream.CannedRefusalLine, "")))
	_, _ = h.Write([]byte(sseChunk("不过可以换个问法。", "stop")))
	if h.verdict() {
		t.Fatal("line plus more must not verdict refusal")
	}
	if !strings.Contains(rec.Body.String(), "不过可以换个问法") {
		t.Fatal("released stream lost tail content")
	}
}
