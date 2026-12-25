package backup

// platforms.go —— 备份段的平台化（P4-1 格式泛化，2026-12-03）。
//
// 背景：ConfigBackup 此前每个平台一组具名字段（zen / other / freepi /
// workbuddy* / traework* / xhxwork* / loomy*），新增平台必须同时改结构体、
// 导出赋值与导入 if 链三处，漏一处即跨机迁移静默丢数据。
//
// 本文件把「平台 → 段落」的映射收口成一张 codec 表：每个平台只声明自己的
// 段结构与两个纯函数（Encode/Decode），导出/导入的公共路径按表遍历。
//
// 格式（v4，2026-12-03 用户定：不做旧版本兼容）：
//   - 备份文件里平台数据只出现在 `platforms` 段，具名字段全部 json:"-"
//     （仅内存表示，导入时由 DecodePlatforms 从段写回）；
//   - 版本号升到 4 并只接受 4：旧文件没有 platforms，放行会解析成空备份
//     并静默什么都不导入，因此必须显式拒绝而不是"尽力兼容"。

import (
	"encoding/json"
	"fmt"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/zen"
)

// ---- 各平台段结构（platforms 字段的值）----
//
// 段内的键是平台私有的，与具名字段一一对应；新增字段只改本结构与对应
// codec，不动 ConfigBackup 的顶层形状。

type clineSegment struct {
	Accounts        []*cline.Account     `json:"accounts,omitempty"`
	UseProxies      *bool                `json:"useProxies,omitempty"`
	CatalogFeedOnly *bool                `json:"catalogFeedOnly,omitempty"`
	State           *cline.PoolUsageData `json:"state,omitempty"`
}

type zenSegment struct {
	Config     *zen.ZenConfigData              `json:"config,omitempty"`
	UseProxies *bool                           `json:"useProxies,omitempty"`
	Sessions   map[string]*zen.ZenSessionEntry `json:"sessions,omitempty"`
	State      *zen.ZenUsageFile               `json:"state,omitempty"`
}

type otherSegment struct {
	Config *other.Config   `json:"config,omitempty"`
	State  json.RawMessage `json:"state,omitempty"`
}

type freepiSegment struct {
	Config     *freepi.Config  `json:"config,omitempty"`
	UseProxies *bool           `json:"useProxies,omitempty"`
	State      json.RawMessage `json:"state,omitempty"`
}

type workbuddySegment struct {
	Backup        *WorkbuddyBackup                           `json:"backup,omitempty"`
	Proxies       map[string]workbuddy.WorkbuddyProxyBinding `json:"proxies,omitempty"`
	AccountPrefs  map[string]workbuddy.WkbdAccountPref       `json:"accountPrefs,omitempty"`
	DisplayOrder  []string                                   `json:"displayOrder,omitempty"`
	ShareOptimize *workbuddy.WkbdShareOptimize               `json:"shareOptimize,omitempty"`
	UseProxies    *bool                                      `json:"useProxies,omitempty"`
}

// misakanoSegment misakano 面板族三平台共用形状（config/xconfig/accounts
// 三段来自 vendor 引擎目录，state 是引擎运行态快照）。
type misakanoSegment struct {
	Config     json.RawMessage            `json:"config,omitempty"`
	XConfig    json.RawMessage            `json:"xconfig,omitempty"`
	Accounts   map[string]json.RawMessage `json:"accounts,omitempty"`
	UseProxies *bool                      `json:"useProxies,omitempty"`
	State      *MisakanoStateBackup       `json:"state,omitempty"`
}

// platformCodec 平台段编解码。Encode 返回 nil 表示该平台本次无数据（不写键）；
// Decode 只在 raw 非空时被调用，负责把段写回具名字段。
type platformCodec struct {
	kind    string
	segment any // 段结构零值样本（自检用；导出走 encode）
	encode  func(cb *ConfigBackup) any
	decode  func(cb *ConfigBackup, raw json.RawMessage) error
}

// platformCodecs 平台段登记表。新增平台：加一条 codec 即可，
// EncodePlatforms/DecodePlatforms 与导入分发都不需要改。
var platformCodecs = []platformCodec{
	{platform.KindCline, clineSegment{}, encodeClineSegment, decodeClineSegment},
	{platform.KindZen, zenSegment{}, encodeZenSegment, decodeZenSegment},
	{platform.KindOther, otherSegment{}, encodeOtherSegment, decodeOtherSegment},
	{platform.KindFreepi, freepiSegment{}, encodeFreepiSegment, decodeFreepiSegment},
	{platform.KindWorkBuddy, workbuddySegment{}, encodeWorkbuddySegment, decodeWorkbuddySegment},
	{platform.KindTraework, misakanoSegment{}, encodeMisakanoSegment("traework"), decodeMisakanoSegment("traework")},
	{platform.KindXhxwork, misakanoSegment{}, encodeMisakanoSegment("xhxwork"), decodeMisakanoSegment("xhxwork")},
	{platform.KindLoomy, misakanoSegment{}, encodeMisakanoSegment("loomy"), decodeMisakanoSegment("loomy")},
	{platform.KindCodearts, misakanoSegment{}, encodeMisakanoSegment("codearts"), decodeMisakanoSegment("codearts")},
}

// PlatformKinds 登记表里的平台 kind（供覆盖性测试与面板展示）。
func PlatformKinds() []string {
	out := make([]string, 0, len(platformCodecs))
	for _, c := range platformCodecs {
		out = append(out, c.kind)
	}
	return out
}

// SegmentForTest 返回某平台段结构的一份零值样本（供接线测试校验段非空）。
// 只用于测试与自检，不参与导出。
func SegmentForTest(kind string) any {
	for _, c := range platformCodecs {
		if c.kind == kind {
			return c.segment
		}
	}
	return nil
}

// EncodePlatforms 从具名字段派生 platforms 段（导出唯一的平台数据出口）。
// 空段不写键；全部为空时返回 nil（omitempty 下 platforms 字段整体消失）。
func EncodePlatforms(cb *ConfigBackup) (map[string]json.RawMessage, error) {
	var out map[string]json.RawMessage
	for _, c := range platformCodecs {
		// 独享守卫（2026-12-12 审计 P1-2）：备用节点上隐藏平台整段不导出，
		// 备份文件不得携带其明文凭据——与导入侧跳过对称。此处是唯一收口点：
		// 隐藏判定实时查 exclusive，handler 具名字段的过滤由导出装配层同口径补齐
		//（见 stripHiddenPlatformsForExport），本函数只决定 platforms 段是否落键。
		if exclusive.IsHidden(c.kind) {
			continue
		}
		seg := c.encode(cb)
		if seg == nil {
			continue
		}
		raw, err := json.Marshal(seg)
		if err != nil {
			return nil, fmt.Errorf("encode platform %s: %w", c.kind, err)
		}
		// "{}" 或 "null" = 无实质内容，不占键。
		if len(raw) <= 2 {
			continue
		}
		if out == nil {
			out = make(map[string]json.RawMessage, len(platformCodecs))
		}
		out[c.kind] = raw
	}
	return out, nil
}

// DecodePlatforms 把 platforms 段写回具名字段（导入唯一入口）。
// 未出现在 platforms 里的平台保持零值——与"按段替换"语义一致。
func DecodePlatforms(cb *ConfigBackup) error {
	for _, c := range platformCodecs {
		raw, ok := cb.Platforms[c.kind]
		if !ok || len(raw) == 0 {
			continue
		}
		if err := c.decode(cb, raw); err != nil {
			return fmt.Errorf("decode platform %s: %w", c.kind, err)
		}
	}
	return nil
}

// ---- Cline ----

func encodeClineSegment(cb *ConfigBackup) any {
	seg := clineSegment{
		Accounts:        cb.Accounts,
		UseProxies:      cb.ClineUseProxies,
		CatalogFeedOnly: cb.ClineCatalogFeedOnly,
	}
	if cb.State != nil {
		seg.State = cb.State.Cline
	}
	if len(seg.Accounts) == 0 && seg.UseProxies == nil && seg.CatalogFeedOnly == nil && seg.State == nil {
		return nil
	}
	return seg
}

func decodeClineSegment(cb *ConfigBackup, raw json.RawMessage) error {
	var seg clineSegment
	if err := json.Unmarshal(raw, &seg); err != nil {
		return err
	}
	if seg.Accounts != nil {
		cb.Accounts = seg.Accounts
	}
	if seg.UseProxies != nil {
		cb.ClineUseProxies = seg.UseProxies
	}
	if seg.CatalogFeedOnly != nil {
		cb.ClineCatalogFeedOnly = seg.CatalogFeedOnly
	}
	if seg.State != nil {
		if cb.State == nil {
			cb.State = &StateBackup{}
		}
		cb.State.Cline = seg.State
	}
	return nil
}

// ---- OpenCode / zen ----

func encodeZenSegment(cb *ConfigBackup) any {
	seg := zenSegment{
		Config:     cb.Zen,
		UseProxies: cb.ZenUseProxies,
		Sessions:   cb.Sessions,
	}
	if cb.State != nil {
		seg.State = cb.State.Zen
	}
	if seg.Config == nil && seg.UseProxies == nil && len(seg.Sessions) == 0 && seg.State == nil {
		return nil
	}
	return seg
}

func decodeZenSegment(cb *ConfigBackup, raw json.RawMessage) error {
	var seg zenSegment
	if err := json.Unmarshal(raw, &seg); err != nil {
		return err
	}
	if seg.Config != nil {
		cb.Zen = seg.Config
	}
	if seg.UseProxies != nil {
		cb.ZenUseProxies = seg.UseProxies
	}
	if seg.Sessions != nil {
		cb.Sessions = seg.Sessions
	}
	if seg.State != nil {
		if cb.State == nil {
			cb.State = &StateBackup{}
		}
		cb.State.Zen = seg.State
	}
	return nil
}

// ---- Other ----

// otherHiddenSlug 子平台 slug 是否在当前实例被独享隐藏（other:<slug> 键形态，
// 与 catalog_refreshers 与 app/other.go 的 otherSlugHidden 同口径）。
func otherHiddenSlug(slug string) bool {
	return slug != "" && exclusive.IsHidden("other:"+slug)
}

func encodeOtherSegment(cb *ConfigBackup) any {
	seg := otherSegment{Config: cb.Other}
	if cb.State != nil {
		seg.State = cb.State.Other
	}
	// 子平台级过滤（2026-12-13 审计）：父键 "other" 只在整平台隐藏时跳过，
	// 单个子平台被独享隐藏时仍须从导出副本摘除其配置与状态——否则备用节点导出的
	// 备份经 import 恢复到独享实例会把隐藏子平台复活（导入侧 stepOtherConfig/
	// stepState 同口径过滤，三面齐）。
	if seg.Config != nil {
		filtered := make([]other.Platform, 0, len(seg.Config.Platforms))
		for _, p := range seg.Config.Platforms {
			if otherHiddenSlug(p.Slug) {
				continue
			}
			filtered = append(filtered, p)
		}
		if len(filtered) != len(seg.Config.Platforms) {
			cp := *seg.Config
			cp.Platforms = filtered
			seg.Config = &cp
		}
	}
	if len(seg.State) > 0 {
		if filtered, err := StripHiddenOtherStateSlugs(seg.State); err == nil {
			seg.State = filtered
		}
	}
	if seg.Config == nil && len(seg.State) == 0 {
		return nil
	}
	return seg
}

func decodeOtherSegment(cb *ConfigBackup, raw json.RawMessage) error {
	var seg otherSegment
	if err := json.Unmarshal(raw, &seg); err != nil {
		return err
	}
	if seg.Config != nil {
		cb.Other = seg.Config
	}
	if len(seg.State) > 0 {
		if cb.State == nil {
			cb.State = &StateBackup{}
		}
		cb.State.Other = seg.State
	}
	return nil
}

// ---- FreePI ----

func encodeFreepiSegment(cb *ConfigBackup) any {
	seg := freepiSegment{Config: cb.Freepi, UseProxies: cb.FreepiUseProxies}
	if cb.State != nil {
		seg.State = cb.State.Freepi
	}
	if seg.Config == nil && seg.UseProxies == nil && len(seg.State) == 0 {
		return nil
	}
	return seg
}

func decodeFreepiSegment(cb *ConfigBackup, raw json.RawMessage) error {
	var seg freepiSegment
	if err := json.Unmarshal(raw, &seg); err != nil {
		return err
	}
	if seg.Config != nil {
		cb.Freepi = seg.Config
	}
	if seg.UseProxies != nil {
		cb.FreepiUseProxies = seg.UseProxies
	}
	if len(seg.State) > 0 {
		if cb.State == nil {
			cb.State = &StateBackup{}
		}
		cb.State.Freepi = seg.State
	}
	return nil
}

// ---- WorkBuddy ----

func encodeWorkbuddySegment(cb *ConfigBackup) any {
	seg := workbuddySegment{
		Backup:        cb.WorkBuddy,
		Proxies:       cb.WorkBuddyProxies,
		AccountPrefs:  cb.WorkBuddyAccountPrefs,
		DisplayOrder:  cb.WorkBuddyDisplayOrder,
		ShareOptimize: cb.WorkBuddyShareOptimize,
		UseProxies:    cb.WorkBuddyUseProxies,
	}
	if seg.Backup == nil && len(seg.Proxies) == 0 && len(seg.AccountPrefs) == 0 &&
		len(seg.DisplayOrder) == 0 && seg.ShareOptimize == nil && seg.UseProxies == nil {
		return nil
	}
	return seg
}

func decodeWorkbuddySegment(cb *ConfigBackup, raw json.RawMessage) error {
	var seg workbuddySegment
	if err := json.Unmarshal(raw, &seg); err != nil {
		return err
	}
	if seg.Backup != nil {
		cb.WorkBuddy = seg.Backup
	}
	if seg.Proxies != nil {
		cb.WorkBuddyProxies = seg.Proxies
	}
	if seg.AccountPrefs != nil {
		cb.WorkBuddyAccountPrefs = seg.AccountPrefs
	}
	if seg.DisplayOrder != nil {
		cb.WorkBuddyDisplayOrder = seg.DisplayOrder
	}
	if seg.ShareOptimize != nil {
		cb.WorkBuddyShareOptimize = seg.ShareOptimize
	}
	if seg.UseProxies != nil {
		cb.WorkBuddyUseProxies = seg.UseProxies
	}
	return nil
}

// ---- misakano 面板族三平台 ----

// misakanoFields 按 kind 取/放具名字段。三平台形状相同，差异只在字段名，
// 用取值器避免三份几乎相同的编解码函数各自漂移。
type misakanoFields struct {
	config   *json.RawMessage
	xconfig  *json.RawMessage
	accounts *map[string]json.RawMessage
	useProxy **bool
	state    func(cb *ConfigBackup) *MisakanoStateBackup
	setState func(cb *ConfigBackup, v *MisakanoStateBackup)
}

func misakanoFieldsFor(cb *ConfigBackup, kind string) misakanoFields {
	switch kind {
	case platform.KindTraework:
		return misakanoFields{
			config: &cb.TraeworkConfig, xconfig: &cb.TraeworkXConfig,
			accounts: &cb.TraeworkAccounts, useProxy: &cb.TraeworkUseProxies,
			state: func(c *ConfigBackup) *MisakanoStateBackup {
				if c.State == nil {
					return nil
				}
				return c.State.Traework
			},
			setState: func(c *ConfigBackup, v *MisakanoStateBackup) {
				if c.State == nil {
					c.State = &StateBackup{}
				}
				c.State.Traework = v
			},
		}
	case platform.KindXhxwork:
		return misakanoFields{
			config: &cb.XhxworkConfig, xconfig: &cb.XhxworkXConfig,
			accounts: &cb.XhxworkAccounts, useProxy: &cb.XhxworkUseProxies,
			state: func(c *ConfigBackup) *MisakanoStateBackup {
				if c.State == nil {
					return nil
				}
				return c.State.Xhxwork
			},
			setState: func(c *ConfigBackup, v *MisakanoStateBackup) {
				if c.State == nil {
					c.State = &StateBackup{}
				}
				c.State.Xhxwork = v
			},
		}
	case platform.KindCodearts:
		return misakanoFields{
			config: &cb.CodeartsConfig, xconfig: &cb.CodeartsXConfig,
			accounts: &cb.CodeartsAccounts, useProxy: &cb.CodeartsUseProxies,
			state: func(c *ConfigBackup) *MisakanoStateBackup {
				if c.State == nil {
					return nil
				}
				return c.State.Codearts
			},
			setState: func(c *ConfigBackup, v *MisakanoStateBackup) {
				if c.State == nil {
					c.State = &StateBackup{}
				}
				c.State.Codearts = v
			},
		}
	default: // loomy
		return misakanoFields{
			config: &cb.LoomyConfig, xconfig: &cb.LoomyXConfig,
			accounts: &cb.LoomyAccounts, useProxy: &cb.LoomyUseProxies,
			state: func(c *ConfigBackup) *MisakanoStateBackup {
				if c.State == nil {
					return nil
				}
				return c.State.Loomy
			},
			setState: func(c *ConfigBackup, v *MisakanoStateBackup) {
				if c.State == nil {
					c.State = &StateBackup{}
				}
				c.State.Loomy = v
			},
		}
	}
}

func encodeMisakanoSegment(kind string) func(*ConfigBackup) any {
	return func(cb *ConfigBackup) any {
		f := misakanoFieldsFor(cb, kind)
		seg := misakanoSegment{
			Config:     *f.config,
			XConfig:    *f.xconfig,
			Accounts:   *f.accounts,
			UseProxies: *f.useProxy,
			State:      f.state(cb),
		}
		if len(seg.Config) == 0 && len(seg.XConfig) == 0 && len(seg.Accounts) == 0 &&
			seg.UseProxies == nil && seg.State == nil {
			return nil
		}
		return seg
	}
}

func decodeMisakanoSegment(kind string) func(*ConfigBackup, json.RawMessage) error {
	return func(cb *ConfigBackup, raw json.RawMessage) error {
		var seg misakanoSegment
		if err := json.Unmarshal(raw, &seg); err != nil {
			return err
		}
		f := misakanoFieldsFor(cb, kind)
		if len(seg.Config) > 0 {
			*f.config = seg.Config
		}
		if len(seg.XConfig) > 0 {
			*f.xconfig = seg.XConfig
		}
		if seg.Accounts != nil {
			*f.accounts = seg.Accounts
		}
		if seg.UseProxies != nil {
			*f.useProxy = seg.UseProxies
		}
		if seg.State != nil {
			f.setState(cb, seg.State)
		}
		return nil
	}
}
