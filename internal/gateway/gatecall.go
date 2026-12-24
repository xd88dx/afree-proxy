package gateway

// gatecall.go zen gate 工具调用的客户端映射层。
//
// 背景（2026-12-24 现网审计）：zen 免费层请求必须携带 opencode 官方工具集
// （edit/glob/grep/question/read/shell/skill/subagent/webfetch/websearch/
// write/execute，见 zen.ZenGateToolSpecs）才能过指纹闸，客户端工具与 gate
// 工具合并下发。模型偶尔会调用 gate 工具而非客户端工具（实测
// opcd:flint-v1.1-free 调 shell、opcd:big-pickle 调 read），客户端不认识
// 这些名字，agent 框架报错或回合终止。
//
// 处理（网关统一出口 textCallGW，流式/非流式共用）：
//   - 工具名在客户端声明清单里（含改名假名）：原样透传；
//   - 工具名是 gate 工具且客户端有语义等价物：改名映射（参数原样，
//     gate 与主流客户端工具的参数形态基本一致：path/command/pattern 等）；
//   - gate 工具无客户端等价物：丢弃该调用（流式连同后续参数分片），
//     避免客户端收到无法执行的未知工具；丢弃计数进日志。
// 非 gate 的未知工具名不处理（模型幻觉名由客户端/上层闸门处置，不在此吞）。

import "strings"

// gateToolEquivalents gate 名 → 客户端等价名候选（按常见程度排序，
// 匹配大小写不敏感，命中后用客户端声明的规范名）。
var gateToolEquivalents = map[string][]string{
	"read":      {"read", "read_file", "readfile", "view_file", "cat"},
	"write":     {"write", "write_file", "writefile", "create_file"},
	"edit":      {"edit", "edit_file", "editfile", "str_replace_editor", "apply_patch"},
	"shell":     {"bash", "shell", "execute_command", "run_command", "terminal", "exec"},
	"glob":      {"glob", "find_files", "list_files"},
	"grep":      {"grep", "search_files", "search_code", "ripgrep"},
	"webfetch":  {"webfetch", "web_fetch", "fetch_url", "fetch"},
	"websearch": {"websearch", "web_search", "search_web"},
	"subagent":  {"task", "subagent", "agent"},
	"question":  {"ask_user", "question", "askuserquestion"},
	"skill":     {"skill"},
	"execute":   {"execute", "run_code", "code_interpreter"},
}

// mapGateToolName 判定一个结构化 tool_call 名字：
// 返回 (映射后名字, 是否丢弃)。客户端已声明的名字（含假名）原样返回。
func (g *textCallGW) mapGateToolName(name string) (string, bool) {
	for _, n := range g.names {
		if n == name {
			return name, false
		}
	}
	cands, isGate := gateToolEquivalents[strings.ToLower(name)]
	if !isGate {
		return name, false
	}
	// 客户端声明名大小写不敏感索引（真名优先于假名：g.names 前段是真名）
	byLower := map[string]string{}
	for _, n := range g.names {
		if _, ok := byLower[strings.ToLower(n)]; !ok {
			byLower[strings.ToLower(n)] = n
		}
	}
	for _, c := range cands {
		if real, ok := byLower[c]; ok {
			if _, isFake := g.fakeToReal[real]; isFake {
				continue // 假名不是客户端等价物，继续找真名
			}
			return real, false
		}
	}
	return name, true
}

// mapGateToolCallsChat 非流式聚合形态：映射/丢弃 message.tool_calls 里的
// gate 调用；全部被丢弃且 finish_reason=tool_calls 时改回 stop 并补正文说明，
// 避免客户端等一个不存在的工具结果。
func (g *textCallGW) mapGateToolCallsChat(obj map[string]any) {
	chs, _ := obj["choices"].([]any)
	if len(chs) == 0 {
		return
	}
	ch, _ := chs[0].(map[string]any)
	msg, _ := ch["message"].(map[string]any)
	if msg == nil {
		return
	}
	tcs, _ := msg["tool_calls"].([]any)
	if len(tcs) == 0 {
		return
	}
	kept := make([]any, 0, len(tcs))
	dropped := 0
	for _, e := range tcs {
		tc, _ := e.(map[string]any)
		fn, _ := tc["function"].(map[string]any)
		name, _ := fn["name"].(string)
		if name == "" {
			kept = append(kept, e)
			continue
		}
		mapped, drop := g.mapGateToolName(name)
		if drop {
			dropped++
			continue
		}
		if mapped != name {
			fn["name"] = mapped
			g.gateRemapped++
		}
		kept = append(kept, e)
	}
	if dropped == 0 {
		return
	}
	g.gateDroppedN += dropped
	if len(kept) == 0 {
		delete(msg, "tool_calls")
		if fr, _ := ch["finish_reason"].(string); fr == "tool_calls" {
			ch["finish_reason"] = "stop"
		}
		if content, _ := msg["content"].(string); strings.TrimSpace(content) == "" {
			msg["content"] = "（上游模型调用了客户端未声明的工具，已忽略该调用。）"
		}
	} else {
		msg["tool_calls"] = kept
	}
}
