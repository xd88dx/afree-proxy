# 前端板块详解（panel 共享骨架 + 各平台包 panel_tab.html 片段，P5 拆分）

面板 = Go 反引号字符串 `const adminHTML`，内含 CSS/HTML/JS。改完必须重建镜像才能浏览器验证。

## 1. i18n 机制(每次改文案都涉及)

- 字典:`const I18N = { '<key>': { en: '...', zh: '...' }, ... }`(2026-11-08 起;旧形态"键=英文源文、值=中文"已废弃)。LANG=zh 时 `T('key')` 取 zh。
- 三条翻译路径:`i18nSubtree` 的 TreeWalker 逐**文本节点**匹配(trim 后整节点)、`i18nAttrs` 管 `title`/`placeholder`(专属键走 `data-i18n-title`/`data-i18n-placeholder`)、`T()` 管 JS 动态串。
- **硬性规则(2026-11-09 用户定,违反即视为未完成)**:
  - 新增/修改的面板文案必须走 i18n,并在同一个改动里补词条;禁止裸英文进界面。
  - 纯文本节点:加 `data-i18n="<slug>"`,或让节点原文精确成为词典键。
  - **含内联标签的段落(`<code>`/`<b>`/`<a>`/`<span>` 混排):必须用 `data-i18n` 属性键**。TreeWalker 逐文本节点匹配,内联标签把句子拆成几段 → 用文本节点键**永远翻不出来**(本仓反复出现的漏译形态)。
  - 带超链接的段落:拆成「`<span data-i18n=前缀>` + 保留 `<a>` + `<span data-i18n=后缀>`」;整段 `data-i18n` 会 textContent 覆盖、把链接吃掉。
  - `<option>` 选项文案也在元素上加 `data-i18n`,别只靠文本节点匹配。
  - JS 拼接的动态串(toast/textContent/innerHTML 片段)每个文本片段单独包 `T()`,键与调用逐字符一致。
  - 新词条用**语义 slug**(如 `account_rotation_strategy`),不要拿整句英文当键——标点一改就静默失配。
  - 字典键结尾不能带空格——HTML 需要可见尾随空格时用 `&#x20;`。
  - `egComboHTML(kind,id,slot,value,title,disabled)` 的 title 参数**原始透传**,调用方必须传 `T('...')`。
  - 静态文案与 JS 动态串同文案时共用同一词条(先查重再加)。
- 允许不译:model id、key 前缀、纯示例值(`0.5`/`22`/`4096`)、单位、纯技术标识、域前缀名(`twcn:`/`wbcn:`)、reasoning 档位(`xhigh`…`minimal`)、产品名(`Token Factory`)。
- 提交前必须跑(退出码非 0 = 有缺口):
  ```bash
  python scripts/i18n_audit.py           # 五遍:T() 键 / data-i18n 键 / 含内联标签的文本块 / title·placeholder 裸英文 / 静态叶子文本裸英文
  python scripts/i18n_reverse_audit.py   # 孤儿候选(仅参考,勿直接删:动态 T(变量) 在用)
  ```
## 2. 导航菜单 + 标签页

- 导航项：`<div class="nav-item" data-tab="xxx"><span class="nav-ico"><svg…/></svg></span> 英文名</div>`。现状十三个：dashboard/accounts/opencode/workbuddy/other/freepi/traework/xhxwork/loomy/proxypool/settings/combos/logs（amdcloud/tokenharbor 已于 2026-11-15、openrouter 已于 2026-11-16 删除）。svg 用 24×24 简笔几何图形，风格与现有一致。
- 页面体：`<div id="tab-xxx" class="tab-panel" style="display:none">`；首个面板 dashboard 不带 display:none。
- 切换：nav 点击委托 `switchTab`（惰性加载：首次进入时 loadXxx——**新平台的 load 调用要加进 switchTab 的 if 链**，如 `if (name === 'other') loadOtherConfig()`）；`restoreTab` 从 location.hash 恢复（`_('tab-'+h)` 元素存在即白名单，非法回落 dashboard）。**hash 恢复必须在所有 const 声明之后执行**（TDZ 坑：`WB_API_PREFIX` 这类平台 const 若未初始化会报错）。
- 仪表盘八卡：`.dash-grid` + `.dash-card`（可点击跳转平台页，id 形如 `dashCline/dashFreepi/dashOc/dashWb/dashLoomy/dashXhxwork/dashTraework/dashOther`）+ 请求统计卡（`reqCline/reqFreepi/reqZen/reqWb/reqLoomy/reqXhxwork/reqTraework/reqOther`，数据来自 `/admin/api/request-stats`——后端 logs.go 的 per-route 计数要为新平台加分类桶）。`loadStats` 10s 轮询仅仪表盘可见时执行。

## 3. 账号列表 + 暂存编辑体系

- 表结构：手写 `<thead>`（列含 title 说明）+ `<tbody id="xxxBody">`；行由 `loadXxx()` 以 innerHTML 模板渲染，**所有插值过 `esc()`**；uid 展示 `id.slice(0,10)+'…'`，完整值进 title。
- 凭据表包进折叠容器（2026-11-23 用户定，八平台统一；2026-12-12 文档审计订正）：`<details class="cred-fold" id="credFold<Xxx>" open><summary><span data-i18n="credential_list">Credential list</span></summary>` 紧跟 section-body 开标签包住 `.table-wrap`，`</details>` 落在表格与页脚按钮排之间（按钮排保持常显）；开合态由共享 JS 记忆到 localStorage（`credfold.<id>`），新平台照样包裹即可、无需另写 JS。
- 暂存编辑三件套（新列/新交互必须接线）：
  1. 快照变量：`accSnapshot` / `keySnapshot` / `wbSnapshot` / `mkSnapshot[<x>]` / `otherKeySnapshot`（key 池平台另配 `<x>CfgCache`，仅 zen 有 `ocCfgCache`——other/freepi 无）——loadXxx 时记录已保存态（代理绑定主/备 + 启用布尔）。
  2. 脏标记：`markRowDirty(row, kind)` 加 `.tr-dirty` 黄底 + 保存按钮 `.dirty-hint`；`clearDirtyMarks(tbodyId, btnId)` 复位。
  3. 保存：四张凭据表（wb/acc/misakano×3/KEY_TABLE×3）共用 `saveRowsSkeleton(spec)` 骨架（2026-12-06 A4 收敛）——各表保留行级 diff/POST 逻辑，骨架统一计数/清标/toast/重载。
- **两张共享 JS 注册表**（新平台必改，漏一张即功能静默失效）：
  - `KEY_TABLE`（`internal/panel/html.go` 的 `const KEY_TABLE`）：zen/other/freepi 三张 key 表的 stage/clear/save 差异声明——新 key 池平台加一行 spec。
  - `PLATFORM_SPECS`（`internal/panel/html.go` 的 `const PLATFORM_SPECS`）：8 张表的 keep/ban/tbody 平台键单一事实源（派生 EG_KIND_TO_PK/BIND_TBODY/REORDER/BLACKLIST/PLATFORM_BAN_BASE）——新平台加一行。
- 启用（Pool/路由）列放表格**最后一列**（横向滚动区内；自动化测试对离屏元素要用 evaluate dispatchEvent）。
- 空态统一词条：`'No accounts yet' → '暂无账号信息,请添加'`。

## 4. 操作按钮区域布局（用户明确的版式约定）

- **页脚三区**（表格下方一行 flex space-between）：
  - 左：添加入口（btn-primary）——弹窗模式（`accAddDialog`/`zenKeyAddDialog`/`traeAddDialog`/`orKeyAddDialog`/`amdKeyAddDialog`/`thKeyAddDialog`/`otherKeyAddDialog`/`wbAddDialog` 样式族；Other 另有 `otherPlatformDialog` 建子平台），单输入 `credPayload` 自动识别（sk_ 前缀 = API key，否则 refreshToken），可带可选邮箱；textarea 逐行批量（合并去重后全量提交，提交后新 key 走默认禁用）。**key 池平台的添加弹窗没有"描述"输入框**（2026-10-11 UI 约定：只有 key 列表 textarea）。
  - 中：批量操作组——一键启用/一键禁用（`stageAllAccountsPool` / `stageAllKeysRouting` / `stageAllWbPool`，只改 DOM 进暂存）、清空代理（暂存清绑定+全部置禁用，confirm 文案注明"点击保存后生效"）、批量测试（串行 POST `/test` 接口，按钮显示 i/n 进度，汇总 toast，分隔符 `T(', ')`）。
  - 右：复位（btn-warn 琥珀黄，= clearDirtyMarks + loadXxx）+ 保存（btn-primary）。
- **顶部操作行**（section-body 顶部 flex space-between）：左 = 重操作入口（如任务中心/全部刷新），右 = 直接执行类（全部签到/宠物巡检等）。
- 已知既有行为：420px 窄屏页脚右区会溢出（各平台同款），非新引入 bug。
- CSS 约定：`.btn/.btn-sm/.btn-primary/.btn-warn/.btn-danger`；弹窗头/体/脚 `wb-dialog-head/body/actions`。

## 5. 平台设置表单（wbConfigForm 模式）

- 结构：`<form id="wbConfigForm">` → `.wb-config-grid`（两列）→ `.wb-config-group`（h3 分组）→ 字段两种形态：
  - `.wb-field`：`<label for=…>` + input/select，input 挂 `data-wb-path="pool.max_in_flight"`（对应平台 config JSON 路径）+ `data-wb-type="number|duration|ints"` + placeholder 给默认值示例。
  - `.wb-switch`：checkbox + label（开关，如自动签到）。
- 加载/保存：`collectWorkbuddyConfig()` 按 data-path 收集 → `wbCall('config',…)` 提交 → 后端热应用 + 返回 restartRequired 数组 → toast 显示"N 个重启项"（词条 'WorkBuddy config saved (' / ' restart items)'）。
- afree 原生平台等价物：`/admin/api/config{,/update}`（Cline）与 `/admin/api/opencode/config{,/update}`（zen）——handler 里做 normalize + 只热应用非装配期字段；**装配期依赖（监听、HTTP client 超时、目录句柄、upstash、session ttl、日志归档）才进 restartRequired 清单**，其余一律热生效。

## 6. 网关设置页与自定义别名页里引入新平台

- **走池下拉**（proxypool 页"全局策略"组）：现状八个 select——`ppCline/ppFreepi/ppZen/ppWb/ppLoomy/ppXhxwork/ppTraework/ppOther`，选项"代理/直连"，**缺省=代理**。后端字段 key 池型为 config 内 `UseProxies *bool`（nil→true，经 `/<x>/config/update` 提交）。新平台：加一个下拉 + config 字段（*bool，nil→true）+ 出站选择处消费。
- **默认模型下拉**（Gateway settings / 各平台配置区）：纯模型 ID 不带前缀后缀；`/admin/api/config/update {defaultModel}` 模式。
- **自定义别名（combos）**：`combos.go` 是唯一事实源——`validateCombo` 的 platform 白名单加 "x"；target 校验 switch 里加 X 分支（**target 必须在 X 自己的模型列表内，跨平台选型直接报错**）；前端 Custom aliases 页平台下拉加选项 + 模型目标随平台联动加载。别名字段：`{id, platform, target, useProxies}`。

## 7. key 池平台页面版式约定（Other 页是现状实证；AMDCloud/TokenHarbor/OpenRouter 同版式已删）

- **模型列表用多选下拉**（`multi-select` + 搜索 + 全选/清选，`internal/other/panel_tab.html` 的 `#otherModelSelect` 块）+ 手动添加 + 真实会话——`.model-tag free` 行样式如今用在 Cline/OpenCode 页目录（`internal/panel/html.go` 的 `.model-tag free` 渲染）。
- **无描述框**：添加凭据弹窗与 key 表都没有"备注/描述"列——key 本身自解释。
- **信号量语义**（后端 MaxConcurrency）在平台设置区暴露为"最大并发"数字框。
- **页面全量 i18n**：接入验收 = 面板 EN 模式与 ZH 模式都无英文残留词条缺失。
- key 表列序参照 otherKeysBody：`# / Key(昵称+掩码双行) / Cooldown / Usage / LastUsed / Binding / 操作 / Pool`，OpenCode 表另有 Session/Rotates 列（有会话态的平台才有）。

## 8. misakano 家族前端接线（B2 收敛后：MK_PLATFORMS 是唯一前端注册点）

misakano 面板族（traework/xhxwork/loomy + 未来新平台）的前端接线在 2026-12-06 抽象重构后高度表驱动——新增家族平台的全部前端工作收敛为：

1. **`MK_PLATFORMS` 表行**（`internal/panel/html.go` 的 `const MK_PLATFORMS`）：八键 `{tbody, api, idField, summary, models, fold, proxy, showRate}`——凭据表渲染（`renderMisakanoKeys`）/启停/绑定/删除/备注/批量测试/配置读写全由此自动接线。
2. **`panel_tab.html` 片段**（平台包 go:embed）：凭据表区块（批量按钮行 + cred-fold + table.cred-grid + 下方按钮三区）+ 配置表单（`data-<x>-path` 声明式字段）+ 添加弹窗（mk-tabs 切换协议面板）+ 模型目录区块。
3. **`i18n.go` 词条**：新平台专属文案。

**已共享的**（不需要写）：
- `renderMisakanoKeys(p, accs)` — 凭据行渲染（列：# / 昵称 / 状态+签到 / 积分 / 用量 / 最近使用 / 绑定列 / 操作列 Test+Delete / 反代勾选 / 总闸勾选）
- `misakanoHeads(cfg)` — 表头从 columns 派生
- `saveMisakanoEdits(p)` / `saveRowsSkeleton(spec)` — 暂存 diff 保存骨架
- `misakanoBatch(p, action)` — 批量动作（checkin/balance/keepalive/onboarding）
- `batchTestMisakanoAccounts(p)` — 批量真探活
- `misakanoRoutingAll(p, enabled)` — 批量启停（stageAllDualSwitches 共用）
- `loadMisakanoConfig(p)` / `saveMisakanoConfig(p)` — 配置表单读写（data-<x>-path 收集/回填）
- `renderMisakanoModels(p)` / `refreshMisakanoModels(p)` — 模型目录渲染/刷新
- `misakanoSwitchTab(name)` — tab 切换
- `stageClearMisakanoBindings(p)` — 清绑定（纯暂存）
- `stageProxiesByOrder(p)` — 按序绑定

** traework 独有**：`setTraeworkMaxOnly` / maxOnly 回填 / 目录 Max 过滤（`hasMaxOnly` 位控制）。
** loomy 独有**：`enableNickNoSub=true`（域包 SetAccountEnabled/SetAccountRemark 内部自查 nil→404，泛型 handler 不加 503 闸）。

** idJSON 差异**：traework/xhxwork 用 `"uid"`，loomy 用 `"name"`——`MK_PLATFORMS.idField` 是前端请求体字段名的唯一事实源，与后端 `misakanoPlatform.idJSON` 对应。

## 9. 形态 A（zen 形态）前端注册表——PLATFORM_SPECS 与 KEY_TABLE

非 misakano 家族平台（zen/other/freepi/cline/wb）的前端接线不走 MK_PLATFORMS——注册点在两张共享 JS 表：

- **`PLATFORM_SPECS`**（`internal/panel/html.go` 的 `const PLATFORM_SPECS`）：8 张表的 keep/ban/tbody 平台键单一事实源，派生 `EG_KIND_TO_PK`/`BIND_TBODY`/`REORDER`/`BLACKLIST`/`PLATFORM_BAN_BASE` 五个运行时映射。新平台加一行 spec 即接入全部暂存编辑/批量操作/代理绑定/封禁/重排。
- **`KEY_TABLE`**（`internal/panel/html.go` 的 `const KEY_TABLE`）：key 池平台（zen/other/freepi）批量路由/清代理/保存骨架的差异化声明——`{body, eg, attr, api, slug, snap}` 六字段。新 key 池平台加一行 spec 即接入 `saveKeyTableEdits`/`stageAllKeysRouting`/`stageClearKeysProxies` 共享实现。

**misakano 家族不适用此表**——走 `MK_PLATFORMS` + `misakano*` 函数族（§8）。两套体系并行的原因：key 池平台的列结构/操作集/POST 路径与 misakano 账号表完全不同（key vs account、slug vs uid、keys/proxy vs accounts/proxy）。

**zen 特有前端设施**（FakeZen 参照）：`zenKeyEditDialog` 行内编辑弹窗（`internal/zen/panel_tab.html` 的 `#zenKeyEditDialog`）、`ocProbeModel`/`ocOrgID`、压缩设置组、Rate-limit defense 组、`REORDER_LOADERS` 拖拽重排注册（`internal/panel/html.go` 的 `const REORDER_LOADERS`）、`credFoldKey`。
