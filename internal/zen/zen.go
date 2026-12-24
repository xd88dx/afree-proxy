package zen

// zen 模型定义与解析（2026-12-24 上帝文件拆分后保留段）。

import (
	"log"
	"strings"
	"sync"
	"time"
)

// ZenModel opencode zen 免费模型定义
// ZenModel zen 模型条目。
//
// 并发约定（重要）：写者（ApplyZenCatalog / LearnZenEndpoint）
// 一律在 zenModelsMu 下"改副本再挂回"，绝不就地改写已发布的
// 结构体。因此 ResolveZenModel 返回的指针在锁外可安全读取任意字段——请求路径
// 正是在锁外读 Upstream/Source/Context。新增写者必须遵守 copy-on-write，否则
// 就是与请求路径的数据竞争。
type ZenModel struct {
	ID        string `json:"id"`
	Context   int    `json:"context"`
	Output    int    `json:"output"`
	Source    string `json:"source"`               // live=目录同步 / learned=端点学习器定论
	Upstream  string `json:"upstream,omitempty"`   // 强制原生上游端点: "responses"；空=默认 chat/completions
	ToolCall  bool   `json:"toolCall,omitempty"`   // 目录声明的 tool_call 能力
	Reasoning bool   `json:"reasoning,omitempty"`  // 目录声明的 reasoning 能力
	Attach    bool   `json:"attachment,omitempty"` // 目录声明的图片/附件输入能力
}

// zenSeedModels 冷启动兜底快照（含短别名表）已于 2026-11-11 用户拍板整机制
// 删除（目录如实反映 live 同步结果，
// 宁空勿过期快照——免费层下架/转付费的模型不该靠内置清单续命）。历史形态：
// 7 条免费模型快照，在首次成功同步之前作为可服务模型集，并绑定短别名
// （mimo/pickle/muse-spark…）与 muse-spark 的 responses 端点提示。删除后：
// 冷启动模型表为空直到首次 SyncZenModels 成功（注册表免认证，启动即拉 +
// 30s×10 快速重试链）；短别名不再解析（opcd:<id>/裸 <id> 照常，旧 zen:<id> 仅存量解析；410 迁移别名
// 不受影响，持久化在 zen-config.json）；端点判定完全由目录 provider.npm
// （ZenNPMToUpstream）+ 端点学习器承担。

var (
	zenModelsMu sync.RWMutex
	zenModels   = make(map[string]*ZenModel) // 主表:ID
)

// ZenPruneGrace 目录裁剪宽限期。上游 live 目录存在分钟级闪断：实测同一模型
// 1 分钟内先被 prune（02:01:14）再被加回（02:02:05），立即删除会让客户端
// 请求恰好落在窗口内被严格门控误拒 400。被裁条目转入宽限表：仍可解析
// （RouteModel/门控继续放行，请求照发上游——真下线由上游返回真实错误，
// 该类错误不冷却 key），但不进面板模型列表；重新同步到则
// 原样回活，超过宽限期历经多轮同步仍未回来，视为真下线彻底清除。
const ZenPruneGrace = 30 * time.Minute

type ZenGraceEntry struct {
	m        *ZenModel
	prunedAt time.Time
}

var zenGraceModels = map[string]ZenGraceEntry{} // 读写均走 zenModelsMu

// ZenAPIBase 上游基地址（编译期默认值）。
//
// 2026-10-30 抓包更正：官方目录（models.opencode.ai）里 opencode provider 的
// api 是 /inference/openai/v1，全部 8 个免费模型的 provider.api 也一致；真实
// CLI 2.1.4 发往 /inference/openai/v1/chat/completions。此前这里写死的
// /inference/v1 来自 2026-10-15 的一次观测，上游改了路径而仓库没跟——差一个
// 路径段。默认值已同步，并且 SyncZenModels 会按目录里的 provider.api 自愈
// （见 ApplyZenRegistryBase），不再依赖某次人工观测。
const ZenAPIBase = "https://opencode.ai/inference/openai/v1"

// Max429KeySwitches 一次客户端请求最多换几个 key 的硬上限（429 与 403
// 区域门共用，2026-12-07 用户定为 3）。实际预算 = min(retries, 3)：
// retries 小时按 retries，硬上限 3。
// 换 key 是本次调用里唯一不可逆的操作：CooldownZenKey 会把该 key 冻结到
// ZenRateLimitCooldown。若不设上限，一个大请求 429 后沿池顺序把每个 key 逐个
// 冷却，整池在几秒内报废——2026-10-30 实测：单个 291 条消息的请求 4 秒内冷却
// 了 5 个 key。上限 3 保证一次坏请求最多牺牲少数几个 key，而不是整个池。
const Max429KeySwitches = 3

// MaxZenSleepRetries 面板 retries 配置上限（2026-12-12）：压过它就是手误或
// 恶意配置——sleeps 按 retries 计次、每次退避封顶 30s，上限 5 时最坏睡眠
// 150s；再叠加 Max429KeySwitches=3 的换 key 上界，单请求最坏往返仍有限。
const MaxZenSleepRetries = 5

// NormalizeZenRetries 把配置里的 retries 收敛到 [0, MaxZenSleepRetries]。
// LoadZenConfig 调用：负数与 0 均归 3（旧配置文件没有该键时 JSON 解码得 0）——
// “面板显式写 0 = 不重试”只能经管理面落盘后生效（见 admin_zen.go），
// 面板保存会把显式 0 原样带进内存配置且不走本函数。
func NormalizeZenRetries(cfg *ZenConfigData) {
	if cfg == nil {
		return
	}
	if cfg.Retries <= 0 {
		cfg.Retries = 3
	}
	if cfg.Retries > MaxZenSleepRetries {
		cfg.Retries = MaxZenSleepRetries
	}
}

// MaxZenAttempts 单次上游调用的循环硬上限（纯安全网）。
//
// 睡眠重试由 sleeps 管、换 key 由 keySwitches 管，两者各自有界，理论上循环
// 已收敛。但所有出口都是 continue + 分散的计数器判断，任何一个分支漏判都会
// 变成无限循环。加一个与业务无关的绝对上限，最坏情况只是提前放弃一次调用，
// 而不是挂死一个请求 goroutine。取值远高于正常路径可能达到的迭代数。
const MaxZenAttempts = 64

// ZenRateLimitCooldown zen key 因 429 冷却的时长上限。
//
// 上游的 Retry-After 是"距下一个 00:00 UTC"的倒计时，不是真实恢复时间：实测
// 最后一个 429 报 RA=20h46m，而 18 分钟后同一 key 就恢复 200 了。按 RA 冷藏会
// 让多 key 池里的 key 白停一整天。取 20 分钟：足够把流量让给别的 key，又能在
// 一次瞬时节流过去后很快自愈。（整池都冷却时 PickZenKey 仍会轮转试探，不会
// 出现无 key 可用。）
// ZenRateLimitCooldown 普通限流（瞬时节流）的 key 冷却上限。
//
// 区分两类 429（2026-10-31 新增，见 ZenDailyExhausted）：
//   - 瞬时节流：等一等就恢复。冷却要有上限，否则一次抖动停整池。
//   - 日额度耗尽（FreeUsageLimitError）：当天不会再好。这种 key 停放到
//     下一次探针时刻，不再参与每次请求的轮转。
const ZenRateLimitCooldown = 20 * time.Minute

// ZenParkInitial 日额度耗尽后的首次停放时长。
//
// 为什么不直接停到 00:00 UTC：Retry-After 对"恢复时刻"撒过谎——2026-10-30
// 实测 RA=20h46m（正好指向 00:00 UTC）的那个 key，18 分钟后就正常 200 了。
// 停到午夜会让一次误判白停一整天。改为"停放 + 单个探针"：停放期内完全
// 不参与轮转（IDE 重试风暴不再逐请求打上游），到期只放一个探针出去。
const ZenParkInitial = 30 * time.Minute

// ZenParkMaxBackoff 停放间隔的指数退避上限。若额度真的整天不恢复，间隔从
// 30m 翻倍到 6h，一天只花 4~5 个探针，而不是每分钟一个。
const ZenParkMaxBackoff = 6 * time.Hour

// ZenModelPrefix zen（OpenCode）免费模型的网关前缀（与 workbuddy 的
// wbcn:/wbgb:、other 子平台同思路）：平台越来越多，加前缀让客户端在模型
// 列表里一眼分清归属，也避免与 Cline 免费模型表里的同名条目静默冲突。
// 2026-11-28 用户定由 "zen:" 改名 "opcd:"：与 newapi 渠道名 afree-opcd
// 对齐（前缀即渠道后缀），与 cline-free/→cline: 同批统一为冒号风格。
var ZenModelPrefix = "opcd:"

// zenLegacyModelPrefix 改名前的对外前缀。仅作内部归一化的宽松兼容（存量
// combo target / summaryModel 旧值得以继续解析）；对外请求面已硬切——目录
// 只含 opcd: 形态，旧前缀请求由目录闸按未知模型 404，不做特判。
const zenLegacyModelPrefix = "zen:"

// ZenCanonicalID 归一化模型 ID：依次剥掉 opcd:（现行前缀）、zen:（改名前
// 前缀）与遗留的 opencode/ 前缀并小写化，返回目录里的真实 ID。所有解析
// 入口（ResolveZenModel / 冲突判定 / 出站改写）先过它，保证各种形态、
// 大小写如何都走同一条路。
func ZenCanonicalID(id string) string {
	id = strings.TrimSpace(id)
	id = strings.TrimPrefix(id, ZenModelPrefix)
	id = strings.TrimPrefix(id, zenLegacyModelPrefix)
	return NormalizeZenModelID(id)
}

// ZenPrefixedID 把目录 ID 加上网关前缀（/v1/models 输出用）。
func ZenPrefixedID(id string) string { return ZenModelPrefix + id }

// DefaultCompactBuffer 压缩预留缓冲（token）。20000 的旧默认值对"客户端自身
// 上限低于模型窗口"的场景无效：阈值 = ctx - max(output, buffer)，200k 窗口、
// 32k 输出时阈值 168k，而客户端（OpenClaw 等）可能在 128k 就封顶——压缩永远
// 不会触发，网关把满载请求原样送上游。
//
// 80000 让 200k/32k 这类模型的阈值降到 120k，落进 128k 客户端上限之内；
// 大窗口模型（beam 1M、nemotron-lightning 262k/262k）仍由 max(output, buffer)
// 主导，行为不变。压缩本身保留 8000 token 尾部（keepTokens），所以抬高 buffer
// 只是"更早开始摘要"，不会让上下文变浅。
const DefaultCompactBuffer = 80000

// NormalizeZenModelID 规范化 zen 模型 ID 用于表查找：trim + 小写 + 去掉
// "opencode/" 前缀。zen 模型 ID（种子与官方目录 id）均为小写；客户端可能发
// "Big-Pickle" 或 "opencode/big-pickle"，不规范化的查找会落空，进而把请求
// 错误路由到 cline 池（或让 dead/alias 标记不可达）。
func NormalizeZenModelID(id string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(id)), "opencode/")
}

// ResolveZenModel 解析模型名到 zen 模型。支持 "opcd:" 前缀、改名前的
// "zen:"、遗留的 "opencode/" 与裸 ID（统一走 ZenCanonicalID 规范化）。
// 面板与 /v1/models 输出 opcd:<id>；对外请求面由目录闸硬切（只认目录里的
// opcd: 形态），本函数的宽松解析服务于内部路径（combo target、summaryModel
// 等）。短别名（mimo/pickle 等）已随种子快照一并删除（2026-11-11 用户定），
// 不再解析。
// 410 迁移别名是最后兜底：原始 ID 不存在时返回继任模型（真实模型永远优先，
// 继任者上线不会被弃用别名遮蔽）。
func ResolveZenModel(id string) (*ZenModel, bool) {
	return ResolveZenModelDepth(id, 0)
}

// ZenAliasMaxDepth 410 迁移解析链的最大深度。别名表只由进程内 410 处理写入
// （不落盘），但深度上限是廉价兜底：防未来任何写入路径成环时递归耗尽
// goroutine 栈（fatal error: stack overflow —— recover 接不住，整个进程死）。
const ZenAliasMaxDepth = 8

func ResolveZenModelDepth(id string, depth int) (*ZenModel, bool) {
	id = ZenCanonicalID(id)
	if id == "" {
		return nil, false
	}
	if depth > ZenAliasMaxDepth {
		log.Printf("zen model alias chain too deep at %q, giving up", id)
		return nil, false
	}
	zenModelsMu.RLock()
	if m, ok := zenModels[id]; ok {
		zenModelsMu.RUnlock()
		return m, true
	}
	// 宽限表兜底解析：ID、别名都能认。需在 zenModelsMu 读锁内调用；
	// 宽限过期的条目视为不存在（彻底清除由下一轮同步的 prune 顺带做）。
	if m, ok := ResolveZenGrace(id); ok {
		zenModelsMu.RUnlock()
		return m, true
	}
	zenModelsMu.RUnlock()
	// 弃用别名兜底：原始 ID 从模型表移除后（410 迁移过）落到继任模型。
	// 真实模型永远优先于别名——前面所有分支都没命中才会走到这里。
	// 递归解析继任者（深度受 ZenAliasMaxDepth 约束，防外部文件手改成环）。
	if repl := ZenDeprecatedReplacement(id); repl != "" && repl != id {
		return ResolveZenModelDepth(repl, depth+1)
	}
	return nil, false
}

// ResolveZenGrace 宽限表兜底解析：ID、别名都能认。需在 zenModelsMu 读锁内
// 调用；宽限过期的条目视为不存在（彻底清除由下一轮同步的 prune 顺带做）。
func ResolveZenGrace(id string) (*ZenModel, bool) {
	for gid, e := range zenGraceModels {
		if time.Since(e.prunedAt) > ZenPruneGrace {
			continue
		}
		if gid == id || e.m.ID == id {
			return e.m, true
		}
	}
	return nil, false
}

// ZenModelInGrace 报告 id 是否处于目录裁剪宽限期（请求入口/展示门控消费）：
// 宽限内仍可解析与放行（见 ZenPruneGrace 注释），但死亡标记仍优先拒放。
func ZenModelInGrace(id string) bool {
	id = NormalizeZenModelID(id)
	if id == "" {
		return false
	}
	zenModelsMu.RLock()
	_, ok := ResolveZenGrace(id)
	zenModelsMu.RUnlock()
	return ok && !ZenModelDead(id)
}

// IsZenFreeModel 免费判定: live 同步（已过价格门）、learned（学习器改过端点
// 但仍是同一批已入选免费模型）、或通用的 -free 后缀。
// big-pickle/union-alpha 无 free 后缀，靠 Source=="live"/"learned" 入选。
func IsZenFreeModel(m *ZenModel) bool {
	if m == nil {
		return false
	}
	if m.Source == "live" || m.Source == "learned" {
		return true
	}
	return strings.HasSuffix(m.ID, "-free")
}

// ZenProbeModel 管理面板 per-key "Test" 探测用的模型，按优先级：
//  1. big-pickle —— zen 免费层的默认别名（mint 收割的首选同款），最稳；
//  2. Source=="live" 的最小 id 模型 —— live 条目来自官方目录同步，
//     是"上游当前确实在供"的证明；
//  3. 任意 free 模型的最小 id —— 兜底。
//
// native-responses 模型也可能被选中——testZenKey 按其 Upstream 字段走对应
// 上游调用，无需特判。目录为空时返回 nil，探测直接报错（种子快照已取消，
// 冷启动空表靠启动同步 + 30s×10 快速重试链补齐，与 cline 空目录同口径）。
func ZenProbeModel() *ZenModel {
	zenModelsMu.RLock()
	defer zenModelsMu.RUnlock()
	if m, ok := zenModels["big-pickle"]; ok && IsZenFreeModel(m) {
		return m
	}
	var best *ZenModel
	for _, m := range zenModels {
		if !IsZenFreeModel(m) || (m.Source != "live" && m.Source != "learned") {
			continue
		}
		if best == nil || m.ID < best.ID {
			best = m
		}
	}
	if best != nil {
		return best
	}
	for _, m := range zenModels {
		if !IsZenFreeModel(m) {
			continue
		}
		if best == nil || m.ID < best.ID {
			best = m
		}
	}
	return best
}

// ResolveZenFreeModel 只解析免费 zen 模型
func ResolveZenFreeModel(id string) (*ZenModel, bool) {
	m, ok := ResolveZenModel(id)
	if !ok || !IsZenFreeModel(m) {
		return nil, false
	}
	return m, true
}

// RouteModel 决定请求走哪个上游: "zen" / "cline" / "reject"
// zen 免费模型 -> zen; zen 付费模型 -> reject(400); 其他 -> cline
func RouteModel(id string) string {
	id = strings.TrimSpace(id)
	// combo 别名兜底：调用方通常已把 model 改写为 target，这里防止 combo ID
	// 直接进入路由（按 combo 声明的平台走，不解析为普通模型）
	if plat, ok := Host.ComboPlatform(id); ok {
		return plat
	}
	// zen 表查找统一用小写去前缀的规范 ID：dead 标记与 410 别名都以规范 ID
	// 为键，客户端发 "Big-Pickle" / "opencode/big-pickle" 时不做归一就查不到，
	// 请求会误落到 cline 池（或让标记形同虚设）。
	zenID := NormalizeZenModelID(id)
	// 上游 400 "Model is unavailable" 的死亡标记：直接拒绝，不再每次请求
	// 都白烧一个上游往返。下次目录同步成功（或 TTL 过期）后自动解除。
	// 例外：该 id 若已有 410 继任别名，别名优先——迁移后请求仍有真实去处，
	// 不该被一条陈旧的 400 标记挡住。
	if ZenModelDead(zenID) && ZenDeprecatedReplacement(zenID) == "" {
		log.Printf("  route: %q marked unavailable by upstream, rejecting until next catalog sync", zenID)
		return "reject"
	}
	if zm, ok := ResolveZenModel(zenID); ok {
		if IsZenFreeModel(zm) {
			// 与 cline 模型表冲突时(几乎不可能)走 cline
			if !Host.HasModelEntry(zenID) {
				return "zen"
			}
		} else {
			return "reject"
		}
	}
	return "cline"
}
