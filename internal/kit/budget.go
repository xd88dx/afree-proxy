package kit

// budget.go 单请求总尝试额度（2026-12-24 主人定）：一个用户请求最多打
// MAX_TOTAL_ATTEMPTS 次上游（默认 3），外层整单重发（STREAM_ATTEMPT）、
// 内层各平台换号重试、对冲第二尝试共享同一计数，不再相乘。平台大面积
// 故障时避免在池子里无限轮换烧额度与拖尾部延迟。
//
// 网关入口 WithAttemptBudget 装入 ctx；各平台重试循环每次真正打上游前
// ConsumeAttempt 扣一次，扣不到返回 ErrAttemptBudgetExhausted（或各自
// 的最后错误）。未装预算的 ctx（pin 测试、探活、维护任务）不扣额度。
// MAX_TOTAL_ATTEMPTS=0 关闭封顶。

import (
	"context"
	"errors"
	"os"
	"strconv"
	"sync/atomic"
)

var ErrAttemptBudgetExhausted = errors.New("attempt budget exhausted (MAX_TOTAL_ATTEMPTS)")

type attemptBudgetCtxKey struct{}

type attemptBudget struct {
	left atomic.Int64
}

// MaxTotalAttempts 总尝试上限：env MAX_TOTAL_ATTEMPTS，默认 3，0=不限。
func MaxTotalAttempts() int {
	if v := os.Getenv("MAX_TOTAL_ATTEMPTS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n < 0 {
				return 0
			}
			return n
		}
	}
	return 3
}

// WithAttemptBudget 给用户请求 ctx 装总尝试额度（已有则不重复装）。
func WithAttemptBudget(ctx context.Context) context.Context {
	if _, ok := ctx.Value(attemptBudgetCtxKey{}).(*attemptBudget); ok {
		return ctx
	}
	max := MaxTotalAttempts()
	if max <= 0 {
		return ctx
	}
	b := &attemptBudget{}
	b.left.Store(int64(max))
	return context.WithValue(ctx, attemptBudgetCtxKey{}, b)
}

// ConsumeAttempt 扣一次上游尝试额度。无预算（pin/探活/维护）恒 true；
// 额度耗尽返回 false，调用方应停止重试并返回最后错误。
func ConsumeAttempt(ctx context.Context) bool {
	b, ok := ctx.Value(attemptBudgetCtxKey{}).(*attemptBudget)
	if !ok {
		return true
	}
	return b.left.Add(-1) >= 0
}

// AttemptBudgetLeft 剩余额度（无预算返回 -1），供日志/测试。
func AttemptBudgetLeft(ctx context.Context) int64 {
	b, ok := ctx.Value(attemptBudgetCtxKey{}).(*attemptBudget)
	if !ok {
		return -1
	}
	return b.left.Load()
}
