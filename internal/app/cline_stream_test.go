package app

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"afree-proxy/internal/cline"
)

// withCachedModel 往模型缓存里注入一条测试模型并在测试结束后移除。
//
// 为什么不直接用种子表里的模型：种子表随官方 free feed 变化（2026-11 就整批
// 换过），而这些测试真正关心的是"命名约定判定漏判 → 当场流式重试"这条
// 路径，需要一个不含 ":" 之外特征的 id。依赖线上列表会让测试莫名其妙地红。
func withCachedModel(t *testing.T, id string) {
	t.Helper()
	cline.InitModelsCache()
	snap := cline.CatalogSnapshotForTest()
	saved, had := snap[id]
	snap[id] = &ModelInfo{ID: id, Source: "free", Provider: "probe", Cost: "free", Status: ModelActive}
	t.Cleanup(func() {
		if had {
			snap[id] = saved
		} else {
			delete(snap, id)
		}
	})
}

func fakeUpstream(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{},
	}
}

// 假上游必须复刻 callClineAPI 的真实契约：非 200 时返回 nil 响应 + *clineAPIError
// （响应体在 callee 里已读尽并关闭）。早期版本返回 (500 响应, nil error) —— 那是
// 生产里不存在的形态，导致学习逻辑在真实上游面前永远不会触发。
func fakeUpstreamErr(status int, body string) (*http.Response, *Account, error) {
	return nil, &Account{AccountID: "acc_first"}, &clineAPIError{Status: status, Body: body}
}

// 非流式请求撞上"500 empty response content"时：立刻改用流式重试，
// 并把 streamed=true 交回调用方（调用方据此走聚合路径）。这正是命名约定漏判时
// 用户唯一会碰到的失败形态，必须自动愈合。
func TestCallClineAutoStreamRetriesWhenRejected(t *testing.T) {
	orig := cline.CallFn
	defer func() { cline.CallFn = orig }()
	// 用例开始清备忘保证起点干净，结束 defer 再清防串扰到后续用例
	// （断言直接查备忘表，禁止在断言前清——那会清掉本次刚探明的结论）。
	cline.SyncClearStreamMemo()
	defer cline.SyncClearStreamMemo()

	var seenStream []bool
	cline.CallFn = func(ctx context.Context, params map[string]any, stream, useProxies bool) (*http.Response, *Account, error) {
		seenStream = append(seenStream, stream)
		if !stream {
			return fakeUpstreamErr(500, `{"error":"empty response content","success":false}`)
		}
		return fakeUpstream(200, "data: {\"choices\":[]}\n\n"), &Account{AccountID: "acc_second"}, nil
	}

	// 含 ":" 的 id 被约定判定"无需流式"，正是要学习的路径
	const probeModel = "probe/needs-stream:free"
	withCachedModel(t, probeModel)

	params := map[string]any{"model": probeModel}
	resp, acc, streamed, err := callClineAutoStream(context.Background(), params, false, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(seenStream) != 2 || seenStream[0] != false || seenStream[1] != true {
		t.Fatalf("upstream attempts = %v, want [false true]", seenStream)
	}
	if !streamed {
		t.Fatal("streamed must be true so the caller aggregates the SSE body")
	}
	if resp.StatusCode != 200 {
		t.Fatalf("retry response status = %d, want 200", resp.StatusCode)
	}
	if acc == nil || acc.AccountID != "acc_second" {
		t.Fatalf("account of the retry must be returned, got %+v", acc)
	}
	// 进程内备忘（2026-12-16 审计 P2-1）：重试已探明并记下结论
	// （断言直接查备忘表，不在断言前清——清备忘只许在 Cleanup）。
	defer cline.SyncClearStreamMemo()
	if !cline.StreamMemoHas(probeModel) {
		t.Fatal("retry must memoize the stream requirement in-process (P2-1)")
	}
}

// 重试也失败时：交回第一次的错误（调用方照旧报上游错误），且不谎报 streamed。
func TestCallClineAutoStreamRetryFailureKeepsOriginalError(t *testing.T) {
	orig := cline.CallFn
	defer func() { cline.CallFn = orig }()
	cline.CallFn = func(ctx context.Context, params map[string]any, stream, useProxies bool) (*http.Response, *Account, error) {
		if !stream {
			return fakeUpstreamErr(500, `{"error":"empty response content"}`)
		}
		return nil, nil, context.DeadlineExceeded
	}

	const probeModel = "probe/retry-fail:free"
	withCachedModel(t, probeModel)
	params := map[string]any{"model": probeModel}
	resp, _, streamed, err := callClineAutoStream(context.Background(), params, false, false)
	if err == nil {
		t.Fatal("retry failure must surface the upstream error, got nil")
	}
	if streamed {
		t.Fatal("streamed must be false when the retry never produced a stream")
	}
	if resp != nil {
		t.Fatal("no response body exists for a non-200 upstream reply")
	}
	if !strings.Contains(err.Error(), "empty response content") {
		t.Fatalf("the first failure should be reported, got %v", err)
	}
}

// 普通 500（过载/瞬时故障）不得触发当场重试。
func TestCallClineAutoStreamIgnoresPlain500(t *testing.T) {
	orig := cline.CallFn
	defer func() { cline.CallFn = orig }()
	calls := 0
	cline.CallFn = func(ctx context.Context, params map[string]any, stream, useProxies bool) (*http.Response, *Account, error) {
		calls++
		return fakeUpstreamErr(500, `{"error":"Internal server error"}`)
	}

	const probeModel = "probe/plain500:free"
	withCachedModel(t, probeModel)
	params := map[string]any{"model": probeModel}
	_, _, streamed, err := callClineAutoStream(context.Background(), params, false, false)
	if err == nil {
		t.Fatal("plain 500 must still be an error")
	}
	if streamed || calls != 1 {
		t.Fatalf("plain 500 must pass through untouched: streamed=%v calls=%d", streamed, calls)
	}
}

// clineEmptyStreamErr 只认"500 + empty response content"这一条指纹：这是 cline
// 对非流式调用"必须流式"模型的固定答复。其他 5xx（过载、瞬时故障）绝不能触发
// 当场重试，否则会把普通故障误当成端点信号。
func TestClineEmptyStreamErrDetection(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   bool
	}{
		{"exact fingerprint", 500, `{"error":"empty response content","success":false}`, true},
		{"fingerprint upper case", 500, `{"error":"Empty Response Content"}`, true},
		{"500 other message", 500, `{"error":"Internal server error"}`, false},
		{"200 with that text", 200, `{"error":"empty response content"}`, false},
		{"502 transient", 502, `{"error":"empty response content"}`, false},
		{"503 overload", 503, `{"error":"empty response content"}`, false},
		{"empty body", 500, ``, false},
	}
	for _, c := range cases {
		if got := clineEmptyStreamErr(c.status, []byte(c.body)); got != c.want {
			t.Errorf("%s: clineEmptyStreamErr(%d, %q) = %v, want %v", c.name, c.status, c.body, got, c.want)
		}
	}
}

// modelNeedsStream 认同步层 RequiresStream 标记 + 进程内备忘：未标记模型
// 不强制流式，标记了的才强制。备忘在目录同步成功后清空（见
// SyncClearStreamMemo），本例先清备忘再断言未标记面，防跨用例串扰。
func TestClineModelNeedsStreamUsesSyncMarker(t *testing.T) {
	cline.SyncClearStreamMemo()
	t.Cleanup(cline.SyncClearStreamMemo)
	if modelNeedsStream("poolside/laguna-s-2.1:free") {
		t.Fatal("unmarked model must not be force-streamed")
	}
	withCachedModel(t, "cline-free/force-stream-probe")
	cline.InitModelsCache()
	snap := cline.CatalogSnapshotForTest()
	snap["cline-free/force-stream-probe"].RequiresStream = true
	if !modelNeedsStream("cline-free/force-stream-probe") {
		t.Fatal("sync-marked model must be force-streamed")
	}
}
