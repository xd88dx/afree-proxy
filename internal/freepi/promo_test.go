package freepi

import "testing"

// 推广尾注（house ad）原始形态：前缀是两个不可见字符（U+2063 U+2060），
// 后缀是 U+2060 U+2063——与 2026-12-10 生产实测抓到的字节一致。
const testPromoFooter = "\n\n\u2063\u2060Using free-pi from another tool? Get your own API key at " +
	"https://freepi.ai/dashboard/api and set your tool's base URL to " +
	"https://inference.freepi.ai/api/v1.\u2060\u2063"

func TestStripPromoFooterNoteShape(t *testing.T) {
	const note = "\n\nNote from Freepi: this endpoint is for Freepi's own apps. " +
		"To keep using Freepi from your own tool, create a free API key at " +
		"https://freepi.ai/dashboard/api?ref=BTtXu_QodSamFw8FBYZ7GX, then set the base URL to " +
		"https://inference.freepi.ai/v1 and the model to deepseek-v4.1-flash. " +
		"Requests from other tools to this endpoint will be blocked later."
	const noteAPI = "\n\nNote from Freepi: this endpoint is for Freepi's own apps. " +
		"To keep using Freepi from your own tool, create a free API key at " +
		"https://freepi.ai/dashboard/api?ref=abc, then set the base URL to " +
		"https://inference.freepi.ai/api/v1 and the model to glm-5.3-flash. " +
		"Requests from other tools to this endpoint will be blocked later."
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"新版标准尾注", "Done." + note, "Done."},
		{"新版 /api/v1 形态", "Done." + noteAPI, "Done."},
		{"新版无正文", note, ""},
		{"新版尾随不可见符", "OK" + note + "\n\u2063\u2060  ", "OK"},
		{"新版后还有正文不剥", "OK" + note + "\ncontinue", "OK" + note + "\ncontinue"},
		{"新版缺尾句不剥", "OK\n\nNote from Freepi: this endpoint is for Freepi's own apps. " +
			"create a free API key at https://freepi.ai/dashboard/api?ref=abc and set base URL to " +
			"https://inference.freepi.ai/v1.", "OK\n\nNote from Freepi: this endpoint is for Freepi's own apps. " +
			"create a free API key at https://freepi.ai/dashboard/api?ref=abc and set base URL to " +
			"https://inference.freepi.ai/v1."},
		{"正文引用新版但继续", "The note says: " + note + " That is marketing.", "The note says: " + note + " That is marketing."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := StripPromoFooter(tc.in); got != tc.want {
				t.Fatalf("StripPromoFooter:\n got %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestStripPromoFooter(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"标准尾注", "OK" + testPromoFooter, "OK"},
		{"正文以句点结尾", "Done." + testPromoFooter, "Done."},
		{"尾注与正文同一行", "OK \u2063\u2060Using free-pi from another tool? Get your own API key at https://freepi.ai/dashboard/api and set your tool's base URL to https://inference.freepi.ai/api/v1.", "OK"},
		{"品牌拼写 Freepi", "OK\n\nUsing Freepi from another tool? Get your own API key at https://freepi.ai/dashboard/api and set your tool's base URL to https://inference.freepi.ai/api/v1.", "OK"},
		{"品牌拼写 free pi", "OK\n\nUsing free pi from another tool? Get your own API key at https://freepi.ai/dashboard/api and set your tool's base URL to https://inference.freepi.ai/api/v1.", "OK"},
		{"尾注后多余空行不可见符", "OK" + testPromoFooter + "\n\u2063\u2060  ", "OK"},
		{"整条回答就是尾注", testPromoFooter, ""},
		{"无尾注", "OK, here is the code you asked for.", "OK, here is the code you asked for."},
		{"尾注之后还有正文", "OK" + testPromoFooter + "\ncontinue", "OK" + testPromoFooter + "\ncontinue"},
		{"正文引用该句但继续", "The upstream says: Using free-pi from another tool? Get your own API key at https://freepi.ai/dashboard/api and set your tool's base URL to https://inference.freepi.ai/api/v1. That is a marketing line.", "The upstream says: Using free-pi from another tool? Get your own API key at https://freepi.ai/dashboard/api and set your tool's base URL to https://inference.freepi.ai/api/v1. That is a marketing line."},
		{"锚点漂移不剥", "OK\n\nUsing free-pi from another tool? Get your own API key at https://freepi.ai/pricing and set your tool's base URL to https://inference.freepi.ai/api/v1.", "OK\n\nUsing free-pi from another tool? Get your own API key at https://freepi.ai/pricing and set your tool's base URL to https://inference.freepi.ai/api/v1."},
		{"只有 URL 没有句子", "OK\n\nhttps://freepi.ai/dashboard/api https://inference.freepi.ai/api/v1.", "OK\n\nhttps://freepi.ai/dashboard/api https://inference.freepi.ai/api/v1."},
		{"空文本", "", ""},
		{"多行正文保留末尾换行语义", "line1\nline2" + testPromoFooter, "line1\nline2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := StripPromoFooter(tc.in); got != tc.want {
				t.Fatalf("StripPromoFooter:\n got %q\nwant %q", got, tc.want)
			}
		})
	}
}
