package platform

import "context"

// 能力接口：共享层用类型断言取用，描述符全部实现（nil 函数 = 无此能力）。
type (
	UseProxiesSwitch interface {
		UseProxies() *bool
		SetUseProxies(*bool)
	}
	Prober interface {
		ProbeModel(ctx context.Context, model string) (map[string]any, string)
	}
	Clearer interface {
		ClearData() int
	}
	RuleKindsProvider interface {
		RuleKindList() []string
	}
	PrefixProvider interface {
		PrefixList() []string
	}
	ComboTargeter interface {
		ComboTargetAllowed() bool
	}
	BanKeyProvider interface {
		BanKeyAllowed() bool
	}
	// AdminPathProvider 平台管理 API 路径前缀（/admin/api/...），供实例角色
	// 闸按请求路径反查平台；新增平台在描述符里声明一次即可。
	AdminPathProvider interface {
		AdminPathList() []string
	}
)

// Descriptor 平台描述符：把「共享层需要向平台问的所有问题」收口成一张表。
//
// 2026-12-03 Phase 2：此前每个能力点（可路由、目录、走池开关、探测、清空、
// 前缀、出口规则 kind）都在共享层各写一份 switch，新增平台要逐处补分支，
// 漏一处就是静默缺口（本次审计已实证：漏注册 → 可路由性闸 fail-open；
// 漏 apikey 路径 → 新号默认进路由）。描述符由装配根构造并注册，共享层只查表。
//
// 约定：函数字段为 nil 表示该平台不支持该能力，调用方按「无此能力」处理；
// 描述符本身永远实现全部能力方法，避免共享层写类型断言分支。
type Descriptor struct {
	KindKey  string
	LabelTxt string
	// Prefixes 对外模型前缀（含冒号，如 "wbcn:"）；用于 Other 保留前缀校验
	// 与新增平台的前缀冲突检查。
	Prefixes []string
	// RuleKinds 出口池/延迟重排使用的规则 kind（通常与 KindKey 相同，
	// 但 cline/zen/wb 的历史 UI 键是 acc/key/wb）。
	RuleKinds []string
	// ClearKey 清空数据响应里的计数字段名（"clineAccounts"/"opencodeKeys"...）。
	ClearKey string
	// ComboTarget 是否允许作为自定义别名目标平台（other 子平台不允许）。
	ComboTarget bool
	// BanKeyValid 是否可作为整平台封禁键（other 只允许 other:<slug>）。
	BanKeyValid bool
	// AdminPaths 本平台管理 API 的路径前缀（可多个，如 zen 的 /opencode 与
	// /zen）；装配根按此反查请求归属平台，避免另维护一张路径表。
	AdminPaths []string

	RoutableFn      func() bool
	EntriesFn       func() []map[string]any
	UseProxiesFn    func() *bool
	SetUseProxiesFn func(*bool)
	ProbeFn         func(ctx context.Context, model string) (map[string]any, string)
	ClearFn         func() int
}

func (d *Descriptor) Kind() string { return d.KindKey }
func (d *Descriptor) Routable() bool {
	return d.RoutableFn != nil && d.RoutableFn()
}

func (d *Descriptor) ModelEntries() []map[string]any {
	if d.EntriesFn == nil {
		return nil
	}
	return d.EntriesFn()
}

func (d *Descriptor) UseProxies() *bool {
	if d.UseProxiesFn == nil {
		return nil
	}
	return d.UseProxiesFn()
}

func (d *Descriptor) SetUseProxies(v *bool) {
	if d.SetUseProxiesFn != nil {
		d.SetUseProxiesFn(v)
	}
}

func (d *Descriptor) ProbeModel(ctx context.Context, model string) (map[string]any, string) {
	if d.ProbeFn == nil {
		return map[string]any{"ok": false, "model": model, "error": "platform does not support probing"}, "error"
	}
	return d.ProbeFn(ctx, model)
}

func (d *Descriptor) ClearData() int {
	if d.ClearFn == nil {
		return 0
	}
	return d.ClearFn()
}

// ClearDataKey 清空数据响应里的计数字段名（无 ClearFn 的平台返回空串）。
// 「删全部数据」按注册表驱动，响应形状仍由各平台自己的 ClearKey 决定。
func (d *Descriptor) ClearDataKey() string {
	if d.ClearFn == nil {
		return ""
	}
	return d.ClearKey
}

func (d *Descriptor) RuleKindList() []string   { return d.RuleKinds }
func (d *Descriptor) PrefixList() []string     { return d.Prefixes }
func (d *Descriptor) ComboTargetAllowed() bool { return d.ComboTarget }
func (d *Descriptor) BanKeyAllowed() bool      { return d.BanKeyValid }
func (d *Descriptor) AdminPathList() []string  { return d.AdminPaths }

// RuleKindsFor 出口池/延迟重排使用的规则 kind（规则键 ↔ 平台键的历史别名）。
//
// 放在 platform 包而不是 exitpool：这是平台事实，exitpool 只是消费者；
// 低层包测试无需启动 app 装配即可得到确定答案。other 子平台由调用方另行
// 展开（规则键 = 子平台 slug，动态）。
func RuleKindsFor(kind string) ([]string, bool) {
	switch kind {
	case KindCline:
		return []string{"acc"}, true
	case KindZen:
		return []string{"key"}, true
	case "wb", KindWorkBuddy:
		return []string{"wb"}, true
	case KindFreepi:
		return []string{"freepi"}, true
	case KindTraework, KindXhxwork, KindLoomy:
		return []string{kind}, true
	}
	return nil, false
}

// Default 进程级注册表（装配根在 init/StartProxy 注册；共享层只读查询）。
// app 侧的 platformRegistry 指向同一实例，避免两套表漂移。
var Default = NewRegistry()
