package gateway

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestHedgedAttemptSecondWins(t *testing.T) {
	t.Setenv("HEDGE_DELAY_MS", "50")
	var calls atomic.Int64
	attempt := func(ctx context.Context) (*http.Response, func(map[string]any), error) {
		if calls.Add(1) == 1 {
			<-ctx.Done()
			return nil, nil, ctx.Err()
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok"))}, nil, nil
	}
	start := time.Now()
	resp, _, err, cancel := hedgedAttempt(context.Background(), "test", attempt)
	defer cancel()
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("err=%v resp=%v", err, resp)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("hedge too slow")
	}
	resp.Body.Close()
}

func TestHedgedAttemptFastFirstNoSecond(t *testing.T) {
	t.Setenv("HEDGE_DELAY_MS", "5000")
	calls := 0
	attempt := func(ctx context.Context) (*http.Response, func(map[string]any), error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok"))}, nil, nil
	}
	resp, _, err, cancel := hedgedAttempt(context.Background(), "test", attempt)
	defer cancel()
	if err != nil || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
	resp.Body.Close()
}

func TestPlatStickyEnabled(t *testing.T) {
	// freepi 缺省粘性启用 → 跳过对冲；cline/zen/other 无粘性 → 对冲生效；
	// vendor/未知平台保守跳过。
	if !platStickyEnabled("freepi") {
		t.Fatal("freepi sticky default on")
	}
	for _, p := range []string{"cline", "zen", "other:agnes"} {
		if platStickyEnabled(p) {
			t.Fatalf("%s should hedge", p)
		}
	}
	// 未知平台无粘性证据 → 对冲生效（有配置项≠启用）
	if platStickyEnabled("unknown") {
		t.Fatal("unknown should hedge")
	}
}
