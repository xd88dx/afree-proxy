package server

// afree_u002_context.go —— Trae access_rejected 规模门映射（afree 自有
// 文件，2026-12-30；re-vendor 由 vendor_misakano_panels.py 的
// LIVE_PRESERVE 整文件保留，handler 接线锚点由
// apply_traework_u002_context 重放）。
//
// 背景（dsh-providers-hub 单变量实测）：access_rejected 有两道闸门——
// ① available_tool_list 少于 10 项（afree 已补满 16 槽位，见
// agent_v3.go）；② 槽位满足时 prompt 规模超约 128k token 也回同一个
// access_rejected，U 码在 U001/U002 之间随模型变化、无 U 码形态也存在，
// 不能用 U 码区分「准入拒绝」与「超窗」（dsh 2026-12-29 GitHub #329
// 二分实测：515,473 字节放行 / 515,481 字节 403 [U002]）。
//
// 此前 afree 把这类拒绝一律归 ErrNone 终局回 429 upstream_rejected，
// agent 客户端无从知道该压缩上下文。2026-12-30 首版按 messages 文本
// 字节 ≥500KB 区分；同日 dsh 副线扩围审计发现字节口径漏判中文长会话
// （12 万中文字约 36 万字节、够不到字节阈值，但按 CJK 约 1 token/字
// 早已越过约 128k token 闸门，dsh 2026-12-27 #303 实测）。现改与 dsh
// 同口径的保守 token 估算：CJK/宽字符 1 token/字、其余 4 字符/token、
// 每条消息 +2，阈值 110k（只在已收到上游拒绝后判定，误判方向是把
// 准入拒绝说成超长——客户端压缩后重试仍会被拒但不罚号；漏判则是
// 客户端不压缩、死循环重试，代价更大，故估算故意取高）。
// 大 prompt 的 access_rejected 改回 400 context_length_exceeded
// （与网关统一溢出口径一致），小 prompt 仍走原准入拒绝路径。

import (
	"encoding/json"
	"net/http"
	"strings"
)

// traeContextLimitTokens 规模门估算阈值（token）。上游实际闸门约
// 128k token，取 110k 留余量吸收估算误差。
const traeContextLimitTokens = 110_000

// traeU002IsContextOverflow 错误是否为 access_rejected 且 prompt 规模
// 已过闸门②。函数名保留首版命名（handler 接线锚点不变），语义已扩到
// U001/U002/无 U 码全部 access_rejected 形态。
func traeU002IsContextOverflow(msg string, body []byte) bool {
	if !strings.Contains(strings.ToLower(msg), "access_rejected") {
		return false
	}
	return traeEstimatePromptTokens(body) >= traeContextLimitTokens
}

// traeEstimatePromptTokens 保守估算请求 prompt 的 token 数：messages
// 文本（content 字符串、多模态 text 块、tool_calls 参数）与 tools 声明
// 计入，图片等非文本块不计；解析失败返回 0（不误判超长）。
func traeEstimatePromptTokens(body []byte) int {
	var req struct {
		Messages []struct {
			Content   json.RawMessage `json:"content"`
			ToolCalls []struct {
				Function struct {
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"messages"`
		Tools json.RawMessage `json:"tools"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return 0
	}
	total := 0
	for _, m := range req.Messages {
		total += 2 // 角色/分隔开销
		var s string
		if err := json.Unmarshal(m.Content, &s); err == nil {
			total += traeTextTokens(s)
		} else {
			var parts []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}
			if err := json.Unmarshal(m.Content, &parts); err == nil {
				for _, part := range parts {
					total += traeTextTokens(part.Text)
				}
			}
		}
		for _, tc := range m.ToolCalls {
			total += traeTextTokens(tc.Function.Arguments)
		}
	}
	// tools 声明本身占 token（实测工具表可达十几 k），按原文估算。
	if len(req.Tools) > 0 {
		total += traeTextTokens(string(req.Tools))
	}
	return total
}

// traeTextTokens 把一段文本按码点加权折成 token 数：CJK/宽字符
// 1 token/字，其余 4 字符/token（向上取整）。
func traeTextTokens(s string) int {
	wide, total := 0, 0
	for _, r := range s {
		total++
		if traeWideRune(r) {
			wide++
		}
	}
	return wide + (total-wide+3)/4
}

// traeWideRune 是否按 1 token/字计的字符：CJK 统一表意（含扩展）、
// CJK 标点、假名、韩文音节、全角形式、emoji 及宽码点。覆盖故意宽：
// 中文标点/全角/emoji 落到 4 字符/token 会把长中文会话估低数倍。
func traeWideRune(r rune) bool {
	switch {
	case r >= 0x3000 && r <= 0x303F, // CJK 标点
		r >= 0x3040 && r <= 0x30FF,   // 平假名/片假名
		r >= 0x3400 && r <= 0x4DBF,   // CJK 扩展 A
		r >= 0x4E00 && r <= 0x9FFF,   // CJK 统一表意
		r >= 0xAC00 && r <= 0xD7AF,   // 韩文音节
		r >= 0xF900 && r <= 0xFAFF,   // CJK 兼容表意
		r >= 0xFF00 && r <= 0xFFEF,   // 全角形式
		r >= 0x1F000 && r <= 0x1FAFF, // emoji 及符号
		r >= 0x20000 && r <= 0x3FFFF: // CJK 扩展 B+
		return true
	}
	return false
}

// writeTraeU002ContextOverflow 大 prompt 的 access_rejected 改回统一
// 溢出信封；不是规模门返回 false，调用方走原路径。
func writeTraeU002ContextOverflow(w http.ResponseWriter, msg string, body []byte) bool {
	if !traeU002IsContextOverflow(msg, body) {
		return false
	}
	writeOpenAIError(w, http.StatusBadRequest, "context_length_exceeded",
		"Context length exceeded: the request is larger than the Trae endpoint's effective context window (about 128k tokens). Compress or truncate the conversation (summarize or drop old messages / tool results) and retry. Upstream: "+msg)
	return true
}
