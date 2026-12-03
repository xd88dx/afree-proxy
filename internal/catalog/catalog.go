// Package catalog 提供统一的模型目录刷新调度器（2026-12-03 Phase 2 归一化）。
//
// 背景：cline / zen / freepi / other / misakano 三平台此前各自实现一份
// 「ticker + 启动首刷 + 失败重试 + 防重入」，参数只差 interval / 初始行为 /
// 重试次数，却因为各写一份而出现启动语义不齐（freepi/other 首轮在 +5min）、
// TTL 碎片化等漂移。本包把这些差异收敛成声明式参数，各平台只提供一次
// “刷新动作”闭包。
//
// 设计取舍：
//   - 不做周期热改：现有五个 refresher 的 interval 都是常量，引入可变周期会
//     增加无收益的复杂度。
//   - 单飞用 mutex 而非 atomic：刷新动作普遍是网络 IO（秒级），互斥等待比
//     丢帧更符合“目录要新”的语义。
//   - 失败不退出循环：目录刷新是尽力而为，单轮失败由下一轮补。
package catalog

import (
	"log"
	"sync"
	"time"
)

// Refresher 目录刷新调度器。
type Refresher struct {
	name     string
	interval time.Duration
	// initial 为启动时的首次刷新次数：0 = 不首刷（下一轮才拉），1 = 立即刷一次。
	// 需要冷启动重试的平台（如 zen）用 Attempts 表达。
	initial int
	// attempts 单轮最多尝试次数（含首次）；0/1 = 不重试。
	attempts int
	// retryDelay 重试间隔基数（第 i 次重试等待 i*retryDelay）。
	retryDelay time.Duration
	// refresh 刷新动作；返回 error 时按 attempts 重试。
	refresh func() error

	mu sync.Mutex
}

// Options 构造参数。
type Options struct {
	Name       string
	Interval   time.Duration
	Initial    int           // 启动首刷次数（0 = 不首刷）
	Attempts   int           // 单轮尝试次数（含首次；0/1 = 不重试）
	RetryDelay time.Duration // 重试间隔基数
	Refresh    func() error
}

// New 构造调度器；interval <= 0 或 refresh == nil 时返回 nil（调用方跳过）。
func New(opt Options) *Refresher {
	if opt.Interval <= 0 || opt.Refresh == nil {
		return nil
	}
	attempts := opt.Attempts
	if attempts < 1 {
		attempts = 1
	}
	return &Refresher{
		name:       opt.Name,
		interval:   opt.Interval,
		initial:    opt.Initial,
		attempts:   attempts,
		retryDelay: opt.RetryDelay,
		refresh:    opt.Refresh,
	}
}

// Start 启动后台循环（非阻塞）。
func (r *Refresher) Start() {
	if r == nil {
		return
	}
	go r.run()
}

// RunOnce 执行一次带重试的刷新（手动刷新端点与循环共用）。
// 返回最后一次的错误；全部成功返回 nil。
func (r *Refresher) RunOnce() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.refreshWithRetry()
}

func (r *Refresher) run() {
	for i := 0; i < r.initial; i++ {
		err := r.RunOnce()
		if err == nil {
			break
		}
		if i == r.initial-1 {
			log.Printf("[catalog] %s initial refresh failed after %d attempt(s): %v", r.name, r.initial, err)
			break
		}
		if r.retryDelay > 0 {
			time.Sleep(r.retryDelay)
		}
	}
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for range ticker.C {
		if err := r.RunOnce(); err != nil {
			log.Printf("[catalog] %s refresh failed: %v", r.name, err)
		}
	}
}

// refreshWithRetry 调用方必须持 r.mu。
func (r *Refresher) refreshWithRetry() error {
	var err error
	for i := 0; i < r.attempts; i++ {
		if err = r.refresh(); err == nil {
			return nil
		}
		if i < r.attempts-1 && r.retryDelay > 0 {
			time.Sleep(time.Duration(i+1) * r.retryDelay)
		}
	}
	return err
}
