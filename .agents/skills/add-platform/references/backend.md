# 后端板块详解（internal/app + 按需 internal/<x>/）

## 1. 路由注册（internal/app/admin.go registerAdminRoutes）

新平台的 admin API 全部挂 `/admin/api/x/...`，一律 `adminCORS(auth(...))` 包裹。既有全景（符号名检索）：

- 账号 CRUD/test：`/accounts{,/add,/delete,/test,/reset,/delete-all}`、`/accounts/proxy{,/clear}`、`/accounts/pool/enabled{,/all}`
- 平台配置：`/config{,/update}`、`/opencode/config{,/update}`、`/opencode/models{,/refresh}`、`/opencode/stats`、`/opencode/sessions`（会话快照；mint 端点已随本地铸造删除，会话由后台 rotator 自动补铸）
- key 管理（zen）：`/opencode/keys/routing{,/all}`、`/opencode/keys/reorder`、`/opencode/keys/delete`、`/opencode/keys/proxy{,/clear}`、`/zen/keys/test`（zen 的端点有 opencode/zen 双前缀别名，是历史遗留——新平台别复制）
- key 池平台（other；openrouter 已于 2026-11-16、amd/tokenharbor 已于 2026-11-15 整体删除）：`/<x>/config{,/update}`、`/<x>/models{,/refresh}`、`/<x>/keys/routing{,/all}`、`/<x>/keys/reorder`、`/<x>/keys/delete`、`/<x>/keys/test`、`/<x>/keys/proxy{,/clear}`
- FreePI（2026-11-20 接入，key 池四件套**单平台形态**的最近实证）：`/freepi/config{,/update}`、`/freepi/models{,/refresh}`、`/freepi/keys/routing{,/all}`、`/freepi/keys/reorder`、`/freepi/keys/get`（明文查询）、`/freepi/keys/delete`、`/freepi/keys/test`（/me 免费验证+余额快照）、`/freepi/keys/proxy{,/clear}`、`/freepi/credits/refresh`
- 别名：`/combos{,/create,/delete}`
- 全局：`/request-stats`、`/stats`、`/logs`、`/config/export|import`、`/data/delete-all`

WB 特例：`/admin/api/workbuddy/enabled` 注册在 app/proxy.go（workbuddy 路由段），其余走 `/admin/workbuddy/api/*`（vendor 面板 API，内嵌控制台 `wbCall()` 消费）——**新平台不要复制这个双前缀模式**，直接用 `/admin/api/x/...`。

## 2. 凭据启停（PoolEnabled 口径）

- 字段：`*bool`（三态：nil=启用、true/false=显式）或 key 池的 `KeyRoutingEnabled map[string]bool`（缺项=参与）。**读侧兼容**：`accountPoolEnabled(a)`（pool.go）/ 各包 `RoutingEnabled(key)`——缺字段视为启用，存量旧数据不受影响；**写侧默认禁**：新增路径落盘前置 false。
- 8 平台新增默认禁用的代码点（misakano 三平台经 accountAdded 走 xconfig.Store）（新增平台 X 照抄位置）：
  - Cline：`pool.go addAccount`
  - OpenCode：`zen.go` `reconcileZenKeyRouting`（新 key routingEnabled=false）
  - WorkBuddy：vendor `panel/login.go` + `panel/import.go` 落盘前 `a.SetPoolEnabled(false)`
  - key 池四件套（or 同构；amd/th 已删）：包内 `config.go ReconcileRouting(next, cur)`——整体替换 key 池时新 key 置 false、已有保持、移除清理；app 层保存链必须调用它
- 选号全路径过滤：X 的每一个可用凭据枚举函数都要过滤禁用项（参照 wbpool 的 `selOK`/`AvailableUIDs` 家族/`ServableForRealm`，key 池参照各包 pool.go 的 `RoutingEnabled` 过滤）。**定时任务（签到/保活/统计）不过滤**——禁用只指"不参与请求路由"。
- 状态透出：列表 API 返回每条凭据的启用布尔；一键启停 `setAllAccountsPoolEnabled` / `setAllZenKeysRoutingEnabled` 模式（返回实际改写数）。

## 3. 网关分发（/v1，域在 internal/gateway/）

- 分发链现状（gateway/proxy.go 的 /v1/chat/completions 与 gateway/responses.go 一致）：
  1. `shouldServeWorkBuddy(model)`——vendor realm 前缀 `wbcn:`/`wbgb:`（裸模型名不接管，避免静默改路由）
  2. `resolveCombo(model)` 别名改写（改写后回头再判一次 WB）
  6. `routeModel(model)`（zen.go）——`opcd:` 前缀（2026-11-28 由 `zen:` 改名，对齐 newapi 渠道 afree-opcd）+ 免费表判定 → zen / reject / cline；其余落 cline 池
  7. cline 模型对外前缀 `cline:`（internal/cline `clineDisplayPrefix`，2026-11-28 由 `cline-free/` 改名；`clineModelPrefix` 保留为 feed 数据键，展示层剥旧补新）
- 新平台加自己的 `HasPrefix(model)`（放 X 包内，`ModelPrefix` 常量 + `HasPrefix` 函数，见 other 包 `ResolvePrefix` 的前缀形态）并按上述位置插入分发链。
- **前缀平台查表铁律（2026-10-12 回归教训）**：模型缓存键 = feed 原样 ID，`cline-free/*` 条目**自带前缀**、poolside/* z-ai/* 等不带。展示层 `displayClineModelID` 统一补前缀、请求侧 `canonicalClineModelID` 剥前缀——**剥前缀之后必须裸名和 `前缀+裸名` 两种键形态都查**（`internal/cline` ClineListLookupLocked），只查剥前缀形态会把整类自带前缀的原生条目挡在 STRICT 门控外（症状：模型在 /v1/models 里可见，请求却 400 "not available on this gateway"）。出站/记账用解析到的缓存键原样。测试必须覆盖"列表里自带前缀的条目"两种请求形态（model_prefix_test.go）。
- `/v1/models` 合并：各平台 `ModelList()` 汇入（带前缀的 ID），客户端按列表 ID 调用。**段内恒序铁律（2026-10-26）**：每个平台段内部必须确定有序——cline 按**缓存键（feed 原样 ID）**升序（2026-11-28 前缀改名后：输出剥 feed 自带 `cline-free/` 统一补 `cline:` 前缀，排序键是缓存键非显示 ID，故输出 id 观感上非升序但顺序确定）；zen/trae/other 各 `ModelList()` 内 `sort.Slice`；WorkBuddy 段由 `gateway workbuddyModelEntries` 按 id 稳定排序，并保留「对话模型 → 出图模型」分组（`image_generation` 条目不混进对话名单）。新增平台段若顺序来自上游返回序/map 迭代序，**必须在合并处排序**——否则下游 new-api 等按序消费方每次看到的顺序都不同。`internal/app/models_order_test.go` 锁死该契约。
- 请求日志分类：logs.go 的 per-route 原子计数与新平台桶（reqOther 已存在；注意计数在 logEnabled 分支内——LOG_REQUESTS=false 时停摆是刻意行为）。

## 4. 自定义别名（combos.go）

- `validateCombo(id, platform, target)`：platform 白名单现状为 `{cline, zen, workbuddy, trae}`（2026-11-15 删 amd/tokenharbor、2026-11-16 删 openrouter 后四平台）+ target 必须在**本平台**模型列表内（跨平台选型拒绝，switch 按平台分支）——新平台加分支。
- Combo 结构 `{id, platform, target, useProxies, createdAt}`；网关命中别名后按 target 走对应平台出站，`useProxies` 决定是否过代理池（缺省代理口径）。

## 5. 平台设置与热应用（两种模式，按形态选）

**key 池四件套模式**（other 同构，形态 B 首选）：
- load：`handleOtherConfig` GET → 组装 map（keyStates 快照含 usage/cooling/routingEnabled/proxyMain/proxyBackup）。
- save：`handleOtherConfigUpdate` POST patch——patch struct 全指针字段（`*bool`/`*int`/`*string`，nil=未提交），`next := 深拷贝 cur`（**Keys/KeyRoutingEnabled/KeyBindings 每张 map 都要拷**，漏拷 = 保存时静默清空该表；KeyTokens/Cool 住痕迹文件不随 Config 拷贝）→ 逐字段应用 patch → `ReconcileRouting`（keys 整体替换时）→ 落盘 + 热应用。
- key 池无"重启项"概念：全部字段热生效（池参数从 config 直接读）。

**vendor wbConfigForm 模式**（形态 C）：load 侧 `Default()+Load()+normalize()`，save 侧**保留磁盘未提交键 + 原子落盘 + 热应用**（参照 workbuddy_config.go saveWorkbuddyConfig：merge 现有 map → ParseConfig → tmp+rename → 热应用 → 返回 restartRequired）。
- afree 接管的装配项（listen/api_key/auth_dir/state_file）save 时强制回写部署值，防面板把数据搬出统一目录。
- 热应用清单：池参数/冷却/权重/开关类；restartRequired：监听、HTTP client 超时、目录句柄、upstash、session ttl、日志归档。

**备份导入导出（admin_backup.go，v2）**：新平台接入必须同步补 config/export 的导出段（平台整配置 `X.Get()`）与导入分支（`X.Set` 前 `KeyRoutingEnabled` 逐 key 置 false）——漏补 = 备份静默丢该平台（2026-10-12 修的正是 or/amd/th 三平台缺段）。**导入护栏：一切上游身份落盘即禁用**（Cline 账号 `PoolEnabled=false`、key 路由表逐 key 显式 false——缺项=参与路由，清表不算禁用；WorkBuddy 凭据文件整体替换 auths 目录后 `SetPoolEnabled(false)+SaveAtomic`+`SyncToDir`），客户端 key 与代理池不在此列；导入版本仅接受 v3（2026-11-05 清理后不再兼容 v1/v2 旧备份），combos 白名单走 `comboPlatformValid`（与 validateCombo 同源，新平台一起改）。**改段名的铁律**：段名是备份文件的线上格式，按段替换语义下"文件里没这一段"合法且**不报错**——所以段名一旦漂移，旧备份文件会**静默清空**该平台配置。本项目无存量备份文件，AMDCloud 改名（amd → amdcloud，2026-10-12）**没有**保留旧键兼容；若将来确有存量文件要迁，必须同时：① 新键优先 ② 旧键兼容读（`json:"-"` + 自定义 `UnmarshalJSON`，因为 `go vet` 不允许 unexported 字段挂 json tag）③ handler 入口调归一函数 ④ 测试走**真实 handler**（只测归一函数护不住"忘了调用"，把调用去掉照样绿）。

## 6. 代理池与出口绑定

- **配置归属（2026-11-17 配置重组后）**：代理池（`proxies` / `proxyStrategy` / `proxySubURL` / `proxySubCron`）存在 `data/proxy-config.json`，入口 `getProxyPool()` / `setProxyPool()`（`proxy_pool_config.go`）——它是全局能力（6 平台共用 `pickUpstreamProxy`），**不寄居任何平台配置**；面板 JSON 键名沿用旧契约，`admin_zen.go` 的 `zenConfigPayload()` 把平台配置与代理数据合并成一个响应。代理隔离段（`proxyIsolation` / `backupProxyEnabled` / `proxyExclusions` / `proxyBindCaps`）同样在 `proxy-config.json`，走 `getProxyBindingConfig()` / `setProxyBindingConfig()`（`proxy_binding_config.go`）。**各平台走池开关已迁各自平台配置文件**（2026-11-17；`proxy-config.json` 不再有平台键）：读写走 `platformUseProxies(kind)` / `setPlatformUseProxies(kind, v)`（`platform_proxies.go` 分发），落点=该平台自己的 `<平台>-config.json`。
- **绑定表（`keyBindings`）与走池开关都跟平台走**：绑定表键是凭据明文，跟凭据池留在各自的 `<平台>-config.json`（zen 见 `zenConfigData.KeyBindings`）。搬进代理文件会让同一批明文在两处各存一份，容易写不一致。走池开关也是平台配置的一部分（2026-11-17 起，`proxy-config.json` 只剩代理域本体）。
- **新增平台的走池开关**：非 misakano 家族平台在 `platform_proxies.go` 的 `platformUseProxies` / `setPlatformUseProxies` 加分支（参照 zen/wb/trae 分发）；**misakano 家族平台走 xconfig.Store 的 UseProxies/SetUseProxies 类型化包装**（B3 收敛后不走 platform_proxies.go switch），update handler 直接调域包函数。
- **持久化文件命名**：每个平台一个 `<平台>-config.json`（`cline` / `zen` / `trae` / `other`），全局 `afree-config.json`（`global_config.go`），代理 `proxy-config.json`（`proxy_config.go`）。新平台照此加一个文件，**不要再引入点前缀文件名或把平台数据塞进别人的文件**。
- 绑定模型：per-identity 主/备双槽（前端 `egComboHTML` 渲染 `.eg-input`，`data-eg`/`data-egid`/`data-slot`），提交走 `egCommit`（暂存语义，随平台保存按钮生效）。存储与解析参照 `proxy_binding.go`。
- 出站消费：平台出站 client 按 identity 取绑定出口（参照 `workbuddyProxyFor` / zen 对应物），无绑定 → 平台默认（走池下拉决定代理/直连）。
- 隔离语义：主出口冷却/失效 → 该 identity 本轮跳过，**备不接、直连不回退**；备用代理开关关闭时备用槽只读并跟随主槽（`egApplyMainLinkage`）。绑定引用了已不存在的池出口 → 前端 ⚠ 告警标记（隔离逻辑会跳过）。
- "清空代理"端点（`proxy/clear`）：清绑定 + **全部置禁用**（一个事务语义，前后端都要绑 together）。
- 出口观测：upstream client 的 `ObserveProxy` 钩子（出口成败 → 在线率统计，纯被动展示）；X 的出站若走自建 client，记得接 `recordProxyOutcome`。
- 代理池页健康统计为纯展示，不联动路由。

## 7. 装配与生命周期（两种模式）

**key 池四件套（形态 B）**：无生命周期子系统——包内 `Get()` 惰性加载配置（sync.Once/首调加载），app 层桥接文件只做 handler + 分发接线，无 Start/Stop。故障面小，不需要"返回错误继续启动"的防护。

**vendor 子系统（形态 C，workbuddySubsystem 模式）**：
- `startWorkBuddy()`：mkdir 数据目录 → ensure config → pool restore → 参数 Set 系列 → upstream client（超时三元组 timeout/header/idle + 指纹脱敏 atomic）→ 调度器 → livecfg → usage/requestLog → panel/handler → ctx goroutine。**返回错误时调用方只记日志继续启动**，保证既有平台链路不受新平台故障影响。
- `Stop()`：cancel ctx → pool Flush/Close → 停 GC/usage/requestLog → store Close。

**两者共用**：
- `admin_data.go` delete-all：新平台的持久化数据（账号/状态/学习数据/日志）必须纳入清理清单；全局配置里的 `sessionSecret` 与运行日志保留。清理某段数据时改内存态 + `mutate*Config`，**不要 `os.Remove` 整份共享配置文件**。
- 数据落点：`kit.ResolveDataPath("x/…")`，绝不写仓库目录或原项目目录。

## 8. 出站 client 约定

- 超时三元组：`HTTP.Timeout`（短 RPC）、`HeaderTimeout`（SSE 首字节）、`IdleTimeout`，均可在平台设置热改（HeaderTimeout 经 Transport.ResponseHeaderTimeout 生效）。
- 指纹脱敏：`SanitizeFingerprints atomic.Bool` + livecfg 快照热生效。
- User-Agent/ClientVersion 等指纹字段做成 config 可改（参照 upstream client 字段族）。

## 9. key 池四件套克隆配方（形态 B：Other 实证）

纯 API key 池平台（无账号 OAuth、无上游会话态）按此克隆。历史实证三次（amd、tokenharbor 于 2026-11-15、openrouter 于 2026-11-16 删除）——克隆锚点现为 internal/other（多子平台形态，抽取单平台时去掉 platforms 数组维度）。

**四件套**（`internal/<x>/`，从 internal/other 复制后改包名）：
- `client.go`：上游调用。标准 OpenAI 兼容 chat/completions；key 选择与出口解析留在**主包**（主包持有代理池/隔离语义），本包只做"给定 key + Exit + Client 发一次请求 + 重试"。`HTTPError{Status, Body, RateLimited}` 类型化错误、`CallOpts{PinKey, Exit, Client}`。
- `config.go`：`Config{Keys, KeyRoutingEnabled, KeyBindings, MaxConcurrency, Retries, ...}`（**纯配置**）+ `Load(path)/Get()/Save()` + `ReconcileRouting(next, cur)`（新 key 默认 false）+ `RoutingEnabled(key)`（缺项=true）+ key 掩码。
- `usage.go`（2026-10-31 拆分必带）：`usageData{KeyTokens, Cool}` 包级 usage 真身 + `UsagePath`（app 层注入 `DATA_DIR/<x>-state.json`）+ `saveUsage`/`loadUsage`（含从旧 config 的一次性迁移）+ `markTokensDirty`（10s DirtyFlusher）+ `ClearUsage`/`pruneUsageLocked`。**KeyTokens/Cool 等使用痕迹不进 `<x>-config.json`**——配置文件保持"仅面板操作才变"（2026-11-01 命名铁律：`*-config.json`=配置态、`*-state.json`=状态态，新平台按此命名即自动纳入外部监测的 config-manifest 指纹清单）。
- `models.go`：目录同步与免费模型判定（cline 域已迁 internal/cline；克隆配方指新平台包的 models.go）（各平台协议不同：other 走上游 `{BaseURL}/models` 拉取 + 勾选暴露；价格门/成员表语义按平台定）。
- `pool.go`：轮转（round_robin/fill/random）、冷却、并发信号量、`RoutingEnabled` 过滤。

**2026-10-29 起克隆必须携带的不变量**（审查后固化，漏任何一条都会复现已修的缺陷）：
- **痕迹落盘 + 单锁纪律（2026-10-31 更新）**：KeyTokens/Cool 住 `usage.go` 的痕迹文件（`UsagePath`），Cooldown/Uncool 后即时 `saveUsage()`，记账打脏标记合批；**全部痕迹访问（写/惰性清理/读/展示）走 config 包 `mu`**——禁止裸读、禁止第二把锁护同一结构（会 "concurrent map iteration and map write" 直接崩进程），keyMu 只护轮转游标；`save()`/`saveUsage()` 全程持 `mu.RLock` marshal（浅拷贝后放锁再 marshal = 崩溃）。**`Load()` 必须在 `mu.Unlock()` 之后调 `loadUsage()`**——迁移内的 saveUsage 要拿 `mu.RLock`，写锁内调用自死锁（五包同构，端到端实测踩过）。
- **目录同步 fail-closed**：`catalogHTTPClient()` 逐 key 试出口（解析失败含 DISABLE_DIRECT 判否跳过），面板显式选直连（resolveExit 返回空但 ok）才直连并补 25s 超时；全部不可用返回 error 让本轮同步跳过——**绝不隐式回落裸直连**（or/trae 实证；2026-11-09 补齐 other：`FetchModels` 一直用包级 `CatalogClient` 的默认 client，装配层从不注入，是全仓唯一漏接的出网路径）。新平台自查判据：grep 本包的 `catalogHTTPClient`/`CatalogClient` 是否存在装配注入（`SetCatalogExitResolver`/`SetExitResolver`），没有就是漏接。
- **UNABLE_FORCE 兜底分支**：全冷却时 `kit.UnableForce()` 才允许冷却凭据回池（`buildCandidates(true)`），拒绝消息走 `no <platform> ... routable` 统一模板。
- **usage 记账接线**：`handle<X>Chat` 用 `takeUsedKey(resp)`（key 从响应头取）组 `usageFn := func(u){ X.RecordKeyTokens(usedKey, usageTokens(u, params)) }`；cross_endpoint 的 `platformChatCall` 签名要求返回 `(resp, usageFn, err)`，流式由 bufferedStreamCaller 以末帧记一次——漏接 = /v1/messages 与 /v1/responses 上该平台用量恒 0。

**app 桥接**（`internal/app/<x>.go`，照 other.go 的函数族）：
- `init<X>()` 装配（Load 配置 + 目录同步）+ `start<X>ModelsRefresher()` 周期刷新（init() 或 StartProxy 里启动）。
- `handle<X>Chat`：前缀剥离 → key 轮转/绑定出口解析（`egress` 语义与 zen 同：绑定的主→备，全不可用则短冷却跳过，绝不直连回退）→ 出站 → 错误分类（429 短冷却/403/配额耗尽长冷却）。
- handler 族：`handle<X>Config{,Update}`、`handle<X>Key{SetRouting,SetRoutingAll,Reorder,Delete,SetProxy,ClearProxies,Test}`、`handle<X>ModelsRefresh`、`otherCloneConfig` 式深拷贝助手（**每张 map 都拷**）。
- 接线清单：admin.go 路由段、gateway/proxy.go 分发链 `HasPrefix` 分支、reqlog 统计桶（classifyReqRoute）、gateway/combos.go 白名单+target 分支、panel/html.go 全套（见 frontend.md）、admin_data.go delete-all 清单、gateway servedModelEntries 合并。

**克隆时容易漏的**：config_test.go（随四件套一起改名）；`orBoundRoutable` 式"绑定出口可用性"过滤；面板 Test 探测的 PinKey 路径；仪表盘卡 + request-stats 桶；`/<x>/keys/reorder`（拖拽排序协议用 index 置换，见 reorderZenKeys）。

## 10. misakano 家族克隆配方（形态 C 变体：vendor 树 + 共享设施，traework/xhxwork/loomy 实证）

misakano 面板族（2026-11-30 起）与 workbuddy 形态 C 的区别在于：**家族共享设施已在 2026-12-06 抽象重构（B1/B2/B3/B4）中收敛到共享包**——新增平台不需要复制绑定存取/意志机/用量归并/handler 模式，只需要提供平台胶水与差异表条目。

**需要手写的**（按顺序）：

1. **vendored 树**：`modules/<x>2api/` 独立 module（`scripts/vendor_misakano_panels.py` 整树拷贝 + 幂等注入）+ 根门面 `afree_bridge.go`（vendor 类型别名 + 钩子注入函数）。
2. **域包 `internal/<x>/`**（唯一需要实质编码的文件是 `<x>.go`，其余是薄胶水）：
   - `<x>.go`：Start/Current/前缀翻译/SaveConfigPatch/AdminHandler/ServeChat 等装配根——意志机用 `xconfig.New[T](pathFn, legacyFn, preMigrate)`（不要手写 latch/migrate/save）；`AccountAddedHook` 落 routing=false；`ReloadXConfig` = `store.Reload()`。
   - `egress_binding.go`：构造 `exitpool.NewBindingStore(kind, reloadPerOp=true, loadFn, saveFn, globalFn)` + vendored ProxyFor/EgressRT 的 `*Auth`→id 适配（~80 行，**不要手写** map+mutex+ResolveBackupSlot+ValidateBinding——B1 后全部在 store）。loomy 形态额外有 `loomyAccountRT` 账号服务兜底（真差异保留）。
   - `egress_binding_rebind.go`：`store.Rebind/RebindMain/Pairs/Entries` 的导出包装 + `SetRealmFn` 注入（traework 有 per-凭据域，xhx/loomy nil）。(~40 行)
   - `log_observe.go`：vendored 观测钩子接线；绑定查找走 `store.Snapshot()`（不要手写 mutex+load）。(~85 行)
   - `usage_view.go`：vendor usage 后端转换 + `kit.MergeUsageRows(all, today)` 归并（~35 行；tw/xh 用 Recorder.Snapshot，loomy 用 Ledger.Range）。
   - `panel_embed.go`：go:embed panel_tab.html（13 行，每包必须持有）。
3. **app 层**：
   - `misakano_panels.go`：加一个 `misakano<X>Adapter() *misakanoPlatform` 闭包表（差异=display/idJSON/quickKeys/hasMaxOnly/listRows/exists/setEnabled/setNickname/setProxy/deleteAcct/configData/savePatch），加入 `misakanoFamily` map。27 个命名 handler 变量手动加 9 行（`var handle<X>Accounts = misakanoAccountsHandler(misakanoFamily["<x>"])` 等）。
   - `admin.go` registerAdminRoutes：11 条显式路由（audit 方向 A 需要 mux.HandleFunc 字面量；B6 护栏逐条比对）。
   - `catalog_refreshers.go`：加 Refresher 条目（`Initial:1, Interval:5min, Refresh: func() error`）。
   - `misakano_backup.go`：加 plat 描述符到 plats 切片。
   - `admin_data.go`：加到 delete-all 清单。
   - `traework_egress.go`（或同等装配文件）：`apply<X>Egress` 接管出站 + `SetRecordProxy` 注入观测钩子。
4. **gateway 层**：
   - `misakano_serve.go`：chat 分发 caller + ModelEntries（含 maxOnly 过滤如果是 traework 形态）+ MisakanoProbeModel。
   - `dispatch_table.go`：平台注册。
5. **前端**：
   - `internal/<x>/panel_nav.html` + `panel_tab.html`（凭据表骨架 + 批量按钮行 + 配置表单 data-<x>-path + 添加弹窗）。
   - `internal/panel/html.go`：拼装序加 PanelNavItem + PanelTabHTML + `MK_PLATFORMS` 表行（tbody/api/idField/summary/models/fold/proxy/showRate 八键——**这是前端唯一注册点**，渲染/启停/绑定/删除/备注/批量测试/配置读写全由 `misakano*` 函数族自动接线）。
   - `internal/panel/i18n.go`：新平台专属词条。

**共享设施自动覆盖的**（不需要写）：

| 设施 | 共享位置 | 新平台获得的能力 |
|---|---|---|
| exitpool.BindingStore | internal/exitpool/binding_store.go | 绑定存取/校验/差分改绑/ProxyForURL/EgressRT(直连哨兵+观测) |
| xconfig.Store[T] | internal/xconfig/xconfig.go | 意志文件 latch/迁移/归档钩子/落盘格式 |
| kit.MergeUsageRows | internal/kit/usage.go | 今日/累计双快照归并 |
| misakanoPlatform handler 族 | internal/app/misakano_panels.go | 11 条管理路由的 HTTP 模式（503/validation/404/200） |
| misakanoFillRow | internal/app/misakano_panels.go | 账号行用量/绑定/签到列填充 |
| saveRowsSkeleton | internal/panel/html.go | 暂存行保存骨架（计数/toast/清标/重载） |
| TestMisakanoPlatformCompleteness | internal/app/misakano_characterization_test.go | 五维度完整性护栏（路由/家族表/绑定 store/前端表行/目录刷新器） |

**容易漏的**（B6 护栏会抓）：
- admin.go 11 条路由漏一条 → TestMisakanoPlatformCompleteness fail
- misakanoFamily 表漏 entry → 编译不过（27 个 handler var 引用）
- MK_PLATFORMS 漏表行 → 前端凭据表空白（无编译错误，须浏览器验证）
- catalog_refreshers 漏条目 → 目录不自动刷新（B6 护栏 fail）
- misakano_backup 漏段 → 备份导入导出静默丢该平台

**TraeTest 模拟走查发现的 Skill 缺陷**（2026-12-06 修正）：
- backend.md 原来没有 misakano 家族克隆配方段（本节即修正）
- frontend.md 没提 MK_PLATFORMS 是前端唯一注册点（修正）
- 验证清单没提 TestMisakanoPlatformCompleteness 与 endpoint_audit.py（SKILL.md §5 修正）
- backend.md §2 "六平台" 过时（实为 8 平台）
- backend.md §6 说"在 platform_proxies.go 加分支"——B3 后 misakano 走 xconfig.Store 的 UseProxies，不走 platform_proxies.go 的 switch
