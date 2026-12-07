---
name: add-platform
description: 在 afree-proxy 中新增一个上游平台的完整迁移配方——导航菜单、账号列表、操作按钮区、平台设置、网关模型与自定义别名、身份凭据启停、代理池绑定七大板块的逐步清单与既有锚点。凡是要"新增平台/接入新账号池/照 WorkBuddy 或 OpenCode 的样子加一个 provider/把某项目移植进来"时使用，即使用户只提了其中一两个板块。
---

# 新增平台迁移配方

以 Cline（原生账号池）、OpenCode（key 池）、WorkBuddy（vendor 移植）、Other（key 池四件套 + 多子平台；OpenRouter 四件套克隆实例已随 2026-11-16 平台删除移除，AMDCloud/TokenHarbor 同模式随 2026-11-15 删除）为参照。目标平台记为 **X**。

## 0. 前置判断：三种落地形态

- **A. app 层桥接面**（zen 形态：域包 + `internal/app/zen_bridge.go`/`admin_zen.go` 桥接）：功能与单一上游强耦合、无独立包边界的小平台。
- **B. key 池四件套克隆**（Other 模式，纯 API key 池平台的首选）：`internal/<x>/` 四件套 `client.go / config.go / models.go / pool.go`（config_test.go/usage.go 随附）+ `internal/app/<x>.go` 桥接层（admin handlers + 分发接线）。从 internal/other 克隆后抽取单子平台形态（去掉 platforms 数组维度，协议事实查 references/backend.md §9）。
- **C. vendor 树**（`modules/workbuddy2api/` 独立 module 模式，2026-11-17 起）：只有需要跟随上游演进的移植对象才用（`scripts/sync_workbuddy.py` 管理，手改会被 re-vendor 冲掉——除非用户明确要求，别走这条路；主 module 经树根门面 `afree_bridge.go` 消费）。
- 先从两个事实来源建立全景：`internal/app/admin.go`（管理路由全景）、`internal/panel/html.go` 共享骨架 + 各平台 `panel_nav.html`/`panel_tab.html` 片段（P5 拆分，2026-11-18 起；拼装序见 html.go 头部）。锚点一律按**符号名**检索，行号会漂移。
- 原项目（移植参照物）只读，永不写入。

## 1. 铁律（七个板块都受约束）

1. **新增身份默认禁用**（8 平台统一不变量）：X 的任何新增凭据路径（添加、导入、登录铸造）落盘前必须置为不参与路由；存量数据缺字段按**启用**兼容（读侧 `*bool == nil → true`）。key 池型平台直接用包内 `ReconcileRouting`（新 key 默认 false）。见 references/backend.md §2。
2. **代理隔离第一**：宁弃请求不暴露直连 IP，绝不回退直连；`PROXY_ISOLATION` 只接受 true/false；"清空代理" = 清绑定 + 全部置禁用，二者永远绑 together。
3. **暂存编辑模型**：账号表的一切编辑只改 DOM（`markRowDirty` 黄底），点平台"保存"按钮才逐行 diff 快照提交。新列、新交互必须接进这套体系，不做即时保存（OpenCode 的 Enabled 勾选是历史例外，别模仿）。
4. **i18n 机制**：静态文本写英文源文，中文显示靠 `I18N` 词条（key→{en,zh} 结构，2026-11-08 起）；JS 动态拼接的每个文本片段单独包 `T()`；`egComboHTML` 的 title 参数调用方负责 T()；字典键结尾不能带空格（HTML 里要保留尾随空格用 `&#x20;`）。key 池平台页面**全量 i18n 化**（Other 页是现状验收参照）。细节见 references/frontend.md §1。
5. **验证铁律**：本机已有 Go（`C:\AppSelf\Go`，go1.27.2，PATH 已含；2026-10-15 起），宿主机直接 `go build/vet/test`；旧的 `afree-proxy:workbuddy-builder` 编译镜像已于 2026-10-27 清理删除，别再引用。改完前端必须 `docker rm -f` 重建镜像才能在浏览器看到新页面（`docker restart` 不更新文件系统）；会话回显不可信，以 git diff / 真实构建 / 浏览器截图为准。

## 2. 总流程

```
后端先行                     前端跟进                     验证
─────────────────────      ─────────────────────       ─────────────────────
① 数据模型+持久化           ⑤ 导航菜单+tab-panel         ⑨ docker build/vet/test(-race)
② 凭据启停字段与过滤        ⑥ 账号列表+暂存编辑          ⑩ 重建镜像+浏览器验证
③ 管理路由+handlers         ⑦ 按钮三区+平台设置          ⑪ i18n 扫描（死键/漏 T）
④ 网关分发+/v1/models       ⑧ 别名/走池下拉/仪表盘卡     ⑫ API 断言（curl 面板接口）
   +别名白名单                +i18n 词条
```

后端细节 → 读 `references/backend.md`；前端细节 → 读 `references/frontend.md`。两大 references 的§编号与下面对应。

## 3. 板块 → 落点速查

| 用户说的 | 落点 | references |
|---|---|---|
| 导航栏加菜单 | 平台包 `panel_nav.html` nav-item（data-tab）+ `panel_tab.html` tab-panel + html.go restoreTab 白名单 | frontend §2 |
| 页面账号列表 | tbody（`accountTableBody`/`ocKeysBody`/`wbAccountsBody`/`otherKeysBody` 族参照）+ 快照/保存三件套 | frontend §3 |
| 操作按钮区域 | 页脚三区 flex space-between + 顶部操作行；批量操作串行进度 | frontend §4 |
| 平台相关设置 | key 池型：`handleOtherConfigUpdate` patch 模式；vendor 型：`wbConfigForm` data-path 模式 | frontend §5 / backend §5 |
| 网关设置与自定义别名 | /v1 分发顺序、/v1/models 合并、combos 平台白名单与 target 校验、前缀查表两形态铁律（backend §3 加粗条） | backend §3-4 |
| 凭据开启禁用 | PoolEnabled/routingEnabled 8 平台对照 + 全路径过滤 + 默认禁用 | backend §2 |
| 代理池相关 | egComboHTML 主/备双槽绑定、proxy/clear 语义、出口观测 | backend §6 |
| 克隆一个 key 池平台 | internal/other 四件套抽取单平台形态 + app 桥接接线清单 | backend §9 |

## 4. 平台对照速查表（amd/tkhb 列已随 2026-11-15、OpenRouter 列已随 2026-11-16 平台删除移除；旧 TraeWork 的 XCool 引擎随 2026-11-30 换基线移除，并入 misakano 三平台列。2026-12-06 抽象重构后 misakano 家族通用面收敛——新增家族平台只需：vendored 线 + 门面 + 域包适配器 + misakanoFamily 表行 + MK_PLATFORMS 表行 + `/admin/api/<x>/…` mux 注册（逐平台显式行，admin.go），绑定/改绑/日志/用量/配置/审批由共享设施自动覆盖）

| | Cline | OpenCode(zen) | WorkBuddy | **traework/xhxwork/loomy**（misakano 面板族，2026-11-30） | Other | **FreePI** |
|---|---|---|---|---|---|---|
| 形态 | 原生账号池 | key 池（app 层） | vendor 独立 module（`modules/workbuddy2api/` + 根门面） | vendor 独立 module（`modules/{traework2api,xhx2api,loomy2api}/` + 根门面 `afree_bridge.go`；`scripts/vendor_misakano_panels.py` 整树拷贝 + 幂等注入）+ 域包 `internal/{traework,xhxwork,loomy}/` + app 桥接 | key 池四件套 + 多子平台（`internal/other/`，platforms 数组） |  key 池四件套单平台（`internal/freepi/`，无子平台维度） |
| 凭据 | refreshToken/API key（Account） | API key 列表（zen keys） | auth 文件目录 | auth 文件目录（traework/xhxwork 为 JWT+refreshToken 自动轮换；loomy 为手机号+密码/短信登录 14 天 session） | 各子平台 key |  free-pi CLI 铸造的 JWT（90 天） |
| 启停字段 | `Account.PoolEnabled *bool` | key `routingEnabled` | `auth.poolEnabled *bool` | 账号总闸=vendored `disabled` + 反代开关=`<x>-config.json routing`（查表缺失=启用；`AccountAddedHook` 仅在表无既有记录时落 false——重启重放不覆盖用户设置） | `KeyRoutingEnabled map[string]bool`（按子平台） |  `KeyRoutingEnabled`（缺项=参与） |
| 默认禁用点 | `pool.go addAccount` | `reconcileZenKeyRouting` | vendor `panel/login.go`+`import.go` | vendor 注入 `pool.AccountAddedHook`（装配时挂接，路由表初始化落 false） | `internal/other/config.go` Reconcile（新增 key 默认 false） |  包内 `ReconcileRouting`（新增 key 默认 false） |
| 启停 API | `/accounts/pool/enabled{,/all}` | `/opencode/keys/routing{,/all}` | `/workbuddy/enabled` | `/<x>/accounts/routing{,/all}`（`<x>`=traework/xhxwork/loomy） | `/other/keys/routing{,/all}` |  `/freepi/keys/routing{,/all}` |
| 绑定代理 | `/accounts/proxy(/clear)` | `/opencode/keys/proxy(/clear)` | 行内 egCommit 暂存 | 行内 egCombo 暂存（同 wb 三件套）；出站由 app 层动态出口 RoundTripper 接管 | `/other/keys/proxy(/clear)`（按 slug） |  `/freepi/keys/proxy(/clear)` |
| 选号过滤 | `pool.go accountPoolEnabled` | zen 轮转跳过禁用 key | wbpool ServableForRealm | vendor 注入 `pool.RoutingAllowed` 钩子（pickLocked 候选过滤，含兜底/粘性路径） | internal/other `Platform.RoutingEnabled` | `PickKey` 过滤 RoutingEnabled + per-key 在途（concurrent 闸对策） |
| 平台设置 | /admin/api/config | /admin/api/opencode/config | wbConfigForm→vendor API | `/<x>/config{,/update}`（引擎 config JSON 透传补丁 + restartRequired 透传） | `/other/config{,/update}` + `/other/platforms`（子平台增删） |  `/freepi/config{,/update}` |
| 前端 tbody | `accountTableBody` | `ocKeysBody` | `wbAccountsBody` | `traeworkAccountsBody`/`xhxworkAccountsBody`/`loomyAccountsBody`（三平台共享一套渲染 JS：`MK_PLATFORMS` 描述符） | `otherKeysBody` + `otherPlatformBody` |  `freepiKeysBody` |
| 快照变量 | `accSnapshot` | `keySnapshot` | `wbSnapshot` | `mkSnapshot[<x>]`（per-platform 快照） | `otherKeySnapshot` |  `freepiKeySnapshot` |
| 网关前缀 | `cline:`（2026-11-28 由 `cline-free/` 改名） | `opcd:`（同批由 `zen:` 改名） | `wbcn:`/`wbgb:` | `twcn:`/`twgb:` → 引擎 `cn:`/`intl:`（traework）；`stxhx:` → `cn:`（xhxwork，单站点）；`loomy:` → 裸名原样透传（loomy） | 子平台自定前缀（如 `acme:`） |  `freepi:` |
| 添加入口弹窗 | `accAddDialog` | `zenKeyAddDialog` | `wbAddDialog` | traework/xhxwork 引导源面板授权页（`openTraeworkAdd`/`openXhxworkAdd`）；loomy 短信验证码弹窗（`loomyAddDialog`） | `otherKeyAddDialog`/`otherPlatformDialog` |  `freepiKeyAddDialog` |
| 走池下拉 | `ppCline` | `ppZen` | `ppWb` | `ppTraework`/`ppXhxwork`/`ppLoomy` | `ppOther` |  `ppFreepi` |
| 仪表盘卡/统计桶 | dashCline/reqCline | dashOc/reqZen | dashWb/reqWb | dashTraework/dashXhxwork/dashLoomy，reqTraework/reqXhxwork/reqLoomy（统计桶名=route 名） | dashOther/reqOther |  dashFreepi/reqFreepi |
| 源面板挂载 | — | — | `/admin/workbuddy/` | `/admin/{traework,xhxwork,loomy}/`（挂载层补 `RemoteAddr=127.0.0.1:0`，vendor 空密钥本机闸在容器网桥环境需要） | — | — |

## 5. 验证清单

```bash
# 编译+vet+全量测试：本机 Go 直跑（go1.27.2，PATH 已含）
go build $GOALL && go vet $GOALL && go test $GOALL（GOALL 见 PROJECT.md §4——workspace 下 ./... 不穿透 modules/，漏列即假绿）
# -race 单独跑：go test -race ./internal/app/（Windows 需本机有 gcc/clang，缺则跳过 race）

# 新平台完整性护栏（B6 机器护栏，缺一即 fail）：
go test ./internal/app/ -run TestMisakanoPlatformCompleteness -count=1 -v
# 端点闭合审计（死端点/前端调用无路由）：
python scripts/endpoint_audit.py
# i18n 审计（死键/漏 T/裸英文）：
python scripts/i18n_audit.py
python scripts/i18n_reverse_audit.py

# 浏览器验证：改前端后必须重建镜像（docker restart 不更新文件系统）
# 测试镜像用 PROJECT.md §6 的本机构建流程：docker build -t afree-proxy:test-$(date +%Y%m%d-%H%M) .
# 更新本机测试容器走 compose（勿 docker run 手工重建——会脱离 compose 管理且 3457 已被 afree 占用，2026-11-27 对齐 PROJECT.md §6）：
# 改 D:/DockerApp compose 的 image 行指向新镜像后：cd /d/DockerApp && docker compose up -d afree
# 旧的 afree-proxy:workbuddy-builder / workbuddy-local 镜像已删除（2026-10-27 清理），命令里别再引用
```

浏览器验证用真实点击 + 截图/API 断言，不用会话回显。测试容器 `docker rm -f` 强杀会丢内存态账号（flusher 未落盘），验持久化用 `docker restart`。
