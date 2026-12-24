package kit

// watchdog.go 响应头看门狗共享实现（2026-12-24 延迟优化）：cline/zen 原有
// 同款机制上移 kit，other/freepi 流式尝试补齐——此前这两家只靠共用
// transport 的 ResponseHeaderTimeout 5 分钟兜底，黑洞出口一次吃满 5 分钟
// 才进换 key 链。只包流式：非流式响应头要等整段生成完成，语义不成立。

import (
	"context"
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

// HeaderWatchdog 派生可取消 ctx + 定时器：d 内响应头未到则取消。
// stop 只停表不取消——wctx 须存活到响应体读完；返回值表示是否已触发。
func HeaderWatchdog(ctx context.Context, d time.Duration) (context.Context, func() bool) {
	if d <= 0 {
		return ctx, func() bool { return false }
	}
	wctx, cancel := context.WithCancel(ctx)
	var fired atomic.Bool
	timer := time.AfterFunc(d, func() {
		fired.Store(true)
		cancel()
	})
	return wctx, func() bool {
		timer.Stop()
		return fired.Load()
	}
}

// HeaderTimeoutEnv 读环境变量秒数（0 = 关闭），未设/非法回落 def。
func HeaderTimeoutEnv(name string, def time.Duration) time.Duration {
	if v := os.Getenv(name); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n <= 0 {
				return 0
			}
			return time.Duration(n) * time.Second
		}
	}
	return def
}
