package server

import (
	"encoding/json"
	"strings"
	"testing"
)

func traeBodyWithText(n int) []byte {
	body, _ := json.Marshal(map[string]any{
		"messages": []map[string]any{
			{"role": "user", "content": strings.Repeat("x", n)},
		},
	})
	return body
}

// dsh-providers-hub 2026-12-29 实测：U002 规模门临界约 515KB 文本。
func TestTraeU002ContextOverflow(t *testing.T) {
	msg := "access_rejected [U002]"
	if !traeU002IsContextOverflow(msg, traeBodyWithText(520_000)) {
		t.Error("large prompt U002 must be context overflow")
	}
	if traeU002IsContextOverflow(msg, traeBodyWithText(1000)) {
		t.Error("small prompt U002 is admission rejection, not overflow")
	}
	if traeU002IsContextOverflow("rate limited", traeBodyWithText(520_000)) {
		t.Error("non-U002 must not hit")
	}
	if traeU002IsContextOverflow(msg, []byte("not json")) {
		t.Error("unparseable body must not hit")
	}
	// 多模态 text 块计入、图片块不计。
	parts, _ := json.Marshal(map[string]any{
		"messages": []map[string]any{
			{"role": "user", "content": []map[string]any{
				{"type": "text", "text": strings.Repeat("y", 520_000)},
				{"type": "image_url", "image_url": map[string]any{"url": "data:image/png;base64,AAAA"}},
			}},
		},
	})
	if !traeU002IsContextOverflow(msg, parts) {
		t.Error("text parts must count toward prompt size")
	}
}
