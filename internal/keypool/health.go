package keypool

// health.go key 健康分排序（2026-12-24 延迟优化）：轮转顺序不变，但最近
// 失败过的 key 在候选里排到后面，避免请求先撞已知坏 key/坏出口再逐个试错
// （尾部延迟主因）。失败分指数衰减（半衰期约 5 分钟），成功清零；无记录
// 的 key 分数为 0，与轮转顺序一致——只降级已知坏的，不改变正常轮转与
// 额度均摊。纯运行态，不落盘。

import (
	"math"
	"sort"
	"sync"
	"time"
)

type healthEntry struct {
	failScore float64
	lastFail  time.Time
}

var (
	healthMu sync.Mutex
	health   = map[string]*healthEntry{}
)

const healthHalfLife = 5 * time.Minute

func healthKey(scope, key string) string { return scope + "\x00" + key }

// RecordFail 记一次失败（冷却/429/出口不可用等调用点）。
func RecordFail(scope, key string) {
	if key == "" {
		return
	}
	healthMu.Lock()
	defer healthMu.Unlock()
	e := health[healthKey(scope, key)]
	if e == nil {
		e = &healthEntry{}
		health[healthKey(scope, key)] = e
	}
	e.failScore = decayed(e, time.Now()) + 1
	e.lastFail = time.Now()
}

// RecordSuccess 成功清零失败分。
func RecordSuccess(scope, key string) {
	if key == "" {
		return
	}
	healthMu.Lock()
	defer healthMu.Unlock()
	delete(health, healthKey(scope, key))
}

func decayed(e *healthEntry, now time.Time) float64 {
	if e.lastFail.IsZero() {
		return e.failScore
	}
	dt := now.Sub(e.lastFail)
	if dt <= 0 {
		return e.failScore
	}
	return e.failScore * math.Pow(0.5, float64(dt)/float64(healthHalfLife))
}

// SortByHealth 按失败分升序稳定排序候选（同分保持原轮转顺序）。
func SortByHealth(scope string, candidates []string) {
	if len(candidates) < 2 {
		return
	}
	now := time.Now()
	scores := make(map[string]float64, len(candidates))
	healthMu.Lock()
	for _, k := range candidates {
		if e := health[healthKey(scope, k)]; e != nil {
			scores[k] = decayed(e, now)
		}
	}
	healthMu.Unlock()
	sort.SliceStable(candidates, func(i, j int) bool {
		return scores[candidates[i]] < scores[candidates[j]]
	})
}

// Score 返回某 key 当前衰减后失败分（0 = 无失败记录）。
func Score(scope, key string) float64 {
	healthMu.Lock()
	defer healthMu.Unlock()
	if e := health[healthKey(scope, key)]; e != nil {
		return decayed(e, time.Now())
	}
	return 0
}
