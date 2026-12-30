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

// dsh 副线扩围审计（2026-12-30）：U001/U002/无 U 码都可能是规模门，
// 判定改 CJK 加权 token 估算——中文长会话字节数够不到旧 500KB 阈值
// 也必须判超长，小 prompt 的准入拒绝仍不误报。
func TestTraeContextOverflowCJK(t *testing.T) {
	cjk := func(n int) []byte {
		body, _ := json.Marshal(map[string]any{
			"messages": []map[string]any{
				{"role": "user", "content": strings.Repeat("中", n)},
			},
		})
		return body
	}
	for _, msg := range []string{
		"access_rejected [U001]",
		"access_rejected [U002]",
		"access_rejected",
	} {
		if !traeU002IsContextOverflow(msg, cjk(120_000)) {
			t.Errorf("12 万中文字 %s 应判超长", msg)
		}
		if traeU002IsContextOverflow(msg, cjk(1000)) {
			t.Errorf("小 prompt %s 是准入拒绝，不应判超长", msg)
		}
	}
	if traeU002IsContextOverflow("access_rejected [U002]", cjk(100_000)) {
		t.Error("10 万中文字估算约 100k token，未过 110k 阈值不应判超长")
	}
	// tools 声明计入估算。
	withTools, _ := json.Marshal(map[string]any{
		"messages": []map[string]any{{"role": "user", "content": "hi"}},
		"tools": []map[string]any{
			{"type": "function", "function": map[string]any{
				"name": "f", "description": strings.Repeat("x", 500_000),
			}},
		},
	})
	if !traeU002IsContextOverflow("access_rejected [U002]", withTools) {
		t.Error("tools 声明应计入 prompt 规模估算")
	}
}
