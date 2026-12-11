package freepi

import (
	"encoding/json"
	"strings"
)

// ============ 账号共享/轮转拒绝文案（单一事实源，2026-12-02）============
//
// 上游拒绝是 HTTP 200 + 正常正文（delta.content 里一段英文句子），结构性
// error 检测抓不到。判据刻意收窄：两句固定文案同时命中才判，避免正文里
// 泛泛讨论 account/sharing 的正常回答被误判。gateway 守卫与探活判定
// （FreepiProbeModel）共用本文件，文案改版只改一处。

const (
	shareMarker1 = "this conversation belongs to another freepi account"
	shareMarker2 = "sharing or rotating accounts isn't allowed"
)

// normalizeShareText 归一品牌拼写与撇号形态后再匹配。
//
// 2026-12-09 实测上游改版：把 "free-pi" 写成 "Freepi"（无连字符），而判据
// 原先钉死 "free-pi"——200 正文里的拒绝句因此漏判，被当成正常回答转给
// 客户端（现象：拒绝句出现在助手回复里，会话还粘在坏 key 上）。这里把
// free-pi / free pi 统一成 freepi，并统一弯撇号；两句同时命中的收窄规则不变。
func normalizeShareText(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "free-pi", "freepi")
	s = strings.ReplaceAll(s, "free pi", "freepi")
	s = strings.ReplaceAll(s, "\u2019", "'")
	return s
}

// IsSharingRejectionText 判断聚合文本是否为 freepi 账号共享/轮转拒绝。
// 两句须同时命中且覆盖主体（P1 收紧）：长文仅引用错误解释时第二句
// 远离第一句，不判拒绝；拒绝句形态恒为短句开场。
func IsSharingRejectionText(text string) bool {
	if text == "" {
		return false
	}
	low := normalizeShareText(text)
	i1 := strings.Index(low, shareMarker1)
	i2 := strings.Index(low, shareMarker2)
	if i1 < 0 || i2 < 0 {
		return false
	}
	// 两句间距过大（引用解释长文）不判；拒绝句两句相邻。
	gap := i2 - (i1 + len(shareMarker1))
	if gap < 0 {
		gap = i1 - (i2 + len(shareMarker2))
	}
	return gap <= 200 && len(low) <= i2+len(shareMarker2)+400
}

// IsSharingRejectionBody 判断完整响应体（SSE 或非流式 JSON）是否为拒绝。
// 先按原文整段判；SSE 分片会把句子切进多个 delta.content，再逐帧拼接判一次。
func IsSharingRejectionBody(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	raw := string(body)
	if IsSharingRejectionText(raw) {
		return true
	}
	var b strings.Builder
	for _, ln := range strings.Split(raw, "\n") {
		ln = strings.TrimSpace(ln)
		if !strings.HasPrefix(ln, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(ln, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(payload), &obj) != nil {
			continue
		}
		choices, _ := obj["choices"].([]any)
		if len(choices) == 0 {
			continue
		}
		choice, _ := choices[0].(map[string]any)
		if choice == nil {
			continue
		}
		if delta, _ := choice["delta"].(map[string]any); delta != nil {
			if c, ok := delta["content"].(string); ok {
				b.WriteString(c)
			}
		}
		if msg, _ := choice["message"].(map[string]any); msg != nil {
			if c, ok := msg["content"].(string); ok {
				b.WriteString(c)
			}
		}
	}
	if b.Len() > 0 && IsSharingRejectionText(b.String()) {
		return true
	}
	// 非流式 JSON（未分片但带转义）：解整树再判一次。
	var obj map[string]any
	if json.Unmarshal(body, &obj) == nil {
		choices, _ := obj["choices"].([]any)
		if len(choices) > 0 {
			if choice, _ := choices[0].(map[string]any); choice != nil {
				if msg, _ := choice["message"].(map[string]any); msg != nil {
					if c, ok := msg["content"].(string); ok {
						return IsSharingRejectionText(c)
					}
				}
			}
		}
	}
	return false
}
