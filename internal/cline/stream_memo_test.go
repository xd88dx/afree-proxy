package cline

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// TestCallAutoStreamMemoizesStreamRequirement 探明某模型必须流式后，备忘应记住
// 结论、后续同模型非流式请求首发即流式，不再重复付一次失败往返（2026-12-16
// 审计 P2-1）。同模型换写法（大小写/cline/ 前缀）也必须命中同一结论。
func TestCallAutoStreamMemoizesStreamRequirement(t *testing.T) {
	SyncClearStreamMemo()
	t.Cleanup(SyncClearStreamMemo)

	calls := 0
	var streamed []bool
	prev := CallFn
	CallFn = func(ctx context.Context, params map[string]any, stream bool, useProxies bool) (*http.Response, *Account, error) {
		calls++
		streamed = append(streamed, stream)
		if !stream {
			return nil, nil, &APIError{Status: 500, Body: `{"error":"empty response content"}`}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("data: [DONE]\n"))}, nil, nil
	}
	t.Cleanup(func() { CallFn = prev })

	params := map[string]any{"model": "poolside/laguna-s-2.1:free"}
	resp, _, streamedFlag, err := CallAutoStream(context.Background(), params, false, false)
	if err != nil || !streamedFlag || resp == nil {
		t.Fatalf("first call: resp=%v streamed=%v err=%v", resp, streamedFlag, err)
	}
	resp.Body.Close()
	if calls != 2 {
		t.Fatalf("first call should probe non-stream then retry streamed: calls=%d streamed=%v", calls, streamed)
	}
	if !StreamMemoHas("poolside/laguna-s-2.1:free") {
		t.Fatal("stream memo should remember the learned requirement")
	}
	if !StreamMemoHas("Cline/Poolside/Laguna-S-2.1:Free") {
		t.Fatal("memo key must normalize case and cline/ prefix")
	}
	if !ModelNeedsStream("poolside/laguna-s-2.1:free") {
		t.Fatal("ModelNeedsStream should honor the memo")
	}

	// 第二次请求：备忘命中后调用方首发即流式——CallAutoStream 不再收到非流式拒绝。
	calls = 0
	streamed = nil
	resp2, _, _, err := CallAutoStream(context.Background(), params, true, false)
	if err != nil || resp2 == nil {
		t.Fatalf("second call: resp=%v err=%v", resp2, err)
	}
	resp2.Body.Close()
	if calls != 1 || len(streamed) != 1 || !streamed[0] {
		t.Fatalf("memoized model should go straight to stream: calls=%d streamed=%v", calls, streamed)
	}
}

// TestSyncClearStreamMemo 同步清空：目录重同步后旧结论作废（2026-12-16 P2-1）。
func TestSyncClearStreamMemo(t *testing.T) {
	SyncClearStreamMemo()
	t.Cleanup(SyncClearStreamMemo)
	if !StreamMemoLearned("x/model") || !StreamMemoHas("x/model") {
		t.Fatal("learned memo missing")
	}
	SyncClearStreamMemo()
	if StreamMemoHas("x/model") {
		t.Fatal("clear should drop the memo")
	}
	if StreamMemoLearned("") || StreamMemoHas("") {
		t.Fatal("empty model id must never memoize")
	}
}

// TestCallAutoStreamDoesNotMemoizeOtherErrors 非该指纹的失败不得污染备忘
// （瞬时 500/普通错误照旧只当场失败，不记结论）。
func TestCallAutoStreamDoesNotMemoizeOtherErrors(t *testing.T) {
	SyncClearStreamMemo()
	t.Cleanup(SyncClearStreamMemo)
	prev := CallFn
	CallFn = func(ctx context.Context, params map[string]any, stream bool, useProxies bool) (*http.Response, *Account, error) {
		return nil, nil, errors.New("boom")
	}
	t.Cleanup(func() { CallFn = prev })
	_, _, _, err := CallAutoStream(context.Background(), map[string]any{"model": "x/model"}, false, false)
	if err == nil {
		t.Fatal("expected error")
	}
	if StreamMemoHas("x/model") {
		t.Fatal("non-fingerprint error must not be memoized")
	}
}
