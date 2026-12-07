// Package lmbridge 是 afree 桥接层消费 vendored loomy2api-panel（loomy 平台）
// 的唯一门面。vendor 树是独立 Go module（module 路径与上游一致，import 零
// 改写），Go 的 internal 可见性规则禁止主 module 直接 import 本 module 的
// internal/*——本文件就是那个被刻意收窄的消费契约：桥接层需要的类型/函数/
// 钩子在此显式列出，上游重构漂移在编译期暴露。
//
// 命名规则：类型取「域前缀 + 符号」避免跨包撞名（config.Config→LMConfig），
// 函数统一 var 别名保持签名逐字节精确；钩子用 setter 收口（vendor 侧为包级
// var，var 别名会拷贝初值、后续赋值不回传）。
//
// 本文件是 afree 自有文件（vendor 脚本 EXTRA_ROOT_PRESERVE 登记项），上游
// 没有它；re-vendor 不丢。新增消费面时先在这里补导出，再改桥接层。
package lmbridge

import (
	"context"
	"net/http"

	"github.com/misakano7545/loomy2api-panel/internal/account"
	"github.com/misakano7545/loomy2api-panel/internal/config"
	"github.com/misakano7545/loomy2api-panel/internal/panel"
	"github.com/misakano7545/loomy2api-panel/internal/pool"
	"github.com/misakano7545/loomy2api-panel/internal/server"
	"github.com/misakano7545/loomy2api-panel/internal/upstream"
	"github.com/misakano7545/loomy2api-panel/internal/usage"
)

// ---- 类型别名（alias 携带全部方法与字段）----

type (
	LMConfig    = config.Config
	Panel       = panel.Panel
	Pool        = pool.Pool
	Account     = pool.Account
	Identity    = account.Identity
	Handler     = server.Handler
	UpClient    = upstream.Client
	UpResponse  = upstream.Response
	UpQuota     = upstream.Quota
	AccClient   = account.Client
	UsageLedger = usage.Ledger
)

// ---- 函数（var 别名保持签名逐字节精确）----

var (
	ConfigDefaults = config.Defaults
	ConfigLoad     = config.Load
	// ConfigSaveRestart (*Config).Save 的方法表达式：cfg.Save(patch) →
	// (restartKeys 中真正变更的键, err)——afree 侧保存补丁后透传重启提示
	// （2026-12-02 审计补：此前 SaveConfigPatch 绕过 vendor Save，重启语义丢失）。
	ConfigSaveRestart = (*config.Config).Save
	PoolNew           = pool.New
	PoolLoadAccs      = pool.LoadAccounts
	PoolSaveAccount   = pool.SaveAccount
	// PoolFlush (*Pool).Flush：强制写 state.json 快照。额度刷新只改账号字段
	// 不会让 pool 变脏，不显式 Flush 则 state.json 的 quotaAt 永远停在上一
	// 次变脏时刻，重启时 ApplyState 会用旧额度覆盖 auths 里的新快照。
	PoolFlush   = (*pool.Pool).Flush
	PoolOptions = panel.PoolOptions
	PanelNew    = panel.New
	ServerNew   = server.New
	UpstreamNew = upstream.NewClient
	AccountNew  = account.NewClient
	UsageNew    = usage.New
)

// ---- 钩子注入口（vendor 侧 nil = 上游原样行为）----

// SetServerEgressHook 注入 per-账号出口解析钩子(server.EgressRTHook,
// 2026-12-02 L2c):按账号名返回 RoundTripper,vendor chat 出站钉定;nil 函数 =
// 上游原样。
func SetServerEgressHook(f func(name string) (http.RoundTripper, bool)) { server.EgressRTHook = f }

// WithUpstreamEgressRT 把宿主解析出的账号出口 RT 挂进 ctx，供 upstream.Do 消费。
//
// 用途：afree 侧自己的只读上游调用（额度刷新、目录刷新）需要走与该账号 chat
// 相同的出口。vendor 面板的 refreshAll 不经过 server 层，拿不到账号绑定，
// 只能落平台级走池——绑定 direct 的账号会被错误地经代理出站。
// 复用 upstream 包的 ctx key，与 server.WithEgressRT 完全同源。
func WithUpstreamEgressRT(ctx context.Context, tr http.RoundTripper) context.Context {
	return upstream.WithEgressRT(ctx, tr)
}

// WithServerEgressRT 暴露 vendor server 层的 WithEgressRT（回归测试用：
// 断言它与 upstream.Do 读取的 key 同源，防止再退回各包私有 key）。
func WithServerEgressRT(ctx context.Context, tr http.RoundTripper) context.Context {
	return server.WithEgressRT(ctx, tr)
}

// SetPoolRoutingAllowed 注入反代开关钩子（pool.RoutingAllowed）：返回 false
// 的账号不参与选号。装配时挂接 afree 侧 routing 表（新增身份默认禁用）。
func SetPoolRoutingAllowed(f func(name string) bool) { pool.RoutingAllowed = f }

// SetAccountAddedHook 注入新增身份钩子（pool.AccountAddedHook）：账号首次
// 入池回调宿主——新增身份默认禁用的初始落点。
func SetAccountAddedHook(f func(name string)) { pool.AccountAddedHook = f }

// SetPanelOnlyRouter 注入维护任务开关（panel.OnlyRouter）：ONLY_ROUTER=true
// 时签到/额度刷新/领权益等面板维护端点统一拒绝（2026-12-05 全平台统一）。
func SetPanelOnlyRouter(f func() bool) { panel.OnlyRouter = f }

// SetPoolUnableForce 注入全冷却兜底开关（pool.UnableForce）：UNABLE_FORCE=true
// 时全冷却选号回落到最早到期的冷却账号；nil/false = 拒绝（2026-12-05 统一）。
func SetPoolUnableForce(f func() bool) { pool.UnableForce = f }

// SetAfreeAccountObserver 注入选号观测钩子（server.AfreeAccountObserver）：
// 每次选中账号后回调宿主，填统一请求日志的账号/出口列。nil = 上游原样。
func SetAfreeAccountObserver(f func(ctx context.Context, name string)) {
	server.AfreeAccountObserver = f
}
