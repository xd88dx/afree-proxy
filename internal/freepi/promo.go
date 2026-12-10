package freepi

import (
	"strings"
	"unicode/utf8"
)

// ============ 上游推广尾注（house ad）精确剥离（2026-12-11）============
//
// 背景：FreePI 免费层靠广告/推广支撑，服务端会在**部分**完成的回答末尾追加
// 一段推广文案，形如：
//
//	"\n\n⁣⁠Using free-pi from another tool? Get your own API key at
//	 https://freepi.ai/dashboard/api and set your tool's base URL to
//	 https://inference.freepi.ai/api/v1.⁠⁣"
//
// 句子两端包着不可见字符（U+2063 INVISIBLE SEPARATOR + U+2060 WORD JOINER），
// 以普通 assistant 正文 delta 下发——客户端看到的是「模型在回答末尾说了句
// 广告」。2026-12-10/11 实测：同一 key/头/body 多次重放，命中是概率性的
// （服务端采样注入），与请求头、模型、tools、stream、账号都无确定关系；因此
// 只能在下游出口剥，不能靠改请求头根治（UA 等身份头按真实 CLI 实测对齐，
// 见 client.go freepiUserAgent / adsNextHeaders）。
//
// 剥离判据刻意收窄：只在**回答末尾最后一行**且整段尾巴就是这句推广时剥，
// 正文里引用/讨论这句话不会被误删；上游改文案后锚点失配则不剥（宁可漏剥，
// 不可误删正文）。

// promoStarts 句子开头的可接受拼写（品牌连字符/空格/大小写变体）。
var promoStarts = []string{
	"Using free-pi from another tool?",
	"Using freepi from another tool?",
	"Using free pi from another tool?",
}

const (
	// promoURL1 / promoURL2 推广文案里必须同时出现的两个固定字串。
	promoURL1 = "freepi.ai/dashboard/api"
	promoURL2 = "inference.freepi.ai/api/v1"
	// promoTrail 尾注之后允许出现的字符：空白、句点/斜杠与常见不可见字符
	// （U+2060 WORD JOINER、U+2063 INVISIBLE SEPARATOR、U+200B ZERO WIDTH
	// SPACE、U+FEFF BOM/ZWNBSP）。其余内容视为正文，不剥。
	promoTrail = " \t\r\n./\u2060\u2063\u200b\ufeff"
	// promoWrap 尾注两侧包裹用的空白与不可见字符（不含句点/斜杠——那是正文
	// 可能以之结尾的字符，退空行时不能误删）。
	promoWrap = " \t\r\n\u2060\u2063\u200b\ufeff"
)

// indexFold 返回 sub 在 s 中首次出现的位置（ASCII 大小写不敏感）。
// sub 是纯 ASCII，只在码点边界上比较，避免切进多字节字符。
func indexFold(s, sub string) int {
	n := len(sub)
	if n == 0 {
		return 0
	}
	for i := 0; i+n <= len(s); i++ {
		if i > 0 && !utf8.RuneStart(s[i]) {
			continue
		}
		if strings.EqualFold(s[i:i+n], sub) {
			return i
		}
	}
	return -1
}

// trimPromoSet 去掉末尾属于 set 的字符（按 rune，避免劈开多字节字符）。
func trimPromoSet(s, set string) string {
	for {
		r, size := utf8.DecodeLastRuneInString(s)
		if size == 0 {
			return s
		}
		if !strings.ContainsRune(set, r) {
			return s
		}
		s = s[:len(s)-size]
	}
}

// StripPromoFooter 若 text 末尾是 FreePI 推广尾注，返回去掉它的文本；否则
// 原样返回。只在最后一行匹配，且要求尾注之后除空白/句点/不可见字符外没有
// 任何正文——保证正文里引用这句话不被误删。
func StripPromoFooter(text string) string {
	if text == "" {
		return text
	}
	t := trimPromoSet(text, promoTrail)
	if t == "" {
		return text
	}
	lineStart := strings.LastIndexByte(t, '\n') + 1
	line := t[lineStart:]
	start := -1
	for _, s := range promoStarts {
		if i := indexFold(line, s); i >= 0 && (start < 0 || i < start) {
			start = i
		}
	}
	if start < 0 {
		return text
	}
	tail := line[start:]
	u1 := indexFold(tail, promoURL1)
	u2 := indexFold(tail, promoURL2)
	if u1 < 0 || u2 < 0 || u2 < u1 {
		return text
	}
	rest := tail[u2+len(promoURL2):]
	if strings.Trim(rest, promoWrap) != "" {
		return text
	}
	// 尾注前的空行/不可见包裹字符一并退掉，句点仍视为正文标点保留。
	return trimPromoSet(text[:lineStart+start], promoWrap)
}
