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

// 新版 house ad（2026-12-13 实测，ref 每次请求不同）：
//
//	"Note from Freepi: this endpoint is for Freepi's own apps. To keep using
//	 Freepi from your own tool, create a free API key at
//	 https://freepi.ai/dashboard/api?ref=<token>, then set the base URL to
//	 https://inference.freepi.ai/v1 and the model to <model>. Requests from
//	 other tools to this endpoint will be blocked later."
//
// 与旧版差异：开头句、URL1 带 ?ref=、URL2 是 /v1（无 /api）、多一句封禁预告。
// 判据仍取窄：固定首句 + 两个 URL + 固定尾句，四者顺序一致且尾句之后无正文。
var promoNoteStarts = []string{"Note from Freepi:"}

// promoNoteTail 新版尾句；结尾句点不纳入锚点——line 进入匹配前已去掉尾部
// 句点类字符（promoTrail），句点由 promoTrail 校验兜住。
const promoNoteTail = "Requests from other tools to this endpoint will be blocked later"

// promoNoteURL2s 新版第二个 URL 的两种形态（有无 /api 都见过）。
var promoNoteURL2s = []string{"inference.freepi.ai/api/v1", "inference.freepi.ai/v1"}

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

// legacyPromoStart 旧版尾注在 line 内的起始位置；不匹配返回 -1。
func legacyPromoStart(line string) int {
	start := -1
	for _, s := range promoStarts {
		if i := indexFold(line, s); i >= 0 && (start < 0 || i < start) {
			start = i
		}
	}
	if start < 0 {
		return -1
	}
	tail := line[start:]
	u1 := indexFold(tail, promoURL1)
	u2 := indexFold(tail, promoURL2)
	if u1 < 0 || u2 < 0 || u2 < u1 {
		return -1
	}
	rest := tail[u2+len(promoURL2):]
	if strings.Trim(rest, promoWrap) != "" {
		return -1
	}
	return start
}

// notePromoStart 新版尾注在 line 内的起始位置；不匹配返回 -1。
func notePromoStart(line string) int {
	start := -1
	for _, s := range promoNoteStarts {
		if i := indexFold(line, s); i >= 0 && (start < 0 || i < start) {
			start = i
		}
	}
	if start < 0 {
		return -1
	}
	tail := line[start:]
	u1 := indexFold(tail, promoURL1)
	if u1 < 0 {
		return -1
	}
	u2 := -1
	for _, s := range promoNoteURL2s {
		if i := indexFold(tail, s); i >= 0 && (u2 < 0 || i < u2) {
			u2 = i
		}
	}
	if u2 < 0 || u2 < u1 {
		return -1
	}
	t := indexFold(tail, promoNoteTail)
	if t < 0 || t < u2 {
		return -1
	}
	// 尾句之后只允许句点/空白/不可见字符，防止尾随正文被连带删除。
	if strings.Trim(tail[t+len(promoNoteTail):], promoTrail) != "" {
		return -1
	}
	return start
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
	start := legacyPromoStart(line)
	if n := notePromoStart(line); n >= 0 && (start < 0 || n < start) {
		start = n
	}
	if start < 0 {
		return text
	}
	// 尾注前的空行/不可见包裹字符一并退掉，句点仍视为正文标点保留。
	return trimPromoSet(text[:lineStart+start], promoWrap)
}
