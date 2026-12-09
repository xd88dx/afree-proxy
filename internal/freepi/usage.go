package freepi

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"afree-proxy/internal/kit"
)

// ============ 使用痕迹落盘（freepi-state.json）============
//
// KeyTokens（token 记账）/Cool（冷却表）/Credits（余额快照）是随请求/429/
// 查询变化的使用痕迹，独立于 freepi-config.json 落盘（*-config 与 *-state
// 命名铁律：配置文件恢复"仅面板操作才变"，外部监测不被记账噪声淹没）。
// 冷却落盘持久化语义与其他 key 池一致（2026-10-28 用户定：重启后保留）。
//
// 锁：痕迹真身由 keyMu 保护（pool.go 的轮转游标另有 keyIdxMu）；saveUsage
// 锁序 saveMu → keyMu，与 config.go 的 save（saveMu → keyMu → mu.RLock）
// 同向；无任何 mu → keyMu 反向路径的既有约定不破坏。

// CreditStats 单个 key 的 credits 余额快照（GET /me 免费查询，不打对话
// 额度）：今日剩余/总额度与 UTC 补充时刻、账号 GitHub handle、最近查询时间。
type CreditStats struct {
	Remaining int64     `json:"remaining,omitempty"`
	Allowance int64     `json:"allowance,omitempty"`
	RefillAt  string    `json:"refillAt,omitempty"`
	Handle    string    `json:"handle,omitempty"`
	MeAt      time.Time `json:"meAt,omitempty"`
	// Slow 上游降级惩罚（Slow tier）快照：非 nil = 最近一次 /me 仍返回
	// slow_tier。惩罚期内该 key 按冷却处理（2026-12-09 用户定）；解除只认
	// /me 不再返回该字段，本地时钟到期不自动解除。
	Slow *SlowTier `json:"slow,omitempty"`
	// Lane 上游 lane 字段（standard / slow 等），排查用。
	Lane string `json:"lane,omitempty"`
}

// SlowTier 上游降级惩罚（/me 的 slow_tier 字段）：Until 为上游给的截止时刻
// 原文（RFC3339），Notice 为上游说明原文（如 30 次/小时、30s 起步、$0.1/天、
// 申诉指引）。
type SlowTier struct {
	Until  string `json:"until,omitempty"`
	Notice string `json:"notice,omitempty"`
}

// usageData 即落盘形态（单平台，无分键维度）。
type usageData struct {
	// KeyTokens token 记账：key 明文 -> 今日/累计消耗与最近成功时间。
	KeyTokens map[string]KeyTokenStats `json:"keyTokens,omitempty"`
	// Cool 冷却表：key 明文 -> 冷却截止时刻。选号时惰性清理过期项。
	Cool map[string]time.Time `json:"cool,omitempty"`
	// Credits credits 余额快照：key 明文 -> /me 查询结果（Test/刷新额度落）。
	Credits map[string]CreditStats `json:"credits,omitempty"`
	// StickySessions 会话粘性映射：会话标识 -> {key, lastSeen}（2026-11-25）。
	// 与 Cool/KeyTokens 同为运行痕迹，随请求变化；keyMu 保护，落盘同文件。
	StickySessions map[string]StickyEntry `json:"stickySessions,omitempty"`
	// StickyKeyVersion 会话键语义版本（2026-12-02 R2）。缺失/小于当前版本 =
	// 旧语义产出的绑定，loadUsage 一次性清空全部（按格式挑选不可靠）。
	StickyKeyVersion int `json:"stickyKeyVersion,omitempty"`
}

var (
	// usage 痕迹真身（keyMu 保护）。usageData 本身即落盘形态。
	usage = &usageData{}
	// UsagePath 痕迹文件路径（app 层注入 DATA_DIR/freepi-state.json）；
	// 空 = 不落盘（测试场景），内存记账照常。
	UsagePath string
)

// usageFlush 记账的合批落盘器：记账后只打脏标记，后台 goroutine 周期写盘；
// saveUsage 自带串行保护，调用方持锁期间不要 Mark。
var usageFlush = kit.NewDirtyFlusher(10*time.Second, saveUsage)

// markTokensDirty 标记痕迹有未落盘变更。
func markTokensDirty() { usageFlush.Mark() }

// usageLocked 返回痕迹表（调用方必须持 keyMu）。
func usageLocked() *usageData { return usage }

// saveUsage 痕迹文件原子落盘（tmp + rename，失败降级直写）。marshal 持 keyMu
// （痕迹表是 keyMu 域的就地写活 map），文件 IO 在锁外（与 config save 同款）。
func saveUsage() {
	saveMu.Lock()
	defer saveMu.Unlock()
	if UsagePath == "" {
		return
	}
	keyMu.Lock()
	data, err := json.MarshalIndent(usage, "", "  ")
	keyMu.Unlock()
	if err != nil {
		fmt.Printf("  freepi usage marshal failed: %v\n", err)
		return
	}
	tmp := UsagePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		fmt.Printf("  freepi usage save failed: %v\n", err)
		return
	}
	if err := os.Rename(tmp, UsagePath); err != nil {
		if werr := os.WriteFile(UsagePath, data, 0600); werr != nil {
			fmt.Printf("  freepi usage replace failed: %v\n", err)
			return
		}
		_ = os.Remove(tmp)
	}
}

// loadUsage 读取痕迹文件（Load 尾部调用一次）。解析失败改名留档（与 config
// 同款），空表启动。
func loadUsage() {
	if UsagePath == "" {
		return
	}
	data, err := os.ReadFile(UsagePath)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("  freepi usage read %s: %v (starting empty)\n", UsagePath, err)
		}
		return
	}
	if err := json.Unmarshal(data, usage); err != nil {
		stamp := time.Now().Format("20060102-150405")
		if renErr := os.Rename(UsagePath, UsagePath+".corrupt-"+stamp); renErr == nil {
			fmt.Printf("  freepi usage corrupt JSON; moved to %s.corrupt-%s\n", UsagePath, stamp)
		}
		return
	}
	// 会话键语义换代（2026-12-02 R2）：指纹取材从首条 user 改为开场任务
	// 消息，旧绑定无一可沿用。版本缺失/落后时清空全部，不做按格式挑选
	// （旧格式与部分新格式都可能残留错误融合条目）。清空后由下一次粘性写入
	// 落盘版本号；期间重启会再清一次空表，无副作用。
	if usage.StickyKeyVersion < stickyKeyVersion {
		usage.StickySessions = nil
		usage.StickyKeyVersion = stickyKeyVersion
	}
}

// StateSnapshotJSON 统计快照（配置备份 state 段）：与落盘文件同形态的 JSON；
// 痕迹真身由 keyMu 保护，快照深拷。
func StateSnapshotJSON() json.RawMessage {
	keyMu.Lock()
	out := usageData{
		KeyTokens:        make(map[string]KeyTokenStats, len(usage.KeyTokens)),
		Cool:             make(map[string]time.Time, len(usage.Cool)),
		Credits:          make(map[string]CreditStats, len(usage.Credits)),
		StickySessions:   make(map[string]StickyEntry, len(usage.StickySessions)),
		StickyKeyVersion: usage.StickyKeyVersion,
	}
	for k, v := range usage.KeyTokens {
		out.KeyTokens[k] = v
	}
	for k, v := range usage.Cool {
		out.Cool[k] = v
	}
	for k, v := range usage.Credits {
		out.Credits[k] = v
	}
	for k, v := range usage.StickySessions {
		out.StickySessions[k] = v
	}
	keyMu.Unlock()
	data, err := json.Marshal(&out)
	if err != nil {
		return nil
	}
	return data
}

// ImportStateJSON 统计导入（配置备份还原）：整体替换真身并即时落盘。
// key 集合随备份走，孤儿条目由既有的 Set/PruneUsage 时机收敛。
func ImportStateJSON(raw json.RawMessage) error {
	var next usageData
	if err := json.Unmarshal(raw, &next); err != nil {
		return err
	}
	// 旧备份的粘性键语义不可沿用，导入即按换代规则清空并打版本。
	if next.StickyKeyVersion < stickyKeyVersion {
		next.StickySessions = nil
		next.StickyKeyVersion = stickyKeyVersion
	}
	keyMu.Lock()
	usage = &next
	keyMu.Unlock()
	saveUsage()
	return nil
}

// ClearUsage 清空全部使用痕迹并即时落盘。清空数据时调用。
func ClearUsage() {
	keyMu.Lock()
	usage = &usageData{StickyKeyVersion: stickyKeyVersion}
	keyMu.Unlock()
	saveUsage()
}

// PruneUsage 清理不再存在于 key 池的痕迹条目（key 池随面板保存收敛时调用，
// 保持与其他 key 池平台的记账收敛同口径）。
func PruneUsage(keys []string) {
	valid := map[string]bool{}
	for _, k := range keys {
		valid[k] = true
	}
	keyMu.Lock()
	for k := range usage.KeyTokens {
		if !valid[k] {
			delete(usage.KeyTokens, k)
		}
	}
	if len(usage.KeyTokens) == 0 {
		usage.KeyTokens = nil
	}
	for k := range usage.Cool {
		if !valid[k] {
			delete(usage.Cool, k)
		}
	}
	for k := range usage.Credits {
		if !valid[k] {
			delete(usage.Credits, k)
		}
	}
	if len(usage.Credits) == 0 {
		usage.Credits = nil
	}
	// 会话粘性映射：清掉所有指向已移除 key 的条目（sticky.go，keyMu 域内）
	stickyForgetKey(valid)
	keyMu.Unlock()
	markTokensDirty()
}
