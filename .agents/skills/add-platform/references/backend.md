# 后端板块详解（internal/app + 按需 internal/<x>/）

## 0. platform.Descriptor 注册体系（2026-12-03 Phase 2 起，所有形态必经）

**新平台的单一接线点**：`internal/app/platform_registry.go` 的 `registerStaticPlatformsInto`（或 `ReconcileOtherPlatforms` 动态子平台）为每平台注册一个 `platform.Descriptor`（`internal/platform/descriptor.go`）。Descriptor 派生以下共享层能力——**漏注册 = 可路由性闸 fail-open**（`internal/platform/descriptor.go` 顶部 Descriptor 约定注释）：

| 能力 | Descriptor 字段 | 消费点 |
|---|---|---|
| 可路由性闸 | `RoutableFn` | `platform.Default.Routable(kind)` → servedModelGate |
| 目录段 | `EntriesFn` | `servedModelEntries` → /v1/models 合并 |
| 走池开关 | `UseProxiesFn` / `SetUseProxiesFn` | `gateway/platform_proxies.go`（查表实现，**不再逐平台 switch**） |
| 探测 | `ProbeFn` | 面板探测 |
| 清空数据 | `ClearKey` | admin_data.go delete-all |
| 别名白名单 | `ComboTarget: true` | combos.go `comboPlatformValid`（不再硬编码） |
| 封禁键 | `BanKeyValid` | 模型封禁 |
| 前缀保留 | `PrefixTable`（internal/platform/prefixes.go） | 前缀防抢占 |

既有 Descriptor 注册位置：`platform_registry.go` 的 `registerStaticPlatformsInto`（static）、`workbuddyDescriptor`、`zenDescriptor`、`freepiDescriptor`、`otherParentDescriptor`/`otherSlugDescriptor`（other 父子）——以符号检索，行号会漂移。

一致性护栏：`TestStaticPlatformRegistryComplete`（`platform_registry_test.go`，**want 列表硬编码 8 kind——新平台要手动加进 want**）、`TestPlatformDescriptorCapabilityCoherence`、`TestPlatformPrefixesReserved`、`TestDispatchTableCoversRegisteredPlatforms`（`dispatch_table_test.go`）。

## 1. 路由注册（internal/app/admin.go registerAdminRoutes）

新平台的 admin API 全部挂 `/admin/api/x/...`，一律 `adminCORS(auth(...))` 包裹。proxy/proxy/clear 端点额外包 `bindingWriteOnly`（ONLY_ROUTER=true 实例拒绝绑定写，见 `internal/app/admin.go`）。

既有全景（符号名检索）：

- 账号 CRUD/test：`/accounts{,/add,/delete,/test,/reset,/delete-all}`、`/accounts/proxy{,/clear}`、`/accounts/pool/enabled{,/all}`
- 平台配置：`/config{,/update}`、`/opencode/config{,/update}`、`/opencode/models{,/refresh}`（`/opencode/stats` 与 `/opencode/sessions` 已删）
- key 管理（zen）：`/opencode/keys/routing{,/all}`、`/opencode/keys/reorder`、`/opencode/keys/delete`、`/opencode/keys/proxy{,/clear}`、`/zen/keys/test`（zen 的端点有 opencode/zen 双前缀别名——历史遗留，新平台别复制；config/models 也有 /zen/ 别名）
- key 池平台（other）：19 条路由（`internal/app/admin.go` 的 other key 池路由段，以 `/admin/api/<x>/` 检索），含 `/<x>/keys/update`（添加凭据入口）、`/<x>/keys/get`（明文查询）、`/<x>/chat`（真实会话）、`/<x>/models/manual{,/delete}`、`/<x>/models/selected`——skill 此前只列 12 条，漏 6 条
- FreePI：16 条路由（admin.go registerAdminRoutes 内 freepi 段，以符号检索为准，行号会漂移），含 `keys/update`、`sticky/clear`
- misakano 三平台：各 11 条（`internal/app/admin.go` 的 misakano 路由段，以 `handleTraeworkAccounts` 等符号检索），handler = `misakanoFamily` 表泛型 handler 变量（`handleTraeworkAccounts` 等，B2 表驱动）
- WorkBuddy：10 条 app 层路由（`internal/app/proxy.go` 的 `/admin/api/workbuddy` 路由段，以符号检索）+ `/admin/workbuddy/api/*`（vendor 面板 API，`wbCall()` 消费）。app 层路由含 proxy/proxy/set/proxy/clear/enabled/account-enabled/reorder/nickname/share-optimize/account-share/wkbd/share-optimize——**不只是 enabled 一条**，绑定/启停/改名/排序/权重优化全在 app 层
- 别名：`/combos{,/create,/delete}`
- 全局：`/request-stats`、`/stats`、`/logs`、`/config/export|import`、`/data/delete-all`

WB 特例：app 层路由段与 vendor 面板 API 是**两个前缀双轨制**——新平台不要复制这个模式，统一用 `/admin/api/x/...`。

## 2. 凭据启停（PoolEnabled 口径）

- 字段：`*bool`（三态：nil=启用、true/false=显式）或 key 池的 `KeyRoutingEnabled map[string]bool`（缺项=参与）。**读侧兼容**：`accountPoolEnabled(a)`（pool.go）/ 各包 `RoutingEnabled(key)`——缺字段视为启用；**写侧默认禁**：新增路径落盘前置 false。
- 8 平台新增默认禁用的代码点（misakano 三平台经 `accountAdded` 走 xconfig.Store）：
  - Cline：`pool.go addAccount`
  - OpenCode：`zen.go` `reconcileZenKeyRouting`（新 key routingEnabled=false）
  - WorkBuddy：vendor `panel/login.go` + `panel/import.go` + `panel/apikey.go`（2026-12-03 补的第三条路径）落盘前 `a.SetPoolEnabled(false)`
  - misakano 三平台：`accountAdded(uid/name)`（经 `AccountAddedHook` 注入 vendor 池，xconfig.Store 落盘）
  - key 池四件套：包内 `func (next *Platform) ReconcileRouting(cur *Platform)`（**方法形态**，非双参函数）——整体替换时新 key 置 false、已有保持、移除清理
- 选号全路径过滤：每个可用凭据枚举函数都要过滤禁用项。**定时任务不过滤**。
- 状态透出：列表 API 返回每条凭据的启用布尔；一键启停返回实际改写数。

## 3. 网关分发（/v1，域在 internal/gateway/）

- 分发链现状（gateway/proxy.go /v1/chat/completions 与 responses.go 一致）：
  1. `shouldServeWorkBuddy(model)`——vendor realm 前缀 `wbcn:`/`wbgb:`
  2. `resolveCombo(model)` 别名改写（改写后回头再判一次 WB）
  3. **`prefixedChatHandlers` 登记表**（`gateway/dispatch_table.go`）——前缀平台 chat 分发的唯一插入点；`match`+`handle`+caller 三字段；漏登记 = 静默落 Cline 兜底（`dispatch_table.go` 文件头注释）；护栏 `TestDispatchTableCoversRegisteredPlatforms` 直接红灯。固定前缀平台另须进 `internal/platform/prefixes.go` PrefixTable
  4. **`servedModelGate`**（`gateway/proxy.go`）——三入口统一模型服务闸；`modelIsServed` 精确匹配 /v1/models 目录；新平台目录段漏进 `servedModelEntries` = 整平台 404
  5. **`normalizeModelEntry`**（`gateway/proxy.go`）——对外 7 字段契约（2026-11-28 起），所有条目过 `filterServedEntries`；`ThrottledCatalogRefresh`（`cline` 包） 闪断空窗节流
  6. `routeModel(model)`（`internal/zen/zen.go` 的 `RouteModel`）——`opcd:` 前缀 + 免费表判定 → zen / reject / cline
  7. cline 前缀 `cline:`（internal/cline `clineDisplayPrefix`）
- **前缀查表铁律**：模型缓存键 = feed 原样 ID，剥前缀后必须裸名和前缀+裸名两种键形态都查（ClineListLookupLocked）；测试覆盖两种请求形态。
- **/v1/models 合并**：各平台条目经 `servedModelEntries`（`gateway/proxy.go`）汇入，逐条过 `normalizeModelEntry` 归一 7 字段 → `filterServedEntries` 过滤 → `visibleModelEntries` 黑名单/封禁。**段内恒序**：每平台段内部必须 `sort.Slice`——`models_order_test.go` 锁死。
- **请求日志双落点**：① `internal/reqlog/logs.go` 的 `routeStats` 桶 literal（加新桶名）；② `gateway/proxy.go` 的 `classifyReqRoute` 硬编码 switch（映射模型→桶名）——**漏改 ② = 桶永不命中**。

## 4. 自定义别名（combos.go）

- `comboPlatformValid`（`gateway/combos.go`）：白名单由 **Descriptor `ComboTarget: true`** 声明（不再硬编码列表）——新平台在 Descriptor 上置 `ComboTarget: true` 即自动加入。`TestPlatformDescriptorCapabilityCoherence` 校验一致性。
- `validateCombo` 的 target 校验 switch（`gateway/combos.go`）仍手写——新平台加分支。
- Combo 结构 `{id, platform, target, useProxies, createdAt}`。

## 5. 平台设置与热应用（三种模式，按形态选）

**key 池四件套模式**（形态 B）：
- load：GET → 组装 map（keyStates 快照含 usage/cooling/routingEnabled/proxyMain/proxyBackup）。
- save：POST patch——patch struct 全指针字段，`next := 深拷贝 cur`（每张 map 都拷）→ 逐字段应用 → `ReconcileRouting` → 落盘 + 热应用。key 池无重启项。

**vendor wbConfigForm 双通道模式**（形态 C 旧代）：
- 双通道：`data-wb-path`（vendor config 路径，`wbCall('config')` 读写）+ `data-wkbd-path`（afree 侧 wkbd-config.json 增量配置，如 shareOptimize.enabled/cron，经 `api('POST','/workbuddy/wkbd/share-optimize',patch)`）。
- save 侧：先 POST wkbd 补丁，再 `wbCall('config',…,collectWorkbuddyConfig())` → 保留磁盘未提交键 + 原子落盘 + 热应用 + restartRequired。
- **misakano 家族单通道**：`data-<x>-path` + `xconfig.Store` 的 Mutate/Use（B3 收敛），无第二通道。

**备份导入导出**：新平台必须同步补 config/export 导出段与导入分支。导入护栏：一切上游身份落盘即禁用。导入版本仅接受 v4（`ConfigBackupVersion=4`，平台数据只走 `platforms.<kind>` 段，具名字段 `json:"-"`）。**改段名的铁律**：段名漂移=旧备份静默清空该平台配置。

## 6. 代理池与出口绑定

- **配置归属（2026-11-17 配置重组后）**：代理池存 `proxy-config.json`，入口 `getProxyPool()`/`setProxyPool()`。代理隔离段（`proxyIsolation`/`backupProxyEnabled`/`proxyExclusions`/`proxyBindCaps`）同文件，走 `getProxyBindingConfig()`/`setProxyBindingConfig()`。
- **走池开关**：非 misakano 平台经 `platform.Descriptor` 的 `UseProxiesFn`/`SetUseProxiesFn`（`gateway/platform_proxies.go` 查表消费，**不再逐平台 switch**——文件 :5-7 注释明言"新增平台无需改这里"）；misakano 家族走 `xconfig.Store` 的 UseProxies/SetUseProxies 类型化包装。
- **绑定表**：per-identity 主/备双槽。**misakano 三平台**：`exitpool.BindingStore`（B1 收敛）——构造 `NewBindingStore(kind, reloadPerOp=true, loadFn, saveFn, globalFn)` + SetRealmFn 注入。**wb**：手写第四副本（`workbuddy_proxy.go` WbProxyMu/WbProxyBindings，load-once latch）——app/failover_bindings.go 直访导出变量，暂留（C2 并入时收敛）。**zen**：`zenConfigData.KeyBindings`（vendor config 内嵌）。
- 出站消费：`store.ProxyForURL(id)` / `store.EgressRT(id)`（含直连哨兵+观测 RT+响应解压）。
- "清空代理"端点（`proxy/clear`）：清绑定 + 全部置禁用（事务语义）。
- 出口观测：`store.SetRecordFn(f)` 注入（app 装配点），观测 RT 自动调 `kit.DecodeResponse`（M3）。
- 代理池页健康统计为纯展示，不联动路由。

## 7. 装配与生命周期（三种模式）

**key 池四件套（形态 B）**：无生命周期子系统——包内 `Get()` 惰性加载，app 层桥接只做 handler + 分发接线。

**vendor 子系统（形态 C）**：
- Start：mkdir → ensure config → pool restore → 参数 Set → upstream client → 调度器 → panel/handler。**返回错误只记日志继续启动**。
- Stop：cancel ctx → pool Flush/Close → 停后台协程 → store Close。
- misakano 三平台经 `initMisakanoPanels()` 统一 Start（`internal/app/misakano_panels.go`），wb 单独 `startWorkBuddy()`。

**两者共用**：
- `admin_data.go` delete-all：新平台持久化数据纳入清理清单。
- 数据落点：`kit.ResolveDataPath("x/…")`。

## 8. 出站 client 约定

- 超时三元组：`HTTP.Timeout`、`HeaderTimeout`、`IdleTimeout`（热改）。
- 指纹脱敏：`SanitizeFingerprints atomic.Bool` + livecfg 快照热生效。
- User-Agent/ClientVersion 等指纹字段做成 config 可改。

## 9. key 池四件套克隆配方（形态 B：other 实证）

纯 API key 池平台（无账号 OAuth、无上游会话态）按此克隆。克隆锚点现为 internal/other（多子平台形态，抽取单平台时去掉 platforms 数组维度）。

**必须携带的文件**（internal/<x>/，从 internal/other 复制后改包名）：
- `client.go`：上游调用 + `HTTPError{Status, Body, RateLimited}` 类型化错误。key 选择在本域包 `pool.go` 的 `PickKey`。
- `config.go`：`Config` 纯配置 + `Load(path)/Get()/Save()` + `func (next *Platform) ReconcileRouting(cur *Platform)` + `RoutingEnabled(key)` + key 掩码。
- `usage.go`：痕迹文件（UsagePath app 层注入）+ `saveUsage`/`loadUsage` + `markTokensDirty`（DirtyFlusher）+ `ClearUsage`。**KeyTokens/Cool 不进 config**（命名铁律）。
- `models.go`：目录同步与免费模型判定。
- `pool.go`：轮转/冷却/并发信号量/RoutingEnabled 过滤。
- `panel_embed.go` + `panel_nav.html` + `panel_tab.html`：**前端三件（P5 拆分契约，漏带则 html.go 编译失败）**。

**必须携带的测试**（不变量的机器锁）：
- `config_load_test.go` / `config_reconcile_test.go` / `tokens_test.go`（记账落盘）/ `pool_unable_test.go`（UNABLE_FORCE 语义）/ `models_fetch_test.go`

**2026-10-29 起克隆必须携带的不变量**：

- **痕迹落盘 + 锁域纪律**：KeyTokens/Cool 住 usage.go 痕迹文件，由 **keyMu** 保护（非 config mu）。锁序 saveMu → keyMu → mu.RLock；`save()` **浅拷贝 Platforms 后放锁再 marshal**（写时复制纪律，非持锁 marshal）。轮转游标另有独立 `keyIdxMu`（`internal/other/pool.go`，以符号检索）。**Load() 在写锁外调 loadUsage()**。
- **目录同步 fail-closed**：自查判据 grep `catalogClientFor` / `SetCatalogExitResolver`（注意：`catalogHTTPClient` 已不存在）。
- **UNABLE_FORCE 兜底分支**：全冷却时 `kit.UnableForce()` 才允许冷却凭据回池。
- **usage 记账接线**：`handleChat` 用 `takeUsedKey(resp)` 组 usageFn；platformChatCall 签名 `(resp, usageFn, err)`，流式 bufferedStreamCaller 末帧记一次。

**app 桥接**（`internal/app/<x>.go`）：
- `init<X>()` 装配需要 **4 个 Set\* 注入**：`SetClientProvider`（出站工厂）、`SetCatalogExitResolver`（目录出站）、`SetProxyObserver`（代理观测）、`SetAttemptObserver`（请求观测）——**漏接 observability 是已发生过的事故**（`internal/app/other.go` 的 `initOther` 注入段注释）。加 `ReconcileOtherPlatforms()` 注册。
- chat 分发在 **`internal/gateway/<x>_serve.go`**（gateway 批迁入，非 app 层）——`handle<X>Chat` + caller 闭包 + bufferedStreamCaller 接线。
- key 管理 handler 已被 **`internal/keypool/keypool.go`**（2026-12-03 P3-1）共享——new 平台只需适配器 `internal/app/keypool_adapters.go` + 7 行委托（勿重写六端点）。
- 目录刷新收编为 **`internal/app/catalog_refreshers.go`** `platformCatalogRefreshers()` 条目（无独立 start<X>ModelsRefresher）。
- handler 族：config{,Update}、keys/update（添加凭据）、keys/get、keys/routing{,/all}、keys/reorder、keys/delete、keys/test（含 200-响应体验证 probeBodyVerdict + Test 也记账）、keys/proxy{,/clear}、chat、models manual add/delete/selected、credits/refresh（如适用）。
- 接线清单：admin.go 路由段（含 bindingWriteOnly）、**platform_registry.go Descriptor 注册**、**gateway/dispatch_table.go 登记**、gateway/combos.go target 分支、`reqlog` 的 `routeStats` 桶 literal + `classifyReqRoute`、panel/html.go 全套（PLATFORM_SPECS + KEY_TABLE + tab 片段）、admin_data.go delete-all、servedModelEntries 合并。

**克隆时容易漏的**：panel 三件（embed）；5 个不变量测试；`orBoundRoutable` 式过滤；probeBodyVerdict 200-响应体验证；Test 也记账；仪表盘卡 + request-stats 桶；keys/update（添加凭据入口）；keys/get（明文查询）；chat 端点；**platform.Descriptor 注册**。

## 10. misakano 家族克隆配方（形态 C 变体：vendor 树 + 共享设施，traework/xhxwork/loomy 实证）

misakano 面板族（2026-11-30 起）与 workbuddy 形态 C 的区别在于：**家族共享设施已在 2026-12-06 抽象重构（B1/B2/B3/B4）中收敛到共享包**——新增平台不需要复制绑定存取/意志机/用量归并/handler 模式，只需要提供平台胶水与差异表条目。

**需要手写的**（按顺序）：

1. **vendored 树**：`modules/<x>2api/` 独立 module（`scripts/vendor_misakano_panels.py` 整树拷贝 + 幂等注入）+ 根门面 `afree_bridge.go`（vendor 类型别名 + 钩子注入函数）。
2. **域包 `internal/<x>/`**（唯一需要实质编码的文件是 `<x>.go`，其余是薄胶水）：
   - `<x>.go`：Start/Current/前缀翻译/SaveConfigPatch/AdminHandler/ServeChat 等装配根——意志机用 `xconfig.New[T](pathFn, legacyFn, preMigrate)`（不要手写 latch/migrate/save）；`AccountAddedHook` 落 routing=false；`ReloadXConfig` = `store.Reload()`。
   - `egress_binding.go`：构造 `exitpool.NewBindingStore(kind, reloadPerOp=true, loadFn, saveFn, globalFn)` + vendored ProxyFor/EgressRT 的适配（~80 行，**不要手写** map+mutex+ResolveBackupSlot+ValidateBinding——B1 后全部在 store）。loomy 形态额外有 `loomyAccountRT` 账号服务兜底（真差异保留）。
   - `egress_binding_rebind.go`：`store.Rebind/RebindMain/Pairs/Entries` 的导出包装 + `SetRealmFn` 注入（traework 有 per-凭据域，xhx/loomy nil）。(~40 行)
   - `log_observe.go`：vendored 观测钩子接线；绑定查找走 `store.Snapshot()`。(~85 行)
   - `usage_view.go`：vendor usage 后端转换 + `kit.MergeUsageRows(all, today)` 归并（~35 行）。
   - `panel_embed.go`：go:embed panel_tab.html（13 行，每包必须持有）。
3. **app 层**：
   - `misakano_panels.go`：加 `misakano<X>Adapter() *misakanoPlatform` 闭包表 + `misakanoFamily` map 条目 + 9 个命名 handler 变量（`var handle<X>Accounts = misakanoAccountsHandler(misakanoFamily["<x>"])` 等）。
   - `admin.go` registerAdminRoutes：11 条显式路由。
   - `catalog_refreshers.go`：加 Refresher 条目。
   - `misakano_backup.go`：加 plat 描述符。
   - `admin_data.go`：加到 delete-all 清单。
   - `traework_egress.go`（或同等装配文件）：`apply<X>Egress` 接管出站 + `SetRecordProxy` 注入观测钩子。
4. **gateway 层**：
   - `misakano_serve.go`：chat 分发 caller + ModelEntries + MisakanoProbeModel。
   - `dispatch_table.go`：平台注册。
5. **前端**：
   - `internal/<x>/panel_nav.html` + `panel_tab.html`。
   - `internal/panel/html.go`：拼装序 + `MK_PLATFORMS` 表行（tbody/api/idField/summary/models/fold/proxy/showRate 八键——**前端唯一注册点**）。
   - `internal/panel/i18n.go`：新平台专属词条。

**共享设施自动覆盖的**（不需要写）：

| 设施 | 共享位置 | 新平台获得的能力 |
|---|---|---|
| exitpool.BindingStore | internal/exitpool/binding_store.go | 绑定存取/校验/差分改绑/ProxyForURL/EgressRT(直连哨兵+观测) |
| xconfig.Store[T] | internal/xconfig/xconfig.go | 意志文件 latch/迁移/归档钩子/落盘格式 |
| kit.MergeUsageRows | internal/kit/usage.go | 今日/累计双快照归并 |
| misakanoPlatform handler 族 | internal/app/misakano_panels.go | 11 条管理路由的 HTTP 模式 |
| misakanoFillRow | internal/app/misakano_panels.go | 账号行用量/绑定/签到列填充 |
| saveRowsSkeleton | internal/panel/html.go | 暂存行保存骨架 |
| TestMisakanoPlatformCompleteness | internal/app/misakano_characterization_test.go | 五维度完整性护栏 |

**此表仅对 misakano 家族成立**——wb 形态（旧代）仍手写第四副本（WbProxyBindings load-once latch）且未迁 xconfig.Store（C2 并入时收敛）。

**容易漏的**（B6 护栏会抓）：
- admin.go 11 条路由漏一条 → TestMisakanoPlatformCompleteness fail
- misakanoFamily 表漏 entry → 编译不过（27 个 handler var 引用）
- MK_PLATFORMS 漏表行 → 前端凭据表空白（无编译错误，须浏览器验证）
- catalog_refreshers 漏条目 → 目录不自动刷新（B6 护栏 fail）
- misakano_backup 漏段 → 备份导入导出静默丢该平台

**TraeTest 模拟走查发现的 Skill 缺陷**（2026-12-06 修正）：
- backend.md 原来没有 misakano 家族克隆配方段（本节即修正）
- frontend.md 没提 MK_PLATFORMS 是前端唯一注册点（修正）
- §2 计数以现行 8 平台为准（2026-12-12 文档审计订正）
- backend.md §6 说"在 platform_proxies.go 加分支"——B3 后 misakano 走 xconfig.Store 的 UseProxies，且 platform_proxies.go 本身已改为查表实现（`gateway/platform_proxies.go` 文件头注释）

## 11. zen 形态配方（形态 A：app 层桥接面 + Host 注入）

zen 是形态 A 的唯一实证。与形态 B/C 的本质差异：**域包不 import app，通过 `zen.Host`（`internal/zen/host.go`，32 个钩子字段）依赖倒置获取池状态/combo/日志槽位**；zen.go 无 Start/Current（那是 misakano 形态的装配根模式），装配走包级 var + `zen_bridge.go init()` 注入。

**需要手写的**：
1. **域包** `internal/<x>/`：核心逻辑 + `Host` 注入点集合（参照 zen/host.go）+ `zen_config_file.go` 单文件配置（`MutateZenConfigFile`）+ panel 三件（panel_embed.go/panel_nav.html/panel_tab.html）+ `zen_config_file.go` + usage/session/endpoint/gate_tools/compact 等按需。
2. **app 层**：`<x>_bridge.go`（类型/函数别名 + `init()` Host 注入）+ `<x>_admin.go`（手写 handler——形态 A 无 misakanoFamily 表，纯手写）+ admin.go 路由段。
3. **gateway 层**：分发链 `HasPrefix` 插入 + `classifyReqRoute` 桶映射。
4. **platform_registry.go**：Descriptor 注册。
5. **前端**：panel 三件 + PLATFORM_SPECS/KEY_TABLE 表行。

**Host 注入机制**：域包定义 `Host` struct（如 zen/host.go）收集全部外部依赖（池状态/combo/日志/缓存/出口/探测），app 层在 init() 时逐字段注入（`internal/app/zen_bridge.go` 的 `zen.Host.` 注入段，共 32 个字段）。这是形态 A 的核心——域包不 import app 但通过 Host 间接消费 app 能力。

**容易漏的**：Host 注入面（32 个字段漏一个 = 对应能力静默失效）；`servedModelGate`/`normalizeModelEntry`/`classifyReqRoute` 三个网关层接线点；PLATFORM_SPECS/KEY_TABLE 两张前端注册表；备份段；delete-all 清单。
