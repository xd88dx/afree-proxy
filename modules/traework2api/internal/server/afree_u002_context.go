package server

// afree_u002_context.go —— Trae [U002] 规模门映射（afree 自有文件，
// 2026-12-30；re-vendor 由 vendor_misakano_panels.py 的 LIVE_PRESERVE
// 整文件保留，handler 接线锚点由 apply_traework_u002_context 重放）。
//
// 背景（dsh-providers-hub 2026-12-29 单变量实测，GitHub #329）：
// access_rejected [U002] 有两道闸门——① available_tool_list 少于 10 项
// （afree 已补满 16 槽位，见 agent_v3.go）；② 槽位满足时 prompt 文本
// 超约 515KB / 约 128k token 也回同一个 U002（该端点 messages 实际上限
// 约 128k，不是声明的 1M）。此前 afree 把 U002 一律归 ErrNone 终局回
// 429 upstream_rejected，agent 客户端无从知道该压缩上下文，只会重试或
// 报错。这里按请求 messages 文本字节数区分：大 prompt 的 U002 改回
// 400 context_length_exceeded（与网关统一溢出口径一致），小 prompt
// 仍走原准入拒绝路径。

import (
	"encoding/json"
	"net/http"
	"strings"
)

// traeU002ContextBytes 规模门阈值（messages 文本字节）。实测临界约
// 515,473 字节放行 / 515,481 拒绝；取 500,000 留余量，误判方向是把
// 准入拒绝说成超长（客户端压缩后重试仍会被拒，但不会罚号），比把
// 超长说成准入拒绝（客户端不压缩、死循环重试）代价小。
const traeU002ContextBytes = 500_000

// traeU002IsContextOverflow 错误文案是否为 U002 且 prompt 规模已过闸门②。
func traeU002IsContextOverflow(msg string, body []byte) bool {
	if !strings.Contains(strings.ToLower(msg), "access_rejected [u002]") {
		return false
	}
	return traePromptTextBytes(body) >= traeU002ContextBytes
}

// traePromptTextBytes 估算请求 messages 的文本字节数：content 字符串与
// 多模态 text 块计入，tool_calls 参数计入；图片等非文本块不计（上游
// 规模门按文本算）。解析失败返回 0（不误判超长）。
func traePromptTextBytes(body []byte) int {
	var req struct {
		Messages []struct {
			Content   json.RawMessage `json:"content"`
			ToolCalls []struct {
				Function struct {
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return 0
	}
	total := 0
	for _, m := range req.Messages {
		var s string
		if err := json.Unmarshal(m.Content, &s); err == nil {
			total += len(s)
		} else {
			var parts []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}
			if err := json.Unmarshal(m.Content, &parts); err == nil {
				for _, part := range parts {
					total += len(part.Text)
				}
			}
		}
		for _, tc := range m.ToolCalls {
			total += len(tc.Function.Arguments)
		}
	}
	return total
}

// writeTraeU002ContextOverflow 大 prompt 的 U002 改回统一溢出信封；
// 不是规模门返回 false，调用方走原路径。
func writeTraeU002ContextOverflow(w http.ResponseWriter, msg string, body []byte) bool {
	if !traeU002IsContextOverflow(msg, body) {
		return false
	}
	writeOpenAIError(w, http.StatusBadRequest, "context_length_exceeded",
		"Context length exceeded: the request is larger than the Trae endpoint's effective context window (about 128k tokens). Compress or truncate the conversation (summarize or drop old messages / tool results) and retry. Upstream: "+msg)
	return true
}
