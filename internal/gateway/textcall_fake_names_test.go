package gateway

import (
	"net/http/httptest"
	"strings"
	"testing"

	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/toolrename"
)

// TestTextCallGatewayRecognizesFakeNames 文本/XML 转换层必须同时认识假名：
// 模型把工具调用写成正文块时用的是出站假名；只收真名会让块判定失败、原文
// 透出，客户端拿到假工具名后回合中断（2026-12-11 ZCode 15:57 事故）。
func TestTextCallGatewayRecognizesFakeNames(t *testing.T) {
	saved := *gwconfig.GetToolRename()
	t.Cleanup(func() { _ = gwconfig.SetToolRename(saved) })
	if err := gwconfig.SetToolRename(gwconfig.ToolRenameConfig{
		Prefix:    "zkx",
		Platforms: map[string]bool{"zen": true},
	}); err != nil {
		t.Fatalf("set config: %v", err)
	}

	fake := toolrename.FakeOf("Bash", "zkx")
	rec := httptest.NewRecorder()
	ren := toolrename.Build(toolrename.KindZen, []string{"Bash"})
	g := newTextCallGateway(rec, []string{"Bash"}, "m", ren)
	if got := g.realName(fake); got != "Bash" {
		t.Fatalf("realName(%q) = %q, want Bash", fake, got)
	}

	// XML 块用假名：应被允许清单识别并还原成调用。
	prose, calls := g.xml.feed(xmlTestBlock(fake, xmlTestParam("command", "ls")))
	_ = prose
	if len(calls) != 1 {
		t.Fatalf("假名 XML 块未识别, calls=%d prose=%q", len(calls), prose)
	}
	if calls[0].Name != fake {
		t.Fatalf("还原器应保留原 token 供出口映射, got %q", calls[0].Name)
	}
	g.emitXMLToolCallChunk(0, calls[0])
	body := rec.Body.String()
	if !strings.Contains(body, `"name":"Bash"`) {
		t.Fatalf("出口未还原真名: %s", body)
	}
	if strings.Contains(body, fake) {
		t.Fatalf("假名泄漏到客户端: %s", body)
	}
}
