# 上游同步台账

每次同步任务结束后更新本文件：记录基线、目标提交、吸收 / 丢弃的内容与验证结果。
WorkBuddy 一栏的基线同时登记在 `scripts/workbuddy-vendor-baseline.json`（由 `sync_workbuddy.py --seal` 写入）。

**平台归属判定（记错节等于台账失效）**：`foxy1402/cline-proxy` 一个上游同时承载 **Cline** 与 **OpenCode** 两条平台线，记录前必须按改动文件的实际归属分节，不能笼统记在 Cline 下：

| 归属                 | 判据                                                                                                                                                  |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| OpenCode             | `internal/app/zen*.go`、`admin_zen.go`、面板 `oc*` 字段（OpenCode 区块）、`ZEN_*` 配置、`internal/kit/http.go`（`DecodeResponse` 只被 `zen.go` 调用） |
| Cline                | Cline 账号池（`internal/app/proxy.go` 的池/轮换/冷却）、`/v1` 通用转发与方言转换                                                                      |
| TraeWork / WorkBuddy | 各自子系统（`internal/traework/**`、`internal/workbuddy/**`、`internal/app/trae*.go` 历史桥接已收敛至域包；wb 面板 `internal/workbuddy/panel_tab.html`） |

## Cline

### 2026-12-26 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- foxy1402/cline-proxy HEAD 仍 ecee2d04（ls-remote 实测，与 2026-12-25 基线一致），零新增；Cline 与 OpenCode 两线本次均无动作（实际同步为 WorkBuddy/TraeWork，见对应节）。

### 2026-12-25 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- foxy1402/cline-proxy HEAD 仍 ecee2d04（ls-remote 实测，与 2026-12-24 基线一致），零新增；Cline 与 OpenCode 两线本次均无动作（实际同步为 WorkBuddy/TraeWork，见对应节）。


### 2026-12-24 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- foxy1402/cline-proxy HEAD 仍 ecee2d04（ls-remote 实测，与 2026-12-23 基线一致），零新增；Cline 与 OpenCode 两线本次均无动作（实际同步为 WorkBuddy，见对应节）。


### 2026-12-23 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- foxy1402/cline-proxy HEAD 仍 ecee2d04（ls-remote 实测，与 2026-12-20 基线一致），零新增；Cline 与 OpenCode 两线本次均无动作（实际同步为 WorkBuddy/FreePI，见对应节）。

### 2026-12-20 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- foxy1402/cline-proxy HEAD 仍 ecee2d04，与 2026-12-19 基线一致，零新增（ls-remote 实测，现行基线 ecee2d04）。

### 2026-12-19 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- foxy1402/cline-proxy HEAD 仍 ecee2d04，与 2026-12-18 基线一致，零新增（ls-remote 实测，现行基线 ecee2d04）。

### 2026-12-18 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- foxy1402/cline-proxy HEAD 仍 ecee2d04，与 2026-12-17 基线一致，零新增（ls-remote 实测，现行基线 ecee2d04）。

### 2026-12-17 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- 上游 foxy1402/cline-proxy main 仍 ecee2d04（经代理 ls-remote 直查确认），零新提交；Cline 与 OpenCode 两线本次均无动作（本次实际同步为 WorkBuddy/TraeWork，见对应节）。

### 2026-12-16 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- 上游 `foxy1402/cline-proxy` main 仍 `ecee2d04`（经代理 `ls-remote` 直查确认），零新提交；Cline 与 OpenCode 两线本次均无动作（本次实际同步为 WorkBuddy/TraeWork，见对应节）。

### 2026-12-14 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- 上游 `foxy1402/cline-proxy` main 仍 `ecee2d04`（经代理 `ls-remote` 直查确认），零新提交；Cline 与 OpenCode 两线本次均无动作（本次实际同步为 WorkBuddy/FreePI，见对应节）。

### 2026-12-12 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- 上游 `foxy1402/cline-proxy` main 仍 `ecee2d04`（经代理 `ls-remote` 直查确认），零新提交；本次无动作。

### 2026-12-11 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- `foxy1402/cline-proxy` main 仍为 `ecee2d04`（2026-12-09 二次基线），零新提交；Cline 与 OpenCode 两线本次均无动作。

本次未涉及上游同步（2026-10-28 核对：`foxy1402/cline-proxy` main 仍为 `571f9b9`，与 2026-10-27 同步基线一致，无新提交；`571f9b9` 的改动全部属于 OpenCode 线，见文末 OpenCode 节。2026-10-29 复核：仍为 `571f9b9`，无新提交。2026-10-30 复核：上游推进到 `b8a1be0`，但区间内 4 提交全部落在 zen/OpenCode 侧（`git diff 571f9b9 b8a1be0` 无 Cline 侧文件），Cline 线本次零吸收，详见 OpenCode 节。2026-10-31 复核：仍为 `b8a1be0`，无新提交，本次未涉及。2026-10-31 二次复核：上游推进到 `a41f1756`，但区间内 1 提交全部落在 zen/OpenCode 侧（`git diff b8a1be0 a41f1756 --name-only` 无 Cline 侧文件），Cline 线零吸收，详见 OpenCode 节。2026-11-02 复核：仍为 `a41f1756`，无新提交，本次未涉及。2026-11-05 复核：仍为 `a41f1756`，无新提交，本次未涉及。2026-11-07 复核：上游推进到 `c6b3c45`，区间 3 提交全部落在 zen/OpenCode 侧（zen system prompt 换位/429 请求抓包/真实计费 tokens），Cline 线零吸收，详见 OpenCode 节。2026-11-14 复核：仍为 `4f12cd2`，无新提交，本次未涉及。2026-11-19 复核：仍为 `4f12cd2`，无新提交，本次未涉及。2026-11-21 复核：仍为 `4f12cd2`，无新提交，本次未涉及。2026-11-23 复核：仍为 `4f12cd2`，无新提交，本次未涉及。2026-11-27 复核：上游推进到 `ecee2d04`，区间 2 提交全 zen/OpenCode 侧（jsonwire 字节形状对齐 + toolFilter 判死删除；`git diff --name-only 4f12cd2 ecee2d04` 无 Cline 侧文件），Cline 线零吸收，详见 OpenCode 节）。

### 2026-12-10 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- `foxy1402/cline-proxy` main 仍为 `ecee2d04`（2026-12-07 基线），零新提交；Cline 与 OpenCode 两线本次均无动作。

### 2026-12-09（二次）— 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- `foxy1402/cline-proxy` main 仍为 `ecee2d04`（2026-12-07 基线），自基线零新提交；Cline 与 OpenCode 两线本次均无动作。

### 2026-12-09 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- `foxy1402/cline-proxy` main 仍为 `ecee2d04`（与 2026-12-07 基线一致），无新提交；Cline 与 OpenCode 两线均无动作。

### 2026-12-07 — 上游核对（ecee2d04 零新增；本次未涉及上游同步）

- cline（`foxy1402/cline-proxy` 主线）：远端 main 仍为 `ecee2d04`（=本地 2026-12-06 已合并基线），零新提交，本次未合并。
- OpenCode（同一上游）：同上零新增；本仓 zen 侧本次的 RegionError 处置改造为 afree 自有修正（非上游同步），详见下方「审计修复」说明与 audit 报告。


### 2026-11-08 — c6b3c45 → a8fe356

本次区间内 2 提交（`7dd0afe` revert + `a8fe356` tool filter）全在 zen/OpenCode 侧（`git diff --name-only c6b3c45 a8fe356` 仅含 `zen*.go`、`admin_zen.go`、`admin_html.go`（OpenCode 面板区块）、`zen_toolfilter*.go`、env-marker 测试与 TODO.md），无 `proxy.go`/转发/方言转换侧文件，Cline 线零吸收，详见 OpenCode 节。

### 2026-11-10 — a8fe356 → 2c737c2（2 提交；15 文件冲突；Cline/OpenCode 双侧吸收）

上游 `bdc5967` 全库审计修复（自愈三重失效 + prune 误删 + 6 项小修）与 `2c737c2` CI shuffle flag 修正（本仓 workflow 已是 `-shuffle=1` 形态，零改动）。Cline 侧吸收：模型自愈机制整体（FailStreak 阈值冷却/isModelLevelFailure 宁漏勿错判/extraFreeModels 第三来源/catalog 元数据目录）、流式聚合双记失败修复、`emitChatAsSSE` 2048 字节整倍数 panic 修复、quota 判定收窄（裸 "exceeded" 不再 18h 误冷）、`/v1/responses` error 帧检查、testAccount 加 ctx 防挂死、模型级失败记账（本地等价实现：scanBufferedSSE 于缓冲完成时记账 + `clineModelCooling` chat 入口 503 显式拒绝）、请求日志单写协程（stat/截断竞态修复，落盘路径保留本地 reqLogPath 访问器）。OpenCode 侧吸收：别名解析链深度帽（防外部文件成环栈溢出 fatal）、别名指针重指向（canonical 表取新条目，修 mimo/ling/pickle 等永驻 seed 快照）、停放 key 不再判可轮转（zenAnyKeyRotatable 排除 parked）、`loadZenDeps` 自环/环装载期检测（数据源保留本地 zen-config.json ModelAliases 段）、responses→chat 反向纠错返回值改 false（本地 HEAD 存在同款误学缺陷，采纳修复）。

丢弃/保留：`ZEN_KEYS` env 播种与 `ZEN_SESSION_ROTATE_MINUTES` 不采纳（本地 loadZenConfig 已重写走 zen-config.json 单文件，envList 消费点不存在，按死代码判据删）；上游直通流（`handleStreamResponseUsage`/`handleStreamResponseWithUsage`）不采纳，流末记账摘入本地缓冲流体系；pickZenKey 上游四轮停放兜底不采纳（本地语义=停放期内一次都不发，buildCandidates 恒滤 parked）；defaultModel 兜底全部丢弃（2026-10-25 已连根删）；上游测试落盘断言改走 afree-config.json（本地学习表住全局配置）；`cfgCopy.Enabled` 删除。并发学习丢失更新：-race 实测 15/16，快照改在写盘串行锁内取（saveClineStreamLatest，上游同款洞见适配 mutateGlobalConfig 落盘）。

面板（admin_html.go）：上游元数据行不照搬——cline 目录行以本地 i18n 架构摘入（modelMetaTags：context/max_output/reasoning/tools/structured 标签 + metadata_source 悬停），新增 5 个 i18n 键（max_output_tokens/reasoning/supports_tools/structured_output/catalog_metadata_source），显示文本全部 T()。

验证：go build/vet 全绿；`go test ./... -count=1` 无失败；`go test -race ./internal/app/` 通过（含修复后的并发学习回归）。既有 flaky `TestChatStreamPassthrough`（workbuddy/server）未受影响。

- 合并冲突涉及：.gitignore README.md internal/app/{admin,admin_html,cline_stream,config,logs,models,pool,proxy,zen,zen_deprecated}.go internal/app/{zen_fanout,zen_key,zen_park}_test.go（2026-11-27 勘误：原为误粘贴的 `# Conflicts:` 行，会渲染成一级标题，改为列表；所列路径随配置重组多已不存在，仅存档）

### 2026-11-28 本地特性 — Cline 对外前缀 `cline-free/` → `cline:`（与 OpenCode 节 opcd: 改名同批）

- 动机（用户定）：六平台对外模型 ID 仅 Cline 用斜杠风格，与其余冒号风格不一致；且前缀名与 newapi 渠道名（afree-cline）不对应。审计发现两个无冒号 ID（`cline-free/nemotron-3.5-super-vl`、`cline-free/nvidia/nemotron-3.5-lightning-free`）无法按冒号推导归属。
- **硬切（用户定，无特判）**：`clineDisplayPrefix = "cline:"`；`displayClineModelID` 改为「先剥 feed 自带 `cline-free/` 再补 `cline:`」，幂等杜绝 `cline:cline-free/` 双前缀拼接；`canonicalClineModelID` 依次剥 `cline:` → `cline-free/`（`clineModelPrefix` 保留为 feed 数据键，缓存双形态查找不变）。对外目录只含新形态，旧前缀/裸名请求按目录闸精确匹配 404，无兼容特判；**不迁移存量**（黑名单旧键成死行，cline 计费哨兵/自动拉黑再触发时按新形态重记，面板手动清）。
- **/v1/models 字段规范化**（用户定「字段没有的就空着」）：`servedModelEntries` 收口 `normalizeModelEntry`——全平台统一基础 7 字段 id/object/created/status/cost/context/output，缺失置 null；cline `context_length→context`、`max_output_tokens→output`，trae `context_window/max_tokens`，wb `context_length/max_output_tokens`；平台富元数据（name/tags/requiresStream/realm/multiplier 等）不再外透，管理端点不变。
- 分类面：`RoutePlatformKeyOf`/`PlatformOfModel` 加 `cline:`→Cline（必须在冒号兜底分支前，否则判成 other/未知），旧 `cline-free/` 识别保留仅用于存量分类；`ReservedPrefixes` 新旧都留。toolRename 保留字（gwconfig）是工具假名命名空间，与模型前缀无关，未动。
- 面板 JS `clineDisplayID`/`notBlocked` 镜像同语义（html.go）；combo 下拉 cline 目标仍取 /admin/api/models 的 feed 原样 ID（不经展示前缀）。
- 文档：README（路由表/前缀表/示例/硬切说明）、add-platform backend.md 分发链、audit-availability SKILL.md（前缀推导兜底规则「无冒号取第一个斜杠左侧」+ 历史例外映射表 + newapi mapping 旧→新对照）。
- 验证：build/vet/test（三 module）+ race 全绿；本机容器实测：/v1/models 41 条零旧前缀零无冒号、7 字段齐全、两审计问题 ID 呈现 `cline:nemotron-3.5-super-vl`/`cline:nvidia/nemotron-3.5-lightning-free`；`cline:nemotron-3.5-super-vl` 真实请求 200（上游解析到 private/nvidia-nemotron-3.5-super-vl-120b-a12b）；旧前缀/裸名/双前缀请求 404。

## TraeWork

### 2026-12-30 — U002 规模门映射 context_length_exceeded（副线 dsh-providers-hub 取证吸纳；trae 主线未移动 22e274c）

- 证据：iJetLi/dsh-providers-hub ebabb11 单变量实测——[U002] 两道闸门：① available_tool_list <10 项（afree 2026-12-29 已补 16 槽位）；② 槽位满足时 prompt 文本超约 515KB/约 128k token 也回同一 U002（端点 messages 实际上限约 128k，非声明 1M）。此前 afree 把 U002 一律 ErrNone 终局回 429 upstream_rejected，agent 客户端不知道该压缩上下文。
- 吸纳：server/afree_u002_context.go（afree 自有文件，LIVE_PRESERVE 登记）按 messages 文本字节（content 字符串 + text 块 + tool_calls 参数，图片不计）≥500,000 判规模门，handler 两处请求级错误出口改回 400 context_length_exceeded + 压缩提示；小 prompt U002 仍走原准入拒绝路径，不罚号口径不变。接线锚点 apply_traework_u002_context 登记 vendor_misakano_panels.py 并实测幂等。
- 验证（InstaBox）：GOALL build/vet 全绿；go test $GOALL 92 包 ok，2 包失败均为既有时序（wb scheduler 余额 429 退避单跑/干净 HEAD 同挂、整包复跑过；trae upstream keepalive 干净 HEAD 同挂）；相关包 -race app/workbuddy/traework/wb upstream+panel/trae server/codearts 两包过，wb scheduler race 首跑 time.Local 测试竞态+余额用例时序（干净 HEAD 对照同类）；三审计 0 缺口（端点 180 路由）；gofmt 干净。未测：Trae 真机超长 prompt 触发 U002（需真实账号）。

### 2026-12-29 — 33ff808 → 22e274c（2 提交；agent-v3 available_tool_list 准入修复 + U002 拒绝不罚号；vendor 整树重建）

- 上游 misakano7545/traework2api-panel，vendor_misakano_panels.py 整树重建 traework2api 单树（300 文件，3 rewritten，5 live-preserved），活树 diff 恰为上游 8 文件。吸收：Trae CN 2026-12-26 起要求 create_agent_task 的 available_tool_list 至少 10 项，空数组直接 403 {code:4011, access_rejected [U002]}（issue #44）——补 16 个唯一占位槽（真实工具声明仍走 mcp_tool_list/mcp_tool_name）；U002 准入拒绝是协议形态问题非账号限流，soloSpecificKind 单列 ErrNone 不进软冷却，pool_circuit 4011 计数改认 Kind==ErrSoftRate（流内与 HTTP 级同口径），防一次协议问题放大成全池 503。宿主无新配置键、无装配改动。
- 验证（InstaBox）：GOALL build/vet 全绿；go test  两轮 91/92 包 ok，失败均为时序 flaky 且与本轮改动无引用关系（wb scheduler 429 退避单跑 3 次过、整包复跑过；trae pool/upstream keepalive、session IdleTTL 单跑/复跑过，干净 HEAD 对照同类时序）；-race internal/workbuddy+traework+wb config 全过，trae upstream/server race 首跑 keepalive 时序挂、复跑全过；三审计 0 缺口（端点 180 路由）；gofmt 干净。未测：Trae 真机 agent-v3 准入（需真实账号）、导出 confirm 真机点击。

### 2026-12-26 — 8c4f438 → 33ff808（4 提交；billing 精确积分 M3 并发口径复审收尾 + credits 配置键接入面板；vendor 整树重建）

- 上游 misakano7545/traework2api-panel，vendor 克隆重建（scripts/vendor_misakano_panels.py traework2api，源树为本机克隆 33ff808）。吸收：PR #40 四提交——turn_credits M3 并发窗口口径收紧（F1 并发窗口 + 复审小项）、credits_wait_* 负数校验报错（0=默认 400/2500）、billing 段 RestartFields 聚合键注释对齐、面板新增「精确积分回传（billing）」配置区（billing_enabled/credits_enabled/credits_wait_stream_ms/credits_wait_body_ms 四控件 + CFG_MAP/BOOL_FIELDS/CFG_RESTART/RESTART_LABEL 接线）、config.example 补三键。宿主装配此前已接线（internal/traework CreditsEnabled 双开关 + CreditWaitStream/Body，启动期读取、改完重启，与面板提示一致），本轮无宿主改动。
- vendor 脚本锚点跟版：badge 计数 CFG_MAP 52→56（+4 billing 冷字段，17 冷/39 热），afree 摘 egress_proxies 后 55（17 冷/38 热）；apply_traework_egress_proxies_note 的 badge 锚点改 (总数,热数) 双计数兼容（52/56 都认），旧 TRAE_EGRESS_BADGE_* 常量删除。
- 本地定制保留：egress_proxies 不生效注记与摘行、池钩子/出口注入等全部经脚本重放（300 文件，3 rewritten，5 live-preserved）。
- 验证：GOALL build/vet 全绿；go test $GOALL -count=1 第二轮 94 包全过（首轮 traework upstream TestSetTLSFingerprint 顺序渗漏 flaky：tls_test.go:152 恢复 chrome_133 而非默认 aha，本轮未碰该文件，单包与 a7c2a4c 基线对照均过）；-race internal/app+workbuddy+traework+wb upstream/server+trae billing/panel 过；三审计 0 缺口（端点 180 路由）。T2 真机联调仍未做（同 2026-12-25）。

### 2026-12-25 — 55ddc70 → 8c4f438（6 提交；agent-v3 T2 传输内化 + 池级 4011 短熔断 + T2 主力化；vendor 整树重建 + 宿主装配补齐）

- 上游 misakano7545/traework2api-panel：55ddc70 → 8c4f438（6 提交，31 文件 +6404/-175）。vendor_misakano_panels.py 整树重建 traework2api 单树（300 文件，3 改写、4 活树保留）。
- 吸收项：
  - agent-v3（T2）传输内化（9f8e988 M1 + 1da51e7 M2 + 0338438 M4 + 1d5c0ea 社区缺口 + 8c4f438 interrupt 日志）：internal/upstream 新增 agent_v3*.go/decoder.go（统一 EventDecoder、create_agent_task 通道、图片上传、4011 换盐重试/封顶冷却、残留任务 interrupt），server 新增 pool_circuit.go/conv_scope.go；transport_priority 四态（缺省 t2_first，T2 主、T1 兜底）、t2_models/t2_exclude_models 名单、t2_normalize_device_headers 缺省开，旧键 t2_fallback_enabled/models 作兼容别名。
  - 池级 4011 短熔断（9887623）：60s 窗内 >=4 个不同账号撞 4011 → 该模型入口 503 + Retry-After，阶梯 10m→20m→40m→60m 单飞半开；pool.pool_circuit_enabled 缺省开、threshold/window 可配。模型软冷却按 (账号, 传输, 模型) 隔离（ModelCoolKey，T2 独立键）。
- vendor 脚本锚点跟版（scripts/vendor_misakano_panels.py）：canTakeLocked/pickCandidatesLocked 新增 transport 形参（三处锚点）、config pool 段尾新增熔断三键（倍率筛选锚点改挂 PoolCircuitWindow）；billing/afree_egress_test.go 补登记 LIVE_PRESERVE（此前重建会静默删除该 afree 自有测试，本轮实测抓出并恢复）。
- afree 装配（本轮主工作量，上游 cmd/server 同款翻译）：桥接层补 PoolCircuitBreaker/CircuitConfig 别名与构造器导出；宿主启动构造熔断器注入 ServerCfg.PoolCircuit，ServerCfg 与 ApplyRuntime 双点补齐 ForceTransport/T2Fallback*/TransportPriority/T2Models/T2ExcludeModels/T2NormalizeDeviceHeaders，applyUpstream 补 SetT2NormalizeDeviceHeaders。不接线则新键全是死配置且 effectiveTransportPriority 落 t1_only、T2 永不启用。pool_circuit_* 与上游同口径启动时构造（改参重启生效；上游 config 注释称热生效但其 main/RestartFields 均未实现，本仓如实记录不谎报）。
- 丢弃项：无。
- 验证：GOALL build/vet 全绿；go test $GOALL -count=1 全绿（89 包 ok）；traework2api 全树单跑 session 包 TestIdleTTLDoesNotStealActiveSession 一次时序 flaky，单独复跑 3 次全过；-race ./internal/app/ 等随轮复跑。
- 遗留：T2 真机联调未做（agent-v3 通道需真实账号验证 t2_first 缺省行为，升级后建议先观察一轮请求日志的传输分布；不适应可设 transport_priority=t1_first 热退回）。


### 2026-12-24 — 上游核对（55ddc70 零新增，零动作）

- misakano7545/traework2api-panel HEAD 仍 55ddc70（ls-remote 实测，与 2026-12-23 基线一致），零新增；vendor 树未动。


### 2026-12-23 — 上游核对（55ddc70 零新增，零动作）

- misakano7545/traework2api-panel HEAD 仍 55ddc70（ls-remote 实测，与 2026-12-20 基线一致），零新增；vendor 树未动。

### 2026-12-20 — 上游核对（55ddc70 零新增，零动作；勘误同日先前误记）

- 勘误：同日上条「55ddc70 → 9b83751（2 提交；签到四项 checkin summary 完成闭环；vendor 整树重建）」系误判，特此更正以本条为准。实测（ls-remote + 源树 fetch）：misakano7545/traework2api-panel HEAD 仍为 55ddc70，与 2026-12-19 基线一致，零新增；9b83751 与 2575e72 在该上游均不存在，Trae vendor 树本轮未动，usage.credit 启动装配三字段保持 2026-12-19 口径，未经本轮重建验证面仍以 12-19 节为准。

### 2026-12-19 — 265c14c → 55ddc70（5 提交；usage.credit 精确积分回传 opt-in + 缓存命中防双计；vendor 整树重建）

- 上游 misakano7545/traework2api-panel：265c14c → 55ddc70（5 提交，10 文件 +1345/-13，含 PR #38 合并）。源树 fetch origin/main 后切至 55ddc70，vendor_misakano_panels.py 整树重建（billing/turn_credits.go 561 行新进树）。
- 吸收项：
  - 精确积分回传（PR #38 `55ed8ca`+`92041aa`+`60b4ada`+`2636cb5`）：turn_credits 按 magpie trae 插件 turnBilling 语义对齐——响应 usage.credit 回传本轮真实结算积分（opt-in，config 新键默认关），归属与默认行为经 codex 审查收紧；上游 SSE credit frames 解析同步进树。
  - 缓存双计修复（`55ddc70`）：线上结算成功（online billing_frames 命中）时响应侧缓存命中不再与本地估算双计，handler 计费路径 + credit_wire_test 83 行覆盖。
- 本地补丁重锚：既有 Trae 补丁锚点在新上游树上零漂移，脚本零报错；afree 启动装配补齐三字段（`CreditsEnabled: cfg.Billing.Enabled && cfg.Billing.CreditsEnabled`、`CreditWaitStream/Body` 毫秒转时长，与上游 cmd/server/main.go 同口径，handler 消费面已核：两处 guard + settleTurnCredit），opt-in 默认关，改开关走 RestartFields 的 billing 整段重启提示（ApplyRuntime 不收该组字段，口径不变）。
- 丢弃项：无。
- 验证：GOALL go build/vet 绿；go test GOALL 全绿（含新增 turn_credits/credit frames/credit_wire 用例）；go test -race ./internal/app/ 绿；全 GOALL race 绿；i18n_audit.py 五遍 0 缺口；endpoint_audit.py 0 FAIL；facade_audit.py OK；gofmt -l 空。
- 本地保留清单不变（egress 不接线裁决、既有 rewrite 全量保留）。

### 2026-12-18 — b500689 → 265c14c（1 提交；签到进度播报不再计为签到失败；vendor 整树重建）

- 上游 misakano7545/traework2api-panel：b500689 → 265c14c（1 提交，源树 fetch origin/main 后切至 265c14c，vendor_misakano_panels.py 整树重建 276 文件，3 rewritten，2 live-preserved）。
- 吸收项：
  - 签到误报修复（265c14c）：`checkin ` 前缀下多数行是进度播报（补跑/已过点/跳过轮换/已换指纹/status still checked_in=false），错误汇总（errKindOf）新增白名单后只认带失败语义的行（session dead → sevBad，其余 → 签到失败 sevWarn）；catch-up 汇总结论行 acct 归空不再误归账号。
- 本地补丁重锚：既有 Trae 补丁锚点在新上游树上零漂移，脚本零报错；errors.go 上游新版 14760 字节整树进来，本地 PRESERVE 面零受影响。
- 丢弃项：无。
- 验证：GOALL go build/vet 绿；go test GOALL 87 包全绿；go test -race ./internal/app/ 绿；全 GOALL race 87 包绿；i18n_audit.py 五遍 0 缺口；endpoint_audit.py 165 路由 0 FAIL；facade_audit.py OK；gofmt -l 空。
- 本地保留清单不变（egress 不接线裁决、既有 rewrite 全量保留）。

### 2026-12-17 — cb6c628 → b500689（8 提交；HTTP/2+masticate 加密+指纹跟版、面板对齐 WorkBuddy 五连；vendor 整树重建）

- 上游 misakano7545/traework2api-panel：cb6c628 → b500689（8 提交，源树 fetch origin/main 后切至 b500689，vendor_misakano_panels.py 整树重建 276 文件，3 rewritten，2 live-preserved，重放两次产物不变）。
- 吸收项：
  - 出站切 HTTP/2（ed23f64）：按 Trae CN 3.4.37 / 国际版 3.6.24 抓包，ALPN 恢复 h2+http/1.1（x/net/http2 + utls），h1 回退单走 alpnForH1；指纹跟版 IdeVersion 3.4.37/20261124、Intl 3.6.24/20261110，新增插件通道版本码与国际版地区兜底常量。
  - masticate 请求体加密（13d7a34）：bodycrypto.go AES-256-GCM（base64(nonce||ct||tag)，pin salt + requested-at AAD，抓包双区验证），插件路径头集与国际版区码字段对齐。
  - 面板对齐 WorkBuddy 五连（26f75b3/086a2a2/b8b277b/53eac68/c511760/b500689）：设计令牌与壳层、Bento 概览卡、账号池域切换、请求事件并入运行日志页签、错误汇总页签与 /panel/api/error_summary、状态点光晕样式补齐。
- 本地补丁重锚：既有 rewrite（discovery 钩子、panel 基址、池钩子、dial deepcopy、手钟/粘性测试修复、tls 默认 aha、billing 重启字段、egress 注记/去重）锚点在新上游树上全部命中，脚本零报错；egress 不接线裁决不变（afree 整体替换三公开客户端字段，上游 egressTransportFor 恒不被走到）。
- 依赖：go.mod 随上游升 golang.org/x/net v0.52.0 / x/crypto v0.49.0 / x/text v0.42.0 / x/sys v0.42.0（HTTP/2 需要 x/net/http2），workspace 由主模块 x/net v0.57.0 收敛，go.work.sum 同步更新。
- 丢弃项：无。
- 验证：GOALL go build/vet 绿；go test GOALL 87 包全绿；go test -race ./internal/app/ 绿；i18n_audit.py 五遍 0 缺口；endpoint_audit.py 165 路由 0 FAIL。vendor 脚本重放两次产物不变（幂等）。


### 2026-12-16 — 6f32acf → cb6c628（9 提交；#33/#35/#36/#37 正式合入 + egress 三修 + 出口池随树进仓不接线；vendor 整树重建）

- 上游 `misakano7545/traework2api-panel`：`6f32acf` → `cb6c628`（9 提交）。源树此前本地领先 2 提交（59c4358/c82904b 为 #33/#36/#37 手工接入）+ tls_test WIP，与远端 ahead 2 / behind 9 分叉；WIP 已核实活树同款（见下「本地补丁重锚」），源树 `reset --hard origin/main` 对齐 `cb6c628` 后整树重建（270 文件，3 rewritten，2 live-preserved）。
- **吸收项（全部上游能力，随 vendor 树进仓）**：
  - **#35 出口代理池正式合入**（`67a832c`+ 三修 `b81a720`/`e2db9f0`/`8cb23ec` + `cb6c628`）：`internal/upstream/egress.go`（776 行，自拨号 CONNECT/SOCKS5 隧道 + utls 握手保指纹、fnv 稳定出口 ID、绑定冷却 5min/重绑 15min、脱敏）、`wire.go` headerCaseTransport 改写前取分片键、`client.go` 13 处 `tagEgress`、`config.egress.proxies` 配置段 + `validateEgressProxies`（保存期校验、错误不回显原始 URL）、面板出口提示改 http/socks5/socks5h。**不接线**：本仓装配从不调用 `upstream.SetEgress`（`egress.proxies` 默认空 =features 零行为），出站仍由 afree `egressRoundTripper` 整体替换三公开客户端字段接管——与 2026-12-14「#35 评估后不接入」结论一致（两套出口模型叠加=双源头），源码随树进仓仅作将来立项参考；`config_effect_badge_test.go` 上游新断言随树进仓（`RestartFields` 面已含 `egress` 段，见下条本地补丁保留）。
  - **#33/#36/#37 正式合入**（`b7f72b4`/`7b7285c`/`a8bbdbe`）：设备身份形态、4011 按账号×模型冷却换号、合法 SOLO 设备号——与此前手工接入版逐行核对实质等价（login.go 仅注释不同；ops.go 上游版 `SoloDeviceIDOrDefault`+`randHex(32)` 分path 与手工版 `loginIdentity` 回落不同，但保留合法原值+非法换新+私钥保留的契约一致，取上游正式版；login_identity_test.go 上游版多 `LegalSoloDeviceID` 断言）。
- **本地补丁重锚（re-vendor 不丢）**：
  - `LIVE_PRESERVE` 移除 `panel/login.go`/`ops.go`/`login_identity_test.go` 三项（#33+#37 已正式合入，改走正常 vendor 流程）；`egresslimit/*` 两项保留（FIFO/分桶/观测修复上游未合）。
  - **tls 测试期望补登记（本次抓出）**：`apply_traework_tls_default` 此前只改 `tls.go` 生产代码（空名回落 aha），`tls_test.go` 的 `chrome_133` 期望靠源树 WIP 手改进活树——重建后测试必红。已扩同一锚点函数同批改 `tls_test.go` 两处期望为 `aha`（幂等 guard + 双侧计数），重放两次产物不变。
  - `apply_traework_billing_restart_field` 保留（`RestartFields` 补 `billing` 段，上游未修；与上游新增 `egress` 段同表并存，经 `config_effect_badge_test.go` 断言覆盖）。
  - 其余既有 rewrite（discovery 钩子、panel 基址、池钩子、dial deepcopy、手钟/粘性测试修复）锚点未漂移，脚本零报错通过。
- **丢弃项**：无代码丢弃；源树本地 2 提交（手工合并版）与远端正式版等价，重置后由正式版承接（工作树 WIP 同理，内容已在活树+脚本登记中）。
- **验证**：`go build`/`go vet`（GOALL）绿；`go test $GOALL -count=1` 87 包全绿（含新增 `egress_pin_test.go`/`egress_live_test.go` 编译面）；`go test -race ./internal/app/` 绿；vendor 脚本连续两次重建产物不变（幂等）。

  > **2026-12-16 审计勘误（F1+本节「不接线」表述，后续以此条为准，不改写上文史实）**：
  > ①`config_effect_badge_test.go` 断言的 `RestartFields` 面**不含** `egress` 段——现行代码 `modules/traework2api/internal/config/config.go` 的 `RestartFields`（约 1033 行起）无任何 egress/proxies 比较分支，本仓 vendor 补丁 `apply_traework_billing_restart_field` 也只补 `billing` 段。上文「`RestartFields` 面已含 `egress` 段」核对有误（badge 测试是源码文本对照用例，不代表该断言存在）。
  > ②上文「不接线」只写了「从不调用 `upstream.SetEgress`」——二次复核证明更彻底：`egressTransportFor` 的唯一消费点在 `headerCaseTransport.RoundTrip`，而 afree 运行时整体替换了 `HTTP/StreamHTTP/BalanceCli` 三公开客户端字段，该 Transport 恒不被走到，**即使补调 `SetEgress` 也不会生效**。2026-12-16 审计据此裁决为死配置处置（面板文案标注、保存/启动清洗 `egress.proxies`、启动 WARN），见 TraeWork 节 2026-12-16 审计条。

### 2026-12-14（三次）— 修复 utls 扩展共享竞态（CI Test (race) 红灯，上游未修）

- 现象：PR #37 的 `probeOnboarding` 异步探针 goroutine 与主请求并发拨号时，两路 `specWithALPN` 取到的都是全局 `ahaSpec` 的**同一批扩展指针**（只拷贝了 Extensions 切片头）；utls `ApplyPreset` 握手回写 `SNIExtension.ServerName` 与 `UtlsGREASEExtension.Value` 时 DATA RACE，CI Test (race) 两次红灯（本地亦间歇复现）。
- 修复：自定义 Spec 路径下逐个按值深拷贝数组切片型扩展（SNI/SupportedCurves/SignatureAlgorithms/SupportedVersions/ApplicationSettings(+New)/Generic），每连接独立对象；空标记扩展（StatusRequest/SCT）与 ID 档位（每次 `UTLSIdToSpec` 新建）天然无共享，不动。
- **vendor 脚本同步登记**：新增 `apply_traework_tls_spec_deepcopy`（锚点=`// 只对自定义 Spec 做` 段尾 + `return spec, nil`，含注释行整段；已打补丁形态直接跳过），分发点在 sticky-dropped 修复之后；活树同次落同款改动。重建 twice 幂等。
- 验证：修复后 `go test -race traework2api/internal/panel/` 五连绿；全量 GOALL build/vet/test 绿。

### 2026-12-14（二次）— 接入未合并 PR #36+#37（4011 冷却换号 + 合法 SOLO 设备号；#37 与已接入 #33 合并；#35 评估后不接入）

- 上游 PR（截至接入日均未合并，基线均为 `6f32acf`）：
  - **#36** `leonsong09:fix/4011-model-cooldown`（`b8a675a`）：4011 由 `ErrNone` 改归 `ErrSoftRate`（只冷账号×模型、不罚整号），全池撞 4011 仍回 429 原话；附只读设备号段体检（fingerprint warn，不参与选号）。
  - **#37** `leonsong09:fix/add-account-device-id`（`70afec6`）：SOLO 的 `X-Device-Id` 必须纯十进制且 ≤2^52-2；新增 `auth.NewSoloDeviceID`（16 位、首位 1~3 恒合法）三处生成点改用、导入保留合法原设备号、添加后异步探针留痕。
  - **#35** `leonsong09:feat/egress-proxy-pool`（`8cb23ec`）：按账号粘性分片的出口代理池——**评估后不接入**（见下）。
- **接入方式**：源树 `traework2api-panel-misakano` 依次 `git merge refs/pr/36`（干净）与 `git merge refs/pr/37`（`login.go`/`ops.go` 与已接入 #33 冲突），再先把合并版两文件同步回活树（LIVE_PRESERVE 写回的是活树字节，不先同步会被旧版覆盖——本次实测踩坑，脚本注释已补此纪律），最后 `python scripts/vendor_misakano_panels.py traework2api` 整树重建（267 文件，3 处既有 rewrite，5 live-preserved）。源树落两个本地合并提交（仅本地，未推 fork）。
- **#37 与 #33 的合并口径（有冲突，取并集）**：保留 #33 的 `loginIdentity`（machine 64hex、完整凭证保留 machine/device/私钥、登录链三路收敛）；device 生成由 #33 的 `randDecimal(16)`（首位 1~9，其中 4~9 开头约 2/3 越过 2^52-2 仍稳定 4011）改为 `auth.NewSoloDeviceID`，删除无引用面的 `randDecimal`；导入路径在保留原设备号基础上加 `LegalSoloDeviceID` 校验，非法原值（32hex/越界）换新合法值。`onboard_probe.go` 随 #37 保留（异步 `max_tokens=8` 探针只写日志，经 afree 已替换出口发出，无阻断）。
- **#35 不接入的理由**：#35 的粘性分片挂在 vendor `wire.go`/`egress.go` 全局 `SetEgress` 上，装配点在上游 `cmd/server/main.go`（afree 无此入口）；afree 已有完整的出口接管层（整体替换 upstream HTTP/StreamHTTP/BalanceCli、per-账号绑定、走池/隔离/DISABLE_DIRECT fail-closed），两套出口模型叠加只会双源头打架。源码本身（自拨号保 utls 指纹、稳定出口 ID、脱敏）质量完整，留作将来 afree 侧单独立项的参考，不在本轮接入。
- **vendor 脚本补线**：`LIVE_PRESERVE` 注释更新为「#33+#37 已合并未上游」并补「源树有更新必须先同步活树再重建」的纪律。`PACKAGES` 无需变更（`auth`/`panel`/`upstream`/`server` 均在清单内）；`solodevice.go`、`onboard_probe.go`、`onboard_device_test.go` 随整树拷贝。
- **验证**：源树 `go build/vet ./...`（含 cmd）离线环境下因缺 `x/crypto`/`x/sys` zip 走不通（网络问题，与改动无关；afree 工作区构建全绿且同一批文件已过），源树 `panel`/`auth` 定向测试离线可达部分全绿（`auth` ok；`panel` 因 utls 依赖下载失败未能在源树复跑，afree vendor 侧同一批文件通过）；afree 侧 `go build/vet traework2api/...` 绿，`go test` panel/auth/upstream/server 四包全绿（含 #37 新增 `TestLoginStartGeneratesLegalSoloDeviceID`、`TestAccountImportKeepsLegalDeviceID` 与 #36 的 `TestChatStreamRotatesOn4011`）；连续两次 vendor 重建产物不变（幂等）。

### 2026-12-14 — 上游核对（6f32acf 零新增，零动作）

- 上游 `misakano7545/traework2api-panel` main 仍 `6f32acf`（2026-12-11 二次同步基线；源树本地超前提交 `eaa6500` 为已接入的未合并 PR #33，非上游 main 增量）。零新提交，本次未重建。

### 2026-12-12 — 接入未合并 PR #33（设备身份格式对齐，修 4011；源树 eaa6500）

- 上游 PR：`misakano7545/traework2api-panel#33`（head `NightCalc:fix/device-id-shape`，提交 `eaa6500`，截至接入日上游未合并）。改动 3 文件：`internal/panel/login.go`、`internal/panel/ops.go`、新增 `internal/panel/login_identity_test.go`。
- **吸收项**：
  - 新增 `loginIdentity`：machineId 改为 32 字节（64 位小写 hex）、deviceId 改为首位非零的 16 位十进制，对齐 Trae CN 官方客户端形态；此前两者都是 `randHex(16)`（32 位 hex），上游实测稳定触发 `solo error code=4011`（429「超出速率限制」）。
  - Web 登录、refreshToken 登录、账号导入三条路径统一走 `loginIdentity`；`loginSession`/`callbackCreds` 携带 `DevicePrivateKey`/`DeviceCredSource`。
  - 完整凭证 JSON 导入时保留文件自带的 machine/device/device private key；只有回调链接或纯 refreshToken 导入才生成新身份。
  - 不读取本机 Trae 客户端 `storage.json`，Linux 服务器可独立运行。
- **接入方式**：源树 `D:\下载\Github\traework2api-panel-misakano` 以 `git fetch origin pull/33/head` 后快进到 `eaa6500`，再跑 `python scripts/vendor_misakano_panels.py traework2api`（263 文件，3 处既有 rewrite），PR 文件由脚本整树重建直接产出。
- **vendor 脚本补线（本次一并修复的登记缺口）**：
  - 新增 `LIVE_PRESERVE`（活树整文件保留，rmtree 前读、staging 写回）：登记 `panel/login.go`、`panel/ops.go`、`panel/login_identity_test.go`（PR 未合并上游，整文件保留；上游合并后从表移除）与 `egresslimit/egress.go`、`egresslimit/egress_test.go`（2026-12-12 审计的 FIFO/分桶/观测修复，此前只改活树未登记，re-vendor 会静默回退）。
  - 新增 `apply_traework_billing_restart_field`：`RestartFields` 补 `billing` 段（2026-12-11 审计，上游未修），幂等锚点。
  - 新增 `apply_traework_egress_note_comments`：billing/client/domains 三处出口分桶注记（纯注释，上游未修），幂等锚点。
  - 验证方式：连续两次 `vendor_misakano_panels.py traework2api` 后 `git diff --stat modules/traework2api` 只剩 PR 的 3 文件（login.go/ops.go/login_identity_test.go），本地补丁零回退；`go build traework2api/...`、`go test traework2api/internal/panel -count=1` 通过。

### 2026-12-11（二次）— 47cde36 → 6f32acf（13 提交；面板 UI 升级 + 账号池/出站限流；vendor 整树重建）

- 上游 `misakano7545/traework2api-panel`：`47cde36` → `6f32acf`（含 leonsong09 fork 的面板 UI 升级 + 一套限流：keyed 渲染/行详情/配置生效徽标/日志级别筛选、聚合出站速率闸、账号池活动账号数与单账号 RPM、idle_ttl 热项修正、时序图刻度）。
- 方式：`python scripts/vendor_misakano_panels.py traework2api` 整树重建（262 文件）；`PACKAGES` 新增 `egresslimit`。
- **吸收项（全部上游能力）**：
  - 新包 `internal/egresslimit`：按出口分桶的令牌桶 + `Transport` 包装（`ErrLimited` 哨兵单独上抛，不被当账号故障/SessionDead 计罚）。
  - pool：`Limits.MaxActiveAccounts`（活动账号数上限）与 `Limits.AccountRPM`（单账号滚动 60s 上限）+ `limit_policy.go` 实施与回归测试。
  - config：`pool.egress_rpm/egress_burst/max_active_accounts/account_rpm`（0 = 关闭，默认与旧行为一致）。
  - server：被本机出口闸拦住时回 429 + Retry-After，不罚号不换号。
  - panel：账号表 keyed 渲染 + 7 列主表 + 行详情 + 配置生效徽标 + 日志筛选；配置页新增「限流与排队」区块。
  - upstream/domains：发现客户端也过出口闸（与「配置值 == 真实出站量」口径一致）。
- **本地补丁重锚（re-vendor 不丢）**：
  - `apply_traework_dojsonfor` 的 `doJSON` 锚点随上游新增 `errors.Is(err, egresslimit.ErrLimited)` 翻译块重写；注入的 `doJSONFor` 同步保留该哨兵翻译（否则本机出口闸会被当账号故障记罚）。
  - 新增 `apply_traework_panel_config_test_path`：上游新测试 `config_effect_badge_test.go` 读 `../../cmd/server/config.go`，vendor 树不拷 `cmd/server` → 改读 `internal/config/config.go` 拷贝件（纯测试夹具，断言不变）。
  - 新增 `apply_traework_fixed_clock_race_fix`：上游新测试 `limit_policy_test.go` 的 `fixedClock` 无锁（`advance` 写、后台取号 goroutine `now()` 读），CI `-race` 报 DATA RACE → 加 mutex 串行（纯测试夹具，语义不变；上游未修）。
  - 新增 `apply_traework_sticky_dropped_waiters_fix`：上游 `sticky_dropped_test.go` 的 ctx 取消用例第二段期望等待者数为 1，但队列已有一个 10s QueueWait 阻塞者，新协程入队后恒为 2（本地 `-count=30 -race` 复现 ~7%，CI 再次红灯）→ 期望值改 2（纯测试夹具，上游未修）。
  - afree 装配补线：`applyLimits` 如实传 `MaxActiveAccounts/AccountRPM`；`applyUpstream` 调 `up.SetEgressRate`；`internal/app/traework_egress.go` 用 `traework.EgressLimitTransport` 把 afree 出口 RT 再包一层（afree 整体替换了 HTTP/StreamHTTP/BalanceCli 与发现客户端，不包就是死配置）；门面新增 `EgressLimitTransport` 别名。
- **丢弃项**：无。上游删除 `panel/weight_polling_guard_test.go`，跟随删除。
- **验证**：GOALL `go build/vet` 绿；`go test $GOALL -count=1` 85 包全绿；本机镜像 `afree-proxy:test-20261211-0452` 实测面板七页（账号池/模型/用量/积分构成/配置/请求事件/运行日志）全可用、配置页出现「限流与排队」、`request_logs` 200；twcn 上游 429（账号级限流，非本仓）与 opcd 200 对照组证明网关链路正常。

### 2026-12-11 — 本地修复：原版入口整页无数据（前端 API 基址注入静默失效）

- 现象（用户报）：`/admin/traework/` 打开有页面骨架但无任何数据。
- 根因：上游 2026-12-08 起把 fetch 收进独立的 `internal/panel/api.js`，`app.js` 只保留
  薄封装并显式传 `basePath: '/panel/api/'`（`api.js` 另有同值 `DEFAULT_BASE_PATH`）。
  本仓 vendor 注入 `PANEL_FETCH_REWRITE`（`fetch('/panel/api/` → `fetch('api/`）的锚点在
  app.js 中已不存在，`str.replace` 无匹配不报错 → **注入静默失效**；afree 挂载点在
  `/admin/traework/`（无 `/panel/api/` 路由），浏览器请求根路径 `/panel/api/*` 全部 404。
  （对照 xhxwork/loomy：上游未重构，仍是 `fetch('api/' + path)`，注入照常生效——故只有
  TraeWork 表现异常。）
- 修复（`scripts/vendor_misakano_panels.py`）：panel 前端基址改写扩到 app.js 与 api.js
  两种形态（`basePath: '/panel/api/'` → `'api/'`、`DEFAULT_BASE_PATH` 同改），并在改写后
  对两个文件断言不存在残留 `basePath:`/`fetch(` 形式的绝对 `/panel/api/`——锚点再漂移即
  `return 1` fail-closed，不再产出静默坏前端（教训：只做无校验的字符串 replace 会在上游
  重构后悄悄失效）。
- 方式：`python scripts/vendor_misakano_panels.py traework2api` 整树重建（253 文件，3 处
  改写），活树 diff 仅 `panel/app.js`、`panel/api.js` 各一行。
- 验证：`go build/vet` 全 GOALL 绿；`go test $GOALL -count=1` 84 包全绿（含
  `traework2api/internal/panel`）；本机容器（`afree-proxy:test-20261211-0326`）登录后
  实测 `GET /admin/traework/api/overview` 返回账号列表、下发 app.js 为 `basePath: 'api/'`。
- 同步纪律补充：`.agents/skills/sync-upstream/SKILL.md` 的前端基址注入条目已同步更新。

### 2026-12-10 — 上游核对（47cde36 零新增，零动作）

- 上游 `misakano7545/traework2api-panel` HEAD 仍 `47cde36`（2026-12-09 二次同步基线），零新提交；本次未重建。

### 2026-12-09（二次）— 64de0c0 → 47cde36（13 提交，Windows 系统托盘；vendor 重建零漂移）

- 上游 `misakano7545/traework2api-panel`：`64de0c0` → `47cde36`（上游合入 leonsong09 fork 的 Windows 托盘 12 提交 + waitDone 测试加强）。
- 变更面（8 文件 +1332/-11）：`cmd/server/desktop*.go` 托盘实现/测试/图标（仅上游独立部署的 `cmd/server` 使用，afree 无该入口、vendor 树不含 cmd/server）+ `internal/usage/usage.go` 新增 `SnapshotAt(now,...)`（托盘统计对齐同一时钟；`Snapshot` 行为不变）+ `go.mod`（`golang.org/x/sys` 提为直接依赖，**无新增模块**）。
- 方式：`scripts/vendor_misakano_panels.py traework2api` 整树重建（253 文件）；活树 diff 仅 `internal/usage/usage.go` 与 `go.mod`，本地补丁（`RoutingAllowed`/`AccountAddedHook`/lane-cap 测试夹具等）全部保留。
- 丢弃项：无（托盘属上游独立部署形态，不移植）。
- 验证：`go build/vet traework2api/...` 绿；`traework2api/internal/{usage,pool}` 测试通过；全量 GOALL 测试绿（含 -race internal/app）。

### 2026-12-09（补）— 车道上限测试泵竞态修复（vendor 测试夹具补丁，上游未修）

- 现象：CI run 48240828537（commit `d8acc9f`）的 `Test (race)` 失败：`TestQueueLaneCapShrinkDoesNotEvict`（`pool/queue_lane_cap_test.go:183`）报 `小上限持续生效时新请求仍应被拒，got pool: queue wait timeout`（5.01s）。同代码的下一次运行（`44f3183`）全绿。
- 根因：测试断言与租约泵竞态。`p.ReleaseLease(held)` 后 `a` 晋升、`awaitLease(a)` 返回并立即释放 `a`，泵可能在 `Waiters()==2` 检查之后立刻把 `b` 晋升为活跃租约；此时该车道等待者归零，按 `QueueLaneCap` 语义（按等待者计，不按活跃租约计）新请求允许入队，等 5s 后 `ErrQueueTimeout`。**产品语义正确，是上游测试的时序假设不稳定**。
- 修复：把「新请求仍被拒」的断言前移到释放 `a` 之前（`a` 占着车道、`b` 在队，状态确定）。纯测试夹具，运行时代码零改动。
- 脚本登记：`scripts/vendor_misakano_panels.py` 新增 `apply_traework_lane_cap_test_fix`（幂等、锚点唯一校验），re-vendor 不丢；上游 `main` 同文件仍为旧版（未修）。
- 验证：本地 `-race -count=40` 修复前复现 11 次（同一行同一错误）；修复后 `-count=100` 全绿；`traework2api/internal/pool` 包全量 `-race -count=3` 绿。

### 2026-12-09 — 57eb6d9 → 64de0c0（113 提交，含 leonsong09 fork 合并 96 提交；vendor 整树重建 + 锚点适配）

- CI 口径（2026-12-09 补）：`.github/workflows/docker-publish.yml` 的 shuffled 步骤收窄到主仓库 `./...`。原因：本树 vendor 的上游测试自身带顺序依赖（seed=1 实测 `TestApplyRuntimeSwapsAPIKey` 空缓存+无 Upstream 时 nil 解引用 panic；`TestChatStreamRotatesOnFirstFrameError` 依赖前序测试的缓存状态）。vendor 行为覆盖仍由 -race 步骤承担（本地全量 -race 绿）。

- 上游 `misakano7545/traework2api-panel`：源树 ff 至 `64de0c0`（2026-12-08 上游把 leonsong09 fork 的 main 合入，逐能力核过）。
- 方式：vendor 克隆重建（`scripts/vendor_misakano_panels.py traework2api`），253 文件。
- **吸收项（全部上游能力）**：
  - 新子包 `billing`（计费账单回补缓存命中）、`deviceproof`（tc 信封解密 + ECDSA P-256 设备证明 v3，20405 单列）、`keyquota`（Key 级配额/百分比）、`profile`（账号资料）。`PACKAGES` 同步扩这四包——漏加即 `go build` 报 "does not contain package"。
  - pool 重写：异步落盘（锁内快照 + 锁外单 writer）、版本化 state sidecar（`state_sidecar.go`，回滚安全/fail-closed）、多级选号管线（`selection.go` 三加权表 + 60s 份额窗）、并发三档闸（全池/账号/账号×模型 + 有界 FIFO 排队）、三族退避阶梯、延迟归因、模型级冷却可见。
  - 服务端：`AcquireLease` 统一取号（排队/429 语义）、`stream_recovery`（aggregate/hybrid）、realm 回退有向图（`egress.catalog_fail_open`）、按模型首字节超时、`/healthz/auth` 认证快照、请求事件页、账号诊断端点、账号备注/分组、签到双冷却与设备轮换。
  - 配置：`checkin_pending_window`（缺 dual 时 normalize fail-closed）、`async_state_save`、`selection_pipeline`、`queue_lane_cap` 等；rebuild 后 afree 侧 `SaveConfigPatch` 透传即可达，原版面板 `/admin/traework/` 可见，非死配置。
- **本地补丁重锚（均已登记脚本，re-vendor 不丢）**：
  - `RoutingAllowed` 反代开关从「pick 循环一处」扩为四路硬闸：`pickCandidatesLocked`、`canTakeLocked`（粘性命中）、`Acquire`（手工取号）、`AcquireIfHealthyModel`（粘性模型感知入口）——上游新增旁路不补就是「关掉反代的号仍被粘性/手工选中」。
  - `AccountAddedHook` 锚点随 `Add`/`SyncToDir` 新结构重写（新增 `adoptPendingSidecarLocked`/`wakeLocked`）。
  - `UnableForce` 全冷却兜底迁到 `AcquireLease` 的空候选分支（上游 handler 改走 `AcquireLease`），同时保留 `pickLocked` 一处（单测与其他 `Pick()` 调用方仍走它）。
  - 签到徽章（`CheckinDay`/`CheckinOK`）：`statusOf` 锚点随双冷却合并行重写；落盘字段从 `stateAccount` 迁到 `async_save.go` 的 `buildStateFileLocked`（上游把状态写盘整体迁到 async_save）。
  - 观测钩子 `AfreeAccountObserver`：handler 选号循环缩进由 2 tab 变 3 tab，锚点重写。
  - ProxyFor 出站分支：去掉与上游重复的 `if err != nil` 块，fail-closed 早退补 `cancel()`（vet lostcancel）。
  - 倍率筛选：`Limits` 锚点由「struct 尾部」改为 `SoftCooldownMax` 行（尾部新增了并发闸字段）；`ApplyLimits` 锚点去掉旧 `p.lim = cur` 尾（新函数在中间还有 DailyReqCap/并发闸赋值，提前赋值会吞掉后续）。
  - 上游新测试 `async_save_errseq_test.go` 的 `marker` 裸 slice 跨 goroutine 读写（12-08 引入）在 `-race` 下报竞争；脚本改为 `atomic.Pointer[[]byte]`（纯夹具、语义不变，CI 跑 -race）。
- **丢弃项**：无。
- **验证**：`go build` / `go vet` 全 GOALL 绿；`go test` 全 GOALL `-count=1` 与 `-race` 全绿；`traework2api/internal/pool` 单测（含 `TestPickAllCoolingUnableForce`）与 `-race` 通过；`gofmt` 干净。

### 2026-12-07 — 上游同步（源树 ff 至 57eb6d9 + vendor 三树重建 + 补登记闭环）

- TraeWork（`misakano7545/traework2api-panel` 主线，vendor 克隆重建线）：源树快进至 `57eb6d9`（readme reasoning_effort 交叉复验 + 头部骨架对齐），`vendor_misakano_panels.py` 整树重建（dry-run 双向 `differing: []` 达成）。
- **补登记（审计发现）**：a4558b22（UnableForce 全冷却兜底钩子）、OnlyRouter 维护闸（panel.go）、doJSONFor（S8）、CheckinDay 徽章注入锚点漂移重定位、chatStream 出口钩子（M2 第二处）此前直接手改活树未登记——re-vendor 会静默冲掉；本次全部锚点化进脚本，并给 vendor_one 加 gofmt 收尾（活树格式化惯例固化）。
- 验证：GOALL 全量 build/vet/test 79 包全绿 + `-race ./internal/app/`。


### 2026-12-04 — 生产 404：目录拉取瞬断回落静态表，`-max` 模型消失（stale-while-error）

- 现象：ZCode 会话中断，报 `model twcn:deepseek-v4.1-flash-max is not served by
  this gateway`（404，retryable=false）。生产日志同秒：`[models] 2 个账号拉模型表失败`、
  代理 11101/11111 `connection refused`、`model gate reject ... -> 404`。
- 根因：`fetchDynamicModels()` 全地区拉取失败返回 nil → `modelList()` 回落
  staticModels（裸名、无 `-max` 变体）；面板开着「筛选Max模型」时非 max 条目全部
  被过滤，整个 TraeWork 目录瞬间清空，在途 `-max` 请求被网关 `modelIsServed` 判 404。
- 修复（vendor 注入，`apply_traework_stale_catalog`）：对齐 WorkBuddy 的
  stale-while-error——失败/负缓存期内回放未超龄（`modelsServeStaleMax=1h`）的
  上次成功目录，只有冷启动或快照超龄才回落静态表；新增
  `server/afree_catalog_stale_test.go` 两条回归（失败回放、`-max` 变体不消失）。
- 同批修 vendor 脚本：9ac161f 误删 57 个顶层定义（`apply_*_pool_rewrites`、
  `TRAE_RATE_*`、`DISCOVERY_*`、`XHX_RATE_*` 等）而调用点仍在，脚本必 NameError；
  已从 9ac161f^ 按原顺序恢复，并补 TTL 注释同步改写（此前 re-vendor 后注释仍写 1h）。
- 验证：`python scripts/vendor_misakano_panels.py traework2api` 端到端重放成功，
  产出与活树除既有补丁外零漂移（pool.go 两字段位置差异为等价格式，已还原）；
  `go build ./...`、`go vet`、traework 全模块 + `internal/gateway`/`internal/traework`
  测试全绿。

### 2026-12-03 — 本地补丁：模型目录自动刷新（TTL 1h→10min + 强制刷新入口）

- 现象：面板/网关模型目录最长滞后 1 小时，与 WorkBuddy 的 10min TTL 不一致。
- 改动（vendor，`scripts/vendor_misakano_panels.py` 的 `apply_traework_models_refresh`
  幂等注入）：`server/handler.go` 的 `dynamicModelsTTL` 1h→10min；新增
  `(*Handler).RefreshModels()`（清空 fetched/lastFail 后立即重拉）。
- afree 侧：`internal/traework.RefreshModels()` 包装；`internal/app/misakano_models.go`
  启动即刷 + 每 5 分钟刷三平台（other/freepi 同款节奏）。
- 验证：traework 全模块测试通过；re-vendor 锚点登记。

### 2026-12-01 — 本地补丁：模型倍率筛选（vendored 注入，需求 4，参考 wb 同语义）

- 上游 `misakano7545/traework2api-panel` 无此特性，属 afree 本地补丁，全部经
  `scripts/vendor_misakano_panels.py` 的 ANCHOR/REWRITE 注入，re-vendor 可重放。
- 语义（照 wb `matchesModelRateFilter`）：倍率 ≤ 阈值+1e-9 放行；0 = 只列免费；
  倍率缺失（`Rate=nil`）≠ 免费一律隐藏；分域——`realm==auth.RealmCN` 走
  `pool.model_rate_filter_cn`，否则走 `pool.model_rate_filter_global`，默认均 0.2。
- 注入落点三处：①`config.go`（cmd/server 拷贝件）Pool 双字段 + 默认值；
  ②`pool/pool.go` Limits 加 `ModelRateFilterCN/Global` + DefaultLimits + ApplyLimits
  热改（`>= 0` 判定——显式 0 必须生效，同 ExpiringSoon 先例）；③`server/handler.go`
  modelList 动态分支 append 前过滤（continue 同时跳过 twin max 变体；静态回落表
  无倍率信息不筛）。
- afree UI：`internal/traework/panel_tab.html` Pool 组加 CN/Global 两个下拉
  （`data-tw-path="pool.model_rate_filter_*"`，选项 0/0.1/0.2/0.3/0.5/1）。
- 验证：`python scripts/vendor_misakano_panels.py` 从上游源树重放产出与活树
  零漂移；二次执行幂等零变化；go build 全绿。
- 后续（同日）测试缺口：nil-隐藏语义使 `server/max_context_test.go` 的
  `installCatalog` 假夹具（`Rate=nil`）被新过滤整体隐藏，20 个既有测试报
  unknown model；helper 统一补 `Rate=&0`（显式设 Rate 的夹具保留原值），
  三模块测试复绿。同批 vendor 树 9 文件 gofmt 纯格式对齐，re-vendor 被上游
  原版覆盖属预期，无语义。

### 2026-11-30 — 平台基线变更：XCool-603/trae2api → misakano7545/traework2api-panel

- 基线：旧线 `XCool-603/trae2api`（`modules/trae2api/` vendor 树 + `internal/trae/` 域包，
  对外前缀 `tacn:`/`tagb:`）随平台下线**全部移除**，数据目录 `data/trae2api/` 直接删除
  （凭据格式为 EC P-256 设备密钥快照，与新引擎 JWT auth 文件互不兼容，无迁移路径，用户定直接删）。
- 新线：`misakano7545/traework2api-panel`（Sliverkiss/traework2api 延续分支，wb 同族面板，
  本地克隆 HEAD `57eb6d9`）。**vendor 克隆重建**（`scripts/vendor_misakano_panels.py`）：
  整树拷贝 `internal/` 到 `modules/traework2api/internal/`，独立 module（module 路径
  `traework2api`，import 零改写）；根门面 `modules/traework2api/afree_bridge.go` 为唯一消费面。
- 对外前缀：`twcn:`/`twgb:` → 引擎 `cn:`/`intl:`（用户定，区别于旧 `tacn:`/`tagb:`）。
- afree 本地化注入（vendor REWRITES 幂等登记）：panel app.js fetch 基址
  （`/panel/api/`→`api/`）、upstream host 发现出站钩子（`DiscoveryHTTPClient`）、
  pool 反代开关钩子（`RoutingAllowed`，pickLocked 候选过滤）、新增身份钩子
  （`AccountAddedHook`，仅 routing 表无既有记录时落 false——重启重放不覆盖用户设置）。
- 域包 `internal/traework/`：装配（config 落 `data/traework/config.json`，APIKey 恒空）、
  进程内管道分发、路由表住 `traework-config.json`（routing/useProxies）、面板挂载
  `/admin/traework/`（挂载层补 `RemoteAddr` 环回地址——vendor 面板空密钥本机闸在
  容器网桥环境下需要它，已修）。
- 模型目录翻译兼容裸名：vendored `modelList()` 动态拉取失败时回落 staticModels（裸名），
  引擎 `resolveModel` 口径裸名=cn 域，网关侧按同口径翻译为 `twcn:`（2026-12-01 修）。
- 验证：go build/vet/test 全绿；i18n/endpoint 审计 0 缺口；浏览器视觉验证三页面渲染、
  真实对话请求（twcn:glm-5.2）200、统计桶/用量观测正常。

### 2026-11-23 — 复核（XCool 零新提交；Trae2api-cn 副线 1 新提交零吸纳）

- **XCool-603/trae2api**：main 仍 `b63408d`（0.2.6），与基线一致，未合并。
- **Trae2api-cn 副线**（helper 比对 + 逻辑评估）：上游 main 推进 `5c87d6c` → `f6eeeba6`（2026-11-22，"harden Trae model tools and 1M max routing"）：
  - `web_login.py` **未触及**（15 文件改动全在 src/ 与 tests/），内嵌脚本基线不变，无需跑 helper 比对。
  - **零吸纳**：改动为其 Python 自研特性硬化——max_mode（1M opt-in）的 live detail 派生（model_detail_list `__max` 后缀 + prompt budget）、access identity_list 闸、跨传输 fallback 禁用、异常 SSE 错误帧。本仓 TraeWork 行为面由 XCool vendor 承接，vendor 树已有同等概念（`traectl/models.go` MaxMode 字段 + context_windows 动态下发 + 1048576 静态窗口），Python 侧加固不可跨语言移植。
  - **副线基线推进：`5c87d6c` → `f6eeeba6`。**

**2026-11-04 起上游换线**：`XCool-603/trae2api`（vendor 三方合并线，见下方 2026-11-04 条目）；`autumnsentiment/Trae2api-cn` 仅剩 helper 脚本比对。切换点 tag：`last-trae2api-cn`(49ec6be)。

上游(历史线):`autumnsentiment/Trae2api-cn`(Trae CN / Trae Solo CN 模型反代,Python,MIT)。**这条线不是 vendor/merge 关系**:上游是 Python 全栈,本地 `internal/trae/` + `internal/app/trae.go` 是 Go 重写,行为跟随上游协议;唯一逐行移植的产物是内嵌的本机授权助手 `web_login.py`(`internal/trae/helper_script.go`),只有它需要跟上游比对。2026-10-27 的 cline-proxy 合并未涉及本线。

### 2026-11-21 — 复核（两条上游均零新提交）

- **XCool-603/trae2api**：main 仍 `b63408d`（0.2.6），与基线一致，未合并。
- **Trae2api-cn 副线**（helper 比对）：上游 main HEAD 仍 `5c87d6c`（v1.0.11），零新提交，基线不变。

### 2026-11-19 — 复核（两条上游均零新提交）+ helper 比对脚本锚点修复

- **XCool-603/trae2api**：`sync_trae2api.py --pull` 报 Already up to date，main 仍 `b63408d`（0.2.6），与基线（2026-11-10）一致，未合并。源树 WIP 仍为合法白名单形态（chat.go/server.go 修改 + textcall 新增）。
- **Trae2api-cn 副线**（helper 比对）：上游 main HEAD 仍 `5c87d6c`（v1.0.11），tar 包解包比对 exit 0（内嵌 web_login.py 逐行一致），基线不变。
- **脚本锚点修复（本仓侧，非上游变更）**：`check_trae_helper.py` 的 LOCAL 路径仍指 P3e 迁移前的 `internal/app/trae2api_helper_script.go`（该轮迁移把模板挪到 `internal/trae/` 且变量改名 `helperScriptTpl`→`HelperScriptTpl`，脚本 MARKER 锚点没跟上，报 MISSING/MARKER not found）——LOCAL 改指 `internal/trae/`、MARKER 改 `const HelperScriptTpl = \`，实测 exit 0。PROJECT.md 与 sync-upstream skill 文档同步改口（历史条目里的旧路径保留不动）。

### 2026-11-14 — 复核（无更新）+ 台账去重

- **XCool-603/trae2api**：origin/main 仍 `b63408d`，与基线（2026-11-10）一致，无新提交，未合并。
- **Trae2api-cn 副线**（helper 比对）：上游 HEAD 仍 `5c87d6c`（v1.0.11，2026-11-05），`check_trae_helper.py --upstream-dir` exit 0（内嵌 web_login.py 逐行一致），基线不变。
- 台账勘误：本轮发现下方 2026-11-10 条目存在**逐字重复副本**（意外双写，内容完全一致零信息损失），已删除其一——不属"删改历史结论"，重复条目本身是数据缺陷。

### 2026-11-10 — 8bc4843 → b63408d（1 提交，0 冲突）

上游 `b63408d`：Trae 邀请码+新手奖励体系（server/invite.go + traectl/invite.go，UG 链路经 postUGBody→Store 注入 client，出口接管覆盖）、Anthropic 流式/thinking 增强、console 邀请 UI。`internal/cmd/invite` CLI 不在 vendor 12 子包内且无 vendored 引用方，不引入。invite 出站已核走 s.httpClient()，无裸直连漏接。

**补丁治理（重要教训）**：`trae2api-afree.patch` 按新基线重生成——旧补丁针对 6a861d9 时代；2026-11-07 同步时 theirs 侧因源树 WIP 跳过补丁、`git apply` 对 8bc4843 干净归档从未被验证，本次 base 侧（archive(8bc4843)）patch 失败暴露该盲区。新补丁=源树 WIP 相对 b63408d 的未暂存 diff（chat.go 两版间未变、server.go hunk 上下文两版兼容）。另：源树 WIP（textcall 四件套）与上游 server.go 同文件阻塞 ff 拉取，按纪律 pathspec stash→ff→pop（stash list 清零核对）。`vendor_trae2api.py` 的 save_baseline 顺带钉 LF。

版本 0.2.6 两版一致。验证：build/vet 全绿，internal/trae2api/... 与 internal/app/ 测试全过。

### 2026-11-10 — helper 比对线：基线推进 v1.0.10/bb7b659 → v1.0.11/5c87d6c

上游唯一增量 `5c87d6c`（v1.0.11，2026-11-05）未改 `web_login.py`：tar 包（main HEAD=5c87d6c）比对 exit 0 逐行一致。`trae-helper-baseline.json` 登记 v1.0.11/5c87d6c（2026-11-05）。引擎层 v1.0.11 变更已于 2026-11-08 评估为零吸纳（Go 引擎退役，行为面由 vendored XCool 版承接），本次无新增评估项。

### 2026-11-09 — vendored textcall 30 上限补齐（本地修复，非上游同步）

- 背景：网关层 `internal/textcall`（`DefaultMaxPerResponse=30`，防病态模仿一口气吐数百个调用）与 vendored `internal/trae2api/server/textcall.go` 最初无上限内层转换并存——343 个内层调用下网关自然空转、客户端已卡死（`d0856c2` 上移时遗留缺口）。
- **修复**：`server/textcall.go` 补 `defaultTextCallMax = 30`（与网关同值），`textCallFilter.feed` 与 `extractTextToolCalls` 双路径一致，超限按正文放行（内容不丢）。两层互不重复计数——trae 内层先转，网关对已结构化响应无文本可转。
- **合并提示**：`server/textcall.go` / `textcall_test.go` 在 `PRESERVE_RELATIVE`（afree 自有文件，re-vendor 原样保留），下次 vendor/sync re-vendor 时自动保留；`scripts/vendor_trae2api.py` 头注释与 `PROJECT.md` §5b 已登记此改动。若将来删除 PRESERVE 兜底，必须同步把上限补进 REWRITES，否则上游无上限版本会绕过网关保险丝。
- **验证**：`go test ./internal/app/ -count=1` 与 `go test ./internal/trae2api/server/ -count=1` 全绿；镜像 `test-20261109-0115` 部署。

**2026-10-28 核对**：上游最新 tag 仍为 `v1.0.10`（`bb7b659`），与 2026-10-27 同步基线一致，本线无新版本，本次未涉及上游同步。**2026-10-29 复核**：仍为 `v1.0.10`，无新版本。**2026-10-30 复核**：仍为 `v1.0.10`（tags API 与 main HEAD 均为 `bb7b659`），无新版本，本次未涉及上游同步。**2026-10-31 复核**：仍为 `v1.0.10`，无新版本，本次未涉及上游同步。**2026-10-31 二次复核**：仍为 `v1.0.10`（main HEAD `bb7b659`），helper 比对 exit 0，本次未涉及上游同步。**2026-11-02 复核**：仍为 `v1.0.10`（tags API 与 main HEAD 均为 `bb7b659`），无新版本，本次未涉及上游同步。

### 2026-11-05 — 双线复核（XCool 主线无更新；Trae2api-cn 副线 v1.0.11 评估 + helper 比对）

- **主线**：`XCool-603/trae2api` main 仍为 `6a861d9`（= vendor 基线，源树 fetch 后 `git log 6a861d9..origin/main` 为空），无新提交，vendor 树零改动。
- **副线**：`autumnsentiment/Trae2api-cn` main 推进到 `5c87d6c`（v1.0.11；基线 `bb7b659` = v1.0.10）。逐条评估：
  - `release v1.0.11`（cache accounting + reasoning controls + 企业入口实验）、`align account entitlement concurrency`、`prevent empty responses and retry storms`、`stabilize concurrent streaming`、`make native tool streams valid and parallel` 等全部是 Python 引擎层修复——本仓 Go 引擎已随 2026-11-04 换线删除，对应行为面由 vendored XCool 版承接（其自带分级冷却/熔断/流中空闲监控），**无吸纳价值**。
  - `web_login.py`（helper 比对线唯一职责）：`check_trae_helper.py` **exit 0**，上游该文件自基线以来逐行未变，`trae-helper-baseline.json` 不推进。
- 工具修正：`check_trae_helper.py` 的本地路径仍指旧引擎 `internal/trae/helper_script.go`（2026-11-04 换线遗漏），已改指 `internal/app/trae2api_helper_script.go` 并实测 exit 0。
- 验证：本线零代码改动（除上述脚本路径修正）。

### 2026-11-07 — 6a861d9 → 8bc4843（2 提交，0 冲突；跨域容灾恒关约束）

- merge 随 ceae988 落库。上游：8bc4843 SSE 流未断流卡顿/限流假死修复+实时终止与无缝容灾；9eece39 跨版本域自动容灾（cross_realm_failover，上游默认 true）。
- **afree 约束（§5b 清单新增）**：CrossRealmFailover 在 `traeApplyAfreeConstraints` 恒关——vendored 引擎内部"CN 耗尽悄悄切 Intl"绕过本仓库域透传契约（trae:=CN / trae-intl:=Intl，0a584b6 域级过滤 + intl 关闭直接拒绝），Intl 额度会被 CN 请求悄悄消耗。需要 Intl 容灾由下游显式调 trae-intl: 模型；面板不暴露该开关（死配置判据）。
- 工具修正：vendor_trae2api.py SOURCE_ROOT 失效路径（trae2api-xcool→trae2api，正斜杠避 `	` 转义——SKILL.md 旧文档 tab 字符之谜即此坑）。源树 WIP（textcall 四件套）pathspec stash -u → pull --ff-only → pop 干净合入。
- 验证：trae2api 12 包 + app 全量绿；基线 seal `8bc4843`。
- 副线 Trae2api-cn：main 仍为 `5c87d6c`（v1.0.11）无新提交，helper 比对结论沿用 2026-11-06（exit 0）。

### 2026-11-04 — 上游切换：autumnsentiment/Trae2api-cn（比对线）→ XCool-603/trae2api（vendor 三方合并线）

里程碑：切换点已打 tag `last-trae2api-cn`（指向 49ec6be，远程与 `v0.9.0-harvest` 并列两枚里程碑 tag；切换前的最后一版旧线实现）。

- 新上游:`XCool-603/trae2api`(Go、纯标准库零依赖、MIT,26 commits @ `6a861d9` = v0.2.6+9074 退避修复)。与旧上游 Trae2api-cn **无 fork 关系**(独立实现,架构参考同作者 workbuddy2api)。
- 移植方式:**vendor 整树拷贝**(workbuddy 同款机制)——`scripts/vendor_trae2api.py` 把上游 `internal/` 12 个子包拷入 `internal/trae2api/`(排除 desktop/cli/cmd,反向 grep 证实核心包不 import 它们),import 前缀重写 `trae2api/internal/` → `afree-proxy/internal/trae2api/`;`scripts/sync_trae2api.py` 三方合并(基线 `scripts/trae2api-vendor-baseline.json` = `6a861d9` / v0.2.6),源树允许 textcall 四件套 WIP 例外(超出清单拒同步)。
- 上游本地修复保留:另一会话 2026-11-04 实测的文本工具调用兜底 + 4001 空片段修复(`internal/server/chat.go`/`server.go` 改动 + 新文件 `server/textcall.go`/`textcall_test.go`),以 `scripts/trae2api-afree.patch`(9 hunks)随 vendor 对干净树重放,新文件走 PRESERVE_RELATIVE;补丁对干净父提交 135ac11 实测可应用。
- afree 桥接注入(vendor 幂等改写,均为 vendor 包内函数变量,上游原样 nil = 上游行为):出口接管 `traectl.StoreHTTPClient`(主/备绑定 fail-closed + 走池开关,chat/续期/额度/签到四路全收口于 Store 层两个 client 构造点)、反代开关 `pool.RoutingAllowed`(healthyLocked 过滤,维护任务不受影响)、新增身份默认禁用 `accountstore.AccountAddedHook` + `pool.Account.SetLabel`、console 挂载基址 `/admin/trae2api/api`(app.js fetch 前缀改写 + 契约测试候选路径)。
- 旧引擎 `internal/trae/`(13 文件,Trae2api-cn 的 Go 重写)整体删除;helper 资产(web_login.py 模板 + web-auth 入库)迁 `internal/app/trae2api_helper.go`/`trae2api_helper_script.go`;入库改为现场铸造 EC P-256 设备密钥 + 数字设备 ID/机器 ID 补齐快照后走 vendored import 端点(同步结果 + registerAccount 热加池);裸 JWT 无 refreshToken 拒绝(新引擎 Validate 硬校验,续期协议需设备私钥)。`scripts/check_trae_helper.py` 比对线保留(模板逐行未动)。
- 网关格局:trae:/solo: 常驻 + trae-intl:/solo-intl: 随上游 intl 配置透出,**模型名透传零翻译**;Test 按钮沿用上游设计(额度连通性验证,探测模型下拉移除);选号为上游权重调度(idle/额度/余额感知,手动重排序端点移除);面板重构三区(凭据列表/Trae 配置/模型目录)+ 右上角"原版入口"(`/admin/trae2api/`)。
- 备份:trae 段改 `{config, routing, accounts}` 形态;旧引擎形态导入时报错忽略(不迁移决定,存量 `trae-config.json`/`trae-state.json` 留盘作废)。
- **移植后实测（真账号，2026-11-04 凌晨）**：克隆 `trae2api-xcool` 的便携快照（trae-cn-2745955326105609）文件级迁入 `data/trae2api/accounts/` 即入池；签到真实成功（+200 积分 5176→5276）、Test 额度连通 1403ms、**E2E chat 经绑定 EUserv 出口真实回复**（`trae:Doubao-Seed-Code` 0.06x，credit_cost 与目录倍率同源，[req] 日志账号列接通），代理健康 EUserv 25/25 全成功——出口钉定/模型名透传/引擎真实调用全链路实证。
- **实测抓出并修复两个桥接缺陷**：①`trae2apiAccountStates` 持 traeRoutingMu 调 Pool().List()——List→Status→healthyLocked→RoutingAllowed 钩子重入 routing 锁自死锁（有账号后必现，/v1/models 与后台 Pool.Save 全堵死）；修复=先锁内取快照再查池，锁序回归测试 `TestTrae2apiBridgeLockOrder`（-race 并发三路径）。②config/update 漏了网关域校验（OAuth-only 域 api.trae.cn 作网关必失败——旧引擎 normalize 判据未随迁）；补 `trae2apiValidateGateway` + 测试。③routing 显示口径修正：AccountStates 用 traeRoutingGet（查表缺失=启用）而非 map 零值，面板显示与实际路由判定一致。
- **换线后全平台三轮实测（2026-11-04 凌晨~上午）**：①trae 全场景 69 例（参考另一会话 trae2api-diag 的 turn2 四形态/误伤防护/三模型复现种子）+复测 +CN 域干净终扫 18/18——另一会话对上游的 textcall 兜底+4001 空片段修复经 afree 网关实证无回归；`max_tokens=1` 上游稳定 3003（引擎边界，忠实透传）。②全平台 65 目标扫描+newapi 全链路 3/3——实测抓出并修复两处桥接缺口：`/v1/models` 域级可路由过滤（vendored 四域渠道恒全建，0 账号域此前照透、调用全撞 no_account；铁律：列出来的必须调得通）、openrouter/zen 永久错误模型级自动拉黑（cline 有 404/计费双哨兵、在先，OR 404 下线×2+403 agentic×2+400 decisions 端点×1、zen RegionError×2 此前零接线；判据对照铁证：key 级 403 绝不拉黑）。端到端：撞 404 模型即摘除目录、正常模型零误伤（`0a584b6`+`178a3f5`)。
- 验证:`go build ./...`、`go vet ./...` 全绿;`go test ./internal/app/ ./internal/trae2api/... -count=1` 全 ok(12 vendored 包 + app,含上游 server 包的 console 契约闸——vendor 布局候选路径已适配);三方合并演练(基线=父提交 135ac11)报告 2 文件直接合并 0 冲突;i18n 双向审计 0 缺失。

### 2026-10-27 — v1.0.9 (db189e2) → v1.0.10 (bb7b659)

- 基线:上游最新 tag `v1.0.10` = `bb7b659`(2026-10-23,`fix: align account entitlement concurrency and model capabilities`),登记于 `scripts/trae-helper-baseline.json`
- 比对范围:`internal/trae/helper_script.go` 内嵌 `web_login.py` vs 上游 `web_login.py`
- 比对前差异(2 处,均为注释/文档字符串,功能代码无差异):用法行 `[--relay http://<relay>]` 落后于上游 `[--relay http://<relay-host>:<port>]`;缺 `# ---- 部署默认值` 一行注释
- 处理:以上游 `web_login.py` 重建内嵌模板,仅把 `DEFAULT_RELAY_URL = "http://127.0.0.1:8000"` 换成 `__RELAY_URL__` 占位符、按 Go raw string 规则转义反引号;结果为 line-identical(482 行)
- 判据(可复现):`python scripts/check_trae_helper.py --upstream-dir <上游解包目录>` → exit 0;负向测试(向上游追加一行注释)会 exit 1 并打印 unified diff
- 上游取包:`curl -sSL -x socks5h://127.0.0.1:10808 -o /tmp/trae-up.tar.gz https://codeload.github.com/autumnsentiment/Trae2api-cn/tar.gz/refs/heads/main`(该代理链上 `git clone` 常被 TLS 中断,tar 包稳)
- Go 侧行为核对(无机械基线,按上游 release notes 抽查 v1.0.9 / v1.0.10 要点):
  - 已具备:空响应不伪装成功(`internal/app/trae.go:508-512`,对应上游"空流/仅结束帧/纯空白返回明确错误");9074 设备维度换 ID + 代际递增(`internal/trae/checkin.go:20-27`);容量/限流码族 3004 / 4008 / 4011 / 429(`internal/trae/client.go:1177`)
  - **已知架构差异(非缺陷,未跟进)**:上游 v1.0.10 把并发槽做成账号级 entitlement 池(`quota.solo_agent_parallel_limit` + reservation 幂等回收、按账号积分优先调度);本地是全局信号量 `MaxConcurrency`(默认 8,`client.go:1528-1577`)+ 账号 pick 策略(`credit_priority` / `round_robin`,`pool.go:24`)。目标相同(不超上游容量)、粒度不同;要对齐需重写调度层,当前未列计划
  - 未逐条核对项:上游 v1.0.9 的长历史增量前缀哈希、图片压缩跳过、Remote 首错误事件保留等性能与边界优化——本地 Go 实现路径不同,无法机械比对,仅在出现对应症状时回看
- 验证:`go build ./...` OK、`go test ./internal/trae/ -count=1` ok
- 生产部署:镜像 `afree-proxy:prod-20261027-36` 重建容器 `afree`(`--restart always`、`-p 3457:3457`、`-v D:/DockerApp/afree:/app/data`);env 从旧容器继承,哈希 `b54013375c12…` 与旧容器一致;`Up (healthy)`;`GET /`→302、`GET /v1/models`→200;容器内二进制 `grep -ac "部署默认值"` / `"relay-host"` 均命中 1 处,确认 v1.0.10 脚本已编入

### 2026-11-27 — vendor 零更新 + helper 基线推进 5c87d6c → f6eeeba

- vendor 主线：上游 XCool-603/trae2api 仍为 `b63408d`（0.2.6，2026-11-09），无新提交，本次未涉及。
- helper 比对线：上游 Trae2api-cn HEAD `f6eeeba`（2026-11-22，"harden Trae model tools and 1M max routing"，600+ 行 Python：live catalog descriptor 解析 context_window dev/max 两档 + 模型工具加固 + Kimi K3 系支持）。**未动 web_login.py**：`check_trae_helper.py` exit 0（内嵌脚本逐行一致）；`scripts/trae-helper-baseline.json` 登记至 f6eeeba。副线评估**零吸纳**：1M 路由依赖 Trae2api-cn 自身的 descriptor 采集架构，本仓 TraeWork（XCool Go vendor）无对应移植面（grep 无 context window/模型能力路由概念）；若真出现 1M/工具行为差异，应经 XCool 主线或本仓实测触发再议。

### 2026-11-28 — 复核（两条上游均零新提交）

- vendor 主线：XCool-603/trae2api 仍为 `b63408d`（0.2.6，2026-11-09），无新提交，本次未涉及。
- Trae2api-cn：HEAD 仍 `f6eeeba`，helper 比对基线沿用 2026-11-27（上游未动 web_login.py，无需重跑）。

## xhxwork

### 2026-12-26 — 上游核对（0a13c1a 无新提交，零动作）

- misakano7545/xiaohuanxiong2api-panel HEAD 仍 0a13c1a（ls-remote 实测），零新增，本次未涉及上游同步。

### 2026-12-25 — 上游核对（0a13c1a 无新提交，零动作）

- misakano7545/xiaohuanxiong2api-panel HEAD 仍 0a13c1a（ls-remote 实测），无新提交；vendor 树未动。


### 2026-12-24 — 上游核对（0a13c1a 无新提交，零动作）

- misakano7545/xiaohuanxiong2api-panel HEAD 仍 0a13c1a（ls-remote 实测），无新提交；vendor 树未动。


### 2026-12-23 — 上游核对（0a13c1a 无新提交，零动作）

- misakano7545/xiaohuanxiong2api-panel HEAD 仍 0a13c1a（ls-remote 实测），无新提交；vendor 树未动。

### 2026-12-20 — 上游核对（0a13c1a 无新提交，零动作）

- misakano7545/xiaohuanxiong2api-panel HEAD 仍 0a13c1a，与基线一致，零新增（ls-remote 实测）。

### 2026-12-19 — 上游核对（0a13c1a 无新提交，零动作）

- misakano7545/xiaohuanxiong2api-panel HEAD 仍 0a13c1a，与基线一致，零新增（ls-remote 实测）。

### 2026-12-18 — 上游核对（0a13c1a 无新提交，零动作）

- misakano7545/xiaohuanxiong2api-panel HEAD 仍 0a13c1a，与基线一致，零新增（ls-remote 实测）。

### 2026-12-17 — 上游核对（0a13c1a 无新提交，零动作）

- 上游 misakano7545/xiaohuanxiong2api-panel HEAD 仍 0a13c1a（2026-12-07 同步基线，经代理 ls-remote 直查确认），零新提交；本次未重建。


### 2026-12-16 — 上游核对（0a13c1a 无新提交，零动作）

- 上游 `misakano7545/xiaohuanxiong2api-panel` HEAD 仍 `0a13c1a`（2026-12-07 同步基线，经代理 `ls-remote` 直查确认），零新提交；本次未重建。

### 2026-12-14 — 上游核对（0a13c1a 无新提交，零动作）

- 上游 `misakano7545/xiaohuanxiong2api-panel` HEAD 仍 `0a13c1a`（2026-12-07 同步基线，经代理 `ls-remote` 直查确认），零新提交；本次未重建。

### 2026-12-10 — 上游核对（0a13c1a 无新提交，零动作）

- 上游 `misakano7545/xiaohuanxiong2api-panel` HEAD 仍 `0a13c1a`（2026-12-07 同步基线），零新提交；本次未重建。

### 2026-12-09（二次）— 上游核对（0a13c1a 无新提交，零动作）

- 上游 `misakano7545/xiaohuanxiong2api-panel` HEAD 仍 `0a13c1a`（2026-12-07 同步基线），零新提交；本次未重建。

### 2026-12-09 — 上游核对（0a13c1a 无新提交，零动作）

- 上游 `misakano7545/xiaohuanxiong2api-panel`：HEAD 仍为 `0a13c1a`（2026-12-07 同步基线），无新提交；本次未重建。

### 2026-12-07 — 上游同步（源树 ff 至 0a13c1a + vendor 重建 + S8 补登记）

- xhxwork（`misakano7545/xiaohuanxiong2api-panel` 主线，vendor 克隆重建线）：源树快进至 `0a13c1a`（前端设计语言对齐 + 共享原语对齐 httpauth/safefile），`vendor_misakano_panels.py` 重建（dry-run 双向零差异）。
- **补登记（审计发现）**：UnableForce 钩子（a4558b22）、OnlyRouter 维护闸、doFor/doJSONFor 拆分（S8，目录/换票与 chat 同出口）+ models.go doFor 调用——此前活树手改未登记，全部锚点化。
- 验证：同上全量绿。


### 2026-12-04 — 生产故障：目录刷新 401 且失败不可见（预刷新令牌 + 错误透出）

- 现象：生产 xhx 模型目录每轮刷新失败，但 catalog 层零日志（`Refresh: ... return nil`），
  面板手动刷新回 `200 + refreshed:0`，无法区分凭据失效与上游不可达。
- 根因（只读取证）：两账号 access_token 均未过期，上游对 `model_catalog`/
  `user_info`/`bills` 一律 401 `AUTH_AUTHORIZATION_VERIFY_FAILED`——会话被上游吊销；
  代码侧目录路径从不预刷新令牌，与 chat 路径（attempt 内预刷新可自愈）行为不一致。
- 修复：`internal/xhxwork.RefreshModels()` 拉目录前 `RefreshTokenIfNeeded(refreshSkew=
  10min)`，换票后 `SaveAtomic` 落盘（refresh_token 轮换）；返回 `(n, error)`，
  refresher 与面板端点上抛错误（`internal/app/catalog_refreshers.go`、
  `handleMisakanoModelsRefresh`，失败 502）。**生产账号仍需人工重新登录**。
- 验证：`go build ./...`/`go vet ./...` 全绿；域包测试通过；本机容器冒烟可见
  `[catalog] xhxwork refresh failed: ... 401 authorization_verify_error` 与手动 502 原话。

### 2026-12-03 — 模型目录自动刷新 + 备份运行态（afree 侧）

- 目录：`internal/xhxwork.RefreshModels()`（Peek 账号 + `Upstream.RefreshModels(force)`
  + 返回 Catalog 条数），由 `internal/app/misakano_models.go` 启动即刷、每 5 分钟刷。
- 备份：`internal/app/misakano_backup.go` 导出/导入新增引擎 `state.json`
  （额度/冷却/签到等账号事实）与 `usage.jsonl`（token/最近使用，仅“导入统计”勾选时
  回放）；导入先停三平台旧池、写盘后重启并重挂出口，避免旧池 flusher 覆盖导入值。
- 验证：xhxwork 域包与 xhx2api 全模块测试通过。


### 2026-12-02 — 本地补丁：扫码登录二维码相对路径（afree 挂载 404）

- 现象：afree 面板「添加账号 → 二维码」加载失败 HTTP 404；本机单独部署正常。
- 根因：vendor 面板 `loginQrStart` 返回绝对路径 `/panel/api/login/qr.png`，
  前端 `fetch(d.png)` 原样请求；afree 把源面板挂在 `/admin/xhxwork/` 下，
  `/panel/...` 落到 afree 根路径无路由。独立部署页面就在 `/panel/`，故不触发。
- 修复：`internal/panel/app.js` 把 png 地址改成相对页面的 `api/...`
  （`d.png.replace(/^\/panel\//, '')`）——独立部署与 afree 挂载都成立。
  服务端返回值与 Go 测试不变（`panel_api_test.go` 仍断言绝对路径）。
- 该改动在 vendor 树内，已登记为 `scripts/vendor_misakano_panels.py` 的
  `XHX_QR_FETCH_ANCHOR/REWRITE`（幂等，re-vendor 可重放）。

### 2026-12-01 — 本地补丁：模型倍率筛选（vendored 注入，需求 4，参考 wb 同语义）

- 上游无此特性，afree 本地补丁，经 `scripts/vendor_misakano_panels.py` 注入。
- 单域（小浣熊 realm 恒 cn）：`Pool.ModelRateFilter`（默认 0.2）。倍率取自目录条目
  `credits`（形如 `"x0.5"`），helper `afreeRatePass` 用 `fmt.Sscanf("x%g")` 解析，
  解析失败一律隐藏（缺失 ≠ 免费，宁缺毋滥）；阈值走 `pool.Limits` 快照
  （ApplyLimits `>= 0` 热改，显式 0 生效）。
- 过滤双点：`modelList`（/v1/models）与 `Models`（面板模型页）同判定。
- afree UI：`internal/xhxwork/panel_tab.html` Pool 组加单下拉
  （`data-xhx-path="pool.model_rate_filter"`）。
- 验证：vendor 脚本重放零漂移、幂等两轮、go build 全绿（同 TraeWork 批）。

### 2026-11-30 — 立线：misakano7545/xiaohuanxiong2api-panel

- 上游：`misakano7545/xiaohuanxiong2api-panel`（workbuddy2api 严格派生，只换上游适配层，
  本地克隆 HEAD `0a13c1a`）。**vendor 克隆重建**（同 `scripts/vendor_misakano_panels.py`，
  `modules/xhx2api/`，module 路径与上游一致 import 零改写；根门面 `afree_bridge.go`）。
- 对外前缀 `stxhx:` → 引擎 `cn:`（小浣熊单站点，realm 恒 cn）。
- afree 本地化注入与 traework 同清单（panel fetch 基址、pool 两钩子）。
- 域包 `internal/xhxwork/`：装配、路由表住 `xhx-config.json`、面板挂载 `/admin/xhxwork/`。
- 验证：同 TraeWork 批（构建全绿、审计零缺口、真实请求 stxhx:raccoon-8c4485 200）。

## WorkBuddy

### 2026-12-31 — 嵌入模式空 listen 被 normalize 补成 ":" 触发 #458 拒绝加载（生产事故修复；上游未移动 a972061）

- 事故：生产拉取含 #458 校验的镜像重启后 WorkBuddy 子系统装配失败，面板配置/账号接口全 404、账号显示 0（账号数据未丢）。根因：afree 落盘形态 listen=""，config.Load 先 normalize 把无冒号的空串补成 ":"，insecureKeyError 见到的已非空串，判非回环监听 + 空 api_key 拒绝加载；2026-12-29 嵌入适配只放行了空字符串、且只测校验函数，未测文件形态完整 Load。
- 修复：normalize 裸端口补冒号加 c.Listen != "" 守卫，空 listen 保持为空；scripts/vendor_workbuddy.py 同登记重放锚点；新增回归测试 TestLoadEmbeddedEmptyListen（{"listen":"","api_key":""} 完整 Load 成功且 listen 保持空），先红后绿。同类扫查：traework/xhxwork 的 normalize 空 listen 回落默认端口且无 #458 校验，不受影响。
- 验证：见提交说明（InstaBox GOALL build/vet、go test、相关包 -race、三审计）。

### 2026-12-30 — bca97c3 → a972061（17 提交；14024 模型池限额冷却 + 签到 429 补签 + 归档缺片容错 + Linux 登录身份 + 设备令牌供给器加固 + x/net 安全升级；vendor 三方合并 1 冲突手工并集）

- 上游 misakano7545/workbuddy2api-panel，sync_workbuddy.py 三方合并（干净 76 / 冲突 1 / 上游新增 5），基线 seal a972061，WorkbuddyVersion 2026.12.30-misakano+afree。吸收：14024 UsageLimitExceededModelPool 归按模型软限流只冷却（账号,模型）（Classify 不分状态码 + modelRateLimitCodes 补 14024，search/agentTool 改用完整原文分类防漏业务码）；签到失败 checkinRetryable 含 429 软限流排补签（准点齐发突发 429 不再漏签断连登）；reqlog 归档分片被 prune 删掉时跳过不整页 500；client_platform=linux 时登录链路（授权页 version + 设备码 UA + poll）统一 Linux 包版本段 5.11.8/CLI 2.176.0，auth/state 补 CN 设备头；积分构成查询跳过已禁用账号；设备令牌供给器国内版区域标记校验、宿主消息泵（macOS CFRunLoop/Win32）、令牌文件 harvest、钥匙串写入关闭、macOS Inspector 取令牌脚本；golang.org/x/net 0.52→0.64（GO-2026-6860 高危）+ x/sys/x/crypto 跟版，go.mod/go.sum 同步（go 指令仍钉 1.26.0；主仓与 traework module 的 x/net 声明较低，workspace MVS 取 0.64）。
- 冲突并集：scheduler runCheckin 补签判定 = 上游 checkinRetryable + afree 本地 errCheckinActivityClosed 终局排除，两边语义都保留。丢弃：下游 API 密钥与配额鉴权（cd30835，上游自己已 revert，净 diff 无此功能）；scripts/device-token 文档/脚本不进 vendor 树（供给器本体已随树）。
- 脚本修复：vendor_workbuddy.py 的 config 拷贝块移到改写之前——上一轮加的 config/config.go 嵌入适配锚点在改写阶段读文件、拷贝却在改写之后，report/重建直接 FileNotFound（本轮实测），此前 CI 只查脚本语法没查出。
- 验证（InstaBox）：GOALL build/vet 全绿；go test $GOALL 92 包 ok，2 包失败均为既有时序（wb scheduler 余额 429 退避单跑/干净 HEAD 同挂、整包复跑过；trae upstream keepalive 干净 HEAD 同挂）；相关包 -race app/workbuddy/traework/wb upstream+panel/trae server/codearts 两包过，wb scheduler race 首跑 time.Local 测试竞态+余额用例时序（干净 HEAD 对照同类）；三审计 0 缺口（端点 180 路由）；gofmt 干净。未测：14024 真机限额、Linux 身份真机登录、设备令牌真机推送（延续）。

### 2026-12-29 — b4ef84d → bca97c3（1 提交；非回环+空/占位 api_key 拒绝加载 #458 + 导出确认；vendor 三方合并 0 冲突，嵌入模式适配）

- 上游 misakano7545/workbuddy2api-panel，sync_workbuddy.py 三方合并（干净 70 / 冲突 0），基线 seal bca97c3，WorkbuddyVersion 2026.12.29-misakano+afree。吸收：insecureKeyError 进 config.Load（env 覆盖后）——非回环监听叠加空/test_key 占位 api_key 直接拒绝加载（旧版仅启动 WARN），面板导出账号前 confirm 防手滑。丢弃：cmd/server/main.go 保存时校验（afree 保存走宿主 SaveWorkbuddyConfig，不经上游 main）、docker-compose/README（独立部署面不进 vendor）。
- 嵌入模式适配（审计发现照搬误伤）：afree 固定 cfg.APIKey="" 且 Listen=""（面板挂 /admin 会话鉴权、不独立监听），EnsureWorkbuddyConfig 经 ConfigLoad 读盘，照搬校验对 listen="" 判非回环会拒绝启动。活改 insecureKeyError：listen 为空放行，非空非回环仍拒；同登记 scripts/vendor_workbuddy.py 重放锚点（基线树 0 处/新树 1 处）。
- 验证（InstaBox）：GOALL build/vet 全绿；go test  两轮 91/92 包 ok，失败均为时序 flaky 且与本轮改动无引用关系（wb scheduler 429 退避单跑 3 次过、整包复跑过；trae pool/upstream keepalive、session IdleTTL 单跑/复跑过，干净 HEAD 对照同类时序）；-race internal/workbuddy+traework+wb config 全过，trae upstream/server race 首跑 keepalive 时序挂、复跑全过；三审计 0 缺口（端点 180 路由）；gofmt 干净。未测：Trae 真机 agent-v3 准入（需真实账号）、导出 confirm 真机点击。

### 2026-12-28 — 4ea2c16 → b4ef84d（21 提交；到期积分两层选号 + 实验性 Linux 客户端身份 + 设备令牌上限可配 + 刷新轮换宽限/写回序 + global 规则快查表重算；vendor 三方合并 3 冲突手工并集，宿主装配补齐）

- 上游 misakano7545/workbuddy2api-panel，sync_workbuddy.py 三方合并（干净 82 / 冲突 3 / 上游新增 10），基线 seal b4ef84d，WorkbuddyVersion 2026.12.28-misakano+afree。吸收：① 到期积分两层选号（6613e34 #435 + 8ace50c #450）：第一层硬路由按窗口到期总额 S 与日均紧急度排序锁定到 S=0，新增 pool.expiring_first_min_total（默认 100 准入）/expiring_first_bypass_sticky（默认 false，旧会话保粘性），expiring_first_days 默认 1→7（仅 expiring_today_first 开启时生效，该开关默认仍关；面板到期提醒「N 天内合计」同源）；第二层 prefer_expiring 改按日均需耗剩余额度与到期时间取 max 1.5~20 倍加权；积分构成拿到上游包分布后回写到期桶，扣减/展示跳过精确过期桶。② 实验性出站客户端平台 upstream.client_platform（6557831，默认空=Windows 5.13.x 不变；linux=官方 Linux 5.11.8/CLI 2.176.0 身份、仅 CN 号、不发设备令牌带 SDK 平台报错原文，面板有控件）。③ 设备令牌长度上限改可配 device_token_max_len 默认 64KiB（de46f14/5caf181 #441，真机令牌 22-30KB 旧 4KB 误拒；推送 body 上限动态跟随）。④ 刷新凭据轮换宽限（7ffbbff/6d8a615 #454：先写回共享账号再唤醒等待方、已轮换 RT 不再重复消费、强制求证未轮换不吃缓存成功）。⑤ 换凭证后重算模型规则快查表（b310969 #452：global 号重启不再沿用 cn 白名单）。⑥ tokensPerSecond 生成窗口可信度守卫（06bb658）、usage DeepSeek 官方价折算卡 + /status today_used（47a8413/c323a03/88dbd22）、面板排版/模型页浮层修复（7f66520/c19e3f8）。b4ef84d 纯文档（Linux 安装包地址）不进 vendor。
- 冲突解决（3 处手工并集）：pool/pool.go 构造字面量并集（本仓 scheduling + 上游 expiringFirstDays=7/minTotal=100/locks）；pool/state.go 上游 liveExpiryBuckets 与本仓 statusAccountEnabledPtr 双保留；server/handler.go 上游 bypass=false 新会话不预分配（HasBindingForModel 门控）与本仓有序策略只查不建（LookupForModel）并集，解析模型名取上游 stickyModel（global 前缀口径）。
- 宿主装配补齐：pool.SetExpiringFirstPolicy 启动+热更新双点；up.SetDeviceTokenMaxLen 随 applyWorkbuddyUpstream 启动+热更新（与上游 saveConfig 同口径）；up.ClientPlatform 只在启动装配期写（请求路径无锁读），面板改动列 RestartRequiredWorkbuddyFields（upstream.client_platform，含 cur==nil 保守全报）；config.example.json 快照补 client_platform/device_token_max_len/expiring_first_min_total/expiring_first_bypass_sticky 并 expiring_first_days 改 7。
- 验证：GOALL build/vet 全绿；go test $GOALL -count=1 94 包全过；-race internal/workbuddy + wb pool/server/upstream/panel 全过，internal/app 一条 cline 用例（TestHandleClineStreamBufferedClientGoneNoRetry）-race 下失败，干净 HEAD（cb24319）同命令同失败，属既有问题、非本轮引入（非 race 全量该包过）；三审计 0 缺口（端点 180 路由）。未测：Linux 身份真机出站、到期两层选号真实账号池、设备令牌真机推送（延续待真机）。

### 2026-12-26 — a3bf457 → 4ea2c16（9 提交；X-Device-Token 设备令牌全量 + 流尾工具参数校验/网关 401 合并/异常 finish_reason/导入保留备注；vendor 三方合并 0 冲突，宿主装配补齐）

- 上游 misakano7545/workbuddy2api-panel，sync_workbuddy.py 三方合并（79 文件干净、0 冲突、新增 11 文件），基线 seal 4ea2c16，WorkbuddyVersion 2026.12.26-misakano+afree。吸收：① X-Device-Token 社区方案全量（f3da05d/364e667/06bc73e/4ea2c16）——内存推送 API（panel /panel/api/device_token 全局+按号 PUT/DELETE/GET 状态/refresh，删号清推送）、解析优先级 按号推送 > device_token_file（文件或按号目录 <dir>/<uid>.txt，缺号不回退）> 全局推送（含内置供给器）> 账号凭证 > 静态 device_token、intl 开关 device_token_intl 默认关（只发 CN 防多号关联）、令牌上限 4KB + 仅可见 ASCII 校验、登录 auth/token 带 X-Device-Token 并入盘、内置可选供给器 device_token_sdk_dir/device_token_node（默认关，本机官方 turing-sdk 拉起生成、4 分钟刷新，SDK/Node/Wine 不随仓分发须自备）；② server 修复三项：流尾校验工具调用参数完整性（半截 JSON 记 interrupted 单列，bcf702a）、同一账号并发网关 401 合并求证只计一次（2ab3239）、非流式/伪流式聚合认异常 finish_reason 不再一律 success（534f126）；③ panel 修复两项：覆盖导入保留本地备注（c350b92）、归档记逻辑状态且事件结果按 outcome 判成功（52d33ab，SSE 已提交 200 后失败不再算成功）。
- 宿主装配补齐（applyWorkbuddyUpstream 启动+热更新单点）：字段直赋改 SetDeviceTokenConfig(token/file/intl) + ConfigureDeviceTokenFeeder(sdk_dir/node) + InvalidateDeviceTokenCaches（与上游 saveConfig 同口径）；RunDeviceTokenFeeder 循环随 subsystem ctx 启动（sdk_dir 未配时 tick 空转、热改下一 tick 生效；ONLY_ROUTER 照常、独享隐藏平台不启动），bg join。config.example.json 快照补 device_token_intl/sdk_dir/node 三键。上游面板无新键 UI 控件（仅 API + 配置文件/env WB2A_DEVICE_TOKEN_*），本仓同口径，不造死开关；scripts/device-token 供给脚本与 cmd/login 改动不在 vendor 面，未吸纳（供给走内置供给器或推送 API）。
- 本地定制保留：三方合并全保留（PRESERVE 整文件 + 手工改动），0 冲突。
- 验证：GOALL build/vet 全绿；go test $GOALL -count=1 第二轮 94 包全过（首轮 1 flaky 见 TraeWork 节同日条目，与本线无关）；-race internal/app+workbuddy+traework+wb upstream/server+trae billing/panel 过；三审计 0 缺口（端点 180 路由，含新 device_token 面板路由）。未测：真实设备令牌推送/供给器拉起 SDK/WARP 真机联调（同 2026-12-25，待真机）。

### 2026-12-25 — 3575e8d → a3bf457（5 提交；CN 5.13.2/GL 5.13.4 跟版头集 + WARP 代理节点 + 目录探测多号顺延 + chat body 客户端形态字段；vendor 三方合并 1 文件冲突手工并集，go.mod 补 wireguard 依赖，目录预热双点接线）

- 上游 misakano7545/workbuddy2api-panel：3575e8d → a3bf457（5 提交，66 文件 +2261/-537）。源树为临时克隆（--source 显式指定，默认源路径仍不存在）；sync_workbuddy.py 三方合并（干净 108 / 冲突 1 / 上游新增 11），基线 seal 至 a3bf457。
- 吸收项：
  - 跟版头集（b700a89 + a3bf457）：CN 5.13.2 / GL 5.13.4 真机头集（X-Auth-Method/X-Userinfo/X-Agent-Core/X-Feature-Module、8 段 baggage、RPC 全链路 X-Device-Token）、chat UA 两段驼峰统一、夹具换 2026-12-25 双版本真机抓包；出站 chat body 补 cache_retention/reasoning_summary/extra_vars（payload_extras.go 新增）。
  - WARP 代理节点（11b661c）：proxypool 支持 warp:// 节点（进程内 wireguard-go 隧道，warp.go 新增），面板新增 POST /panel/api/proxies/warp 注册入口随树进仓（原版面板挂 /admin/workbuddy/，入口可用）；go.mod/go.sum 按上游原文同步（新增 golang.zx2c4.com/wireguard + gvisor 等间接依赖，go 指令仍钉 1.26.0）。
  - 目录探测多号顺延（b5ca65c）：pool.RealmAuths + upstream.FetchModelsFirstOK/FetchGlobalModelInfosAny，首号 401/失效顺延下一号（CatalogProbeAccounts=3）；messages[].content null/缺失/[] 归一为空串。
  - autobot 相关仓清单更新（d6e6631，AutoBot.yml/README，不进 vendor，无代码面）。
- 冲突解决（1 处手工并集）：upstream/proxy.go import 段——上游删 net/url/sync/time、本仓 WARN 限频仍用三者，并集保留。
- afree 装配：桥接层补 CatalogProbeAccounts 常量导出；宿主 WarmModelRates 双域改 RealmAuths + FetchModelsFirstOK/FetchGlobalModelInfosAny（与上游 main 同款，不改则预热仍吊死首号）；WorkbuddyVersion → 2026.12.25-misakano+afree（基线注记同步 a3bf457）。config 仅版本注释变化，无新键；config.example.json 上游未改，样例快照不动。
- 本地定制保留清单不变：config 三节死配置删除、handler.go/logging.go/continue.go 整文件 PRESERVE 与目录限龄回放并集、session LookupForModel 只查不建、ERROR 帧 truncated 单列、upstream/proxy.go WARN 限频。
- 验证：GOALL build/vet 全绿；go test $GOALL -count=1 全绿（89 包 ok，含 proxypool/upstream/panel/server 新增 warp/payload_extras/多号顺延用例）；-race ./internal/app/ 等随轮复跑；冲突标记清零；基线 seal 至 a3bf457。
- 遗留：WARP 节点真机联调未做（注册走 Cloudflare 匿名设备接口，面板添加前建议先在测试环境验证出口）；源工作树仍不存在，下次同步继续临时克隆 + --source。


### 2026-12-24 — 22afd9d → 3575e8d（13 提交；按模型缓存有效期智能 TTL #430 + 代理池出口地区分组 #428 + 错误汇总时间窗口 #431 + 积分汇总排除禁用号 #429 + 缓存重算归因；vendor 三方合并 85 文件，4 文件冲突手工并集，新包 cachestat 登记PACKAGES，双点快照/凭证双路接线）

- 上游 misakano7545/workbuddy2api-panel：22afd9d → 3575e8d（13 提交含 PR #428/#429/#430/#431 合并，45 文件 +5623/-232）。源树工作区仍不存在（12-23 已记），本次以 .tmp 临时克隆（代理 socks5h://127.0.0.1:10086）为 --source 源；后续同步需恢复源树或继续临时克隆。合并方式：scripts/sync_workbuddy.py 三方合并（干净 65 / 冲突 4 / 上游新增 13），基线 seal 至 3575e8d（scripts/workbuddy-vendor-baseline.json）。
- vendor 脚本：PACKAGES 登记新包 cachestat（漏加即 build 报 does not contain package 且整包静默缺席——本轮首跑实测：theirs 多 3 文件、基线树跳过提示、面板 cachestats.go 引用落空，后在 vendoring 段补登记并干净重跑）。
- 吸收项：
  - 按模型缓存有效期统计与智能会话 TTL（197c88f + PR #430，新增 internal/cachestat 整包 681+279 行）：reqlog 事件推断每模型前缀缓存存活（P90 有效下界/P10 失效上界 → 建议值 clamp 5m..7d），smart_ttl 开启时自动应用并写入 Router.TTLFor；手动 model_ttl 永远优先。config 新增 session_sticky.smart_ttl/model_ttl/auto_apply_interval/eval_interval/sample_window/min_samples/change_threshold_percent + 解析后 SessionAutoInterval/SessionEvalInterval/SessionSampleWindow/SessionModelTTL，normalize 全量校验（时长>0、阈值 0~90、裸名展开 cn/global 双域）。livecfg 新增 SessionTuning 快照字段。
  - 代理池出口信息、地区分组与固定地区绑定（17d90ee + PR #428，新增 proxypool/region.go）：proxypool/intel.go 出口画像（IP/国家/住宅机房/ISP）+ region 分组绑定；面板代理池下拉带出口信息。features.proxy_exit_lookup 默认翻 true（缺省由 false 改 true，显式 false 关第三方查询）——本仓吸收默认翻转，消费点在 proxypool 健康探测链（vendor 内闭环，宿主无新增装配面）。
  - 错误汇总按时间窗口聚合与归因（b609a4f/b0a90b9 + PR #431）：panel/errors.go 窗口聚合 + errorack.go 服务端确认 + logging.go 缓存重算按账号/会话间隔归因（上游错误 body 放宽到 1KB，handler.go 同步）。面板 ErrorAckFile 落点 panel-error-acks.json 已在宿主 PanelConfig 接线（上游 main.go 同款）。
  - 顶部积分汇总排除已禁用账号的冻结到期桶（fc4d236 + PR #429）。
  - 面板增量：GitHub 图标样式修正（0a44bcf）、到期桶近似说明（d8dcede）、合作伙伴爱发电入口 + FUNDING（3575e8d，README/.github 不进 vendor，无代码面）。
- 冲突解决（4 处手工并集，均保留本地语义）：
  - config/config.go（PRESERVE 整文件）：上游 Default() 新增 ProxyExitLookup/ThreeDAutoToken 两行缺省赋值落在本仓已删 Watchdog/Update 段的删除区——取并集保留两行。连带发现并修复既存缺口：本地 Features 结构体缺 ThreeDEnabled/ThreeDTempTokens/ThreeDAutoToken 三字段（更早同步时整段被 PRESERVE 旧快照吞掉，编译期因 Default 赋值引用才暴露）——按上游 cmd/server/config.go 原文补齐三字段（json 键 three_d_enabled/three_d_temp_tokens/three_d_auto_token）。同文件 session_sticky/smart TTL 七键 + 解析字段 + normalize 校验段随上游干净进仓。
  - panel/panel.go（import 段）：上游删除 fmt、上游新增对 fmt 的使用——保留 fmt（实测 2 处使用仍在）。
  - server/logging.go（import 段）：上游新增 crypto/sha256+encoding/hex、本仓 context（ctx 字段使用中）——三者并存。
  - session/session.go：上游同位置插入 SetTTLFor/ttlForModel/ModelKey 与本地 LookupForModel 撞段——并集保留四函数（ModelKey 补回被冲突截断的闭合括号），本地只查不建语义不变。
- afree 装配与版本号（本轮主工作量，均为上游 cmd/server/main.go 同款形态的宿主翻译）：
  - 快照双点同源：启动（workbuddy.go LivecfgNew）与热更新（workbuddy_config.go Store）同步补 ThreeDEnabled + SessionTuning{SmartTTL, GlobalTTL=SessionTTL, ModelTTL=SessionModelTTL, AutoInterval, EvalInterval, SampleWindow, MinSamples, ChangeThresholdPercent}（字段源为 config 解析后时长，非 JSON 串）——此前 ThreeDEnabled 两处快照恒缺（3D 恒 403 的根因自此闭环）、SessionTuning 整节缺失（智能 TTL 静默失效）。
  - 3D 凭证双路：启动装配 configureThreeDCredentials 同款（手工表 NewStaticThreeDCredentials + ThreeDAutoToken 时 NewAutoThreeDCredentials(up.FetchClientTempKey, static)），开启无凭证两分支启动日志同上游；热更新只替换手工表（Static.Replace / Auto.ReplaceManual，内容不进日志），自动开关列入 RestartRequired（features.three_d_auto_token，含 cur==nil 保守全报）。桥接层新增 StaticThreeDCredentials/AutoThreeDCredentials 类型别名与 NewStatic/NewAuto 构造器导出。
  - cachestat 接线：桥接层新增 CachestatTuner/Config/Settings 别名与 CachestatNew；宿主在 requestLog 构造后 New(Path=cache-stats.json, Settings 闭包读 live.Load().SessionTuning) → requestLog.SetObserver(tuner.Observe) → sess.SetTTLFor(tuner.TTLFor)（sess==nil 时跳过）→ tuner.Start()；PanelConfig.CacheStats 注入 tuner.Snapshot（未接线时端点 501 已消除）。子系统新增 CacheStatsTuner 字段，Stop 时在 RequestLog.Close 之前显式 Stop 落盘（后台评估协程真 join，同 Balance 口径）。
  - 网关静态回退：ServerConfig 补 ThreeDEnabled=cfg.Features.ThreeDEnabled（Live 非 nil 时快照优先，同 Watermark 口径）。
  - 面板 ErrorAckFile 接线（panel-error-acks.json，与 ProbeFile 同目录口径）。
  - WorkbuddyVersion → 2026.12.24-misakano+afree（基线注记同步 3575e8d）。
- 本地定制保留清单不变：config 三节死配置删除（alerting/watchdog/update）、handler.go/logging.go/continue.go 整文件 PRESERVE 与目录限龄回放并集、session LookupForModel 只查不建、ERROR 帧 truncated 单列。
- 验证：gofmt 三改动文件干净；GOALL（./... + 四 vendor 模块）go build/vet 全绿；go test $GOALL -count=1 全绿（含新增 cachestat/model_ttl/errors_window/region/login_proxy 测试包）；go test -race $GOALL 全绿（88 包 ok）；冲突标记清零；基线 seal 至 3575e8d。
- 遗留：源工作树仍不存在（.tmp 临时克隆代替，sync_workbuddy 默认源路径仍指向不存在目录，下次同步前需重建或显式 --source）；3D 真机联调未做（凭证签发走上游 FetchClientTempKey 真实链路，开关默认关，开启前建议先在测试号验证）。


### 2026-12-23 — 409d86f → 22afd9d（32 提交；断流补 error 帧 #418 + 到期窗口 1~7 日 + panel.path + 面板跨站写闸/413/落盘写互斥；vendor 三方合并 64 文件，3 文件冲突手工并集，app.js 基址锚点双形态改造）

- 上游 misakano7545/workbuddy2api-panel：409d86f → 22afd9d（32 提交含 PR #416/#421/#422/#424/#425 合并，64 文件 +2864/-468）。源树工作区已不存在（D:/下载/Github/workbuddy2api-panel-misakano 已移除），本次以 .tmp 临时克隆为 --source 源；后续同步需恢复源树或继续临时克隆。合并方式：scripts/sync_workbuddy.py 三方合并（干净 99 / 冲突 3 / 上游新增 14），基线 seal 至 22afd9d。
- vendor 脚本锚点改造（scripts/vendor_workbuddy.py）：上游 app.js 的 fetch 基址自本区间起已改相对路径 fetch('api/...')（三处：api() 助手、accounts/export、import/cockpit）且 logs/export 变量同步相对化——旧「fetch('/panel/api/ 必命中」守门在新树恒 0 误报漂移。改为双形态：绝对（基线树）相对化、相对（新树）no-op，两种皆无才 fail-closed；logs 锚点计数改 (0,1)。活树 app.js 人工比对：相对化结果与活树既有相对写法一致，三方合并零漂移。
- 吸收项：
  - 断流收尾改补 error 帧（06eca65，#418）：无 finish/[DONE] 断流不再伪装 finish_reason=length，改补 upstream.StreamInterruptedPayload（code upstream_stream_interrupted），responses 折 response.failed、messages 折 event: error；FrameKind 对自补帧返回 ErrNone 不罚号；非流式 Aggregate 保持 length。本地并集：continue.go 保留 synthTruncation 置位（handler outcome=truncated 单列口径不变），收尾帧走 emitStreamInterrupted；handler.go 的 SawErrorFrame 分支对「自补断流帧」显式让路至 SyntheticTruncation 分支（否则新 error 帧形态会被上游分支记 stream_error 遮蔽 truncated 单列——TestRequestMetricsRecordsTruncated 实测抓出并修）。emitTruncationTerminal 随上游删除，TruncationFinishReason 留给非流式路径。
  - 到期积分硬路由窗口 1~7 日（535a8ba/600714a/b5a7219 + PR #421/#422）：pool.expiring_first_days（默认 1）+ SetExpiringFirst 原子注入开关与窗口；仅命中窗口候选时绕过会话粘性（HasExpiringFirstCandidate）。本地双点装配：启动（internal/workbuddy/workbuddy.go）与热更新（workbuddy_config.go）由旧 SetExpiringTodayFirst(bool) 换 SetExpiringFirst(enabled, days)——Pool 为类型别名直调方法，无需新门面导出。config 消费面已核：normalize 夹紧 1..7、WB2A_EXPIRING_FIRST_DAYS env、EnvironmentManagedFields 登记随树进仓。
  - 面板访问路径 panel.path（22afd9d，含 06c4751 根重定向的回撤）：server.Config.PanelPath + NormalizePanelPath（缺省 /panel、片段字符集、保留顶层路由首段校验）+ panelAt 前缀改写；config 层 normalize 保存时点名报错。afree 形态裁决：源面板在 afree 经 AdminHandler 挂 /admin/workbuddy/（自有改写 /panel 前缀），upstream server.Handler 的 Panel/PanelPath 在本仓恒 nil（Panel: nil 装配）——panel.path 字段随 config 树进仓但不接线、不暴露面板控件（死配置红线：无挂载方消费）；若将来 afree 直挂 vendor Handler 再接 PanelPath=cfg.Panel.Path。root_redirect_test 随上游删除，panel_path_test 随树进仓（server 包测试覆盖 NormalizePanelPath 与挂载改写）。
  - 面板跨站写闸与安全（419e182/c6506b7/7376163 + csrf_test）：非 GET 且跨站证据（Sec-Fetch-Site 优先、Origin/Referer 与 Host 不符）403 cross_site_request_blocked；反代同源保存不误拦（Sec-Fetch-Site 为准）；API no-store。
  - 413 payload_too_large 统一（db4f7e5/8bbd685 + body_limit_small_endpoints_test）：search/fetch/videos/audio/messages 入站体超限口径统一。
  - 落盘写互斥与坏文件降级（ff1f2c9/172c639 + balance/quotascan persist_guard、usage flush_serial、panel taskjobs_corrupt、ratelimit policy_serial）：state 写入串行互斥、坏文件降级恢复 dirty；任务日志落盘失败不再清 dirty。
  - 工具调用首片无 name 不吞后到 name（9234433/9c6a652 + late_tool_name_test）；system/developer 前插消息后移（5cb9471/#419 + tool_pairing_issue419_test）。
  - 面板增量：语音合成/识别开关（bb10e89/#414，features.tts_enabled/asr_enabled 补表单+CFG_MAP，守护测试 voice_toggle_ui_test 随树进仓——后端 on/off 与 livecfg 热生效均为既有装配，无需新接线）、到期分布账号×天数矩阵（cbbcb23/+PR #416）、闲置补偿 0 回落默认标注（33505d9）、吐字速率空档淡虚线（942bfe1）、模型 ID 复制按钮（313b539/977f39f +PR #425）、跟随上游限流行标「不拦截」（bd3221e/#420）、清仓窗口 4/5/6 下拉补齐（b5a7219）。
  - agentcfg OpenCode 模板切 2.x 语法（da0c8b3/#417）；启动期字段重启提示补齐（c33a112）；config.example 覆盖守护测试（ca43d6e，cmd 侧测试不进 vendor，样例冲突见下）。
- 冲突解决（3 处手工并集，均保留本地语义）：
  - config/config.go（PRESERVE 整文件）：上游 normalize 新增 Panel.Path 校验落在本仓已删 Watchdog/Update 段的删除区——取并集：吸收 NormalizePanelPath 校验段（panel.path 随树进仓），Watchdog/Update 两段维持删除（2026-11-15 死配置清理裁决不变）。同文件 ExpiringFirstDays 字段/normalize/env 随上游干净进仓。
  - config/config_test.go（PRESERVE 整文件）：上游 TestPanelPathNormalize 与本地 TestModelRateFilterDefaultsAndValidation 插入点相邻冲突——两测并存（PanelPath 测在前、倍率测在后），函数体均完整。
  - server/continue.go（PRESERVE 整文件）：#418 收尾帧二选一冲突——取并集：保留本地 synthTruncation=true 置位 + 上游 emitStreamInterrupted()，弃 emitTruncationTerminal 调用（定义随上游删除，handler 经 SyntheticTruncation() 仍可读标记）。
- config.example.json：上游样例增量（panel.path、alerting/task_sweep/cn.billing_*/models.aliases/routes、pool.expiring_first_days 等 30+ 键）按既有样例纪律三分：活树需字段（expiring_first_days、panel.path 及结构键）手工吸收进 afree 快照；alerting/watchdog 死配置键不吸收（本仓已删节）；pool.schedule 等既有本地键保留。TestConfigExampleParses targeted run 通过（样例覆盖守护以解析成功为准，白名单外的实验键不进 afree 快照）。
- afree 装配与版本号：WorkbuddyVersion → 2026.12.23-misakano+afree（基线注记同步 22afd9d）；到期窗口双点装配 SetExpiringFirst (above)；panel.path 不接线（理由见上）。
- 本地定制保留清单不变：ERROR 帧 outcome 的 truncated 单列（SyntheticTruncation）、continue 三适配器接缝、config 三节死配置删除（alerting/watchdog/update）及对应 PRESERVE 纪律、目录限龄回放（handler.go 既有并集）、handler.go/logging.go/continue.go 整文件 PRESERVE。
- 验证：GOALL go build/vet 绿；go test $GOALL 全绿（含冲突三包 targeted 复跑，TestRequestMetricsRecordsTruncated 按新 error 帧口径更新（handler SawErrorFrame 让路 + logging_test.go 断言改 StreamInterruptedPayload）后通过）；go test -race $GOALL 绿；i18n/endpoint/facade 审计 0 缺口；vendor 干跑双向比对（differing/extra_in_live 均为空，app.js 双形态锚点在基线+新树两代皆命中）；本机容器冒烟 /health 200、/v1/models 200（digest 与新镜像一致）。
- 遗留：源工作树 D:/下载/Github/workbuddy2api-panel-misakano 不存在，本轮以 .tmp 临时克隆代替；sync_workbuddy 默认源路径仍指向该不存在目录，下次同步前需重建源树或显式 --source。

### 2026-12-20 — ef88b1c → 409d86f（9 提交；11153 工具结果补空 assistant + 目录拉取失败沿用旧快照 + Responses 项 ID/phase 兜底 + 付费变体去重 + 降级粘性重解析 + 模型规则页到期挂摘与账号状态列；vendor 三方合并 71 文件，handler.go 2 处目录陈旧冲突取本地限龄版并集兼容上游测试）

- 勘误：同日上条「ef88b1c → 68f4d67（1 提交；模型 ID 显示修正）」系误判（68f4d67 在该上游不存在），特此更正以本条为准。实测上游 HEAD 为 409d86f，ef88b1c..409d86f 共 9 提交（963af34/f9b80ca/d92d3eb/4a93c50/cfac6d7/2fbdcda/117210a/b973708/409d86f，含 PR #408/#410 合并），17 文件 +1621/-21。
- 方式：源树先 fetch misakano main 再切至 409d86f；python scripts/sync_workbuddy.py 三方合并（71 文件：直接 70、冲突 1 个文件共 2 处，上游新增 7）。handler.go 两处冲突均为 fetchDynamicModels 的陈旧回放：上游（963af34）改为失败/负缓存期无条件回放旧快照（测试钉死快照年龄 1h 即回放），本地原版带 modelsServeStaleMax=1h 限龄（快照超龄打空，handler_test 的 TestModelsStaleServeOnRefreshFailure 钉死 2h 超龄→空）。取舍：保留本地限龄结构，上限改为 dynamicModelsTTL + time.Hour（回放窗口含 TTL 的 1h10m），同时满足上游 1h 回放测试与本地 2h 超龄打空测试；global 侧上游同一提交的无条件回放（fetchGlobalModelsOnce）已随树进仓，口径与 CN 侧限龄版并存，后续上游若再收紧 global 侧需同步复核。
- 吸收项：
  - 11153 补空 assistant 重试（963af34）：工具结果后直接跟 user 被个别模型拒绝时，补一条空 assistant 同号重试一次（不罚号、不占轮转槽位），命中模型进程级记忆直修；形态不符仍被拒归 ErrBadParams 400 透传（upstream/aftertools.go + 双侧测试）。
  - 目录拉取失败沿用旧快照（963af34）：CN 侧并入上条限龄回放，global 侧 fetchGlobalModelsOnce 失败/负缓存期沿用旧快照不清空。
  - Responses 兜底（f9b80ca/4a93c50）：补 message phase、输出项 ID 唯一、空 id/call_id 兜底（responses.go +115 测试）。
  - 付费变体去重（d92d3eb/cfac6d7）：主目录已存在的付费变体条目去重（paid_variant_test）。
  - 降级粘性重解析（b973708）：降级换模型后按新模型重解析会话粘性（fallback_sticky_test）。
  - 模型规则页（2fbdcda/117210a/409d86f，issue #409）：N 日内到期积分同步挂/摘规则（纯前端吃 overview 快照，阈值与自动档本机偏好）、账号状态列并剔除 disabled 号（app.js/index.html/panel.go + modelrules_expiry_test）；双点装配（ToolOnlyOff 取反、SetExpiringTodayFirst）与 config.example.json 两键未被合并回退。
- afree 装配：WorkbuddyVersion → 2026.12.20-misakano+afree（注释基线注记同步至 409d86f）。
- 本地补丁重锚：冲突文件 handler.go 已在 PRESERVE_RELATIVE（vendor_workbuddy.py）整文件保留，合并语义不回退；上游新增测试 models_stale_test.go 本次已随树进仓，afree 侧把其裸 int 计数改为 atomic.Int32（与 handler_test 同口径），并登记进 PRESERVE_RELATIVE 防 re-vendor 冲回（该文件在 vendor 脚本中另有 panel/models_stale_test.go 条目，两者不同路径勿混）。
- 丢弃项：无（上游全量吸收；cmd/server 装配文件不入 vendor 树，口径不变）。CN 侧无条件回放口径未采纳（见上方取舍条），global 侧回放随树采纳。
- 验证：GOALL go build/vet 绿；go test GOALL 全绿（87 包）；全 GOALL race 全绿且 0 DATA RACE；定向两条陈旧测试（本地限龄 + 上游回放）race 下同绿；gofmt -l 空；i18n_audit.py 五遍 0 缺口；endpoint_audit.py 165 路由 0 FAIL；facade_audit.py OK。

### 2026-12-19 — 8b4682e → ef88b1c（22 提交；Codex 原生模型目录 + 到期清仓硬路由 + toolonly 开关 + 11133 同号重试 + 面板多项；vendor 三方合并 87 文件 1 处冲突取 OURS 解决）

- 上游 misakano7545/workbuddy2api-panel：8b4682e → ef88b1c（22 提交，43 文件 +2459/-78，含 PR #315/#404/#405 合并）。源树 workbuddy2api-panel-misakano 先 fetch misakano main 再切至 ef88b1c。
- 方式：python scripts/sync_workbuddy.py 三方合并，干净 86 / 冲突 1 文件（pool/state.go 1 处）/ 上游新增 7。冲突取 OURS 解决后 --seal 基线至 ef88b1c；预演与合并均走源树 HEAD，基线 8b4682e。
- 吸收项：
  - Codex 原生模型目录（ef88b1c，issue #406）：新增 GET /codex/models（codexmodels.go 197 行 + 测试 174 行），handler 注册两行随树进仓；afree 网关侧经 wb 子系统 handler 可达（与 /v1/models 同一鉴权面），主 mux 口径不变。
  - 今日到期积分优先清仓硬路由（PR #405 `f67a1af`）：pool 新增到期优先选号（pick.go +85、pool/state 在途/到期字段），开关与面板控件随树进仓；afree 双点装配（启动 + SaveConfig 热应用），缺省 false。
  - 面板桌面侧栏可收起（PR #404 `1bbdeb1`）：侧栏收起为 64px 图标栏，app.js/index.html/theme.js + nav_collapse_frontend_test 298 行。
  - toolonly 开关（PR #315 `81ff8cf`）：features.toolonly_enabled + SendToUser 豁免合成续写（toolonly.go/livecfg/handler/responses）。
  - 11133 同号重试（`075bff3`）：偶发 11133 同号重试一次保留前缀缓存，不轮转不罚号（backoff/handler/hint）。
  - 重启清单 nil/空等价（`427afd8`）：restart-required 判定把 nil 与空切片/map 视为等价，main.go + restart_required_equiv_test。
  - 面板增量：吐字速率时序图（`bd51455`）+ 单调曲线（`5d35dc0`）、余额趋势降采样保极值（`dc37341`）、在途列已用/上限着色（`0ba6610`）、Token 中文括注（`5db3c4a`）、用量单位中英切换（`52d814a`）、GitHub 入口（`9ea9f6c`）及三处测试桩补回（`5e5553f`/`9577125`/`ee93400`）。
- 冲突取舍（本地定制保留，勘误）：pool/state.go 1 处冲突全段取 OURS 时误删上游在途上限透出（`InFlightMax: p.inFlightLimit(e)`），`TestStatusInFlightMaxFollowsRealm` 红（cn 上限 0 ≠ 5）。合并后已补回该行（本地字段序不变，仅新增一行）；其余上游字段与本地注释/字段序保持 OURS。
- afree 装配（勘误）：新键必须双点装配——`ToolOnlyOff: !cfg.Features.ToolOnlyEnabled` 补入启动快照（workbuddy.go）与 SaveConfig 热快照（workbuddy_config.go）两处 livecfg.Store；`SetExpiringTodayFirst` 同步补入启动与热应用两处池装配。此前台账「新键无 afree 控件面、不强制装配」口径作废：面板开关存在即须双点接线（与 hosted_web_search/PreferExpiring 先例同源），漏接 = 面板开关静默失效（死配置）。WorkbuddyVersion → 2026.12.19-misakano+afree（注释基线注记同步至 ef88b1c）。
- 本地补丁重锚：vendor 脚本锚点零漂移（3 rewritten 不变）；config.example.json 随上游新增两键（toolonly_enabled、expiring_today_first）手工同步，TestConfigExampleParses 绿。
- 丢弃项：无（上游全量吸收；cmd/server 装配文件不入 vendor 树，口径不变）。
- 验证：GOALL go build/vet 绿；go test GOALL 全绿（含新增 codexmodels/expiring_today_first/inflightstatus/toolonly 用例）；go test -race ./internal/app/ 绿；全 GOALL race 绿；i18n_audit.py 五遍 0 缺口；endpoint_audit.py 0 FAIL；facade_audit.py OK；gofmt -l 空。基线已 --seal 至 ef88b1c。

### 2026-12-18 — 13f2f63 → 8b4682e（2 提交；额度池告警不入仓 + 更新代理/镜像前缀清空修复；vendor 三方合并 1 文件 4 处冲突取 OURS 解决）

- 上游 misakano7545/workbuddy2api-panel：13f2f63 → 8b4682e（2 提交，10 文件 +303/-9：8b4682e 额度池告警、f234340 面板清空修复）。源树 workbuddy2api-panel-misakano 先 fetch misakano main 再切至 8b4682e。
- 方式：python scripts/sync_workbuddy.py 三方合并，干净 69 / 冲突 1 文件（config/config.go 4 处）/ 上游新增 0。冲突全取 OURS 解决后 --seal 基线至 8b4682e；预演与合并均走源树 HEAD，基线 13f2f63。
- 吸收项：
  - 面板清空保存修复（f234340，issue #399）：errors 同族 CLEARABLE_CFG 加 update_proxy、update_mirror（后端空串 = 直连/不设代理），空串照发不再被当「没改」丢弃；index.html 两处 hint 补「留空保存即清掉」；frontend_test.go 同步加空串断言（反面 listen 仍不发）。
- 冲突取舍（本地定制保留）：config/config.go 4 处冲突（Alerting struct + PoolPct 两键、applyEnv 告警四 env、EnvironmentManagedFields 告警三行、normalizeAlerting 整段）全取 OURS——本仓 Alerting/Watchdog 段 2026-11-15 已删（死配置清理：afree 无 alerting/notifier 装配入口，字段填了也不生效），新 PoolPct 两键随 Alerting 段一并拒收，不造死配置；watchdog 段同理保持删除。config.example.json 既有 alerting 样例段手工补 pool_pct_threshold/pool_pct_models 两键（值 0/""）并加 _comment 注明本地保留口径——样例完整性（TestConfigExampleParses 绿）优先于「与上游逐行一致」。
- 告警包 internal/alert/ 不入 vendor：PACKAGES 清单未加 alert（上游 8b4682e 新增，poolpct 测试随之不进树）；依据与 Alerting 段拒收同源——无装配入口则不进仓，防死代码。将来若立项告警装配，届时扩 PACKAGES 并整包引入。
- afree 装配：无新键接线（新键全在被拒收的 Alerting 段）；WorkbuddyVersion → 2026.12.18-misakano+afree（注释基线注记同步至 8b4682e）。
- 丢弃项：8b4682e 告警面（cmd/server/config.go 新增两键与 env 覆盖、wiring PoolPctRows、internal/alert/poolpct 规则与飞书格式、config_example_test 新断言）整项不入仓，理由同上；f234340 全量吸收。
- 验证：GOALL go build/vet 绿；go test GOALL 87 包全绿；go test -race ./internal/app/ 绿；全 GOALL race 87 包绿；i18n_audit.py 五遍 0 缺口；endpoint_audit.py 165 路由 0 FAIL；facade_audit.py OK；gofmt -l 空。基线已 --seal 至 8b4682e。

### 2026-12-17 — b242c71 → 13f2f63（7 提交；托管 web_search 开关 + 积分到期提醒 + 媒体模型下线过滤 + 出图预估上界 + 事件页筛选；vendor 三方合并 2 文件 3 处冲突并集解决）

- 上游 misakano7545/workbuddy2api-panel：b242c71 → 13f2f63（7 提交，24 文件 +715/-19，含 1 个新测试文件 model_gone_test.go）。源树 workbuddy2api-panel-misakano 先 fetch misakano main 再切至 13f2f63。
- 方式：python scripts/sync_workbuddy.py 三方合并，干净 76 / 冲突 2 文件（config/config.go 1 处、server/handler.go 2 处）/ 上游新增 1。冲突全为并集型逐块解决；冲突解决后 --seal 基线至 13f2f63。预演与合并均走源树 HEAD，基线 b242c71。
- 吸收项：
  - 托管 web_search 开关（13f2f63，issue #396）：features.hosted_web_search_enabled（缺省 true，热生效经 livecfg.WebSearchOff 取反）；关后 searchAugment 直接放行，不再每轮多打一次探测轮（Codex 默认声明 web_search 时省一倍积分与首字延迟）。
  - 积分到期前 3 天主动提醒（PR #361，6acb9fa 合并；含 autobot 借鉴实现 86a8d5f）：scheduler 新增 CreditReminderFile 去重记账（credit-reminders.json，与 state.json 同目录，重启不重发）+ SetNotifier 复用告警 webhook；触发点在 runBalanceRefresh 的 wg.Wait() 之后。
  - 媒体模型自动下线（f9e1a25）：upstream 新增 modelGone 内存表（14401/11102 实测无路由后 TTL 内不再露出 + narrow 名单过滤），handler/images/videos 三处接线。
  - 出图积分预估上界 6.0 → 7.3（a00743c，真号实测 hunyuan-image-alpha 7.26/张）。
  - 事件页（cc8fb0c）：标清客户端显式 off（辅助请求缓存低属常态）+ 推理筛选；autobot 实测下架清单拒收死任务码（3e19b9d，scripts/autobot.py，未入 vendor 树）。
- 冲突并集解决（本地定制保留）：①config/config.go Default() 段：上游五段默认（Narration/HostedWebSearch/LoginBindProxy + ThreeDAutoToken）中 ThreeDAutoToken 在本仓 Features 结构不存在（基线即无此字段，three_d_auto_token 走 JSON 键面），单独剔除该段默认赋值，其余四段照常并入；②server/handler.go 模型列表两处：上游 ModelGone 过滤与本地 matchesModelRateFilter 倍率筛选取并集（任一命中即跳过），CN 与 global 同口径。
- afree 装配接线（新键，漏接即死配置）：livecfg.WebSearchOff 双点成对补齐（启动 internal/workbuddy/workbuddy.go 与热更新 workbuddy_config.go，均取 !HostedWebSearchEnabled）；scheduler.CreditReminderFile 在启动构造时填 credit-reminders.json（与 state.json 同目录），门面新增 SchedSetNotifier 透传；afree 当前无 alerting Monitor 装配（PROJECT.md 已废弃节），Notifier 未注入，nil 时只写进程日志——与脱敏/idle 覆盖的 vendor-only 口径一致，不造死控件。WorkbuddyVersion → 2026.12.17-misakano+afree（注释基线注记同步至 13f2f63）。
- 本地补丁重锚：config.example.json 快照手工补 hosted_web_search_enabled 单行（narration_enabled 之后，文本级插入保紧凑数组格式；其余键与上游值零差异，TestConfigExampleParses 绿）。
- 丢弃项：无（上游全量吸收；scripts/autobot.py 属上游仓运维脚本，不入 vendor 树）。
- 验证：GOALL go build/vet 绿；go test GOALL 87 包全绿；go test -race ./internal/app/ 绿；i18n_audit.py 五遍 0 缺口；endpoint_audit.py 165 路由 0 FAIL。基线已 --seal 至 13f2f63。


### 2026-12-16 — 6cc16168 → b242c71（21 提交；脱敏/指纹跟版/媒体保留线/idle 覆盖/异常终态收尾 + 面板多选与到期三档；vendor 三方合并 5 文件 8 处冲突并集解决）

- 上游 `misakano7545/workbuddy2api-panel`：`6cc16168` → `b242c71`（21 提交，52 文件 +2695/-437；含 8 个新测试文件）。源树 `workbuddy2api-panel-misakano` 先 `fetch misakano main` 再切至 `b242c71`。
- 方式：`python scripts/sync_workbuddy.py` 三方合并，干净 90 / 冲突 5 文件（`config/config.go` 1 处、`pool/pick.go` 1 处、`server/handler.go` 1 处、`upstream/client.go` 1 处、`upstream/headers.go` 4 处）/ 上游新增 8。冲突全为并集型逐块解决（版本注记取上游新口径、pick 全冷却兜底保留 UNABLE_FORCE 闸门并接上游 cost 参数、handler outcome 三分支并集）；冲突解决后 `--seal` 基线至 `b242c71`。
- **吸收项**：
  - 出站 prompt 双向脱敏（`a3123b8`，#378）：`features.redact_{enabled,words,allow}`——messages 里 API key/私钥/JWT/Bearer/口令赋值与自定义词换 `{{KIND_xxxxxxxx}}` 占位符发上游，回复（流式 SSE/非流式聚合）再还原原值，原值只在内存不落盘不进日志（`upstream/redact.go` 681 行 + 回归）。
  - `upstream.model_idle_timeout_seconds`（`3cd9f52`）：按模型/`model|effort` 覆盖流中空闲上限（1..3600，保存期校验），命中优先于全局 `idle_timeout_seconds`。
  - hub 吸收包（`3cd9f52`）：媒体派发保留线选号 `PickExcludingForRealmCost`（视频按 26/s、出图 6 预估扣费，免费档/余额未知放行）；出站 chat 体剔除 `store`/`prompt_cache_retention`；无业务码裸 HTTP 500 只换号不 `NoteError`（`ErrServer` 例外）；`doJSONRaw` 错误带 `WWW-Authenticate` 头。
  - 异常终态收尾（PR #387/`8bc1881`）：流式显式 abort/error/network_error 不再落 default 记 success；上游测试 `abort_outcome_test.go` 同步进树。
  - 指纹跟版（`4065421`/`277745e`）：CN 5.13.1/CLI 2.185.0、GL 5.12.5/CLI 2.181.0（含 `/v3/config` 三段 RPC UA + X-Requested-With）。
  - 余额聚合只计积分包（PR #395）：国际版明细同按 `CapacityUnit` 过滤。
  - 面板：账号池多选 + 批量暂停/恢复选号 +「只留已选，其余暂停」（PR #386）；到期提醒三档（可用/已暂停/已禁用，暂停号计入合计，PR #385 合入口径修正 `25d2f84`）；状态筛选「已暂停选号」（PR #384）；分组筛选空池守卫（PR #381）；主题按钮三态（`1f1e9fa`）；状态色条移至多选框左侧（`b242c71`）；国际版签到 realm 不再跳过（`a81092f`，#391）。
- **冲突并集解决（本地定制保留）**：①`config.go`/`client.go`/`headers.go` 四处版本注释取上游 THEIRS 新口径（5.13.1/5.12.5），本地 `migrateModelRateFilterSplit` 与 upstream 结构零冲突干净合并；②`pool/pick.go` 全冷却兜底：保留本地 `UnableForce` 钩子闸门 + 有序策略例外，加接上游 `cost` 参数（媒体保留线在兜底路径同口径生效）；③`server/handler.go` outcome 开关三分支并集：客户端断开→interrupted（本地 2026-11-12/13 口径）> 合成截断→truncated（本地）> 异常终态（error/abort/aborted/network_error）→stream_error 并记录 finish_reason（上游新增），顺序保证上游 `abort_outcome_test.go`（客户端在场形态）通过且本地断开语义不回退。
- **afree 装配接线（新键，漏接即死配置）**：门面新增 `UpSetRedact` 别名（`upstream.SetRedact` 包级配置）+ `SetModelIdleTimeouts` 经 `UpClient` 类型别名直达；启动（`internal/workbuddy/workbuddy.go`）与热更新（`workbuddy_config.go`）双点成对补 `SetModelIdleTimeouts(cfg.ModelIdleTimeoutDurations())` + `UpSetRedact(redact_enabled/words/allow)`，与 `IdleTimeout` 同批。两组键当前无 afree 面板控件面（键走手写 JSON，与 `pseudo_stream` 同口径，避免死控件）；上游原版面板入口控件随 vendor 树进仓可用。`model_idle_timeout_seconds` 改动入重启清单与上游一致（启动装配注入，热更新同点已补——双保险无害）。
- **本地补丁重锚**：无脚本锚点变更（8 处冲突均在合并层解决，PRESERVE 名单未受影响）；`config.example.json` 快照同步上游新增键面（`model_idle_timeout_seconds` 示例 + `redact_*` 三键，同区间手工三方吸收），`TestConfigExampleParses` 绿。
- **丢弃项**：无（上游全量吸收；新增面板页/端点随 vendor 树进原版入口，afree 自有面板不新增对应控件面）。
- **验证**：GOALL `go build`/`go vet` 绿；`go test $GOALL -count=1` 87 包全绿（含上游新增 8 文件）；`go test -race ./internal/app/` 绿。基线已 `--seal` 至 `b242c71`，`WorkbuddyVersion` → `2026.12.16-misakano+afree`。

  > **2026-12-16 审计勘误（F2，后续以此条为准，不改写上文史实）**：上文
  > 「`model_idle_timeout_seconds` 改动入重启清单与上游一致」**与现行代码不符**——
  > afree 侧重启判定在 `internal/workbuddy/workbuddy_config.go` 的
  > `RestartRequiredWorkbuddyFields`，其字段集不含 `model_idle_timeout_seconds`
  > （该键经 `applyWorkbuddyUpstream` 的 `SetModelIdleTimeouts` **热生效**，
  > 与启动装配共用单点，2026-12-16 审计 N1 后双点结构消除）。脱敏三键
  > （`redact_*`）同理：热更新 `UpSetRedact` 即生效，不入重启清单、不需重启。
  > 面板面：afree 主面板（`internal/workbuddy/panel_tab.html`）**无**脱敏/
  > idle 覆盖控件（属有意 vendor-only，与 `thinking` 五控件须经
  > `data-wb-path` 镜像不同——本轮维持现状，见审计报告 W1），
  > 上游原版面板入口（`/admin/workbuddy/`）的对应控件经 vendor 面板可用。
  > 「87 包」为 `go test $GOALL` 的 ok 行计数（`go list $GOALL | wc -l` 为 101 包，
  > 其中部分为无测试文件包不产生 ok 行）——后续报告须注明口径（F5）。

### 2026-12-14 — 04a6f267 → 6cc16168（16 提交；保留积分软线 + 429 retryable 收窄 + 导入导出 ZIP/勾选 + 面板到期/筛选；vendor 三方合并 2 文件 3 处冲突并集解决）

- 上游 `misakano7545/workbuddy2api-panel`：`04a6f267` → `6cc16168`（16 提交，19 文件 +1674/-143；含已 revert 的 agents 消融实验 8 提交，树面零净增量）。源树 `workbuddy2api-panel-misakano` 先 `fetch misakano main` 再快进至 `6cc16168`。
- 方式：`python scripts/sync_workbuddy.py` 三方合并，干净 71 / 冲突 2 文件（`pool/pick.go` 1 处、`pool/state.go` 2 处）/ 上游新增 1（`pool/reserve_soft_test.go`）；冲突全为并集型逐块解决（上游 continuation 选号参数 + 本地 AccountEnabled/PoolEnabled 双门同时保留）。冲突解决后 `--seal` 基线至 `6cc16168`（`scripts/workbuddy-vendor-baseline.json`）。
- **吸收项**：
  - 保留积分软线 `pool.reserve_credits_soft`（`442d190`）：余额跌破软线只停新会话，已绑定会话续到硬线才换号（防临界点换号整段前缀缓存重算）；`reserve_credits_by_uid` 覆盖优先（含清仓号）；默认 0 = 关闭零回归。`selectable/reserveBlocked` 加 `continuation` 参数：粘性命中（PickByUIDForModel/PickByUID）按硬线，普通轮换/兜底/ServableNow/状态口径按软线。
  - 429 字段收窄（`2fab825`，#356 后续）：上游 6000/6004 模型级限流只带 `reset_at` 不再标 `retryable:false`（换模型即可继续，标死会整轮打死客户端）；`retryable:false` 只给自家窗口百分比停车（`modelBlockAllWindowQuota`）。
  - 账号导入导出 ZIP/勾选/子集 + 导入前批次备份可整批回滚（PR #362，含 autobot 借鉴实现 `2e209b2`；`internal/panel/import.go` +902 行，新增 `accounts_export_test.go`/`import_preview_test.go`）。
  - 面板：到期提醒单列禁用/暂停账号不计合计（PR #380）；记住账号池鉴权状态筛选首访仍全部（PR #379）。
- **冲突并集解决（本地定制保留）**：`pick.go` 普通轮换 selectableOf = 本地 `AccountEnabled && PoolEnabled` 双门 + 上游 `continuation=false`（软线）；`state.go` 粘性直取 = 双门 + `continuation=true`（硬线）。上游软线语义与本地总闸语义正交，两者同时生效；`pool/pick.go`、`pool/state.go` 本就在 `vendor_workbuddy.py` PRESERVE_RELATIVE 名单内（行 482/488），re-vendor 不回退。
- **本地补丁重锚**：无额外锚点变更（`reserveBlocked` 第三参在 `nopick.go:64`、`pick.go:449` 兜底、`window.go:246` 探针、`state.go` ServableNow/SlotWait/statusOf 五处调用点随上游同批更新，均按 false=新会话口径）。
- **afree 装配接线（新键，漏接即死配置）**：`SetReserveCreditsSoft(cfg.Pool.ReserveCreditsSoft)` 启动（`internal/workbuddy/workbuddy.go:189`）+ 热更新（`internal/workbuddy/workbuddy_config.go:177`）成对补齐，与 `SetReserveCredits/ByRealm/ByUID` 同组。桥接层零改动（`SetReserveCreditsSoft` 经门面 `Pool` 类型别名直达）。`reserve_credits_soft` 不入 `RestartRequiredWorkbuddyFields`（热生效，与硬线同口径）。
- **丢弃项**：agents 消融实验脚本（`dbc2f1d`..`7ce21b8`，上游已 revert 回 `442d190`，vendor 树无残留）；`cmd/server/reserve_soft_config_test.go` 不入 vendor（`cmd/server` 不拷，与既有口径一致，配置面语义由 `reserve_soft_test.go` 钉住）。
- **验证**：GOALL `go build`/`go vet` 绿；`go test $GOALL -count=1` 全绿（含上游新增 `reserve_soft_test.go`）；`go test -race` 全 GOALL 绿（含 pool/server/scheduler）；三审计脚本（i18n 正/反向、endpoint）0 缺口。基线已 `--seal` 至 `6cc16168`。

### 2026-12-12 — 0d040ef7 → 04a6f267（43 提交；指纹跟版 5.12.3/5.12.4 + responses 有状态归档 + 伪流式/出站节拍/每日预算/模型路由等新键 + 客户端接入页；vendor 三方合并 6 冲突并集解决）

- 上游 `misakano7545/workbuddy2api-panel`：`0d040ef7` → `04a6f267`（43 提交，86 文件 +8790/-375，含十余个 autobot 逐 PR 吸收）。源树 `workbuddy2api-panel-misakano` 先 `fetch misakano main` 再快进。
- 方式：`python scripts/sync_workbuddy.py` 三方合并，干净 95 / 冲突 6 / 上游新增 8（`agentcfg` 新包 + panel/agentconfig 三件 + 时长校验前端测试 + server/advisory·shape + upstream/advisory·zz_live_377 探针测试）；冲突全为并集型逐块解决（config 三块导入/Pool 字段/Default 缺省、config_test 双保留、checkin_retry 导入双保留、logging 字段双保留、handler 注释与 outcome 开关双保留、persist 取本地分层结构）。
- **吸收项**：
  - 指纹跟版：CN 5.12.3 + GL 5.12.4 静态拆包、`x-client-version` 归入版本族对拍门禁（`04a6f26`/`6986f7a`/`64d2457`；#377 加油站真机探针结论：UA 不是门槛、axios 头族能领积分）。
  - `/v1/responses` 有状态（PR #367）：store 归档 + `previous_response_id` 回放 + 单条上限提前到 begin 判；会话成本归集（PR #369，归档带 conversation key + usage/conversations 端点）。
  - 伪流式 `server.pseudo_stream`（PR #359，默认关）：流式先完整聚合、成功后合成 SSE，流内断流可无损换号。
  - 每账号出站节拍 `pool.min_dispatch_{interval,jitter}` + `pool.dispatch_max_wait`（PR #348，默认关）；时长校验正则接受裸 `"0"`（#348 三默认值形态，`00dd4ed`）。
  - 每账号每日积分预算 `pool.daily_credit_limit`（PR #364，默认关）+ 保留积分账号级覆盖 `pool.reserve_credits_by_uid`（上游 #68）。
  - `models.routes` 有序路由表（PR #350）：裸模型名按序通配改写到目标域/模型，`override_catalog` 强制改写；校验在保存期点名（`normalizeModelRoutes` + 测试）。
  - 面板「客户端接入」页（PR #372）：按客户端生成可粘贴配置（新包 `agentcfg`，脚本 PACKAGES 已登记）；「测试」改为真实能力探针（PR #371，必须真调一次 Read）；X-BuddyHub-Session-ID 稳定会话键与 429 可重试信息（PR #356）；CN 计费 401 换兄弟域改为显式配置默认关（PR #360，`cn.billing_fallback`）。
  - Codex 指令首句中性化 + 面板按模型清冷却（PR #354；vendor 新增双参 `ClearCooldown(uid, model)`，与本仓既有单参账号级解冷却同名撞车——本地单参改名 `ClearAccountCooldown` 并改面板/测试两处调用点，语义不变）；CORS 的 null/file:// 来源仅启用 API Key 时放行（`1388446`）；Anthropic `models.list` 本机页面跨域读取（PR #363）；导入接受裸 token、导出带备注、CN 签到活动结束后不再写（PR #373）；非流式 200 内错误帧换号、流式转号窗口延后、余额刷新按活跃分档（PR #366）；11-128 改为同号同 body 重发（PR #358）；已产出内容的流出现错误帧时仍罚号（handler 冲突块 THEIRS 侧）；预留积分阈值 + 两个只读 MCP 预检工具（PR #352）；`cached_tokens` 为 null 时不再伪造 0（PR #355）。
- **本地补丁重锚**：
  - `pool/persist.go` 冲突取本地分层（`applyAccountFactsLocked` 事实层 + 本机统计段）；上游新增的每日积分当日计数恢复（`DailyCreditDay/DailyCreditSpent`）补进 `applyAccountFactsLocked` 尾部（此前本地恢复路径漏此字段，重启即绕过预算），并补 `cst` 导入。
  - `server/handler.go` outcome 开关：保留本地「客户端先走 → interrupted / 合成截断终态 → truncated」两分支（先于 success 判定），上游错误帧罚号块并入 SawErrorFrame 分支；`ctx`/`convKey` 两字段在 logging.go 双保留；models 端点注释合并（stale 回放语义 + 双协议说明）。
  - `config/config.go`：导入双保留（`livecfg` + `pool`）；Pool 字段并集（本地 Strategy/AccountOrder + 上游节拍三键）；Default 缺省并集（节拍关闭缺省 + 倍率筛选 0.2）。
- **afree 装配接线（漏接即死配置）**：
  - 启动 + 热更新成对补：`SetDailyCreditLimit(pool.daily_credit_limit)`、`SetDispatchGate(MinDispatch{Interval,Jitter}Dur, DispatchMaxWaitDur)`、`SetReserveCreditsByUID(pool.reserve_credits_by_uid)`（workbuddy.go / workbuddy_config.go）。
  - `cn.billing_fallback`：启动与热更新双填 `up.BillingFallbackCN`，显式 `billing_base` 时恒关（与上游 `applyCNChatBase` 同序同语义）；整表替换赋值（旧切片不回写）。
  - livecfg 快照双填 `ModelRoutes`（启动 + 保存热应用），漏填 = 路由表恒空。
  - `PseudoStream` 经 `ServerConfig` 装配期填入（`cfg.Server.PseudoStream`），并补进 `RestartRequiredWorkbuddyFields`（`server.pseudo_stream` 改动需重启）；本仓面板不暴露该开关（键只走手写 JSON，避免死控件）。
- **丢弃项**：无（上游全量吸收；新增面板页/端点随 vendor 树进原版入口，afree 自有面板不新增对应控件面）。
- **验证**：GOALL build/vet 绿；`go test $GOALL -count=1` 全绿；三审计脚本（i18n 正/反向、endpoint）0 缺口；基线已 `--seal` 至 `04a6f267`（`scripts/workbuddy-vendor-baseline.json`），`WorkbuddyVersion` → `2026.12.12-misakano+afree`。

### 2026-12-11 — eab03247 → 0d040ef7（3 提交；账号显示名回落昵称 + 积分副标题区分；vendor 三方合并零冲突）

- 上游 `misakano7545/workbuddy2api-panel`：`eab03247` → `0d040ef7`（3 提交，5 文件 +87/-24，全在 `internal/panel/`）。源树 `workbuddy2api-panel-misakano`，`scripts/sync_workbuddy.py` 三方合并，62 文件干净合并 0 冲突（本地已删 1 个上游测试文件继续跳过）。
- 吸收：
  - `654c603` / PR #349：没写备注的账号显示名回落到服务端昵称，不再各页面各拼 uid8。`remarkName/remarkText` 收口判定（备注 → 昵称 → 调用点兜底），新增 `accountOf/nicknameOf/remarkNameWithUID`；单列账号标识的表（用量按账号/限流明细/配额扫描）用 `remarkNameWithUID`，昵称与 uid 同时保留。
  - `178da9c`：总积分副标题区分「本区间无请求」与「有请求·上游未回积分」（#375），原只写「无样本」读不出是哪种。
- 本地定制保留：vendor 树直接吸收，`fetch('api/...')` 注入零漂移（84 行相对基址仍在）；根门面与既有钩子未动。
- 版本：上游 appVersion 仍 `dev`，基线推进到 `0d040ef7`（`scripts/workbuddy-vendor-baseline.json`），`WorkbuddyVersion` 同步推进到 `2026.12.11-misakano+afree`。
- 验证：见本次提交前 GOALL build/vet/test 全绿（workbuddy panel 前端测试含上游新增 node 断言）。

### 2026-12-10 — 72685464 → eab03247（1 提交；renew_dead 登录取证 + 死法分类）

- 上游 `misakano7545/workbuddy2api-panel`：`72685464` → `eab03247`（1 提交，2 文件 +95/-30）。
- 吸收：`eab0324`「重登换了新凭证就撤掉 renew_dead；补 renew_dead_kind 区分死法」
  （#370）。`renewDead` 原先只在 refresh 成功时清，而两条重登路径不清：面板 OAuth
  重登（`saveLoginAuth` → `Pool.Add`，对已在池的号只换 `e.a`）与目录投放新
  `auths/*.json`（`Reconcile` → `AdoptNewer` 搬令牌）。两种路都补 `ClearSessionDead`
  （内存态 `renewDead` + 落盘的 `sessionDeadFails` 一起清），否则号已拿到可用新 RT
  却仍挂「不可续期」，还可能被保活排除、永远等不到能清它的那次 refresh。
- 顺带把死法透出为 `renew_dead_kind`（revoked / expired / invalid_grant / 12153 /
  gateway401 / unknown，取自三处调用点已在算的 `upstream.RefreshDeadKind`），面板
  标签显示「不可续期 · revoked」，运维据此区分「等窗口过了重登就行」与「号彻底废了」。
  该字段与 `renewDead` 同生命周期、同样不持久化。
- afree 侧：`ClearSessionDead`/状态归零逻辑随 vendor 整体吸收；本仓面板不消费
  `renew_dead_kind`（只在上游原版面板 `/admin/workbuddy/` 显示），afree 自己的 WB
  页无需改动。
- 版本号：`WorkbuddyVersion` → `2026.12.10-misakano+afree`；seal 基线 `eab03247`。
- 方式：`scripts/sync_workbuddy.py` 三方合并，干净 61 / 冲突 0 / 上游新增 1
  （`panel/login_renew_dead_test.go`）；改动面 12 文件（pool 4 + scheduler 2 + server 1
  + panel 3 + 两个测试文件），本地补丁全部保留。
- 验证：`go build $GOALL`、`go vet $GOALL` 全绿；`go test $GOALL -count=1` 无失败；
  `go test -race ./internal/app/` 通过（45s）。

### 2026-12-09（二次）— 5aa4b063 → 72685464（5 提交；DSML 残片剪除 + 统计层别名归并 + 连坐解除）

- 上游 `misakano7545/workbuddy2api-panel`：`5aa4b063` → `72685464`（5 提交，27 文件 +749/-35）。
- 吸收：
  - `bea4d53` DSML 无包裹闭标签残片剪除：`upstream/dsml.go` 重构出 `emitVerbatim`/`stripResidueLines`/`pending` 半行缓冲（整行只有闭标签才剪，正文引述不动），handler 增加 `Residue()` 指标与 WARN 日志；本地「单竖线漂移」补丁随新结构重锚（`emitVerbatim` 两处回吐改用 `r.inBlockOpen`/`markupCloseFor`）。`dsml_test.go` 冲突按并集解决（上游残片测试 + 本地单竖线测试全部保留）。
  - `9f2939a`：严格客户端（agents 不带 tool 字段）兼容纯 usage 帧；统计层模型别名归并 `models.merge_aliases_in_usage`（默认**关**，聚合时读 livecfg 快照热生效）；11140 连坐暂停一键解除（`server.ReleaseRestriction` + `panel /panel/api/restriction/release`）。
  - `7268546`：面板余额趋势 7 天色板 `--bh-1..7`（纯 CSS）。
- afree 装配接线（上游 `cmd/server/main.go` 无本仓入口，漏接即死配置）：
  - `rec.SetAliasMerge(...)`：报表口径按 livecfg 快照把客户端别名并到真实模型（**一跳**，不做传递闭包）。
  - `livecfg.Snapshot.MergeAliasesInUsage` 双装配点（启动 + `SaveWorkbuddyConfig` 热更新）。
  - `PanelConfig.ReleaseRestriction`（gwRef 闭包）+ `ServerConfig.RestrictionHold`（`upstream.restriction_hold_seconds`，缺省 1800s）——此前该保护在 afree 恒不生效、面板设置是死配置，本次一并接通。
  - vendor 脚本 `scripts/vendor_workbuddy.py` 的 `upstream/dsml.go` REWRITES：旧 `emit.WriteString` 与新 `emitVerbatim` 两代锚点并存（各按 (0,N) 放行，base/theirs 同规则可命中）。
- 版本号：`WorkbuddyVersion` → `2026.12.09-misakano+afree`；seal 基线 `72685464`。
- 验证：GOALL build/vet 绿；WB `upstream`/`server`/`usage` 包测试通过；全量 `go test $GOALL -count=1` 绿（含 -race internal/app）。

### 2026-12-09（补）— 原版入口恢复上游面板全量 UI；积分历史/余额趋势后端装配

- 用户澄清（2026-12-09）：afree 自己的面板不加积分历史/余额趋势 UI，但**原版入口**
  `/admin/workbuddy/` 必须与上游一致、功能可用。此前的 S18 删除被应用到了 vendored
  面板，属于过度收敛——本次回灌上游 `panel/app.js`、`panel/index.html`、
  `panel/frontend_test.go`，只保留两项挂载适配：app.js 出站基址 `api/`（脚本拷贝段）
  与测试期望同口径（frontend_test.go REWRITES）、上游「代理池」导航项隐藏（afree 出口
  由自己的代理池接管，该页在 afree 无执行层）。
- 后端装配（否则原版 UI 恒 501）：`balance.Recorder`（balance_history.json，启动即
  采样）与 `credithist.Ledger`（credit-history.json，挂到 `upstream.Client.
  SetCreditObserver`）在 `StartWorkBuddy` 创建并注入 Scheduler/Panel。
- 脚本：`app.js`/`index.html`/`frontend_test.go` 移出 PRESERVE_RELATIVE（恢复随上游
  更新）；删除 `credit_frontend_adversarial_test.go` 负向守卫与其登记。
- 验证：本机测试镜像（test-20261209-freepi）冒烟——`/admin/workbuddy/` 200 且页面含
  `creditHistDetails`/`view-balhist`；`/admin/workbuddy/api/credit_history`、
  `/balance_history` 均 200（修复前 501）；panel 包全量测试绿。

### 2026-12-09 — 18c5c38b → 5aa4b063（18 提交，7 文件冲突三方合并；限流事件账本/账号备注/额度扫描配置）

- 上游 `misakano7545/workbuddy2api-panel`：基线 `18c5c38b`（2026-12-07）→ `5aa4b063`（2026-12-08），18 提交 47 文件 +2382/-276；`sync_workbuddy.py` 三方合并，基线已 `--seal` 至 `5aa4b063`。
- **吸收项（逐 diff 核过）**：
  - `ratelimit/events.go`（新 311 行）+ `handler.go`：真实限流事件账本，区分上游 6004 / 上游 429 / 本地 token / 本地池积分来源；面板限流页 `events` 字段、按来源拆分「吃紧」计数、`account_quota` 操作。
  - `pool` 账号备注 `Remark`（落 state.json，面板全站显示备注，PR #344）+ 落盘往返测试。
  - 额度扫描：`normalize` 钳制周期/批量/阈值；`SetQuotaScanParams` 让批量与失败阈值真正热改；`pool.quota_scan_enabled` 进 restartRequiredFields；配置页补齐控件（PR #343）。
  - `proxypool` 首轮探测屏障（issue #340）：重启头几秒经代理出站等 `CheckAll` 一轮，避免假 503；`main.go` 把探测/预热前移到所有经代理启动路径之前。
  - `upstream/sanitize`：identity 档下工具描述也洗身份句/品牌词（#337）；`usage.ModelWindow` 增 `CreditSamples`（积分样本数，0 显示「—」）。
  - `cmd/server/config.go` 的 `FillMissingConfigKeys`（启动补齐新配置项）随 `internal/config` 拷贝进 vendor 树；afree 不走上游 main，该函数在 afree 侧不触发（无副作用）。
- **冲突解决**：
  - `pool/persist.go`、`pool/state.go`：保留 afree 的「账号事实 vs 本机统计」分层（`applyAccountFactsLocked`）与 `PoolEnabled/AccountEnabled/签到尝试徽章` 本地字段；把上游新增的 `Remark` 补进 `accountfacts.go` 与 `statusOf`。
  - `config/config.go`：两处插入型冲突取并集——上游 `FillMissingConfigKeys` 全块 + 本仓 `migrateModelRateFilterSplit`；`normalize` 里上游额度扫描钳制 + 本仓倍率筛选校验并存。
  - `config/config_test.go`：上游 `TestFillMissingConfigKeys` 与本仓 `TestModelRateFilterDefaultsAndValidation` 均保留。
  - `panel/app.js` / `index.html`：按 2026-12-06 用户决策**保持 afree 版**（无积分历史/余额趋势/三日志页签改版），上游对应 UI 不回灌。
  - `panel/frontend_test.go`：保留本仓的 `TestAppJSLogsMergedTabsAndCsvWiring` 丢弃结论（上游同名测试断言已移除 UI），改注释说明；`credit_frontend_adversarial_test.go` 保留负向守卫 `TestBndCreditFrontendRemoved`。
- **afree 侧接线（不改则功能静默缺失）**：
  - `newModelLimitsTracker` 增 `EventPath`（`limit_events.json`，与 state.json 同目录）与 `UsageRow.CreditSamples`——否则事件账本只在内存、面板积分样本恒 0。
  - 启动与热保存改调 `SetQuotaScanParams`（桥接新增 `SchedSetQuotaScanParams`），批量/阈值改完立即生效。
  - `RestartRequiredWorkbuddyFields` 增 `pool.quota_scan_enabled` / `pool.quota_scan_models`（afree 自有清单，漏列=提示已生效但没扫）。
- **丢弃项**：上游积分历史/余额趋势 UI 与 `TestAppJSLogsMergedTabsAndCsvWiring`（2026-12-06 用户决策，负向守卫锁定）；`FillMissingConfigKeys` 在 afree 无装配入口（上游 main 专有），随树保留不接线。
- **验证**：GOALL build/vet 绿；`go test` 全 GOALL `-count=1` 与 `-race` 全绿；workbuddy panel/pool/ratelimit/proxypool 包测试通过。

### 2026-12-07 — 0bd4cff8 → 18c5c38b（51 提交，7 文件 16 冲突三方合并；vendor 脚本锚点随上游 connpool 重构修复）

- WorkBuddy（`misakano7545/workbuddy2api-panel` 主线，三方 vendor 合并）：基线 `0bd4cff8`（2026-12-03）→ `18c5c38b`（2026-12-06），51 提交 88 文件 +7422/-1057。
- **vendor_workbuddy.py 修复**：①PACKAGES 扩 `quotascan`/`taskhist`（PR #323/#326 新子包；alert/probe 属本地已删包，sync 跳过机制正确，不入清单）；②ChatHTTP 锚点分两树形态（上游 connPools 字段段插入，旧锚点失配——构建函数内联双形态择一）；③`roundTripCloseIdle` 计数元组 (1,1)→(1,2)（上游 header-timeout 路径新增第二处清池，PR #323 族）。
- **吸收项**：出站连接池按凭据隔离（connpool，PR #324）、会话 MRU 候选列表（PR #322）、按模型首字节超时 + 认证债务可观测（PR #323）、账号任务历史 taskhist（PR #326）、额度主动扫描 quotascan（PR #323，默认关）、models.bare_realm 三档域偏好、裸名域不被 CN 未知闸拦死（bdfb799）、pattern 引用 NUL 编不过丢弃（903d109）、CSV 导出（#329）、单模型测试端点（#334）、旧目录账号迁移只跑一次（#336）。
- **丢弃项（带原因）**：①`alert`/`probe` 子包不恢复——afree 无装配入口（死配置判据，2026-11-15 删除决策维持）；②PR #331/#332 纯前端改版（hero-grid/三日志页合并/积分历史回归）不吸纳——afree 面板 S18 积分历史移除是 2026-12-06 用户决策（负向守卫 TestBndCreditFrontendRemoved 锁定），afree 增量日志流（archive 感知 + since_seq）为本仓定制语义；据此丢弃 `TestAppJSCreditHistoryFormatting`/`TestAppJSLogsMergedTabsAndCsvWiring`/`TestQuotaScanViewWiring` 三个断言上游 UI 的测试，并摘除 app.js 中指向 OURS UI 不存在元素的自动合并死块（sCreditsExpBadge/setLogTab/logTabs）。
- **冲突解决（7 文件 16 块）**：config.go 取并集（QuotaScan 组 + ModelRateFilter 双域组）；panel.go 并集（taskhist/session import 双保留；models/test 与 models/refresh 双路由）；handler.go #1 取 OURS（afree 有序策略「只查不建」门控注册语义）、#2 三 case 并集（interrupted/truncated + 上游工具调用流截断 WARN）；client.go 并集（connPools + ObserveAccount 钩子；按模型首字节超时代码 + afree 出站收敛注释）；app.js/index.html 全取 OURS（理由见丢弃项）。
- **适配项**：afree `LookupForModel`（有序策略只查不建）适配上游 MRU 结构——entry.uid 单值 → uids 列表，改取 `lead()` 校验首位可用性。
- **教训（新增）**：合并解决冲突期间**不得再裸跑 `sync_workbuddy.py`**（无 --report/--seal 参数即重跑合并，会把已解决的冲突态整个覆盖回冲突态；本次因此返工一轮）。
- 验证：GOALL 全量 build/vet/test 79 包全绿（含 wb 新测试）+ `-race ./internal/app/`；版本常量 WorkbuddyVersion → 2026.12.07-misakano+afree。


### 2026-12-03 — 本地补丁：刷新模型同步失效 /v1/models 动态缓存

- 现象：面板「刷新模型」只清 global 1h 缓存与面板快照，`server.dynamicModelsCache`
  （/v1/models 的 CN/GL 目录，TTL 10min）不动，点完刷新对外目录仍可能旧 10 分钟。
- 修复：`server/handler.go` 新增 `InvalidateDynamicModelsCache()`（清 ids/fetched/
  负缓存）；`panel/panel.go` 增加 `SetServerModelsCacheInvalidator` 钩子并在
  `modelsRefresh` 调用（panel 不能反向 import server，钩子由装配层注入）；
  `internal/workbuddy/workbuddy.go` 装配点接线；`afree_bridge.go` 补两个别名。
- 回归：`server/models_cache_invalidate_test.go`。
- 两个 vendor 文件属上游跟踪文件（非整文件 PRESERVE），下次三方合并按本地补丁保留。

### 2026-12-03 — 本地补丁：新增身份默认禁用补齐两条路径

- 四平台共同不变量“新增身份默认不参与路由”，WB 原有 `panel/login.go`、
  `panel/import.go` 两处显式 `SetPoolEnabled(false)`；审计发现 `panel/apikey.go`
  （静态 API Key 添加）与热重载新号（`pool.Reconcile` → `upsertLocked`）漏了，
  新号以 `pool_enabled=nil`（读语义=启用）直接进入选号。
- 修复：`auth.PoolEnabledExplicit()` 区分“文件缺项/显式 true”；`pool.Reconcile`
  新号分支缺项落 false（暂存复活沿用原意志）；`apikey.go` 在 `Pool.Add` 后补
  `SetPoolEnabled(false)`（先入池，宿主观察者才能回读到该号并持久化禁用意志）。
- `scripts/vendor_workbuddy.py` 将 `panel/apikey.go` 登记进 `PRESERVE_RELATIVE`，
  re-vendor 不冲掉。
- 回归：`panel/add_default_test.go` 新增 `TestAddAPIKeyDefaultsPoolDisabled`、
  `TestReloadNewAccountDefaultsPoolDisabled`；WB 全模块 `go test` 26 包通过。

### 2026-11-23 — 5b40d46 → d221c721（6 提交，0 冲突 + PRESERVE 交集 2 文件处置 + 上游 dev→main 分支迁移）

- 上游 `misakano7545/workbuddy2api-panel`：同域同名优惠模型补标签（disambiguatePromoNames，issue #286）、generate_video 三个 reference_* 参数（mcp）、提交阶段 4xx 不罚号不换号（videos）、参考素材对象数组形状修复、auth 过期夹具相对时钟化、README。6 提交 7 文件 +187/-12。
- **上游分支迁移**：dev 分支消失，默认分支回归 `main`（历史连续——`git log 5b40d46..misakano/main` 直接列出，非强推分叉）。vendor 脚本无分支硬编码（源树本地 main ff 对齐即可）；"…,dev" 提示文案是上游 appVersion 值非分支名，脚本无需改。
- vendor 脚本部分：`mcp.go`/`videos.go`/`videos_test.go` 直接合并 0 冲突，新增 `server/model_name_dedupe_test.go`；上游 README.md 不在 vendor 面（仅拷 internal/ 子树）。
- **PRESERVE∩上游改动 2 文件处置**（按 2026-11-19 教训流程先交集后同步）：
  - `server/handler.go`：上游新增 disambiguatePromoNames（modelList 末行调用 + 独立函数，同域内与兄弟模型重名且有 promo_label 的条目改名「名（标签）」，防只认 name 的客户端选免费行发付费 id）——手工移植进本仓活树（照抄上游原样，含 key(e) 用改名后 name 的防御性 `--` 细节，与上游保持一致便于后续对照）；本地 afree 补丁面（白名单过滤/四级 context 查找等）未受影响。
  - `auth/expires_test.go`：**上游独立重做了本仓 2026-11-21 的同一修复**（cliMillis 改 `now+28d` 相对时钟，语义完全等价；仅注释措辞与 int64 转换差异）——零吸收，保留本地版（带 afree 除雷背景注释），PRESERVE 登记维持。
- 版本号：`WorkbuddyVersion` 2026.11.21-misakano+afree → 2026.11.23-misakano+afree，基线注释改记 d221c721。
- 验证：主 module `go build`/`vet`/`test -count=1` 全绿；workbuddy module build/vet 全绿 + 全量 test 全绿（server 32.6s 含新增 model_name_dedupe/videos 测试、auth 0.19s）；`go test -race ./internal/app/` 全绿（40.9s）。源树 main ff 至 misakano/main（d221c721）。

### 2026-11-21 — 3412082 → 5b40d46（24 提交，0 冲突 + PRESERVE 9 文件补吸收 + vendor 测试时间炸弹除雷）

- 上游 `misakano7545/workbuddy2api-panel`：ASR/TTS 语音端点闭环（issue #277：upstream/speech.go + server/audio.go + TTS 缺 done 判截断/ASR 认 response_format）、11102 模型 id 不存在归请求级不换号白打全池（#280）、同轮助手文字与工具调用合并回放（PR #281）、登录绑定号池出口（login_bind_proxy，登录与后续任务同出口防风控关联）、预告救援可关+身份自报前缀（narration_enabled，#273）、跨账号缓存探针（probe/crossacct，结论=按账号隔离）、今日救援统计卡、pool/nopick 选号失败原因观测、rescue_trace 判据枚举化（#245 后续）。全部随 vendor 三方合并落入（上游新增 21 文件，合并 19 文件 0 冲突）。
- **PRESERVE∩上游改动 9 文件静默漏吸（2026-11-19 同款缺陷第二次复现）**：livecfg/livecfg.go、panel/app.js、panel/index.html、panel/login.go、panel/panel.go、server/continue.go、server/handler.go、server/toolonly.go、upstream/client.go——sync 后按 2026-11-19 教训做交集检查抓出，`.tmp/wb_preserve_merge.py` 逐文件 git merge-file(base 3412082/ours 活树/theirs 5b40d46) 补跑，9 文件全部干净合并（afree 本地改动与上游改动无重叠），吸收率复核 100%。
- **vendor 测试时间炸弹除雷**：`auth/expires_test.go` fixture 写死 `expiresAt=1795254516410ms`（≈2026-11-21T09:48Z），同步当日全量测试起落进 `NeedsRefresh(1h)` 窗口恒炸（auth 包本次上游未改，纯日期过期非同步引入）——改相对时钟 `time.Now().Add(28d).UnixMilli()`（形态保留、语义不变），登记 `vendor_workbuddy.py` PRESERVE（logstore_test ④ 同款教训：不登记会被 re-vendor 冲回写死值）。
- **新配置键的 afree 装配判定（本轮零装配改动）**：`tts_enabled`/`asr_enabled` 缺省 false 且 afree 主 mux 不挂 /v1/audio/*（404，死配置判据不暴露开关）；`narration_enabled`/`login_bind_proxy` 在 vendored livecfg 以取反字段（NarrationOff/LoginBindOff）承载，零值=开启——afree 未接线时行为与改前完全一致（预告救援照常、登录绑定逻辑随 vendored proxypool 现有接线自动生效）；新键住上游 cmd/server/config.go（非 vendor 面），afree vendored config.go 不承载。面板新增「今日救援」统计卡经 `RescueToday` 回调取数，未接线时返空=显示 0，无行为影响。
- module 根 `config.example.json` 手工吸收上游 4 新键（宽松 Unmarshal，TestConfigExampleParses 不受影响）；`internal/probe/crossacct.go`（//go:build ignore 探针脚本）与 `internal/alert` 同判——非编译引用面，不扩 PACKAGES；上游探针结论「前缀缓存按账号隔离，换号=从零重吃」与本仓 session 粘性/cache key 设计一致，仅留档。
- 版本号：`WorkbuddyVersion` 2026.11.19-misakano+afree → 2026.11.21-misakano+afree（自维护日期戳，不跟上游 dev）。
- 本地定制幸存核对：chatStat ctx 归因（logging.go 上游未触碰）、truncated 单列（reqlog/continue——continue.go 上游 +4 行经 merge-file 干净合入）、补签节奏锁（checkin_retry.go 上游未触碰）均无损。
- 验证：`go build`/`go vet`（三 module 显式列出）全绿；`go test`（三 module）`-count=1` 全绿（含新 voice/audio/speech/ws 测试）；`CGO_ENABLED=1 go test -race ./internal/app/` 全绿。源树 main 已 ff 至 misakano/main（`5b40d46`）。

### 2026-11-19 — 10d01b4 → 3412082（约 60 提交，批量 vendor 同步 + PRESERVE 文件手工吸收）

- 上游：misakano7545/workbuddy2api-panel（dev），vendor 三方合并（`scripts/sync_workbuddy.py`）；基线 `10d01b4`（2026-11-14）→ `3412082`。源树先 `merge --ff-only misakano/main`（misakano/main 已推进 `10d01b4..3412082`，源树本地 main 需先前进）。
- **本节新流程教训（首次踩坑）**：`sync_workbuddy.py` 的 base/theirs 由 vendor 脚本构建，PRESERVE 登记文件在 base/theirs 构建时都被活树字节顶替 → 三方合并对这 86 个 PRESERVE 文件退化成三方同文，**上游对它们的更新被静默丢弃**（`t_data == o_data → continue`）。本轮上游改动 ∩ PRESERVE = 36 个文件全部漏吸，直到 `go build` 报 `decryptWBEncrypted` 签名失配才暴露。修复：`.tmp/resync_preserved.py` 对 36 文件用上游真实字节（`git show`）重建 base/theirs 逐文件 `git merge-file` 补跑（4 个改写面文件 client.go/desktop.go/report.go/index.html 先重放 EGRESS/panel 改写规则）。**后续同步必做**：`git diff <旧基线>..<新基线> --name-only` 与 PRESERVE 清单求交集，非空即跑补脚本。
- 主体吸收（上游约 60 提交）：`/v1/responses` 保真回放思维链（PR #252/#272——tool_call_id 保留/托管工具回执跳过/compaction 密文不当摘要/相邻 assistant 项保持成组）、tools schema 深度规整+11129 误判连败阻断（PR #251/#267）、11152 登记+schema 关键字纠偏（733942a）、**CN 客户端升 5.11.3 + X-Client-* 三头**（96265d7，issue #257；国际版保持 5.9.4 原头集；小程序口径撤桌面三头 77ca3fe）、首帧 error 帧请求级错误立即 400（ae44d73）、updater 30 分钟重试+0 字节临时文件防留（253864d）、早到结果重排按最近声明配对（e14a3d0，PR #254）、异步换段 Close 回收（PR #263）、narration/toolonly 救援判据系列（「已完成」出口/无标点末句/半角点不算句末/等用户拍板措辞拦救援——多轮迭代）、实时任务卡系列（panel：2 分钟一轮/缓存/后台跑）、**暂存号 parked 机制**、**模型规则 ModelRule 表**（ruleIDs 引用+recomputeRulesLocked）。
- 冲突 12 文件 25 hunk（PRESERVE 补跑脚本），取舍记录：
  - `auth/auth.go`（3 hunk）：上游加密信封重构（wbDoc 以解密原文档为底回写+expiresAtMillis 毫秒口径，8622073）为体，叠加本仓三键外置（poolEnabled/accountEnabled/nicknameLocked 字段+AccountPrefProvider 回填+SaveAtomic 不写回意志键）。
  - `loginsite.go`：取上游（CN 5.11.3/GL 5.9.4/CLI 按域 2.176.0·2.165.0）。
  - `panel/import.go`：取上游覆盖求证的有界并发形态（verifyImportOverwrites+总时限），本仓「导入即禁用」护栏挂进 commit 闭包（SaveAtomic 前 `SetPoolEnabled(false)`，新增/覆盖成功两路径都经它，落盘即禁用态）。
  - `pool/persist.go`：保留本仓 applyAccountFactsLocked 收敛结构，补 `e.ruleIDs = append(..., s.ModelRules...)` 引用落地（规则本体由装载期 applyRulesLocked/recomputeRulesLocked 展开，上游 parked/rules 装配链已自动合并）。
  - `scheduler/checkin_retry.go`+test：上游参数化重构（节奏快照作参传 goroutine+checkinRetryMinGap+defer 整批出队）与本仓 retryDelaysMu 锁融合——minGap 纳入同锁（retryDelaysSnapshot 改返回 `(delays, minGap)` 两值），测试 shrinkRetryDelays 锁版设置双变量；上游新测试 TestCheckinRetryDedupesAndStaggers 保留。
  - `upstream/webagent.go`：全取上游「finish 收口先 <-done 再读」形态（join 后读消 race），退役本仓 2026-10-30 的 atomic 计数方案（注释同步改口）。
  - `panel/logstore_test.go`（7 hunk）：上游独立修复了同一时间炸弹（dayAgo/dayTS 相对日期 helper，与本仓 ④ relDay/dayTSRel 语义等价）——全取上游并退役本仓 helper。
  - `upstream/sanitize.go`：上游键名修正（billing-header）+ 本仓身份指令剥离段（issue #187 的 identify yourself as/model_identity）合成；剥离列表不得含假名 `x-anthropic-billing-hdr` 本身（净化输出形态会被二次改写，TestSanitizeSanitizedHeaderIsNotFingerprint 锁此语义）。
  - `pool/pool_test.go`：本仓 TestPickAllCoolingFollowsUnableForce + 上游新测试 TestDisabledAccountReportsZeroCredits 双保留。
  - `upstream/desktop.go`/`headcase_test.go`：取上游（版本 5.11.3/gofmt 对齐）。
  - **同名文件陷阱**：`pool/strategy_test.go` 在本仓是 ordered 策略测试（POOL_STRATEGY 定制，顶替了上游原版）——上游本轮新增 `strategy_dirty_test.go` 引用的 `strategyPool` helper 住在被顶替的上游版里 → vet undefined。处理：helper 就地挪进 strategy_dirty_test.go 并登记 PRESERVE（re-vendor 防 helper 丢失）。
- 脚本锚点修复：`sync_workbuddy.py` 的 `local_version()` 仍指 P3e 前旧位置 `internal/app/workbuddy.go` 的 `workbuddyVersion`——改指 `internal/workbuddy/workbuddy.go` 的 `WorkbuddyVersion`（崩溃发生在基线已推进后的版本提醒步骤，合并本体无损）；版本号推进 `2026.11.19-misakano+afree`。
- 双向 dry-run 验证：`differing: []` + `extra_in_live: []`（gofmt_tree 参与比对——活树手工写回的 5 文件曾缺 gofmt 修正步，已 `-w` 归一）。
- 验证：go build/vet 三模块全绿；`go test $GOALL -count=1` 零 FAIL；`go test -race ./internal/app/` 通过；endpoint_audit 0 FAIL（wbCall 动态 skip 2 项为既有）；i18n 双审计清零。

### 2026-10-27 — 37b3f4c → 5367e78

- 上游：misakano7545/workbuddy2api-panel，vendor + 三方合并（`scripts/sync_workbuddy.py --source <upstream worktree>`）
- 基线：`37b3f4c` → 本次 `--seal` 后推进到 `5367e78`（`scripts/workbuddy-vendor-baseline.json`）
- 上游新增：`b689cd0`（README 参考仓库清单）、`5367e78`（`/v1/embeddings` 实验端点、`scheduler.makeup_cards_per_round`、下线官方 compensation 模块）
- 冲突（1 文件 2 处）：`internal/workbuddy/server/handler.go`
  - 字段区：上游 `EmbeddingsEnabled` vs 本地 `ModelRateFilter` → 两侧并集保留
  - `livecfg.Snapshot` 构造：同上，两个字段都填
- 跟随上游删除 7 个 compensation 文件：`upstream/compensation{,_test}.go`、`panel/compensation{,_test}.go`、`panel/compensation_frontend_test.go`（本地独有）、`scheduler/compensation{,_test}.go`
- 装配接线（脚本不代劳）：
  - `/v1/embeddings` **未接入本仓路由**（核查后决定，非疏漏）：afree 的 workbuddy 子系统是方法直调内嵌（`serveWorkBuddyChat` 等在 `internal/app/proxy.go` 的 `/v1/chat/completions` 内按模型前缀分流），workbuddy 自身的 `h.mux` 路由表并不挂到主 mux 上——既有的 `/v1/search`、`/v1/fetch`、`/v1/images/*` 同样从未暴露。实测生产 `POST /v1/embeddings` → `404 page not found`。要接入需新增前缀翻译（`wbcn:`/`wbgb:` → `cn:`/`global:`）、认证桥接与 mux 注册，属功能开发而非上游同步，本次不做。
  - 因此：面板**不**暴露 `wbEmbeddings` 开关（避免留一个永远无效的死配置），装配层也不填 `EmbeddingsEnabled`；vendor 树内的 `embeddings.go` 与 `livecfg.Snapshot.EmbeddingsEnabled` 字段随上游保留，将来若接上路由即可直接生效。
  - 未接线：`scheduler.makeup_cards_per_round`（与既有 `night_account_cap` 同策略，不在本地面板暴露，默认 0 = 不限）
- 验证：`go build ./...` 通过；`go vet ./...` 通过；`go test ./... -count=1` 26/27 包 ok，唯一失败 `TestChatStreamPassthrough` 为既有 flaky，与本次合并无关。
  - 根因（已定位，非猜测）：`tokensPerSecond()`（`internal/workbuddy/server/handler.go:2011`）在 `ttfb <= 0` 时返回 `ok=false`，`RecordTokenUsage`（`pool/state.go:395`）据此把 `LastTokensPerSecond` 置 nil；而测试断言（`handler_test.go:462`）要求该值非 nil 且 > 0。测试用 httptest 即时响应，`ttfb` 常被测成 0，于是整包跑必挂、单独跑则过——属测试与环境速度耦合的既有缺陷。
  - 决策（用户 2026-10-27 拍板）：**不修**。该文件是上游测试，改动会与后续上游同步持续产生冲突，收益不抵成本；保留 flaky 并在本台账与 skill 中记录判定方法。

- 生产:与 OpenCode 线同一镜像 `afree-proxy:prod-20261027-35`(一次构建覆盖两条线),部署验证见 OpenCode 节。

### 2026-10-28 — 5367e78 → 49f9db4

- 上游:misakano7545/workbuddy2api-panel,vendor + 三方合并(`scripts/sync_workbuddy.py`;源工作树 `D:/下载/Github/workbuddy2api-panel-misakano` 先 `git checkout --detach misakano/main`)
- 基线:`5367e78` → 本次 `--seal` 后推进到 `49f9db4`
- 上游新增(10 提交 / 41 文件 / +2632 -116),三条主线:
  - 网关思考档位策略(#104 `1792ef1`+`b3623b5`+`e3a6f7a`,#105 `2fe1aa2`,#106 `a5e3de0`):配置新增 `thinking` 节(`enabled`/`default_effort`/`client_priority`/`override_scope`/`model_defaults`)、`upstream/effort_policy.go`、`server/listing.go` 按策略改写 `/v1/models` 的 `reasoning_default_effort` 与 `reasoning_supported_efforts`、面板模型行内档位与「下游可见」开关、配置页策略三选一
  - sanitize:`4f79fc8`(身份句式整句清理、`@` 段换 workspace root、11102 负缓存 TTL)、`db31fc2`(中和 DSH 系统提示里的 `@` 路径说明段)、`49f9db4`(enum 补类型、11-128 搬家抢救、默认监听回环、上游目录监控 `server/watchdog.go`)
  - 测试:`4a577fc`(补 #104 改签名后遗漏的 `prepareBodyOpt` 调用点)、`tool_enum_type_test.go`、`listing_test.go`、`payload_test.go`
- 冲突(4 文件 5 处,全部「两侧保留」,无单向丢弃):
  - `internal/workbuddy/panel/panel.go`:上游 `stalePanelModelsSnapshot()` 降级目录 **vs** 本地 `p.withLiveFlags()` + `global_source` → 探测失败时改用 stale 快照并标 `stale:true`(保留 `WARN` 日志),正常分支 `"models": p.withLiveFlags(out)`;两侧都拿不到才 `502`。
  - `internal/workbuddy/livecfg/livecfg.go`:上游 Thinking 五字段 **与** 本地 `ModelRateFilter float64` 并集保留。
  - `internal/workbuddy/config/config.go`:上游 Thinking 缺省(`enabled=true`/`max`/`client_priority=true`/`level`) **与** 本地地区调度缺省(`domestic`/`international` = `weighted_random`)都保留;`normalize()` 同时调 `normalizeThinking()` 与 `Pool.Strategy.Normalize()`。
  - `internal/workbuddy/config/config_test.go`:冲突块内本地无对应测试,按上游语义重建 `TestThinkingDefaults`/`TestThinkingRejectsInvalid`/`TestThinkingNormalize`(非丢弃语义)。
- 装配接线(脚本不代劳):
  - `internal/app/workbuddy.go`:启动即 `up.SetEffortPolicy(effortPolicyOf(cfg))` 并打印策略日志;`livecfg.Snapshot` 补 `ThinkingEnabled`/`ThinkingDefaultEffort`/`ThinkingClientPriority`/`ThinkingOverrideScope`/`ThinkingModelDefaults` 五个镜像字段。
  - `internal/app/workbuddy_config.go`:新增 `effortPolicyOf()`(`nil` → `nil`,等于完全不碰出站档位);热更新路径同样写五个镜像字段 + `SetEffortPolicy` + 「已热更新」日志——**改档无需重启**。
  - `internal/app/admin_html.go`:WorkBuddy 配置页新增 4 个控件(`thinking.enabled`、`default_effort` 六档下拉、`client_priority`、`override_scope`)与对应中文词条;`thinking.model_defaults`(按模型覆盖)不进表单,手写 JSON 后由深合并保留。
  - `/v1/models` 档位声明**无需额外接线**:`workbuddySubsystem.modelList()` 直接取 `w.server.ModelList()`,`declareReasoning` 在 vendor 内生效。实测 105 条模型里 11 条 wb 模型带 `reasoning_*`:`wbcn:glm-5.3-flash` → `max`(档位表含 max,策略复查生效)、`wbcn:hy3` → `high`(档位表无 max,自动 clamp),证明改写确实按策略走而非透传上游原值。
  - 未接线(核查后决定,非疏漏):
    - `server/watchdog.go` 上游目录监控:需要 alerting 出口,afree 无该管道;`watchdog.enabled` 默认 false,面板**不**暴露开关(避免死配置)。
    - 上游 `app.js` 的模型行内「网关档位」下拉与「下游可见」开关:afree 面板不复用上游前端;`models.hidden` 与 afree 既有模型黑名单语义不同,未合并。
- `internal/config.example.json`:从上游 `config.example.json` 原样拷入(非改写)。上游 `TestConfigExampleParses` 读 `../../config.example.json`——上游在 `cmd/server/`,vendor 后落在 `internal/workbuddy/config/`,该相对路径正好指向 `internal/config.example.json`。**不改上游测试文件**(会被下次同步覆盖)。
- `workbuddyVersion` → `2026.10.28-misakano+afree`,注释同步改记基线 `49f9db4`。
- **移植后实测（真账号，2026-11-04 凌晨）**：克隆 `trae2api-xcool` 的便携快照（trae-cn-2745955326105609）文件级迁入 `data/trae2api/accounts/` 即入池；签到真实成功（+200 积分 5176→5276）、Test 额度连通 1403ms、**E2E chat 经绑定 EUserv 出口真实回复**（`trae:Doubao-Seed-Code` 0.06x，credit_cost 与目录倍率同源，[req] 日志账号列接通），代理健康 EUserv 25/25 全成功——出口钉定/模型名透传/引擎真实调用全链路实证。
- **实测抓出并修复两个桥接缺陷**：①`trae2apiAccountStates` 持 traeRoutingMu 调 Pool().List()——List→Status→healthyLocked→RoutingAllowed 钩子重入 routing 锁自死锁（有账号后必现，/v1/models 与后台 Pool.Save 全堵死）；修复=先锁内取快照再查池，锁序回归测试 `TestTrae2apiBridgeLockOrder`（-race 并发三路径）。②config/update 漏了网关域校验（OAuth-only 域 api.trae.cn 作网关必失败——旧引擎 normalize 判据未随迁）；补 `trae2apiValidateGateway` + 测试。③routing 显示口径修正：AccountStates 用 traeRoutingGet（查表缺失=启用）而非 map 零值，面板显示与实际路由判定一致。
- **换线后全平台三轮实测（2026-11-04 凌晨~上午）**：①trae 全场景 69 例（参考另一会话 trae2api-diag 的 turn2 四形态/误伤防护/三模型复现种子）+复测 +CN 域干净终扫 18/18——另一会话对上游的 textcall 兜底+4001 空片段修复经 afree 网关实证无回归；`max_tokens=1` 上游稳定 3003（引擎边界，忠实透传）。②全平台 65 目标扫描+newapi 全链路 3/3——实测抓出并修复两处桥接缺口：`/v1/models` 域级可路由过滤（vendored 四域渠道恒全建，0 账号域此前照透、调用全撞 no_account；铁律：列出来的必须调得通）、openrouter/zen 永久错误模型级自动拉黑（cline 有 404/计费双哨兵、在先，OR 404 下线×2+403 agentic×2+400 decisions 端点×1、zen RegionError×2 此前零接线；判据对照铁证：key 级 403 绝不拉黑）。端到端：撞 404 模型即摘除目录、正常模型零误伤（`0a584b6`+`178a3f5`)。
- 验证:`go build ./...`、`go vet ./...` 全绿;`gofmt` 干净(vendor 树 LF 直跑;`internal/app` 三个改动文件先 `tr -d '\r'` 再跑);`go test ./internal/app/ -count=1` ok、`./internal/workbuddy/config/ -count=1` ok;全量 `go test ./... -count=1` 仅 `TestChatStreamPassthrough` 失败——既有 flaky,单独 `-run` 复跑 PASS,判据与 2026-10-27 条目一致。
- 容器验证(本机测试容器 `D:/DockerApp`,镜像 `afree-proxy:test-20261028-1023`):`Up (healthy)`、`GET /health` 200;启动日志 `workbuddy: 思考档位策略开,默认档 max(客户端优先=true,作用域=level)`;面板 `GET /admin/workbuddy/api/config` 回读 `thinking={"enabled":true,"default_effort":"max","client_priority":true,"override_scope":"level"}`、`pool.strategy={"domestic":"weighted_random","international":"weighted_random"}`;`POST` 改 `client_priority=false`/`override_scope=all` → `restart_required:[]` 且日志出现「思考档位策略已热更新」→ 回读一致 → 已改回默认值。
- 生产:未同步,等用户「同步」指令(见 PROJECT.md 部署节)。

### 2026-10-29 — 49f9db4 → 9ca34c2

- 上游:misakano7545/workbuddy2api-panel,vendor + 三方合并(`scripts/sync_workbuddy.py`;源工作树 `D:/下载/Github/workbuddy2api-panel-misakano` 先 `git checkout --detach misakano/main`)。
  **fetch 陷阱(本次踩坑)**:该工作树有三个远端——`origin` 指向 xd88dx 的 fork、`upstream` 指向 linguo2625469(已停维护的平行血统,push 已 DISABLED)、`misakano` 才是同步源。核对更新必须 `git fetch misakano main`;本次误 fetch `origin` 拉回 linguo 线的停维护状态(179 提交/-52581 行),差点误判上游删码。
- 基线:`49f9db4` → 本次无冲突自动推进到 `9ca34c2`(8 提交 / 27 文件 / +1880 -237)
- 上游主线:
  - WorkBuddy 5.9.3 客户端请求契约对齐:`ee1c80d`(九处)+ `8ecf115`(国区补六处+抓包黄金头集回归)+ `47f1ed6`(剩余六处)——`headers.go` 大改,新增 `cn_contract_test.go`/`headers_parity_test.go` 两个黄金集回归
  - 6020/6021 渠道排队恢复改为**请求内轮转**,终态改回 429+Retry-After(`f07eba5`/PR #108)——对 afree 的 429 冷却联动透明(终态语义不变)
  - 11-128 拆句策略:首选「拆句留在 system」,搬家降为第二层(`e4dd458`,`prompt.go` + `split_test.go`)
  - 新配置键 `cn.billing_base`(billing/growth 上游 base 覆盖,默认 www.workbuddy.cn,可退回 codebuddy.cn)
  - 配套:`session/ids.go`、`cache_key.go`、`modelbusy.go`、`report.go` 账单直发重构(新 /v2/report 头族)、`auth.IdSource()`
- 冲突:0(53 文件干净合并);上游新增 3 个测试文件;跳过本地已删 `upstream/dns_test.go`(上游 dns_test 回归,本地该功能未接入,维持不复活)
- 脚本适配:`vendor_workbuddy.py` 改写引擎支持**元组计数**——report.go 裸 `c.doJSON(req)` 在基线树 1 处、新上游树 2 处,同一条规则要对两棵构建树都精确命中,固定计数必挂(先报 found 2 再报 found 1 的翻转即此因);规则改 `(1, 2)` 元组,`text.replace` 恒全量替换
- 装配接线(人工):
  - `cn.billing_base`:`workbuddy.go` 启动 + `workbuddy_config.go` 热更新,与 `cn.chat_base` 同口径——vendored `billingBase()` 对 CN **无空值回退**,仅显式非空时覆盖(Global 侧两条路径本次同步前已接线);面板不暴露(与 chat_base 同为手写 JSON 键,避免死配置)
  - `workbuddyVersion` → `2026.10.29-misakano+afree`;restartRequired 清单注释补 `cn.billing_base`
- 核对不合并:`auth.IdSource()`/6020 请求内轮转/headers 契约均为 vendor 内部改造,无新面板或配置面;上游 `models.hidden`(misakano 线 c5841c1 等)与 afree 模型黑名单语义不同,维持 2026-10-28 的不合并决策
- **移植后实测（真账号，2026-11-04 凌晨）**：克隆 `trae2api-xcool` 的便携快照（trae-cn-2745955326105609）文件级迁入 `data/trae2api/accounts/` 即入池；签到真实成功（+200 积分 5176→5276）、Test 额度连通 1403ms、**E2E chat 经绑定 EUserv 出口真实回复**（`trae:Doubao-Seed-Code` 0.06x，credit_cost 与目录倍率同源，[req] 日志账号列接通），代理健康 EUserv 25/25 全成功——出口钉定/模型名透传/引擎真实调用全链路实证。
- **实测抓出并修复两个桥接缺陷**：①`trae2apiAccountStates` 持 traeRoutingMu 调 Pool().List()——List→Status→healthyLocked→RoutingAllowed 钩子重入 routing 锁自死锁（有账号后必现，/v1/models 与后台 Pool.Save 全堵死）；修复=先锁内取快照再查池，锁序回归测试 `TestTrae2apiBridgeLockOrder`（-race 并发三路径）。②config/update 漏了网关域校验（OAuth-only 域 api.trae.cn 作网关必失败——旧引擎 normalize 判据未随迁）；补 `trae2apiValidateGateway` + 测试。③routing 显示口径修正：AccountStates 用 traeRoutingGet（查表缺失=启用）而非 map 零值，面板显示与实际路由判定一致。
- **换线后全平台三轮实测（2026-11-04 凌晨~上午）**：①trae 全场景 69 例（参考另一会话 trae2api-diag 的 turn2 四形态/误伤防护/三模型复现种子）+复测 +CN 域干净终扫 18/18——另一会话对上游的 textcall 兜底+4001 空片段修复经 afree 网关实证无回归；`max_tokens=1` 上游稳定 3003（引擎边界，忠实透传）。②全平台 65 目标扫描+newapi 全链路 3/3——实测抓出并修复两处桥接缺口：`/v1/models` 域级可路由过滤（vendored 四域渠道恒全建，0 账号域此前照透、调用全撞 no_account；铁律：列出来的必须调得通）、openrouter/zen 永久错误模型级自动拉黑（cline 有 404/计费双哨兵、在先，OR 404 下线×2+403 agentic×2+400 decisions 端点×1、zen RegionError×2 此前零接线；判据对照铁证：key 级 403 绝不拉黑）。端到端：撞 404 模型即摘除目录、正常模型零误伤（`0a584b6`+`178a3f5`)。
- 验证:`go build ./...`、`go vet ./...` 全绿;`go test ./internal/workbuddy/... ./internal/app/ -count=1` 唯一失败 `TestChatStreamPassthrough`——既有 flaky,单独 `-run` 复跑 PASS,判定标准同 2026-10-27 条目
- 生产:未同步,等用户「同步」指令(见 PROJECT.md 部署节)。

### 2026-10-30 — 9ca34c2 → 5caddab

- 上游:misakano7545/workbuddy2api-panel,vendor + 三方合并(`scripts/sync_workbuddy.py`;源工作树 `D:/下载/Github/workbuddy2api-panel-misakano` 先 `git checkout --detach misakano/main`)。
- 基线:`9ca34c2` → 本次解决 4 文件冲突后 `--seal` 推进到 `5caddab`(22 提交 / 63 文件 / +3828 -727)
- 上游主线(22 提交):
  - 429 隔离冷却:`22868bb`(普通 429 按模型隔离)+ `e8eca81`(chat 软限流按模型隔离);Kimi 工具兼容只展开 `$ref`、删按工具名硬编码裁剪(`854e74c`,新增 `upstream/kimi_tools.go`)
  - 在途满等待:`9f70e00`(issue #117)新增 `pool.SlotWaitForRealm`(号都在途≠号在冷却,调用方等一个名额而不是直接 503;`server/slotwait_test.go`)
  - 断开记账:`7d43b96` 非流式「调用方断开」记 499 不记 502;`6d595fa` embeddings 6020/6021 改 429+Retry-After 与 chat 同口径
  - 模型降级与校验:PR #107(`5ad7b35`/`a5e8e9c`)保留模型降级配置 + embeddings 响应校验
  - 面板账号池:PR #113(`fd91f42`/`6cdc6fb`)按域(cn/global)分类切换 + `9232c89` 备注按钮直改本机 + 标签自适应;`4850b45` 渲染桩
  - 国际版:`bb6d581` 每日活跃走网页会话链(新增 `upstream/webagent.go` 431 行 + 测试)、签到改「先查状态再领」(新增 `scheduler/checkin_global.go`/`webactivity.go`);`09f2eeb` 国际版无 /v2/chat/busy 不再阻断目录缓存
  - 目录:`c5ac20f` /v1/models 只列官方客户端菜单显示的模型(新增 `upstream/clientpick.go` 按 UA 族裁剪;CN/Global 两域各自对齐)
  - 任务体系:`4d643b1` 任务撞 429 等待重试;`96a33f1` 删已下架 4 任务(Model_chat_GLM5.2/Buddy_App_QQ/create_canvas/black_cat,官方 1018 行任务列表实测均不存在)与整个夜猫子排程;`046b1fd` 账号任务列表里没有的 code 不再空打上游;`a25192e` updater 删刚跑过的 exe 重试
  - 文案:`cbc8aaa`/`5373578`/`5caddab` 注释不再点名已删任务
- 冲突(4 文件,全部两侧融合):
  - `panel/panel.go`:本地已先行实现 `fetchErrs` 拆 `catalogErrs`/`busyErrs`(与上游 09f2eeb 同思路),融合取本地命名 + 上游新语义——busy 失败并入 `busyErrs` 且成功/部分成功响应透出 `busy_errs` 字段、「只有目录错误才拒绝写缓存」;本地 stale 快照回放链保留(先回放 → 部分 stale → 502,`writeErr` 明细改用 `catalogErrs`)
  - `pool/state.go`:上游新增 `SlotWaitForRealm` 整段并入 + 本地 `List` 拖拽排序注释保留
  - `upstream/global_models.go`:上游把 `outInfos`/`ids` 声明提前,本地兜底分支的重复 `:=` 改为复用(`ids = ids[:0]`——outInfos 是 byID 子集)
  - `scheduler/scheduler_test.go`:本地 `TestBlackcatEligibility` 随夜猫子删除
- 跟随上游删除(本地同批为死代码,判据可复核):`scheduler/blackcat.go`、`upstream/blackcat.go`、`scheduler/night_cap_test.go`。判据:本地 `taskKind` 枚举(`scheduler.go:356-364`)只有 checkin/travel/activity/keepalive/growth 五类,无 taskBlackcat;`runBlackcat`/`RunBlackcatNow` 全仓引用仅剩定义文件与自身测试;上游删除理由为官方任务列表实测下架(96a33f1 提交说明)。`upstream/streak_extras.go` 是 blackcat 的继任(新手礼包/heatmap/补签卡),本地 scheduler 已在用。装配层同步删 `BlackcatHours`/`BlackcatEnabled`/`BlackcatDisabled` 引用(`internal/app/workbuddy.go`/`workbuddy_config.go`);config 侧 `Schedule` 结构体字段已随 vendor 树更新,面板本就未暴露夜猫子开关(无死配置)。
- 测试适配:`pool/model_rate_test.go` 的 `TestFallbackCannotBypassModelRateCooldown` 显式 `t.Setenv("UNABLE_FORCE", "1")`——本地 2026-10-28 定的全冷却拒绝默认语义与上游「兜底默认可用」不同,开开关后与上游断言一致(与 OpenCode 线 `TestPickZenKeyStillReturnsWhenAllCooled` 同款处理)。
- 装配接线(人工):
  - `makeup_cards_per_round`:2026-10-27 线已接线(`internal/config.example.json` 同值 0),本轮无新动作。
  - `cn` 配置节本轮无新增键;`webagent`/`checkin_global`/`clientpick` 均为 vendor 内部改造,无新面板/配置面。
  - 上游 `panel/app.js` 模型行改动本地不复用(维持 2026-10-28「面板不复用上游前端」决策)。
  - `workbuddyVersion` → `2026.10.30-misakano+afree`,注释基线改记 `5caddab`。
- 踩坑(记录):合并收尾期间误执行了一次 `git stash -q`(未指定 pathspec),把 62 个 vendor 改动整体收进 stash;诊断 pool 测试时发现 `git status` 全空才回查 stash list,`git stash pop` 完整恢复,无损失。教训:工作区有未提交改动时禁止无差别 stash,排查既有失败应优先用 `git worktree add --detach` 旁路对照。
- 部署(本机测试环境,2026-10-30 17:24):用户指令「同步」。镜像 `afree-proxy:test-20261030-1724` 构建后 compose(`D:/DockerApp/docker-compose.yml`)换 tag 起 `afree` 容器:`Up (healthy)`、`/health` 200(activeAccounts=19)、启动日志正常(19 账号 + WorkBuddy 7、思考档位策略开、zen 目录同步 6 新增、二进制内验证 `inference/openai/v1` 命中)。**过程中发现 wb 模型段不出目录**:定性为 10-30 02:07 一次备份导入触发的既有隔离护栏(`admin_backup.go:37`「导入的上游身份全部禁用」,7 个 wb 账号 `account_enabled=false`,`.bak` 仍 true 可证),与本次同步无关;新容器只是让该门控(`AvailableUIDs` 不含禁用账号 → `workbuddyModelEntries` 返回 nil)如实生效。经面板 API 逐账号恢复启用后 `/v1/models` 102 条、wb 段 11 条(与 2026-10-28 记录一致)。CI「Publish Docker image」对 `98518df` 已 success,GHCR latest 就绪,生产由用户在 iStore 自行 `compose pull`。
- **移植后实测（真账号，2026-11-04 凌晨）**：克隆 `trae2api-xcool` 的便携快照（trae-cn-2745955326105609）文件级迁入 `data/trae2api/accounts/` 即入池；签到真实成功（+200 积分 5176→5276）、Test 额度连通 1403ms、**E2E chat 经绑定 EUserv 出口真实回复**（`trae:Doubao-Seed-Code` 0.06x，credit_cost 与目录倍率同源，[req] 日志账号列接通），代理健康 EUserv 25/25 全成功——出口钉定/模型名透传/引擎真实调用全链路实证。
- **实测抓出并修复两个桥接缺陷**：①`trae2apiAccountStates` 持 traeRoutingMu 调 Pool().List()——List→Status→healthyLocked→RoutingAllowed 钩子重入 routing 锁自死锁（有账号后必现，/v1/models 与后台 Pool.Save 全堵死）；修复=先锁内取快照再查池，锁序回归测试 `TestTrae2apiBridgeLockOrder`（-race 并发三路径）。②config/update 漏了网关域校验（OAuth-only 域 api.trae.cn 作网关必失败——旧引擎 normalize 判据未随迁）；补 `trae2apiValidateGateway` + 测试。③routing 显示口径修正：AccountStates 用 traeRoutingGet（查表缺失=启用）而非 map 零值，面板显示与实际路由判定一致。
- **换线后全平台三轮实测（2026-11-04 凌晨~上午）**：①trae 全场景 69 例（参考另一会话 trae2api-diag 的 turn2 四形态/误伤防护/三模型复现种子）+复测 +CN 域干净终扫 18/18——另一会话对上游的 textcall 兜底+4001 空片段修复经 afree 网关实证无回归；`max_tokens=1` 上游稳定 3003（引擎边界，忠实透传）。②全平台 65 目标扫描+newapi 全链路 3/3——实测抓出并修复两处桥接缺口：`/v1/models` 域级可路由过滤（vendored 四域渠道恒全建，0 账号域此前照透、调用全撞 no_account；铁律：列出来的必须调得通）、openrouter/zen 永久错误模型级自动拉黑（cline 有 404/计费双哨兵、在先，OR 404 下线×2+403 agentic×2+400 decisions 端点×1、zen RegionError×2 此前零接线；判据对照铁证：key 级 403 绝不拉黑）。端到端：撞 404 模型即摘除目录、正常模型零误伤（`0a584b6`+`178a3f5`)。
- 验证:`go build ./...`、`go vet ./...` 全绿;`gofmt -l` 干净(仅 `trae.go` 既有不对齐,HEAD 亦然,非本次引入);`go test ./... -count=1` **28 包全绿**——本轮连既有 flaky `TestChatStreamPassthrough` 也通过(其失败条件 ttfb 测成 0 与机器速度耦合,本轮环境未触发);`updater` 包 13.285s 全绿(其 Windows fork/exec 缺陷未触发)。

### 2026-10-31 复核（vendor 线）

上游 `misakano7545/workbuddy2api-panel` main 无新提交（基线 `96b816d` 不变，版本 dev），`sync_workbuddy.py --report` 确认零改动，本次未涉及上游同步。

### 2026-11-12 二次 — 0fadf98 → 1c007bb（1 提交）

- `1c007bb fix(campaign): 活动路径不带模块段——星巴克这期是 /portal/activity/tasks`（campaign.go 路径拼接去模块段 + logging 随动）。三方合并零冲突，seal 基线 `1c007bb`。
- 注：工作区当时另有并行会话的 streamIdleTimeout 改动（amd/openrouter/other/tokenharbor client + kit/idle.go），不在 vendor 提交内（`92ae148`）。
- 验证：`go build ./...` + `go test ./... -count=1` 全绿（含并行改动同场）。

### 2026-11-12 — 4bdbd60 → 0fadf98（30 提交；5 文件 6 处冲突）

上游要点（按改动面）：
- **选号策略**：`18a6776` 新增全局可配选号策略（weighted/round_robin/sequential），新增 `pool/strategy.go` 全局策略实现 + `pickByStrategyLocked`；与本仓 linguo 线的**地区策略**（`RegionStrategies`/`pickOrderedLocked`）并存，游标字段同名 `scheduling`。
- **账号目录热重载**（`#199`）：`9e5c2cd`/`c54c517` 目录热重载 + 增删落盘串行化，登录落盘与目录热重载持同一 `reloadMu`。
- **SSE 头保活**（`8df99ac`）：`headkeepalive.go` 在首帧前向客户端补 SSE 注释帧，避免大上下文 TTFB 3~6 秒被客户端当僵死放弃。
- **签到补签**（`1adfa52`/`0fadf98`）：瞬时失败按 10/40 分钟后台补签两轮；`checkinOne` 抽取（含活动状态查询、幂等判定）；签到回执四态文案（`8125831`）。
- **活动批量领奖**（`0fadf98`）：`campaign.go` 批量读进度 + 一键领奖。
- **工具调用分流**（`92dadae`）：截断补完、完整不续写；正文里写成文本的工具调用（DSML）不再触发续写（`e8df35b`）。
- **其他**：身份指令清洗（`8f9fa3c` `sanitize.go`）、SSE 多 JSON 行拆分（`afb5f22`/`sse_frame_split.go`）、请求级错误不再解绑会话粘性（`2b210e9`）、额度窗口探针（`592fb01`）、号池分区撤销（`65e644e`）、`/v1/models` 透出 promo_factor/credits/label（`b64773e`）、`klauspost/compress` 升 v1.20.2（消 CVE GO-2026-6865，`849d338`）。

本地适配（5 文件 6 冲突，全部并集）：
- **pool.go scheduling 重名**：地区策略与全局策略游标字段同名 → 共用一张 `scheduling` map（key 同形 `realm+"\x1f"+model`，`scheduleCursor.Strategy` 标签作命名空间：地区策略值带下划线、全局策略值不带，切换时旧游标自动失效）。
- **strategy.go 并存**：保留本地 `RegionStrategies`/`pickOrderedLocked`，追加上游 `StrategyWeighted`/`NormalizeStrategy`/`SetStrategy`/`pickByStrategyLocked`（两套实现同表共存、互不干扰）。
- **login.go**：本地 `SetPoolEnabled(false)` + 上游 `reloadMu` 串行化并集。
- **handler.go**：上游 `HeadKeepalive` 注释帧 + 本地 `st.ctx` 客户端中断归因并集。
- **scheduler.go**：采用上游 `checkinOne`（已含本地活动状态查询语义）+ 瞬时补签；本仓内联活动查询块删除。
- **persist.go/entry.go**：上游 `Windows` 字段 + 本地 `Scheduling`/`Order` 字段并集。
- **vendor_workbuddy.py**：`upstream/report.go` 的 `c.doJSON(req, a)` 锚点计数 `(2,0)/(0,2)` → `(2,0)/(0,1)`（基线 4bdbd60 有 2 处、0fadf98 有 1 处）。
- 版本号：上游 `appVersion` 仍为 `dev`，本仓 `workbuddyVersion` 已是最新日期，无需对齐。

验证：`go build ./... && go vet ./... && go test ./... -count=1 && go test -race ./internal/app/ ./internal/workbuddy/...` 全绿。基线 seal `0fadf98`（`workbuddy-vendor-baseline.json`）。

### 2026-11-10 — b42712c → 4bdbd60（15 提交，1 冲突）

上游要点：会话键派生兜底（`d165e6e` 只发 user_id 的客户端按内容派生键，前缀缓存不再全量 miss）、think tag 拆分（新子包 upstream/thinktag.go）、长文续接与「说一句就停/思考完直接收尾」救援重发（07f8ae0/c2003af/1037397/4bdbd60）、cockpit 导入兼容嵌套/驼峰/字典形态（cffb038）+ 多文件预览导入（c5ce29b）、资料接口空昵称不再静默成功（d78131b）、出站空 text 段补位+11151 归请求级（f987bac）、Kimi/GLM reasoning 镜像、thinking.default_effort 缺省统一 `upstream.DefaultGatewayEffort`（877324f，修复默认 high 从未生效）、debugcap/jsonscan 新子包、cache_audit.py。

本地适配：`vendor_workbuddy.py` PACKAGES 扩 debugcap/jsonscan（上游 alert/probe 子包无 vendored 引用方，死代码判据不引入）；handler.go 会话解析冲突=本地有序策略门控（StrategyForRealm≠WeightedRandom 时 LookupForModel 只查不建）保留 + 会话键改用上游 bindKey 派生；`upstream/dns_test.go` 保持本地已删；workbuddyVersion 对齐 2026.11.10-misakano+afree。wb 面板新增能力（多文件导入预览）属 vendored 面板自有中文 UI，不经 afree admin 面板，无需 i18n 接入。**源树 main 曾错挂 linguo 停维血统（73a7560），已 checkout -B 重置回 misakano/main**（血统坑复发点：源树本地分支不可信，以 misakano/main 为准）。

验证：build/vet 全绿，internal/workbuddy/... 测试全过（含既有 flaky TestChatStreamPassthrough 本轮通过）。


### 2026-11-08 — 4830686 → b42712c（20 提交；1 冲突 + 1 断言）

- 吸收：输出预算下限（`upstream/output_budget.go` 新增，修「高档位思考把份额度吃光」截断）+ 续写闸门改累计上限（`server/continue.go`）+ 抬过额度请求在 length 处自动续接 + thinking 吃光预算也续写（`server/handler.go`）+ 思考吃光预算时也自动续写 + SSE clientgone 日志；默认档位 high 方向回退自洽 `max`（以 vendor config 字面量为准，胖 `test` 断言同步校准）。
- 冲突解决（`panel/panel.go` 一处）：接受上游的 catalogErrs/busyErrs 分拆（`fetch_errors` 只取目录失败，繁忙度失败另有 `busy_errs`）；保留本地的陈旧快照回放（`stalePanelModelsSnapshot`，超 1h stale 上限才回 502）——与 2026-11-05 约定一致（繁忙度失败不混进 `catalogErrs`，避免新目录被误标 stale）。
- 测试同步校准（`config_test.go`）：`TestConfigExampleParses` 默认档位断言随上游改为 `max`（`normalizeThinking` 空值回落 `max`，与字面量一致）。
- 源树注记：源树 `main` 与 `misakano/main` 分叉严重（179/628，两条血统），**不得对工作树 main 做 ff**——本次同步从 `misakano/main` 检出的 `b42712c` 读取、seal `b42712c`。源树 `main` 上的 diverge + 停维护声明与本仓同步无关。
- **TraitHelper 比对**：`check_trae_helper.py` exit 0（内嵌 `web_login.py` 与上游 v1.0.10 逐行一致），`trae-helper-baseline.json` 不推进。
- 验证：`go build ./... && go vet ./... && go test ./... -count=1` 全过；基线 seal `b42712c`（dev）。
- **TraeWork 线**：上游 `8bc4843` 无新提交，本次未涉及（沿用 2026-11-07 基线）。

### 2026-11-07 — d596fa7 → 4830686（21 提交，冲突 2 文件均并集双保留）

- merge 随双 vendor 提交 ceae988 落库。上游主线：auth 新版桌面端 `$wbEncrypted` 加密文件（自动解密+回写保持加密，wbSealed 字段）、11134 供应商过载不再罚号/换号并保留会话粘性（#188）、慢上传可见性+在途名额释放、入站请求体上限+11140 风控连坐保护、托管 image_generation 工具（Codex 出图用法+积分闸前移）、媒体接口对齐 OpenAI 资源形状、余额趋势事件绑定修复。
- 冲突：auth/auth.go——上游 wbSealed 与本仓 poolEnabled/accountEnabled/nicknameLocked 字段并列双保留；panel/import.go——上游 e36ad07「覆盖凭据前求证新凭据活着」（VerifySessionByRefresh 三态，dead/inconclusive 不覆盖）+ 本仓新增身份默认禁用（SetPoolEnabled(false)，无条件形态为既有行为）顺序拼接。
- 装配决策：上游 cmd/server 的新端点装配照例不进本仓 mux（能力休眠口径不变）。
- 验证：workbuddy 21 包全绿；基线 seal `4830686`。

### 2026-11-05 二次 — dd01a52 → d596fa7

- 上游：misakano7545/workbuddy2api-panel，vendor + 三方合并（源工作树 `workbuddy2api-panel-misakano` checkout 到 `misakano/main`）。
- 基线：`dd01a52` → 解决冲突后 `--seal` 推进到 `d596fa7`（21 提交 / 33 文件 / +5293 -150）。
- 上游主线：
  - **出视频端点 + MCP 端点**（PR #162/#173：`server/videos.go` 997 行、`server/mcp.go` 518 行、`upstream/videos.go` 215 行——生图/改图/出视频/查任务；视频任务记账/收养 PR #175/#177，失败不罚号、有界探测不扇出全池）。
  - **可选水印裁切**（PR #162/#168：上游新增 `internal/media` 包 + `server/watermark.go`，默认关闭；先读文件头查像素上限再解码、回读不跟随重定向）。
  - 修复批：reqlog 清空通道改无缓冲（写循环停止不再卡死调用方）、客户端断开只按请求 ctx 判定（66e5344——**顺带修好了本仓「既有 flaky」`TestChatStreamPassthrough`**，本轮全量跑通过；PROJECT.md §4 对应条目已删）、同步等待与 MCP 内部请求跟随客户端 ctx、配置页分域 tab 自我隐藏修复、国际版也能出片。
- **vendor 范围扩容**：`internal/media` 包在上游位于 `internal/workbuddy/` 之外（搬运清单 PACKAGES 未覆盖），首轮编译 `server/watermark.go` import 断链暴露——已把 `media` 加入 `scripts/vendor_workbuddy.py` PACKAGES 并把基线回滚到 `dd01a52` 重走三方合并（已解决文件在三方重算中幂等）。后续同步自动携带。
- **冲突记录（用户要求留痕，方便回溯）**：`server/handler.go` 两处位置 × 两轮形态——首轮 2 处、基线回滚重走后 3 处（三方对「重复行布局差异」的过度拆分：上游在 `EmbeddingsEnabled` 后插 `WatermarkStripEnabled`、本地在同区域有 `ModelRateFilter`，diff 锚点重叠）。**两轮冲突本质相同：上游新实验字段 `WatermarkStripEnabled` vs 本地定制 `ModelRateFilter` 的并集场景，解决=两边都保留**（struct 字段两行并列；`loadLive` 快照合成两行都进白名单回退）。无语义取舍，不存在「以测试为准」的裁决点——用户「副线与主线冲突时以测试为准」的标注在本线未触发。
- 装配决策：上游新端点（videos/mcp/watermark）的装配在上游 `cmd/server/main.go`，本仓无该入口——**未挂本仓主 mux，能力休眠**（与 `/v1/embeddings` 同口径，死配置判据：没路由入口的开关不暴露；`features.watermark_strip_enabled` 配置键不进本仓面板）。需要启用时在 app 层装配后单独评估。
- 跳过项：`upstream/dns_test.go` 本地已删、上游仍有，脚本按规则跳过。
- 验证：`go build ./...` 全绿；`go test ./internal/workbuddy/... -count=1` 16 包全绿（含上游新增 videos/watermark/mcp 全部测试）；既有 flaky `TestChatStreamPassthrough` 本轮通过（上游修复，详见上）。
- 生产：未同步，等用户在 iStore 自行 `compose pull`（GHCR 由 CI 从 main 构建）。

### 2026-11-05 — 6d534c5 → dd01a52

- 上游：misakano7545/workbuddy2api-panel，vendor + 三方合并（源工作树先 `git checkout --detach dd01a52`）。
- 基线：`6d534c5` → 解决 2 冲突后 `--seal` 推进到 `dd01a52`（3 提交 / 47 文件 / +810 -30）。
- 上游主线：
  - `e6dd088` 账号分组（`entry.Group`/`stateAccount.Group`/`SetGroup` + 面板 `POST /panel/api/accounts/{uid}/group` 路由 + 分组筛选 UI）+ 事件日志可清空（`POST /panel/api/request_logs/clear`）、下拉记忆、20/30/50 展示条数（issue #159/#160）。
  - `77d4762` 签到响应回显真实 realm，不再写字面量 "cn"。
  - `dd01a52` 出站 tools 脱敏（`upstream/sanitize.go`）、轮询指纹跳过（`upstream/payload.go`）；AutoBot 补 DistPub——不在 vendor 树，本线不涉及。
- 冲突（2 文件，均为本地 2026-11-03 accountfacts 重构 vs 上游单体形态）：
  - `pool/persist.go`：取本地重构形态（entry 只造 placeholder，账号事实走 `applyAccountFactsLocked`、本机统计留 applyAccountsLocked）；上游新增的 `group` 恢复**吸收进 accountfacts.go** 运维意志段（`e.group = s.Group`，纯管理维度无惰性清洗）。
  - `pool/state.go`：保留本地字段清单（`PoolEnabled`/`AccountEnabled` 指针/竖排签到徽章），插入 `Group: e.group` 一行；gofmt 分段对齐已重排。
- 装配核查：无新配置键、无新注入方法（grep 上游全量 diff 确认）；新增 2 面板路由 vendor 内自洽，本地独有路由（`models/refresh`、`accounts/{uid}/test`）未受影响；`restartRequired` 无新增。`workbuddyVersion` → `2026.11.05-misakano+afree`。
- 跳过项（符合预期）：`upstream/dns_test.go` 本地已删、上游仍有，脚本按规则跳过。
- 验证：`go build ./...`、`go vet ./internal/...` 全绿；`go test ./... -count=1` 28 包全绿；`go test -race ./internal/workbuddy/... ./internal/app/` 20 包全绿（既有 flaky 本轮均未触发）。
- 本机测试环境：镜像 `afree-proxy:test-20261105-0253`，compose 换 tag 重建，`Up (healthy)`、`/health` 200，wb 15 账号恢复、模型同步/warm rates 正常；容器内版本串 `2026.11.05-misakano+afree` 已核。
- 生产：未同步，等用户在 iStore 自行 `compose pull`（GHCR 由 CI 从 main 构建）。

### 2026-11-04 — 40d98f9 → 6d534c5

- 上游：misakano7545/workbuddy2api-panel，vendor + 三方合并（`scripts/sync_workbuddy.py`；源工作树 `D:/下载/Github/workbuddy2api-panel-misakano` 本次为 detached HEAD，`--pull` 报 not-on-branch，直接 `git checkout --detach 6d534c5`）。
- 基线：`40d98f9` → **0 冲突**自动推进到 `6d534c5`（21 提交 / 60 文件 / +1530 -105）。
- 上游主线（按子系统归组）：
  - **连接复用族**：`02b941e` 流式请求关闭前读掉流尾 + `Close` 幂等，修上游连接无法复用（`proxypool/transport.go`、`upstream/idle.go`）；`a8be846` 客户端断开不再被记成上游断流、不再白发续写（`server/continue.go`，PR #154）；`b08e606`+`e5afc3f` 心跳帧不再吞掉紧随其后的 Responses 事件（`server/responses.go`、`upstream/sse.go`，PR #158）。
  - **reqlog**：`8f761c1`/`b609bf7` 超长事件行截断+保护，不再让整页事件日志读不出来。
  - **选号**：`2af7de6`/`a49859e` 到期加权不再低于关闭时权重，快过期窗口默认 `168h`→`720h`（PR #146）；`7be4c3b` 保留积分按域覆盖 `pool.reserve_credits_by_realm`（issue #147，键 `cn`/`global`，未写域回落全局阈值）。
  - **面板**：`24b8f39`/`b954462` 默认网关档位可在面板配置+降级实时提示（PR #148）；`ResolveGatewayEffort` 降级不再落到 `off`（off 只作显式目标，防「要弱一档」静默变成「关掉思考」）；`6ddbaf8`/`27217e4` 企业版/API Key 账号不自动签到、不跑成长任务（PR #151）；`5866d6f` 成长任务按阶段 0 快照跳过已完成项、项间统一节流（issue #149）；`6d534c5` 删号后任务中心不再显示幽灵账号作业（issue #155）；`f6c4a45` 登录入口签到判据对齐 `SupportsPersonalGrowth`。
  - **proxypool**：`8d48ee5` 代理全被停用时随机绑定回落直连（issue #150）——**afree 不接 ProxyPool，行为不受影响**。
  - **updater/compose**：`2bf4587`/`4ceee4d` 未知构建版本不误报有更新；`6724698` compose 默认 GHCR 镜像、`fdcbdc7` Dockerfile Go module 代理改 ARG——均在 vendor 树外，本线不涉及；autobot.py/CI 同理。
- 装配接线（人工，上游在 `cmd/server/main.go` 做、本仓无该入口）：
  - 启动 + 热路径成对补 `p.SetReserveCreditsByRealm(...)`（`workbuddy.go:122` / `workbuddy_config.go:156`）——本次唯一新增注入方法（已 grep 上游全量 diff 确认无其他导出接口漂移）。
  - 新配置键 1 个：`pool.reserve_credits_by_realm`，缺省空表=全部回落全局阈值，热生效，不进 `restartRequired`；`expiring_soon` 默认值变更随 `config.go` 带入（存量配置显式写 168h 的保持 168h，仅缺省行为放宽）。
  - `workbuddyVersion` → `2026.11.04-misakano+afree`。
- 跳过项（符合预期）：`upstream/dns_test.go` 本地已删、上游仍有，脚本按规则跳过。
- 验证：`go build ./...`、`go vet ./internal/...` 全绿；`go test ./... -count=1` 28 包全绿（既有 flaky 本轮未触发）。`-race ./internal/app/` 首轮报 `TestClineModelNotFoundAutoBan` flaky——用 `git worktree add --detach .tmp/afree-premerge 37358b7` 在合并前 HEAD 复跑同包同复现（还搭一个 `TestAddAccountDefaultsDisabled`），**判既有、非本次引入**，按 2026-10-27 口径不修；单跑与复跑均过。
- 本机测试环境：镜像 `afree-proxy:test-20261104-0021`，`D:\DockerApp\docker-compose.yml` 换 tag 重建，`Up (healthy)`、`/health` 200，启动日志无错误；容器内二进制版本串 `2026.11.04-misakano+afree` 已核。
- 生产：未同步，等用户在 iStore 自行 `compose pull`（GHCR 由 CI 从 main 构建）。

### 2026-11-02 — 96b816d → 40d98f9

- 上游：misakano7545/workbuddy2api-panel，vendor + 三方合并（`scripts/sync_workbuddy.py`；源工作树 `D:/下载/Github/workbuddy2api-panel-misakano` 先 `git checkout --detach misakano/main`）。
- 基线：`96b816d` → 本次解决 3 文件冲突后 `--seal` 推进到 `40d98f9`（**46 提交 / 116 文件 / +9874 -307**，本线开档以来最大单轮）。
- 上游主线（按子系统归组）：
  - **出站指纹/头族对齐真机**：`80e275e` 出站 TLS 指纹复刻官方 Node/OpenSSL（JA3+JA4 双对齐，新 `upstream/tlsfingerprint.go`，配置 `upstream.tls_fingerprint` 缺省 `node`、env `WB2A_TLS_FINGERPRINT`）；`dd2ec95` 出站请求头发送顺序对齐；`56f479d`/`673a446` 补发官方必发的显式 `Connection` 头（`officialConnectionValue`：`/v3/config`=close、chat/busy/report=keep-alive）；`ee5467c` 头名拼写逐名映射纠正（新 `headcase.go`）；`fbe8d3f`/`01d4f1d` 真机头夹具 + 出站报文探针升级成 CI 门禁。
  - **传输层收敛**：13 个出站点全部收敛到 `c.do(req, a, chat)`（上游重写 `upstream/proxy.go`）；`doJSON` 上游自带 auth 参（`(req, a)` 序）；`673a446`/PR #136 经代理的 HTTPS 先建隧道再走指纹握手，修 SOCKS 绕过代理直连与 HTTP 代理丢指纹。
  - **代理池（PR #122/#135）**：新包 `internal/proxypool`（连接池/TLS over SOCKS/按 realm 与账号绑定），`upstream.Client` 增 `ProxyPool` 字段，panel 增「代理池」视图与账号级绑定 UI，server 四处引用。**afree 不接上游 ProxyPool**（workbuddy 出口走本仓 ProxyFor 钉定），处理见下。
  - **选号新特性**：`b2d130d` 窗口用量调度（issue #112，`pool.balance_window` 缺省 1h，权重 /= 1+used/mean 同层均值，热生效）；`8903487` 模型别名支持通配 + Claude Code 计数端点（PR #140）；`2d23068` 跟进 #102/#99/#39/#3（含 `prompt.keep_recent_rounds` 只保留最近 N 轮，issue #99）。
  - **排程/国际版**：`78be43d` 国际版只留旧桌面端 workbuddy.ai、下架 codebuddy.ai 入口；`schedule.web_activity_enabled`（issue #111）网页通道活跃腿**缺省关**。
  - **修复族**：`6562731` 6020 带 retry_after 不再换号重打（#125）；`4b7a805` 域名被路由拒绝（15021）跨域兜底且不罚号（#130）；`4d7d1e6` usage 跨段合并 prompt 取末段（#134）；`192267a` chat 流水补 request_id（#128）；`9b9174b` model_fallback 支持带域前缀键（#127）；`47d1e2f` 运行日志增量游标改单调 seq（#126）；`bd0cc1d` 登录 client 禁 h2 + 传输层重试（#129）；`e2e40ca` web_search_result 补 encrypted_content/page_age（#121）；`7490cfb` /v1/models 追加 models.dev 形状能力声明（#119）。
  - **面板**：`6020a64` 鉴权改「默认拒绝」（`ServeHTTP` 统一入口 + `publicPanelPaths` 白名单，新增路由漏包不再静默公开）；`39fba11` 配置页分域编辑 cn/global 的 chat_base/billing_base（#131）；`771da0f` 事件日志区分客户端原始档位与网关补档（#132）；`76727b8`/`410398f` 降级标注按域命中（#137）；`8ab87d4` 请求上下文弹窗；`1a81f25` 跨账号合计默认收起；`56bef12` 代理池视图（见上）。
  - **logging**：`logging.request_archive_context`（缺省 false）请求事件可记会话上下文（system+messages），上游注释明示是排障临时手段。
  - autobot.py/CI 大量迭代（Hermes 报告自动化）——不在 vendor 树内，本线不涉及。
- 冲突（3 文件，人工逐块解决）：
  - `upstream/client.go`（1 块）：chat 出站块。取上游 `c.do(req, a, true)` 形态；本仓手工适配的握手耗时观测（hsStart/observeProxy）**收进 `doChat`**（语义不丢）；错误分支清池改 `c.closeIdleEgress(a)`——上游原形态只清基础 chat Transport，账号钉定出口时要清对应代理 Transport。
  - `panel/panel.go`（2 块）：上游 6020a64 把逐条鉴权改为 ServeHTTP 默认拒绝，路由表去 withAuth 包装。路由表取上游裸形态（鉴权由 ServeHTTP 统一覆盖）；**本仓独有路由补回**：`POST /panel/api/models/refresh`（本地模型刷新）与 `POST /panel/api/accounts/{uid}/test`（本仓单号探测端点，基线上游本就没有）。本仓 `withAuth` 方法随上游删除（被默认拒绝取代）。
  - `pool/pick.go`（1 块）：上游窗口用量降权 vs 本仓地区调度分支同挂点。两侧融合：本地策略分支（`pickOrderedLocked` 顺序路径）先行早退，上游 `uctx`/`usageDiv` 权重循环随后——顺序策略不走权重、加权随机路径获得用量降权。
- 脚本适配（`vendor_workbuddy.py`，合并前修改）：
  - `PACKAGES` 补 `"proxypool"`（上游/panel/server 三处引用，漏了会 silently 缺包）。
  - `EGRESS_REWRITES` 重构为**双树规则**：本仓 `(a, req)` 参数序保留——基线树规则 `(1,0)` 保证 base==ours（历史合并产物形态），新树规则 `(0,n)` 把 theirs 统一成本地形态，两侧一致则三方合并零冲突；旧「`chatHTTP().Do(req)`→chatClientFor」直呼改写作废删除（上游已收敛 `c.do`，`roundTripCloseIdle` 改映射 `c.closeIdleEgress(a)`，两树通用）。
  - `apply_panel_iframe_rewrites` 补元组计数支持（与 EGRESS 同口径，基线树无代理池导航项计 0）；`panel/index.html` 加规则隐藏「代理池」导航 `<li hidden>`——afree 不接 ProxyPool（`cfg.ProxyPool` 恒 nil，API 一律 501），按死配置红线不给一个点了就报错的入口；账号行绑定 UI 本就有 `proxyData` 空守卫不受影响。
  - 测试适配：`decode_body_test.go` 2 处内联 `&auth.Auth{...}` 的 `doJSON(req, …)` 调用换序为 `(…, req)`（规则只覆盖字面 `a` 形态，内联字面量逃逸）。
- 装配接线（人工，上游在 `cmd/server/main.go` 做、本仓无该入口）：
  - 启动 + 热路径成对补：`p.SetBalanceWindow(BalanceWindowDur)`、`up.SetTLSFingerprint(...)`（错值报日志保持 node 档；`validateTLSFingerprint("")`→node 已核对）、`up.KeepRecentRounds.Store(...)`、`sch` 参数与 `Reconfigure` 补 `WebActivityDisabled`；`livecfg.Snapshot` 与 server.Config 静态字段补 `RecordContext`。
  - 新配置键 5 个全部有缺省且**全部热生效**（`restartRequired` 注释清单同步补记，无一入重启清单）：`upstream.tls_fingerprint`=node、`prompt.keep_recent_rounds`=0、`pool.balance_window`=1h、`logging.request_archive_context`=false、`schedule.web_activity_enabled`=false。
  - `workbuddyVersion` → `2026.11.02-misakano+afree`；`internal/config.example.json` 从上游原样拷入。
- 验证：`go build ./...`、`go vet ./...` 全绿；`gofmt` vendor 树与手改文件干净；`go test ./... -count=1` **28 包全绿**（连既有 flaky 也未触发）；`CGO_ENABLED=1 go test -race ./... -count=1` 全绿（上游引入 TLS 指纹/代理池并发面，race 不跳过）。
- 本机测试环境：镜像 `afree-proxy:test-20261102-1345`（compose tag 实测生效，容器内二进制版本串 `2026.11.02-misakano+afree` 已核），`D:\DockerApp\docker-compose.yml` 换 tag 后 `docker compose -f … -p tokenapp up -d afree` 重建（注意：必须在 `-f D:\DockerApp\docker-compose.yml` 下执行，仓库内 compose 同目录解析会因 `afree-proxy` 服务缺 `.env` 插值失败）；`Up (healthy)`、`/health` 200，启动日志无错误：wb 7 账号全恢复、zen 冷却 13 token、cline 19 trace、proxy 17 状态、218 用量桶，`restart=always` 保持。
- 生产：未同步，等用户在 iStore 自行 `compose pull`（GHCR 由 CI 从 main 构建）。

### 2026-10-31 — 5caddab → 96b816d

- 上游:misakano7545/workbuddy2api-panel,vendor + 三方合并(`scripts/sync_workbuddy.py`;源工作树先 `git checkout --detach misakano/main`)。
- 基线:`5caddab` → 本次 0 冲突自动推进到 `96b816d`(2 提交 / 19 文件 / +1044 -186)。
- 上游主线:
  - `847deb1` WorkBuddy 5.9.4 国际版真机抓包对齐:`headers.go` 大改(+162)——`X-Private-Data` 头、UA 按桌面/CLI 分族、`baggage` 头、XRW 形态;新增 `upstream/ua_family_test.go`/`gl_contract_test.go`(国际版头族黄金集);`webagent.go` 上游同区域有改动,与本地的 race 原子计数修复三方合并自动融合(0 冲突,`sseEvents`/`sseChunks` 保留)。
  - `96b816d` 设备码登录链路改桌面端口径(platform/UA/头族):`loginsite.go` +200、`panel/login.go` +91,设备码轮询/激活走桌面端形态。
- 装配核查:两提交均为 vendor 内部协议层改造,无新配置键/面板面;`restartRequired` 清单无新增。
- `workbuddyVersion` → `2026.10.31-misakano+afree`;基线 seal 至 `96b816d`。
- **移植后实测（真账号，2026-11-04 凌晨）**：克隆 `trae2api-xcool` 的便携快照（trae-cn-2745955326105609）文件级迁入 `data/trae2api/accounts/` 即入池；签到真实成功（+200 积分 5176→5276）、Test 额度连通 1403ms、**E2E chat 经绑定 EUserv 出口真实回复**（`trae:Doubao-Seed-Code` 0.06x，credit_cost 与目录倍率同源，[req] 日志账号列接通），代理健康 EUserv 25/25 全成功——出口钉定/模型名透传/引擎真实调用全链路实证。
- **实测抓出并修复两个桥接缺陷**：①`trae2apiAccountStates` 持 traeRoutingMu 调 Pool().List()——List→Status→healthyLocked→RoutingAllowed 钩子重入 routing 锁自死锁（有账号后必现，/v1/models 与后台 Pool.Save 全堵死）；修复=先锁内取快照再查池，锁序回归测试 `TestTrae2apiBridgeLockOrder`（-race 并发三路径）。②config/update 漏了网关域校验（OAuth-only 域 api.trae.cn 作网关必失败——旧引擎 normalize 判据未随迁）；补 `trae2apiValidateGateway` + 测试。③routing 显示口径修正：AccountStates 用 traeRoutingGet（查表缺失=启用）而非 map 零值，面板显示与实际路由判定一致。
- **换线后全平台三轮实测（2026-11-04 凌晨~上午）**：①trae 全场景 69 例（参考另一会话 trae2api-diag 的 turn2 四形态/误伤防护/三模型复现种子）+复测 +CN 域干净终扫 18/18——另一会话对上游的 textcall 兜底+4001 空片段修复经 afree 网关实证无回归；`max_tokens=1` 上游稳定 3003（引擎边界，忠实透传）。②全平台 65 目标扫描+newapi 全链路 3/3——实测抓出并修复两处桥接缺口：`/v1/models` 域级可路由过滤（vendored 四域渠道恒全建，0 账号域此前照透、调用全撞 no_account；铁律：列出来的必须调得通）、openrouter/zen 永久错误模型级自动拉黑（cline 有 404/计费双哨兵、在先，OR 404 下线×2+403 agentic×2+400 decisions 端点×1、zen RegionError×2 此前零接线；判据对照铁证：key 级 403 绝不拉黑）。端到端：撞 404 模型即摘除目录、正常模型零误伤（`0a584b6`+`178a3f5`)。
- 验证:`go build ./...`、`go vet ./...` 全绿;`gofmt -l` 干净(仅 `trae.go` 既有);`go test ./... -count=1` 28 包全绿;`CGO_ENABLED=1 go test -race ./internal/workbuddy/... ./internal/app/` 22 包全绿。

- **race 补录（同日）**:用户要求补装 C 编译器跑 race,不再跳过。装 winlibs gcc 16.2.0(便携版,`C:/AppSelf/Mingw`,与 Go 同目录约定,zip 已删)。`CGO_ENABLED=1 go test -race ./... -count=1` 首轮 25 包 ok、3 失败,**全部是本次同步引入的真数据竞争**,当场修复:
  - `upstream/webagent.go`(上游 bb6d581 新增):读 SSE 的 goroutine 直接 `res.Events++`/`res.Chunks++`,主 goroutine 轮询循环同时读写同一 `WebTurnResult`(上游注释明说"不 join"),race 检出 334 写 vs 383/386 读。修复:计数改局部 `atomic.Int64`(`sseEvents`/`sseChunks`),各返回点合并回 `res`——原子读无竞争;数值可能少最后一两帧,纯观测统计可接受。
  - `panel/models_busy_cache_test.go`(上游新增测试固件):`cfgHits`/`busyHits` 局部 int 被 global 三路并发探测 goroutine 同时 `++`。修复:改 `atomic.Int64`。
  - 复跑 `CGO_ENABLED=1 go test -race ./... -count=1`:**28 包全绿**;普通模式 `go test ./... -count=1` 同样 28 包全绿(既知 flaky 本轮未触发)。
  - 教训:普通模式全绿不代表无竞争——上游"不 join 的 goroutine 直写共享 struct"模式普通模式测不出,race 是唯一检出手段。vendor 线引入并发代码时 `-race` 不应再跳过。
- 生产:未同步,等用户「同步」指令(见 PROJECT.md 部署节)。

### 2026-11-08 — 4830686 → b42712c（20 提交；1 冲突 + 1 断言）

- 吸收：输出预算下限（`upstream/output_budget.go` 新增，修「高档位思考把份额度吃光」截断）与续写闸门改累计上限（`server/continue.go`）、抬过额度请求在 length 处自动续接、思考吃光预算也自动续写（`server/handler.go`）、响应 reasoning-only 失败改判失败（`server/responses.go`）、SSE clientgone 可观测（`upstream/sse.go`）、断流截断终态（`upstream/stream_truncation_terminal_test.go` 等。上游默认档位改 high 与本地 hermes/reorder 语义的交叉面无冲突，未吸收默认档位改动（以 vendor config 的 `thinking.default_effort` 断言校准为准，见下）。
- 冲突解决（`panel/panel.go` 一处）：接受上游 `fetch_errors`/`busy_errs` 拆字段；本仓陈旧快照回放逻辑（`stalePanelModelsSnapshot` 超 stale 上限 1h 才回 502）保留——与 2026-11-05 约定一致（繁忙度失败不混进 `catalogErrs`，避免新目录被误标 stale）。
- 测试同步校准：`config_test.go` 的 `TestConfigExampleParses` 默认档位断言随上游改为 `max`（`normalizeThinking` 空值回落 `max`，与字面量一致——上游默认改 high 在本批提交中已自洽回 max，见 `1df3b83`）。
- 源树注记：源树 `main` 与 `misakano/main` 早已分叉（与 linguo 平行血统混入，见 2026-10-29 踩坑注记），**不得对源树 `main` 做 ff/pull**；本次同步读取的是 `misakano/main` 检出，`sync --seal` 写入基线 `b42712c`（dev）也是它。源树工作区改动（`24101b9`-era divergent）未动——这是源工作树自身的分支状态，不在本仓同步职责内。

### 2026-11-14 — 1c007bb → 10d01b4（17 提交，冲突 0）

- 上游 misakano7545/workbuddy2api-panel，vendor 三方合并（`sync_workbuddy.py`）；基线 `1c007bb`（2026-11-12 二次）→ `10d01b4`（2026-11-13，dev）。75 文件干净合并、冲突 0；上游新增 5（`pool/pick_exclusive_test.go`、`proxypool/intel{,_test}.go`、`server/queuebusy_test.go`、`upstream/modeltiers_exclusive_test.go`）；跳过本地已删 `upstream/dns_test.go`（历轮既定，维持不复活）。
- 锚点修复：上游 `35228b3`（响应头禁收录）在 `panel/index.go` 加 `X-Robots-Tag` 后 gofmt 重排注释对齐，X-Frame-Options 行 `//` 前空格 11→8，`vendor_workbuddy.py` 该锚点拆两个变体、计数改 `(0,1)`（基线树/新上游树各命中其一），改写语义不变（DENY→SAMEORIGIN）。
- 吸收项：6020/6021 渠道排队先在网关内等一轮再交回客户端（PR #217，`b957e32`/`e2b55bf`）；`/v1/messages` 转发 `output_config.format` 为 response_format（PR #216，结构化输出）；免费号事前不派「免费调不通」的模型（`7a48d72`，modelTiers accessMode=exclusive 且账号付费状态已知为免费才拦，池里只剩已知免费号时放行撞 11158 进负缓存）；授权链接补 version=5.9.4 与 loginSessionId、二维码支持到 v9（`320f5d4`/`0e863d8`/`eecc729`）；proxypool 出口归属记录（国家/住宅或机房/ISP，`3d0f293`）；余额趋势失效账号灰线不占色板（PR #215）；响应头 X-Robots-Tag 禁收录；testdata 脱敏真机凭证。
- 装配接线（app 层，PROJECT.md §5 模式）：`p.SetExclusiveModels(up.ModelExclusive, up.PaidUser)`——付费状态由 billing summary 自动 `NotePaidUser`，两项注入任缺其一闸门关闭；proxypool intel 在 afree 无消费方（上游 ProxyPool nil、面板导航 hidden），vendored 原样保留。`workbuddyVersion` → `2026.11.13-misakano+afree`。
- 本地定制幸存核对：chatStat ctx 归因（`logging.go` OutcomeInterrupted）、truncated 单列（`reqlog.go`/`continue.go`）、补签节奏锁（`checkin_retry.go` retryDelaysMu）均无损（冲突 0，ours 自动保留）。
- 验证：`go build ./...`、`go vet ./...` 全绿；`go test ./... -count=1` 全绿（44 包）；`CGO_ENABLED=1 go test -race ./internal/app/` 全绿。源树 main 已 ff 至 misakano/main（`10d01b4`）。

### 2026-11-27 — d221c72 → 89c3c93f（22 提交；合并器缺陷根因修复）

- **本节此前历次同步潜伏的合并器缺陷**（本次发现并修复）：`sync_workbuddy.py` 构建 base/theirs 合并输入时 `V.main(preserve_from=WB_PKG)` 把活树 PRESERVE 字节同时覆盖进两棵树，三方输入恒等 → `git merge-file` 对 97 个 PRESERVE 文件静默 no-op，**上游对这些文件的全部改动无声丢失**。本次实测一次丢 394 行（#285 browser-complete、#290 embeddings 413、#293 SystemTail、#295 非 JSON 自拒、#296 RenewDead 全在丢失面）。修复：`vendor_workbuddy.main` 增加 `preserve=False` 分支，base/theirs 一律用上游原版构建；活树字节只在直接 vendor（preserve=True）时写回。
- 上游 22 提交（d221c72..89c3c93f）吸收：PR #285 `::browser-complete` 控制标记不再当正文透传（browser_complete.go 新文件 + continueReader 字段 + handler 接线）、#295 入站非 JSON 自拒、#296 RenewDead（pool entry/state/MarkRenewDead + 面板「不可续期」徽标与 access token 倒计时）、#290 embeddings 413 错误码链（11353/TEI 413 请求级、payload_too_large、input_too_large、Error.Code 字段、cool_kind 判熔断）、#293 SystemTail（system 挪末尾救前缀缓存，默认关、cn 域、需重启）、58614a6 invoke 块计数（只测量不转换）、fba9e14 上游回执按 rune 边界截断、e64f7d3 tool 配对三修（相邻批合并/孤儿不遮挡/重复结果去重）、e39c252 TraeCode 自述句进脱敏表、392f8ac 模型目录降级 WARN 每种一次、53fbd2e/b1233f0/c6b3cef/0193485/9 行面板（错误汇总已读、账号池批量导出、每日变化图表 title、积分余额列、积分到期展开）、#277 TTS/ASR 端点开关、#273 NarrationEnabled 开关、7e9f53b 参考仓库清单。
- 冲突 2 处手工并集：config/config.go（上游 TTS/ASR/SystemTail/NarrationEnabled 三组新 feature 字段，本地侧空 → 取 THEIRS）、upstream/sanitize.go（本地 issue #187 model-identity 正则门控保留 + 插入上游 TraeCode 自述句）。
- 验证：go build/vet 全量绿；`go test ./... + wb vendor + trae2api -count=1` 无失败（修复后重跑）。
- 基线 seal `89c3c93f`（上游 dev）。

### 2026-11-27 补 — vendor 本地补丁：dsml.go 单竖线漂移双形态兼容

- **现场**：emailbox 项目 Claude Code 会话（wbcn:glm-5.3-flash）收到 DSML 块原样透传成正文，工具调用未还原。从客户端会话 JSONL 提取泄漏块逐字符核对码点：模型端序列化已从 `<｜｜DSML｜｜ X>`（双全角竖线，解析器锚）漂移为 `<｜DSML｜ X>`（**单全角竖线+空格**）。两种形态并存兼容，不能替换。
- **为何观测静默**：58614a6 的 orphan 计数用旧形态正则——新形态连计数都是 0。
- **修复**（vendor internal/upstream/dsml.go，本地补丁；上游 89c3c93f 尚未适配，下次三方合并若上游出同款修复按并集解决）：新增 loose 族常量与 `markupCloseFor/markupInvokeCloseFor/markupParamCloseFor` 同族配对（不跨族混配）；`markupStartCandidate` 返回 (index, open) 支持双族起点与截断态；invoke/parameter 正则前缀放宽为 `(?:双竖线|单竖线)\s+`；invoke/param 闭合取同族最早（防混排）；`MarkupRepair.inBlockOpen` 记录当前块形态——rejected/超长/Flush 回吐按原形态逐字节还原（不变量：一个字节不丢）；orphan 观测随正则放宽对新形态生效。
- **测试**：dsml_test.go 新增 6 用例（单竖线整块、生产泄漏块原样回放含中文与假名、流式分片切割全角字节、新旧混排、拒绝按原形态回吐、orphan 计数）；全量 test + race 绿。
- **台账链**：WorkBuddy 节 2026-11-27 主节的合并器缺陷修复与本次补丁同日；生产部署待用户指示。
- **2026-11-27 二次补（勘误）**：toolFilter 面板 UI 本体（`internal/zen/panel_tab.html` 79-97 行的 Request size filter section，ocToolFilter* 控件）当时**未删**——失误根源：在错误的空间里 grep（panel/html.go 与 freepi/panel_tab.html，而 toolFilter 是 zen 平台功能，UI 在 zen 平台的 tab 片段里），html.go 里 JS 的防御式判空（`if (_('ocToolFilterEnabled'))`）佐证了误判；同批 i18n 键删除也因脚本 assert 失败未落盘。本次删 section 整块，i18n 10 键在 UI 删除后确认零引用（data-i18n 引用为运行时查询，静态 grep 数不出——"死键"判定必须连带 tab 片段一起搜）。本机容器登录面板实测：ocToolFilter/Request size filter 0 命中、freepi 新控件在位。

### 2026-11-28 — 89c3c93 → 2a72e8ac（4 提交，0 冲突）

上游 misakano/main 4 提交（#296 清退复盘系列 + #298 revert），vendor 三方合并干净 64 文件 / 冲突 0：`0f6fd26`（「AT 仍有效」不再无视已确认 401，手动保活覆盖禁用号）、`232433d`（周期保活临期窗口默认 168h→720h：AT 寿命 28 天而 RT 服务端寿命实测可短于 12 天，7 天窗使新号前 21 天一次都不试 refresh，进窗时才知道早死）、`8b7921d`（revert 删 system 后置 features.system_tail——缓存收益不复现、遵从度整段降级）、`2a72e8a`（Status 透出凭证签发主机 domain：#296 cn 域 23 个 codebuddy.cn 号被清 21、同形态 workbuddy.cn 全活，出事要能按签发方分组）。

本地适配：版本号 `WorkbuddyVersion` 2026.11.27→2026.11.28-misakano+afree（基线注释同步）；配置键自动继承（本地桥整包走 `wbbridge.ConfigParse`，720h 默认与 system_tail 删除无需装配），grep 确认本地面板/桥无 system_tail、168h 残留（该特性存活期本地面板从未暴露，无死控件清理项）；`Domain` 字段随 /status API 透出，本地面板 tab 本就不渲染 realm（同形态只读字段），不加列维持最小改动。丢弃项：无。PRESERVE 清单未受影响（上游 4 提交均未触及）。

验证：build/vet（./... + 两 vendor 子 module）全绿；全量 `go test -count=1` 无失败；`go test -race ./internal/app/` ok（39.5s）；容器构建 `afree-proxy:test-20261128-1509` 成功并已更新本机测试容器（/health 200，19 账号 active，zen live catalog 同步正常）。

### 2026-11-29 — 2a72e8ac → b8c466db（8 提交；新子包 internal/ratelimit + 上游删 3 文件跟随 + afree 装配面 3 处）

上游 misakano/main 8 提交吸收：PR #300 模型限流映射页与请求路径限流（**新子包 `internal/ratelimit`** 14 文件：policy/tracker/chain（6004 逐级降级）/view/export + `panel/modellimits.go` 页面 + `usage/modelwindow.go` 窗口聚合 + handler 接线「本地强制（选号前判定）+ 降级链」）、PR #297 视频提交缺省改异步、PR #301 内容抢救记忆（`server/rescue.go`：记忆成功内容避免每轮重复触发 11-128）、#244 入站 IP 黑名单（`config security.ip_blacklist` + `livecfg.IPBlacklist` + `handler.ipBlocked` mux 层豁免 /healthz 与 /panel/）、b8c466d 抢救记忆表空跳过 key 计算。

- **新子包登记**：`vendor_workbuddy.py` PACKAGES 补 `"ratelimit"`（首跑 dry-run 发现整包漏收——新子包是 PACKAGES 扩展点，skill 既有约定）。
- **上游删除 3 文件跟随**：`server/degrade.go`/`degrade_test.go`（#300 用 ratelimit 降级链替代降级状态机）与 `server/zz_probe_270_test.go`。判据：活树 git diff 零差异（零本地定制）+ REWRITES/PRESERVE 无登记 + 替代实现已进 vendor 树；wafip.go 注释提及 degradeGate 与上游逐字一致（上游自留，跟随）。
- **冲突 4 文件 6 块并集**：config/config.go（import netip 纳入 + normalize 插入位：上游 IPBlacklist 校验与本地 Pool.Strategy.Normalize 共存）、livecfg/livecfg.go（Snapshot 本地 ModelRateFilter 分域字段 + 上游 IPBlacklist 类型族并存）、server/handler.go（Snapshot 构造两字段并集）、upstream/client.go（上游 ModelRatesSnapshot 新方法与本地 ModelRatesEmpty 并存）。
- **afree 装配面**：IP 黑名单 vendor 树内自洽（mux 层自调），afree 侧两处 LivecfgSnapshot（启动 `LivecfgNew` + 保存热应用 `live.Store`）补 `IPBlacklist` 字段——漏填即保存后黑名单静默清零（Thinking 五镜像同款事故）；afree_bridge.go 补 ratelimit/usage 类型与构造别名族 + `LivecfgNormalizeIPBlacklist`；新增 `newModelLimitsTracker`（对照上游 cmd/server/wiring.go，闭包全部活读：`usage.ModelWindow` 窗口消耗/`pool.List` 账号状态/`ModelRatesSnapshot` 倍率表/live 快照降级表与 hidden 黑名单），同实例注入 PanelConfig.ModelLimits 与 ServerConfig.ModelLimits（面板页从 503 未启用变为可用）。
- **default_effort 缺省变更跟随**：上游 `DefaultGatewayEffort` max→high（实测 max 正文 1906 token vs high 3236），normalizeThinking 空值回落随 vendor 常量自动变；`config.example.json` module 根快照**整份吸收上游 HEAD 版**（此前多版落后为历史累积：max_payload_bytes/update.proxy/accounts 节/panel_log/720h/restriction_hold/busy_retry/three_d 族/security 节），config_test.go TestConfigExampleParses 断言 max→high 同步（PRESERVE 活树字节为准，re-vendor 不覆盖）。
- 丢弃：无。`net/url` import 从 vendor config.go 摘除（上游服务 alerting 校验段，本仓该节已死配置清理——下次合并该冲突块按同判重解）。
- 验证：go build/vet 三模块全绿 + gofmt 清零；全量 `go test -count=1` 38 包 ok 零失败；`go test -race ./internal/app/` ok（40.8s）。
- 基线 seal `b8c466db`。

### 2026-11-30 — b8c466db → 833fee87（3 提交，0 冲突）

- 上游 misakano/main 3 提交（#304 + #305 + 误提交清理），vendor 三方合并干净落库、冲突 0；新增 2 个测试文件（`pool/quota_window_test.go`、`server/quota_window_test.go`）。源树 fetch `misakano/main` 后快进 b8c466d→833fee8。
- `eb036ce`（#304）规则拒绝不再算冷却 + no_pick 日志按最终错误码打：`NoPick` 新增 `RulesBlocked` 判据，单列在 `!healthy` 之前（规则是运维自己的意图、不会自愈，与冷却处置相反，混进 `Cooling` 会把「我把这个模型拉黑了」显示成「号全挂了」）；`logNoSelectable` 签名改为在错误码定稿后打（带真实 status/code），全量被 `model_rules` 拒绝时点明「不是池子故障」，`model_blocked=` 字段消失改由 code 表达（model_busy/model_quota/model_not_allowed）。改动全在 vendor 树内（handler/noselect/nopick/modelblocked_test 四文件），afree 无装配面。
- `96afee8`（#305）按上游窗口额度百分比提前避让：上游在流式末帧 `usage.quota` 下发该 (账号,模型) 24h 窗口**已用** percent + `reset_at`（仅免费/促销档模型下发）。`server/logging.go` 解析并暴露 `Quota()`（reset_at 字符串/数字两形态都接，解析失败等于没观测）；`pool.NoteModelQuota` 达 `pool.model_quota_skip_percent` 即把该组合停车到 reset_at（复用 6004 的模型冷却表：选号跳过、面板模型锁可见、到点自动恢复、同号其它模型不受影响）并打 INFO；全池都被这样停住时回 429 `insufficient_quota` + gateway_hint `model_quota_window`（不冒充上游业务码 6004）。config 键 0=关闭（默认，行为同旧版），负数钳 0、>100 钳 100。
  - afree 装配：启动 `p.SetModelQuotaSkipPercent(cfg.Pool.ModelQuotaSkipPercent)`（workbuddy.go）+ 面板保存热应用同键（workbuddy_config.go）——启动与热路径必须成对，漏填即「面板改了不生效」同款事故面。
  - 已知边界（上游注释在案，非本仓缺陷）：percent 是整数粒度（1% 一步），阈值以下仍会烧到接近耗尽；`shared_models` 非空时只停当前模型，兄弟模型照烧同一份额度。
- `833fee8` 删除误提交的 `msg-305.txt`（上游 96afee8 夹带的提交信息文件），vendor 面零影响。
- 配置快照：`modules/workbuddy2api/config.example.json` 手工补 `pool.model_quota_skip_percent: 0`（与上游 HEAD 逐字一致；`TestConfigExampleParses` 读此文件）。
- 版本号：`WorkbuddyVersion` 2026.11.29-misakano+afree → 2026.11.30-misakano+afree（基线注释同步 833fee87）。
- 验证：go build/vet 三模块全绿；全量 `go test -count=1` 无失败；`go test -race ./internal/app/` ok（39.9s）。
- 基线 seal `833fee87d7ea`（上游 main）。

### 2026-12-03 — 833fee87 → 0bd4cff8（27 提交，2 文件冲突 + 15 PRESERVE∩上游改动三方合并）

- 上游 `misakano7545/workbuddy2api-panel`：模型限流页重构（#312 全局生效/仅观察、额度三层视图）、账号级 token 配额预过滤 + 6004 先换号/先换模型（#311 limit_order）、`/v1/models` 单列付费变体（#310 `paidId`，带 `paid_variant_of`；afree 经 `Server.ModelList()` 自动透出，前缀翻译不变）、延迟感知选号（#307 TTFB EWMA 乘性因子，新 `pool/latency.go`）、全池额度耗尽后降级 DeepSeek v4（#308）、模型规则积分线（#309）、入站 BOM 配置可读 + 代理探测超时默认 30s（hub#62/#63）、在途占满回 429 `pool_busy`（#316）、proxypool 启动预热与自检行不再算活跃上报失败（#317）、品牌词改写默认只作用身份消息（#318，`sanitize_brand_scope` 默认 all→identity）、国际版版本段 5.11.7/2.176.0 与出站形态对齐真机抓包、refresh 失败日志带死法标签、控制台写失败不中断日志链、Windows 托盘/统一桌面数据目录（#303，桌面专用，afree 不装配）。27 提交 158 文件 +14366/-811。
- **无新配置键**（本轮 cmd/server/config.go 变化仅桌面 auth_dir 与注释；afree vendored config 包按既有拷贝段合并）。`modules/workbuddy2api/config.example.json` 吸收上游两处：删 `auth_dir`、`sanitize_brand_scope` all→identity（TestConfigExampleParses 绿）。
- 冲突 2 文件手工并集：
  - `config/config.go`（3 块）：上游 ClientVersion/CLI 注释更新 + 新 `LoginBindProxy`/`ProxyExitLookup`/`SanitizeBrandScope`（identity 默认）取 THEIRS；`ParseConfigInto` 入口 BOM 剥离（上游）与本地单值→CN/Global 迁移（`migrateModelRateFilterSplit`）并存（先剥 BOM 再迁移）。
  - `panel/panel.go`（1 块）：上游付费变体列表块（#310）与本地「无错且空才 503、有错继续走 stale 回放」早退条件并集——保留本仓 stale 快照回放语义，不取上游 `len(out)==0` 直接 502。
- PRESERVE∩上游改动 15 文件（panel/app.js、index.html、login.go、panel.go、pool/{entry,pick,pool_test,state}、scheduler/scheduler.go、server/handler.go、upstream/{client,desktop,global_models,headers}.go、loginsite/loginsite.go）：sync 脚本已是 `preserve=False` 直接三方合并，全部 0 冲突落库；本地补丁符号复核在位（handler `hold` 降级链、pick `UnableForce`、scheduler `WarnThrottled`、index.html 代理池导航 hidden、egress `doHTTP`/`ProxyFor`）。
- 装配面判定：付费变体经 `Server.ModelList()` 自动进 afree `/v1/models`（无需新增装配）；BOM/探测超时/pool_busy/延迟选号/DeepSeek 降级/模型规则积分线全在 vendor 树内自洽；`sanitize_brand_scope` 默认改 identity 由 vendor `Default()` 生效（品牌词不再改写用户原文，#318）；`LoginBindProxy` 默认 true 在 afree 侧无消费方（不接 vendor ProxyPool、面板导航 hidden），inert。
- 版本号：`WorkbuddyVersion` 2026.11.30-misakano+afree → 2026.12.03-misakano+afree，基线注释同步 0bd4cff8。
- 验证：主仓 + 三 vendor module `go build`/`go vet` 全绿；`go test $GOALL -count=1` 零失败；`CGO_ENABLED=1 go test -race ./internal/app/` ok（41s）；gofmt 干净；i18n 正/反向与 endpoint 审计 0 缺口（156 路由）。
- 基线 seal `0bd4cff8`（上游 main）。源树 main ff 至 misakano/main。

## loomy

### 2026-12-26 — 上游核对（609d437 无新提交，零动作）

- misakano7545/loomy2api-panel HEAD 仍 609d437（ls-remote 实测），零新增，本次未涉及上游同步。

### 2026-12-25 — 上游核对（609d437 无新提交，零动作）

- misakano7545/loomy2api-panel HEAD 仍 609d437（ls-remote 实测），无新提交；vendor 树未动。


### 2026-12-24 — 上游核对（609d437 无新提交，零动作）

- misakano7545/loomy2api-panel HEAD 仍 609d437（ls-remote 实测），无新提交；vendor 树未动。


### 2026-12-23 — 上游核对（609d437 无新提交，零动作）

- misakano7545/loomy2api-panel HEAD 仍 609d437（ls-remote 实测），无新提交；vendor 树未动。

### 2026-12-20 — 上游核对（609d437 无新提交，零动作）

- misakano7545/loomy2api-panel HEAD 仍 609d437，与基线一致，零新增（ls-remote 实测）。

### 2026-12-19 — 上游核对（609d437 无新提交，零动作）

- misakano7545/loomy2api-panel HEAD 仍 609d437，与基线一致，零新增（ls-remote 实测）。

### 2026-12-18 — 上游核对（609d437 无新提交，零动作）

- misakano7545/loomy2api-panel HEAD 仍 609d437，与基线一致，零新增（ls-remote 实测）。

### 2026-12-17 — 上游核对（609d437 无新提交，零动作）

- 上游 misakano7545/loomy2api-panel HEAD 仍 609d437（2026-12-07 同步基线，经代理 ls-remote 直查确认），零新提交；本次未重建。


### 2026-12-16 — 上游核对（609d437 无新提交，零动作）

- 上游 `misakano7545/loomy2api-panel` HEAD 仍 `609d437`（2026-12-07 同步基线，经代理 `ls-remote` 直查确认），零新提交；本次未重建。

### 2026-12-14 — 上游核对（609d437 无新提交，零动作）

- 上游 `misakano7545/loomy2api-panel` HEAD 仍 `609d437`（2026-12-07 同步基线，经代理 `ls-remote` 直查确认），零新提交；本次未重建。

### 2026-12-10 — 上游核对（609d437 无新提交，零动作）

- 上游 `misakano7545/loomy2api-panel` HEAD 仍 `609d437`（2026-12-07 同步基线），零新提交；本次未重建。

### 2026-12-09（二次）— 上游核对（609d437 无新提交，零动作）

- 上游 `misakano7545/loomy2api-panel` HEAD 仍 `609d437`（2026-12-07 同步基线），零新提交；本次未重建。

### 2026-12-09 — 上游核对（609d437 无新提交，零动作）

- 上游 `misakano7545/loomy2api-panel`：HEAD 仍为 `609d437`（2026-12-07 同步基线），无新提交；本次未重建。

### 2026-12-07 — 上游同步（源树 ff 至 609d437 + vendor 重建 + M2/M1 补登记）

- loomy（`misakano7545/loomy2api-panel` 主线，vendor 克隆重建线）：源树快进至 `609d437`（落盘与面板静态资源对齐 + 前端设计语言对齐），`vendor_misakano_panels.py` 重建（dry-run 双向零差异）。
- **补登记（审计发现）**：UnableForce 钩子 + 兜底块重写（顺带修正既有注入在此处的缩进错误）、OnlyRouter 维护闸（含 checkinAndRefresh 内部助手守卫）、chatOnce/chatStream 双处 EgressRTHook 消费（M2/M1，2026-12-06 审计补接未登记）——全部锚点化；chatOnce/chatStream 注入顺序依赖 observe 注入先行，已在 vendor_one 固化。
- 验证：同上全量绿。


### 2026-12-04 — 生产故障：额度刷新是死配置 + 出口 ctx key 跨包不一致

- 现象：生产 loomy 额度长期停在 2026-12-01，`quota_refresh_minutes=30` 保存后
  无任何效果；目录/额度刷新从不按账号绑定出口出站。
- 根因一：`quota_refresh_minutes` **死配置**，全仓无读取方，也没有周期额度循环。
  修复：新增 `internal/loomy/quota_refresh.go`（周期刷新器：热读间隔、抖动错峰、
  `QuotaStop` 随 Stop 关闭；`RefreshQuotas()` 逐账号拉 `points/records` 写回落盘，
  skipped/failed 分计数留日志）；刷新成功后 `Pool.Flush()`，否则 `state.json` 的
  quotaAt 停在旧值、重启时 `ApplyState` 覆盖 auths 新快照（桥接补 `PoolFlush` 导出）。
- 根因二：`modules/loomy2api/internal/server/afree_egress.go` 与 vendor `upstream`
  各自定义私有 `egressRTKey struct{}`，类型不同永不相等——`server.WithEgressRT`
  写入的 ctx 不被 `upstream.Do` 读取，per-账号出口绑定**从未生效**。修复：server 层
  改为直接 `upstream.WithEgressRT`（同 key）；afree 侧只读刷新统一走
  `withAccountEgress`（fail-closed 报错，不静默回落平台池）。
- 目录错误透出：`ModelCache.Get` 吞错 → 新增 `server/afree_models_refresh.go`
  的 `RefreshNow` 返回真实错误，`internal/loomy.RefreshModels()` 返回 `(n, error)`。
- vendor 登记：`scripts/vendor_misakano_panels.py` 的 `LOOMY_SERVER_FILE_CONTENT`
  换新、新增 `LOOMY_MODELS_REFRESH_FILE` 整文件常量（re-vendor 可重放）。
- 验证：9 条新回归（跨包 key、额度计数/落盘/state.json、错误透出）通过；本机容器
  冒烟 1min 间隔刷新 `2 ok` 且 quotaAt 落盘，手动刷新 loomy `success:true + 13 条`。

### 2026-12-03 — 模型目录自动刷新 + 默认在途上限 3 + 备份运行态

- 目录：`internal/loomy` 的 `ModelEntries` 之前用空 session 调 `Models.Get`，冷缓存
  回落 7 条无免费标签的兜底表；改为 Peek 首个可用账号建 session，并在启动/每 5 分钟
  预热。新增 `loomy.RefreshModels()` → `Upstream.RefreshModels(force)`，由
  `internal/app/misakano_models.go` 调度。
- 在途：vendor `internal/config/config.go` 默认 `MaxInFlight` 3（0 仍表示不限，存量
  配置为 0 时不强行改写）；`scripts/vendor_misakano_panels.py` 登记锚点。
- 备份：与 traework/xhxwork 同批导出/导入 `state.json` + `usage.jsonl`（迁移容器后
  额度/签到/冷却与 token/最近使用不再清零）；导入时先停旧池再落盘重启。
- 验证：loomy 全模块测试通过；备份导入导出的单测见 `internal/app/misakano_backup_test.go`。

### 2026-12-01 — 本地补丁：模型倍率筛选（vendored 注入，需求 4，参考 wb 同语义）

- 上游无此特性，afree 本地补丁，经 `scripts/vendor_misakano_panels.py` 注入。
- 单域（loomy realm 恒单站点）：config 扁平字段 `ModelRateFilter`（默认 0.2）。
  倍率取每模型 `Multiplier`（名称 `(xN)` 解析；无标注 = 0 = 免费语义，数据源无
  缺失态，与 wb/其它两平台「缺失隐藏」口径不同——上游不供给缺失信号）。
  过滤点 `listModels`（/v1/models 与面板页共用单点）：`Multiplier > 阈值+1e-9`
  不播报。热改通道：loomy 无 pool.Limits，`SaveConfigPatch` 的 `*sub.Cfg = *next`
  原地写 + handler 持同一 `*config.Config` 指针，handler 直读即热生效。
- afree 侧 `internal/loomy.ModelEntries` 同步过滤（afree /v1/models 段读模型缓存、
  绕过 vendored listModels，须同判定，否则两处目录不一致）。
- afree UI：`internal/loomy/panel_tab.html` Pool 组加单下拉
  （`data-lm-path="model_rate_filter"`，扁平路径无 pool. 前缀）。
- 验证：vendor 脚本重放零漂移、幂等两轮、go build 全绿（同 TraeWork 批）。

### 2026-11-30 — 立线：misakano7545/loomy2api-panel

- 上游：`misakano7545/loomy2api-panel`（讯飞 Loomy 多账号网关，零第三方依赖，结构与 wb
  族有差异：config/account/bridge 包、手机号+密码/短信登录、失效模型台账、新手任务直领），
  本地克隆 HEAD `609d437`。**vendor 克隆重建**（`modules/loomy2api/`，import 零改写；
  根门面 `afree_bridge.go`）。
- 对外前缀 `loomy:`，模型名剥前缀后原样透传上游（含 `imodel/` provider 前缀）。
- afree 本地化注入：pool 反代开关（`Acquire` 主路径 + 兜底 + 粘性命中三处过滤）与新增身份
  钩子（`Add` 首加回调，仅无既有记录时落 false）。
- 域包 `internal/loomy/`：装配（api_keys 恒空）、/v1/models 段（模型缓存冷时拉取+兜底表）、
  面板挂载 `/admin/loomy/`（挂载层补 RemoteAddr，同款修复）、配置热更新经 `SetEgressRebind`
  回调重挂动态出口。
- 验证：构建全绿、审计零缺口、真实请求（loomy:imodel/deepseek-v4-flash-0731 非流式 +
  loomy:imodel/spark-x 的 /v1/messages 跨端点）均 200、统计桶正常。

## OpenCode

### 2026-12-26 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- 主线 foxy1402/cline-proxy HEAD 仍 ecee2d04，副线 jasonxu114514/opencode2api HEAD 仍 2e938ef0（均 ls-remote 实测），零新增，本次未涉及上游同步。

### 2026-12-25 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- foxy1402/cline-proxy HEAD 仍 ecee2d04（ls-remote 实测），零新增；副线 jasonxu114514/opencode2api HEAD 仍 2e938ef0（ls-remote 实测，2026-12-07 基线），零新增。本次无动作（实际同步为 WorkBuddy/TraeWork，见对应节）。


### 2026-12-24 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- foxy1402/cline-proxy HEAD 仍 ecee2d04（ls-remote 实测），零新增；副线 jasonxu114514/opencode2api HEAD 仍 2e938ef0（ls-remote 实测，2026-12-07 基线），零新增。本次无动作（实际同步为 WorkBuddy，见对应节）。


### 2026-12-23 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- foxy1402/cline-proxy HEAD 仍 ecee2d04（ls-remote 实测），零新增；副线 jasonxu114514/opencode2api HEAD 仍 2e938ef0（ls-remote 实测，2026-12-07 基线），零新增。本次无动作（实际同步为 WorkBuddy/FreePI，见对应节）。

### 2026-12-20 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- cline-proxy 主线 HEAD 仍 ecee2d04（同 Cline 节）；副线 jasonxu114514/opencode2api HEAD 仍 2e938ef0（2026-12-07 基线），两线均零新增（ls-remote 实测）。

### 2026-12-19 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- cline-proxy 主线 HEAD 仍 ecee2d04（同 Cline 节）；副线 jasonxu114514/opencode2api HEAD 仍 2e938ef0（2026-12-07 基线），两线均零新增（ls-remote 实测）。

### 2026-12-18 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- cline-proxy 主线 HEAD 仍 ecee2d04（同 Cline 节）；副线 jasonxu114514/opencode2api HEAD 仍 2e938ef0（2026-12-07 基线），两线均零新增（ls-remote 实测）。

### 2026-12-17 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- OpenCode 主线（foxy1402/cline-proxy，与 Cline 同一上游）：仍 ecee2d04，零新提交，本次无动作。
- 副线（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（2026-12-07 基线，经代理 ls-remote 直查确认），零新增。


### 2026-12-16 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- OpenCode 主线（`foxy1402/cline-proxy`，与 Cline 同一上游）：仍 `ecee2d04`，零新提交，本次无动作。
- 副线（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线，经代理 `ls-remote` 直查确认），零新增。

### 2026-12-14 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- OpenCode 主线（`foxy1402/cline-proxy`，与 Cline 同一上游）：仍 `ecee2d04`，零新提交，本次无动作。
- 副线（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线，经代理 `ls-remote` 直查确认），零新增。

### 2026-12-11 — 上游核对（cline-proxy ecee2d04 零新增；副线 opencode2api 零新增）

- OpenCode 主线（`foxy1402/cline-proxy`，与 Cline 同一上游）：仍 `ecee2d04`，零新提交，本次无动作。
- 副线（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线），零新增。

### 2026-12-09（二次）— 上游核对（cline-proxy 零新增；副线 opencode2api 零新增）

- OpenCode 主线（`foxy1402/cline-proxy`，与 Cline 同一上游）：仍 `ecee2d04`，零新提交，本次无动作。
- 副线（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线），零新增。

### 2026-12-09 — 上游核对（cline-proxy ecee2d04 无新提交，零动作）

- 上游 `foxy1402/cline-proxy`：main 仍为 `ecee2d04`（2026-12-07 基线，含 OpenCode 线），无新提交；Cline/OpenCode 两线本次均未涉及。

### 2026-12-07 — 上游核对（cline-proxy 零新增）+ 本仓 zen RegionError 处置改造

- OpenCode（`foxy1402/cline-proxy` 主线）：零新提交（同 Cline 节）；`zenAutoBanRegion` 永久拉黑机制按本次可用性审计证据**降级重构为引擎内有界标死**（tinsel-alpha-free 实证 RegionError 按出口 IP 判定、换出口即 200，永久拉黑会错杀可用模型）——afree 自有修正，非上游同步，详见 audit 报告与 `internal/zen/zen_deprecated.go`。
- 副线（`jasonxu114514/opencode2api`）：基线 `fc7744a509` → `2e938ef0`（1 提交：#198 zen/Go 文档 URL 随上游迁移修正，纯文档）——**零吸纳**，基线推进。

### 2026-12-07 勘误 — 副线升主观察面；403 区域门漏吸纳与「不可达分支」纠正

- **触发**：主线 `foxy1402/cline-proxy` 自 2026-11-21 起停滞（最近复核 `ecee2d04` 零新增）。按用户指示，副线 `jasonxu114514/opencode2api` **升为主观察面**：不再只按提交区间差分，拿到 bug root cause 后必须按关注点重扫副线全树。
- **勘误一（漏吸纳）**：副线 `internal/gateway/abuse.go` / `upstream.go` 的「免费层 IP 封锁按出口处理」逻辑自 **2026-10-20**（`3e831857`，`fa9a2557`/`0bb23c7a` 同日打磨，`14faec76` 2026-11-16 加固）即存在，早于本仓副线最早记录基线 `b296a61`（2026-11-05），因此**从未出现在任何一次区间差分里**。2026-12-07 的「零吸纳」只对 `fc7744a5 → 2e938ef0` 区间成立，不等于该上游没有相关实现；此前以「架构不同（匿名出口 vs key 绑定出口）」整体跳过，属方法缺口。
- **勘误二（实现与陈述不符）**：本仓 2026-12-07 的 RegionError 改造（`ZenHandleDeprecatedModel` 403 分支 + `zen.go` 两处 `(403 && IsRegionErrorBody)` 条件）在真实请求路径上**不可达**——通用 403 会话分支先 return/continue；单测直接调用函数掩盖了这一点。当时「1h 有界标死」的陈述只对 400 unavailable 成立。
- **本次吸纳（代码已落地）**：
  - 分类：`IsRegionErrorBody` 前移到通用 403 之前，区域门不再铸会话（铸会话对出口问题无用）；
  - 出口级处置：短冷却当前出口（zen 平台级 60s）+ 换绑定不同出口的 key 重试（有界，复用 `Max429KeySwitches`）；
  - 短标死兜底：所有出口都不可用才标死 10 分钟（`ZenRegionDeadTTL`，目录同步清空），与 400 的 `ZenDeadTTL`（1h）分表；
  - 死代码清理：删除两处不可达 403 条件与 `ZenHandleDeprecatedModel` 的 403 分支；测试改为覆盖真实决策函数（`handleZenRegionGate` / `PickZenKeyOtherExit`）。
- **近期提交重审（2026-11-29 批次起，逐条）**：
  - `fc7744a5` WARP 匿名代理回退（#196）：本仓出口=订阅池+exitpool，无 WARP，零吸纳（维持 2026-11-30 判定）；
  - `fac8dd3d` 匿名流断连续传（#75）：本仓 zen 走缓冲流（写 200 前可重试），中途续传属特性级改动，记录为候选、本次不吸纳；
  - `30d6c08a` 热重载轮转日志 sink（#116）：本仓 reqlog 已有轮转，零吸纳；
  - `9b44a031` 冲突安全别名与模型回显（#125）：本仓 zen 别名是 410 继任表，afree 自定义别名另有 registry，问题域不同，零吸纳；
  - `a0fbd6b6` / `a256090e`（#113 / #193）：per-key 直连路由与 IP 族，本仓出口绑定已 fail-closed，零吸纳（维持 2026-11-30 判定）；
  - `2e938ef0`（#198）：纯文档，零吸纳。



### 2026-11-28 本地特性 — zen 对外前缀 `zen:` → `opcd:`（与 Cline 节 cline: 改名同批）

- 动机（用户定）：前缀名对齐 newapi 渠道名 `afree-opcd`（前缀即渠道后缀），与 cline-free/→cline: 同批统一冒号风格。改名细节、硬切口径、字段规范化全量见 Cline 节 2026-11-28 条目（同一批改动，此处只记 zen 侧差异）。
- zen 侧改动：`ZenModelPrefix = "opcd:"`；`ZenCanonicalID` 依次剥 `opcd:` → 旧 `zen:` → `opencode/` 再小写（内部归一化宽松——存量 combo target 与 compaction.summaryModel 旧值继续解析，非对外兼容承诺）；`ZenPrefixedID`/目录/面板自动跟随常量。
- 分类：`RoutePlatformKeyOf`/`PlatformOfModel` 加 `opcd:`→PlatZen（旧 `zen:` 识别保留仅存量分类）；`egressNSZen="zen:"` 是出口钉定命名空间（独立语义），未动。
- 验证（与本批共用）：/v1/models zen 段 11 条全 `opcd:` 形态；`opcd:big-pickle` 真实请求 200 走 zen；`zen:big-pickle` 请求 404。

### 2026-11-27 — 4f12cd2 → ecee2d04（2 提交，zen 侧：body 字节形状 + toolFilter 判死删除）

本地 merge commit `dfb1d56`。上游 2 提交全 zen/OpenCode 侧（Cline 线零吸收）：

- `ecee2d0` zen 请求体按客户端字节形状序列化（上游新增 `internal/kit/jsonwire.go` + 测试）：zen 网关指纹**请求体**（opencode2api PR #142 取证——"the gate fingerprints the body, not just headers"），Go `encoding/json` 默认把 `< > &` 转义成 `<>&`、map 键按字母序输出，均偏离客户端 JSON.stringify 字节。本地吸收：jsonwire.go+test 原样并入；`internal/zen/zen.go` 6 处请求方向 marshal 站点（responses/chat 主路径、双 410 重建、指纹自愈重试）全部换 `kit.MarshalWireJSON`；响应方向（chat 聚合/日志/admin）保留标准 marshal。
- `7825b04` 上游判死删除 zen toolFilter request-shrinker（429 真因是按 egress IP 计费 tokens ~90-110k/6h，无 per-request 体积帽；2026-11-07 吸收时的体积论动机被上游实测推翻）。本地跟随删除全链：ZenToolFilterConfig 字段/默认值/面板 payload 行与 patch 段/i18n 死键 10 个/JS 填充与提交段/zen_bridge 别名/zen_toolfilter.go+test。**NBSP 描述整形与 shrinker 正交**（靶面是措辞指纹非体积），摘出留存为 `internal/zen/zen_toolshape.go`（函数零改动，注释更新指向），zen_nbsp_shape_test.go 原有不受影响。
- 冲突 4 文件：admin_html.go（modify/delete，保持本地删除——面板已在 internal/panel/）、admin_zen.go（3 块：payload 保留本地代理池形态仅去 toolFilter 行、浅拷贝语义保留、toolFilter patch 段删）、zen.go（7 块）、zen_toolfilter_test.go（rename/delete 随上游删）。
- 丢弃：上游 admin 侧 failover/sessionRotateMinutes 死控件不采纳（与 2026-11-12 同判，§8）。
- 验证：go build/vet 全绿；全量 test（含两个 vendor 子 module）-count=1 无失败；`go test -race ./internal/app/` 通过。

### 2026-11-21 — 主线复核（无更新，停滞确认）+ 副线 opencode2api 评估（2 提交，零吸纳+2 取证）

- fork cline-proxy main 仍 `4f12cd2`，与 2026-11-12 合并基线一致——主线自该日起零提交，用户「主线更新停滞」判断成立；本线后续以副线 opencode2api 为主观察面。
- **2026-11-23 复核**：主线仍 `4f12cd2`；副线 opencode2api HEAD 仍 `6575c623`（= 2026-11-21 推进后的基线），零新提交，本次未涉及。
- **opencode2api**（`jasonxu114514/opencode2api` 副线）：基线 `e2b2a7c2`（2026-11-17）→ `6575c623`（2026-11-20），2 提交逐条评估：
  - `8f691a0d` 隔离客户端提示环境（#190，405 行新文件 client_environment.go）——**零吸纳留档（上游行为取证）**：opencode2api 此前给合成 env 块填宿主机假设（os.Getwd/runtime.GOOS/gitRepo=是），本次全部改 "unknown"、只信客户端显式声明。方向与本仓 zen 最小 marker 形态一致：本仓从不伪造 platform/git/workspace，directory 值经 2026-10-26 消融证明不校验（fake value → 200），gateway cwd 保留现状合理；按请求隔离本仓已有（EnsureZenEnvMarkerChat 显式拷贝防污染）。
  - `6575c623` 客户端工具描述 ASCII 空格→NBSP（#188）——**零吸纳留档（上游行为取证）**：免费层闸还会按**客户端工具描述的字面措辞**匹配（继 95575c5f 的名称字面前缀之后第二类指纹面）；opencode2api 用 NBSP 破坏匹配且不累积（重复整形幂等），参数描述与追加的官方工具保持原样。本仓 zen 是透传真实客户端工具（官方客户端措辞本被免费层接受），zen_toolfilter 是丢弃/截断不是改写——无第三方措辞面，若未来给 zen 加工具改写必须避开字面措辞匹配。
  - **副线基线推进：`e2b2a7c2` → `6575c623`（2026-11-20）。**
- **同日补充（用户报「opencode 会拉黑部分反代给的第三方工具，导致账号失效」+ 要求测试账号实测，评估结论由零吸纳转为吸纳）**：issue #188 正文给出确切闸语义——免费层按客户端工具**顶层描述**做字面子串匹配（大小写不敏感，已知触发串=DeepSeek Harness 的 read/edit/skill 描述措辞），改名无效、参数描述不查、纯请求级不封 key。**本仓 afree 网关实测复现**（测试账号，DSH read 触发串）：对照 200 → NBSP 200 → 触发串 429 `FreeUsageLimitError`；且该 429 伪装成日额度耗尽（Retry-After≈14h 指向日重置），本仓按额度信号 park key，**一次触发请求沿 failover 链烧掉 4 把 key**（park 30m）——「账号失效」的落地形态。对策落地：对齐上游 #188，`internal/zen` 出站客户端工具顶层描述**恒 NBSP 整形**（`zenShapeClientToolDescriptionsChat/Flat`，参数描述/schema/工具名/gate 工具不碰，幂等，防污染纪律同工具过滤；不设开关——闸改 NBSP 感知前开关属死配置）。重建后同一触发请求 200、零 park、attempt=1，端到端闭环；回归测试 `zen_nbsp_shape_test.go`。历史勘误：2026-11-07 的 429「体积定性」存在第二混淆因子——体积裁剪（丢工具）同时移除了触发描述，两理论同观测兼容。
- **同日三次——作者近月更新（论坛帖 v1.3→v1.5.1 全量，用户提供）通读后的机制勘误与逐条评估**：
  - **勘误**：本日首评「本仓 zen 透传真实客户端工具（官方客户端措辞本被免费层接受）……无第三方措辞面」的判断**错误**。作者近月更新证实免费层对代理流量做**身份指纹检测**，多触发点：①**Claude Code 工具名**（作者点名：携带 ReportFindings/ScheduleWakeup 的代理会话被 429，上游以改名不透明摘要规避）；②**改名方案自适应封禁**（opencode2api 自己的 clint_ 前缀走红即被上游拒绝，#182 改 mcp_ 命名空间——本仓 2026-11-19 取证的「clint_ 闸」真身即此）；③**工具顶层描述字面措辞**（#188，触发串不在官方 opencode 工具集内，属已知第三方客户端话术）。**配额本身充足**（wintter 实测单日烧 100e token）。由此，2026-11-07 的「429=体积」定性为**误判**：issue #188 的同体积对照（PTC 单工具 vs DSH 全工具，body 相当，200 vs 429）直接否定体积论；ping（无工具=无指纹）成功、IDE（带工具=有指纹）429 才是真因；丢工具/截断有效是因**去指纹**，体积只是伴随效应。`zen_toolfilter.go` 头部注释已同步勘误。
  - **近月更新逐条评估**（结论：实质吸纳仅 #188，已落地）：WARP 出口池（WireGuard/gVisor/IPv6 /64 轮换）——本仓出口=订阅池+exitpool 形态不同，弃；429 持续换出口不冷 key——上游配额按出口 IP /64 计、本仓按 key 计，语义刻意不同，弃；官方 system prompt 注入（含 skill 列表，v1/2.x 双措辞）——本仓客户端自带真实 prompt，最小 marker 已消融验证，弃；v2 2.1.x 形态对齐（max_completion_tokens=32000/键序/HTML escaping）——本仓现有成功流量证明非闸点，弃；ses_ 时间戳锚定近 30 天窗——本仓 per-call 新铸当前时间天然在窗，弃；重启换会话 ID 逃生——本仓 per-call 新铸形态更强，弃；探针/Playground 身份分离——本仓 Test 端点独立语义已有，弃；重试保留上游错误原文——本仓 429 透传已带上游原文（实测日志可见），弃；Responses 相邻 assistant 成组——wb 主线 PR #252/#272 已吸收、zen 无入站重放形态，弃；prompt_environment/#190——本仓最小 marker+cwd 真值无宿主假设，弃。
  - **名称面在案风险（不吸纳改名）**：本仓透传工具名，ZCode 系 Claude Code 核心名（Read/Bash/Edit…）现有流量未触发；上游改名方案是 whack-a-mole（clint_ 被拒→mcp_ 在用）且破坏透明代理语义。触发时按二分法定位（逐个剔除工具→锁名/描述），不提前造轮子。
- **同日四次——名称面自动止血（方案一）+ 工具改名机制（方案二一期）落地**（用户拍板：自动止血+留证；改名做成网关设置项、自己的前缀暴露面小）：
  - **方案一（指纹闸自愈，恒开）**：`CallZenAPI`/`CallZenResponsesAPI` 的 daily-exhausted 分支新增自愈——429 FreeUsageLimitError + 该 key 当日记账 ≤100 tok（`zenFingerprintSuspectTokens`，覆盖测试消耗 10 的场景）→ 判疑似指纹闸（按请求内容命中，换 key 无用），**不 park 该 key**，同 key 去客户端工具重试一次（tools 只留 gate、tool_choice=none，跨 410 重建存活）；成功即自愈（日志附工具名清单供二分），仍耗尽才按真额度停放。回归测试 `zen_fingerprint_test.go`：自愈分支（两次往返/strip 后 body/不 park）+ 对照分支（超阈值 key 直接 park 不重试）。
  - **方案二一期（工具改名，网关设置项，默认关）**：`internal/toolrename` 新包——确定性假名 `Prefix+SHA256(原名)前12位`；请求侧结构化改写（chat 形态 tools/历史 tool_calls/tool_choice；responses 形态 flat tools/input function_call），复制纪律同 env-marker；响应侧 `restoreWriter` **字节级还原**（带引号匹配假名 token 全网唯一、跨 Write 边界 pending 衔接、协议无关一份实现）。接线：chat 端点 zen/cline/freepi/other 四分支（zen 在域包出站 body 处改写——toolfilter 真名匹配不受影响；其余三平台入口改写 params）；responses 端点同四分支（responsesToChat 已收敛 chat 形态）；anthropic 端点同（anthropicToOpenAI 后）。gwconfig `toolRename` 段（enabled/prefix/platforms，前缀校验：字母开头≤16、禁 clint_/mcp_/oc_/zen_/freepi_/trae_/wbcn_/wbgb_/other_）；面板网关设置页新增「工具改名」块（开关+前缀+四平台勾选，trae/wb 二期不暴露勾选=死配置判据）；`/admin/api/config` GET/POST 接线。E2E：zen 改名开启后带工具请求，上游收假名、客户端收真名 `probe_echo`（args 完整 roundtrip 实证）。E2E 佐证：Claude Code 工具名（ReportFindings）单工具未触发名称闸——名称面现状安全，机制为在案保险。
  - 容器镜像 test-20261121-1900 含两方案。
- **同日五次——二期接线 + 版式/顺序统一**（用户拍板：别名下拉补 FreePI 不补 Other；/v1/models 段序一并改）：
  - **二期接线**：trae（chat 入口分支两行）与 wb（chat 两分支 re-marshal/responses/anthropic 三方言）全接入。关键确认：wb anthropic 方言 marshal 的是**转换后 openAIReq**（wb_dialects.go），入口改写即覆盖——无需 anthropic 形态改写器，比预估小。E2E 双过：wb（wbcn:glm-5.3-flash）与 trae（tacn:glm-5.3-flash）带工具请求，上游收假名、客户端收真名 probe_echo（args 完整）。工具改名菜单补 trae/workbuddy 勾选（死配置判据解除）。名称面防线自此六平台全覆盖。
  - **工具改名配置简化（用户定）**：去「（反指纹）」标题后缀；**启用开关删除**——勾选平台数>0 即开启（ToolRenameConfig 收敛为 {prefix, platforms}，Active() 派生）；「前缀」→「改写前缀」；label 样式对齐自定义别名（行容器换 form-row）；说明文本一句话口径。
  - **排除规则下拉固定高度（用户报：最后一行下拉巨大）**：根因=prMenuPlace 的 above 用 secTop 计算，section 顶滚出视口后为负值导致 avail 放大到上千像素。修法=视口上沿钳制（max(0,secTop)）+ 统一 280px 封顶（视口不足取实际可用）——所有规则下拉同高内部滚动，实测末行展开 top=34/bottom=314 完整落在视口内。
  - **平台展示顺序统一（用户定：Cline→FreePI→OpenCode→TraeWork→WorkBuddy→Other）**：侧栏导航/tab 拼装、仪表盘概览+统计卡、代理池全局策略走池开关卡、排除规则卡片（REORDER_PLATFORMS）、批量封禁下拉（BLACKLIST_PLATFORM_LABEL）、自定义别名平台下拉（补 FreePI）、/v1/models 聚合段序（freepi 前插、wb 后移）。逻辑面（分发链 if-else、registry 注册序）不随之重排。
  - **2026-11-22 补漏（用户报：排除规则保存 400 invalid platform kind: freepi）**：前端 REORDER_KINDS 补了 freepi（本条目引入），后端 kind 白名单 `zen.ProxyRuleKinds` 没同步——含 freepi 的规则整表保存必 400。补白名单 + TestProxyRuleKinds 断言。教训：前端 kind/平台枚举扩平台时必须同步 zen.ProxyRuleKinds 白名单（漏配 = 会撒谎的控件）。
  - 容器镜像 test-20261121-2010；验证：build/vet 全量全绿、三 module 测试+race 全绿、审计清零、浏览器截图核对。
- **同日六次——排除/封禁/改名三处下拉「点一个候选就收起」回归修复（用户报）**：根因=ppBulkPick/stageToolRename/stagePlatformBan 的 innerHTML 重渲染会把被点候选移出文档，click 冒泡到文档级关闭器时 `menu.contains(游离节点)` 恒 false → 误判「点在外面」收起菜单。修法=三个关闭器统一加游离判定（`!target.isConnected` 视作菜单内部交互）。浏览器实测：批量追加框点两个候选菜单保持+chips 增长、封禁平台下拉同验。pr-menu（规则卡菜单）的 mousedown 关闭器先于重建放行，无此隐患。
- **CI Vet job 五连红根因修复（38abe6e 起全红，用户报「工作流失败」）**：上游 5b40d46 新增的 `panel/login_proxy_test.go` 两处 `t.Cleanup` **重建裸 client 而非还原原值**（`loginHTTP = &http.Client{Timeout: 30s}` 无显式 Transport）——shuffle 下任何 LoginProxy 测试跑完后 loginHTTP 永久变成裸 client，`TestLoginHTTPDisablesH2`（断言显式 *http.Transport）排在后面即炸。本地非 shuffle 全量测试过了、CI shuffled 挂——顺序依赖类缺陷的排查口径：**vendor 测试改动后必须本地 shuffle 复跑**。修法=捕获原值还原（doJSON 两测试的既有正确模式），登记 vendor 脚本 PRESERVE；shuffle 8 连全绿。最后绿=a80ba98，首红=d448732（wb 同步 5e61f34 被 d448732 连推取消未单独跑 CI，故首红直接落在 aoci 提交上）。

### 2026-11-19 — 主线复核（无更新）+ 副线 opencode2api 评估（5 提交，零吸纳+1 取证）

- fork cline-proxy main 仍 `4f12cd2`，与 2026-11-12 合并基线一致，无新提交；OpenCode 与 Cline 两线本次均未涉及合并（Cline 节同日复核记录同此结论）。
- **opencode2api**（`jasonxu114514/opencode2api` 副线）：基线 `b296a61`（2026-11-05）→ `e2b2a7c2`（2026-11-17），5 提交逐条评估：
  - `95575c5f` 免费层拒收工具名里的 "clint_" 字面前缀（同形 body 换前缀 429→200 实证）——**零吸纳留档（上游行为取证）**：zen 免费层闸会按字面前缀做指纹匹配，未来若给 zen 加工具改名/标记前缀必须避开可旋转的字面标记（上游连 README 都不再印该值）；本仓 zen_toolfilter 是丢弃不是重命名，当前无此形态（grep 无 clint_/rename 形态）。
  - `14faec76` 免费层重试加固+客户端兼容（title 分类提前/Responses 相邻 assistant 项保持成组）——相邻项保持主题 wb 主线 PR #252/#272 已对齐（本轮已吸收），zen 无 responses 入站重放形态，零吸纳。
  - `159d7fdf` 浏览器设备 OAuth 订阅登录（opencode2api 自有形态，本仓 zen 走 key 池）——不适用。
  - `0d05fe93` 批量代理管理+opt-in 匿名访问（管理面形态）——不适用。
  - `e2b2a7c2` 网关杂项加固+文档——零吸纳。
  - **副线基线推进：`b296a61` → `e2b2a7c2`（2026-11-17）**。

### 2026-11-14 — 主线复核（无更新）

- fork cline-proxy main 仍 `4f12cd2`，与 2026-11-12 合并基线一致，无新提交；OpenCode 与 Cline 两线本次均未涉及合并。

### 2026-11-12 — 2c737c2 → 4f12cd2（4 提交全 zen 侧：per-key org id + UA 2.2.7 + tool_choice 省略）

- merge commit `7f0e64a`（merge 方式）：基线 `2c737c2 → 4f12cd2`（上游 `foxy1402/cline-proxy` main），冲突 6 文件（`admin_html.go`/`cline_stream_e2e_test.go`/`zen.go`/`zen_learn_confirm_test.go`/`zen_session.go`/`kit/ident.go`）。
- **吸收**：
  - `85a17bf`/`a10986c`/`4f12cd2` 每 key 解析 `x-opencode-org-id`（新文件 `zen_key_org.go` + 测试）：从 `console/api/orgs` 发现，发现不到则**省略该头**（错值会被 403「Workspace access denied」，比不发更糟）；单 key 且发现失败时可用面板 `ocOrgID` 作 `config-fallback`（面板黄色标识）。
  - `82abe7f` UA 升到 `opencode/latest/2.2.7/cli`（桌面端捆绑运行时；Bun 版本与 2.1.4 相同，TLS 指纹不受影响）。
  - `82abe7f` 有工具未指定 tool_choice 时**省略该字段**（官方客户端 2.2.7 抓包证实 chat 路径不发，缺省即 auto；之前网关补 `auto` 是多余字段）；`function_call` 语义等价透传。
  - 新增 `zen_client_parity_test.go`/`zen_key_org_test.go`。
- **本地适配**：
  - 新文件 import 前缀 `cline-go-proxy` → `afree-proxy`。
  - 上游 `zenEgress(key)` 本仓已重构为 `boundExitFor(key)`（含显式绑定→自动钉定→走池/直连+冷却判定），org 查询复用同一条出口解析链。
  - `admin_html.go` 面板在现有列结构中插入 Org 列（per-key 显示 discovered/config-fallback），保留本地代理绑定/Pool 路由/i18n 定制；**不吸收**上游 inert 的 `ocSessionRotate` 死控件（本仓 2026-10-27 起为 per-call 会话，AGENTS.md §8 禁止死配置）。
  - 旧 UA 2.1.4 硬编码断言同步到 2.2.7（`cline_stream_e2e_test.go`）。
- **验证**：`go build ./... && go vet ./... && go test ./... -count=1 && go test -race ./internal/app/` 全绿。

### 2026-11-08 — c6b3c45 → a8fe356（2 提交：tool filter 吸收；system prompt 换位随上游回退）

- merge commit `7fb9f12`（merge 方式）：基线 `c6b3c45 → a8fe356`（上游 `foxy1402/cline-proxy` main），冲突 3 文件（`zen.go`/`admin_zen.go`/`admin_html.go`）。
- **吸收**：`a8fe356` zen 客户端工具过滤（新增 `zen_toolfilter.go`，默认关闭：按 `denyPrefixes`/`denyNames` 丢弃客户端工具，可选截断 `maxDescription`；12 个网关必需工具不进过滤。背景：ZCode 单请求 137KB 中 112KB（82%）是 76 个工具定义，免费日额度吸收不了——这是体积问题不是内容问题）；`SessionRotateMinutes`（粘性会话本地轮换周期，默认 120，0 = 不轮换）。面板「请求体裁剪」与模型列表 section 合并保留（见 admin_html.go 冲突解决）。工具过滤器的 `toolFilter` 字段进 payload 与 patch 结构（面板可编辑，与浅拷贝口径兼容）。
- **随上游回退**：`7dd0afe` 撤回 `c6b3c45` 的 system prompt relocation。`SystemRelocation` 字段、面板开关、`zenSystemRelocationEnabled` 与 `zen_env_marker_*` 测试随回退移除；`40d98f9`-era 的 `systemRelocation` 落盘键仍由浅拷贝兜底，不再读写生效（字段已删，存量配置里的旧键由 `normalize` 忽略）。
- **本地定制保留**：`KeyBindings`/`KeyRoutingEnabled` 仍在 `zen-config.json`；代理池与隔离规则仍在 `proxy-config.json`（上游 `Proxies`/`ProxyStrategy` 段实际落 `kv` 旧字段，未回写）；`handleZenConfigUpdate` 仍用 `next := *cur` 浅拷贝（上游逐字段枚举的构造在冲突点被拒绝吸收——浅拷贝保证今后加字段不漏，是 2026-10-29 立的铁律）；面板 `zenConfigPayload` 契约不变（代理池字段从 `pool` 段拼入，不在 zen 段）。
- **验证**：`go build ./... && go vet ./... && go test ./... -count=1 && go test -race ./internal/app/` 全绿。

<!-- 2026-11-09 复核：同区间 c6b3c45→a8fe356 曾误记两节（标题相同），已合并为上节；保留此注释防重复追加。Trae 新前缀横注：自 2026-11-07（09589a0/1acf099/bd04118）起对外前缀改为 tacn/tagb，本文件此前 Trae 历史条目的 trae:/solo: 前缀按当时现状记录，不另改写。 -->

### 2026-11-07 — a41f1756 → c6b3c45（3 提交全 zen 侧；429 诊断体系部分吸收）

- merge `4bdfc13`，冲突 5 文件：zen.go（SystemRelocation 字段+本地函数块双保留）、admin_html/admin_zen（上游 UI 采纳——PinProxy 下拉复活本仓守卫代码、Relocate 新开关；config 大版式为准补 systemRelocation 键与 patch 应用）、proxy.go（capture 调用点采纳去 tracker、callZenAPI 三返回值以 `_` 接 rateLimited）、zen_park_test（strconv 写法）。
- 吸收：①系统提示词换位（c6b3c45，relocateZenSystemPrompt，SystemRelocation 面板开关默认开——对齐官方 CLI 形态）；②opt-in 429 请求抓包（07d36c2，zen_capture.go——诊断 IDE 形 429 的请求落盘，正对我们正在经历的 429 排查需求）。
- **丢弃（带理由）**：f80f9b7 stats 体系改动（真实计费 tokens UpstreamPromptTokens/CachedTokens+日志行）——落点 `internal/app/stats.go`/`zen_usage_test.go` 在本仓 6db3a21 有判据删除（面板统计已改 request-stats），tracker 仅 proxy.go 冲突块引用，保持删除。**概念留档**：其「入站估算与真实计费差一个量级（gate 工具 schema 12 工具≈12.8k token）」的洞察对排查"一次请求打爆日额度"仍有价值——日后若在 requests.jsonl 加 token 字段可参考其 applyZenUsage 形态。

### 2026-11-06 — zen 免费层「几乎无法使用」根因调查（上游策略关停，非本仓缺陷，代码零改动）

用户报告 OpenCode（zen）当期几乎无法使用，要求查 `yetone/magpie` 项目与 `issues?q=opencode` 找修复。调查结论：**上游 OpenCode 于 11 月初收紧免费层策略，第三方（含本仓与 magpie 生态）免费模型全面 FreeUsageLimitError，无代码修复空间**；本仓止损机制经核查健全，未改动。

- **佐证链**：
  - magpie（30k stars，本地 AI 网关，同样接 OpenCode zen）issue **#5398**（2026-11-05，Open，无回应）：「opencode zen 可以直接使用，付费模型可以正常用，免费模型都不能用」——与本仓现象同期同形态。
  - magpie 源码（`internal/gateway/opencode_go_free_test.go`，2026-11 初新增）揭示上游端点已分化：付费 **OpenCode Go 走 `opencode.ai/zen/go/v1`**（订阅制），免费层由 OpenCode 官方以 **`Bearer public` 公共鉴权**代问（「OpenCode Zen provider, which needs no key」）——上游在把免费权益与官方客户端/OpenCode Go 订阅绑定。
  - 本仓生产 11-05 全天：zen 654 请求仅 1 条 200；429 两种形态（`FreeUsageLimitError` 逐 key 撞墙 + 「free daily quota exhausted on all 20 key(s)」快速拒）。但 **20:38:47 key#9 成功 200**——per-key 免费额度仍独立存在，是额度被大砍而非全废。
- **三组对照实测（2026-11-06，iStore 生产出口与本机）**：`Bearer public` 鉴权被上游接受（返回 FreeUsageLimitError 而非 401）但①生产在用出口、②zen 从未用过的空闲出口（EUserv）、③本机住宅宽带直连——**三者全部 429 FreeUsageLimitError**。排除「按 IP 额度」「出口 IP 信誉」「鉴权形态」假说；结合 magpie 用户（OAuth 插件形态）同样全挂，判定为**上游对官方客户端之外的一切形态关停/严限免费层**。
- **本仓机制核查（无缺口，不改）**：park 退避（30m→翻倍→6h 上限，Retry-After 撒谎史 2026-10-30 在案故不直接采信）、全 park 快速拒（ttfb <1s 的 429 占 204/283，全 park 样本 174ms）、逐 key 撞墙窗口（>5s 的 74 条集中在 park 铺满前）均按设计工作。免费层既有工程（zenCallIdentity 现铸/CLI v2 指纹/egress 钉定）不是被拒原因——本机住宅 IP 直连同指纹同拒。
- **修复路径（代码外）**：① 订阅 OpenCode Go 后可接 `/zen/go/v1` 端点（未订阅前不接——死配置判据）；② 等上游策略回摆（探针机制自动恢复，无需操作）；③ 下游 hermes 渠道映射已在按可用性把 afree/glm、afree/mimo 等切到 trae:/wbcn: 镜像（hermes 侧自动，用户自理领域）。
  - **「加 key 扩容」路线已被用户实测否定（2026-11-06 用户确认 + 日志实证）**：key#16-20 是用户 11-05 新注册账号的 key，11-05 当天首次真实调用即 FreeUsageLimitError（key#16/#17/#20 共 21 条 429）——**上游对新账号免费额度为零**。key#9 的成功是老 key 的政策收紧前残存量，不是「per-key 额度可扩」的证据。上游免费层对 API key 形态（无论账号新旧）整体关闭。
  - 次生观察：key#18 出现 632 秒 EOF 挂起（zen chat 路径无响应头看门狗，cline 有 `clineHeaderWatchdog` 而 zen 侧无；`withSyncTimeout` 只包目录同步）——出口挂起时请求可悬 10 分钟占住并发信号量。上游恢复真实流量前不痛，列为低优先级加固项（与 cline 看门狗同款语义）。
- 副产：确证 `opencode-ai` npm 包与 magpie 的 OpenCode Go preset 形态，留档备查（`.tmp/magpie/` 分析材料）。

### 2026-11-07 — 主线 merge c6b3c45（见上）+ 副线 opencode2api 复核（无更新）

- 副线 `jasonxu114514/opencode2api` main 仍为 `b296a61`（2026-11-05 后无新提交），评估结论沿用 2026-11-05（零吸纳）。

### 2026-11-05 — 主线复核（无更新）+ 副线 jasonxu114514/opencode2api 评估（零吸纳）

- **主线**：`foxy1402/cline-proxy` main 仍为 `a41f1756`（= 2026-10-31 基线；注意本次 `git fetch` 后 `FETCH_HEAD` 再次被覆写成本仓 HEAD，按铁律 3 改用 GitHub API `ls-remote` 口径核实），无新提交。
- **副线**：`jasonxu114514/opencode2api`（第三方 OpenCode 转 API 项目，与 afree 的 zen 官方 inference API 透传**架构不同**）近期 5 提交（2026-10-29 ~ 11-05）逐条评估：
  - `#166 restore official tool names and drop ghost calls`：其 free-tier 形身向上游 body 注入官方工具集（shell/grep/glob…），模型回叫官方名而客户端未声明 → 「No such tool available」。修复=响应侧把官方名解析回客户端声明的工具 + 请求历史清洗幽灵 tool_call + 流式拆名挂起。**不吸纳**：该问题根因是它自有的 body 注入形态，afree 各平台均为官方 API 透传、无 body 注入，问题不存在；且 afree 的 cline 侧已有 `enforceToolChoiceNone`、zen 侧有 tool_choice 分流（2026-10-27 a41f1756 吸收）覆盖各自语义。
  - `#170 per-key proxy binding with fail-closed routing`：**不吸纳**——afree 已有等价且更强的体系（`PROXY_ISOLATION` + `KeyBindings` 主备绑定 + `pinProxyPerKey` egress 钉定 + `DISABLE_DIRECT` fail-closed，2026-10-27 起），语义重复。
  - `#171 passive availability tracking and opt-in probes`：**不吸纳**——afree 已有代理健康表被动在线率/握手统计（纯被动不探活，2026-10-26 用户定）+ 各平台 Test 探测。
  - `#167 pin a Playground request to one relay`、webui 主题/分页/折叠芯片：其自有 webui/relay 架构的运维功能，afree 面板是自有单文件形态，**不适用**。
  - `#153 probe the OpenCode origin instead of cloudflare.com`：探测目标语义，afree 代理测试目标本就可配置（2026-11-03 测速目标输入框），**不适用**。
- 结论：副线本轮**零吸纳**，仅记录备查。副线与主线的冲突裁决（用户标注「以测试为准」）本轮未触发——两条线本次都没有产生需要合并进主线的代码。

### 2026-10-27 — a99d94b → 571f9b9

- 上游：foxy1402/cline-proxy（与 Cline 同一上游仓库），合并方式 `git merge --no-ff`
- 上次同步 merge：`ff56cef`（第二父 = 基线 `a99d94b`）
- 本次目标：`571f9b9` — zen: decode compressed upstream bodies, fix env-marker edge cases（区间内唯一上游提交）
- 平台归属：**本次改动全部落在 zen/OpenCode 侧，未触碰 Cline 侧任何文件**（`git diff --name-only f9a0e13 3d73dd1 | grep -i cline` 为空）。唯一共享路径核过：`kit.ReadBody` 被 `internal/cline/auth.go:65,134` 调用，本次给它加了防御性解码；但 `cline/auth.go` 不设 `Accept-Encoding`，`net/http` 已自动解压并删除编码头，`DecodeResponse` 见无编码头直接放行 → Cline 侧实际行为不变。
- 涉及文件（13）：`internal/app/{zen.go, zen_session.go, admin_zen.go, admin_html.go, config.go, toolmerge_test.go, zen_decode_test.go, zen_env_marker_array_test.go, zen_key_test.go}`、`internal/kit/http.go`、`go.mod`、`docker-compose.yml`、`README.md`
- 吸收：
  - `kit.DecodeResponse`：gzip/deflate/br/zstd 解码并清掉 `Content-Encoding`/`Content-Length`，未知编码 fail-open；zen 两条路径（普通 `zen.go:2320` + 流式 `zen.go:2603`）响应到达后立即调用。原因：Accept-Encoding 显式对齐 CLI 指纹后 net/http 不再自动解压，大响应体会以压缩字节直送 JSON/SSE 解析器。
  - `zenContentText` 归一化 string / parts 数组 / 单 part 三种 content 形态；marker 注入改为先深拷贝消息与 parts 再追加，不再就地改写客户端 params；数组内容追加 text part 而非新增 message。
  - `tool_choice` 分流（`zen.go:1231`）：无客户端 tools → `none`；有 tools 无偏好 → `auto`；显式偏好 → 透传。Cline 侧的 `enforceToolChoiceNone`（`proxy.go:1082`）是本地既有逻辑，本次未改。
  - `ZEN_ORG_ID` → `x-opencode-org-id` 面板侧补齐：`ocOrgID` 输入（OpenCode 区块）、配置 GET 的 `orgID`、patch 结构体 `OrgID *string`、`applyPatch` 显式保留 `OrgID`（全量替换语义）、compose、README 表格。空值不发该头（原始 API key 不含组织信息）。
  - 测试：新增 `internal/app/zen_decode_test.go`、`internal/app/zen_env_marker_array_test.go`；`zen_key_test.go`、`toolmerge_test.go` 断言随上游更新。
- 丢弃：
  - `startZenSessionRotator` / `SessionRotateMinutes` / 面板 `ocSessionRotate`：上游判定为 inert（a99d94b 起每次 API 调用新铸会话），本地早已删除，不回填。
  - 上游 failover 面板字段（`ocFailover*`）：本地以代理隔离 + egress 钉定 + 备用代理开关实现等价能力。
  - 上游 README / docker-compose 英文示例段与 `ZEN_KEYS` 条目：Go 源码不读取 `ZEN_KEYS`（HEAD 与工作区 grep 均空），文档以本地中文面板化为准。
- 本地定制（逐项确认保留）：`PROXY_ISOLATION`/`proxyIsolationEnvLocked`、`backupProxyEnabled`、`proxyExclusions`、`proxyBindCaps`、`pinProxyPerKey`、`zenEgressSnapshot`、持续性 403 闸门（`zenSessionRefreshedRecently`）、Workbuddy / Trae 分区。
- 顺手修正：`zen_decode_test.go` 的 import 由 `cline-go-proxy/internal/kit` 改为 `afree-proxy/internal/kit`（上游 module 名残留，会让 `go vet ./...` 失败）。
- 验证：`go build ./...` 通过；`go vet ./...` 通过；`go test ./internal/app/ -run 'Zen|Session|OrgID|Egress|Decode|Gate' -count=1` → ok。
- 生产：镜像 `afree-proxy:prod-20261027-35` 重建 `afree` 容器（`--restart always`、`D:/DockerApp/afree:/app/data`、`-p 3457:3457`），env 全量哈希与旧容器一致（`9eb6f4999012f044`，未丢凭据），状态 healthy；`GET /`→302 登录页、`GET /v1/models`→200；镜像内验证 `ocOrgID` 3 处、`ocSessionRotate` 0 处。
- **2026-10-28 核对**：`foxy1402/cline-proxy` main 仍为 `571f9b9`，无新提交，本次未涉及本线上游同步。

### 2026-10-31 — 修复:面板保存清空 zen 运行态历史段（数据遗失事故）

- **现象**:用户报告 OpenCode 历史数据遗失——`zen-config.json` 的 `cool`（冷却表）/`keyTokens`（token 记账）段消失,面板「今日/累计 token」清零。
- **根因**(链条三层放大):
  1. `handleZenConfigUpdate`(admin_zen.go:132)构造 `next` 时**逐字段枚举拷贝,漏掉 `Cool`/`KeyTokens`**(以及 2026-10-30 新增的 `FailoverCount`/`FailoverMinutes`);
  2. `setZenConfig` 的回填语义是「冷却/记账表**以配置为准**」(注释明示管理导入=忠实还原)——next 里这两段为 nil,于是**包级运行态 `zenKeyCool`/`zenKeyTokens` 被清零**;
  3. 任何后续 `saveZenConfig`(`saveKeyEdits` 的 /opencode/keys/proxy、token 记账落盘等)从包级快照回写——**空表固化落盘**。
- **触发面**:面板「保存排除代理规则」(`/opencode/config/update`,patch 含 proxyExclusions/proxyBindCaps)是最高频入口;「凭据代理重排/一键代理」(`/opencode/keys/proxy`)本身安全,但在 1 之后执行会把丢失固化。10-31 02:26 iStore 面板触发,02:31 rsync `-Deploy` 把坏配置倒灌本机并重启容器(本机 StartedAt 02:31:10 实证)。**同型事故第三次**:2026-10-29 KeyRoutingEnabled、2026-10-29 Cool(审计修复 saveZenConfig 回写,但 next 漏拷未修)、2026-10-31 本次——逐字段枚举是结构性缺陷。
- **修复**:next 改为 `next := *cur` 浅拷贝起步、按 patch 覆盖(`reconcileZenKeyRouting`/`setZenConfig` 调用点改传址)——今后 zenConfigData 新增任何字段都不可能再从这里漏。回归测试 `TestZenConfigUpdateKeepsRuntimeSections`:面板保存后运行态冷却/记账/绑定与磁盘三段全部保留;**反向验证**(回退旧代码跑同一测试)确认测试真能抓住该 bug。
- **数据后果与恢复**:丢失的 cool(20 分钟封顶的短时状态,自愈)与 keyTokens(记账,无法找回,从零重计)不可恢复——rsync 备份目录与 iStore 侧均无丢失前版本;`modelAliases`/`endpoints` 在 iStore 本为空(无学习事件,`omitempty`),非丢失。iStore 生产侧同样中招(02:26 写入),待用户下次部署 GHCR 新镜像后自愈;本机运行态已随修复后的镜像恢复记账能力。
- **其他平台排查**(同型「全量替换+逐字段重建」模式):`amd.go:250`/`openrouter.go:226,435`/`tokenharbor.go:198` 的 next **均已拷 KeyTokens/Cool**(写得晚、字段已存在);`otherCloneConfig` 深拷含运行时表;`traeCloneConfig` 显式拷 Cool(trae 无 keyTokens);WorkBuddy 配置与运行态分文件;cline 账号编辑走单账号端点。**唯一漏的就是 zen**——已修。
- fork 上游线核对:`foxy1402/cline-proxy` main 仍为 `b8a1be0`,无新提交,本次无 fork 侧吸收。
- 本机测试环境更新(同日):镜像 `afree-proxy:test-20261031-0302` 构建,compose 换 tag 起 `afree` 容器——`Up (healthy)`、`/health` 200(activeAccounts=19),旧镜像按 7 个窗口清理。
- **移植后实测（真账号，2026-11-04 凌晨）**：克隆 `trae2api-xcool` 的便携快照（trae-cn-2745955326105609）文件级迁入 `data/trae2api/accounts/` 即入池；签到真实成功（+200 积分 5176→5276）、Test 额度连通 1403ms、**E2E chat 经绑定 EUserv 出口真实回复**（`trae:Doubao-Seed-Code` 0.06x，credit_cost 与目录倍率同源，[req] 日志账号列接通），代理健康 EUserv 25/25 全成功——出口钉定/模型名透传/引擎真实调用全链路实证。
- **实测抓出并修复两个桥接缺陷**：①`trae2apiAccountStates` 持 traeRoutingMu 调 Pool().List()——List→Status→healthyLocked→RoutingAllowed 钩子重入 routing 锁自死锁（有账号后必现，/v1/models 与后台 Pool.Save 全堵死）；修复=先锁内取快照再查池，锁序回归测试 `TestTrae2apiBridgeLockOrder`（-race 并发三路径）。②config/update 漏了网关域校验（OAuth-only 域 api.trae.cn 作网关必失败——旧引擎 normalize 判据未随迁）；补 `trae2apiValidateGateway` + 测试。③routing 显示口径修正：AccountStates 用 traeRoutingGet（查表缺失=启用）而非 map 零值，面板显示与实际路由判定一致。
- **换线后全平台三轮实测（2026-11-04 凌晨~上午）**：①trae 全场景 69 例（参考另一会话 trae2api-diag 的 turn2 四形态/误伤防护/三模型复现种子）+复测 +CN 域干净终扫 18/18——另一会话对上游的 textcall 兜底+4001 空片段修复经 afree 网关实证无回归；`max_tokens=1` 上游稳定 3003（引擎边界，忠实透传）。②全平台 65 目标扫描+newapi 全链路 3/3——实测抓出并修复两处桥接缺口：`/v1/models` 域级可路由过滤（vendored 四域渠道恒全建，0 账号域此前照透、调用全撞 no_account；铁律：列出来的必须调得通）、openrouter/zen 永久错误模型级自动拉黑（cline 有 404/计费双哨兵、在先，OR 404 下线×2+403 agentic×2+400 decisions 端点×1、zen RegionError×2 此前零接线；判据对照铁证：key 级 403 绝不拉黑）。端到端：撞 404 模型即摘除目录、正常模型零误伤（`0a584b6`+`178a3f5`)。
- 验证:`go build ./...`、`go vet ./...` 全绿;`go test ./... -count=1` 28 包全绿(含新回归测试);`CGO_ENABLED=1 go test -race ./internal/app/` ok。

### 2026-10-31 — b8a1be0 → a41f1756

- 上游：foxy1402/cline-proxy（与 Cline 同一上游仓库），合并方式 `git merge --no-ff --no-commit a41f1756`
- 上次同步：`227d302` 前的基线 `b8a1be0`（2026-10-30 同步）
- 本次目标：`a41f1756` — 区间 1 提交：`zen: park day-exhausted keys instead of retrying every 20 minutes`
- 平台归属：**OpenCode 线**（`git diff b8a1be0 a41f1756 --name-only`：TODO.md、admin_html.go、admin_zen.go、zen.go、zen_fanout_test.go、zen_park_test.go，全部 zen 侧；Cline 零吸收）
- 吸收项（带原因）：
  - **zen key 日额度耗尽停放（park）机制**：429 按 `zenDailyExhausted`（body=FreeUsageLimitError + RA 指向 00:00 UTC ±30min + 非 FreeTierError）分流——瞬时节流仍走 20min 冷却，日额度耗尽改停放（30min 起步指数退避至 6h 封顶，停放期内零上游请求，到期只放一个探针）。解决"日配额用完的 key 每 20 分钟被重试一次、白停一整天"的问题。
  - `parkZenKey`/`zenDailyExhausted`/`anyZenKeyParked`/`zenAllParkedUntil`/`zenParkProbeCount`/`zenKeyParked` 等函数与 chat/responses 两路径的 attempt-0 全池停放拦截、200 成功解除停放、面板 parked 状态显示（admin_zen.go status API 的 parked/parkedUntil/parkProbes/parkReason 字段自动合并）。
- 本地定制保留清单（冲突解决原则"本地框架 + 吸收 park 语义"）：
  - `pickZenKey` 保留本地三轮候选 + 调度策略框架（fill/random/round_robin、blocked/routingOff/noEgress 过滤、UNABLE_FORCE 兜底门控），parked 过滤并入 buildCandidates；上游 `eligible`/`bound`（egress 绑定快照）不并入——本地 `noEgress` 覆盖同语义。
  - `recordZenKeyTokens`（上游名 markZenKeySuccess）保留本地 zenKeyTokens 记账 + 吸收 200 解除停放 `delete(zenKeyPark, key)`；上游 `zenKeyUsage` 成功计数不并入（本地由 zenKeyTokens 替代）。
  - `admin_html.go` key 表行渲染保留本地 egCombo/routing/拖拽整段，parked 状态吸收进 stCell 判定链（优先于冷却，新词条 `Quota parked`→额度停放）。
  - 上游第三轮"直通停放中的 key"的形态不吸收——调用方 `zenAllParkedUntil` 在 attempt 0 先行拦截报错，直通到不了且违反"停放期内零请求"语义（上游注释宣称的调用方检查实际不存在，属未完成意图）。
  - TODO.md 保持本仓删除（modify/delete 冲突取删除侧）。
- 测试本地适配（上游 3 处时间炸弹/字段差异 + 1 处渗漏）：
  - `zen_park_test.go` 写死 `Retry-After: 80378`（上游提交时刻的午夜倒计时，非该时段运行必挂）→ 改运行时 `retryAfterToMidnight()` 动态值。
  - `cfg.Enabled`/`cfg.Proxies` 引用删（本地 zenConfigData 无这两个字段，zen 启停由可路由性闸判定）。
  - `markZenKeySuccess` 调用改本地 `recordZenKeyTokens`（带 tokens 参数）。
  - `setZenModelForTest` 三处裸调补 `savedModels` cleanup（上游渗漏 bug，模板 zen_key_test.go:56-61）——不补则 zen_prefix/zen_route 三测试全量挂。
- 验证：build/vet 绿；`go test ./... -count=1` 全绿；`go test -race ./internal/app/` 绿。
- 生产：未同步，等用户「同步」指令。

### 2026-10-30 — 571f9b9 → b8a1be0

- 上游：foxy1402/cline-proxy（与 Cline 同一上游仓库），合并方式 `git merge --no-ff`
- 上次同步 merge：`e60437c` 线上的基线 `571f9b9`（2026-10-27 同步）
- 本次目标：`b8a1be0` — 区间 4 提交，**全部落在 zen/OpenCode 侧**（`git diff 571f9b9 b8a1be0` 无 Cline 侧文件；`proxy.go` 的改动集中在 `handleZenChat`/`handleZenAnthropic` 等 zen 函数）
- 平台归属：**OpenCode 线**，Cline 零吸收（Cline 节已登记）
- merge commit：`7849181`，冲突 5 文件（README.md/admin_html.go/egress_test.go/proxy.go/zen.go）+ TODO.md modify/delete
- 吸收：
  - `a31d5bb4` base path 修复：`zenAPIBase` 更正为 `https://opencode.ai/inference/openai/v1`（CLI 2.1.4 抓包实证；旧 `/inference/v1` 少 `/openai` 段，来自 2026-10-15 一次过时观测）；新增 `zenStaleBase` 存量迁移（只迁移恰等于旧默认值的配置）；`fetchZenRegistry` 增返回 `providerAPI`（opencode provider 的 api 字段），`applyZenRegistryBase` 每次目录同步按官方目录自愈基地址——只改「项目默认值」，面板手填的不动；拒绝任何非 `https://opencode.ai/inference/...` 的目录值（防篡改目录把带 Authorization 的请求引去别处）
  - `2870f747` 429 fan-out 预算：`max429KeySwitches=4`——换 key 是请求内唯一不可逆操作，不设上限时一个大请求 4 秒冷却整池（2026-10-30 上游实测 5 key/4s）；实际生效值与 retries 取小，日志 `key-switch budget exhausted` 标记停止点
  - `0e216a09` 冷却封顶：`zenRateLimitCooldown=20min`——上游 `Retry-After` 是「距下一个 00:00 UTC」的倒计时而非真实恢复时间（实测 RA=20h46m 而 18 分钟后同 key 恢复 200），按 RA 冷藏会让多 key 池白停一整天；短 RA 与缺头 1 分钟回落不变
  - `2870f747` 压缩阈值：`defaultCompactBuffer` 20000→80000——旧值对「客户端上限 128k < 模型阈值 168k」场景压缩永不触发（那次 429 的直接成因）；`legacyCompactBuffer=20000` 只在恰等于旧值时迁移
  - `b8a1be0` 429 快速失败：429 不推进 `markZenFail`（限流不是降级，注释随上游并入）；无可轮转 key 时跳过 30s 睡眠立即交还 429（上游实测单 key 池 101s→0.01s）；`zenClientErrorStatus` 把上游 429 透传给客户端（回 502 会让 IDE 判定网关坏），聚合/解析类错误保持 502
  - 面板：`ocBaseURL` placeholder、`ocCompactBuffer` 缺省 80000、`loadOcConfig`/`saveOcConfig` 缺省值同步
  - 测试：新增 `zen_baseurl_test.go`（4 用例）、`zen_body_wire_test.go`（include_usage 强制/纯 usage 帧过滤）、`zen_fanout_test.go`（11 用例，覆盖预算/封顶/快速失败/轮转）；`zen_catalog_seed_test.go` 适配新签名
- 本地适配（上游架构差异，全部人工逐项核对）：
  - `proxy.go` 整体取本地形态（本地是缓冲流架构且 2026-10 重构时已删上游的 `zenStatsTracker` 统计体系/`stats.go`），再手工摘入 6 处 `zenClientErrorStatus` 429 透传（chat/responses/anthropic 三路径 + 缓冲流 attempt 分支；cline 等平台错误非 `zenHTTPError` 仍回 502）
  - 上游 `include_usage` 强制注入保留在 `buildZenBody`（zen.go，本地同函数）；纯 usage 帧过滤移植到本地 `replaySSE`（新增 `clientWantsStreamUsage`/`isUsageOnlyChunk`，`keepUsageOnly=false` 时回放层吞帧——与上游直通路径 `handleStreamResponseUsage` 语义等价，缓冲架构下过滤点后移）
  - `markZenSuccess`/`markZenFail`/`zenFailedNow` 组按上游并入（`zen_fanout_test.go` 依赖），`zenConfigData` 补 `FailoverCount`/`FailoverMinutes` 字段；但本地 `routeModel` 的 zen→cline 降级门 2026-10 前已删除，**不恢复**——新并入的 failover 状态机当前仅测试可达，`markZenFail` 的「cline 池为空直接忽略」分支本地有 `poolStatusSnapshot` 支撑
  - `admin_zen.go`/面板无上游新字段需要接线（`failoverActive` 未摘，无调用方）
  - README 冲突按「文档以本地中文为准」处理：删除自动合并混入的上游英文块（本地 2026-10 重构已删该节），上游新增 4 个行为点的中文摘录见下方「文档同步」
  - `TODO.md` modify/delete 取删除（本地不维护上游 TODO）
  - `egress_test.go` 取本地（新文件名 `zen-config.json`、无 `enabled` 字段——死代码清理后的本地形态，上游测试改回旧值是上游侧回退，不跟）
- 测试适配（上游测试自带缺陷，速查文档 §3 既知模式）：
  - `zen_fanout_test.go` 删 `Enabled`/`Proxies`/`Failover` 赋值（本地结构体无此字段）；补 5 处 `setZenModelForTest` 裸调的 `savedModels` 恢复——上游裸调不恢复模型表，全量跑时 `TestZen429StillRotatesToHealthyKey` 毒化后 `zen_prefix_test.go` 三个解析测试全挂（本次实测复现，二分定位到最小毒化集）
  - `TestPickZenKeyStillReturnsWhenAllCooled` 显式 `UNABLE_FORCE=1`：上游断言「整池冷却仍轮转」，本地 2026-10-25 定的语义是全冷却兜底由开关门控，开开关后语义一致
  - `zen_body_wire_test.go` 的 usage 帧测试改走本地 `replaySSE` 路径（上游 `handleStreamResponseUsage` 本地不存在）；`zenKeyUsage` 清理块改 `zenKeyTokens`（本地记账变量名）
- 文档同步：README 的 zen 行为段落以代码为准补记——`zenClientErrorStatus` 429 透传、20 分钟冷却封顶、fan-out 预算 4、压缩 buffer 80000 与存量迁移、base path 目录自愈（上游 README 的「capped at 24h」说法与其最终代码矛盾，**未采纳**，以 `zenRateLimitCooldown=20min` 为准）
- 验证：`go build ./...`、`go vet ./...` 全绿；`go test ./... -count=1` 27 包 ok，唯一失败为既知项（`TestChatStreamPassthrough` 既有 flaky；`TestInstallReplacesRestartsAndRecovers` Windows fork/exec 既有缺陷，单跑 PASS 且不 import 本次改动）；`-race` 当日因本机无 C 编译器跳过，**同日补装 winlibs gcc 后全仓 28 包 -race 全绿**（见下条补录）
- 生产：未同步，等用户「同步」指令（见 PROJECT.md 部署节）。

## FreePI

### 2026-12-26 — 上游核对（b2c0d169 零新增，零动作）

- pingmike2/freepi-magpie-plugin HEAD 仍 b2c0d169（ls-remote 实测），零新增，CLIENT_VERSION 不推进，本次未涉及上游同步。

### 2026-12-25 — 上游核对（b2c0d169 零新增，零动作）

- pingmike2/freepi-magpie-plugin HEAD 仍 b2c0d169（ls-remote 实测，与 2026-12-24 基线一致），零新增；本仓 CLIENT_VERSION 维持 0.6.35 不变。


### 2026-12-24 — 上游核对（b2c0d169 零新增，零动作）

- pingmike2/freepi-magpie-plugin HEAD 仍 b2c0d169（ls-remote 实测，与 2026-12-23 基线一致），零新增；本仓 CLIENT_VERSION 维持 0.6.35 不变。


### 2026-12-23 — 625a6898 → b2c0d169（2 提交；CLI 0.6.44 逐模型窗口表 + x-ad-context:none + session 黑名单 426 恢复；单点移植）

- 范围：pingmike2/freepi-magpie-plugin `625a6898 → b2c0d169`（af903eef + b2c0d169 共 2 提交，index.mjs +157/-64、package.json 版本行；插件版本 0.3.34→0.3.39，pinnedVersion 未 bump 仍 0.6.35）。
- **逐模型窗口改采 CLI 厂商表（移植 af903eef）**：`internal/freepi/models.go` 的 `modelWindow` 改三级 lookup——contextByModel 27 键厂商表（CLI 0.6.44 CONTEXT_WINDOWS，savant-1.4=3400000、deepseek-v4.1-flash/particle/glm-5.3-flash 等 850000、solar-mini-4=445000、gpt-oss-20b/qwen4-35b=131072、qwen3.7-flash=185000、astra 系=195000、ultrafast/600tps/abliterated=200000、ling-3.0 系/qwen3.5-darkbloom=262144、gemma 族=65536、solar-pro-4=32000）→ 归一查（剥 vendor/ 前缀末段后裸名/小写两查）→ deepseek-v4.1-flash/deepseek-v4-flash 前缀形回落主档 → 未收录回落 modelContextLimit 450000→262144（插件 LIMIT.context，未知模型不再猜高）。fetched 目录、静态兜底、旧落盘目录归一三处共用 modelWindow 单一事实源不变；solar-pro-4 输出仍 8192。依据取舍：此前 450K 默认与 savant 1M 为 relay filler 探针估值（探针停得早），厂商表为权威且 deepseek 850K 有 50 万 token 实测 200 背书（插件提交原文）；与 2026-12-14 移植 625a6898 的判断口径一致（跟随插件声明表推进）。
- **x-ad-context: none（移植 b2c0d169）**：chat 出站统一打 `x-ad-context: none`（CLI AD_CONTEXT_OPT_OUT 值，relay 按 caller 像广告面才 append 推广尾注；插件在 loader 首发 + 三道闸门重试四站点全打）。本仓四站点同收口于 sendChat 一处（client.go sendChat 头段），首发与闸门重试全覆盖；promo.go 的出口剥离保留兜底（采样注入概率性，见 promo.go 头注）。回归：TestSendChatClientIdentityHeaders 补 x-ad-context 断言。
- **session 黑名单 426 恢复（移植 af903eef，本仓等价形态）**：插件侧 persistent sessionId 被 relay 拉黑后恒 426（新 uuid 同 body 200），修复是先校准版本再 resetSessionId 换新 id 重试。本仓 attemptWithGates 每 key 尝试本就铸新 session/turn（uuid4×2），无跨请求持久 session 需重置——等价恢复落地为：426 时无条件 TrySync 校准 + 铸新 session/turn + 同步强打曝光对后重试一次（upgraded 一次性闩不变）；弃旧口径「校准没抬版本就不重试」（该口径会把 session 拉黑形态漏成死 key 返错）。与插件语义差异记录在案：插件换的是持久 lease id（落盘），本仓换的是本次 attempt 的一次性 id 集合。
- 不吸收：插件 withHeaders/redirect-manual 与 chat.headers hook（magpie 宿主 fetch 包装面，本仓直发 Go http 无对应面；x-client-version 头本仓 sendChat 已恒带）；package.json 插件版本行（本仓无插件托管面）。
- CLIENT_VERSION 维持 0.6.35：与插件 pinnedVersion 同值未 bump（CLI 0.6.44 仅为窗口表来源版本，非本仓指纹版本）；版本闸自校准（CalibrateClientVersion 高水位）口径不变，服务端若再抬 min 由 /client-version 校准覆盖。
- 验证：go test ./internal/freepi/ 全绿（新增 TestModelWindowCLITable 覆盖厂商表/归一/前缀回落/未收录回落/solar 输出）；GOALL build/vet/test 全量随轮复跑；三审计脚本 0 缺口。

### 2026-12-20 — 上游核对（625a6898 零新增，零动作）

- pingmike2/freepi-magpie-plugin HEAD 仍 625a6898（CLIENT_VERSION 0.6.35），与基线一致，零新增（ls-remote 实测）。

### 2026-12-19 — 上游核对（625a6898 零新增，零动作）

- pingmike2/freepi-magpie-plugin HEAD 仍 625a6898（CLIENT_VERSION 0.6.35），与基线一致，零新增（ls-remote 实测）。

### 2026-12-18 — 上游核对（625a6898 零新增，零动作）

- pingmike2/freepi-magpie-plugin HEAD 仍 625a6898（CLIENT_VERSION 0.6.35），与基线一致，零新增（ls-remote 实测）。

### 2026-12-17 — 上游核对（625a6898 零新增，零动作）

- 上游 pingmike2/freepi-magpie-plugin HEAD 仍 625a6898（2026-12-14 同步基线，经代理 ls-remote 直查确认），零新提交；CLIENT_VERSION 仍 0.6.35，本次未涉及。


### 2026-12-16 — 上游核对（625a6898 零新增，零动作）

- 上游 `pingmike2/freepi-magpie-plugin` HEAD 仍 `625a6898`（2026-12-14 同步基线，经代理 `ls-remote` 直查确认），零新提交；`CLIENT_VERSION` 仍 `0.6.35`，本次未涉及。

### 2026-12-14 — 参考插件 `625a6898` 移植：逐模型上下文窗口实测表（450K 默认 + savant/gemma 例外）

- 范围：`858bddca → 625a6898` 共 1 提交（`feat: declare a real context window per model instead of one flat number`，`index.mjs` +20/-3、`package.json` 版本行）。`CLIENT_VERSION` 无 bump（仍 0.6.35），本仓无需版本推进。
- **逐模型窗口（移植）**：`internal/freepi/models.go` 的 `modelWindow` 由「统一 420000 + solar-pro-4 例外」改为插件同款实测表——默认 `modelContextLimit` 420000→450000（插件实测：其余模型 379446-380805 accepted at 420K target → 450K ceiling）；例外：`savant-1.4`=1000000（813016 accepted、700K+ 仍 fine）、`gemma-4-uncensored`/`uncensored-1.2`=65536（59253 accepted、200K→413）、`solar-pro-4`=32000/8192 不变。依据为插件 2026-12-14 以 filler 压测到 relay 413 `context_too_long` 的逐模型探针（最高 200 值），非猜测；本仓声明此前已采信插件 420K 实测口径（2026-12-12），同源跟进。fetched 目录、静态兜底、旧落盘目录归一三处共用 `modelWindow` 单一事实源，不变。
- **验证**：`go test ./internal/freepi/ -count=1` 绿（`TestKnownModelsSortedAndStaticFallback` 覆盖新窗口）；GOALL 全量随本轮收尾复跑。

### 2026-12-12（续）— 参考插件 `858bddca` 移植：版本自校准 + 思考兜底 + 420K 声明 + 广告节流（用户拍板逐项）

- 范围：`954750cf → 858bddca` 共 5 提交（版本自校准 `5d1431483`、模型 ID 修复 `d387c492c`/`accfb6ba4`、逐模型 reasoning `1799080e1`、420K 声明 `858bddca5b`）。前条「零吸纳」结论当日经用户复核推翻，本节为落地记录（前条原文保留）。
- **① 版本自校准（移植）**：`FetchModels` 顺带解析 `/client-version` 的 `min/latest` 喂 `CalibrateClientVersion`（只升不降的 atomic 高水位）；`EffectiveClientVersion()` 改为面板覆盖、包级默认、服务端高水位三者取大；`attemptWithGates` 遇 426 时 `TrySync` 校准一次、高水位抬升才用新版本重试一次（防死循环由 `upgraded` 一次性闩收口）。未照搬插件的 12 小时定时器：本仓目录刷新器每 5 分钟已在拉同一端点。
- **③ 逐模型 reasoning（改形态：网关兜底）**：上游按模型声明 `reasoning`/`variants`；本仓对外目录是统一 7 字段口径无此维度，改为网关侧兜底——两张实测名单进 `internal/freepi/client.go`（不思考 6 个、可调档 2 个，2026-12-11 一词 prompt 采样结论）；`BuildBody` 对思考模型把 `max_tokens` 缺失/过小抬到 4096 下限（防思考吃光额度空回复），`reasoning_effort` 只对可调档模型下发为 `reasoning.effort`，其余不下发。对外目录口径不变。
- **② 420K 声明（移植）**：`Model` 补 `Output` 字段；fetched 目录与静态兜底统一填 `420000/32768`（仅 solar-pro-4 例外 32000/8192，依据为插件引用的 2026-12-12 live relay 实测）；`freepiModelList` 出口补出 `context`/`output`（`normalizeModelEntry` 已认此二键，对外不再是 null）；旧落盘目录经 `normModelWindow` 在展示与变更判定两处归一。声明值未经本仓独立复测，依据为上游实测记录（relay 不在 200K 截断、248K 针找回正确）。
- **⑤ 广告预热节流（同批移植）**：`attemptWithGates` 预热改非阻塞触发（`go maybeWarmAds`）+ 按 key 60 秒节流（`adsLastAt`/`adsInFlight` 双 map + 锁，窗口只在打完后记、403 路径同步强打并记窗口）；消除每请求前 0.6–1.5 秒阻塞面（插件同款实测）。
- **④ 模型 ID 修复（不移植，已免疫）**：入口 `freepi:` 前缀已在网关剥离、出站写裸 ID（`BuildBody`），未知模型 `ResolveModel` 直接拒绝不回落默认，目录逐条构造无模板 `api.id` 串味——上游两根因在本仓均不存在，仅记原则：未知模型 ID 绝不回落默认模型。
- **验证**：新增 `TestCalibrateClientVersion`、`TestBuildBodyThinkingFloor` 两例回归；GOALL build/vet 全绿、`go test $GOALL -count=1` 无新增失败、`go test -race ./internal/freepi/` 绿；三审计脚本 0 缺口。

### 2026-12-12 — 上游核对（954750cf → 858bddca，共 5 提交逻辑增量，本仓零吸纳）

- 上游 `pingmike2/freepi-magpie-plugin`：`954750cf` → `858bddca`（5 提交，`index.mjs` +289/-52，`package.json` 仅版本行）。逐项评估：
  - 版本自校准（`5d1431483`）：从 `/client-version` 读 `min/latest` 自动跟版（加载时 + 每 12h + 遇 426）。本仓沿用「包级默认常量 + 面板覆盖取较大者」口径（`EffectiveClientVersion`），不引入运行时自动跟版（会让指纹随服务端静默漂移，且本仓无插件宿主生命周期面）；零吸纳留档。
  - 模型 ID 修复（`d387c492c` 剥 `freepi/` 前缀、`accfb6ba4` 每模型自有 api id）：插件宿主（magpie）命名形态，本仓网关直接以裸模型 ID 出站（`BuildBody` 写 `body["model"]`），问题域不存在；零吸纳。
  - 逐模型 reasoning 声明（`1799080e1`）+ CLI 420K 上下文声明（`858bddca5b`，实测 relay 不在 200K 截断）：本仓静态目录为 128000 上下文 + 16384 输出。此为上游插件的模型能力声明面（喂给宿主客户端的目录元数据），本仓目录以服务端 `/client-version` 真值与倍率为准，改声明值需实测各模型真实窗口（当前目录声明保守，不直接跟随插件声明放大）；零吸纳留档，待真机扩窗实测再议。
- 本仓 `ClientVersion` 仍 `0.6.35`，与参考插件导入基线（`954750cf`）一致；本节仅记评估结论，基线推进至 `858bddca`（下次增量从此之后看）。
- **丢弃项**：以上全部（理由见上）。**验证**：本轮零代码改动；`git diff` 核对仅台账落盘。

### 2026-12-11 — 2264b415（0.6.34）→ 954750cf（0.6.35）（纯版本推进）

- 上游 `pingmike2/freepi-magpie-plugin`：`2264b415` → `954750cf`，区间 1 提交，`index.mjs`/`package.json` 各仅版本一行（**无逻辑变更**）。
- 吸收：`internal/freepi/config.go` 的 `ClientVersion` 0.6.34 → 0.6.35（注释同步）。本仓有效版本口径不变：面板覆盖与包级默认取较大者。

### 2026-12-10 — 上游核对（freepi 0.6.34 已同步；OpenCode 零新增）

- freepi-magpie-plugin（`pingmike2/freepi-magpie-plugin`）：本地克隆 HEAD 仍 `2264b415`（0.6.34，2026-12-09 二次同步基线），零新提交；`ClientVersion` 已是 0.6.34，本次无动作。
- OpenCode 主线（`foxy1402/cline-proxy`）：仍 `ecee2d04`，零新提交，详见 Cline 节。

### 2026-12-09（二次）— e4116153（0.6.33）→ 2264b415（0.6.34）（纯版本推进）+ 客户端版本取最大

- 上游 `pingmike2/freepi-magpie-plugin`：`e4116153` → `2264b415`，`index.mjs` diff 仅 `CLIENT_VERSION` 0.6.33→0.6.34（**无逻辑变更**）。
- 吸收：`internal/freepi/config.go` 的 `ClientVersion` 0.6.33 → 0.6.34（注释同步）。
- 本地行为变更（同日用户定，非上游）：`EffectiveClientVersion()` 由「覆盖值优先」改为**覆盖值与包级默认常量取较大者**——覆盖值一旦落盘，上游同步推进默认常量后旧覆盖值不再压住新默认值（防「面板忘改导致仍发旧版指纹」）。面板在「覆盖值低于默认值」时显示生效值 pill 与提示；`compareVersion` 逐段数值比较，非 x.y.z 形态按 0 处理（面板保存入口已有形状闸）。
- 验证：`go test ./internal/freepi -count=1` 通过（`TestEffectiveClientVersion` 新增旧覆盖值/畸形覆盖两例）；全量 GOALL 绿。

### 2026-12-09（补）— 账号轮换根因修复：续轮绝不换 key；拒绝文案识别兼容新品牌拼写

- 根因：续轮粘住的 key 长冷却（>5m）时旧逻辑迁移换 key；上游把「同会话换 Bearer」
  判账号共享，返回 HTTP 200 + 拒绝正文，客户端把拒绝句当正常回答、会话中途中断。
- 修复：**已绑定线程绝不换 key**——续轮遇冷却保持绑定并返回可重试 429
  （Retry-After=剩余冷却，HTTPError.Status=429），key 解冻后同线程自动续上；
  首轮（无 assistant 轮）仍允许解绑重抽。删除迁移触发与迁移成功/拒绝分支，
  保留回滚原语供网关处理历史迟到拒绝（无迁移链时 no-op）。
- 拒绝文案识别：上游改版为 `Freepi`（原 `free-pi`）并追加 `use one account per
  person.`；`reject.go` 归一 `free-pi`/`free pi` 与弯撇号后匹配，仍要求两句同时命中。
- 防漏出：freepi 流式强制走缓冲（`handleStreamBufferedGeneric(..., true)`），保证
  200+正文拒绝在写客户端前被 `guardFreepiRejectionSSE` 改成 502；真流式不再可能把
  拒绝句当正常回答。
- 测试：迁移相关两例改写为「续轮冷却→429+绑定保持+零上游调用」；新增新拼写识别用例。
- 验证：freepi/gateway/app 单测全绿；本机镜像构建与冒烟通过。

### 2026-12-09 — b3f0ed24（0.6.30）→ e4116153（0.6.33）（3 提交，纯版本推进）

- 上游 `pingmike2/freepi-magpie-plugin`：`b3f0ed24` → `e4116153`，3 提交。`compare` 逐文件核过：`index.mjs` 仅 `CLIENT_VERSION` 0.6.30→0.6.33，`package.json` 版本 0.3.23→0.3.26，**无逻辑变更**。
- 吸收：`internal/freepi/config.go` 的 `ClientVersion` 0.6.30 → 0.6.33（注释同步），对齐参考插件当前版本、防服务端最低版本闸抬底；面板 `clientVersion` 覆盖机制不受影响。
- 丢弃项：无。
- 验证：随本轮全量 GOALL build/vet/test（含 -race）全绿。

### 2026-12-07 — 上游核对（b3f0ed24 = 0.6.30，与本仓 CLIENT_VERSION 一致，零动作）

- FreePI（`pingmike2/freepi-magpie-plugin` 移植参考线）：上游最新 `b3f0ed24`（0.6.30，2026-12-02）——本仓 `internal/freepi/config.go` ClientVersion 已是 0.6.30（0.6.29/0.6.30 均纯版本 bump），零动作。


### 2026-12-03 — bddad619（0.6.28）→ b3f0ed24（0.6.30）（2 提交，纯版本推进）

- 上游 `pingmike2/freepi-magpie-plugin` 两个提交均**纯版本 bump**（`index.mjs`/`package.json` 各 1 行：0.6.29、0.6.30），patch 核实无逻辑变更。
- 吸收：`ClientVersion` 0.6.28 → 0.6.30（`internal/freepi/config.go`），注释同步改口——对齐参考插件当前版本，防服务端最低版本闸抬底（面板 `clientVersion` 覆盖机制不受影响）。
- 验证：随本轮全量验证（三 module build/vet/test + race）全绿。

### 2026-11-30 — 上游协议取证（生产只读诊断）：/me 的 `lane` 字段与额度耗尽的三种形态（零代码改动）

- 生产（iStore afree）只读探针：7 把 key 逐一 `/me`（带 `x-client-version: 0.6.28`）+ 真实 chat 实测。确认 `/me` 除 `remaining_usd_today`/`cap_usd_today` 外还返回 `lane`：5 把 `remaining=4000` = `standard`；key#3（servxd）0/4000 = **fallback**；key#7（ziyousvs）0/4000 = **wait**。
- 三种形态语义（实测）：`standard` 正常；`fallback` 日额度耗尽后**仍照常服务**（key#3 实测 deepseek-v4.1-flash 200 真实补全）；`wait` 才被拒（key#7 实测 429 `daily_cap`，retry_after≈55838s，clears_at 次日 00:00Z）。
- 本仓缺口（面板层，非路由缺陷）：`internal/freepi/client.go` 的 `Me()` 只解析 `remaining_credits_today`/`allowance_credits`/`refill_at`，**未解析 `lane`** → 面板把「可服务但透支」与「今日封顶」都显示成 0/4000，用户无法从面板区分，这是「额度用尽却仍能正常调用」的解释缺口。
- 零代码改动（本次只要求诊断）。若日后要在面板消除歧义，最小改动=把 `lane` 落 `KeyUsage` 并在凭据行显示三态；**不建议**按 lane 调选号权重（会改变现网路由行为，且现权重「剩余额度，未知/0 → 1」已保证耗尽 key 只在全池冷却时兜底）。

### 2026-11-28 — 复核（零新提交）

- pingmike2/freepi-magpie-plugin HEAD 仍为 `bddad619`（0.6.28，2026-11-25），无新提交，本次未涉及；ClientVersion 面板覆盖本地特性不受影响。


### 2026-11-27 本地特性 — ClientVersion 面板覆盖（版本推进解耦）

- **动机**：上游版本推进频繁（0.6.25→0.6.28 四天三 bump）且服务端有最低版本闸——生产容器旧镜像被 426 `upgrade_required` 全拒（当日实测），每次 bump 都要走同步/评估/部署全流程，冗余。
- **机制**：freepi-config.json 新增 `clientVersion` 字段（空=回落包级默认常量，默认仍随参考插件同步推进）；`Config.EffectiveClientVersion()` 面板值优先；client.go 每请求读当前快照——面板热改即下一次请求生效，无需重启。面板 FreePI configuration 区加输入框（placeholder 提示默认值），保存入口前后端双层校验 x.y.z 形状（坏指纹 400 不落盘），清空=恢复默认。
- **不做**：环境变量覆盖（用户定：仅面板）；自动拉上游版本（引网络依赖）。
- **验证**：TestEffectiveClientVersion 单测 + build/vet/test/race 全绿 + JS 语法 node --check 通过。

### 2026-11-27 — 46dd875a（0.6.26）→ bddad619（0.6.28）（2 提交，吸收版本推进）

上游 2 提交均纯版本 bump（08c69cc → 0.6.27、bddad61 → 0.6.28；package.json 0.3.19→0.3.21），patch 核实无逻辑变更。本仓 `internal/freepi/config.go` ClientVersion bump 至 0.6.28（注释指纹同步）。`go build ./internal/freepi/` + `go test ./internal/freepi/ -count=1` 绿。

### 2026-11-23 — 23c8dbff（0.6.25）→ 46dd875a（0.6.26）（1 提交，吸收版本推进）

- 基线→HEAD 区间 1 提交为**纯版本 bump**（index.mjs 单行 + package.json 单行，无逻辑变化）。
- **吸收**：`ClientVersion` 0.6.25 → 0.6.26（`internal/freepi/config.go`），注释同步改口——对齐参考插件当前版本，防服务端最低版本闸抬底（插件自身恒发其当前版本，0.6.26 已在生产链路验证，抬版本无副作用）。
- 验证：随本次同步收尾统一验证（主 module 全量 + race 全绿）。

**2026-11-21 立线**：`pingmike2/freepi-magpie-plugin`（freepi.ai 的 magpie/OpenCode provider 插件，单文件 index.mjs JavaScript，约 37KB）。本仓 `internal/freepi/` 是其 **Go 移植参考线**（非 vendor 非 merge，形态同 zen key 池四件套）——上游插件是参考实现，本仓按移植时点对齐其协议逻辑（三道闸门/广告曝光对/头族/版本指纹），后续同步方式=看上游增量、按本仓形态单点吸纳，本节记基线。freepi.ai 服务端有最低版本闸（上游 `9c72b0de` 提交语义），CLIENT_VERSION 随参考插件推进。

### 2026-11-21 — 接线：d123d82b（0.6.23）→ 23c8dbff（0.6.25）→ HEAD（2 提交，吸收版本推进）

- 接入基线确认：`internal/freepi` 移植实现对应 CLIENT_VERSION 0.6.23（`d123d82b`，2026-11-18）——闸门逻辑（广告曝光对/turn id 共享/0.6.19 会话级 ads gate）已在移植时点对齐（client.go 注释锚点）。
- 基线→HEAD 区间 2 提交均为**纯版本 bump**（index.mjs 单行 + package.json 单行，无逻辑变化）：`017ee467` 0.6.24、`23c8dbff` 0.6.25。
- **吸收**：`ClientVersion` 0.6.23 → 0.6.25（`internal/freepi/config.go`）——对齐参考插件当前版本，防服务端最低版本闸抬底；插件自身恒发其当前版本（0.6.25 已在生产链路验证），抬版本无副作用。注释同步改口（0.6.23→0.6.25 + 版本随参考插件推进的口径）。
- 台账/文档同步：本节建立；PROJECT.md §3 上游线表与 sync-upstream skill 增补 FreePI 线。
- 验证：`go build ./...` 全绿；全量测试见本日 WorkBuddy 节验证段。

### 2026-11-21 — 本地特性：面板 GitHub 设备码加号通道（非上游同步，吸纳 index.mjs authorize 流程）

- 背景：上游插件两条授权路径（GitHub 设备码应用内全自动 / 手动铸造粘贴），本仓此前只有粘贴路径，设备码流程依赖仓外 PowerShell 脚本（scripts/mint_freepi_token.ps1/cmd，同日落地：JSON body 走临时文件绕 PS5.1 内联引号被 CRT 吞引号坑；Ctrl+C 经 TreatControlCAsInput 免疫，finally 恢复+清缓冲；窗口 cmd /k 仅手动关闭）。
- **吸纳**：authorize 流程移植进面板——`internal/freepi/device.go`（DeviceStart/DevicePoll：device→consent(v4)→轮询；**实测 consent 是 /auth/token 前置**，缺失返 consent_required，DevicePoll 内补打一次再试；轮询语义对齐 plugin：pending/403/429/5xx/网络抖动继续等，其余 4xx 判死；deviceFlowBase 白盒测试注入点）+ app 两端点 `/admin/api/freepi/device/start|poll`（出口走全局口径与 freepiExitFn 未绑定分支同语义——走池开关/DISABLE_DIRECT/手动冷却 fail-closed；start 5xx 重试×3；poll 出 token 就地入池：CleanToken/ValidateJWT+去重+ReconcileRouting 新 key 默认禁路由+/me 取 handle 作昵称+credits 快照）+ 添加凭据弹窗「GitHub 设备码登录」区块（前端 JS 轮询驱动、10 连错停、弹窗关闭即停）。
- 验证：go build/vet 全绿、主模块全量测试过（app 39s）；i18n/反向/endpoint 三审计清零（141 路由 0 FAIL）；node --check tailHTML 过；device_test httptest 覆盖 start→consent_required 补打→pending→done 与 4xx 判死。

### 2026-11-21 — 本地特性：额度列/权重列与额度趋平加权调度（用户定「尽可能让额度持平」）

- 额度来源（/me 快照）：FreePI 日额度注册即得，老号 15,000/天、每有效邀请 +5,000，UTC 零点统一重置；本仓经 Test/刷新余额拉 /me（免费）落痕迹表展示。
- key 表 8→10 列：额度从 Status 内嵌小字拆为独立列（剩余/总额，refill+handle 进悬浮），新增权重列（=剩余额度，未知按 1；占比小字同源 weightShare）。
- **调度加权**：PickKey 默认 round_robin 路径改额度加权随机（effectiveWeightLocked，权重=剩余额度；fill 粘首选/random 均匀随机保留）——消耗按余额比例摊、额度趋平；轮转游标 keyIdx 随之拆除（加权随机无游标语义）。零余额 key 保留权重 1 防全池零余额锁死，上游 0 额度自会拒绝并走冷却路径。
- **权重优化端点** /admin/api/freepi/weights/optimize（142 路由）：串行刷新启用 key 余额（freepiRefreshEnabledCredits 与刷新额度端点共用）→ 返回额度/权重/占比计划，弹窗展示。与 wb share optimize 差异：wb 有快过期批次需 FEFO+cron+手动占比表，freepi 日额度统一重置——按余额加权即最优，无需 cron 与手动占比。
- 验证：go build/vet 全绿、主模块全量测试过（含 TestPickKeyCreditWeighted：10000:1 权重 200 次抽样 ≥180 断言）；i18n/endpoint 审计清零；node --check tailHTML 过。
- **同日收敛（用户拍板）**：权重优化按钮/计划弹窗/端点删除——刷新部分与「刷新额度」同函数（freepiRefreshEnabledCredits）、计划信息表内额度/权重列已展示，属死配置判据冗余；补 startFreepiCreditsRefresher 后台周期 /me 刷新（30 分钟 + 启动抖动错峰，免费只读量极小，与目录 refresher 同口径不判 ONLY_ROUTER）保鲜权重数据源——日常消耗不更新快照，陈旧权重会让差异化额度（邀请加成号）趋平退化。调度加权与表内额度/权重列不受影响。
- **同日微调**：权重列只展示占比%（权重本体=剩余额度，数值与额度列重复，用户定冗余）；实测口径补充——新号日额度 6,000（15,000 为 established 老号档），老新号混池时权重天然按余额比例分流。
- **同日再调（用户定）**：凭据列表下方新增 FreePI 配置区——「权重优化」开关 + 自动权重优化间隔（分钟，=后台 /me 保鲜周期，热改下一周期生效，<=0 回落 30）。关闭=网关全局账号轮转策略**原路径原地生效**（加权分支前置 early-return，round_robin 游标仅为关闭路径服务，不为全局策略额外编码——用户明确要求）；开启=额度加权随机（缺省开启）。

## 副线（opencode2api / Trae2api-cn 吸收评估）+ magpie 参考线

### 2026-12-26 — 副线复核（opencode2api 零新增；magpie 262 提交零吸纳，基线推进至 4aa7852b）

- opencode2api（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（ls-remote 实测），零新增（详见 OpenCode 节）。
- magpie（yetone/magpie，纯参考）：基线 6e5827f1（2026-12-25）→ 4aa7852b（2026-12-26，compare ahead_by=262，本地克隆 git log 262 条全量取回）。逐条标题扫读 + 平台关键词全消息命中 22 条（多为 frozen 等子串误命中），平台相邻仅 2 条，零吸纳：ba1603f2c（Windows 上 OpenCode 桌面数据库被替换后重读）是 magpie 桌面会话读取面，本仓 OpenCode 走 zen 网关转发、无桌面数据库消费面；9b494598f（插件回复断流记 error 不当完成）与本仓「半截流不当成功」判据同向且各域包已闭环，无新消费点。其余为 magpie gui/routing/mcp/sync/site 自有面。
- 基线推进：magpie 记到 4aa7852b（2026-12-26 提交）；FreePI 本节不计（见 FreePI 节，零新增）。

### 2026-12-25 — 副线复核（opencode2api 零新增；magpie 451 提交零吸纳，基线推进至 6e5827f1）

- opencode2api（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（2026-12-07 基线，ls-remote 实测），零新增（详见 OpenCode 节）。
- magpie（yetone/magpie，纯参考）：基线 89bd2c41（2026-12-24）→ 6e5827f1（2026-12-25，compare ahead_by=451，451 条全量取回）。逐条标题扫读 + 平台关键词（workbuddy/codebuddy/cline/zen/opencode/trae/freepi/loomy/xiaohuanxiong/deepseek）全消息命中 62 条，细读平台相邻项后零吸纳：
  - 26497672b（WorkBuddy queue.waiting.title 429 不罚号不轮转）：本仓 vendor 线已同语义落地（6020 渠道级排队不换号、不冷却、终态 429 + Retry-After，queue_rotate_test/queuebusy_test 覆盖），magpie 侧是其路由组形态，零吸纳。
  - 89643fe76（OpenCode Zen 远程调用方 folder/system 块）+ 3e6f2b0e3（OpenCode Go 与 Zen 并存时免费模型去重）：前者是 magpie 为桌面 agent 伪造 OpenCode 环境块的自有面，本仓 zen 走指纹闸 + 工具集替换、无 folder 块消费面；后者是 magpie provider 目录去重面，本仓 zen 目录单一事实源且 Go 付费层恒拒，零吸纳。
  - abe568ceb/01670e23c/8ed5d73f3/141cae373（WorkBuddy mover 插件 0.2.87→0.2.90、usage 定时读减负）：magpie 给桌面端写登录文件的 mover 版本闸面，本仓 WB 为独立 vendor 网关、不写桌面端登录文件（同既有 mover 口径），与 vendor 基线 a3bf457 无交集。
  - 其余命中均为 magpie GUI/site/routing/masking/skydive/artifact 自有面或子串误命中，与本仓平台无关。
- 基线推进：magpie 记到 6e5827f1（2026-12-25 提交）；FreePI 本节不计（见 FreePI 节，零新增）。


### 2026-12-24 — 副线复核（opencode2api 零新增；magpie 469 提交零吸纳，基线推进至 89bd2c41）

- opencode2api（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（2026-12-07 基线，ls-remote 实测），零新增（详见 OpenCode 节）。
- magpie（yetone/magpie，纯参考）：基线 5c8fe913（2026-12-23）→ 89bd2c41（2026-12-24，git log 区间核对 469 条）。逐条标题扫读 + 平台关键词命中细读，平台相邻仅 2 条（e70b78d40 OpenCode 2 MCP code-mode 全量工具面、e58e869e4 WorkBuddy 插件 mover 0.2.84 最低版本），余为 magpie 自有面（gui/plugins/library/agents/site/skydive/masking/redact）与通用 gateway 面，零吸纳：
  - e70b78d40（OpenCode 2 code mode 给全部工具）：magpie mcp-router 按 clientInfo 版本分发工具面，OpenCode 2 的 execute/search 形态；本仓无 MCP router 面（OpenCode 平台走 zen 网关转发），形态不适用。
  - e58e869e4（WorkBuddy 插件 0.2.84 mover）：magpie 给桌面端写登录文件的插件最低版本面（秒级时间戳签入、窗口约 50M、安全拦截当日不再试签到）；本仓 WB 为独立 vendor 网关、不写桌面端登录文件（同 2026-12-19/12-23 mover 口径），与 vendor 基线 3575e8d 无交集。其中「窗口约 50M」为插件侧声明值，vendor 侧窗口口径仍以 misakano 线为准，零吸纳留档备查。
  - 通用 gateway 相邻面细读后判不吸纳：946c00295+de7ea871b（Responses 流终局补发缺失 message/call 与 output_item.done，#11235）——本仓 WB 侧流终局语义已在 12-23 同步中随 #418 收尾帧口径落地（断流补 error 帧不伪 done），补发形态与本地「半截流不当成功」判据冲突面需另行评估，本轮零吸纳留档；b92dbdc17（Google 400 keyRefused 按 401 轮转）——本仓无 Gemini 平台；df5de6ae7（relay 503 quota-exhausted 按 429 冷却）——本仓各平台冷却语义已在 vendor/域包内闭环，magpie routing 形态无对应消费点；3550dafb7（采样字段单值拒绝后去字段重试）——本仓出站改写在各域包内按平台口径处理，通用重试面不进本仓架构。
- 基线推进：magpie 记到 89bd2c41（2026-12-24 提交）；FreePI 本节不计（见 FreePI 节，零新增）。


### 2026-12-23 — 副线复核（opencode2api 零新增；magpie 476 提交零吸纳，基线推进至 5c8fe913）

- opencode2api（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（2026-12-07 基线，ls-remote 实测），零新增（详见 OpenCode 节）。
- magpie（yetone/magpie，纯参考）：基线 c3e0cc22（2026-12-20）→ 5c8fe913（2026-12-23，compare ahead_by=476；git log 区间核对 476 条）。逐条标题扫读 + 平台关键词（workbuddy/codebuddy/cline/zen/opencode/trae/freepi/loomy/xiaohuanxiong/deepseek）全消息命中 54 条，细读其中与本仓平台/网关相邻的下列项后均为 magpie 自有面或形态不适用，零吸纳：
  - WorkBuddy mover 系列（6c6e0de9 raise min 0.2.80、7820a305 raise 0.2.79、75c615b0/be52fb84 plugins#2156 续登租锁）：magpie 给桌面端写登录文件的 mover 版本闸面，magpie 插件执行面；本仓 WB 为独立 vendor 网关、不写桌面端登录文件（同 2026-12-19 mover 口径），与本轮 vendor 基线 22afd9d 无交集。
  - sessions 计数（6e24f81b #10987）：magpie 读桌面端会话库统计 Prompts/Replies 面，本仓无桌面端会话库面。
  - OpenCode Go 目录（a5721514 DeepSeek V4.1 Flash takes none、1badf925 best-in-family 48 族）：magpie catalog 给其路由组选模型的目录面；本仓 zen 目录走 /models 同步 + servedModelEntries 单一事实源，无 families 选取面，OpenCode Go 付费层本仓恒拒（既有口径）。
  - gateway 相邻面细读：85fdaa97（#10995 补 thinking.budget_tokens + ZCode reasoningLevel.map 保全）——magpie 的 Anthropic 入站归一面；本仓 thinking 档位是出站单向改写（effort_policy，wb 线）/zen effortModels 下发，无 budget 反解形态，同 2026-11-29 取证口径零吸纳。ec0a1ced（#10934 CommandCode-Session-Id + 400 session_id_required 换成员）：magpie 路由组 failover 语义，本仓 freepi 会话是 sticky 钉 key 绝不换成员（2026-12-09 用户定），形态不适用。e0ee4465/a50aca2f（response id 双会话同名不认领 / reasoning 只留在自己会话）：magpie prevResponses/会话档案的归属面；本仓 responses 有状态回程在 WB vendor 内（respStore），归属判定随 vendor 线走，magpie 侧规则无对应消费点。9f708329（#10966 catalog live 列表读 context_window/max_input_tokens/max_output_length）：magpie 把上游目录字段读进自家目录面；本仓对外目录为统一 7 字段口径（normalizeModelEntry），平台富元数据不外透（2026-11-28 用户定），且各平台目录窗口另有声明口径（freepi 本轮已按 CLI 表推进）。a91f93d4（#10952 prevResponses 缓存上限按内存 1/4）：容量调参面，本仓 respStore 为 vendor 内 TTL 表，无对应旋钮面。42688ee9（#10945 忽略纯通配 Accept 转发）：转发头卫生面，本仓出站头由各平台 client 自行构造、不透传客户端 Accept 通配，问题域不存在。919cc289（~~~ 围栏计入 think 块闭合扫描）：magpie think 块解析面，本仓无 think 块扫描消费面（toolrename/DSML 为另一套）。
  - 其余命中均为 magpie GUI/site/routing/usage/mover 自有面或 DeepSeek key 粘性（e2a7e046 In turn）等该网关特有策略，与本仓 8 平台无对应面。
- 基线推进：magpie 记到 5c8fe913（2026-12-23 提交）；FreePI 本节不计（见 FreePI 节，b2c0d169 已移植）。

### 2026-12-20 — 副线复核（opencode2api 零新增；magpie 189 提交零吸纳，基线推进至 c3e0cc22；勘误同日先前误记）

- 勘误：同日上条「magpie 9 提交零吸纳，基线推进至 f01ec127」系误判（f01ec127 非 compare 目标端），特此更正以本条为准。
- opencode2api（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（2026-12-07 基线），零新增（详见 OpenCode 节）。
- magpie（yetone/magpie，纯参考）：基线 a1e56b7f（2026-12-19）→ c3e0cc22（compare ahead_by=189）。逐条扫读均为 magpie 自有面（站点、桌面端、mover/plugin、网关协议面），平台关键词命中为误命中或自有 provider 列表面，与本仓平台无关，零吸纳。
- 基线推进：magpie 记到 c3e0cc22（2026-12-20 提交）；FreePI 零新增（见 FreePI 节），不计入本节。

### 2026-12-19 — 副线复核（opencode2api 零新增；magpie 177 提交零吸纳，基线推进至 a1e56b7f）

- opencode2api（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（2026-12-07 基线），零新增（详见 OpenCode 节）。
- magpie（yetone/magpie，纯参考）：基线 2cf5f35e（2026-12-18）→ a1e56b7f（compare ahead_by=177）。逐条标题扫读 + 平台关键词正文命中 32 条均为 magpie 自有面，零吸纳：
  - WorkBuddy mover 0.2.76（`3a013844`）：magpie 回写桌面端插件版本闸面，本仓不写桌面端登录文件，与 wb vendor 基线无关（同 2026-12-16 mover 口径）。
  - opencode-go delta 往返（`3a9232f0`/`1bdf15f8`，#10640）：magpie 网关在保活 socket 上 delta 回放形态，本仓 zen 出口为既有渠道形态无对应面。
  - DeepSeek delta/峰时 GUI（`439ca103`/`bbdf28aa`）：magpie 网关 delta 续写与桌面端展示面，本仓无对应展示面。
  - 其余命中均为 mascot/拼写子串误命中（across/account 等含子串）或 magpie 自有 provider 列表面，与本仓平台无关。
- 基线推进：magpie 记到 a1e56b7f（2026-12-18 提交）；FreePI 零新增（见 FreePI 节），不计入本节。

### 2026-12-18 — 副线复核（opencode2api 零新增；magpie 2 提交零吸纳，基线推进至 2cf5f35e）

- opencode2api（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（2026-12-07 基线），零新增（详见 OpenCode 节）。
- magpie（yetone/magpie，纯参考）：基线 17612871（2026-12-17）→ 2cf5f35e（compare ahead 2）。两提交均为 magpie 自有 GUI 面，平台关键词（workbuddy/codebuddy/cline/zen/opencode/trae/freepi/loomy/xiaohuanxiong/deepseek）零命中，零吸纳：
  - `0428f48f` gui: rename sidebar groups "My data" (zh) and "Models" to 我的数据 and My models —— magpie 桌面端侧边栏分组命名自有面，与本仓面板无关。
  - `2cf5f35e` gui: a pick puts away pages in use that it leaves out —— magpie 设置页 useForHidden 自有面（勾选隐藏时连带收起在用页面），本仓无对应设置向导形态。
- 基线推进：magpie 记到 2cf5f35e（2026-12-17 提交）；FreePI 零新增（见 FreePI 节），不计入本节。

### 2026-12-17 — 副线复核（opencode2api 零新增；magpie 70 提交零吸纳，基线推进至 17612871）

- opencode2api（jasonxu114514/opencode2api）：HEAD 仍 2e938ef0（2026-12-07 基线），零新增（详见 OpenCode 节）。
- magpie（yetone/magpie，纯参考）：基线 baf6f86d（2026-12-16）→ 17612871（compare ahead_by=70）。逐条标题扫读 + 平台关键词命中项读提交正文后均为 magpie 自有面，零吸纳：
  - 平台关键词命中（workbuddy/codebuddy/cline/zen/opencode/trae/freepi/loomy/xiaohuanxiong/deepseek）：OpenCode 会话删除 CLI、kiro/commandcode mover 最低版本、DSH route 那些——均为 magpie 自有插件/桌面端面，与本仓形态不同口径一致（2026-12-16 455 提交同判定）。
  - DSH defaultMaxTokens / reasoningEfforts 保留（a0506bd5/330d96d3）：magpie 给 dsh 桌面端生成的路由配置面，本仓无 dsh 路由导出。
  - uncensored 后缀同模型（b12bd4c8）：magpie usage 账本别名归一自有面，本仓 WB 侧 merge_aliases_in_usage（tier 三方已有）覆盖，不移植。
  - 1M 上下文识别与 auto-compact（4850f694）：GUI 展示与 Claude Code 桌面端窗口识别自有面，本仓目录以服务端真值声明为准。
- 基线推进：magpie 记到 17612871（2026-12-17）；FreePI 零新增（见 FreePI 节），不计入本节。


### 2026-12-16 — 副线复核（opencode2api 零新增；magpie 455 提交零吸纳，基线推进至 baf6f86d）

- opencode2api（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线），零新增（详见 OpenCode 节）。
- magpie（`yetone/magpie`，纯参考）：基线 `0a97943a`（2026-12-14）→ `baf6f86d`（compare ahead_by=455）。按平台关键词（workbuddy/codebuddy/cline/zen/opencode/trae/freepi/loomy/xiaohuanxiong/deepseek）扫提交正文后命中项均为 magpie 自有面，**零吸纳**：
  - `71ca8e6`/`3a5127c` WorkBuddy mover 最低版本 0.2.71/0.2.73——magpie 回写桌面端登录文件/自有插件版本闸面，本仓不写桌面端登录文件，与 wb vendor 基线无关（同 2026-12-14 mover 0.2.70 口径）。
  - `46634b2928` ATEM 孤儿尾/属性/zenFreeTools 别名（#9967）：magpie 网关文本工具解析面（`nsParamTail` 丢孤儿 `<ns:parameter>` 尾、`dsmlInvoke/dsmlParam` 容额外属性与单引号、`calledAs` wrapper 前缀归一、zen bash→shell 别名回映射、Responses 无 delta 的 `output_text.done` 亦查）——本仓形态不同：ATEM 命名空间解析不存在（仅 narration 的 `function_calls` 行剥离与 DSML 全角竖线族），zen 无 `bash→shell` 改名链（gate 工具直名出站），Responses 出口为自合成而非透传上游事件；原则（孤儿尾丢弃、属性容错）记为将来 ATEM 面立项时的参考，本轮零吸纳（无对应问题面，不预置死代码）。
- 基线推进：magpie 记到 `baf6f86d`（2026-12-16）；freePI 零新增（见 FreePI 节），不计入本节。

### 2026-12-14 — 副线复核（opencode2api 零新增；magpie 189 提交零吸纳，基线推进至 0a97943a）

- opencode2api（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线），零新增（详见 OpenCode 节）。
- magpie（`yetone/magpie`，纯参考）：基线 `a4080bf1`（2026-12-12）→ `0a97943a`（compare ahead_by=189）。按平台关键词（workbuddy/codebuddy/cline/zen/opencode/trae/freepi/loomy/xiaohuanxiong/deepseek）扫提交正文后命中项均为 magpie 自有面，**零吸纳**：
  - `565353abe6` WorkBuddy mover 需 0.2.70、`484d33eb2e` WorkBuddy 行读 models.json——magpie 回写桌面端登录文件/自有插件版本闸面，本仓不写桌面端登录文件，与 wb vendor 基线无关。
  - `7d521a9326` GPT-5.4+ 标 1M 整窗——magpie catalog 自有声明面，本仓目录以服务端真值与各平台实测声明为准。
  - `da7f2bea13`/`13b5dac2bc`/`0adb1cbbf5`/`320a67155e` thinking/tools 原地改写、Messages 重建保真、Muse `<atem:…>` 读取——magpie 自有网关编码面，本仓各域包已有同向处理（DSML 还原、toolrename、messages 缓冲守卫），无移植面。
  - 其余为 GUI/library/lessons/usage/redact/imgmask 等 magpie 自有基础设施，与本仓「面板 + 网关」形态不同。
- 基线推进：magpie 记到 `0a97943a`（2026-12-14）；freePI 增量已移植（见 FreePI 节），不计入本节。

### 2026-12-12 — 副线复核（opencode2api 零新增；magpie 151 提交零吸纳，基线推进至 a4080bf1）

- opencode2api（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线），零新增。
- magpie（`yetone/magpie`，纯参考）：已推进基线 `6bb3bedf`（2026-12-11）→ `a4080bf1`（compare ahead_by=151）。平台关键词命中项逐条看与本仓形态的交集，均为 magpie 自有面，**零吸纳**：
  - `37d1288d8`/`83881e9f4` CodeBuddy 5 读 `WORKBUDDY_CONFIG_DIR`/settings.json 归属——magpie 回写桌面端登录文件的自有面，本仓不写桌面端登录文件。
  - `d924231b7` DeepSeek 搜索结果在并行 web_fetch 后保留——magpie 自有 DeepSeek provider 工具面，本仓无对应路由（wb `/v1/fetch` 未挂主 mux）。
  - `899fd170a`/`07a98a9e7` Codex 单体 Responses 请求透传、未到达 magpie 的 Codex 请求代理而非绕过——magpie 自有网关路由形态，本仓无 Codex 平台。
  - `e8b70f935` release 内嵌市场清单与 Codex 指令 gzip——发布体积优化自有面，不适用。
- 基线推进：magpie 记到 `a4080bf1`（2026-12-12）。

### 2026-12-11 — 副线复核（opencode2api 零新增；magpie 81 提交零吸纳）

- opencode2api（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线），零新增。
- magpie（`yetone/magpie`，纯参考）：已推进基线 `fe124658`（2026-12-10）→ `6bb3bedf`（compare ahead_by=81）。主体仍是 magpie 自有面（backup/lessons/redact/GUI/DeepSeek native-fetch/Antigravity/图片与会话哈希等自有基础设施与性能优化），与本仓「面板 + 网关」形态不同，**零吸纳**。值得留档的相邻结论：
  - `0b840ef743` 系 WorkBuddy mover 最低版本 0.2.66——magpie 自有插件版本闸，与本仓 wb vendor 基线无关（本仓基线随上游 HEAD 推进，不设最低版本闸）。
  - `a819559b/78800bf5/cbed59a6/4c581d45` DeepSeek native web tools 与 fetch 开关——magpie 自有 DeepSeek provider 侧的工具面；本仓无对应路由面（wb `/v1/fetch` 未挂主 mux、images/fetch 系列按既有判据不暴露），不适用。
  - `0c7e1929/1a2df1b6` 工具结果后的图片/文本搬运——magpie 自有 Responses 编码面，与本仓各域包已有的工具结果图片拆分口径同向，无移植面。
- 基线推进：magpie 记到 `6bb3bedf`（2026-12-11）。

### 2026-12-10 — 副线复核（opencode2api 零新增；magpie 256 提交零吸纳）

- opencode2api（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线），零新增。
- magpie（`yetone/magpie`，纯参考）：`31a18537`（12-09）→ `fe124658`（12-10），compare 报 256 提交（列表 250，API 上限），主体仍是 magpie 自有面（provider/catalog/routing/sessions/GUI 测试与性能优化）。按平台关键词全量扫提交正文与改动文件后，**零吸纳**，候选逐条结论：
  - `eae1366db7`「OpenCode's gzip turns go on the socket」——magpie 自己的 Codex WebSocket 体解码（只认 zstd，补 gzip）与 socket 复用键 `x-opencode-session-id`；本仓 zen 走 plain body + `opencode/latest/2.2.7/cli`，无 socket 面，不适用。
  - `fdc3171e18`「a WorkBuddy switch keeps the app's file mode under any umask」——magpie 自有 provider 回写 WorkBuddy 桌面端登录文件（`SwitchAppSignIn`）的 umask 修正；本仓不写桌面端登录文件，不适用。
  - `0b6743c2eb`（relayed 429 在 last try 记账）、`1ad2682b59`（Codex 单账号 overload 跨轮 rest）、`cf66a84f5b`（Anthropic 回复的 `server_tool_use.web_search_requests`）——均为 magpie 自有网关的 usage/记账与多账号 rest 语义；本仓 429 透传、缓冲重试与 reqlog 状态码记录口径不同，无移植面。
  - `397c07571b`（SearchFetch 下 DeepSeek 原生 web tools）、`0e10cea432`（embedding/rerank 与 Select none）——magpie 客户端抓页与自有模型选择面；本仓无对应路由（wb `/v1/embeddings` 未挂主 mux），不适用。
- 基线推进：magpie 记到 `fe124658`（2026-12-10）。

### 2026-12-09（二次）— 副线复核（opencode2api 零新增；magpie 129 提交零吸纳）

- opencode2api（`jasonxu114514/opencode2api`）：HEAD 仍 `2e938ef0`（2026-12-07 基线），零新增。
- magpie（`yetone/magpie`，纯参考）：`aa200a7d`（12-08）→ `31a18537`（12-09），129 提交。主体是 magpie 自有面（plugin host/GUI 测试/routing 组/sessions/PII/redact/内存与分配优化、Codex config.toml 缓存）——与本仓「面板 + 网关」形态不同，**零吸纳**。
  - 唯一与协议相邻：`383bc23a`「上游 vendor 的 `custom_tool_call` 经 translated reply 到达 Codex」。那是 magpie 自有 Responses 编码器面（把上游 `custom_tool_call` 译回 Codex 的 `custom_tool_call`，其余 item kind 给运行/拒绝 fate）。本仓 `/v1/responses` 只做前缀平台分发，traework vendored `server/responses.go` 已自带 `custom_tool_call` 解析与回写，无移植面。
- 基线推进：magpie 记到 `31a18537`（2026-12-09）。

### 2026-12-09 — 副线复核（opencode2api 零新增；magpie 300 提交零吸纳，2 条 zen/出口证据入账）

- opencode2api（`jasonxu114514/opencode2api`）：HEAD 仍为 `2e938ef0`（2026-12-07 基线），零新增。
- magpie（`yetone/magpie`，纯参考）：`24f06129`（12-06）→ `aa200a7d`（12-08），扫最近 300 提交（覆盖 12-05 20:16 起）。主体是 magpie 自有插件体系与网关内部面（Cursor/Kiro/Qoder 的 mover 最低版本、plugin host 的 `client.auth.lock` 续期、上下文计量、多处性能优化、Copilot/Gemini 协议修整）——与本仓「面板 + 网关」形态不同，**零吸纳**。
  - 证据①（zen 工具面，值得跟进）：`3d34745720`「Zen's free models get a compatible Bash as shell, not a stub (#8830)」——Claude Code 的工具叫 `Bash` 而 Zen 免费层要的是 `shell`，magpie 原先把它哈希改名、把 `shell` 当不可调用 stub 提供，模型调用 `shell` 时客户端没有对应工具。改法是让 schema 可映射的 `Bash` 顶替 `shell`（出站用 OpenCode 的 shell schema，调用参数双向映射，跨帧参数保持不拆）。本仓 `internal/zen` 的 gate 策略是「客户端工具优先、缺名补官方 gate stub」（`ZenMergeResponsesTools` 等，`zen_gate_tools.json` 带 12 个官方 schema）——同样存在「注入的 `shell` 可能被模型调用、而客户端没有该工具」的面。是否移植双向映射需实测确认调用频率，本轮不改。
  - 证据②（Trae CN 出口）：`a1ce9ddc64`「a proxied request's refusal names the forwarding header it saw (Trae CN, #5073)」——Trae CN 的自定义模型请求由 Trae 服务端发起、客户端经隧道在本机回放，携带 `X-Forwarded-For`（fc00::1），被 magpie 的 LAN 守卫按「经代理/隧道」拒绝；守卫不改，只在拒绝文案里点名转发头。与本仓既有纪律一致：misakano 面板挂载层补环回后剥 `X-Forwarded-For`/`X-Real-Ip`/`Forwarded`（否则公网反代带头会让 vendor 空密钥本机闸 401）。无代码改动。
- freepi：已随本轮升级到 0.6.33，见 FreePI 节。

### 2026-12-07 — 副线复核（opencode2api 1 提交零吸纳；magpie 200 提交零吸纳；freepi 已同步）

- **opencode2api**：`fc7744a509 → 2e938ef0`（1 提交，#198 文档 URL 修正）——零吸纳，基线推进至 `2e938ef0`。
- **magpie**：基线 `647071f2`（2026-11-12）→ HEAD `24f06129`（2026-12-06），约 200 提交。关键词扫描仅 3 条平台相邻：`e2624718`（OpenCode 插件 discovery 迁移后的命名/limit.context 保持——magpie 插件架构自有面）、`12d0c647`（WorkBuddy 插件 mover 需 0.2.55——同上）、`cc9f8946`（MiMo 插件 auth 0.1.13——同上）。三条全部是 magpie 自有插件体系（plugin mover 版本协商），与本仓原生实现形态不同，**零吸纳**；基线推进至 `24f06129`。
- **freepi**：上游 0.6.30 = 本仓 ClientVersion，已同步零动作。


### 2026-12-03 — 副线复核（opencode2api 零新提交；magpie 约 300+ 提交，1 项 zen 取证与跟进建议）

- **opencode2api**：HEAD 仍 `fc7744a509`（2026-11-29），自 2026-11-30 基线零新提交，本次未涉及。
- **magpie**（基线 `6be5a8ff`/2026-11-30 → `fd571383ed`/2026-12-03，约 300+ 提交）：绝大多数为 GUI/deck/会话/备份等与本仓无关面，按平台过滤后**零吸纳**；1 项与 zen 直接相关：
  - `fd571383ed`「opencode: Zen free requests go as OpenCode 2.4.4 sends them」：OpenCode **2.4.3 起对 opencode.ai 网关的请求体一律 gzip**（上游 commit 1564bd56ea），2.4.4 真机抓包还带 12 个工具；**声明 ≥2.4.3 的 UA 却发未压缩体即被判非 OpenCode**（实测一条成功、之后 429 FreeUsageLimitError）。另 `retry-after-ms` 在 OpenCode/OpenAI/Anthropic SDK 中优先于 `Retry-After`，free 模型 429 应按该头停歇。
  - 本仓现状：`zenNativeUA = opencode/latest/2.2.7/cli`（plain body，与 2.2.7 行为自洽），不落「高版本 UA + 未压缩体」的不一致面，**本次不改**。跟进建议（待可用性审计触发）：若免费层开始拒 2.2.7，升级需三项同做——UA 2.4.4、请求体 gzip、工具清单对齐 12 项，并让 429 的 `retry-after-ms` 优先于 `Retry-After` 参与冷却。
  - 基线推进：magpie 记到 `fd571383ed`（2026-12-03）。

### 2026-11-30 — 副线复核（opencode2api 79277140→fc7744a509 6 提交零吸纳；Trae2api-cn / cline-proxy / trae vendor / freepi 插件零新提交）

- opencode2api（`jasonxu114514/opencode2api`）：`79277140 → fc7744a509`（6 提交，全部 2026-11-30 凌晨），逐条评估，**零吸纳**：
  - `9b44a031` feat(models): collision-safe aliases and model echoes——本仓 combo 别名体系（`resolveCombo`/`validateCombo`，跨 cline/zen/workbuddy/trae/freepi 的别名冲突与遮蔽校验）+ `finishZenChatNonStream` 回写 `chat.model=zm.ID` 已覆盖同等语义，且校验面更完整（上游只在本项目内做冲突消歧）。
  - `fac8dd3d` feat(stream): safely continue interrupted anonymous chat——SSE 断流续接（保留已发事件状态 + 断点重放，~1000 行 + 会话状态机）。本仓 `handleStreamBufferedGeneric` 的 StreamMaxAttempts 缓冲重试方向不同但覆盖主场景：未向客户端吐字节前整体重放上游请求；「已部分输出后无法续接」是两仓共有边界。零吸纳留档。
  - `30d6c08a` feat(logging): safe hot-reloadable rotating file sink——本仓 `newRotatingLogWriter`（internal/app/proxy.go）+ `logFileMaxBytes` 已实现同语义，零吸纳。
  - `a0fbd6b6` feat(proxy): pin manual keys to direct routes (#113)——前提是上游「手动 key 可被自动代理池接管」的形态；本仓 key 绑定是 `KeyBindings`/`pinProxyPerKey`（fail-closed，绑定即钉定），不存在「手动 key 被自动漂移」的问题域，零吸纳。
  - `a256090eab` feat(proxy): support IPv4 and IPv6 direct routes (#193)——上游引入 `DirectNetwork(raw)` 返回 tcp/tcp4/tcp6 哨兵。本仓单 `DirectSentinel` 语义够用（本仓出口是订阅池 + 域名/URL 绑定，不是 per-key IP 族选择），零吸纳；「direct4:/direct6: 分族」留档为将来需强制 IP 族时的参照。
  - `fc7744a509` fix(warp): opt-in anonymous proxy fallback and retirement——WARP 出口池，本仓出口=订阅池+exitpool，形态不同，零吸纳（与 2026-11-21 对 WARP 的判定一致）。
  - **副线基线推进：`79277140` → `fc7744a509`。**
- Trae2api-cn：HEAD 仍 `f6eeeba`，零新提交；helper 比对基线沿用（上游未动 `web_login.py`）。
- fork cline-proxy：仍 `ecee2d04`，零新提交，Cline/OpenCode 两线本次未涉及合并。
- XCool-603/trae2api：仍 `b63408d`，零新提交。
- freepi-magpie-plugin（`pingmike2/freepi-magpie-plugin`）：仍 `bddad619`，零新提交。
- magpie 增量见「## magpie」节 2026-11-30 条目。

### 2026-11-28 — 副线复核（opencode2api 1 提交纯 docs 零吸纳；Trae2api-cn 零新提交；magpie 63f724e1→2c5e4e9e 约 85 提交，零吸纳+3 取证）

- opencode2api：`6575c623 → 79277140`（1 提交：四语 README 移除赞助章节，纯 docs 无代码改动），零吸纳，基线推进至 `79277140`。
- Trae2api-cn：HEAD 仍 `f6eeeba`，零新提交；helper 比对基线沿用 2026-11-27（上游未动 web_login.py，未重跑）。
- fork cline-proxy：仍 `ecee2d04`，零新提交，本次未涉及。
- magpie：`63f724e1 → 2c5e4e9e`（11-27/28 约 85 提交），绝大多数为 magpie 自有形态（gui / plugins discover / usage / lessons / library / cli / sessions）。平台相邻取证 3 条，均零吸纳：
  - `921f55b1` WorkBuddy 0.2.44：WorkBuddy 自家客户端把流式 chunk 的 delta.extra_fields（reasoning_detail.content_signature/_meta）合并回传 assistant 消息，OpenCode SDK 不留未知 delta 字段致丢失——magpie 在其插件侧按会话/账号/模型留存回填。取证：WorkBuddy chat 协议存在 reasoning signature 回传期望；本仓 WorkBuddy 线是 misakano 面板实现（流装配自成一体，上游 #296 系列未提此症状），暂无移植面，留观察。
  - `c561ad10` WorkBuddy 0.2.43：插件新增 workbuddy-tts/transcribe 模型（agenttool TTS/ASR，桌面端同路径）。本仓 vendor 线 TTSEnabled/ASREnabled 原生已覆盖 TTS/ASR，无对应缺口。
  - `58d4f665` Cline 插件 ClinePass 窗口归帐：无模型名的 5h/Weekly/Month 窗口此前按账号全模型摊派，修复为按 `cline-pass/` 前缀归帐 + limits 读取失败不再清上次好窗口。取证：ClinePass 配额窗口模型面仅限 cline-pass/ 前缀；本仓 Cline 线配额走 429/冷却判定（2026-11-10 quota 判定收窄），无插件窗口归帐形态，不适用。
- magpie 基线推进至 `2c5e4e9e`。

### 2026-11-27 — 副线复核（opencode2api 零新提交；Trae2api-cn f6eeeba 零吸纳；magpie f1160f6f→63f724e1 约 385 提交，零吸纳+6 取证）

- opencode2api：仍为 `6575c623`（2026-11-20），零新提交。
- Trae2api-cn：`5c87d6c → f6eeeba`（1 提交，评估结论见 TraeWork 节），零吸纳。
- magpie：`f1160f6f → 63f724e1`（4 天 385 提交）。逐条按平台对照：绝大多数是 codex/gui/library 形态（本仓无对应面，不适用）。**取证 6 条（OpenCode Go 行为，记入观察面）**：
  - `4adb083` OpenCode Go 免费模型上的 rate limit 只 rest 该模型本身，不连坐同 key 的付费模型；
  - `c3ffd0e` OpenCode Go key 在服务免费模型时不再误报「key 耗尽」；
  - `a7bd7a0` OpenCode Go 已用尽的窗口只 hold back 付费模型，免费模型不 hold（#7496）;
  - `232a9ec`/`8786af7` Zen decision models 路由进 groups（#7770）；
  - `0610f29` OpenCode 卡片默认 effort（webui 形态，不适用，仅取证）。
  前三条的免费/付费隔离语义后续可对照本仓 zen 池 park/rotatable 调度评估；zen 免费层关停在案（2026-11-05）、现无实际流量，本次零代码改动。
- magpie 基线推进至 `63f724e1`。

### 2026-11-23 — 副线复核（opencode2api 零新提交；magpie c4bae072→f1160f6f 约 300 提交，零吸纳+2 取证）

- **opencode2api**：HEAD 仍 `6575c623`（= 2026-11-21 推进后的基线），零新提交。（本次会话初评误用 11-19 前的 grep 快照，对 e2b2a7c2→6575c623 两条重复评估，结论与 11-21 条目一致：零吸纳；台账已回归正确基线。）
- **Trae2api-cn**：`f6eeeba6` 零吸纳评估见 TraeWork 节 2026-11-23 条目（web_login.py 未触及，helper 基线不变）。
- **magpie**（`c4bae072` 2026-11-19 → `f1160f6f` 2026-11-23，3 页 API 共约 300 提交）：绝大多数为 magpie 自有形态（GUI/library/usage/memory/remote/routing group/provider 适配/site/nix），架构不同判不适用。逐条筛选后细看 2 条：
  - `499b6fdf` Zen free model env block 测试修正（#7117）——**零吸纳留档（上游行为取证）**：纯测试修正（test-only），magpie 自己的 gateway 测试期望写死 "Prefer /tmp/opencode"，实测 OpenCode env block 的临时目录按 os.TempDir()+EvalSymlinks 生成（Linux /tmp、macOS /private/var/folders、Windows AppData）；提交信息再次确认「目录值本身不校验」（fake value → 200），与本仓 2026-10-26 消融结论一致，ZenEnvBlock 用网关 cwd 无需改。
  - `8bda3d55` item id 长度拒绝重试（#5812）——**零吸纳**：Responses/Codex 形态的跨上游 item id 回流问题（上游 A 铸造的超长 id 经客户端历史打到校验 id 的上游 B），magpie 修识别长度类拒绝+换 plain ids 重试+记忆。本仓每平台单一固定上游、无跨上游 id 回流问题域，Anthropic 方言（cline）的 tool_use id 由本仓转换层自己生成。
  - **magpie 基线推进：`c4bae072` → `f1160f6f`（2026-11-23T18:43Z 之后）。**

副线口径（2026-11-08 用户定）：**opencode2api**（opencode 副线）与 **Trae2api-cn**（trae 副线，Python 项目、trae 更换基线前身）只看近期更新、吸纳有价值逻辑，不 merge 不 vendor。本节记录每次副线评估的基线、吸收/丢弃结论；**magpie**（2026-11-06 立项，全平台纯参考）与副线共用本节，基线单独标注。

### 2026-11-21 — 副线复核（opencode2api e2b2a7c2→6575c623 零吸纳+2 取证；magpie/tkcn 零新提交）

- **opencode2api**：评估结论见 OpenCode 节 2026-11-21 条目（env 块宿主假设改 unknown / 工具描述 NBSP，均零吸纳留档）。基线推进 `e2b2a7c2` → `6575c623`。
- **Trae2api-cn**：上游 HEAD 仍 `5c87d6c`，零新提交，无评估项。
- **magpie**：本次未排查（本轮口径=zen 副线重点+freepi 主线建立，magpie 增量留待下轮副线复核一并做）。

### 2026-11-19 — 副线复核（opencode2api b296a61→e2b2a7c2 零吸纳+1 取证；magpie 647071f2→c4bae072，约 600 提交，零吸纳+3 取证）

- **opencode2api**：评估结论见 OpenCode 节 2026-11-19 条目。基线推进 `b296a61` → `e2b2a7c2`。
- **magpie**（6 天增量约 600 提交，全量 message 过筛 + 平台相关 7 条细读）：
  - `91e81467` DeepSeek Anthropic 端点拒收「tool_use 后跟 text 块」的 assistant 消息（即便下一消息已回答）+ `d7475497` system 消息夹在 call 与 result 间同因 400——本仓 wb 走 Chat 端点+自有转换（system 抽顶层），形态不适用；**留档**：未来若直连 api.deepseek.com/anthropic 类端点，回放前须重排（call 前移正文、system 挪 result 后）。
  - `09944544` 上游回复两个 tool_use 共享同 id → unsalt 撞车 → DeepSeek 400 ids must be unique——wb 主线 PR #254（e14a3d0「早到结果重排按最近声明配对，跨轮复用 id 不再误挪」）本轮已吸收，语义对齐；与 2026-11-09 留档的 835439eb 预案（平行调用 index 改派）互为补充记录。
  - `56221493` passthrough Anthropic 的 tool 配对 mend——本仓 wb 已有 toolpair 自愈（入站 server/toolpair.go + 出站 tool_pairing.go），已对齐。
  - `3f4372cc` DeepSeek /v1/responses 直连的 reasoning 占位项形态（noReasoningItem/reasonFirst）——magpie 自有形态，本仓 responses 走 Chat 转换，零吸纳。
  - `be6f8b73` **Zen 免费层按连接判客户端（非请求）**：真机字节级实证 Bun 1.4.2/1.4.4 → 200，Go net/http 与 curl（HTTP/1.1 与 HTTP/2 都试）→ 429 FreeUsageLimitError——**本仓 tlsbun.go（Bun/BoringSSL 指纹，每连接全新 ClientHelloSpec）已对齐**，此条为独立佐证；Bun 小版本间指纹兼容的观察与本仓「CLI 2.1.4 抓包对齐」口径不冲突。
  - `35e5989f` OpenCode Go 自家 -free 模型不能带 Zen 免费层模拟环境（<env> 块+core-tool stubs 会被模型回述）——本仓 zen 平台只管 zen 免费层、无 Go 模型归并，零吸纳留档（上游行为取证：Zen 免费层模拟形态的具体构成）。
  - 其余约 590 条全部为 magpie 自有形态（GUI/providers/routing groups/sessions/Realtime/Copilot WS/archive/mover 版本等），与四平台无交集。
  - **magpie 基线推进：`647071f2`（2026-11-12）→ `c4bae072`（2026-11-18）**。

### 2026-11-14 — 副线复核（四线零新提交；magpie e7bcaa5→7b002b6b，300 提交，零吸纳）

- **fork cline-proxy** `4f12cd2`、**XCool-603/trae2api** `b63408d`、**Trae2api-cn** `5c87d6c`、**opencode2api** `b296a61`：全部与基线一致，零新提交（workbuddy 主线有更新，见 WorkBuddy 节 2026-11-14 条目）。
- **magpie**（`e7bcaa5 → 7b002b6b`，300 提交，2026-11-08→11-14）：按平台关键词命中 39 条；细读最相关 3 条——`a97c8191b`（workbuddy 模型名渲染＝magpie GUI models.json 命名形态）、`36c5ee1e6`/`a4cd61f77`（claude 桥 run/session 文件留存与 429 限流后会话保留＝magpie 自有 claude provider 形态，本仓无 claude 平台；「限流保留会话避免缓存重传」思想与 wb 粘性+failKeepBinding 已覆盖）——其余 36 条标题全部落在 magpie 自有形态（sessions/usage/GUI/site 文档页/mover 版本/remote quotas/codex rollout/memory 插件），与本仓 8 平台网关语义无交集，零吸纳。
- magpie 基线推进：`7b002b6b`（2026-11-14 排查）。

### 2026-11-12 二次 — 副线复核（四线零新提交；magpie 647071f2→8cacbaa，106 提交，零吸纳）

- **fork cline-proxy**：HEAD 仍 `4f12cd2`，与基线一致（当日早间刚同步）。
- **XCool-603/trae2api**：HEAD 仍 `b63408d`；**Trae2api-cn**：仍 `5c87d6c`；**opencode2api**：仍 `b296a61`。
- **workbuddy**：`1c007bb`（1 提交，记 WorkBuddy 节 2026-11-12 二次条目）。
- **magpie**（`647071f2 → 8cacbaa`，106 提交）：按平台关键词仅命中 1 条 `e5ee114115`（magpie 文档站新增 WorkBuddy 页，纯文档形态），零吸纳。其余 105 条全为 magpie 自有形态（copilot/mistral/codex provider、site docs pages、gui/tray/update/management API）。
- magpie 基线推进：`8cacbaa`（2026-11-12 二次排查）。

### 2026-11-12 — 副线复核（三条副线均零新提交；magpie 547585cd→647071f2，610 提交，零吸纳+2 情报）

- **opencode2api**：HEAD 仍 `b296a61`，自基线零新提交。
- **Trae2api-cn**：HEAD 仍 `5c87d6c`（v1.0.11），helper 比对结论沿用 2026-11-10（exit 0）。
- **XCool-603/trae2api**（vendor 主线，顺带复核）：HEAD 仍 `b63408d`，本仓基线一致，无更新。
- **magpie**（`547585cd → 647071f2`，610 提交）：逐关键词（zen/opencode/trae/workbuddy/openrouter/cline/qoder/tkhb）筛出 17 条，逐条评估：
  - 平台功能相关但本仓形态不同、零吸纳：
    - `5a475f90c3` OpenCode Go 端点迁 per-API 形态（`/inference/go/{openai/v1,anthropic,google/v1beta}`），旧 `/zen/go` 仍响应 → 记情报，不移植（本仓无 preset/provider 形态，端点固定在 `zen.go`）。
    - `848269fcff` OpenRouter 上下文超限拒绝措辞 `(N of text input, M of tool input, K in the output)` 识别 → 记情报，不移植（本仓 openrouter 路径无 replyLeft/maxOutput 补偿机制，形态不同；若将来引入再回填）。
    - `44732325e7`/`4a7d222dc8` OpenCode Go provider 多 key 用量上限轮转 → magpie 内置 provider 能力，本仓 key 池语义已覆盖，弃。
    - `f3d8a09d24`/`03a800ac69`/`6886da1ca9`/`b52c711142` 等其余 opencode/magpie 自有形态（preset、telemetry、docs 页），弃。
  - WorkBuddy 相关：`9522288b13`/`f4873c8f65`/`96c65e3e7d`/`cc659c7559` 均为 magpie 对 wb 模型别名/plugin 最小版本的内部配置变动，本仓 wb 行为面由 vendor 主线承接，弃。
- magpie 基线推进：`647071f2`（2026-11-12 排查）。

### 2026-11-10 — 副线复核（opencode2api 零新提交；magpie 691a104→547585cd 零吸纳）

- **opencode2api**：HEAD 仍为 `b296a61`（2026-11-05），自基线零新提交，无评估项。
- **Trae2api-cn**：上游最新 `5c87d6c`（v1.0.11）；helper 比对 exit 0、基线推进记 TraeWork 节 2026-11-10 条目；引擎层零吸纳结论沿用 2026-11-08。
- **magpie**（三轮增量 2026-11-08 基线 `691a104` → `547585cd`，约 100 提交）：全部为 magpie 自有形态（Memory/memdistill 子系统、GUI providers 页、sessions 统计、routing group、/v1/magpie/* 配额钱包、i18n、dsh 哈希分块）。重点甄别两项：
  - `835439eb` 平行工具调用复用 index（0,0,1）致参数串包——触发面是 magpie 自有 amr-link（Responses→Chat 适配器）放大 deepseek-v4.1-flash 的流式怪癖（opencode-go 同模型 0/55）；本仓无实证，修法落点在 vendored wb sse.go（mergeToolCallDelta 按索引合并同构缺陷面）成本高且无本地触发证据，**零吸纳留档**：未来 wb/zen 上游若现平行调用参数串包（客户端收到 `{...}{...}` 断裂参数），按「新 id 命中已占 index → 改派下一个空闲 index 并重映射后续片段」修。
  - `803d7747` 按厂商命名时限避让限流账号——本仓 zen 429 冷却封顶 20 分钟（Retry-After 谎报）+ key 池冷却语义已覆盖且刻意不同，弃。
- magpie 基线推进：`547585cd`（2026-11-09T20:07Z）。


### 2026-11-08 — （副线基线建立：opencode2api=`b296a61`，Trae2api-cn=`5c87d6c`）

- **opencode2api**（`jasonxu114514/opencode2api`，副线）：HEAD `b296a61`，首次登记副线基线（此前结论已记本仓 OpenCode 节 2026-11-07 条目内的 opencode2api 复核）。11 月增量逐条评估，全部零吸纳：`6fbe12c` per-key proxy binding（本仓已有 `KeyBindings`/`pinProxyPerKey` + fail-closed 更宽覆盖）弃；`cee32f7` passive availability tracking + opt-in probes（本仓 `/v1/models` 目录过滤 + 倍率快照回放已有同等语义）弃；`86be64b`/`b296a61`/`46eb13e` title 请求保护 / Playground 形态（与 IDE 契约/形态不同）弃。
- **Trae2api-cn**（`autumnsentiment/Trae2api-cn`，副线 + helper 比对）：HEAD `5c87d6c`（v1.0.11）。v1.0.11 全部 Python 引擎层修复（`release v1.0.11`：cache accounting + reasoning controls + 企业入口实验；`align account entitlement concurrency`、`prevent empty responses`、`stabilize concurrent streaming`、`make native tool streams valid and parallel` 等），本仓 Go 引擎已退役、行为面由 vendored XCool 版承接，**零吸纳**。`web_login.py` helper 比对 exit 0（内嵌与上游 v1.0.10 逐行一致），`trae-helper-baseline.json` 不推进。

### 2026-11-08 — magpie 增量排查：e9bde25 → e7bcaa5（88 提交，零吸纳）

- 命中语义（"opencode/zen/free/quota/429/session/route"）的 53 条，全部落在 **magpie 自有平台接入形态**（providers/GUI/routing groups/remote magpie/OpenMausBot/统一卡片/压缩导出/balance URL/会话卡片等均为 magpie webui/插件形态），本仓 8 平台无交集。
- **重点项的形态判定**（与前轮结论同口径）：
  - `claude auto mode classifier` 形态（#5585）——magpie 路由组语义，本仓流中哲学「已流出即终止」下无意义。
  - `responses failed` 形态（#852）——magpie 会话线语义，与本仓聚合层形态不同。
  - Kiro mover 等 Claude Code 排队——本仓无 Kiro 平台。
- **判定**：零吸纳（与 11-07 轮一致）。
- 基线推进到 `2026-11-08` 最新 slr/commit HEAD（API 返回最新时间为 `2026-11-08`）。下回增量从该时间之后排查。

## magpie（全平台参考线，2026-11-06 立项）

### 2026-12-30 — a2b26f5 → c5a2a56（147 提交，吸纳 1 处）

- 区间 147 提交标题扫读 + 平台关键词细读：Trae 企业窗口用量命名、WorkBuddy 视频计价/插件版本为 magpie usage/GUI 面；其余为自有网关（Antigravity/ChatGPT/Claude/Codex 插件、图片视频字段透传——本仓默认过滤生图模型不接、内存上界、MCP 工具名上界、GUI/site）。吸纳 1 处：09a4072c5「429 文案说 rate exceeded 就是限流」落到 CodeArts classifySSEError（见 CodeArts 节）。基线推进至 c5a2a56（克隆时比汇报的 069adb4 又进数提交，一并审计）。

### 2026-12-29 — 7311c39 → a2b26f5（64 提交，零吸纳）

- 区间 64 提交标题扫读 + 平台对照：全为 magpie 自有网关性能/内存上界（图片解码与下载限额、整回复 256MB 上限、深层 JSON/工具调用单次读取、MCP/Library 权限面）、GUI 窗口位置与测试修正。afree 上游响应已有 readBodyBounded/cappedSSEReader 上限，图片模型默认过滤不接生图面；无 afree 各平台协议逻辑增量，零吸纳。基线推进至 a2b26f5。

### 2026-12-28 — 4aa7852b → 7311c39（191 提交，零吸纳）

- 区间 191 提交全量标题扫读 + 平台关键词（workbuddy/trae/codearts/loomy/xhx/cline/opencode/zen/freepi）命中细读：仅一条 WorkBuddy 积分 GUI 测试，其余为 magpie 自有网关性能/健壮性（大 tool_calls/Anthropic blocks 单次解码、SSE 单事件上限与 JSON 单次读取、token 计数钳制、tool schema $ref 上界、panic 不退出进程）、GUI/usage/site/update 面。无 afree 各平台协议逻辑增量，零吸纳。基线推进至 7311c39。

### 2026-12-27 — 四平台逻辑集成（loomy/xhx/trae/codearts，主人定：参考逻辑语义、不盲目合并代码）

以 magpie 基线 4aa7852b 核心里的四平台网关侧取证为参考，逐条对照 afree 现状，只补真缺口、按 afree 结构落地：

- **CodeArts 超长归因**（InferHub.ModelArts.81001.400 两形态）：此前 vendor 落 default 罚号+换号、宿主溢出签名不命中包 502。现 vendor 判请求形状终局回 `context_length_exceeded` 不罚号不换号（upstream/afree_magpie_logic.go），宿主 context_overflow 签名同步补齐。
- **CodeArts 过滤话术**（200 + content_filter + 固定整句）：此前记成功。现整句命中判拒绝、换号、全部拒绝终局回 `content_filter`；流式用扣留 writer（正文仍是话术前缀才缓冲，分叉即放行，TTFT 不受影响），非流式聚合后判定。话术以开头但有更多内容的是模型原话、放行。
- **xhx 内容拒绝**（100041 + Inappropriate input/output 双命中）：新增 ErrPolicyRefusal 独立分类，HTTP/流内两路同判，不罚号、不换号、终局回 `content_filter`。此前 HTTP 混 ErrClient、流内落 ErrNone 误报 429。
- **xhx 短时限流流内形态**（200113/短时间内使用量较高/user_model_rate_limited）：补 softRateSignal，流内与 HTTP 429 同判软冷却。此前流内无 "429" 字样时落 ErrNone 不记账。
- **loomy 生图**：初版曾加宿主 `POST /v1/images/generations` 并让图像模型进目录，主人当场纠正 Afree 默认过滤生图模型（loomy 目录跳过 IsImage、wb 出图模型费率筛选全挡、主 mux 不挂 /v1/images），已恢复默认过滤并撤宿主生图端点；生图仍只在厂商面板内可达。
- **核对已有、不动**：CodeArts 排队换号/等待（queue-status 信号与现有 TPM/并发判定同义）、trae 9074 换指纹与 1005 plan 冷却（比 magpie 当日终局更深）、trae 搜索模型标记（afree 目录无消费面，不做死字段）、loomy 每日积分午夜重置与用量数值（vendor 直读积分，非 magpie 插件的 display-only 形态）、xhx 每日积分节奏（现有 plan/soft 冷却覆盖）。
- vendor 登记：codearts 新文件进 vendor_codearts.py LIVE_PRESERVE（handler 接线锚点 re-vendor 人工核对本节）；xhx 信号文件进 vendor_misakano_panels.py LIVE_PRESERVE、接线锚点 apply_xhx_magpie_logic（11 对，锚点漂移报错）。
- 验证：GOALL build/vet 全绿、test 94 包全过（首跑 codearts 流式工具调用测试因扣留 writer 拖住 reasoning 首帧失败，修为 reasoning/tool_calls 出现即放行后复跑全过）；race 相关六包（gateway/loomy/codearts server+upstream/xhx upstream+server）全过；i18n/endpoint/facade 三审计 0 缺口（生图端点撤除后路由回 180）。未测：真实账号触发话术/拒绝/超长形态的真机联调（待主人实机验收）。

### 2026-12-26 — 6e5827f1 → 4aa7852b（262 提交，零吸纳；评估明细见「副线」节同日条目）

### 2026-12-25 — 89bd2c41 → 6e5827f1（451 提交，零吸纳；评估明细见「副线」节同日条目）


### 2026-12-24 — 5c8fe913 → 89bd2c41（469 提交，零吸纳；评估明细见「副线」节同日条目）

- 区间 469 提交（2026-12-23→12-24）全量标题扫读 + 平台关键词命中细读，结论与逐条归因见上方「副线（opencode2api / Trae2api-cn 吸收评估）+ magpie 参考线」节 2026-12-24 条目，此处不重复。
- 基线推进至 `89bd2c41`。


**定位（用户 2026-11-06 定）**：`yetone/magpie`（30k stars，Go + Bun 插件的本地 AI 网关）几乎覆盖所有平台的反代/协议互译/配额 failover，计入**所有平台**的副线——纯参考不合并，按需单点吸纳，每次排查在本节记基线（排查到哪条 commit、吸纳什么、丢弃什么），方便下回增量回溯。排查方法与评估口径见 `.agents/skills/sync-upstream/SKILL.md` §2.5。


### 2026-12-23 — c3e0cc22 → 5c8fe913（476 提交，零吸纳；评估明细见「副线」节同日条目）

- 区间 476 提交（2026-12-20→12-23）全量标题扫读 + 平台关键词命中细读，结论与逐条归因见上方「副线（opencode2api / Trae2api-cn 吸收评估）+ magpie 参考线」节 2026-12-23 条目，此处不重复。
- 基线推进至 `5c8fe913`。

### 2026-11-29 — 2c5e4e9e → 706ccf80（约 287 提交/11-28~11-29 两日，零吸纳 + 2 取证）

- 绝大多数为 magpie 自有形态（gui / plugins / library / usage / agents / site / codex / sessions / claudetui / alerts / coderun / davsync / openmausbot / provider mover）。API 三页逐条过目，平台相邻取证 2 条，均零吸纳：
  - `35a31bb6` side request 的 effort budget 反解歧义：max 与 xhigh 的 Anthropic thinking budget 同为 32000，把请求读回档位（effortOfBudget）时误读 xhigh——修复在 withFixedEffort 输出侧并置 `output_config.effort`（levelBeside）先行读取。取证：effort budget↔level 双向映射存在歧义是真实坑；本仓 effort_policy（wb 线）是「档位→出站改写」单向，无 budget 反解形态，不适用。
  - `0c9492f7` WorkBuddy 400 11133 换下一个成员且不罚任何人（#8096，引官方 FAQ：14003/11133/1001「多与模型侧状态有关，优先切换模型重试」）。本仓 vendor 把 11133 归 ErrModelParamInvalid 请求级（不罚号不轮转末端 400，#280 系列）——本仓一手实测成因是参数型（max_tokens<16 → 11133，换号必拒），magpie 案例 A 是状态型（同模型同会话分钟前可答）。两类成因并存：本仓口径防「参数型换号烧遍全池」，magpie 口径救「状态型白卡单号」。零吸纳留档：若生产再遇 11133 且 max_tokens 等参数合法，按「模型侧状态」归因复核（官方错误码表引证留此）。
- WorkBuddy 插件 mover 版本推进 0.2.46/0.2.47（cc97d7d9/6f9f1509：错误保留 extError 原文、续登仅存 token 成功时）——插件形态，本仓 vendor 线不适用。
- 基线推进至 `706ccf80`。

### 2026-11-30 — 706ccf80 → 6be5a8ff（159 提交，零吸纳 + 4 取证）

- 绝大多数为 magpie 自有形态（gui / library / plugins / routing groups / accounts / sessions / site / speed 统计 / Codex·Gemini provider）。平台相邻细读 4 条，均零吸纳：
  - `27767bcf` + `70efdd79` WorkBuddy 卡片额度语义（插件 0.2.48/0.2.49）：0.2.48 起「Total credits」表示**超出 plan 重置周期的部分**（outlasts the plan's reset）；0.2.49 把中国版 `deepseek-v4.1-flash token (est.)` 卡片改为实测 2e8 上限的账本和（此前两账号各显示 40% 剩余、实际积分已花光），CN 版该卡片自此只由 WorkBuddy 自身拒绝生成。取证：WorkBuddy 积分存在「跨重置周期余额」语义 + CN 构建下 deepseek 卡片是拒绝形态。本仓 vendor 线账本/窗口由 misakano 实现（`balance_window`、本日 #305 模型窗口百分比），无卡片形态，零吸纳。
  - `6479b229` 会话回到某账号时保留该账号封存的 reasoning：上游修「跨账号搬运 seal → 账号拒收他人 sealed reasoning（invalid_encrypted_content）→ 重试把本账号自己的 seal 也一并清掉 → 该账号前缀缓存每轮重吃」。取证：seal/reasoning 归属应跟随回答它的账号——与 freepi 会话粘性同构；本仓 freepi 把会话**永久钉在单 key**（粘住 key 冷却=快速失败、绝不换 key），reasoning 无跨账号搬运问题域，零吸纳。
  - `adf5625b` a 429 hours away ends the agent's turn instead of a days-long wait。取证：与本仓 freepi 24h 冷却上限 + 粘性 fail-fast 同向（会话内等不到的额度立即失败），可作对照。
  - `236a346b` 对流挂死的 relay 可整体索要非流式回复。本仓形态已覆盖：`handleStreamBufferedGeneric` 先缓冲聚合、上游挂死按超时重试/502，零吸纳。
  - 其余不适用：`95fe1246`（Gemini text signature→reasoning_details）、`d1614fae`（无 google 字段后端不给 thought signatures）——本仓无 Gemini/Codex 平台；`c93b241c`（429 视频状态=仍在生成）——无视频状态轮询；`59c094c0`（Test/Detect 问每个端点最便宜模型）——本仓 Test 语义是连通性验证。
- 基线推进至 `6be5a8ff`。落笔前复核 HEAD 又前进 8 提交（8a6bf8c6→6be5a8ff：site/gui/library/usage/cli/agent 形态，标题面无本仓 8 平台相邻项），一并计入。

### 2026-11-07 — 增量排查：498b6419 → e9bde25（15 提交，零吸纳）

- 15 条提交（11-05 晚~11-07）全部是 magpie 自有平台的接入维护：ZCode mover 0.1.55/0.1.56 与 3012 错误处置粒度、Kiro mover 0.1.29/0.1.30、Codex 线程迁移与 UA 策略、WSL 进程管理、GUI 修复、/v1/decisions 转发、history 轮转预算 bug。
- 与本仓 8 平台无交集；`cline: Upstream tick 不写 providerOptions（#5442，11-06 起 Cline API 403）`是 magpie 自身 provider 配置写盘形态的问题，本仓 cline 为账号池反代不带 providerOptions，不受影响——但其「Cline API 11-06 起对某类请求 403」的信号已留档备查。
- 基线推进：`e9bde2520db7e66da840d249b74abb75bb3bb0e9`（2026-11-07T09:48Z）。

### 2026-11-06 — 首轮排查：基线 `498b6419`（2026-11-05 HEAD），吸纳 1 / 丢弃 4 类

- 排查范围：近 30 条提交（2026-10-29 ~ 11-05）。
- **吸纳 1 项**：`gateway: a Chat finish of tool_calls with no call in the stream ends stop (#4944)`——上游纯文本回合末帧报 `finish_reason:"tool_calls"` 且流中零 delta 携带调用，agent 客户端把每个回合当"调用被丢弃"重新 prompt（Hermes 经 magpie 实测三连重发）。移植到本仓**聚合层单点** `collectStreamResponse`（cline/zen/generic/compact/cross_endpoint 全部非流式聚合的收口，比 magpie 的 chatTidy 流式 tidy 更集中）——反向 mend：`tool_calls 无调用 → stop`；既有正向 mend（有调用报 stop → tool_calls）不受影响。测试 2 例（反向改判 + 真调用对照）。
- **丢弃与理由**：
  - `provider: OpenCode key 被拒后 bare 重问目录 (#4900)`——本仓 zen 目录同步（`zenRegistryURL`）本就不带 key（裸问），能力已具备。
  - `gateway: SSE 流中裸 JSON 错误行识别`（Google Code Assist 形态）——触发面不在本仓上游集合（zen/cline/wb 上游均标准 SSE）；本仓透传架构下客户端可见原始字节，聚合路径错误提取另有覆盖。
  - `gateway: 451 审查拒绝换路由组成员 (#5089)`、`回复开始后 filter finish 换成员 (#5075)`——magpie 路由组语义（client sees nothing 的组内换人）；本仓流中哲学为"已流出即终止"（c389701 口径），451 内容审查换 key 无意义（同请求同拒）。
  - `catalog: sora 视频模型识别 (#4954)`、webui/插件/Codex 线程/LiveAgent 等其余 20 余条——本仓对应平台为 vendor 自含（wb 视频端点随 11-05 合并就位）或形态不同，不适用。
- 验证：`go build/vet` 全绿；`go test ./internal/app/` 全绿（含新增 2 例）；全量 `go test ./...` 无失败。
- 基线：`498b6419ffda24b068a6c747d786d829d0ebffa9`（2026-11-05T17:18Z）。下次排查从该哈希之后增量。

## 本地死代码清理

### 2026-11-05 — 全仓清理"为兼容旧版而保留的代码"（11 项）

本节不属于任何上游同步，记录本地兼容层清理。判据一律为「**现网真实数据态验证**」：删除前逐一核对本机 `D:/DockerApp/afree` 与生产 tar 备份（2026-11-05 DR 演练解包 `.tmp/prod-tar-verify/afree`）的实际文件内容，证明兼容分支在两台现役部署上永不再触发。

- **删除项与判据**：
  1. `mergeStateFactsJSON` 的 `traeAccounts` 分支 + `mergeTraeAccountFacts` 整函数（`backup_state_facts.go`）：生产唯一调用点 `admin_backup.go` 四处全部传 `false`（trae 段 2026-11-04 起改走 `trae2apiRestoreBackup`），纯死分支；测试锁死的是生产不走的路径。
  2. `configBackupVersionOK` 收紧到仅 v3（`admin_backup.go`）：接受 v1/v2 无独立代码分支，仅是版本号白名单。判据：项目自述"无存量备份文件"+ 2026-11-05 生产 DR 演练全量重导（v3），两处现役备份均为 v3。**影响：旧 v1/v2 备份文件导入报错**，需先经旧版本程序升级或手工补段。
  3. `workbuddyBackup.Order` 独立段（`admin_backup.go` 导出/导入/字段三处）：顺序 2026-11-03 起已并入 `workbuddy.state` 快照（`stateFile.Order`）。**配套**：发现并修复真缺口——`pool.ImportStateBackupJSON` 原本不套用 order（一直靠独立段撑着），本次把 order 恢复接进 state 快照路径（`setOrderLocked` 从 `SetOrder` 提取锁内核心，事实层无条件套用、未知 uid 忽略、排在 SyncToDir 之后），跨机迁移顺序不丢。
  4. zen 三常量等值迁移（`zen.go` `zenLegacyBase`/`zenStaleBase`/`legacyCompactBuffer` + `loadZenConfig` 三段 + `applyZenRegistryBase` 兜底）：判据为本机/生产 `zen-config.json` 均无 `/zen/v1`、`/inference/v1` 值，buffer 均 80000（新默认）；等值比较零误伤。
  5. `zenSessionEntry.Minted`/`HarvestedAt` 旧字段 + load 迁移分支（harvestedAt→CreatedAt、minted 标记、非法格式替换、stamped 补戳）（`zen_session.go`）：判据为生产/本机 sessions 15 条 minted 全 true、harvestedAt 全部已并入 createdAt（10 条双键残留只是序列化残留，0 条"仅 harvestedAt"）；非法格式运行期由 refreshZenSession 的 403 自愈链路兜底。面板侧 `zenSessionSnapshot.Minted`（格式合法即 minted）是另一结构体的活字段，保留。
  6. `StickyZenIdentity` 孤儿函数（`zen_session.go`）：2026-10-27 起 upstream 调用走 `zenCallIdentity`，全仓生产零调用；注释所称消费者实际走 `zenSessionSnapshotOf`/`zenLiveKeys`。测试改用新夹具 `mintTestZenSession`（已有合法条目不重铸）。
  7. zen `Key` 单 key 兼容 bundle（`zenConfigData.Key` 字段 + `normalizeZenKeys` 单 key 提升 + 面板 GET `key` 字段 + config/update 旧单 key 提交 + 前端 `ocCfgCache.key` 回退）：判据为本机/生产 zen-config.json 均为 keys 数组形态（keys=20），前端同仓同版本发布（旧 JS 窗口≈0）。落盘不再写 `key` 键，旧文件残留按 JSON 未知字段忽略。
  8. 封禁表旧文案归一（`model_blacklist.go` `normalizeBanReason`/`normalizeEntry` + 加载/导入调用点）：判据为本机/生产封禁表各 5 条均无旧中文文案；cline 404 现行写入路径直接写 `BanReasonFeedRemoved`（`proxy.go:1455` 等）。
  9. 前端整平台 `other` kind 继承（`admin_html.go` `ppRulesState`）：判据为本机/生产 `proxy-config.json` 无 `kind:"other"` 旧规则（保存一次即自愈归一）。
  10. `traeMigrateConfigLayout`/`traeLegacyConfigRelPath`（`trae.go`，改 `ensureTraeDataDir` 保目录兜底）：判据为本机无顶层 `trae2api-config.json`、生产 DR 后为全新目录；2026-11-05 迁移落地当日即完成全部部署。
  11. `handleOtherKeysUpdate` 旧 `{slug,keys}` 整体替换形态（`other.go`）：前端唯一调用方只发 `{slug, add}`（`admin_html.go`），无其他调用者、无测试。
- **注释修正（代码已无、注释仍称存在，防误导后续 agent）**：`proxy_health.go`/`proxy_config.go`/`proxy.go` 三处"health 段一次性迁移"注释（迁移代码 2026-11-01 已删）、`other/usage.go` loadUsage 注释、`config_manifest.go` trae 迁移出处注释。
- **保留清单（核实为活代码/防御语义，勿后续误删）**：
  - 缺字段缺省语义组：`PoolEnabled` nil→启用、traeRouting 缺失=启用（"新增身份默认禁用"铁律的存量边界）、`PinProxyPerKey` nil 物化、`account_enabled` 缺键=启用、proxyHealthFile 缺段=空表、wb order nil 回退。
  - `normalizeIdentityHeaders`（cline 版本常量升级对已部署实例生效的机制本体）。
  - 对外协议旧形：裸模型 ID/`opencode/` 前缀解析、wb `cn:`/`global:` 前缀接受——删了断存量 IDE 配置与 combo target，属对外协议稳定面，非项目内部兼容。
  - `blacklistKeyScoped` scope 空=旧键形态（现行"全档封禁"仍写该形态）。
  - trae legacy 备份段拒收护栏（防误判反兼容）、`ProxyExclusions` kind 白名单（防手改垃圾）。
  - vendored 线全部（wb `ErrCount` 迁移、`auth.Parse` 扁平形、trae2api 各兼容点）：删除会持续污染 vendor 三方合并面，不动。
  - `kit.ResolveDataPath` 根目录候选（部署形态兼容，收益/风险比不划算）。
- 验证：`go build`/`go vet` 全绿；`go test ./... -count=1` 28 包全绿；`go test -race ./internal/app/` 3 轮 2 过 1 次既有 flaky（`TestClineModelNotFoundAutoBan`，2026-11-04 worktree 对照已判既有）；`-race ./internal/workbuddy/pool/ ./internal/workbuddy/server/` 全绿。
- 文档同步：`.agents/skills/add-platform/references/backend.md` 备份导入版本口径 v1|v2 → 仅 v3。

### 2026-10-27 — 删除"兼容旧配置文件"的一次性迁移与死字段

本节不属于任何上游同步（四条线本次均未拉新上游），记录本地清理，避免日后误判为回归。

- 判据（必须可复核）：迁移代码只在"新文件不存在"时触发，因此**部署目录里 16 个旧文件名全部不存在**即证明其永不再触发。实测 `D:/DockerApp/afree` 下 `.amd-config.json` / `.or-config.json` / `.other-config.json` / `.th-config.json` / `.trae-config.json` / `.cline-accounts.json` / `.proxy-pool.json` / `.zen-config.json` / `.proxy-health.json` / `.egress-bindings.json` / `.workbuddy-proxies.json` / `.session-secret` / `combos.json` / `.model-blacklist.json` / `.platform-blacklist.json` / `.cline-stream-required.json` 全部 `absent`，对应新文件（`amd-config.json`、`oprt-config.json`、`other-config.json`、`tkhb-config.json`、`trae-config.json`、`cline-config.json`、`proxy-config.json`、`afree-config.json`）全部 `EXISTS`。
- 删除：
  - `internal/app/data_migrate.go` 整文件（`migrateLegacyDataFile`）+ 5 处调用：`initAMD` / `initOpenRouter` / `initOther` / `initTokenHarbor` / `initTrae`。旧文件名 → 新文件名的首启复制已无对象。
  - `migrateGlobalConfigLocked`（`global_config.go`）+ 调用点 + 因此失去唯一使用者的 `strings` import。该函数只在 `afree-config.json` 不存在时执行，且运行在 `globalCfg = defaultGlobalConfig()` 之后，删后首启行为等价（默认配置直接返回）。
  - `migrateLegacyClinePool`（`pool.go`）+ 调用点。`cline-config.json` 已存在。
  - `migrateProxyConfigFileLocked`（`proxy_config.go`，149 行）+ 调用点；`proxy-config.json` 不存在时改为与其它错误分支一致：`f := defaultProxyConfigFile(); saveProxyConfigFileLocked(f); return f`。同步修正两处"见 migrateProxyConfigFileLocked"的注释。
  - `foldProxyAliases`（`proxy_pool_config.go`）：唯一调用者是被删的迁移函数；别名折叠能力本身随代理池拆分早已不再需要。
  - 因此失去唯一使用者的类型：`modelBlacklistFile`（`model_blacklist.go`）、`platformBanFile`（`platform_blacklist.go`）。落盘早已走 `globalConfigData.ModelBlacklist` / `.PlatformBlacklist`。
  - `zenConfigData.SessionRotateMinutes`：字段自 a99d94b 起"装载后零作用，新落盘恒写 0"，属**自证死字段**。Go 的 `encoding/json` 对结构体不存在的键直接忽略，因此旧的 `sessionRotateMinutes` 键不会导致读取报错——"保留字段以免旧配置报错"这一前提本身不成立。
  - `zenConfigData.ProxyAliases`：字段注释引用的清理方 `foldLegacyProxyAliases` 在仓库中根本不存在（`normalizeZenKeys` 也早已没有折叠逻辑），是纯残留。
  - 测试构造 `zenTestConfig`（`proxy_binding_test.go`）中对应的两个字段同步删除。
- 保留（经核实**不是**无用代码，勿在后续清理中误删）：
  - `zenConfigData.Key`（单 key 兼容字段）：生产 `zen-config.json` 里 `key` 非空、`keys` 15 条并存，`normalizeZenKeys`（`zen.go:602-625`）每次加载都用它并回写 `Key = Keys[0]`，面板 GET 也返回该字段——**活代码**。
  - `legacyZenBackup`（`admin_backup.go`）：服务于"导入 2026-10-26 之前导出的旧备份"，旧备份是用户浏览器里的存量文件，不会因部署目录干净而消失。
  - `/admin/api/zen/*` 路径别名（`admin.go:101`）：仍是可访问路由（旧书签/外部脚本），不是配置兼容。
  - 旧 Reason 文案自愈（`model_blacklist.go`）：当前数据已全是统一文案、逻辑空转，但导入旧备份后仍需修，成本 6 行。
  - `proxy.go` 响应里"原字段保留（向后兼容）"：客户端契约字段。
- 验证：`go build ./...`、`go vet ./...` 全绿；`go test ./internal/app/ -count=1` → ok；全量 `go test ./... -count=1` 26 包 ok，`TestChatStreamPassthrough`（既有 flaky，用户已定不修）与 `internal/workbuddy/updater` 的 `TestInstallReplacesRestartsAndRecovers` 失败——后者是测试固件在 Windows 上 `fork/exec wb2api.exe` 报 "This version of %1 is not compatible"，该包不 import 任何 `afree-proxy/internal/*`，与本次改动无因果关系。
- 镜像清理：`afree-proxy` 的 `prod-*` 按创建时间倒序保留最近 3 个（`prod-20261027-36/35/34`），删除其余 33 个；`prod-20261026-12` 因与 `local` 共用同一 image ID，仅 untag 不删层。非 `prod-*` 标签（`local`、`sync-test-20261027`、`refactor3`、`workbuddy-local`、`workbuddy-builder`）未动。
- 生产：镜像 `afree-proxy:prod-20261027-37`（`b48f1f3ab562`，37.4MB）重建 `afree` 容器（`--restart always`、`-p 3457:3457`、`-v D:/DockerApp/afree:/app/data`），env 全量哈希 `9eb6f4999012` 与旧容器逐字节一致（未丢凭据），`Up (healthy)`；`GET /`→302、`GET /v1/models`→200；容器内二进制 `部署默认值` 命中 1 处（Trae v1.0.10 内嵌脚本仍在）。旧容器先 `stop`+`rename afree-bak` 保留回滚窗口，验证通过后删除。

### 2026-10-27 — 清理旧备份导入兼容（`legacyZenBackup`）与 Reason 自愈

上一节把 `legacyZenBackup` 与「旧 Reason 文案自愈」列为保留项。经用户当日确认「导入 2026-10-26 之前导出的旧备份不再需要」，二者转为可删，本节记录删除（不改写上一节原文，保留决策轨迹）。

- 删除：
  - `legacyZenBackup` 类型（`admin_backup.go`）：含 6 个旧代理池字段（`proxies`/`proxyStrategy`/`proxySubURL`/`proxySubCron`/`zenUseProxies`/`workbuddyUseProxies`）与 4 个旧隔离字段（`proxyIsolation`/`backupProxyEnabled`/`proxyExclusions`/`proxyBindCaps`）。`configBackup.Zen` 改用 `*zenConfigData`，`zenBackupSnapshot()` 返回深拷贝。
    **导出的备份 JSON 完全不变**：这些旧字段在 `legacyZenBackup` 里都带 `omitempty`，新备份从不写它们，删掉只影响读取路径。
  - 导入侧旧代理池回落（`backup.Zen.Proxies` 等 → `ProxyPool` 段）。
  - 导入侧旧隔离/绑定回落（`backup.Zen.ProxyIsolation` 等 → `Proxy` 段），`binding := backup.Proxy` 直接取值。
  - `loadModelBlacklist` 里的旧 Reason 文案自愈（把「上游原话」改写为 `BanReasonAuto`）。判据：生产 `afree-config.json` 的 `modelBlacklist` 5 条 reason 已全是标准文案（4 手动 + 1 自动）、`detail` 全空 → 该循环恒不命中，且唯一用途是修旧备份导入后的数据。
- 保留（仍为活代码，勿误删）：
  - `zenConfigData.Key`（单 key 兼容）：生产 `key` 非空、`keys` 15 条，`normalizeZenKeys` 每次加载回写。
  - `/admin/api/zen/*` 路径别名：可访问路由。
  - `proxy.go` 的 `/v1/models` 字段归一化里的「原字段保留」：`normalizeModelEntryFields` 每次请求都执行，语义是**归一化后仍保留上游原生字段名**（如 zen 的 `context`/`output`），让老客户端继续可读，不是兼容旧配置。
- 验证：`go build ./...`、`go vet ./...` 全绿；`gofmt` 干净；`go test ./internal/app/ -count=1` → ok。
- 镜像清理：删除非 `prod-*` 标签 `local`、`sync-test-20261027`、`refactor3`、`workbuddy-local`、`workbuddy-builder`（927MB 构建镜像），各自独立 image ID 均实际删层。删除后 `afree-proxy` 剩 `prod-20261027-37/36/35`（随后部署 prod-38，`-35` 再删，见下条）。
- 文档重构：根 `AGENTS.md` 拆为两份——`AGENTS.md` 只留**跨项目通用规则**（git 纪律、验证要求、换行与工具路径、临时文件、删除判据、工具安装、上游台账格式、禁止死配置、技能同步），新增 `PROJECT.md` 承载**本项目专属事实**（这是什么、平台归属表、三条上游线与 `MERGE.md` 格式、构建与两个已知失败、本地定制清单、生产部署、本仓死配置判据）。`AGENTS.md` 顶部强指向 `PROJECT.md`。`.agents/skills/sync-upstream/SKILL.md` 第 7 条同步改写。
- 生产：镜像 `afree-proxy:prod-20261027-38`（`9c51a324ce9e`，37.4MB）重建 `afree` 容器，env 全量哈希 `9eb6f4999012` 与旧容器一致（未丢凭据），`Up (healthy)`；`GET /`→302、`GET /v1/models`→200；启动日志正常——`Loaded 19 active accounts`、`WorkBuddy subsystem ready: accounts=7`、`model blacklist: restored 5 entry(ies)`（删自愈后读取仍正常）、zen 目录同步 6 新增 / 4 剔除。旧容器 `afree-bak` 验证通过后删除。`prod-*` 保留最近 3 个（`38/37/36`），`-35` 已删。

### 2026-10-30 — 镜像 tag 口径统一（prod-* 退出本机）

本节不属于任何上游同步，记录本地镜像口径决策（用户 2026-10-30 指示），避免后来者被历史 `prod-*` 文案误导。

- **历史（本节以上各行原文不改）**：2026-10-27 之前本机镜像用过两套 tag——`prod-*`（部署本机测试容器时打）与 `test-*`（容器验证时打），两者其实都跑在同一台本机的 `afree` 容器上，命名分歧是历史沿革不是角色差异。真正语义上的「生产镜像」只有 GHCR 的 `ghcr.io/xd88dx/afree-proxy:latest`（CI 从 main 构建发布，iStore 自行 pull），从未在本机打 tag。
- **新口径（2026-10-30 用户定）**：本机构建一律打 `test-YYYYMMDD-HHMM`，不再打 `prod-*`。判据：本机容器跑的就是测试镜像（PROJECT.md §6「判断生产看流量」），`prod-` 前缀只属于 CI/GHCR 发布语境。
- **清理**：本机 `afree-proxy:*` 标签按创建时间倒序保留 7 个（用户定，从 3 提到 7；`PROJECT.md` §6 已同步改写），删除其余 15 个（`prod-20261028-2..20261030-3`、`prod-20261029-1..4`、`fix-20261029{,b}`），实际删层 42 步。保留：`test-20261030-1724`（当前 `afree` 容器在用）、`prod-20261030-8/7/6/5/4`、`test-20261030-4`——保留的旧 `prod-*` 标签仅是还没轮出窗口的历史镜像，不代表恢复 `prod-*` 命名。
- **文案更正范围**：`PROJECT.md` §6 保留数与口径；本节。`MERGE.md` 以上历史行按「台账只追加不删改」保留原文，其中「生产:镜像 prod-…重建容器」等表述按今天的口径理解即为「本机部署镜像 test-/prod-<tag>」。记忆侧 `afree-prod-deploy` 已同步改写。

### 2026-11-03 — afree 本地补丁：wb 池状态/实测台账进配置备份（三层口径）

本节不属于上游同步，记录 vendor 树（misakano 线）上的 afree 本地新增，供下次 sync_workbuddy 三方合并时核对保留清单。

- 背景：用户定「导出 = 容器全部数据（全新容器导入 → 一模一样）；导入时配置态与账号事实总是应用、本机统计受勾选控制；配置 hash 只盯配置态」。wb 的 state.json/usage.json 此前完全不在备份里。
- vendor 树新增（均为 afree 本地文件/函数，上游没有）：
  - `pool/accountfacts.go`：`StateSnapshotJSON()`（全量快照，与 state.json 落盘同形态）与 `ImportStateBackupJSON(raw, includeStats)`（账号事实总是应用、token 用量/成功失败计数/调度游标仅 includeStats 时应用、uid 不在池中丢弃）；`entry.applyAccountFactsLocked` 承载事实字段恢复与惰性清洗。
  - `usage/usage.go`：`Recorder.SnapshotRaw()` / `Recorder.ImportRaw(raw)`（实测台账备份往返）。
  - `pool/persist.go`：`applyAccountsLocked` 重构为「事实段（applyAccountFactsLocked）+ 统计段」两段恢复——本地/Redis 快照加载行为不变（纯重构，测试全过）。
- app 层接线：`workbuddyBackup` 增 `state`/`usage` 段；`importWorkbuddyBackup` 增 includeStats 参数；cline/zen 事实合并函数；五平台（trae/amd/or/th/other）JSON 级事实合并 `backup_state_facts.go`。
- 装配层无新配置键。不采纳项：无（纯新增）。
- 验证：`go build ./...`、`go vet ./...` 全绿；`go test ./... -count=1` 29 包全过；本机容器实机导出（version 3）含 workbuddy.state（15 账号）/usage（218 桶）/state 八域。

### 2026-11-15 — 本地平台删除：AMDCloud 与 TokenHarbor 整体摘除

本节不属于上游同步，记录本地平台全链路删除（用户 2026-11-15 指示，双平台各一个 commit 便于部分回滚）。本文以上历史行原文不改。

- 删除范围：`internal/amd/`（9 文件 2417 行）、`internal/tokenharbor/`（10 文件 ≈1967 行）、`internal/app/amd.go`（581 行）、`internal/app/tokenharbor.go`（579 行）；app 层手术 33+17 文件（路由注册 10+10 条、网关前缀路由、/v1/models 合并、备份段、代理绑定/冷却/黑名单/走池开关、combos 白名单、数据清除）；前端 `admin_html.go` 双平台全套（nav/仪表盘/tab 页/弹窗/i18n/JS 注册表）；测试 14+9 文件；`.gitignore`、`egress_probe.py`、`i18n_audit.py`、`ReservedPrefixes`（"amd:"/"tkhb:" 一并删除）。
- 删除前凭据已导出明文备份至 `D:/下载/afree-amd-keys-2026-11-15.txt`（10 key）与 `afree-tkhb-keys-2026-11-15.txt`（25 key）。
- 兼容口径（用户定）：旧备份文件中的 `amdcloud`/`tokenharbor` 段导入时静默忽略（JSON 反序列化天然丢弃未知字段，不留兼容代码）；运行时旧数据只清数据不加代码兼容；vendor 线（workbuddy/trae2api）注释不动。
- 保留清单：`MERGE.md`/`aoci.code.txt`/`.aoci` 历史认知条目按各自台账口径处理；`workbuddy/panel.go` 中提及 amd/tkhb 的注释保留（vendor 三方合并线，不为一条注释登记补丁）。
- 验证：`go build ./...`、`go vet ./...` 全绿；`go test ./... -count=1` 41 包通过（唯一失败 `TestZenForbiddenGateStampsAndClears` 为删除前既有基线失败，与本次无关）；gofmt 干净；amd/tkhb 词边界全仓扫描代码层 0 残留。commit：`c087369`（AMDCloud，65 文件）、`48d9a86`（TokenHarbor，54 文件）。

### 2026-11-16 — 本地平台删除：OpenRouter 整体摘除

本节不属于上游同步，记录本地平台全链路删除（用户 2026-11-16 指示）。本文以上历史行原文不改。

- 删除范围：`internal/openrouter/`（8 文件 ≈2083 行：client/config/config_test/models/pool/usage/catalog_client_test/uncool_test）+ `internal/app/openrouter.go`（691 行）+ `internal/app/openrouter_egress_test.go`，合计 10 文件 2774 行；app 层手术：admin.go 路由注册 12 条、proxy.go 分发分支与 /v1/models 合并、cross_endpoint.go 归口分支、model_blacklist/platform_blacklist/platform_routability/combos 白名单与分支、admin_backup.go 备份导出导入段（configBackup.OpenRouter / stateBackup.OpenRouter / KeepEnabled["oprt"]）、backup_state_facts.go、admin_data.go 清空端点、logs.go 路由计数、proxy_binding.go 注入 scope 分支、proxy_health.go 传输层判定、platform_proxies.go resolver 注入、proxy_pool_config/proxy_config 走池开关字段（`oprtUseProxies`）、keypool_observer 注释口径；前端 admin_html.go 全套（nav/仪表盘卡/统计卡/走池下拉/combo 平台项/tab 页/key 弹窗/i18n 词条/JS 注册表/拖拽注册/comboModels 分支）；测试 12 文件；`.gitignore`、`egress_probe.py` 探测目标、`i18n_audit.py` 产品名豁免、`other/config.go ReservedPrefixes`（"oprt:" 一并删除）。
- 数据文件保留原样：`D:/DockerApp/afree/oprt-config.json`（key 池）与 `oprt-state.json`（若存在）未动——本次只删代码；旧备份文件中的 `openrouter` 段导入时静默忽略（JSON 未知字段天然丢弃，不留兼容代码，与 amd/tkhb 同口径）。
- 技能文档同步：add-platform 的 key 池克隆锚点 OpenRouter 移除后，四件套克隆配方改以 internal/other 的单子平台形态为参照（Other 是唯一存活的同构 key 池平台）；audit-availability 凭据盘点/Test 端点契约表收敛；frontend.md nav 现状收敛为十个。
- 验证：`go build ./...`、`go vet ./internal/...` 全绿；`go test ./... -count=1` 除 `internal/workbuddy/panel` 的 `TestLogStoreBackfillNewestFirst`（vendor 同步 d06cacd 引入的既有失败，已登记 PROJECT.md §4）外全过；i18n_audit.py 五遍清零。工作区另含先前会话未提交的 trae 迁移与 or→oprt 消歧改动（本删除在其之上进行，未回退）。

### 2026-11-16 — vendor 测试修复：logstore_test.go 时间炸弹（CI Vet job 三连红根因）

本节不属于上游同步，记录 vendored 测试手工修复（改动随 PRESERVE_RELATIVE 的 86 文件清单保留，re-vendor 冲突时按 ours）。

- 现象：dabe004/2662a80/153bd0a 三次 CI 的 Vet job `Test (shuffled)`（`go test ./... -shuffle=1`）均失败于 `internal/workbuddy/panel TestLogStoreBackfillNewestFirst`（回填条数 3 want 4），Docker job 被 skip。
- 根因（本地 TempDir 内实测）：logstore_test.go 写死 2026-11-08/09 日历日期；`cleanup()` 按 `now − retentionDays(7)` 删除过期文件，真实时钟走到 2026-11-16 后，测试第二次 `NewLogStore`（模拟重启）把 11-08 文件（距今 8 天）当过期日志删掉，11-09 恰好压线存活 → Backfill 只剩 3 条。d06cacd 同步后（11-12）测试日期尚未过期故未立即暴露，属上游测试自身的时间炸弹，与 vendor 同步内容无关。
- 修复：`relDay`/`dayTSRel` 相对日期 helper，同文件四处写死日期（含次日将炸的 TestLogStoreRotatesOnMaxBytes 手工 cleanup 用例）一并改相对时钟；实现侧（启动清理过期文件）行为正确未动。
- 验证：panel 包顺序 + `-race` 全绿；`go test ./... -shuffle=1` 两轮 41 包全过（CI 同命令）。

### 2026-11-16 — CI Vet job Test(race) 首跑暴露：后台目录同步 goroutine 跨测试竞争 pool 全局

- 背景：Test (shuffled) 修复后 Vet job 首次跑到 Test (race) 步骤（此前始终被 shuffled 失败挡住），Linux runner 抓到 DATA RACE：`TestAdminAccountNickname` 裸写包级 `pool` vs `TestServedGateRejectsWorkbuddyImageModel` 遗留的 `ensureModelsFresh → go syncModelsOnce()` 后台 goroutine 锁内读（`loadPool`）。
- 修复①：`models.go` 新增 `modelsSyncSuspended` 挂起开关（`main_test.go TestMain` 置位，与 `kit.SuspendFlushersForTest` 同模式）——`ensureModelsFresh` 测试态不再起无停止路径的后台同步 goroutine；显式同步与生产 ticker 不受影响（model_blacklist_test 曾各自预填 modelsLastSync 点状防御，同诉求佐证）。
- 修复②：本机 -race 循环 15 轮另抓到 `swapReqLogSink` 的 `t.TempDir()` 与异步落盘单写协程补写的 RemoveAll 竞态（与 main_test.go 记录的 CI 同型三例同源）——改用带重试清理的 `testDataDir`。
- 验证：app 包 -race 连续 6 轮全绿；`go test ./... -shuffle=1` 两轮 41 包全过。

### 2026-11-16 — 面板 JS 语法损坏修复（登录后面板卡死无反应）

- 现象：登录后面板「卡死」——所有点击无反应、仪表盘数据全 "-"。浏览器实测定位：面板主脚本整体未执行（`typeof loadStats === 'undefined'`），静态 HTML 正常渲染，属脚本块语法错误使整块失效。
- 根因（三处，均为上一会话 or→oprt 消歧/th 清理的删除操作留下，非本次 OpenRouter 删除引入——39e56e7 之前 dabe004 就已有其中一处）：①`BIND_TBODY` 对象字面量删除 `or:` 行时连闭合 `};` 一起丢失；②`banModel` 的 refresh 分支链丢 `if` 行留孤儿 `else`（dabe004 时已是孤儿 `else if`，or→oprt 消歧引入）；③loadProxyPool 里 `ppOr` 块删除后残留三重 `try {`。
- 修复：补全 `BIND_TBODY`（含 other）、`banModel` 改 `if (btn.dataset.refresh === 'zen') loadOcConfig(); else loadModels();`、三重 try 合一；顺带清理 loadStats 两个空壳 try 残骸。
- 验证判据（新增）：改 admin_html.go 的 JS 后用 `node --check` 对提取的 script 块做语法检查（提取脚本见台账历史）；浏览器端到端——登录后 10 tab 逐个切换、dashboard 四卡数据加载、零 JS 错误。

### 2026-11-30 — 审计修复（vendor 树）：本地配额降级链耗尽的放行漏洞

本节不属于上游同步，记录 vendor 树（misakano 线）上的 afree 本地修复，供下次 sync_workbuddy 核对保留清单。

- 背景（d46c53b..HEAD 复审发现 A）：`internal/server/handler.go` 的模型限流本地强制（`h.cfg.ModelLimits`）中，ActionDegrade 分支的降级循环在 `break` 退出后直接落回选号派发，未复查最终 `d.Action`。三种退出路径会让超额的 `curModel` 被静默放行：①降级目标自身也超限且无可用降级链（`ratelimit.DecisionOf` 已返回 `ActionHold`）；②目标被黑白名单挡/已试过（`break` 时 `d.Action` 仍是 `ActionDegrade`）；③级数用尽仍是 `ActionDegrade`。与 `internal/ratelimit/view.go` 的 `DecisionOf` 注释「degrade 但没有任何可用降级链时降级为 hold：宁可明确报错，也不让设了限流却照旧放行把预算悄悄烧穿」直接矛盾。
- 修复：把 hold 的 429 响应抽成 `hold := func(d ratelimit.Decision)` 闭包（初判 hold 与循环后复查共用同一输出，Retry-After/文案不变）；ActionDegrade 分支在 for 循环后追加 `if d.Action != "" { hold(d); return }`——任何非空残留动作（hold 或仍 degrade）一律按 hold 拒绝。`curModel` 由 `applyFallback` 在循环内更新，闭包按引用捕获，拒绝时命中的是最后一个超额模型。
- 文件：`internal/server/handler.go`（PRESERVE_RELATIVE 登记项，re-vendor 按活树字节保留）。`afree_bridge.go`（EXTRA_ROOT_PRESERVE）新增 `RatelimitPolicy = ratelimit.Policy` 类型别名，供主 module 备份段（`internal/backup/backup.go`）反序列化 `model_limits.json` 原文后经 `Tracker.Save` 校验落盘。
- 无新增配置键、无上游 API 变化。验证：`modules/workbuddy2api` `go build ./...`/`go vet ./...` 全绿（详见本节所属审计报告）。

### 2026-12-07 — 独享平台（BACKUP_NODE）：多实例按角色隔离平台接入

本节不属于上游同步，记录 afree 本地部署能力（多实例只允许一个实例碰某些平台）。

- 需求：平台只允许单实例在线（多实例登录/签到会互踢）。新增实例角色开关 `BACKUP_NODE`（默认 false=独享实例）+ 面板「独享平台」列表（`afree-config.json` `exclusivePlatforms`）。
- 语义：备用实例（true）上列表内平台**完全不存在**——目录逐段跳过（含 loomy 冷缓存拉取这类会打上游的段）、请求 404、面板页签/仪表盘卡片隐藏、管理 API 404、catalog refresher/freepi credits/四 vendor 平台维护调度零上游调用。判定包 `internal/exclusive`（`IsHidden`），`adminHiddenGuard`/`HiddenPlatformOf`/`servedModelEntries`/各 Start 条件共用。
- 实时性：保存列表立即生效（catalog/credits 每轮判定）；运行期新隐藏的 workbuddy/traework/xhxwork/loomy 子系统由 `exclusive.SetChangedHook` → `Stop()` 立即停后台。重新启用需重启进程（面板文案已注明）。
- 备份：导出/导入新增 `exclusivePlatforms` 段。
- 测试：`internal/exclusive`（判定/持久化/校验）、`internal/app`（入口 404 不进 handler、管理 API 闸、GET/POST 往返）；`go test ./...` 全绿。


## CodeArts

### 2026-12-30 — 副线 75c33e8 → 1ba0f5e（33 提交，CodeArts 文件零改动；通用项吸纳 1 处经 magpie 取证）；主线未移动（62e8b30）

- 副线 iJetLi/dsh-providers-hub：src/codearts-* 与 CodeArts 测试零改动。33 提交为 TeleAgent 新渠道（新平台，未经用户下令不立线）、jet-hub-auto 窗口预过滤/超窗改道（dsh 聚合器内部路由，本仓有自己的选号/对冲）、Token 账本渠道名/虚拟渠道去重（dsh 宿主 UI）、marvis 身份句（本仓无该平台）、buddy 套餐行文案、trae U002 两道闸门（闸门①本仓已补槽位，闸门②规模门已吸纳，见 TraeWork 节）、SSE 工具配对逐调用保留 + 流式工具首帧 id/name 不重发（dsh 自身 Anthropic→OpenAI 转换形态；本仓 CodeArts 上游本就是 OpenAI 形状透传、网关 Anthropic 转换无同形整批清空/首帧重发代码，零吸纳）。
- 通用项吸纳（magpie 09a4072c5 取证）：DevEco/CodeArts 会话开太快回 "New session request rate exceeded"（type=UserSessionLimitExceeded），classifySSEError 此前不认 rate exceeded 搭配、内嵌形态落 502 按上游故障罚号；新增 isRateExceededMessage（afree_magpie_logic.go）判 429 软限流，裸 exceeded 额度文案不误判；接线锚点登记 vendor_codearts.py PATCHES 并实测存在。
- 验证（InstaBox）：GOALL build/vet 全绿；go test $GOALL 92 包 ok，2 包失败均为既有时序（wb scheduler 余额 429 退避单跑/干净 HEAD 同挂、整包复跑过；trae upstream keepalive 干净 HEAD 同挂）；相关包 -race app/workbuddy/traework/wb upstream+panel/trae server/codearts 两包过，wb scheduler race 首跑 time.Local 测试竞态+余额用例时序（干净 HEAD 对照同类）；三审计 0 缺口（端点 180 路由）；gofmt 干净。未测：CodeArts 真机 rate exceeded 触发。

### 2026-12-28 — 副线 64decde → 75c33e8（65 提交，零吸纳）；主线未移动（62e8b30）

- 副线 iJetLi/dsh-providers-hub：65 提交全为 qwenwork（任务中心只读/今日进度）、doubao、modelscope、trae、buddy/lobsterai 序列化器与 dsh 宿主面，src/codearts-*.ts 与 CodeArts 测试零改动，无 CodeArts 协议逻辑增量。通用项逐条对照：纯 reasoning 半截消息不发 content:'' 与字符串 content 保正文（7673488f/2488d94a）落在 dsh 的 buddy/trae/openai-compat 序列化器，本仓对应面为 WB vendor（已有 11151 空内容 fail-fast 不罚号）与 trae vendor，非 CodeArts 缺口；trae create_agent_task 补 X-Helios/X-Medusa（23687763）本仓 traework vendor wire.go 已有两头；modelscope 空 tools 省略（27d3bb16）本仓无该平台。零吸纳，基线推进至 75c33e8。

### 2026-12-26 — 主线 4047d1ff7 → 62e8b30（1 提交纯文档，零代码吸纳）；副线 4dc6ecc16 → 64decde（77 提交，零吸纳）

- 主线 HITZY2002/codearts2api：仅 62e8b30 一提交，README 区分 server 默认/example 设置/部署模式，internal/ 与 config.example.json 零变化，vendor 树无代码可吸纳。不跑 vendor_codearts.py 重建（其锚点补丁不完整、re-vendor 前须人工核对本节，见立线条目；无代码变化时重建只会丢手工改动）。基线推进至 62e8b30。
- 副线 iJetLi/dsh-providers-hub：77 提交（trae/buddy/doubao/qwenwork/autoclaw 等其他渠道与 dsh 宿主面），CodeArts 相关仅 src/codearts-vision.ts 增 analyzeImage 识图工具全局开关的宿主注册/注销机制（ce8710b/66c6bc8，dsh tool registry 面），非 CodeArts 协议逻辑，本仓无对应消费面，零吸纳。基线推进至 64decde。

### 2026-12-25 — 立线：主线 4047d1ff7 + 副线 4dc6ecc16

- 主线 `HITZY2002/codearts2api`（MIT，Go）vendor 进 `modules/codearts2api/`（module `codearts2api`，根门面 `afree_bridge.go`，重放脚本 `scripts/vendor_codearts.py`，LIVE_PRESERVE 登记 afree 自有文件）。基线 `4047d1ff7`（2026-12-08 最后推送）。
- 副线 `iJetLi/dsh-providers-hub`（MIT，TypeScript，依托 dsh 宿主）基线 `4dc6ecc16`：不整树嵌入，CodeArts 协议逻辑逐项对照复刻进 Go 侧（主人定：主线停顿，代码主要参考副线，副线有的主线都要有）。吸收项：官方 IDE UA 与 WAF 拒发分类、TM 业务码精确分类（数字边界）、enable_thinking/effort 档位/max_tokens 默认 32000 钳制 65536/user_prompt、benefit 双向自愈与领取 60s 去重+确认门禁、refresh_token JWT 身份显示名、上下文窗口静态表+具名兜底 524288 与 kimi-k3 窗口源不进目录、图片能力覆盖表与 analyzeImage 两段式识图、model_desc 零宽过滤与倍率/图片能力透传、积分耗尽/benefit 日额度换号、代理拒发与签名瞬态重试分类。丢弃项：dsh 宿主形态（subagent 接线、aggregate 排序、无痕窗口接线）不照搬，原则落到 afree 形态。
- 本地定制保留：per-账号出口绑定（client 工厂注入、fail-closed）、反代开关选号过滤、新增身份默认禁用、ONLY_ROUTER/独享隐藏停维护调度、benefit_auto_claim 默认开可关（触发吸收副线克制门禁）。
- 宿主装配：域包 `internal/codearts/`、Descriptor/Dispatch/Combo/目录段/reqlog 桶、绑定热重载、备份段、failover 改绑、catalog refresher、前端七板块（菜单在 TraeWork 上方，前缀 `cdart:`）。
- 验证：GOALL（含 codearts2api/...）build/vet/test 全绿；race（app/gateway/codearts/vendor）全过；i18n/endpoint/facade 审计 0 缺口；本地起服务实测 admin 200、codearts accounts/config/models API 正常、中文面板截图核对菜单位置与配置区。未测：真实账号登录、真实 chat、真实 benefit 领取/签到/积分（凭据相关，待主人联调）。

## dsh 副线（CodeArts / Trae / Loomy / Raccoon）

### 2026-12-30 — 副线扩围（基线 1ba0f5e 不变）+ Raccoon 三项 / Trae 一项吸纳

- 扩围：主人批准 `iJetLi/dsh-providers-hub` 从 CodeArts 单家副线扩大为 CodeArts / Trae（traework）/ Loomy / Raccoon（xhxwork）四家副线（同一基线、同一条定时比对线，只扩 diff 审计范围至 `src/{codearts,trae,loomy,raccoon}-*` 及相关共享文件）。依据：该仓 12 月渠道文件提交量 trae 39 / loomy 13 / raccoon 8 / codearts 3，原口径只看 codearts 文件漏掉大头。PROJECT.md 上游同步节、基线脚本标签与同步任务体已同步更新。
- Raccoon 登录链修复（真缺口）：旧扫码形态已死——承载页 `/login/mp` 浏览器直开 404、旧轮询端点 `login_with_qrcode_code` 对任意自造 code 恒回 pending（巴黎时间 2026-12-30 实测复核：404 / IAM 签发 OK / 旧端点 pending）。按 dsh 2026-11-14/15 取证改 IAM 票据形态：`POST /api/iam/v1/auth/mp/qrcode` 签发、`scan_path`+`source=platform` 拼二维码、`POST …/qrcode/login` 轮询，401 `AUTH_QRCODE_INVALID` / 410 `AUTH_QRCODE_EXPIRED` 为终态重签，5xx 仍降级 pending。IAM 令牌（JWT iss 以 /iam 结尾）调业务 API 前先 `POST {auth}/iam/confirm`（按 token 去重、失败不阻断），接线在 GetUserInfo / ChatStream / 余额查询三处。qrlogin.go 整文件登记 LIVE_PRESERVE（上游版是已失效旧形态，re-vendor 不得覆盖）。
- Raccoon 每日积分触发器（真缺口）：dsh 2026-11-15/16 三账号跨日复验推翻本仓「服务端 00:00 自动发、无客户端开关」旧认知——触发器是 `GET /api/web/office/v3/setting_info` 按天幂等。CheckinClaim 改为先触发结算（弹窗积分计入台账）再领桌面登录奖励，两腿都失败才报错，最终仍由 scheduler 流水/余额复核定论；「流水从无 daily_grant 判未开通」改为触发后仍无才判。相关误导注释（client.go/account.go/scheduler.go）一并修正。
- Raccoon 200109 账号级封禁（真缺口）：dsh 2026-12-24 真机取证「检测到异常调用行为，当前账号已被临时限制使用 [200109]」为整号风控。此前不认此码，HTTP 形态误记 session 失效累计禁用、流内落 ErrNone 不换号。新增 ErrAccountBlocked：Classify/classifyErrorText 先于 401/403 与内容拒绝判定（结构化码或双强措辞共现，否定句不认），handler 换号 + 账号级硬冷却（plan_credit 同档 12h），不记 session 失效、不写逐模型冷却。
- Trae 上下文闸门估算（真缺口）：同日首版 U002 规模门按文本字节 ≥500KB 判，中文长会话（12 万字约 36 万字节）漏判。按 dsh 口径改保守 token 估算（CJK/宽字符 1 token/字、其余 4 字符/token、每消息 +2、tools 声明计入，阈值 110k），且 U001/U002/无 U 码 access_rejected 一律按规模判定（U 码不能区分准入与超窗，dsh #329 二分实测）；小 prompt 准入拒绝仍走原路径不误报超长。
- Loomy 零吸纳（证据未定）：dsh #249 称 `/models` 按账号下发、目录外模型被静默改写，本仓现口径是任一账号拉一份全局目录且代码注释称全局目录，两边结论冲突；无真实账号逐号比对前不改选号。已有防线：strict 目录外模型 404 拦截 + 响应 model 不符日志告警（`[model] ⚠️ 上游回落`）。微信扫码登录本仓没有（只有短信），是否补待主人使用习惯确认。Trae 1024 抽奖活动季节性窗口已过，不常驻吸纳。
- vendor 登记：xhx 新增 afree_dsh_logic.go（upstream+pool）与 qrlogin.go/test 整文件 LIVE_PRESERVE；旧文件接线锚点由 vendor_misakano_panels.py `apply_xhx_dsh_logic` 重放（magpie 之后调用），已实测当前树幂等、干净 HEAD 树 fresh replay 与活树逐字节一致。
- 验证（InstaBox）：GOALL build/vet 全绿；`go test $GOALL -count=1` 93 包 ok，1 包失败为 workbuddy updater 自更新集成用例（干净 HEAD 同环境同挂、与本轮改动无关）；相关包 -race（xhx upstream/server/scheduler/panel、trae server、internal/xhxwork、internal/traework）全过；三审计 0 缺口（端点 180 路由）；gofmt 干净。未测真机：IAM 扫码全链路扫码确认、setting_info 真实账号触发到账、200109 真机触发、Trae 中文长会话 U001/U002 真机触发、Loomy 账号级目录逐号比对。
