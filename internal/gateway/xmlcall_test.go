package gateway

import (
	"encoding/json"
	"strings"
	"testing"
)

// xmlTestBlock 用 llama/nemotron chat template 的实际行结构拼一个完整块。
func xmlTestBlock(name string, params ...string) string {
	s := "<function=" + name + ">"
	for _, p := range params {
		s += "\n" + p
	}
	return s + "\n</function>"
}

func xmlTestParam(k, v string) string {
	return "<parameter=" + k + ">" + v + "</parameter>"
}

func xmlBashAllowed() map[string]bool {
	return map[string]bool{"Bash": true, "edit": true}
}

func TestXMLRepairCompleteBlock(t *testing.T) {
	text := "前缀" + xmlTestBlock("Bash",
		xmlTestParam("command", "ls -la"),
		xmlTestParam("timeout", "30")) + "后缀"
	r := newXMLRepair(xmlBashAllowed())
	prose, calls := r.feed(text)
	prose += r.flush()
	if len(calls) != 1 {
		t.Fatalf("want 1 call, got %d (prose=%q)", len(calls), prose)
	}
	if calls[0].Name != "Bash" {
		t.Fatalf("want name Bash, got %q", calls[0].Name)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(calls[0].Arguments), &args); err != nil {
		t.Fatalf("args not JSON: %v (%q)", err, calls[0].Arguments)
	}
	if args["command"] != "ls -la" {
		t.Fatalf("want command ls -la, got %v", args["command"])
	}
	// 数字参数 JSON 探测成功应转为数值
	if v, ok := args["timeout"].(float64); !ok || v != 30 {
		t.Fatalf("want timeout number 30, got %v (%T)", args["timeout"], args["timeout"])
	}
	if prose != "前缀后缀" {
		t.Fatalf("want prose 前缀后缀, got %q", prose)
	}
	if r.seenBlocks() != 1 || r.convertedCalls() != 1 || r.rejectedBlocks() != 0 {
		t.Fatalf("stats seen=%d converted=%d rejected=%d", r.seenBlocks(), r.convertedCalls(), r.rejectedBlocks())
	}
}

func TestXMLRepairRejectedNameKeepsText(t *testing.T) {
	// 工具名不在声明清单（含把 id 填进 name 位的混乱形态）→ 识别到但拒绝，
	// 必须原文回吐、不吞字节。
	text := xmlTestBlock("byt_9b9a8d05a7ec", xmlTestParam("command", "ls"))
	r := newXMLRepair(xmlBashAllowed())
	prose, calls := r.feed(text)
	prose += r.flush()
	if len(calls) != 0 {
		t.Fatalf("want 0 call, got %d", len(calls))
	}
	if prose != text {
		t.Fatalf("want verbatim, got %q", prose)
	}
	if r.rejectedBlocks() != 1 {
		t.Fatalf("want rejected=1, got %d", r.rejectedBlocks())
	}
}

func TestXMLRepairUnclosedFlushesVerbatim(t *testing.T) {
	// 块未闭合（流被截断）→ flush 原文回吐。
	text := "正文" + "<function=Bash>" + xmlTestParam("command", "ls")
	r := newXMLRepair(xmlBashAllowed())
	prose, calls := r.feed(text)
	prose += r.flush()
	if len(calls) != 0 {
		t.Fatalf("want 0 call, got %d", len(calls))
	}
	if prose != text {
		t.Fatalf("want verbatim %q, got %q", text, prose)
	}
}

func TestXMLRepairJunkBetweenParamsRejected(t *testing.T) {
	// parameter 之间夹带正文 → 整块拒绝、原文回吐。
	inner := xmlTestParam("command", "ls") + "思考中" + xmlTestParam("timeout", "5")
	text := "<function=Bash>" + inner + "</function>"
	r := newXMLRepair(xmlBashAllowed())
	prose, calls := r.feed(text)
	prose += r.flush()
	if len(calls) != 0 || prose != text {
		t.Fatalf("want verbatim, got calls=%d prose=%q", len(calls), prose)
	}
}

func TestXMLRepairMultipleCalls(t *testing.T) {
	text := xmlTestBlock("Bash", xmlTestParam("command", "a")) +
		xmlTestBlock("edit", xmlTestParam("path", "b"))
	r := newXMLRepair(xmlBashAllowed())
	prose, calls := r.feed(text)
	prose += r.flush()
	if len(calls) != 2 {
		t.Fatalf("want 2 calls, got %d", len(calls))
	}
	if calls[0].Name != "Bash" || calls[1].Name != "edit" {
		t.Fatalf("want [Bash edit], got [%s %s]", calls[0].Name, calls[1].Name)
	}
	if prose != "" {
		t.Fatalf("want empty prose, got %q", prose)
	}
}

func TestXMLRepairByteByByteStream(t *testing.T) {
	// 逐字节喂：锚截断态 hold、块态等待全都要扛住，结果与整块一致。
	text := "前" + xmlTestBlock("Bash", xmlTestParam("command", "git status")) + "后"
	r := newXMLRepair(xmlBashAllowed())
	var sb strings.Builder
	var calls []xmlCall
	for _, ch := range text {
		p, c := r.feed(string(ch))
		sb.WriteString(p)
		calls = append(calls, c...)
	}
	p, c := r.feed("")
	sb.WriteString(p)
	calls = append(calls, c...)
	sb.WriteString(r.flush())
	if len(calls) != 1 || calls[0].Name != "Bash" {
		t.Fatalf("want 1 Bash call, got %d", len(calls))
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(calls[0].Arguments), &args); err != nil {
		t.Fatalf("args not JSON: %v", err)
	}
	if args["command"] != "git status" {
		t.Fatalf("want git status, got %v", args["command"])
	}
	if sb.String() != "前后" {
		t.Fatalf("want prose 前后, got %q", sb.String())
	}
}

func TestXMLRepairNoFalsePositive(t *testing.T) {
	// 正文里讲解 <function= 语法（锚命中但名单外）→ 原文回吐零误伤。
	text := "格式如 <function=toolname> 所示，其中 <parameter=key> 为参数名。"
	r := newXMLRepair(xmlBashAllowed())
	prose, calls := r.feed(text)
	prose += r.flush()
	if len(calls) != 0 || prose != text {
		t.Fatalf("want verbatim, got calls=%d prose=%q", len(calls), prose)
	}
}

func TestXMLRepairEmptyParamsAndStringFallback(t *testing.T) {
	// 无参数块 → "{}"；非法 JSON 值退化为字符串（保留原文）。
	text := xmlTestBlock("Bash") + xmlTestBlock("Bash", xmlTestParam("command", "echo <hi>"))
	r := newXMLRepair(xmlBashAllowed())
	_, calls := r.feed(text)
	if len(calls) != 2 {
		t.Fatalf("want 2 calls, got %d", len(calls))
	}
	if calls[0].Arguments != "{}" {
		t.Fatalf("want {}, got %q", calls[0].Arguments)
	}
	// json.Marshal 会把 < 转义成 \u003c（与 parseDSMLParams 的 Marshal 行为一致，
	// 客户端解析后语义等价），按解析值校验而不是比对原文。
	var a2 map[string]any
	if err := json.Unmarshal([]byte(calls[1].Arguments), &a2); err != nil {
		t.Fatalf("args not JSON: %v", err)
	}
	if a2["command"] != "echo <hi>" {
		t.Fatalf("want string fallback echo <hi>, got %v", a2["command"])
	}
}

func TestXMLRepairWithToolCallWrapper(t *testing.T) {
	// <tool_call> 包裹形态：XML 层只管 function 块，包裹行留给 textcall 剥离
	// ——块解析不受包裹影响。
	text := "<tool_call>\n" + xmlTestBlock("Bash", xmlTestParam("command", "ls")) + "\n</tool_call>"
	r := newXMLRepair(xmlBashAllowed())
	prose, calls := r.feed(text)
	prose += r.flush()
	if len(calls) != 1 || calls[0].Name != "Bash" {
		t.Fatalf("want 1 Bash call, got %d", len(calls))
	}
	if !strings.Contains(prose, "<tool_call>") || !strings.Contains(prose, "</tool_call>") {
		t.Fatalf("wrapper lines must survive here, got %q", prose)
	}
}

func TestXMLRepairDisabled(t *testing.T) {
	r := newXMLRepair(nil)
	text := xmlTestBlock("Bash", xmlTestParam("command", "ls"))
	prose, calls := r.feed(text)
	if prose != text || len(calls) != 0 {
		t.Fatal("disabled repair must pass through verbatim")
	}
}

func TestXMLRepairAggregated(t *testing.T) {
	block := xmlTestBlock("Bash", xmlTestParam("command", "ls -la"))
	chat := map[string]any{
		"choices": []any{map[string]any{
			"finish_reason": "stop",
			"message": map[string]any{
				"role":    "assistant",
				"content": "我来执行：" + block,
			},
		}},
	}
	xr := xmlRepairAggregated(chat, xmlBashAllowed())
	if xr.convertedCalls() != 1 {
		t.Fatalf("want 1 converted, got %d", xr.convertedCalls())
	}
	ch := chat["choices"].([]any)[0].(map[string]any)
	if ch["finish_reason"] != "tool_calls" {
		t.Fatalf("finish_reason want tool_calls, got %v", ch["finish_reason"])
	}
	msg := ch["message"].(map[string]any)
	if msg["content"] != "我来执行：" {
		t.Fatalf("prose mismatch: %q", msg["content"])
	}
	tcs := msg["tool_calls"].([]any)
	if len(tcs) != 1 {
		t.Fatalf("want 1 tool_call, got %d", len(tcs))
	}
	fn := tcs[0].(map[string]any)["function"].(map[string]any)
	if fn["name"] != "Bash" {
		t.Fatalf("want Bash, got %v", fn["name"])
	}
	// 已有结构化 tool_calls 的响应必须跳过（与 DSML 先后互斥）。
	chat2 := map[string]any{
		"choices": []any{map[string]any{
			"finish_reason": "stop",
			"message": map[string]any{
				"role": "assistant", "content": block,
				"tool_calls": []any{map[string]any{"id": "x"}},
			},
		}},
	}
	if xr2 := xmlRepairAggregated(chat2, xmlBashAllowed()); xr2.convertedCalls() != 0 {
		t.Fatal("must skip when structured tool_calls exist")
	}
}
