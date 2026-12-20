package server

// afree_models_refresh.go —— 带错误返回的目录强制刷新（afree 注入，2026-12-04；
// 由 scripts/vendor_misakano_panels.py 生成，re-vendor 重建）。
//
// 为什么需要它：ModelCache.Get 的契约是「拿不到就回退兜底表」，错误只写进
// 日志、不向调用方暴露。afree 的目录 refresher 需要知道这一轮到底成功与否
// （否则上游 401/超时时 refresher 记不出任何失败），所以另开一个显式返回
// error 的强制刷新入口，不改动 Get 的既有语义。

import (
	"context"
	"errors"
	"time"

	"github.com/misakano7545/loomy2api-panel/internal/config"
)

// RefreshNow 强制重拉上游目录并返回错误（空目录也算失败）。
//
// 与 Get 的区别：不吃 TTL、不回退兜底表、不静默吞错。成功时与 Get 一样
// 写回缓存；失败时只置失败时间戳，保留上一次的缓存内容。
func (m *ModelCache) RefreshNow(ctx context.Context, session string) ([]config.Model, error) {
	if session == "" {
		return nil, errors.New("没有可用登录态，无法拉取模型目录")
	}
	// 与 Get 共用 fetchMu 单飞上游刷新，但网络期间仍不持有 mu（读路径不阻塞）。
	m.fetchMu.Lock()
	defer m.fetchMu.Unlock()
	list, err := m.up.Models(ctx, session)
	if err != nil {
		m.mu.Lock()
		m.failed = time.Now()
		m.mu.Unlock()
		return nil, err
	}
	if len(list) == 0 {
		m.mu.Lock()
		m.failed = time.Now()
		m.mu.Unlock()
		return nil, errors.New("上游返回空模型目录")
	}
	m.mu.Lock()
	m.models = list
	m.fetched = time.Now()
	m.failed = time.Time{}
	m.mu.Unlock()
	return list, nil
}
