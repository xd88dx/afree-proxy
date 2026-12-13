package backup

import (
	"encoding/json"
)

// ============================================================================
// 平台 state 快照的「账号事实合并」（2026-11-03 三层口径）
//
// 备份的 state 段是全量快照（配置态 + 账号事实 + 本机统计，2026-11-01 起与
// *-state.json 同形态）。导入时按三层分流：
//
//   - 配置态段（各平台 *-config 对应段）：总是整体替换（与本开关无关）；
//   - 账号事实（key/账号冷却表）：总是应用；
//   - 本机统计（keyTokens 记账、请求计数、轮转游标、出口健康）：仅
//     导入方勾选「导入统计数据」时应用；不勾选时**保留本机现值**。
//
// 对 other 这两个以 JSON 往返（不暴露包内类型）的平台，合并
// 在 JSON 层做：键面约定 cool = 事实、keyTokens/tokens = 统计。旧 trae 引擎
// 段已随 2026-11-30 平台换线整体移除（trae2apiRestoreBackup 不复存在），现行
// misakano 三平台走 platforms.<kind> codec（backup v4）。旧版备份带统计字段时
// 同样被本合并忽略（统计不迁移）。
// ============================================================================

// StateFactsTopKeys other 形态的账号事实键（其余键一律保留本机）。
const StateFactsTopKeys = "cool"

// StripHiddenOtherStateSlugs 从 other 状态快照（{"platforms":{slug:{...}}}）
// 摘除当前实例独享隐藏的子平台 slug 段（2026-12-13 审计）：导出与导入两侧共用
// ——导出防泄漏、导入防复活。无命中时原样返回，解析失败返回错误由调用方决定
// 是否放弃（导出侧保守原样、导入侧整段放弃，避免半过滤写回）。
func StripHiddenOtherStateSlugs(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return raw, nil
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, err
	}
	parentRaw, ok := top["platforms"]
	if !ok || len(parentRaw) == 0 {
		return raw, nil
	}
	var plats map[string]json.RawMessage
	if err := json.Unmarshal(parentRaw, &plats); err != nil {
		return nil, err
	}
	changed := false
	for slug := range plats {
		if otherHiddenSlug(slug) {
			delete(plats, slug)
			changed = true
		}
	}
	if !changed {
		return raw, nil
	}
	outPlats, err := json.Marshal(plats)
	if err != nil {
		return nil, err
	}
	top["platforms"] = outPlats
	return json.Marshal(top)
}

// MergeStateFactsNestedJSON 嵌套形态的账号事实合并（other 的
// {"platforms":{slug:{cool,keyTokens}}}）。此前 other 走 MergeStateFactsJSON
// 只认顶层 "cool"，而它的快照顶层只有 "platforms"——合并恒为空操作，备份里
// 的冷却事实永远导不进来（2026-12-03 审计确认）。
//   - 逐 slug：备份里存在的 slug 才动；该 slug 的事实键备份携带即整体替换，
//     本机统计键保留。
//   - 备份新增的 slug 整段采用（其统计键随首次导入落地，符合"新平台无本机值"）。
func MergeStateFactsNestedJSON(local, backup json.RawMessage, container string, factKeys ...string) (json.RawMessage, error) {
	var lm, bm map[string]json.RawMessage
	if err := json.Unmarshal(local, &lm); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(backup, &bm); err != nil {
		return nil, err
	}
	if lm == nil {
		lm = map[string]json.RawMessage{}
	}
	backupInner, err := decodeNested(bm[container])
	if err != nil {
		return nil, err
	}
	localInner, err := decodeNested(lm[container])
	if err != nil {
		return nil, err
	}
	for slug, rawBackup := range backupInner {
		rawLocal, exists := localInner[slug]
		if !exists {
			localInner[slug] = rawBackup
			continue
		}
		var entryBackup, entryLocal map[string]json.RawMessage
		if json.Unmarshal(rawBackup, &entryBackup) != nil {
			continue
		}
		if json.Unmarshal(rawLocal, &entryLocal) != nil || entryLocal == nil {
			entryLocal = map[string]json.RawMessage{}
		}
		for _, k := range factKeys {
			if v, ok := entryBackup[k]; ok {
				entryLocal[k] = v
			}
		}
		merged, err := json.Marshal(entryLocal)
		if err != nil {
			return nil, err
		}
		localInner[slug] = merged
	}
	out, err := json.Marshal(localInner)
	if err != nil {
		return nil, err
	}
	lm[container] = out
	return json.Marshal(lm)
}

func decodeNested(raw json.RawMessage) (map[string]json.RawMessage, error) {
	if len(raw) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]json.RawMessage{}
	}
	return m, nil
}

// MergeStateFactsJSON 把备份 state 快照里的账号事实合并进本机快照，返回合并
// 结果（可直接交给对应平台的 ImportStateJSON 整体落盘）。
//   - local / backup 均为平台 StateSnapshotJSON 的同形态 JSON。
//   - extraFactKeys：平台专属的账号事实键（如 freepi 的 credits 余额快照——
//     key 级账号事实，2026-11-27 审计 S15 归层：此前不勾选统计时余额不随
//     备份迁移，权重调度短暂失真至 30 分钟自愈刷新）。备份携带即整体替换。
//
// 任一侧解析失败返回错误、调用方放弃本次合并（宁可不动也不误写）。
func MergeStateFactsJSON(local, backup json.RawMessage, extraFactKeys ...string) (json.RawMessage, error) {
	var lm, bm map[string]json.RawMessage
	if err := json.Unmarshal(local, &lm); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(backup, &bm); err != nil {
		return nil, err
	}
	if lm == nil {
		lm = map[string]json.RawMessage{}
	}
	// 冷却表：备份携带即整体替换（与 wb 的 ImportStateBackupJSON 同语义：
	// 备份没带 = 保持不动）。
	if v, ok := bm[StateFactsTopKeys]; ok {
		lm[StateFactsTopKeys] = v
	}
	for _, k := range extraFactKeys {
		if v, ok := bm[k]; ok {
			lm[k] = v
		}
	}
	return json.Marshal(lm)
}
