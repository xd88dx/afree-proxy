# 平台归一化规划书（2026-12-03）

> 目标：新增一个平台、或修改所有平台共有的行为时，只改**一处**且不会漏；每阶段可独立验证、可回滚、第三方可复跑。
> 纪律：**准确性 > 迎合 / 证据 > 猜测 / 验证 > 假设 / 根因 > 表象**。任何"看起来应该没问题"的结论都必须落到可执行的验证上。

---

## 0. 验收总则（适用于每一阶段）

每个阶段完成必须同时满足：

| 编号 | 判据 | 命令 |
|---|---|---|
| V1 | 编译 | `go build ./...` |
| V2 | 静态检查 | `go vet ./...` |
| V3 | 主仓测试 | `go test ./... -count=1` |
| V4 | vendor 四 module 测试 | `GOALL='./... github.com/misakano7545/workbuddy2api-panel/... github.com/misakano7545/xiaohuanxiong2api-panel/... github.com/misakano7545/loomy2api-panel/... traework2api/...'; go test $GOALL -count=1` |
| V5 | 端点闭合 | `python scripts/endpoint_audit.py` 退出码 0 |
| V6 | i18n 双向 | `python scripts/i18n_audit.py` 与 `python scripts/i18n_reverse_audit.py` 退出码 0 |
| V7 | 面板 JS 语法 | `go test ./internal/panel -run TestPanelJSSyntax`（node 缺失时 skip 需在报告中注明） |
| V8 | 本阶段新增的结构不变量测试 | 见各阶段「验证」节 |
| V9 | 行为等价证据 | 见各阶段「等价性证明」节，禁止"重构不改行为"的口头断言 |

**禁止事项**：
- 不允许用"测试通过"代替"行为等价"证明；重构必须给出前后对照（同一输入 → 同一输出）。
- 不允许在一次提交里同时改结构和行为；结构重构阶段行为必须逐字节等价，行为修复单独提交。
- 不允许保留"暂时没接线的抽象"（死配置/死代码判据，PROJECT.md §7）。

---

## 1. 现状盘点（2026-12-03 审计结论，带证据）

### 1.1 已完成（前序提交）

| 提交 | 内容 |
|---|---|
| `fccc76c` | 三平台目录自动刷新、备份运行态、loomy 冷缓存 session |
| `eb9c96b` | 平台注册补齐、平台键单一来源、删除/清空一致性、other 嵌套 state 合并 |
| `1cc4e69` | `internal/catalog.Refresher` 统一刷新调度、`platform.Catalog`、WB 默认禁用补两条路径 |
| `56be8f1` | `platform.Descriptor` + `PLATFORM_SPECS` 单一来源、可路由性 fail-closed |
| `3bc513e` | cline 面板目录 snake_case、WB 刷新失效 `/v1/models` 缓存 |
| `0cb49fd` | 前端共享单元格 `credBindCell/credRoutingCell/credCooldownCell` |

### 1.2 剩余缺口（本规划要解决）

| 编号 | 缺口 | 证据（file:line，HEAD=0cb49fd） | 风险 |
|---|---|---|---|
| G1 | 账号/凭据 CRUD 三套近似实现 | `internal/app/admin_zen.go`、`internal/app/other.go`、`internal/app/freepi.go` 各有一组 list/routing/routing-all/update/delete/proxy 端点，请求体与语义高度同构 | 新增平台漏端点；删除清理不一致（已修一轮仍靠人眼） |
| G2 | 六张凭据表仍是 6 个渲染函数 | `renderWorkbuddyAccounts`(2428) / `loadAccounts`(3579) / `renderOcKeyStates`(6069) / `renderOtherKeys`(7730) / `renderMisakanoKeys`(8236) / `renderFreepiKeys`(9097) | 列增删要改 6 处；表头/单元格易错位（已有先例） |
| G3 | 备份段形态每平台具名 | `internal/backup/backup.go` ConfigBackup 逐平台字段；`backup_handlers.go` 逐段 if | 新增平台漏导出/漏导入即静默丢数据 |
| G4 | 删全部数据逐平台显式调用 | `internal/app/admin_data.go:36-56` | 新增平台漏清理即"删了没删干净" |
| G5 | 分发链硬编码顺序 | `gateway/proxy.go` chat 链、`cross_endpoint.go` caller 链、`responses.go` | 顺序语义分散；新增平台要逐处决定插入点 |
| G6 | 前端平台页签/弹窗仍按平台写 | 各平台 `panel_tab.html` + 弹窗 JS | 平台专属，允许保留；但共享部分（列表/绑定/路由列）应复用 |

---

## 2. 阶段划分与顺序

原则：**先低风险、可机器验证的结构收口；后涉及持久化格式与主路径的改造。**
每阶段一个提交，独立可回滚。

| 阶段 | 内容 | 风险 | 依赖 |
|---|---|---|---|
| P3-1 | `internal/keypool` 共享包：key 池平台的账号行结构 + 五个端点 + 删除清理 | 低（纯重构，行为等价） | 无 |
| P3-2 | 前端 `renderAccountTable(spec)`：六张表统一渲染器 | 中（UI 行为等价需逐列核对） | 无 |
| P4-1 | `ConfigBackup` 平台段泛化（`platforms: map[string]RawMessage`）+ 适配器解释 | 中高（持久化格式） | P3-1 |
| P4-2 | 删全部数据 `Clearer` 驱动（保留顺序约束） | 中 | P4-1 |
| P4-3 | 分发链顺序表化（`platform.Default.Slice()` 的显式 Priority） | 高（主路径） | P3-1 |

---

## 3. P3-1：`internal/keypool` 共享包

### 3.1 目标

把 zen / other / freepi 三个 key 池平台的「账号行 + 五组管理端点 + 删除清理」收敛成一份实现；三平台各自只保留**业务差异**（配置来源、凭据校验、目录获取）。

### 3.2 范围（精确到函数）

新增 `internal/keypool`：

```go
// KeyRow 面板账号行的统一形状（三平台共用）
type KeyRow struct {
    Index    int
    KeyMask  string
    Nickname string
    Routing  bool
    Cooling  bool
    CooldownUntil time.Time
    TokensToday, TokensTotal int64
    LastUsed time.Time
    ProxyMain, ProxyBackup string
    // 平台扩展位（不参与通用渲染）
    Extra map[string]any
}

// Store key 池的读写接口（各平台适配器实现）
type Store interface {
    Keys() []string
    RoutingEnabled(key string) bool
    SetRouting(key string, on bool)
    SetRoutingAll(on bool) int
    Bindings() map[string]Binding
    SetBinding(key string, main, backup string) error
    Nicknames() map[string]string
    SetNickname(key, nick string)
    RemoveKey(index int) error   // 必须一并清 routing/binding/nickname
    Reload()                     // 落盘
}
```

### 3.3 实施步骤

1. 新建包与接口（无调用方，编译通过即可）。
2. 为 zen 实现 `Store`；在 `internal/app/admin_zen.go` 把五个 handler 改成薄壳调用 `keypool` 的通用实现；**行为必须逐字节等价**。
3. 同样迁移 other（注意 `slug` 维度：`Store` 需要按 slug 定位，用 `keypool.Scoped` 包装）。
4. 同样迁移 freepi。
5. 删除三处重复代码；确认无死代码。

### 3.4 等价性证明（V9）

对每个平台，用**同一份假数据**分别跑「旧 handler」与「新 handler」，比对：

- HTTP 状态码
- 响应 JSON（键序无关，值逐字段）
- 落盘后的配置文件内容（去掉时间戳字段）

实现方式：表驱动测试 `internal/app/keypool_equivalence_test.go`，每个端点一条用例，覆盖成功/参数缺失/索引越界/未知 key 四类输入。

**第三方复跑命令**：
```bash
go test ./internal/app -run TestKeypoolEquivalence -count=1 -v
```

### 3.5 验收

V1–V9 全绿，且：
- `grep -c "func handleZenKey\|func handleOtherKey\|func handleFreepiKey" internal/app` 的重复端点实现数下降 ≥ 50%（记录前后数字）；
- 三平台的删除清理字段集合一致（测试断言 routing/binding/nickname 三项都被清）。

### 3.6 回滚

单提交 `git revert` 即恢复，无持久化格式变化。

---

## 4. P3-2：前端 `renderAccountTable(spec)`

### 4.1 目标

六张账号表（cline/zen/wb/traework/xhxwork/loomy/freepi/other）共用一套「列定义 + 渲染器」；平台差异用 spec 声明，不再复制粘贴行模板。

### 4.2 设计

```js
// 列定义（按需启用）
const COLUMN = {
  index:      { head: () => '#',                     cell: (r) => ... },
  account:    { head: () => T('Account'),            cell: (r) => ... },
  status:     { head: () => T('Status'),             cell: (r) => ... },
  credits:    { head: () => T('Credits'),            cell: (r) => ... },
  tokens:     { head: () => T('Today/Total tokens'), cell: (r) => keyTokensCell(r) },
  lastUsed:   { head: () => T('Last used'),          cell: (r) => keyLastUsedCell(r) },
  binding:    { head: () => T('Proxy binding'),      cell: (r) => credBindCell(...).html },
  actions:    { head: () => T('Actions'),            cell: (r) => ... },
  routing:    { head: () => T('gateway_switch'),     cell: (r) => credRoutingCell(...) },
  master:     { head: () => T('account_switch'),     cell: (r) => ... },
};

// 每个平台一张表：列顺序 + 行数据适配 + 事件绑定
const ACCOUNT_TABLE_SPECS = {
  cline:     { tbody: '#accountTableBody', columns: ['index','account','status','tokens','lastUsed','binding','actions','routing'], ... },
  zen:       { tbody: '#ocKeysBody',       columns: [...], ... },
  wb:        { tbody: '#wbAccountsBody',   columns: [...], ... },
  traework:  { tbody: '#traeworkAccountsBody', columns: [...], ... },
  xhxwork:   { ... },
  loomy:     { ... },
  freepi:    { tbody: '#freepiKeysBody',   columns: [...], ... },
  other:     { tbody: '#otherKeysBody',    columns: [...], ... },
};
```

### 4.3 实施步骤（逐平台，避免一次大爆）

1. 建立 `COLUMN` + `renderAccountTable`，先只用于 **other**（列最少，8 列）。
2. 用浏览器/静态断言核对 other 表格 DOM 与改造前一致（列数、列序、类名、data-* 属性）。
3. 迁移 freepi（11 列，含额度/权重/活跃会话三个专属列 → 用 `extraColumns` 声明）。
4. 迁移 zen、cline、wb、misakano 三平台。
5. 表头由 `columns` 派生（消除 `renderMisakanoHead` 这类手工表头与单元格不同源的问题）。

### 4.4 等价性证明（V9）

对每个平台，保存改造前后的**渲染产物 HTML 快照**（用固定假数据 + 固定 i18n 语言），逐字节比对（允许属性顺序无关的归一化）。

实现方式：
- 新增 `internal/panel/testdata/table_<platform>_before.html` / `_after.html`（由一次性脚本生成，入库作为回归基线）。
- 测试 `internal/panel/panel_table_test.go` 调用渲染函数比对。

**第三方复跑**：`go test ./internal/panel -run TestAccountTableSnapshots -count=1`

### 4.5 验收

- V1–V9 全绿；
- 六张表的行模板重复代码消失（用 `grep -c "nick-cell"` 等特征串记录前后次数，下降 ≥ 70%）；
- 列数/列序与现有面板一致（人工在浏览器核对一次，记录截图或 DOM dump）。

### 4.6 风险与缓解

- 风险：事件委托属性（`data-zr`/`data-otr`/`data-fr`/`data-mk`）各自不同 → spec 里显式声明 `routingAttr`、`deleteAttr`，并在快照测试中断言。
- 风险：`markRowDirty` 的 key 依赖 tbody → spec 里声明 `dirtyKey`。

---

## 5. P4-1：`ConfigBackup` 平台段泛化

### 5.1 目标

备份结构从「每平台一组具名字段」改为「平台键 → 原始段 + 适配器解释」，新增平台只实现适配器，不再改 `ConfigBackup` 结构体与导入分发。

### 5.2 兼容策略（关键）

**必须向后兼容旧备份文件**（用户手里有历史导出）。方案：

- v4 结构新增 `platforms: map[string]json.RawMessage`；
- 导入时：若 `version <= 3`，走现有具名字段路径（保留旧代码一个版本周期）；若 `version == 4`，走适配器路径；
- 导出默认 v4，并同时写旧具名字段（双写）以便降级。

### 5.3 实施步骤

1. 定义 `backup.PlatformSegment` 与 `platform.BackupAdapter` 接口。
2. 为 8 个平台各实现 `Export()/Import(seg, opts)`，**内部直接调用现有函数**（不改语义）。
3. 导出双写；导入双读（按 version 分支）。
4. 新增往返测试：导出 → 清空 → 导入 → 逐字段比对。

### 5.4 等价性证明（V9）

- 用当前生产的真实备份文件（脱敏）做导入，比对内存态与文件态（`data/` 下各 json）；
- 往返测试覆盖 8 平台 × {KeepEnabled 开, 关} × {导入统计 开, 关}。

**第三方复跑**：`go test ./internal/app -run TestBackupRoundTripAllPlatforms -count=1`

### 5.5 验收

- 旧版备份（v3）导入结果与新代码导入结果一致（同一份文件两次导入，内存态哈希相同）；
- 新增平台时 `backup_handlers.go` 无需修改（用第 9 个假平台适配器验证：注册后自动出现在导出/导入）。

---

## 6. P4-2：删全部数据 `Clearer` 驱动

### 6.1 目标

`handleAdminDeleteAllData` 从「逐平台硬编码调用」改为「遍历注册表调用 `ClearData()`」，同时**保留顺序约束**（先停池再删盘再重启）。

### 6.2 顺序约束（必须保留，不得简化）

| 顺序 | 原因 |
|---|---|
| 1. 停引擎（Stop） | 池 flusher / usage 会把刚删的文件写回 |
| 2. 删盘（auths/state/usage/xconfig bindings） | — |
| 3. 重启引擎（Start）+ 重挂出口 | 新池按空状态重建 |
| 4. 清内存路由缓存 | 防后续 SetRouting* 回写旧表 |

### 6.3 实施步骤

1. `platform.Descriptor` 增加 `ClearData() int`（已有接口位）。
2. 各平台把现有 `clear*ForDataDelete` 函数挂到描述符。
3. `admin_data.go` 改为遍历 `platformRegistry.Slice()`，但**分两趟**：先全部 Stop，再全部删盘，再全部 Start（保持现有语义）。
4. 保留特殊平台（zen sessions/endpoints、combos、toolRename、请求日志）的显式调用，它们不是"平台凭据"。

### 6.4 等价性证明（V9）

在临时 DATA_DIR 里构造 8 平台数据 → 调用删除 → 断言：
- 所有 `auths/*.json` 为空
- 所有 `state.json`/`usage.jsonl` 被删
- 所有 `*-config.json` 的 routing/bindings 段为空，但 useProxies/maxOnly 保留
- 引擎重启后 `RoutableCount()==0`

**第三方复跑**：`go test ./internal/app -run TestDeleteAllDataCoversEveryPlatform -count=1`

### 6.5 验收

新增一个假平台（仅测试用，注册后 `ClearData` 计数）验证：不改 `admin_data.go` 也能被清理。

---

## 7. P4-3：分发链顺序表化

### 7.1 目标

`/v1/chat/completions`、`/v1/messages`、`/v1/responses` 的平台匹配顺序由注册表声明的 `Priority` 决定，而不是三处 if 链。

### 7.2 前置条件（不满足则不做）

- 必须先证明三处链的**现有顺序**在功能上等价（前缀互斥，顺序不影响结果）——用测试证明，而不是假设。
- 若存在顺序敏感场景（例如裸名同时匹配 Cline 与 zen），必须在描述符里显式声明优先级并加注释。

### 7.3 实施步骤

1. 写测试枚举所有平台前缀，断言「按当前链顺序匹配」与「按 Priority 匹配」结果一致。
2. 不一致项逐个分析，写入描述符 Priority。
3. 改分发为 `for _, p := range registry.Slice()`。
4. 保留方言能力差异（wb 有原生 anthropic/responses；zen 有原生 responses）——这些是能力位，不是顺序问题。

### 7.4 验收

V1–V9 + 分发等价测试；另外用本机容器做一次真实请求冒烟（各平台 1 条）。

---

## 8. 每阶段交付物清单

每个阶段提交必须包含：

1. 代码改动（结构 + 必要测试）
2. `PROJECT.md` §11 状态表更新（已做/待做）
3. 若涉及 vendor 树：`MERGE.md` 追加记录 + vendor 脚本锚点
4. 提交信息里写明：**改了什么 / 为什么 / 怎么验证 / 行为是否等价**

---

## 9. 第三方可测试性要求

| 要求 | 落地 |
|---|---|
| 不依赖外网 | 所有新增测试用假上游 / `httptest`；真实请求冒烟单独标注为"需容器" |
| 不依赖 node | `TestPanelJSSyntax` 在 node 缺失时 `t.Skip` 并打印原因 |
| 不依赖私有数据 | 测试数据全部在 `t.TempDir()` 内构造 |
| 可单点复跑 | 每个不变量一个具名测试函数，`-run` 可精确执行 |
| 失败信息可定位 | 断言消息包含"期望/实际/字段名"，不用裸 `t.Fatal` |

---

## 10. 进度跟踪

| 阶段 | 状态 | 提交 |
|---|---|---|
| P3-1 keypool | 已完成（5 端点；update/reorder/get/test 保留平台差异） | 见文末 |
| P3-2 renderAccountTable | 已完成（行装配统一；列仍按平台声明） | 见文末 |
| P4-1 备份段泛化 | 已完成（v4：平台数据只走 `platforms` 段，具名字段 json:"-"） | 见文末 |
| P4-2 Clearer | 已完成（注册表驱动；顺序约束留在各 clear* 内） | 见 §6.6 |
| P4-3 分发链 | 未开始（前置等价测试待做；见 §7.5） | — |

> 本文档只追加不删改；每阶段完成后在该表填提交哈希，并在对应章节补「实际遇到的问题与偏差」。

### P3-1 实施记录（2026-12-03）

- **实际范围**：routing / routing-all / proxy / proxy-clear / delete 五个端点
  统一到 `internal/keypool`；update（整表替换含凭证校验）、reorder、get、
  test 保留平台实现——它们的请求体与副作用差异大，强行统一会把业务差异
  塞进 if。
- **偏差**：原计划 Store 接口按“配置读写”抽象；实际改为 `Pool.Mutate`
  （深拷贝→Mutator→原子替换），因为三平台的落盘函数（setZenConfig /
  otherReplacePlatform / freepi.Set）与锁语义各不相同，按操作抽象更贴近
  既有实现。
- **保留的既有差异**（等价性测试已锁定）：zen 的 proxy-clear 返回 Message，
  other/freepi 返回 Data.cleared；zen 路由开关拒绝空 key，other/freepi 不拒。
- **死代码**：迁移后删除 `withoutKey`、`zen.SetZenKeyRoutingEnabled`、
  `zen.SetAllZenKeysRoutingEnabled` 及 app 层两个未用 bridge 包装。
- **验证**：`go test ./internal/app -run TestKeypoolHandlers -count=1 -v`
  （三平台 × 成功/越界/坏 JSON/未知子平台）。

### 4.1 实施记录（2026-12-03）

实际落点是最小行装配器，而非整表 spec：

- `renderAccountTable(tbody, columns, rows)`：`columns` 每项
  `{cls, render(row, index)}` 只负责拼 `<td>`；行级属性（`tr-dirty`、
  `td-cls`、`data-key` 等）统一由 `rowAttrs(row)` 回调给出。空表行 colspan
  由 `columns.length` 派生。
- 迁移六张表：other（8 列）、freepi（11 列）、zen（9 列）、cline（8 列）、
  WB（11 列）、misakano 三平台（10 列）。各表表头仍为静态 HTML（与列一一对应），
  普通行只给 `cells`，受代理池约束的行给 `render` 覆盖池列。
- 修正两处历史缺陷：① cline `accounts.forEach` 从不触发空分支，空表渲染为
  空白且表头下拉箭头不恢复 —— 改为按行数组装并调用统一空态；② WB 空态
  colspan 硬编码 10，实际 11 列导致错位。
- 守卫测试：`TestAccountTableRendererUnified`（colspan 派生、7 个调用点）、
  `TestSharedCredentialCellsUsed`（六表共用 EG/代理池单元格）、
  `TestPanelJSSyntax`。
- 等价性验收：同一份数据副本分别启动改造前/后二进制（3461/3460），
  逐表比对 `tbody.innerHTML`（仅归一化上游实时百分比与分钟级时间戳），
  八张表全部一致；`thead` 与首行列数逐一相等。

### 5.6 实施记录（2026-12-03）

**落地形态（2026-12-03 用户定：不做旧版本兼容）**：按 v4 实施，但不做
§5.2 的双写/双读。版本升到 4 且只接受 4，平台数据在备份文件里**只**出现在
`platforms.<kind>` 段；`ConfigBackup` 上的具名字段全部改标 `json:"-"`，
只作内存表示（导入时由 `DecodePlatforms` 从段写回，后续导入逻辑一行未改）。
旧文件没有 `platforms` 段，若放行会被解析成空备份并静默什么都不导入，因此
版本闸必须拒绝而不是"尽力兼容"。

实现：`internal/backup/platforms.go` 一张 codec 表（kind → 段结构 +
Encode/Decode），`EncodePlatforms`/`DecodePlatforms` 按表遍历。新增平台 =
加一条 codec，导出/导入分发都不需要改。

配套两道防线：

1. `TestBackupWiringCoversRegisteredPlatforms`（`internal/app/backup_wiring_test.go`）
   —— 注册表 ↔ codec 双向校验：每个注册平台必须有 codec、codec 不指向未注册
   平台、段结构非空、带数据时确实写出键。新增平台漏 codec 即 CI 红灯。
2. `TestBackupRoundTripAllPlatforms`（`internal/app/backup_roundtrip_test.go`）
   —— 导出 → 清空 → 导入 → 逐平台逐字段比对，覆盖
   4 个 key 池平台 × KeepEnabled{开,关} × ImportState{开,关}。
3. `TestPlatformsRoundTrip` / `TestBackupJSONOnlyPlatforms` /
   `TestPlatformsDecodeIsSoleSource`（`internal/app/backup_platforms_test.go`）
   —— 编码解码无损往返；导出文件里禁止出现任何旧顶层键与 `state.<平台>`；
   解码只认 `platforms`，文件里残留的具名字段一律不读。

**未覆盖**：wb 与 misakano 三平台的往返仍靠各自专门测试
（`TestConfigBackupWorkbuddyProxies` / `TestMisakanoStateSnapshot`）与导出段
存在性校验，未纳入同一张表——它们的落盘路径要经过 vendor 引擎 Stop/Start，
放进同一用例会把"备份逻辑"与"引擎生命周期"耦合，失败时难以定位。若后续要
统一，应先把引擎 Stop/Start 抽成测试替身，而不是在备份测试里做真启停。

**第三方复跑**：
```bash
go test ./internal/app -run 'TestBackupWiringCoversRegisteredPlatforms|TestBackupRoundTripAllPlatforms' -count=1 -v
```

### 6.6 实施记录（2026-12-03）

**落地形态**：`Clearer` 表驱动已实施。

- `platform.Descriptor` 的 `ClearFn` 由各平台描述符挂载（cline/zen/other/
  freepi/wb/misakano×3）；新增 `ClearDataKey()` 供响应字段名使用。
- `handleAdminDeleteAllData` 改为 `clearAllPlatformDataForDelete()` 遍历
  `platformRegistry.Slice()`（跳过 `other:<slug>` 子平台，其数据归父键
  `other`），响应字段由各平台 `ClearKey` 决定，形状与改造前一致。
- 非平台凭据类数据仍显式调用：zen sessions/endpoints、代理池、combos、
  cline 流式学习、toolRename、请求日志。

**顺序约束原样保留**（未拆两趟）：每个 `clear*ForDataDelete` 内部完成
1) 停引擎（misakano Stop / wb SyncToDir(nil)）→ 2) 删盘（auths、state.json、
usage.jsonl、xconfig 的 routing+bindings）→ 3) 重启 + `applyPlatformEgress()`
→ 4) 内存路由缓存清零。规划书 §6.3 的"分两趟"没有实施：现状是每平台一体
完成，拆开需要为 wb（vendor 池无 Stop）单开例外，且要重写一条已在生产验证
的顺序语义，收益仅为"少写一行"。

**等价性证明**：
- `TestDeleteAllDataCoversEveryPlatform`：每个注册平台必须实现
  `platform.Clearer` 且 `ClearDataKey` 非空；空态实跑一次删除，断言每个
  平台的计数字段都出现在响应里。
- `TestDeleteAllDataDrivesNewPlatform`：注册一个仅测试用的假平台
  （`fakeplat` + `ClearFn`），**不改 admin_data.go**，断言它被调用一次且
  计数出现在响应里——这是"表驱动"的直接证据。

**第三方复跑**：
```bash
go test ./internal/app -run 'TestDeleteAllData' -count=1 -v
```

## 7. P4-3：分发链顺序表化

### 7.1 目标

`/v1/chat/completions`、`/v1/messages`、`/v1/responses` 的平台匹配顺序由注册表声明的 `Priority` 决定，而不是三处 if 链。

### 7.2 前置条件（不满足则不做）

- 必须先证明三处链的**现有顺序**在功能上等价（前缀互斥，顺序不影响结果）——用测试证明，而不是假设。
- 若存在顺序敏感场景（例如裸名同时匹配 Cline 与 zen），必须在描述符里显式声明优先级并加注释。

### 7.3 实施步骤

1. 写测试枚举所有平台前缀，断言「按当前链顺序匹配」与「按 Priority 匹配」结果一致。
2. 不一致项逐个分析，写入描述符 Priority。
3. 改分发为 `for _, p := range registry.Slice()`。
4. 保留方言能力差异（wb 有原生 anthropic/responses；zen 有原生 responses）——这些是能力位，不是顺序问题。

### 7.4 验收

V1–V9 + 分发等价测试；另外用本机容器做一次真实请求冒烟（各平台 1 条）。

---

## 8. 每阶段交付物清单

每个阶段提交必须包含：

1. 代码改动（结构 + 必要测试）
2. `PROJECT.md` §11 状态表更新（已做/待做）
3. 若涉及 vendor 树：`MERGE.md` 追加记录 + vendor 脚本锚点
4. 提交信息里写明：**改了什么 / 为什么 / 怎么验证 / 行为是否等价**

---

## 9. 第三方可测试性要求

| 要求 | 落地 |
|---|---|
| 不依赖外网 | 所有新增测试用假上游 / `httptest`；真实请求冒烟单独标注为"需容器" |
| 不依赖 node | `TestPanelJSSyntax` 在 node 缺失时 `t.Skip` 并打印原因 |
| 不依赖私有数据 | 测试数据全部在 `t.TempDir()` 内构造 |
| 可单点复跑 | 每个不变量一个具名测试函数，`-run` 可精确执行 |
| 失败信息可定位 | 断言消息包含"期望/实际/字段名"，不用裸 `t.Fatal` |

---

## 10. 进度跟踪

| 阶段 | 状态 | 提交 |
|---|---|---|
| P3-1 keypool | 已完成（5 端点；update/reorder/get/test 保留平台差异） | 见文末 |
| P3-2 renderAccountTable | 已完成（行装配统一；列仍按平台声明） | 见文末 |
| P4-1 备份段泛化 | 已完成（v4：平台数据只走 `platforms` 段，具名字段 json:"-"） | 见文末 |
| P4-2 Clearer | 已完成（注册表驱动；顺序约束留在各 clear* 内） | 见 §6.6 |
| P4-3 分发链 | 未开始（前置等价测试待做；见 §7.5） | — |

> 本文档只追加不删改；每阶段完成后在该表填提交哈希，并在对应章节补「实际遇到的问题与偏差」。

### P3-1 实施记录（2026-12-03）

- **实际范围**：routing / routing-all / proxy / proxy-clear / delete 五个端点
  统一到 `internal/keypool`；update（整表替换含凭证校验）、reorder、get、
  test 保留平台实现——它们的请求体与副作用差异大，强行统一会把业务差异
  塞进 if。
- **偏差**：原计划 Store 接口按“配置读写”抽象；实际改为 `Pool.Mutate`
  （深拷贝→Mutator→原子替换），因为三平台的落盘函数（setZenConfig /
  otherReplacePlatform / freepi.Set）与锁语义各不相同，按操作抽象更贴近
  既有实现。
- **保留的既有差异**（等价性测试已锁定）：zen 的 proxy-clear 返回 Message，
  other/freepi 返回 Data.cleared；zen 路由开关拒绝空 key，other/freepi 不拒。
- **死代码**：迁移后删除 `withoutKey`、`zen.SetZenKeyRoutingEnabled`、
  `zen.SetAllZenKeysRoutingEnabled` 及 app 层两个未用 bridge 包装。
- **验证**：`go test ./internal/app -run TestKeypoolHandlers -count=1 -v`
  （三平台 × 成功/越界/坏 JSON/未知子平台）。

### 4.1 实施记录（2026-12-03）

实际落点是最小行装配器，而非整表 spec：

- `renderAccountTable(tbody, columns, rows)`：`columns` 每项
  `{cls, render(row, index)}` 只负责拼 `<td>`；行级属性（`tr-dirty`、
  `td-cls`、`data-key` 等）统一由 `rowAttrs(row)` 回调给出。空表行 colspan
  由 `columns.length` 派生。
- 迁移六张表：other（8 列）、freepi（11 列）、zen（9 列）、cline（8 列）、
  WB（11 列）、misakano 三平台（10 列）。各表表头仍为静态 HTML（与列一一对应），
  普通行只给 `cells`，受代理池约束的行给 `render` 覆盖池列。
- 修正两处历史缺陷：① cline `accounts.forEach` 从不触发空分支，空表渲染为
  空白且表头下拉箭头不恢复 —— 改为按行数组装并调用统一空态；② WB 空态
  colspan 硬编码 10，实际 11 列导致错位。
- 守卫测试：`TestAccountTableRendererUnified`（colspan 派生、7 个调用点）、
  `TestSharedCredentialCellsUsed`（六表共用 EG/代理池单元格）、
  `TestPanelJSSyntax`。
- 等价性验收：同一份数据副本分别启动改造前/后二进制（3461/3460），
  逐表比对 `tbody.innerHTML`（仅归一化上游实时百分比与分钟级时间戳），
  八张表全部一致；`thead` 与首行列数逐一相等。

### 5.6 实施记录（2026-12-03）

**落地形态（2026-12-03 用户定：不做旧版本兼容）**：按 v4 实施，但不做
§5.2 的双写/双读。版本升到 4 且只接受 4，平台数据在备份文件里**只**出现在
`platforms.<kind>` 段；`ConfigBackup` 上的具名字段全部改标 `json:"-"`，
只作内存表示（导入时由 `DecodePlatforms` 从段写回，后续导入逻辑一行未改）。
旧文件没有 `platforms` 段，若放行会被解析成空备份并静默什么都不导入，因此
版本闸必须拒绝而不是"尽力兼容"。

实现：`internal/backup/platforms.go` 一张 codec 表（kind → 段结构 +
Encode/Decode），`EncodePlatforms`/`DecodePlatforms` 按表遍历。新增平台 =
加一条 codec，导出/导入分发都不需要改。

配套两道防线：

1. `TestBackupWiringCoversRegisteredPlatforms`（`internal/app/backup_wiring_test.go`）
   —— 注册表 ↔ codec 双向校验：每个注册平台必须有 codec、codec 不指向未注册
   平台、段结构非空、带数据时确实写出键。新增平台漏 codec 即 CI 红灯。
2. `TestBackupRoundTripAllPlatforms`（`internal/app/backup_roundtrip_test.go`）
   —— 导出 → 清空 → 导入 → 逐平台逐字段比对，覆盖
   4 个 key 池平台 × KeepEnabled{开,关} × ImportState{开,关}。
3. `TestPlatformsRoundTrip` / `TestBackupJSONOnlyPlatforms` /
   `TestPlatformsDecodeIsSoleSource`（`internal/app/backup_platforms_test.go`）
   —— 编码解码无损往返；导出文件里禁止出现任何旧顶层键与 `state.<平台>`；
   解码只认 `platforms`，文件里残留的具名字段一律不读。

**未覆盖**：wb 与 misakano 三平台的往返仍靠各自专门测试
（`TestConfigBackupWorkbuddyProxies` / `TestMisakanoStateSnapshot`）与导出段
存在性校验，未纳入同一张表——它们的落盘路径要经过 vendor 引擎 Stop/Start，
放进同一用例会把"备份逻辑"与"引擎生命周期"耦合，失败时难以定位。若后续要
统一，应先把引擎 Stop/Start 抽成测试替身，而不是在备份测试里做真启停。

**第三方复跑**：
```bash
go test ./internal/app -run 'TestBackupWiringCoversRegisteredPlatforms|TestBackupRoundTripAllPlatforms' -count=1 -v
```

### 6.6 实施记录（2026-12-03）

**范围收缩（有证据的取舍）**：`Clearer` 表驱动未实施。规划书 §6.3 要求
"分两趟：先全部 Stop，再全部删盘，再全部 Start"，但现状不是这样——每个平台
在自己的 `clear*ForDataDelete` 内部 Stop→删盘→Start 一体化完成。改成两趟
会把每个平台的清理函数拆成两半，且必须为 wb（vendor 池无 Stop 概念）单独
开例外；收益是"新增平台少写一行"，成本是把一条已经在生产验证过的顺序语义
重构掉。按「准确性 > 形式统一」，只加不变量守卫：

`TestDeleteAllDataCoversEveryPlatform`（`internal/app/delete_all_data_test.go`）：
- 登记表 `kind → 删除响应计数字段`；
- 双向校验：注册表每个平台必须有登记，登记的 kind 必须仍注册、字段必须可达；
- 空态实跑一次 `handleAdminDeleteAllData`，校验响应包含全部计数字段。

新增平台时漏接清理 → CI 红灯；「删了没删干净」不再依赖人眼核对
`admin_data.go` 的调用链。

**保留的顺序约束**（各 clear* 内部，不得简化）：
1. 停引擎（misakano 三平台 Stop / wb SyncToDir(nil)）——池 flusher 与 usage
   落盘会把刚删的文件写回；
2. 删盘（auths / state.json / usage.jsonl / xconfig 的 routing+bindings）；
3. 重启引擎 + `applyPlatformEgress()` 重挂出口；
4. 内存路由缓存同步清零（否则后续 SetRouting* 回写旧表）。

**第三方复跑**：`go test ./internal/app -run TestDeleteAllDataCoversEveryPlatform -count=1 -v`

### 7.5 入口勘查（2026-12-03，未实施）

三处前缀链的实际位置（只读勘查，未改动）：

- `internal/gateway/proxy.go:2038`（chat 入口）、`:3507`、`:3531`（combo/转发）、
  `:3575`（other.ResolvePrefix）
- `internal/gateway/responses.go:701`、`:717`（responses 入口）
- `internal/gateway/combos.go:123`（combo 目标校验）
- 另有 `proxy.go:3325 classifyReqRoute` 只做日志归类，不是分发，不要混改。

前缀集合（2026-11-28 硬切后）：`opcd:` / `wbcn:` / `wbgb:` / `twcn:` / `twgb:` /
`stxhx:` / `loomy:` / `freepi:` / zen 的 `ZenModelPrefix` 与 `opencode/`、`zen/`
（后两者只用于拒稿归类）；cline 为裸名兜底；Other 子平台前缀由运营配置，
`other.ResolvePrefix` 运行时查表。

**下一步（必须先做）**：写 `TestDispatchPrefixEquivalence`——枚举
`registry.Slice()` 各平台已知前缀 + other 配置前缀，构造 `<prefix>probe` 模型，
断言「按三处现有 if 链求值」与「按单一 kind 匹配」命中同一平台。若出现
多于一个命中（前缀重叠，例如运营把 Other 前缀配成 `opcd:`），则必须让
Other 前缀注册拒绝保留字，而不是在分发里加优先级兜底。

未做原因：等价性未证明前不动物理链路（规划书 §7.2 前置条件）。真实请求
冒烟需要可用凭据与容器，当前会话不具备。
