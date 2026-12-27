package upstream

// afree_magpie_logic.go —— 参考 magpie 网关侧小浣熊取证集成的判定信号
// （afree 自有文件，2026-12-27；re-vendor 由 vendor_misakano_panels.py
// 的 LIVE_PRESERVE 整文件保留，Classify/classifyErrorText/handler 接线
// 锚点由 apply_xhx_magpie_logic 重放）。只借逻辑语义，不搬代码：
//
//  1. 内容安全拒绝：HTTP 400 + code 100041 + "Inappropriate input/output
//     rejected for security reasons"。这是内容策略拒绝，不是参数错、
//     更不是账号故障：不罚号、同池换号结果相同（同一内容过滤），应
//     独立判 ErrPolicyRefusal 并以 content_filter 如实回客户端，让其
//     换模型/平台。此前 HTTP 形态混进 ErrClient（与参数错同码），
//     流内形态落 ErrNone 还会被 handler 误报 429。
//  2. 短时频率限流：429 + code 200113「短时间内使用量较高，请稍后再试」
//     与 user_model_rate_limited。HTTP 429 已有软冷却；流内形态文案
//     不一定带 "429" 字样，此前落 ErrNone 不记账。补信号后两路同判
//     ErrSoftRate。

import "strings"

// policyRefusalSignal 文案是否确实是内容安全拒绝：code 与措辞双命中
// 才算（100041 单独出现可能是别的业务码，措辞单独出现可能被引用）。
func policyRefusalSignal(lower string) bool {
	return strings.Contains(lower, "100041") &&
		strings.Contains(lower, "inappropriate input/output")
}

// softRateSignal 流内文案是否为短时频率限流（HTTP 429 已由状态码判，
// 这里补流内无状态码形态）。
func softRateSignal(lower string) bool {
	return strings.Contains(lower, "200113") ||
		strings.Contains(lower, "短时间内使用量较高") ||
		strings.Contains(lower, "user_model_rate_limited")
}
