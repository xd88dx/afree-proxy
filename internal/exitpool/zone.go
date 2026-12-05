package exitpool

// ============================================================================
// 出口区域（zone，2026-11-26 立，2026-12-05 简化为平台级二分）
//
// 平台只有两种：有国内 / 没有国内（由平台声明勾选决定）。
//
//	平台类型          | cn（国内专属出口） | 空（不限出口）
//	没有国内的平台     ✓ 当普通出口        ✓
//	有国内的平台·国内   ✓                  ✓
//	有国内的平台·非国内 ✗ 不分配           ✓
//
// 有国内的平台：国内凭据用国内专属出口，国际（gb）凭据只用非国内出口（手动
// 绑定不受限）。没有国内的平台（cline 等）不区分出口属性，所有出口都能用。
// 账号级判定值只有三种：cn（国内）/ gb（有国内平台的国际凭据）/ 空
//（平台没有国内概念，不区分）。
//
// 2026-11-26 起 global（国际保留出口）语义废除：区域下拉只有 不限/国内 两档，
// 存量 global 值由 PruneZones 归空删除。
// ============================================================================

// ZoneCN 国内专属出口。
const ZoneCN = "cn"

// RealmGB 有国内平台上的"国际"凭据（只用于分区判定，不对外展示）。
const RealmGB = "gb"

// NormalizeZone 区域值收敛：仅 cn 有效；global 已废除（2026-11-26 用户定，
// 区域只有 不限/国内 两档），空串与其他值一律返回空（不限）。
func NormalizeZone(z string) string {
	if z == ZoneCN {
		return ZoneCN
	}
	return ""
}

// ZoneOf 出口的区域标签（未打标 = 空 = 不限）。键为备注名（订阅换端口
// 规则不失配，2026-11-26 用户定备注名主键）。
func ZoneOf(proxyURL string) string {
	return NormalizeZone(GetPool().Zones[RuleKeyOf(proxyURL)])
}

// ZoneCompatible 凭据与出口区域是否兼容（自动分配候选判定）。
// credRealm：cn（国内）/ gb（有国内平台的国际凭据）/ 空（平台没有
// 国内概念，不区分出口属性）。
// cn 出口：国内凭据可用；没有国内的平台当普通出口用；国际凭据不分配。
func ZoneCompatible(exitZone, credRealm string) bool {
	exitZone = NormalizeZone(exitZone)
	if exitZone == "" {
		return true
	}
	return credRealm != RealmGB
}

// ============================================================================
// 平台域声明（2026-11-26 用户定，2026-12-05 改为每平台一个勾选）：哪些平台
// 可作为国内平台，由面板声明菜单勾选（与网关设置"封禁平台"同款交互）。声明
// 集是 zone 兼容判定中"凭据有效域"的唯一来源——取代各平台 realm 的隐式写死
// 判定。
//
// 声明键形态（勾选 = 该平台有国内）：
//   "acc"/"key"/"freepi"/"loomy"/"xhxwork"  整平台（只有国内一侧）
//   "wb"/"traework"                         有 cn/gb 两侧的平台（zoneSplitPlatforms）
//   "other:<slug>"                          other 子平台（只有国内一侧）
// 旧子键 "wb:cn"/"wb:gb"/"traework:cn"/"traework:gb"/"trae:cn"/"trae:gb"
// 仅存量配置兼容（任一出现 = 该平台已声明），保存时归一为平台键。
//
// 未勾选的平台 = 没有国内 = 不区分出口属性，所有出口当普通出口用。
// 手动绑定不受限。
// ============================================================================

// zoneSplitPlatforms 声明后按凭据自身区域分 cn/gb 两侧的平台；其余平台只有
// 国内一侧（声明后全部凭据算国内）。
var zoneSplitPlatforms = map[string]bool{
	"wb":       true,
	"traework": true,
}

// zoneLegacyDeclKeys 旧声明键 → 平台键（存量配置兼容；保存时归一）。
var zoneLegacyDeclKeys = map[string]string{
	"wb:cn": "wb", "wb:gb": "wb",
	"traework:cn": "traework", "traework:gb": "traework",
	"trae:cn": "traework", "trae:gb": "traework",
	"trae": "traework", // 旧 TraeWork 引擎键
}

// ZoneDeclKey 声明键归一：旧子键/旧平台键映射为当前平台键，其余原样返回。
func ZoneDeclKey(k string) string {
	if p, ok := zoneLegacyDeclKeys[k]; ok {
		return p
	}
	return k
}

// NormalizeZoneRealms 归一化声明集：旧键 → 平台键，去重，保序。
func NormalizeZoneRealms(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, k := range in {
		k = ZoneDeclKey(k)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// DeclaredRealm 推导凭据在出口分区里的归属。platformKey 为排除规则口径
// （acc/key/wb/traework/freepi/loomy/xhxwork/other:<slug>）；credRealm 为凭据
// 自身区域（wb/traework=auth.Realm，其余空）。
// 返回三种值：cn（国内）/ gb（有国内平台的国际凭据）/ ""（平台没有国内
// 概念，不区分出口属性）。
func DeclaredRealm(platformKey, credRealm string) string {
	pk := ZoneDeclKey(platformKey)
	has := func(k string) bool {
		for _, d := range GetBinding().ZoneRealms {
			if ZoneDeclKey(d) == k {
				return true
			}
		}
		return false
	}
	if !has(pk) {
		return "" // 平台没有国内：不区分出口属性
	}
	if zoneSplitPlatforms[pk] {
		if credRealm == "cn" {
			return ZoneCN
		}
		return RealmGB
	}
	return ZoneCN // 只有国内一侧：全部凭据算国内
}

// RuleKeyOf 代理的规则/统计主键：备注名（#fragment）优先——订阅换端口时
// 规则与统计不失配（2026-11-26 用户定备注名唯一主键）；无备注键保持原样
// （直连哨兵 __direct__、存量无备注行）。
func RuleKeyOf(proxyURL string) string {
	if a := AliasOf(proxyURL); a != "" {
		return a
	}
	return proxyURL
}
