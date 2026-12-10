// freepi_error.go 识别 freepi 上游的「账号共享/轮转」拒绝文案并改判 502。
//
// 背景（2026-11-25）：freepi 上游把「同一 messages 换 Bearer」判为账号共享
// 时，返回的是 HTTP 200 的正常 SSE 正文（delta.content 里一段英文句子），
// 不带 error 键、没有非 2xx 状态码。网关现有 error 检测全是结构性的
// （状态码 / error 帧 / 工具参数形状），这段文本能穿透到客户端，agent 把它
// 当一次正常回答，任务就此意外结束。
//
// 判据收窄为两句固定文案同时命中，单一事实源在 freepi.IsSharingRejectionText
// （gateway 与 freepi.Chat 迁移嗅探共用）。命中时除 502 外还调用
// freepi.StickyRevertOnRejection：覆盖「迁移成功后执法才翻旧账」的迟到拒绝
// （2026-12-01 01:37 形态），把线程回滚到旧 key 并上锁。
package gateway

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"afree-proxy/internal/freepi"
)

// isFreepiAccountSharingRejection 判断聚合文本是否为 freepi 账号共享/轮转拒绝。
// 两句固定文案同时命中才判，大小写不敏感。
func isFreepiAccountSharingRejection(text string) bool {
	return freepi.IsSharingRejectionText(text)
}

// freepiModelParams 判断请求是否走 freepi 平台（model 带 freepi: 前缀）。
// 跨端点 /v1/messages、/v1/responses 的 openAIReq 由 req.Model 转换而来，
// 前缀保留，可据此收窄判据，不误伤其它平台。
func freepiModelParams(params map[string]any) bool {
	if params == nil {
		return false
	}
	model, _ := params["model"].(string)
	return strings.HasPrefix(strings.TrimSpace(model), freepi.ModelPrefix+":")
}

// revertFreepiSticky 守卫命中后的第二道兜底：按线程键回滚迁移绑定并上锁。
// 无迁移链时 no-op（普通拒绝不改变既有粘性）。
func revertFreepiSticky(ctx context.Context, params map[string]any) {
	freepi.StickyRevertOnRejection(freepi.StickyThreadKey(ctx, params))
}

// guardFreepiRejectionChat 对聚合后的 chat 对象检查 freepi 拒绝文案。
// 非流式出口在写 200 之前调用；命中返回对外可见原因。
func guardFreepiRejectionChat(ctx context.Context, chat map[string]any, params map[string]any) string {
	if !freepiModelParams(params) {
		return ""
	}
	msg, _ := getNested(chat, "choices", 0, "message").(map[string]any)
	text := ""
	if msg != nil {
		text, _ = msg["content"].(string)
	}
	if isFreepiAccountSharingRejection(text) {
		revertFreepiSticky(ctx, params)
		return "上游 freepi 拒绝：账号共享/轮转（conversation belongs to another free-pi account）"
	}
	// 正常 200：清掉压缩换号的换代链（无链时 no-op）。
	freepi.ClearRotationMark(freepi.StickyThreadKey(ctx, params))
	// 推广尾注（2026-12-11）：上游在部分回答末尾追加 house ad，是 200 正文，
	// 会污染会话历史；写 200 前从聚合正文剥掉（判据在 freepi.StripPromoFooter）。
	if stripFreepiPromoChat(chat, params) {
		log.Printf("  freepi promo footer stripped (chat)")
	}
	return ""
}

// guardFreepiRejectionSSE 对已缓冲的 SSE lines 检查 freepi 拒绝文案。
// 文案可能被上游切成多个 delta.content 分片，须拼接后整体判定。
// 副作用：非拒绝时会把推广尾注从 lines 里就地剥掉——调用方必须回放改写后的
// lines（或按 lines 重建 body），不能回放剥离前的原始字节。
func guardFreepiRejectionSSE(ctx context.Context, lines []string, params map[string]any) string {
	if !freepiModelParams(params) || len(lines) == 0 {
		return ""
	}
	var b strings.Builder
	for _, ln := range lines {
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
		delta, _ := choice["delta"].(map[string]any)
		if delta == nil {
			continue
		}
		if c, ok := delta["content"].(string); ok {
			b.WriteString(c)
		}
	}
	if isFreepiAccountSharingRejection(b.String()) {
		revertFreepiSticky(ctx, params)
		return "上游 freepi 拒绝：账号共享/轮转（conversation belongs to another free-pi account）"
	}
	// 正常 200：清掉压缩换号的换代链（无链时 no-op）。
	freepi.ClearRotationMark(freepi.StickyThreadKey(ctx, params))
	// 推广尾注就地剥除（调用方随后 replay 的 lines 已不含尾注）。
	if stripFreepiPromoSSE(lines, params) {
		log.Printf("  freepi promo footer stripped (sse)")
	}
	return ""
}

// stripFreepiPromoChat 就地剥掉聚合 chat 末尾的 FreePI 推广尾注（仅 freepi
// 模型）。返回是否改动。判据在 freepi.StripPromoFooter（只剥末尾整段推广，
// 正文里引用这句不误删）。
func stripFreepiPromoChat(chat map[string]any, params map[string]any) bool {
	if chat == nil || !freepiModelParams(params) {
		return false
	}
	msg, _ := getNested(chat, "choices", 0, "message").(map[string]any)
	if msg == nil {
		return false
	}
	s, ok := msg["content"].(string)
	if !ok || s == "" {
		return false
	}
	out := freepi.StripPromoFooter(s)
	if out == s {
		return false
	}
	msg["content"] = out
	return true
}

// stripFreepiPromoSSE 就地剥掉已缓冲 chat SSE 末尾的推广尾注。
// 尾注可能被上游切成多个 delta.content 分片：先按序拼接、剥除后按字节预算
// 回填——只截断承载尾注的末段分片，其余分片与帧结构（finish_reason/usage）
// 原样保留。返回是否改动。
func stripFreepiPromoSSE(lines []string, params map[string]any) bool {
	if len(lines) == 0 || !freepiModelParams(params) {
		return false
	}
	type frame struct {
		index int
		obj   map[string]any
		delta map[string]any
		text  string
		lead  string
		term  string
	}
	frames := make([]frame, 0, len(lines))
	var b strings.Builder
	for i, ln := range lines {
		raw := strings.TrimSpace(ln)
		if !strings.HasPrefix(raw, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(raw, "data:"))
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
		delta, _ := choice["delta"].(map[string]any)
		if delta == nil {
			continue
		}
		c, ok := delta["content"].(string)
		if !ok || c == "" {
			continue
		}
		// 保留原行的 "data:" 前缀（含其后空白）与行尾（多为 "\n"）——缓冲行
		// 由 ReadString('\n')/SplitAfter("\n") 产生，丢了行尾会把相邻帧粘在一起。
		lead := "data: "
		if p := strings.Index(ln, "data:"); p >= 0 {
			rest := ln[p+5:]
			lead = ln[:p+5] + rest[:len(rest)-len(strings.TrimLeft(rest, " \t"))]
		}
		term := ""
		if t := strings.TrimRight(ln, " \t\r\n"); len(t) < len(ln) {
			term = ln[len(t):]
		}
		frames = append(frames, frame{index: i, obj: obj, delta: delta, text: c, lead: lead, term: term})
		b.WriteString(c)
	}
	total := b.String()
	stripped := freepi.StripPromoFooter(total)
	if stripped == total {
		return false
	}
	budget := len(stripped)
	for _, f := range frames {
		switch {
		case budget <= 0:
			f.delta["content"] = ""
		case len(f.text) <= budget:
			budget -= len(f.text)
		default:
			f.delta["content"] = f.text[:budget]
			budget = 0
		}
		nb, err := json.Marshal(f.obj)
		if err != nil {
			continue
		}
		lines[f.index] = f.lead + string(nb) + f.term
	}
	return true
}
