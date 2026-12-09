// Package quotasync 只读额度快照同步：主实例导出各平台凭据的额度/credits
// 快照，ONLY_ROUTER 副本导入并写回本地池状态。
//
// 覆盖 FreePI / Loomy / WorkBuddy / TraeWork / XhxWork。边界（2026-12-07 用户定）：
//   - 只同步额度快照；不同步凭据、token、绑定、冷却、启用状态；
//   - 身份用 sha256(platform + "\x00" + localID)，不传 key 明文/手机号；
//   - 导入只写本地内存与 state/auths，不产生任何上游请求。
package quotasync

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const (
	PlatformFreePI    = "freepi"
	PlatformLoomy     = "loomy"
	PlatformWorkBuddy = "workbuddy"
	PlatformTraeWork  = "traework"
	PlatformXhxWork   = "xhxwork"
)

// ExpiryBucket WorkBuddy 按自然日聚合的到期批次。
type ExpiryBucket struct {
	Date      string `json:"date"`
	ExpireAt  string `json:"expireAt,omitempty"`
	Remain    int64  `json:"remain"`
	Estimated bool   `json:"estimated,omitempty"`
}

// Snapshot 一条凭据的额度快照。字段按平台可选：FreePI 用 Remaining/
// Allowance/RefillAt；Loomy 用 Balance/Daily/Remaining/Permanent/DailyQuota/
// DailyUsed/CycleDate。nil 表示该字段未知，导入端保留原值。
type Snapshot struct {
	Platform  string `json:"platform"`
	Identity  string `json:"identity"`
	UpdatedAt int64  `json:"updatedAt,omitempty"`

	// FreePI credits（Remaining/Allowance/RefillAt）。
	Remaining *int64 `json:"remaining,omitempty"`
	Allowance *int64 `json:"allowance,omitempty"`
	RefillAt  string `json:"refillAt,omitempty"`
	// FreePI 上游降级惩罚（slow_tier）三态同步（2026-12-09）：
	//   nil   = 未知（旧主实例或未查询过）→ 副本保留本地状态；
	//   false = 主实例 /me 已确认解除 → 副本清除本地惩罚；
	//   true  = 仍在惩罚期 → 副本按 Until/Notice 设置。
	SlowActive *bool  `json:"slowActive,omitempty"`
	SlowUntil  string `json:"slowUntil,omitempty"`
	SlowNotice string `json:"slowNotice,omitempty"`

	// Loomy quota（points/records + first-login）。
	Balance    *int64 `json:"balance,omitempty"`
	Daily      *int64 `json:"daily,omitempty"`
	Permanent  *int64 `json:"permanent,omitempty"`
	DailyQuota *int64 `json:"dailyQuota,omitempty"`
	DailyUsed  *int64 `json:"dailyUsed,omitempty"`
	CycleDate  string `json:"cycleDate,omitempty"`

	// TraeWork / XhxWork / WorkBuddy 余额口径。
	Unit          string   `json:"unit,omitempty"`
	Expire        *int64   `json:"expire,omitempty"`
	ExpireCredits *int64   `json:"expireCredits,omitempty"`
	UsedUSD       *float64 `json:"usedUsd,omitempty"`
	LimitUSD      *float64 `json:"limitUsd,omitempty"`

	// WorkBuddy 到期压力。
	Expiring          *int64         `json:"expiring,omitempty"`
	EarliestAt        string         `json:"earliestAt,omitempty"`
	EarliestRemaining *int64         `json:"earliestRemaining,omitempty"`
	ExpiryBuckets     []ExpiryBucket `json:"expiryBuckets,omitempty"`
}

// Identity 稳定身份键：平台内本地 ID（FreePI key 明文 / Loomy 账号名）的
// 哈希。对端用同一算法在本地匹配，不传输原始凭据或手机号。
func Identity(platform, localID string) string {
	sum := sha256.Sum256([]byte(platform + "\x00" + strings.TrimSpace(localID)))
	return hex.EncodeToString(sum[:])
}
