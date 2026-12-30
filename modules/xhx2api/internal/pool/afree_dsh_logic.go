package pool

// afree_dsh_logic.go —— dsh 副线吸纳的 pool 侧落点（afree 自有文件，
// 2026-12-30；re-vendor 由 vendor_misakano_panels.py 的 LIVE_PRESERVE
// 整文件保留，handler 接线锚点由 apply_xhx_dsh_logic 重放）。

// CooldownAccountBlocked 账号级异常调用限制（200109）的硬冷却：整号
// 临时限制、与模型无关，时长与 plan 硬冷却同档（plan_credit，默认 12h），
// 到期自动回池再试，仍被限制会再次冷却；面板可手动清冷却提前恢复。
// 不记 session 失效计数（重新登录解决不了风控限制），不写逐模型冷却。
func (p *Pool) CooldownAccountBlocked(uid string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cooldownLocked(uid, p.lim.PlanCooldown, "账号级异常调用限制（200109）")
}
