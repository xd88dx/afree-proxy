package loomy

// quota_refresh.go —— Loomy 额度定时刷新（2026-12-04 修复）。
//
// 背景：引擎配置项 quota_refresh_minutes（面板「额度刷新间隔」，默认 30 分钟）
// 此前是**死配置**——全仓没有任何代码读取它。面板上能设置、保存后无效果，
// 额度只在人工点「刷新额度」时更新。生产实测：state.json 的 quotaAt 停在
// 2026-12-01，额度数字长期陈旧（余额扣减、每日配额重置都不体现）。
//
// 本文件把该配置真正接上：按账号遍历，经该账号的绑定出口拉 points/records +
// first-login（与 chat 出站同口径，不绕平台级走池），写回额度缓存并落盘。

import (
	"context"
	"log"
	"time"

	"afree-proxy/internal/kit"

	lmbridge "github.com/misakano7545/loomy2api-panel"
)

// RefreshQuotas 刷新全部启用账号的额度快照，返回成功与失败数。
//
// 语义与 vendor 面板的 refreshAll 一致（只读上游 + 写回缓存 + 落盘），区别是：
//   - 走 per-账号绑定出口（此前刷新端点不经过 server 层，绑定从不生效）；
//   - 跳过无效登录态的账号**记入跳过数**并留日志，不像 vendor 那样静默 continue。
func RefreshQuotas() (ok, failed, skipped int) {
	return refreshQuotasCtx(context.Background())
}

// refreshQuotasCtx 可取消版本：Stop 时取消在途额度刷新，避免旧池协程在
// 配置导入/重启后继续操作旧状态并 Flush 覆盖新配置。
func refreshQuotasCtx(ctx context.Context) (ok, failed, skipped int) {
	s := Current()
	if s == nil || s.Pool == nil || s.Up == nil {
		return 0, 0, 0
	}
	// per-账号预算（2026-12-06 审计 S10）：此前全账号共享 120s 总预算，一个
	// 慢账号会吃掉后续账号的时间导致集体超时失败。单账号 30s 各自计时。
	const perAccount = 30 * time.Second
	for _, a := range s.Pool.All() {
		if ctx.Err() != nil {
			skipped++
			continue
		}
		if !a.Enabled || !a.SessionValid() {
			skipped++
			continue
		}
		actx, cancelOne := context.WithTimeout(ctx, perAccount)
		actx, usable := withAccountEgress(actx, a.Name)
		if !usable {
			cancelOne()
			failed++
			log.Printf("[loomy] quota refresh %s: no usable egress (fail-closed)", a.Name)
			continue
		}
		err := refreshQuota(actx, a, s)
		cancelOne()
		if err != nil {
			failed++
			log.Printf("[loomy] quota refresh %s: %v", a.Name, err)
			continue
		}
		ok++
	}
	if ok+failed > 0 {
		log.Printf("[loomy] quota refresh: %d ok, %d failed, %d skipped", ok, failed, skipped)
	}
	// 只改账号字段不会让 pool 变脏，autosave 不会触发；显式 Flush 把新额度
	// 写进 state.json，避免重启时 ApplyState 用旧快照覆盖 auths 里的新值。
	// 已停止的旧子系统不再落盘（ctx 被取消时直接返回）。
	if ok > 0 && ctx.Err() == nil {
		s.Pool.Flush()
	}
	return ok, failed, skipped
}

// refreshQuota 拉一次额度并写回账号缓存，再落盘。
func refreshQuota(ctx context.Context, a *lmbridge.Account, s *Subsystem) error {
	q, err := s.Up.Quota(ctx, a.Session)
	if err != nil {
		return err
	}
	quotaApplyMu.Lock()
	defer quotaApplyMu.Unlock()
	a.SetQuota(q)
	if err := lmbridge.PoolSaveAccount(authsDir(), a); err != nil {
		return err
	}
	return nil
}

// QuotaRefreshInterval 额度刷新间隔（读当前配置）。热改语义：已在途的
// sleep 不可中断，新间隔自当前周期结束后生效（关闭态的 1 分钟轮询响应快）——
// "即时生效"仅对从不 offen 到开启成立（2026-12-06 审计 S10 勘正口径）。
// <=0 = 关闭（与面板 min=1 一致：没有显式值时按引擎默认 30 分钟）。
func QuotaRefreshInterval() time.Duration {
	s := Current()
	if s == nil || s.Cfg == nil || s.Cfg.QuotaRefreshMinutes <= 0 {
		return 0
	}
	return time.Duration(s.Cfg.QuotaRefreshMinutes) * time.Minute
}

// startQuotaRefresher 周期额度刷新（启动抖动错峰，与 freepi credits 刷新同口径）。
// 返回的 stop 供 Stop 调用，避免配置导入重启子系统时留下游离协程。
// 抖动放在协程内，不阻塞 Start。
func startQuotaRefresher() (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		// 启动抖动：错开目录刷新与其他周期任务的节拍。
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(kit.RandIntn(60)) * time.Second):
		}
		for {
			interval := QuotaRefreshInterval()
			if interval <= 0 {
				interval = time.Minute // 关闭时每分钟重读一次配置（热开即生效）
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}
			if QuotaRefreshInterval() > 0 {
				refreshQuotasCtx(ctx)
			}
		}
	}()
	return func() {
		cancel()
		// 等在途刷新退出（ctx 已取消，正常毫秒级；兜底 5s 防极端阻塞）。
		select {
		case <-stopped:
		case <-time.After(5 * time.Second):
		}
	}
}
