package zen

// 403 RegionError（区域门）的出口级处置。
//
// 2026-12-07 可用性审计实证：tinsel-alpha-free 在出口 A 稳定 403
// RegionError，换出口 B 即 200——区域门按出口 IP 判定，模型本身没死。
// 2026-12-07 复查 opencode2api 副线（abuse.go / upstream.go）确认上游同款
// 归因：免费层 IP 封锁按出口处理（markBlocked + 换出口），而不是把模型或
// key 永久判死。
//
// 本仓 zen 的出口按 key 固定绑定（KeyBindings / egress 钉定），所以
// 「封出口」= 让绑定该出口的 key 暂时退出轮转；「换出口」= 换一个绑定到
// 不同出口的 key。处置顺序：
//   1. 短冷却当前出口（zen 平台级，60s）——只避让，不判死；
//   2. 有别的出口立即换 key 重试（有界，占 429 换 key 预算）；
//   3. 所有出口都回区域门 → 模型短标死 10 分钟（目录隐藏、请求快速拒绝），
//      目录同步成功即提前解除。
//
// 与 400 "Model is unavailable" 的区别：400 是模型级（ZenDeadTTL=1h），
// 403 RegionError 是出口级（ZenRegionDeadTTL=10min），TTL 必须更短——
// 换线路/换出口后它就该复探，藏久了等于错杀。

import (
	"log"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
)

const (
	// zenRegionExitCooldown 区域门命中后该出口的避让时长。只用于把当前
	// 请求尽快推到别的出口，不做长期判死（换线路即可恢复）。
	zenRegionExitCooldown = 60 * time.Second
	// ZenRegionDeadTTL 区域门「所有出口都不可用」时的模型短标死时长。
	// 比 400 unavailable 的 ZenDeadTTL(1h) 短得多；目录同步成功会提前清空。
	ZenRegionDeadTTL = 10 * time.Minute
)

// ZenRegionDeadModels 区域门短标死表：模型 ID -> 标记时间（unix 秒）。
// 与 ZenDeadModels（400 unavailable）分表，各自 TTL，互不放大。
var ZenRegionDeadModels = map[string]int64{}

// ZenMarkModelRegionDead 标记模型进入区域门短标死（键规范化，同口径）。
func ZenMarkModelRegionDead(id string) {
	id = NormalizeZenModelID(id)
	if id == "" {
		return
	}
	DepMu.Lock()
	ZenRegionDeadModels[id] = time.Now().Unix()
	DepMu.Unlock()
}

// ZenModelRegionDead 模型是否仍在区域门短标死 TTL 内；过期即删除。
func ZenModelRegionDead(id string) bool {
	id = NormalizeZenModelID(id)
	if id == "" {
		return false
	}
	DepMu.Lock()
	defer DepMu.Unlock()
	since, ok := ZenRegionDeadModels[id]
	if !ok {
		return false
	}
	if time.Now().Unix()-since > int64(ZenRegionDeadTTL/time.Second) {
		delete(ZenRegionDeadModels, id)
		return false
	}
	return true
}

// ZenClearRegionDead 清空区域门短标死（目录同步成功后调用）。
func ZenClearRegionDead() {
	DepMu.Lock()
	ZenRegionDeadModels = map[string]int64{}
	DepMu.Unlock()
}

// PickZenKeyOtherExit 选一个绑定到与当前请求不同出口的可用 key。
// 同出口换 key 没有意义（区域门看 IP，不看 key），这里只做真正换出口。
// 返回 "" 表示没有别的出口可用（全直连 / 全冷却 / 全被隔离挡住）。
func PickZenKeyOtherExit(curKey, curProxy string) string {
	keys := GetZenConfig().Keys
	if len(keys) == 0 {
		return ""
	}
	blocked, routingOff, noEgress := ZenKeyGate(keys)
	for _, k := range keys {
		// 与主选号 PickZenKey 同口径滤 parked（Z3-b）：停放 key 不在冷却
		// 表（park 已删同类 cool 项），只滤冷却必选中它空转一轮。
		if k == curKey || blocked[k] || routingOff[k] || noEgress[k] || ZenKeyCooling(k) {
			continue
		}
		if _, parked := ZenKeyParked(k); parked {
			continue
		}
		p, _, ok := Host.BoundExitFor(k)
		if !ok {
			continue
		}
		if p == curProxy {
			// 同一出口（含两边都直连 ""）——换过去还是同一个 IP。
			continue
		}
		return k
	}
	return ""
}

// handleZenRegionGate 处理一次 403 RegionError：短冷却当前出口并尝试换出口。
// 返回 (nextKey, true) 表示调用方应换到 nextKey 立即重试；
// ("", false) 表示没有别的出口，调用方应短标死模型并返回错误。
// pinned 探测不动任何共享状态（结论只属于这次点击）。
func handleZenRegionGate(modelID, key, proxyURL string, pidx int, pinned bool) (string, bool) {
	if pinned {
		return "", false
	}
	if pidx >= 0 {
		exitpool.CooldownUpstreamProxyFor(exitpool.KindZen, pidx, zenRegionExitCooldown)
	}
	if next := PickZenKeyOtherExit(key, proxyURL); next != "" {
		log.Printf("  zen region gate: model=%s key#%d via=%s -> switching to key#%d on another exit (region is per-egress)",
			modelID, KeyIndex(key), kit.MaskProxyURL(proxyURL), KeyIndex(next))
		return next, true
	}
	ZenMarkModelRegionDead(modelID)
	log.Printf("  zen region gate: model=%s key#%d via=%s -> no other exit, model hidden %v (bounded, clears on catalog sync)",
		modelID, KeyIndex(key), kit.MaskProxyURL(proxyURL), ZenRegionDeadTTL)
	return "", false
}
