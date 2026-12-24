package gateway

// hedge.go 对冲请求（2026-12-24 主人定：免费池子损耗可接受）。
//
// 全平台统一接在 handleStreamBufferedGeneric / liveChatAttempt 的 attempt
// 层：首尝试超过 HEDGE_DELAY（默认 8s）还没拿到响应头，就并行发第二尝试
// （attempt 闭包自选账号/key/出口，天然换一条线），谁先成功用谁，输家
// ctx 取消、响应体关闭。缓冲模式再进一步：两条线都进缓冲竞速，谁先完整
// 到达用谁（见 proxy_stream.go）。
//
// 额度双扣只发生在真触发对冲时（首尝试已慢 8s 的尾部请求），正常请求
// 零额外消耗。HEDGE_DELAY_MS=0 关闭。

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"afree-proxy/internal/freepi"
	"afree-proxy/internal/gwconfig"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// platStickyEnabled 平台会话粘性当前是否真启用（2026-12-24 主人定）：
// 粘性平台同一会话必须钉同一 key/账号，对冲第二尝试换 key 并行会触发
// 上游账号共享/并发执法，故粘性真启用的平台整体跳过对冲；只有配置项
// 但未启用的，照常对冲。各平台查各自配置的实际开关值：
//   - freepi：sessionSticky（缺省启用）
//   - traework(twcn/twgb)/xhxwork(stxhx)：引擎 session_sticky.enabled
//   - cline/zen/other/loomy：无会话粘性，对冲生效
//   - 未知平台：无粘性证据，按不粘处理（对冲生效）
func platStickyEnabled(plat string) bool {
	switch plat {
	case "freepi":
		return freepi.Get().StickyEnabled()
	case traework.PrefixCN, traework.PrefixGB:
		return traework.StickyEnabled()
	case xhxwork.Prefix:
		return xhxwork.StickyEnabled()
	default:
		return false
	}
}

func hedgeDelay() time.Duration {
	if v := os.Getenv("HEDGE_DELAY_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n <= 0 {
				return 0
			}
			return time.Duration(n) * time.Millisecond
		}
	}
	return 8 * time.Second
}

type attemptResult struct {
	resp    *http.Response
	usageFn func(map[string]any)
	err     error
	cancel  context.CancelFunc
}

// hedgedAttempt 竞速两次 attempt（响应头到达即胜出）。返回胜者结果与
// 其 cancel（调用方在响应体读完后调用；nil 安全）。
func hedgedAttempt(ctx context.Context, plat string, attempt streamAttemptFn) (*http.Response, func(map[string]any), error, context.CancelFunc) {
	delay := hedgeDelay()
	if delay <= 0 || !gwconfig.GlobalHedgeEnabled() || platStickyEnabled(plat) {
		resp, usageFn, err := attempt(ctx)
		return resp, usageFn, err, func() {}
	}
	results := make(chan attemptResult, 2)
	launch := func() {
		actx, cancel := context.WithCancel(ctx)
		go func() {
			resp, usageFn, err := attempt(actx)
			results <- attemptResult{resp: resp, usageFn: usageFn, err: err, cancel: cancel}
		}()
	}
	launch()
	timer := time.NewTimer(delay)
	defer timer.Stop()
	launched := 1
	var firstErr error
	for {
		select {
		case <-timer.C:
			if launched < 2 {
				launched++
				log.Printf("  [%s] hedge: first attempt >%v no headers, launching second", plat, delay)
				launch()
			}
		case r := <-results:
			if r.err == nil && r.resp != nil {
				// 胜者：输家若已启动，取消并关体（goroutine 自行收尾）
				if launched == 2 {
					go func() {
						loser := <-results
						loser.cancel()
						if loser.resp != nil {
							loser.resp.Body.Close()
						}
					}()
				}
				return r.resp, r.usageFn, nil, r.cancel
			}
			r.cancel()
			if firstErr == nil {
				firstErr = r.err
			}
			if launched < 2 {
				// 首尝试快速失败：立即发第二尝试（等价原重试语义加速）
				launched++
				launch()
				continue
			}
			// 两条都失败：等另一条结果或直接返回
			select {
			case r2 := <-results:
				r2.cancel()
				if r2.err == nil && r2.resp != nil {
					return r2.resp, r2.usageFn, nil, r2.cancel
				}
				if r2.err != nil {
					return nil, nil, r2.err, func() {}
				}
				return nil, nil, firstErr, func() {}
			case <-ctx.Done():
				return nil, nil, ctx.Err(), func() {}
			}
		case <-ctx.Done():
			// 结果与取消同时就绪时优先结果（上游已成功、客户端刚断开的
			// 形态由上层按 client_gone 处理，不在此改判错误）
			select {
			case r := <-results:
				if r.err == nil && r.resp != nil {
					return r.resp, r.usageFn, nil, r.cancel
				}
				r.cancel()
			default:
			}
			return nil, nil, ctx.Err(), func() {}
		}
	}
}
