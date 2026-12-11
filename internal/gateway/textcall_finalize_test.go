package gateway

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// finalize 截断流回归（2026-12-02 审计遗留 E 修复）：DSML flush 尾块必须先过
// XML 还原层再喂 textcall 过滤器——截断流收尾时 DSML 尾块里若含 XML 风格工具
// 标记，应转成结构化调用而不是当正文下发。

// runTextcallSSE 把 events 逐帧写进网关并以 [DONE] 收尾，返回客户端收到的
// 全部输出。
func runTextcallSSE(t *testing.T, g *textCallGW, events ...string) string {
	t.Helper()
	for _, e := range events {
		if _, err := strings.NewReader(e).WriteTo(g); err != nil {
			t.Fatalf("write event: %v", err)
		}
	}
	if _, err := strings.NewReader("data: [DONE]\n\n").WriteTo(g); err != nil {
		t.Fatalf("write done: %v", err)
	}
	return g.ResponseWriter.(*httptest.ResponseRecorder).Body.String()
}

func newTextCallGWForTest() *textCallGW {
	rec := httptest.NewRecorder()
	return newTextCallGateway(rec, []string{"Bash"}, "test-model", nil)
}

func TestFinalizeDSMLTailFeedsXMLLayer(t *testing.T) {
	g := newTextCallGWForTest()
	// 正文帧把一个完整 XML Bash 块放进 DSML 未闭合块：DSML 层整段暂扣，
	// finalize 时经 dsml.flush() 吐出——修复前直喂 filter（XML 标记当正文
	// 下发），修复后先过 XML 层转成结构化 tool_calls。
	xmlBlock := xmlTestBlock("Bash", xmlTestParam("command", "ls -la"))
	out := runTextcallSSE(t, g,
		sseLine(map[string]any{
			"choices": []any{map[string]any{"delta": map[string]any{"content": "<｜｜DSML｜｜打开\n" + xmlBlock}}},
		}))
	if strings.Contains(out, "<function=") {
		t.Fatalf("XML 工具标记被当正文下发（未过 XML 还原层）: %s", out)
	}
	if !strings.Contains(out, `"tool_calls"`) || !strings.Contains(out, `"Bash"`) {
		t.Fatalf("截断流的 DSML 尾块未还原出结构化调用: %s", out)
	}
}

func TestFinalizeDSMLTailPlainProseUnchanged(t *testing.T) {
	g := newTextCallGWForTest()
	// 尾块纯文本：经 XML 层原样通过、filter 放行——不吞字节、不误转。
	out := runTextcallSSE(t, g,
		sseLine(map[string]any{
			"choices": []any{map[string]any{"delta": map[string]any{"content": "<｜｜DSML｜｜打开\n普通正文尾巴"}}},
		}))
	if !strings.Contains(out, "普通正文尾巴") {
		t.Fatalf("DSML 尾块纯文本被吞: %s", out)
	}
	if strings.Contains(out, "tool_calls") {
		t.Fatalf("纯文本尾块被误转成调用: %s", out)
	}
}

// 还原出的调用参数可解析回原值。
func TestFinalizeDSMLTailCallArguments(t *testing.T) {
	g := newTextCallGWForTest()
	xmlBlock := xmlTestBlock("Bash", xmlTestParam("command", "echo hi"))
	out := runTextcallSSE(t, g,
		sseLine(map[string]any{
			"choices": []any{map[string]any{"delta": map[string]any{"content": "<｜｜DSML｜｜打开\n" + xmlBlock}}},
		}))
	re := regexp.MustCompile(`"arguments":\s*"((?:[^"\\]|\\.)*)"`)
	m := re.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no arguments in output: %s", out)
	}
	var args string
	if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &args); err != nil {
		t.Fatalf("arguments not a JSON string: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(args), &obj); err != nil {
		t.Fatalf("arguments not JSON object: %v (%q)", err, args)
	}
	if obj["command"] != "echo hi" {
		t.Fatalf("want command echo hi, got %v", obj["command"])
	}
}
