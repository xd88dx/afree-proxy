package scheduler

import (
	"context"
	"testing"
	"time"
)

// TestWaitBackgroundCtxReturnsOnCancel 钉住：ctx 取消后 WaitBackgroundCtx
// 在限定窗口内返回 true（余额刷新 stagger 已改走 bgContext，spread 批次纳入 batchWG）。
func TestWaitBackgroundCtxReturnsOnCancel(t *testing.T) {
	s := New(Config{})
	ctx, cancel := context.WithCancel(context.Background())
	s.setBgCtx(ctx)
	s.bgWG.Add(1)
	go func() {
		defer s.bgWG.Done()
		<-ctx.Done()
	}()
	cancel()
	if !s.WaitBackgroundCtx(context.Background()) {
		t.Fatal("WaitBackgroundCtx should return true after bg goroutine exits")
	}
}

func TestWaitBackgroundCtxTimeout(t *testing.T) {
	s := New(Config{})
	s.bgWG.Add(1)
	defer s.bgWG.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if s.WaitBackgroundCtx(ctx) {
		t.Fatal("WaitBackgroundCtx should return false on timeout")
	}
}
