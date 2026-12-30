package upstream

// afree_magpie_logic.go —— 参考 magpie 网关侧 CodeArts 取证集成的判定逻辑
// （afree 自有文件，2026-12-27；re-vendor 由 vendor_codearts.py 的
// LIVE_PRESERVE 整文件保留）。只借逻辑语义，不搬代码：
//
//  1. 上下文超长（InferHub.ModelArts.81001.400）：上游两种说法——
//     "Prompt length exceeds: the prompt length N must less than the maximum
//     input length M" 与 "input token limit is N"。这是请求形状问题：
//     换账号结果相同，不得罚号、不得轮转，应直接回 context_length_exceeded
//     让客户端压缩上下文。此前落 default 分支 NoteError+换号，整池陪罚。
//  2. 词表过滤话术：上游过滤时以 HTTP 200 + finish_reason=content_filter
//     回一句固定话术，整段正文就是那一句。这不是模型回答，记成功会让
//     客户端把拒绝当答复、用量台账也记假成功。判定口径与 magpie 一致：
//     正文去空白后与话术整句相等才算（以话术开头但还有更多内容的是模型
//     自己的话，原样放行）。

import (
	"errors"
	"strings"
)

// IsContextOverflowError 上游错误是否为上下文超长（请求形状问题）。
// 与 IsRequestParamError 同级：不罚号、不轮转。判定只认 typed 错误文本，
// 避免任意网络错误文案误判。
func IsContextOverflowError(err error) bool {
	var apiErr *ApiError
	var streamErr *UpstreamError
	switch {
	case errors.As(err, &apiErr):
		return isContextOverflowMessage(apiErr.Message)
	case errors.As(err, &streamErr):
		return isContextOverflowMessage(streamErr.Code + " " + streamErr.Msg)
	default:
		return false
	}
}

func isContextOverflowMessage(message string) bool {
	low := strings.ToLower(message)
	return strings.Contains(low, "inferhub.modelarts.81001") ||
		strings.Contains(low, "prompt length exceeds") ||
		strings.Contains(low, "maximum input length") ||
		strings.Contains(low, "input token limit is")
}

// CannedRefusalLine 上游词表过滤的固定话术（整句）。deepseek 系实测
// 10/10 同一句；新话术实测到时在此追加，不要按前缀猜。
const CannedRefusalLine = "作为一个人工智能语言模型，我还没学习如何回答这个问题，您可以向我问一些其它的问题，我会尽力帮您解决的。"

// IsCannedRefusal 正文是否为过滤话术整句。finish 为 content_filter 时
// 直接判拒绝（上游已明说）；finish 缺失/其他时只认整句相等，避免把
// 模型正常引用这句话的回答误杀。
func IsCannedRefusal(content, finish string) bool {
	if strings.TrimSpace(content) != CannedRefusalLine {
		return false
	}
	return finish == "" || finish == "content_filter" || finish == "stop"
}

// CannedPrefixPossible 正文（流式累积中）是否仍可能是过滤话术的前缀：
// 流式扣留判据——仍是前缀就先扣住不下发，一旦分叉立即放行。
func CannedPrefixPossible(content string) bool {
	t := strings.TrimSpace(content)
	return t == "" || strings.HasPrefix(CannedRefusalLine, t)
}

// isRateExceededMessage 文案是否在说「速率被超」（magpie 2026-12-30 取证，
// DevEco/CodeArts 会话开太快回 "New session request rate exceeded. Please
// retry later"，type 叫 UserSessionLimitExceeded）。这是瞬时限流：按 429
// 软冷却换号即可；此前 classifySSEError 不认这组词，内嵌形态落 502 按
// 上游故障罚号。只认 rate 与 exceeded 的明确搭配，不认裸 exceeded
// （额度耗尽也是 exceeded，那是另一档）。
func isRateExceededMessage(low string) bool {
	return strings.Contains(low, "rate exceeded") ||
		strings.Contains(low, "rate has been exceeded") ||
		strings.Contains(low, "exceeded your request rate")
}
