package app

// catalog_refreshers.go —— 各平台模型目录后台刷新统一装配（2026-12-03 Phase 2）。
//
// 此前 cline / zen / freepi / other / traework+xhxwork+loomy 各自实现一份
// 「ticker + 启动首刷 + 失败重试 + 防重入」，参数只差 interval / 首刷行为 /
// 重试次数，导致启动语义不齐（freepi/other 首轮在 +5min，其余启动即刷）。
// 现在统一走 internal/catalog.Refresher，差异只体现在 Options 里。
//
// WorkBuddy 不在本表：它的目录由 vendor 自身 10min TTL 承担，且面板每次查询
// 都会实时探测（见 modules/workbuddy2api/internal/server/handler.go）。

import (
	"fmt"
	"log"
	"time"

	"afree-proxy/internal/catalog"
	"afree-proxy/internal/cline"
	"afree-proxy/internal/codearts"
	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
	"afree-proxy/internal/zen"
)

const catalogRefreshInterval = 5 * time.Minute

// hiddenGuard 备用实例上独享平台零上游调用：刷新器每轮实时判定（列表变更
// 无需重启），命中直接跳过并返回 nil（不是失败，不触发重试/告警）。
func hiddenGuard(kind string, fn func() error) func() error {
	return func() error {
		if exclusive.IsHidden(kind) {
			return nil
		}
		return fn()
	}
}

// platformCatalogRefreshers 全部目录刷新器（装配点一次构造、各自 Start）。
func platformCatalogRefreshers() []*catalog.Refresher {
	return []*catalog.Refresher{
		// cline：同步动作自身防重入（modelsSyncing），失败在内部记日志。
		catalog.New(catalog.Options{
			Name:     "cline",
			Interval: catalogRefreshInterval,
			Initial:  1,
			Refresh: hiddenGuard("cline", func() error {
				cline.SyncModelsOnce()
				return nil
			}),
		}),
		// zen：冷启动重试 10 次 × 30s（上游注册表偶发不可达），之后 5 分钟一轮。
		catalog.New(catalog.Options{
			Name:       "zen",
			Interval:   catalogRefreshInterval,
			Initial:    10,
			RetryDelay: 30 * time.Second,
			Refresh: hiddenGuard("zen", func() error {
				added, err := zen.SyncZenModels()
				if err != nil {
					return err
				}
				if added > 0 {
					log.Printf("[catalog] zen: %d new models from official feed", added)
				}
				return nil
			}),
		}),
		// freepi：无启用 key 时 TrySync 内部跳过；启动即刷（此前首轮在 +5min）。
		catalog.New(catalog.Options{
			Name:     "freepi",
			Interval: catalogRefreshInterval,
			Initial:  1,
			Refresh: hiddenGuard("freepi", func() error {
				if len(freepi.Get().Keys) == 0 {
					return nil
				}
				_, err := freepi.TrySync()
				return err
			}),
		}),
		// other：逐子平台同步，失败重试（上游偶发 TLS EOF）；启动即刷。
		catalog.New(catalog.Options{
			Name:       "other",
			Interval:   catalogRefreshInterval,
			Initial:    1,
			Attempts:   3,
			RetryDelay: 2 * time.Second,
			Refresh: func() error {
				if exclusive.IsHidden("other") {
					return nil
				}
				var firstErr error
				for _, p := range other.Get().Platforms {
					if exclusive.IsHidden("other:" + p.Slug) {
						continue
					}
					if len(p.Keys) == 0 {
						continue
					}
					plat := other.PlatformBySlug(p.Slug)
					if plat == nil {
						continue
					}
					if _, err := other.TrySync(plat); err != nil && firstErr == nil {
						firstErr = err
					}
				}
				return firstErr
			},
		}),
		// vendor 面板族后加三平台：启动即刷，强制拉上游（RefreshModels 内部
		// 忽略 TTL）。三者各自独立，失败互不影响。
		catalog.New(catalog.Options{
			Name:     "traework",
			Interval: catalogRefreshInterval,
			Initial:  1,
			Refresh: hiddenGuard("traework", func() error {
				// vendor RefreshModels 不带 error 返回（xhx/loomy 已上抛）：
				// 0 条即视为失败上抛，保持三平台观测性一致（2026-12-06 审计 S9）。
				if n := traework.RefreshModels(); n == 0 {
					return fmt.Errorf("traework: 目录刷新返回 0 条（上游失败或空目录）")
				}
				return nil
			}),
		}),
		catalog.New(catalog.Options{
			Name:     "xhxwork",
			Interval: catalogRefreshInterval,
			Initial:  1,
			Refresh: hiddenGuard("xhxwork", func() error {
				// 错误必须上抛：此前一律 return nil，上游 401/会话失效时
				// refresher 记不出任何一行日志（2026-12-04 生产排查时只看到
				// 平台内部日志、看不到 catalog 层失败）。
				_, err := xhxwork.RefreshModels()
				return err
			}),
		}),
		catalog.New(catalog.Options{
			Name:     "codearts",
			Interval: catalogRefreshInterval,
			Initial:  1,
			Refresh: hiddenGuard("codearts", func() error {
				if codearts.RoutableCount() == 0 {
					return nil
				}
				if n := codearts.RefreshModels(); n == 0 {
					return fmt.Errorf("codearts: 目录刷新返回 0 条（上游失败或空目录）")
				}
				return nil
			}),
		}),
		catalog.New(catalog.Options{
			Name:     "loomy",
			Interval: catalogRefreshInterval,
			Initial:  1,
			Refresh: hiddenGuard("loomy", func() error {
				_, err := loomy.RefreshModels()
				return err
			}),
		}),
	}
}

// startPlatformCatalogRefreshers 启动全部目录刷新器（幂等：由 StartProxy 调一次）。
func startPlatformCatalogRefreshers() {
	for _, r := range platformCatalogRefreshers() {
		r.Start()
	}
}
