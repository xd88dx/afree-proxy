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
	// changed 任一账号额度真变了才落 state.json（无变化只推进内存
	// QuotaAt 不写盘，避免每轮刷新都改 state 指纹触发全量推送，
	// 2026-12-24）。auths 的省写在 refreshQuota 内。
	changed := false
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
		oneChanged, err := refreshQuota(actx, a, s)
		cancelOne()
		if err != nil {
			failed++
			log.Printf("[loomy] quota refresh %s: %v", a.Name, err)
			continue
		}
		if oneChanged {
			changed = true
		}
		ok++
	}
	if ok+failed > 0 {
		log.Printf("[loomy] quota refresh: %d ok, %d failed, %d skipped", ok, failed, skipped)
	}
	// 只改账号字段不会让 pool 变脏，autosave 不会触发；显式 Flush 把新额度
	// 写进 state.json，避免重启时 ApplyState 用旧快照覆盖 auths 里的新值。
	// 额度全未变时跳过 Flush：state 每轮重写同样制造同步指纹噪音
	//（2026-12-24）。已停止的旧子系统不再落盘（ctx 被取消时直接返回）。
	if changed && ctx.Err() == nil {
		s.Pool.Flush()
	}
	return ok, failed, skipped
}

// quotaChanged 比对新快照与账号当前额度缓存（不含 RefreshedAt）：
// 只有任一额度字段真变了才值得落盘。RefreshedAt 每轮必变（上游
// Quota 现场盖时间戳），若拿它当变化信号，auths/*.json 每轮刷新
// 都被重写、内容指纹必变，进而触发同步链每轮全量推送（2026-12-24）。
func quotaChanged(a *lmbridge.Account, q *lmbridge.UpQuota) bool {
	if q == nil {
		return false
	}
	pub := a.Public()
	return !int64PtrEqual(ptrOr(q.Balance, pub["balance"]), ptrOfAny(pub["balance"])) ||
		!int64PtrEqual(ptrOr(q.Daily, pub["daily_balance"]), ptrOfAny(pub["daily_balance"])) ||
		!int64PtrEqual(ptrOr(q.Available, pub["available"]), ptrOfAny(pub["available"])) ||
		!int64PtrEqual(ptrOr(q.Permanent, pub["permanent"]), ptrOfAny(pub["permanent"])) ||
		!int64PtrEqual(ptrOr(q.DailyQuota, pub["daily_quota"]), ptrOfAny(pub["daily_quota"])) ||
		!int64PtrEqual(ptrOr(q.DailyUsed, pub["daily_used"]), ptrOfAny(pub["daily_used"])) ||
		strOr(q.CycleDate, pub["daily_cycle_date"]) != strOfAny(pub["daily_cycle_date"])
}

func int64PtrEqual(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// refreshQuota 拉一次额度并写回账号缓存，额度真变了才落盘；未变时
// 仍推进内存 QuotaAt（面板新鲜度），但不重写 auths，避免无变化刷新
// 制造同步指纹噪音（2026-12-24）。返回的 changed 供调用方决定是否
// Flush state.json。
func refreshQuota(ctx context.Context, a *lmbridge.Account, s *Subsystem) (bool, error) {
	q, err := s.Up.Quota(ctx, a.Session)
	if err != nil {
		return false, err
	}
	quotaApplyMu.Lock()
	defer quotaApplyMu.Unlock()
	changed := quotaChanged(a, q)
	a.SetQuota(q)
	if !changed {
		return false, nil
	}
	if err := lmbridge.PoolSaveAccount(authsDir(), a); err != nil {
		return false, err
	}
	return true, nil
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
