package gateway

import "testing"

func TestJSONCallRepairAggregated(t *testing.T) {
	allowed := map[string]bool{"get_weather": true}
	chat := map[string]any{"choices": []any{map[string]any{
		"finish_reason": "stop",
		"message":       map[string]any{"content": `<tool_call>{"name": "get_weather", "arguments": {"city": "Beijing"}}</tool_call>`},
	}}}
	r := jsonCallRepairAggregated(chat, allowed)
	if r.convertedCalls() != 1 {
		t.Fatalf("converted=%d", r.convertedCalls())
	}
	msg := getNested(chat, "choices", 0, "message").(map[string]any)
	tcs := msg["tool_calls"].([]any)
	fn := tcs[0].(map[string]any)["function"].(map[string]any)
	if fn["name"] != "get_weather" || fn["arguments"] != `{"city":"Beijing"}` {
		t.Fatalf("fn=%v", fn)
	}
	if getNested(chat, "choices", 0, "finish_reason") != "tool_calls" {
		t.Fatal("finish_reason not rewritten")
	}
}

func TestJSONCallRepairRejectsUnknown(t *testing.T) {
	r := newJSONCallRepair(map[string]bool{"get_weather": true})
	prose, calls := r.feed(`<tool_call>{"name": "shell", "arguments": {"command": "ls"}}</tool_call>`)
	if len(calls) != 0 || prose == "" {
		t.Fatalf("calls=%v prose=%q", calls, prose)
	}
}

func TestJSONCallRepairStreamSplit(t *testing.T) {
	r := newJSONCallRepair(map[string]bool{"get_weather": true})
	p1, c1 := r.feed("hi <tool_ca")
	p2, c2 := r.feed(`ll>{"name":"get_weather","arguments":{"city":"B"}}</tool_call> bye`)
	if p1 != "hi " || len(c1) != 0 || len(c2) != 1 || p2 != " bye" {
		t.Fatalf("%q %v %q %v", p1, c1, p2, c2)
	}
}

func TestGateToolMapping(t *testing.T) {
	g := &textCallGW{names: []string{"read_file", "write_file", "bash", "get_weather"}}
	if n, drop := g.mapGateToolName("read"); drop || n != "read_file" {
		t.Fatalf("read -> %q drop=%v", n, drop)
	}
	if n, drop := g.mapGateToolName("shell"); drop || n != "bash" {
		t.Fatalf("shell -> %q drop=%v", n, drop)
	}
	if _, drop := g.mapGateToolName("skill"); !drop {
		t.Fatal("skill should drop")
	}
	if n, drop := g.mapGateToolName("get_weather"); drop || n != "get_weather" {
		t.Fatalf("client tool changed: %q %v", n, drop)
	}
	if n, drop := g.mapGateToolName("hallucinated"); drop || n != "hallucinated" {
		t.Fatalf("unknown non-gate changed: %q %v", n, drop)
	}
}
