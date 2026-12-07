package freepi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ============ 选号 v2 测试（2026-12-02）============
//
// 覆盖：线程键模型隔离、user 兜底次序、在用避让分层、续轮长冷却迁移、
// 迁移拒绝回滚+锁、锁随 Uncool 释放、旧格式粘性键清理、清空端点原语。

func resetStickyRuntime() {
	keyMu.Lock()
	stickyLocks = map[string]lockMark{}
	stickyMigrations = map[string]migrationMark{}
	keyMu.Unlock()
}

func TestThreadKeyModelIsolation(t *testing.T) {
	saved := usage
	t.Cleanup(func() { usage = saved })
	usage = &usageData{}
	resetStickyRuntime()
	t.Cleanup(resetStickyRuntime)

	k1 := threadKey("id:s1", "glm-5.3-flash")
	k2 := threadKey("id:s1", "deepseek-v3")
	if k1 == k2 || !strings.Contains(k1, "\x00") {
		t.Fatalf("same conversation different models must get distinct thread keys: %q vs %q", k1, k2)
	}
	stickyBind(k1, "k1")
	stickyBind(k2, "k2")
	valid := map[string]bool{"k1": true, "k2": true}
	if got := stickyLookup(k1, valid); got != "k1" {
		t.Fatalf("model 1 binding = %q, want k1", got)
	}
	if got := stickyLookup(k2, valid); got != "k2" {
		t.Fatalf("model 2 binding = %q, want k2", got)
	}
	if got := threadKey("id:s1", "freepi:glm-5.3-flash"); got != k1 {
		t.Fatalf("prefix must be stripped from model id: %q", got)
	}
}

func TestConversationKeyUserFallbackOrder(t *testing.T) {
	msgs := []any{map[string]any{"role": "user", "content": "hello"}}
	if got := ConversationKey(context.Background(), map[string]any{"user": "u-1", "messages": msgs}, ""); got != "id:u-1" {
		t.Fatalf("body.user must be used as explicit id, got %q", got)
	}
	if got := ConversationKey(context.Background(), map[string]any{"session_id": "s-1", "user": "u-1", "messages": msgs}, ""); got != "id:s-1" {
		t.Fatalf("session_id must beat user, got %q", got)
	}
	if got := ConversationKey(context.Background(), map[string]any{"conversation_id": "c-1", "user": "u-1", "messages": msgs}, ""); got != "id:c-1" {
		t.Fatalf("conversation_id must beat user, got %q", got)
	}
}

func TestConversationKeyOpeningTaskMessage(t *testing.T) {
	// zcode 抓包结构：system + 7 条 user 脚手架逐字节相同，尾部一条任务文本。
	scaffold := func() []any {
		out := []any{map[string]any{"role": "system", "content": "system scaffold"}}
		for i := 0; i < 7; i++ {
			out = append(out, map[string]any{"role": "user", "content": "same scaffold block"})
		}
		return out
	}
	fixture := func(task string) []any {
		m := scaffold()
		return append(m, map[string]any{"role": "user", "content": task})
	}
	params := func(msgs []any) map[string]any { return map[string]any{"messages": msgs} }
	taskA, taskB := "怎么做西红柿鸡蛋", "一首古风歌词"
	ka := ConversationKey(context.Background(), params(fixture(taskA)), "")
	kb := ConversationKey(context.Background(), params(fixture(taskB)), "")
	if ka == "" || kb == "" || ka == kb {
		t.Fatalf("different opening tasks must yield different keys: %q vs %q", ka, kb)
	}
	if got := ConversationKey(context.Background(), params(fixture(taskA)), ""); got != ka {
		t.Fatalf("replayed request must be stable: %q vs %q", got, ka)
	}

	// 跨轮：追加 assistant + 下一条 user 后，最早 assistant 之前的最后一条
	// user 仍是开场任务，键不变。
	extended := append(append([]any{}, fixture(taskA)...),
		map[string]any{"role": "assistant", "content": "ok"},
		map[string]any{"role": "user", "content": "继续"},
	)
	if got := ConversationKey(context.Background(), params(extended), ""); got != ka {
		t.Fatalf("appending turns must keep the opening-task key: %q vs %q", got, ka)
	}

	// 经典单 user 结构：与旧规则 hash(首条 user) 同值，零迁移扰动。
	classic := map[string]any{"messages": []any{map[string]any{"role": "user", "content": taskA}}}
	sum := sha256.Sum256([]byte("\x00" + taskA))
	if got, want := ConversationKey(context.Background(), classic, ""), "fp:"+hex.EncodeToString(sum[:16]); got != want {
		t.Fatalf("classic single-user key must match old rule: got %q want %q", got, want)
	}

	// 压缩改写开场消息 → 键变（内容派生身份同生同灭）。
	rewritten := fixture("压缩后的摘要")
	if got := ConversationKey(context.Background(), params(rewritten), ""); got == ka {
		t.Fatal("rewriting the opening message must change the key")
	}

	// 显式 ID 压过指纹，且次序：ctx 头 > session_id > conversation_id > user。
	fpParams := map[string]any{"messages": fixture(taskA)}
	if got := ConversationKey(WithStickySession(context.Background(), "hdr"), fpParams, ""); got != "id:hdr" {
		t.Fatalf("ctx header must win, got %q", got)
	}
	withAll := map[string]any{"messages": fixture(taskA), "session_id": "sid", "conversation_id": "cid", "user": "uid"}
	if got := ConversationKey(context.Background(), withAll, ""); got != "id:sid" {
		t.Fatalf("session_id must beat conversation_id/user, got %q", got)
	}
	delete(withAll, "session_id")
	if got := ConversationKey(context.Background(), withAll, ""); got != "id:cid" {
		t.Fatalf("conversation_id must beat user, got %q", got)
	}
	delete(withAll, "conversation_id")
	if got := ConversationKey(context.Background(), withAll, ""); got != "id:uid" {
		t.Fatalf("user must beat fingerprint, got %q", got)
	}
}

func TestInjectTaskMarkerPrefersSystemAndKeepsParams(t *testing.T) {
	params := map[string]any{"messages": []any{
		map[string]any{"role": "system", "content": "system text"},
		map[string]any{"role": "user", "content": "task"},
	}}
	body := BuildBody(params, "glm-5.3-flash", false)
	injectTaskMarker(body, "fp:abc123")
	msgs := body["messages"].([]any)
	sys := msgs[0].(map[string]any)["content"].(string)
	if !strings.HasPrefix(sys, "[afree-task:") || !strings.Contains(sys, "system text") {
		t.Fatalf("system prefix must carry marker, got %q", sys)
	}
	if got := params["messages"].([]any)[0].(map[string]any)["content"]; got != "system text" {
		t.Fatalf("caller params must not be mutated, got %v", got)
	}
	// 标记按会话键稳定派生，不同会话不同标记。
	body2 := BuildBody(params, "glm-5.3-flash", false)
	injectTaskMarker(body2, "fp:def456")
	sys2 := body2["messages"].([]any)[0].(map[string]any)["content"].(string)
	if sys2 == sys {
		t.Fatal("different conversation keys must get different markers")
	}

	// 无 system 时退到首条 user 前缀。
	noSys := map[string]any{"messages": []any{map[string]any{"role": "user", "content": "task"}}}
	b3 := BuildBody(noSys, "glm-5.3-flash", false)
	injectTaskMarker(b3, "id:s1")
	if got := b3["messages"].([]any)[0].(map[string]any)["content"].(string); !strings.HasPrefix(got, "[afree-task:") {
		t.Fatalf("user fallback must carry marker, got %q", got)
	}
}

func TestPickKeyAvoidsBusyKeys(t *testing.T) {
	savedCfg, savedUsage := cfg, usage
	keyIdxMu.Lock()
	savedIdx := keyIdx
	keyIdx = 0
	keyIdxMu.Unlock()
	t.Cleanup(func() {
		cfg, usage = savedCfg, savedUsage
		keyIdxMu.Lock()
		keyIdx = savedIdx
		keyIdxMu.Unlock()
		resetStickyRuntime()
	})
	usage = &usageData{}
	resetStickyRuntime()
	off := false
	cfg = &Config{Keys: []string{"k1", "k2"}, MaxConcurrency: 8, WeightOptimize: &off}

	stickyBind(threadKey("id:active", "m"), "k1")
	if got := PickKey("fill", nil); got != "k2" {
		t.Fatalf("new session must avoid busy key, got %q", got)
	}
	// 全忙：回退完整候选，保持请求流动。
	stickyBind(threadKey("id:active2", "m"), "k2")
	if got := PickKey("fill", nil); got == "" {
		t.Fatal("all-busy pool must fall back to full candidates")
	}
}

func TestChatStickyMigrationOnLongCooling(t *testing.T) {
	savedCfg, savedUsage, savedProvider, savedPath := cfg, usage, clientProvider, UsagePath
	t.Cleanup(func() {
		cfg, usage, clientProvider, UsagePath = savedCfg, savedUsage, savedProvider, savedPath
		resetStickyRuntime()
	})
	UsagePath = ""
	usage = &usageData{}
	resetStickyRuntime()
	off := false
	cfg = &Config{Keys: []string{"k1", "k2"}, MaxConcurrency: 8, WeightOptimize: &off}

	var keys []string
	clientProvider = func(string) *http.Client {
		return &http.Client{Transport: stickyRT(func(r *http.Request) (*http.Response, error) {
			if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
				return stickyResp(200, "{}"), nil
			}
			keys = append(keys, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			return stickyResp(200, `{"choices":[]}`), nil
		})}
	}
	first := map[string]any{"messages": []any{map[string]any{"role": "user", "content": "task"}}}
	cont := map[string]any{"messages": []any{
		map[string]any{"role": "user", "content": "task"},
		map[string]any{"role": "assistant", "content": "ok"},
		map[string]any{"role": "user", "content": "more"},
	}}
	ctx := WithStickySession(context.Background(), "migrate-run")
	resp, _, err := Chat(ctx, first, "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("first chat: %v", err)
	}
	resp.Body.Close()

	Cooldown("k1", time.Hour)
	resp, _, err = Chat(ctx, cont, "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("long cooling continuation must migrate, got %v", err)
	}
	resp.Body.Close()
	if len(keys) != 2 || keys[0] != "k1" || keys[1] != "k2" {
		t.Fatalf("want migration k1->k2, keys=%v", keys)
	}
	tk := threadKey("id:migrate-run", "glm-5.3-flash")
	if got := stickyLookup(tk, map[string]bool{"k1": true, "k2": true}); got != "k2" {
		t.Fatalf("binding must move to k2, got %q", got)
	}
	if owner, locked := stickyLockOwner(tk); locked {
		t.Fatalf("successful migration must not leave a lock, owner=%q", owner)
	}
}

func TestChatStickyMigrationRejectionRollsBackAndLocks(t *testing.T) {
	savedCfg, savedUsage, savedProvider, savedPath := cfg, usage, clientProvider, UsagePath
	t.Cleanup(func() {
		cfg, usage, clientProvider, UsagePath = savedCfg, savedUsage, savedProvider, savedPath
		resetStickyRuntime()
	})
	UsagePath = ""
	usage = &usageData{}
	resetStickyRuntime()
	off := false
	cfg = &Config{Keys: []string{"k1", "k2"}, MaxConcurrency: 8, WeightOptimize: &off}

	reject := `{"choices":[{"message":{"content":"This conversation belongs to another free-pi account. Sharing or rotating accounts isn't allowed."}}]}`
	calls := 0
	var keys []string
	clientProvider = func(string) *http.Client {
		return &http.Client{Transport: stickyRT(func(r *http.Request) (*http.Response, error) {
			if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
				return stickyResp(200, "{}"), nil
			}
			calls++
			k := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			keys = append(keys, k)
			if k == "k2" {
				return stickyResp(200, reject), nil
			}
			return stickyResp(200, `{"choices":[]}`), nil
		})}
	}
	first := map[string]any{"messages": []any{map[string]any{"role": "user", "content": "task"}}}
	cont := map[string]any{"messages": []any{
		map[string]any{"role": "user", "content": "task"},
		map[string]any{"role": "assistant", "content": "ok"},
		map[string]any{"role": "user", "content": "more"},
	}}
	ctx := WithStickySession(context.Background(), "reject-run")
	resp, _, err := Chat(ctx, first, "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("first chat: %v", err)
	}
	resp.Body.Close()

	Cooldown("k1", time.Hour)
	if _, _, err = Chat(ctx, cont, "glm-5.3-flash", false, "fill", nil, nil); err == nil ||
		!strings.Contains(err.Error(), "rejected migrated thread") {
		t.Fatalf("migrated rejection must surface as error, got %v", err)
	}
	tk := threadKey("id:reject-run", "glm-5.3-flash")
	if got := stickyLookup(tk, map[string]bool{"k1": true, "k2": true}); got != "k1" {
		t.Fatalf("rejection must roll back binding to k1, got %q", got)
	}
	if owner, locked := stickyLockOwner(tk); !locked || owner != "k1" {
		t.Fatalf("rejection must lock thread to k1, got owner=%q locked=%v", owner, locked)
	}
	if calls != 2 {
		t.Fatalf("want 2 upstream calls, got %d keys=%v", calls, keys)
	}

	// 锁生效：k1 仍冷却时续轮快速失败，不打上游。
	if _, _, err = Chat(ctx, cont, "glm-5.3-flash", false, "fill", nil, nil); err == nil ||
		!strings.Contains(err.Error(), "locked to key") {
		t.Fatalf("locked thread must fail fast, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("locked thread must not touch upstream, calls=%d", calls)
	}

	// owner 解冻：Uncool 自动释放锁，线程回到 k1。
	Uncool("k1")
	resp, _, err = Chat(ctx, cont, "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("after Uncool the thread must resume on k1: %v", err)
	}
	resp.Body.Close()
	if calls != 3 || keys[len(keys)-1] != "k1" {
		t.Fatalf("want final call on k1, calls=%d keys=%v", calls, keys)
	}
}

func TestStickyRevertExpiredChainNoop(t *testing.T) {
	saved := usage
	t.Cleanup(func() { usage = saved; resetStickyRuntime() })
	usage = &usageData{}
	resetStickyRuntime()
	tk := threadKey("id:expired", "m")
	beginMigration(tk, "k1")
	keyMu.Lock()
	m := stickyMigrations[tk]
	m.At = time.Now().Add(-2 * stickyMigrationTTL)
	stickyMigrations[tk] = m
	keyMu.Unlock()
	if StickyRevertOnRejection(tk) {
		t.Fatal("expired migration chain must not revert")
	}
	if _, ok := usage.StickySessions[tk]; ok {
		t.Fatal("expired chain must not write a binding")
	}
	if _, locked := stickyLockOwner(tk); locked {
		t.Fatal("expired chain must not lock")
	}
}

func TestLoadUsageClearsStickyOnSemanticUpgrade(t *testing.T) {
	savedUsage, savedPath := usage, UsagePath
	t.Cleanup(func() { usage, UsagePath = savedUsage, savedPath })
	dir := t.TempDir()
	path := filepath.Join(dir, "freepi-state.json")
	write := func(v map[string]any) {
		raw, _ := json.Marshal(v)
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		usage = &usageData{}
		UsagePath = path
		loadUsage()
	}

	// 旧语义（无版本号）：即便键是「新格式」，也必须全部清空。
	write(map[string]any{
		"stickySessions": map[string]any{
			"id:legacy":               map[string]any{"key": "k1"},
			"id:new\x00glm-5.3-flash": map[string]any{"key": "k2"},
		},
	})
	if len(usage.StickySessions) != 0 {
		t.Fatalf("semantic upgrade must drop every old binding, got %d", len(usage.StickySessions))
	}
	if usage.StickyKeyVersion != stickyKeyVersion {
		t.Fatalf("version must be stamped, got %d", usage.StickyKeyVersion)
	}

	// 已是当前版本：绑定保留（重启不再清一次）。
	write(map[string]any{
		"stickyKeyVersion": stickyKeyVersion,
		"stickySessions": map[string]any{
			"id:new\x00glm-5.3-flash": map[string]any{"key": "k2"},
		},
	})
	if _, ok := usage.StickySessions["id:new\x00glm-5.3-flash"]; !ok {
		t.Fatal("current-version bindings must survive load")
	}
}

func TestClearStickySessions(t *testing.T) {
	savedUsage, savedPath := usage, UsagePath
	t.Cleanup(func() { usage, UsagePath = savedUsage, savedPath; resetStickyRuntime() })
	UsagePath = ""
	usage = &usageData{}
	resetStickyRuntime()
	tk := threadKey("id:clear", "m")
	stickyBind(tk, "k1")
	beginMigration(tk, "k1")
	keyMu.Lock()
	stickyLocks[tk] = lockMark{Owner: "k1", At: time.Now()}
	keyMu.Unlock()
	ClearStickySessions()
	if len(usage.StickySessions) != 0 {
		t.Fatalf("sticky sessions must be cleared, got %d", len(usage.StickySessions))
	}
	if _, locked := stickyLockOwner(tk); locked {
		t.Fatal("locks must be cleared")
	}
	if _, ok := stickyMigrations[tk]; ok {
		t.Fatal("migrations must be cleared")
	}
}

// 防御：确保 reject.go 的整包体判定对 JSON 与 SSE 都生效（Chat 迁移嗅探用）。
func TestIsSharingRejectionBody(t *testing.T) {
	text := "This conversation belongs to another free-pi account. Sharing or rotating accounts isn't allowed."
	if !IsSharingRejectionBody([]byte(`{"choices":[{"message":{"content":"` + text + `"}}]}`)) {
		t.Fatal("non-stream JSON rejection must be detected")
	}
	if IsSharingRejectionBody([]byte(`{"choices":[{"message":{"content":"hello"}}]}`)) {
		t.Fatal("normal body must not match")
	}
}
