package freepi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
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
	injectTaskMarker(body, "fp:abc123", 0)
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
	injectTaskMarker(body2, "fp:def456", 0)
	sys2 := body2["messages"].([]any)[0].(map[string]any)["content"].(string)
	if sys2 == sys {
		t.Fatal("different conversation keys must get different markers")
	}

	// 无 system 时退到首条 user 前缀。
	noSys := map[string]any{"messages": []any{map[string]any{"role": "user", "content": "task"}}}
	b3 := BuildBody(noSys, "glm-5.3-flash", false)
	injectTaskMarker(b3, "id:s1", 0)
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

// TestChatStickyCoolingPinnedNoRotation 续轮粘住的 key 冷却时不再迁移换 key
// （2026-12-09 用户定，根因修复）：上游把「同会话换 Bearer」判账号共享，
// 返回 200 + 拒绝正文，客户端会把拒绝句当正常回答、会话中途断掉。这里必须
// 保持绑定并返回可重试 429，一次上游都不打。
func TestChatStickyCoolingPinnedNoRotation(t *testing.T) {
	savedCfg, savedUsage, savedPath := cfg, usage, UsagePath
	savedProvider := getClientProvider()
	t.Cleanup(func() { SetClientProvider(savedProvider) })
	t.Cleanup(func() {
		cfg, usage, UsagePath = savedCfg, savedUsage, savedPath
		resetStickyRuntime()
	})
	UsagePath = ""
	usage = &usageData{}
	resetStickyRuntime()
	off := false
	cfg = &Config{Keys: []string{"k1", "k2"}, MaxConcurrency: 8, WeightOptimize: &off}

	var keys []string
	SetClientProvider(func(string) *http.Client {
		return &http.Client{Transport: stickyRT(func(r *http.Request) (*http.Response, error) {
			if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
				return stickyResp(200, "{}"), nil
			}
			keys = append(keys, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			return stickyResp(200, `{"choices":[]}`), nil
		})}
	})
	first := map[string]any{"messages": []any{map[string]any{"role": "user", "content": "task"}}}
	cont := map[string]any{"messages": []any{
		map[string]any{"role": "user", "content": "task"},
		map[string]any{"role": "assistant", "content": "ok"},
		map[string]any{"role": "user", "content": "more"},
	}}
	ctx := WithStickySession(context.Background(), "pinned-run")
	resp, _, err := Chat(ctx, first, "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("first chat: %v", err)
	}
	resp.Body.Close()

	Cooldown("k1", time.Hour)
	if _, _, err = Chat(ctx, cont, "glm-5.3-flash", false, "fill", nil, nil); err == nil {
		t.Fatal("continuation on cooling pinned key must fail, not rotate")
	}
	var ue *HTTPError
	if !errors.As(err, &ue) || ue.Status != http.StatusTooManyRequests || ue.RetryAfter <= 0 {
		t.Fatalf("want retryable 429 with RetryAfter, got %v", err)
	}
	if len(keys) != 1 || keys[0] != "k1" {
		t.Fatalf("pinned thread must not call upstream again or switch key, keys=%v", keys)
	}
	tk := threadKey("id:pinned-run", "glm-5.3-flash")
	if got := stickyLookup(tk, map[string]bool{"k1": true, "k2": true}); got != "k1" {
		t.Fatalf("binding must stay on k1, got %q", got)
	}
	if owner, locked := stickyLockOwner(tk); locked {
		t.Fatalf("pinned wait must not leave a lock, owner=%q", owner)
	}
}

func TestStickyRevertExpiredChainNoop(t *testing.T) {
	saved := usage
	t.Cleanup(func() { usage = saved; resetStickyRuntime() })
	usage = &usageData{}
	resetStickyRuntime()
	tk := threadKey("id:expired", "m")
	beginMigration(tk, StickyEntry{Key: "k1"}, "anchor-test", 5)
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
	beginMigration(tk, StickyEntry{Key: "k1"}, "anchor-test", 5)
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
	// 2026-12-09 上游改版：品牌拼写从 free-pi 变成 Freepi（并追加
	// "use one account per person."）。判据必须继续命中，否则拒绝句会被
	// 当成正常回答转给客户端。
	v2 := "This conversation belongs to another Freepi account. Sharing or rotating accounts isn't allowed; use one account per person."
	if !IsSharingRejectionBody([]byte(`{"choices":[{"message":{"content":"` + v2 + `"}}]}`)) {
		t.Fatal("renamed brand spelling (Freepi) must still be detected")
	}
	// 只命中一句不算拒绝（保持收窄判据，避免正文讨论误报）。
	if IsSharingRejectionText("this conversation belongs to another freepi account") {
		t.Fatal("single marker must not match")
	}
}

// ============ 压缩后换 key（2026-12-10）============
//
// 覆盖：检测两判据边界、标记代次、Chat 换号成功、上游拒绝后回滚且同锚点
// 不再重试、无替代 key 保留旧基线、开关默认关不换号。

func TestCompactedSince(t *testing.T) {
	prev := StickyEntry{Anchor: "a", MsgCount: 20}
	if compactedSince(prev, "a", 21) {
		t.Fatal("history growth must not count as compaction")
	}
	if !compactedSince(prev, "a", 10) {
		t.Fatal("20 -> 10 (50%) must count as compaction")
	}
	if compactedSince(prev, "a", 15) {
		t.Fatal("20 -> 15 (25%) is below the ratio threshold")
	}
	if !compactedSince(prev, "b", 20) {
		t.Fatal("rewritten opening message must count even with equal count")
	}
	if compactedSince(StickyEntry{}, "b", 1) {
		t.Fatal("missing baseline (legacy entry) must not count")
	}
	if compactedSince(StickyEntry{Anchor: "a", MsgCount: 3}, "a", 1) {
		t.Fatal("absolute drop smaller than 4 messages must not count")
	}
}

func TestTaskMarkerEpoch(t *testing.T) {
	base := taskMarker("id:s", 0)
	sum := sha256.Sum256([]byte("afree-task\x00id:s"))
	if base != hex.EncodeToString(sum[:4]) {
		t.Fatalf("epoch 0 must keep the legacy marker, got %q", base)
	}
	if taskMarker("id:s", 1) == base {
		t.Fatal("epoch bump must change the marker")
	}
	if taskMarker("id:s", 1) == taskMarker("id:s", 2) {
		t.Fatal("different epochs must yield different markers")
	}
}

// rotFixture 构造压缩测试的配置与上游：记录每次上游调用的 key 与请求体。
func rotFixture(t *testing.T, keys []string, rotate bool, status int, body string) (*[]string, *[]string) {
	t.Helper()
	savedCfg, savedUsage, savedPath := cfg, usage, UsagePath
	savedProvider := getClientProvider()
	t.Cleanup(func() { SetClientProvider(savedProvider) })
	t.Cleanup(func() {
		cfg, usage, UsagePath = savedCfg, savedUsage, savedPath
		resetStickyRuntime()
	})
	UsagePath = ""
	usage = &usageData{}
	resetStickyRuntime()
	off := false
	cfg = &Config{Keys: keys, MaxConcurrency: 8, WeightOptimize: &off, RotateOnCompact: &rotate}
	var seenKeys, seenBodies []string
	SetClientProvider(func(string) *http.Client {
		return &http.Client{Transport: stickyRT(func(r *http.Request) (*http.Response, error) {
			if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
				return stickyResp(200, "{}"), nil
			}
			seenKeys = append(seenKeys, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			raw, _ := io.ReadAll(r.Body)
			seenBodies = append(seenBodies, string(raw))
			return stickyResp(status, body), nil
		})}
	})
	return &seenKeys, &seenBodies
}

// rotFirst / rotCompacted：10 条历史 -> 压缩成 3 条，开场任务消息不变
// （只测条数骤降判据；锚点变化判据由 TestCompactedSince 覆盖）。
func rotFirst() map[string]any {
	msgs := []any{map[string]any{"role": "user", "content": "opening task"}}
	for i := 0; i < 9; i++ {
		role := "user"
		if i%2 == 0 {
			role = "assistant"
		}
		msgs = append(msgs, map[string]any{"role": role, "content": "turn"})
	}
	return map[string]any{"messages": msgs}
}

func rotCompacted() map[string]any {
	return map[string]any{"messages": []any{
		map[string]any{"role": "user", "content": "opening task"},
		map[string]any{"role": "assistant", "content": "summary"},
		map[string]any{"role": "user", "content": "continue"},
	}}
}

func TestChatCompactRotatesKey(t *testing.T) {
	keys, bodies := rotFixture(t, []string{"k1", "k2"}, true, 200, `{"choices":[]}`)
	first := rotFirst()
	anchor, n := sessionProgress(first)
	tk := threadKey("id:rot-run", "glm-5.3-flash")
	stickyPut(tk, StickyEntry{Key: "k1", Anchor: anchor, MsgCount: n})

	ctx := WithStickySession(context.Background(), "rot-run")
	resp, _, err := Chat(ctx, rotCompacted(), "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("compacted chat: %v", err)
	}
	resp.Body.Close()

	if len(*keys) != 1 || (*keys)[0] != "k2" {
		t.Fatalf("compaction must move the thread to another key, got %v", *keys)
	}
	if !strings.Contains((*bodies)[0], "[afree-task:"+taskMarker("id:rot-run", 1)+"]") {
		t.Fatalf("rotated request must carry the epoch-1 marker, body=%s", (*bodies)[0])
	}
	e, ok := stickyEntry(tk, map[string]bool{"k1": true, "k2": true})
	if !ok || e.Key != "k2" || e.Epoch != 1 {
		t.Fatalf("binding must be k2/epoch 1, got %+v ok=%v", e, ok)
	}
	if e.MsgCount != 3 || e.Anchor == "" {
		t.Fatalf("baseline must be the compacted history, got %+v", e)
	}
	if got := PickKeyExcluding("fill", nil, "k1"); got != "k2" {
		t.Fatalf("exclusion must skip the old key, got %q", got)
	}
}

func TestChatCompactRefusedRollsBackAndStops(t *testing.T) {
	rejection := `{"choices":[{"message":{"content":"This conversation belongs to another Freepi account. Sharing or rotating accounts isn't allowed."}}]}`
	keys, _ := rotFixture(t, []string{"k1", "k2"}, true, 200, rejection)
	first := rotFirst()
	anchor, n := sessionProgress(first)
	tk := threadKey("id:rot-refused", "glm-5.3-flash")
	stickyPut(tk, StickyEntry{Key: "k1", Anchor: anchor, MsgCount: n})

	ctx := WithStickySession(context.Background(), "rot-refused")
	resp, _, err := Chat(ctx, rotCompacted(), "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("rotated chat: %v", err)
	}
	resp.Body.Close()
	if len(*keys) != 1 || (*keys)[0] != "k2" {
		t.Fatalf("first compacted turn must try k2, got %v", *keys)
	}

	// 网关守卫看到拒绝正文后调用回滚（与 freepi_error.go 同一原语）。
	if !StickyRevertOnRejection(tk) {
		t.Fatal("rejection after rotation must roll back")
	}
	e, ok := stickyEntry(tk, map[string]bool{"k1": true, "k2": true})
	if !ok || e.Key != "k1" || e.Epoch != 0 {
		t.Fatalf("rollback must restore k1/epoch 0, got %+v ok=%v", e, ok)
	}
	if e.RotateRefused == "" || e.RotateRefused != rotateRefusedKey(e.Anchor, e.MsgCount) {
		t.Fatalf("rollback must remember the refused key, got %+v", e)
	}

	// 同一锚点再来一轮：不再换号，仍走 k1。
	resp, _, err = Chat(ctx, rotCompacted(), "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("post-rollback chat: %v", err)
	}
	resp.Body.Close()
	if len(*keys) != 2 || (*keys)[1] != "k1" {
		t.Fatalf("refused anchor must not rotate again, got %v", *keys)
	}
}

func TestChatCompactNoAlternativeKeepsBaseline(t *testing.T) {
	keys, _ := rotFixture(t, []string{"k1"}, true, 200, `{"choices":[]}`)
	first := rotFirst()
	anchor, n := sessionProgress(first)
	tk := threadKey("id:rot-solo", "glm-5.3-flash")
	stickyPut(tk, StickyEntry{Key: "k1", Anchor: anchor, MsgCount: n})

	ctx := WithStickySession(context.Background(), "rot-solo")
	resp, _, err := Chat(ctx, rotCompacted(), "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("solo chat: %v", err)
	}
	resp.Body.Close()
	if len(*keys) != 1 || (*keys)[0] != "k1" {
		t.Fatalf("single-key pool must stay on k1, got %v", *keys)
	}
	e, ok := stickyEntry(tk, map[string]bool{"k1": true})
	if !ok || e.Key != "k1" || e.Epoch != 0 {
		t.Fatalf("binding must stay k1/epoch 0, got %+v ok=%v", e, ok)
	}
	if e.MsgCount != n {
		t.Fatalf("blocked rotation must keep the old baseline for a later retry, got %d want %d", e.MsgCount, n)
	}
}

func TestChatCompactSwitchOffNoRotation(t *testing.T) {
	keys, _ := rotFixture(t, []string{"k1", "k2"}, false, 200, `{"choices":[]}`)
	first := rotFirst()
	anchor, n := sessionProgress(first)
	tk := threadKey("id:rot-off", "glm-5.3-flash")
	stickyPut(tk, StickyEntry{Key: "k1", Anchor: anchor, MsgCount: n})

	ctx := WithStickySession(context.Background(), "rot-off")
	resp, _, err := Chat(ctx, rotCompacted(), "glm-5.3-flash", false, "fill", nil, nil)
	if err != nil || resp == nil {
		t.Fatalf("switch-off chat: %v", err)
	}
	resp.Body.Close()
	if len(*keys) != 1 || (*keys)[0] != "k1" {
		t.Fatalf("switch off must never rotate, got %v", *keys)
	}
	e, _ := stickyEntry(tk, map[string]bool{"k1": true, "k2": true})
	if e.Epoch != 0 {
		t.Fatalf("epoch must stay 0 when the switch is off, got %d", e.Epoch)
	}
}
