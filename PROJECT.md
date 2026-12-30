# PROJECT.md — afree-proxy 项目专属规则

本文件只放**本项目的事实与流程**。跨项目通用的协作规则（git 纪律、验证要求、临时文件、删除判据、上游台账格式）在 `AGENTS.md`，两份都要读。

## 1. 这是什么

单一 Go 二进制网关（`module afree-proxy`），一个服务同时承载多个平台的反代与账号池：Cline、OpenCode（zen）、TraeWork、xhxwork、WorkBuddy、loomy、FreePI，以及 Other 等 OpenAI 兼容上游。（OpenRouter 已随 2026-11-16 平台删除移除）生产容器名 `afree`（跑在 iStore 上，见 §6），端口 3457。

## 2. 先判平台归属，再动手

同一个文件常承载多个平台的面板段与路由，改错平台是本仓最常见的事故来源。

| 平台线         | 代码位置                                                                                        | 面板字段 / 环境变量 |
| -------------- | ----------------------------------------------------------------------------------------------- | ------------------- |
| Cline          | `internal/cline/`（账号池/认证/上游调用/模型目录）；`/v1` 通用转发在 `internal/gateway/`       | —                   |
| OpenCode (zen) | `internal/zen/`（key 池/会话/端点学习/egress 钉定）；面板 `internal/app/admin_zen.go`；`internal/kit/http.go` 的 `DecodeResponse` | `oc*`、`ZEN_*`      |
| CodeArts       | `modules/codearts2api/`（vendor 独立 module，**HITZY2002/codearts2api** 主线 + iJetLi/dsh-providers-hub 副线协议复刻，2026-12-25 立线）+ 根门面；域 `internal/codearts/`，桥接同上；面板 `internal/codearts/panel_*.html`（菜单在 TraeWork 上方） | `codearts*`；对外前缀 `cdart:`（2026-12-25 用户定） |
| TraeWork       | `modules/traework2api/`（vendor 独立 module，**misakano7545/traework2api-panel**，2026-11-30 换基线）+ 根门面 `afree_bridge.go`；域 `internal/traework/`，桥接 `internal/app/misakano_panels.go`，面板 `internal/traework/panel_nav.html`+`panel_tab.html` | `traework*`；对外前缀 `twcn:`/`twgb:`（2026-11-30 用户定，区别于旧引擎 `tacn:`/`tagb:`） |
| xhxwork        | `modules/xhx2api/`（vendor 独立 module，**misakano7545/xiaohuanxiong2api-panel**，workbuddy2api 严格派生）+ 根门面；域 `internal/xhxwork/`，桥接同上；面板 `internal/xhxwork/panel_*.html` | `xhxwork*`；对外前缀 `stxhx:`（引擎 realm 恒 cn） |
| loomy          | `modules/loomy2api/`（vendor 独立 module，**misakano7545/loomy2api-panel**，零依赖）+ 根门面；域 `internal/loomy/`，桥接同上；面板 `internal/loomy/panel_*.html` | `loomy*`；对外前缀 `loomy:`（模型名原样透传上游，含 imodel/ provider 前缀） |
| WorkBuddy      | `modules/workbuddy2api/`（vendor 独立 module）+ 其根门面 `afree_bridge.go`；域 `internal/workbuddy/`，桥接 `internal/app/wb_bridge.go`、面板 `internal/app/wb_handlers.go` | `wb*`               |
| FreePI         | `internal/freepi/`（key 池四件套，单平台形态）；桥接 `internal/app/freepi.go`、网关 `internal/gateway/freepi_serve.go` | `freepi*`           |
| Other          | `internal/other/`（用户自定义子平台，config/models/pool/usage/client（+ panel_embed 与 panel_nav/tab.html 片段））；桥接 `internal/app/other.go`、网关前缀由 `ReservedPrefixes` 排除内置前缀后按配置放行 | 用户自定义前缀（`other:<slug>` 管理键） |

**vendor 独立 module 化（2026-11-17，2026-11-30 扩至四条线）**：四棵树迁至 `modules/`，go.mod 沿用上游 module 路径（wb=`github.com/misakano7545/workbuddy2api-panel`，traework=`traework2api`，xhx=`github.com/misakano7545/xiaohuanxiong2api-panel`，loomy=`github.com/misakano7545/loomy2api-panel`），主 go.mod `replace` 指本地、`go.work` 汇总；树内 import 与上游零差异，vendor 脚本不再做 import 前缀改写。主 module 只能经各自根门面消费 vendor 的 internal 包（Go internal 可见性强制，门面即显式契约）。**workspace 模式下 `./...` 不穿透 modules/ 子目录 module**（实测 `go list ./...` 仅主仓包——2026-12-09 核对为 27 个（B3 新增 internal/xconfig、独享/额度同步新增 exclusive/quotasync），随新增平台包增长；关键论点是 modules/ 四个子 module 不在列表）——构建/测试必须显式列模块路径，见 §4。

管理面板前端 **P5 拆分**：共享骨架（head/CSS/导航骨架/共享 tab/JS）在 `internal/panel/html.go`（拼装）+ `html_head.go` + `html_js_*.go` 分段（2026-12-24 上帝文件拆分）；**平台导航项与 tab 片段在 `internal/<x>/panel_nav.html` / `panel_tab.html`**（各平台包 embed，panel 按拆分前顺序拼装，产物与拆分前字节一致——切分时机器验证）。`oc*` 属于 OpenCode 而不是 Cline。改平台 UI 片段去平台包，改共享 UI 去 panel/html_head.go 与 html_js_*.go。

## 3. 上游同步：九条线（主线 merge/vendor/移植参考 + 副线吸纳）+ magpie 参考线，台账 `MERGE.md`

同步口径（2026-11-08 用户定，2026-11-21 增 freepi）：一个平台对应一条入口，**cline/opencode 共用 cline-proxy 主线**（按改动文件归属分节），opencode 另有 opencode2api 副线、trae 另有 Trae2api-cn 副线负责「看近期更新、吸纳有价值逻辑」：

- **cline**：`foxy1402/cline-proxy`（主线），`git merge --no-ff --no-commit <上游哈希>`。
- **workbuddy**：`misakano7545/workbuddy2api-panel`（主线），`python scripts/sync_workbuddy.py`（三方 vendor 合并，基线 `scripts/workbuddy-vendor-baseline.json`；源工作树为 `D:\下载\Github\workbuddy2api-panel-misakano`，脚本以源树 HEAD 为上游）。vendor 树落点 `modules/workbuddy2api/internal/`（2026-11-17 起独立 module、import 零改写；主 module 经根门面 `afree_bridge.go` 消费）。
- **opencode**：`foxy1402/cline-proxy`（主线，与 cline 同步一起）+ `jasonxu114514/opencode2api`（副线，只看更新、吸纳有价值逻辑，不 merge 不 vendor；2026-11-21 起主线停滞，副线为**主观察面**）。副线同步纪律（2026-12-07 用户定）：①区间差分之外，拿到 bug root cause 必须按关注点重扫副线全树（只按提交区间扫会漏掉比基线更老的现成实现——`abuse.go` 出口级 403 处置自 2026-10-20 就在树上却从未进过 diff）；②「架构不同」不得作为整体跳过的理由，必须先判断原则是否可移植。
- **traework（主线，2026-11-30 换线）**：`misakano7545/traework2api-panel`（Sliverkiss/traework2api 延续分支，wb 同族面板）——**vendor 克隆重建**（`scripts/vendor_misakano_panels.py` 整树拷贝到 `modules/traework2api/internal/` + 幂等注入：panel app.js fetch 基址、upstream discovery 钩子、pool 选号/新增身份钩子）。对外前缀 `twcn:`/`twgb:` → 引擎 `cn:`/`intl:`。旧线（XCool-603/trae2api、`tacn:`/`tagb:`、`modules/trae2api/`、`internal/trae/`）随 2026-11-30 平台下线全部移除，数据目录 `data/trae2api/` 直接删除。
- **xhxwork（主线，2026-11-30 立线）**：`misakano7545/xiaohuanxiong2api-panel`（workbuddy2api 严格派生，只换上游适配层）——vendor 克隆重建（同 `scripts/vendor_misakano_panels.py`，池钩子注入）。对外前缀 `stxhx:` → 引擎 `cn:`。
- **loomy（主线，2026-11-30 立线）**：`misakano7545/loomy2api-panel`（讯飞 Loomy 多账号网关，零第三方依赖，结构与 wb 族有差异）——vendor 克隆重建（同脚本，池钩子注入）。对外前缀 `loomy:`，模型名剥前缀后原样透传。
- trae 旧副线（Trae2api-cn、helper 比对线）随 2026-11-30 平台换线一并退役（旧引擎已删除，比对对象不存在）。
- **freepi（2026-11-21 立线）**：`pingmike2/freepi-magpie-plugin`（主线，freepi.ai 的 magpie/OpenCode provider 插件，单文件 index.mjs）——**Go 移植参考线**（非 vendor 非 merge）：`internal/freepi/` 按移植时点对齐插件协议逻辑，后续看上游增量、按本仓形态单点吸纳（CLIENT_VERSION 随参考插件推进——freepi.ai 服务端有最低版本闸）。台账在 `MERGE.md` FreePI 节。
- **codearts（主线+副线，2026-12-25 立线）**：主线 `HITZY2002/codearts2api`（华为云 CodeArts Agent 代理，vendor 进 `modules/codearts2api/`，重放脚本 `scripts/vendor_codearts.py`）；副线 `iJetLi/dsh-providers-hub`（依托 dsh 宿主，不整树嵌入，协议逻辑逐项复刻进 vendor 的 afree 自有文件）。主线停更期间以副线实现为准（2026-12-25 用户定：副线有的主线都要有）。对外前缀 `cdart:`。
- **dsh 副线扩围（2026-12-30 用户批准）**：同一条 `iJetLi/dsh-providers-hub` 基线同时作为 CodeArts / Trae（traework）/ Loomy / Raccoon（xhxwork）四家的副线参考；该线移动时 diff 审计范围覆盖 `src/codearts-*`、`src/trae-*`、`src/loomy-*`、`src/raccoon-*` 及相关共享文件，按逻辑语义对照吸纳真缺口，不照搬代码、不改既有默认。台账见 `MERGE.md`「dsh 副线」节。
- **magpie（2026-11-06 用户立项，全平台纯参考）**：`yetone/magpie`（订阅聚合网关，覆盖约 70 agent/全主流平台）——**纯参考不合并**，按需单点吸纳 + `MERGE.md` magpie 节记基线增量回溯；也是上游行为取证的旁证源（其 gateway 测试文件质量高，zen 免费层关停即靠它定案）。详见技能 §2.5。

仓库根 `MERGE.md` 八线（Cline / TraeWork / WorkBuddy / OpenCode / FreePI / XhxWork / Loomy / magpie 参考）分节记录同步历史，另有 **副线评估** 一节（副线吸收/零吸纳结论）（副线吸收/零吸纳结论与 magpie 基线），格式 `### YYYY-MM-DD — <基线短哈希> → <目标短哈希>`，写明上游仓库与合并方式、基线与目标、吸收项（带原因）、丢弃项（带原因）、本地定制保留清单、验证结果。历史只追加不删改；未涉及的线写“本次未涉及上游同步”。详细流程在 `.agents/skills/sync-upstream/`，按需加载。

## 4. 构建与验证

```bash
# workspace 模式下 ./... 只匹配主 module 包——四个 vendor module 必须显式列出（漏了就是假绿）
GOALL='./... github.com/misakano7545/workbuddy2api-panel/... github.com/misakano7545/xiaohuanxiong2api-panel/... github.com/misakano7545/loomy2api-panel/... traework2api/... codearts2api/...'
go build $GOALL && go vet $GOALL   # 必须全绿
go test $GOALL -count=1            # 除下述既有失败外应全绿
```

**已知失败，不要修**：

- ~~`internal/workbuddy/server`（现 `modules/workbuddy2api/internal/server`）的 `TestChatStreamPassthrough`~~（2026-11-05 移除：上游 d596fa7 的 66e5344「客户端断开只按请求 ctx 判定」顺带修复了该 flaky，全量测试已稳定通过，历史根因记录见 MERGE.md WorkBuddy 节）。
- ~~`internal/workbuddy/panel`（现 `modules/workbuddy2api/internal/panel`）的 `TestLogStoreBackfillNewestFirst`~~（2026-11-16 修复：时间炸弹测试——logstore_test.go 写死 2026-11-08/09 日历日期，cleanup 按 now-7 保留期清理，日期过期后重新打开的构造函数把 fixture 文件当「过期日志」删掉。修复改为相对时钟日期 dayTSRel/relDay，同文件四处写死日期一并除雷；d06cacd 引入的该失败与 vendor 同步无关，是上游测试自身的疏忽）。
- **已知失败：无（afree 自有代码）**（2026-11-09 复核）。`internal/workbuddy/updater`（现 `modules/workbuddy2api/internal/updater`）的 `TestInstallReplacesRestartsAndRecovers` 在 Windows 上由 `t.Skip("native self-update unavailable on this deployment")` 短路（`CanInstall()` 为 false），不再失败；该包不 import 任何 `afree-proxy/internal/*`，与业务改动无因果关系。同日 `go test ./... -count=1` 全绿。

换行：行尾由 `.gitattributes` + `.editorconfig` 强制统一为 LF（规则与判据见 `AGENTS.md` §3）。`gofmt` 是原生程序，不认 MSYS 路径——传 `$(cygpath -w <路径>)`，且**不要**把 `gofmt` 的 stderr 一起重定向进结果文件（会写坏源文件）。

## 4b. 2026-11-09 全量审查修复台账（追加式）

第二轮全量审查（网关/池、八平台 provider、WB+Trae 桥接、面板 i18n、文档一致性）产出的修复。判据与验证：`go build ./... && go vet ./...` 全绿、`go test ./... -count=1` 全绿、`scripts/i18n_audit.py` 正向 0 缺失。

| 缺口 | 根因 | 修复 |
|---|---|---|
| Other 目录同步裸直连 | `catalogHTTPClient()` 从不查绑定/走池/`DISABLE_DIRECT`（amd/tokenharbor/openrouter 三平台早已逐 key `resolveExit`） | `catalogClientFor` 逐 key 调注入的 `catalogExit`（app 层复用 `otherExitFn`），全不可用 fail-closed |
| 保存配置挂死在途请求 | amd/openrouter/tokenharbor/other 的 `releaseSem` 重读包级信号量，而 `Set` 会整体换表 | `acquireSem` 返回本次入队的 channel，`releaseSem` 只释放它（zen 原本就是正确写法） |
| 手动冷却对路由零效果 | `pickUpstreamProxyFor` 全不可用时无条件返回轮转位（可能是手动冷却出口） | 命中手动冷却即返回空；新增 `upstreamProxyForKind` 三态封装，12 处出口解析点 fail-closed；zen egress 钉定分支补 `proxyAvailableFor` 判定 |
| 后台同步可打挂进程 | 轮转游标只夹上界，负值 `active[-n]` panic；`models.go` 的同步 goroutine 无 recover | `pickAccount`/`pickAccountExcluding` 夹取下界 |
| `afree-config.json` 损坏即丢配置 | 解析失败只打日志、不隔离，首个面板会话用默认值整文件覆盖（`clientKeys` 清零后 `/v1` 退化为放行） | 照 `pool.go` 形态 rename 成 `.corrupt-<stamp>` 留档 |
| 面板 Test 误雪藏账号 | Test 的 429 分支直接落 `markAccountCooldown` 的 18h 兜底 | 抽出 `cline429CooldownDuration`，与请求路径共用「配额信号才 18h、否则 20min」分流 |
| Trae 配置一次笔误即不可自愈 | 四个时长字段无校验，先落盘再重启；vendor 对非法时长硬失败 → 子系统 nil、连 config/update 都被 503 挡 | 保存前 `time.ParseDuration` 校验（非法 400 不落盘） |
| `trae2apiValidateGateway` 死代码 | 文档承诺「配置文件路径拒收 OAuth-only 域」，实际无生产调用点 | 装载期调用，非法域回退默认基址并告警（不让引擎因此装不起来） |
| Trae/OpenCode 走池开关不落盘 | Trae patch 结构缺 `useProxies`；OpenCode 的 `ZenUseProxies` 只声明未读取 | 两处补 `setPlatformUseProxies`（trae/zen），与其余六平台同构 |
| WB 面板 Import JSON 恒 404 | 前端请求 `/admin/api/workbuddy/accounts/import`（无此路由） | 改走 `WB_API_PREFIX + '/import/cockpit'`（vendor 端点，字段名 `file`） |
| Trae 域级 Ban 静默升级为全域 | `normalizeTraeScope` 白名单是旧引擎词汇（remote/traecode/traework），面板实发内部 realm → scope 恒空 = 全档 | 白名单改收合并域与四 realm，内部 realm 折到 `tacn`/`tagb` |
| WB 余额刷新热开启无效 | vendor 在 `enabled=false` 时根本不建消费循环，`SetBalanceInterval` 只 poke | `restartRequiredWorkbuddyFields` 补 `schedule.balance_refresh_*`，面板如实提示需重启 |
| 空 model 误报平台无凭据 | `routePlatformKeyOf("")` 落成 Cline 裸名，撞可路由性闸报 503 | 空模型直接放行交入口 400 |
| 订阅一行脏数据即整池不更新 | `syncProxySubscription` 任一行解析失败即整体返回错误 | 跳过并计数，仅当有效行为 0 时判失败 |
| 面板 i18n 缺口 | 4 处 `T()` 传词典不存在的 snake_case 假键（中文界面显示键名）、2 处英文长句无键、3 组重复键后者静默覆盖 | 补 3 条词条、4 处改英文长句键、删重复键 |
| 面板 `api()` 吞错误 | 非 JSON 响应抛 SyntaxError、`res.ok` 未检查 | 非 JSON 兜底 + 非 2xx 报 `error`/`message`/`HTTP <code>` |
| 缩进漂移 | 11 个 afree 自有文件 gofmt 不干净 | `gofmt -w`（vendor 树不参与：`internal/trae2api/**`、`internal/workbuddy/**` 保持上游原样，gofmt 误改已回滚） |
| Other 删子平台留残留 | `PrunePlatformUsage` 只修剪被移除的 key、不删 slug，被删子平台的冷却/记账永久留在 `other-state.json` | 新增 `PrunePlatform`，删子平台时一并清 |
| 重复授权提示不实 | `trae2apiIngestCreds` 恒返回 `added=true`（vendor 响应无"已存在"标记），"Account already exists" 分支不可达 | 导入前查 `Pool().Get(uid)` 判定，返回真实 added |
| 注释与事实漂移 | zen 端点注释称"裸 ID 仍兼容"、trae 注释称旧四前缀透传/旧词汇费率域、combos 前缀冲突注释暗示在线生效 | 逐条改为现状；`combos` 不可达分支显式标注（勿误以为生效） |

**已验证无需修改（本轮核对结论）**：

- **面板端点闭合性**：150 条 mux 注册 vs 154 处前端调用，**0 处前端调用无对应路由**；未引用项只有 5 个 `/v1` 对外网关端点（供 IDE 客户端）。核对脚本注意：`/admin/` 是 catch-all 静态注册，做闭合性匹配时必须排除以 `/` 结尾的注册，否则假阴性（本次踩坑）。
- **数据清空（delete-all）**：8 平台 + 代理池 + combos + cline 流式学习 + 请求日志全覆盖，各平台均清 keys/bindings/routing **及 usage**；trae 按文档口径删快照+清绑定/路由+重启。zen 的 baseURL/压缩设置在流程末尾被 `clearProxyPoolForDataDelete` 整体重置——与面板文案「Deletes ALL persisted data (... config)」一致，已在该函数注释注明顺序。
- **导入护栏 KeepEnabled**：cline/zen/`other:<slug>`/trae/wb 五个键全部被读取，无"该保护未保护"项。（2026-11-15 amd/tkhb 两键、2026-11-16 oprt 键随平台删除移除）

**未修（低优先，记录在案）**：无——2026-11-09 第二轮收尾已把下列项全部落地（详见 §4c）。

**审计工具盲区备忘**：`scripts/i18n_audit.py` 只匹配 `T('…')` 字面量（正则要求引号紧跟 `T(`），三元表达式 `T(cond ? 'a' : 'b')` 里的键一律漏检；`i18n_reverse_audit.py` 的孤儿候选只作参考、不作删除依据。改面板后除跑两个脚本，还要 grep 一次 `T(` 的非字面量形态。

## 4c. 2026-11-09 未修项清零（第二轮收尾）

第一轮结束时留下的 5 项已全部处理。**行为契约变了的地方单独标注**。

| 项 | 原问题 | 处理 |
|---|---|---|
| 上游 429 被包成 502 | amd/openrouter/tokenharbor/other/跨端点把上游 429 当 502 回给客户端，IDE 判定网关故障并标记渠道不可用（zen 早已正确） | 新增 `upstreamErrorStatus(err, fallback)`：错误自带 429 即透传，其余走 fallback。各上游错误类型补 `HTTPStatus()`（amd/openrouter/tokenharbor/other/zen/cline + 新增 `upstreamHTTPError`）；`zenClientErrorStatus` 退化为该函数的别名。**契约变更**：这五类平台的上游限流现在对外是 429（README 已记）。回归测试 `upstream_status_test.go` |
| Trae 重启不等旧引擎收尾 | 重启只等自家 30s 落盘循环，未等 vendored `RunBackground`（它在 ctx 取消时也写 state/metrics），旧实例的写盘可能晚于新实例，把冷却/额度盖回一步 | 子系统新增 `vendorDone`，`trae2apiRestart` 用**同一截止时刻**串行等 `bgDone` 与 `vendorDone`，总预算 `traeRestartJoinTimeout = 5s`，超时只记日志继续（不让面板保存无限转圈）。ONLY_ROUTER 下无 vendored 任务，信号构造时即关闭 |
| combos 死分支 | 带前缀平台的"撞名检查"永远不可达（combo ID 语法不含 `:`） | 删除 oprt/amd/tkhb/trae 四条不可达分支；保留真正可达的 Cline 目录与 zen 裸名别名检查，注释写明依据 |
| 旧引擎 scope 存量条目失效 | 修完域级 Ban 后，存量 `scope=remote/traecode/traework` 条目谁也匹配不上 = 静默解禁 | 定义 `traeLegacyScopes`：读取侧按"全档封禁"命中，写入侧 `normalizeTraeScope` 一律落成空 scope（fail-closed，该封的继续封） |
| 88 条孤儿词条 + `strategy` 无面板入口 | 反向审计脚本自述"仅参考"；选号策略只能 env/API 设置 | 三重判据甄别（词典区外无引用 ∧ 无 Go 侧产生 ∧ 大小写敏感）后删 9 条死词条，其余 77 条为动态 `T(变量)` 在用，保留；**新增面板「账号轮转策略」下拉**（**网关设置页，紧挨「封禁平台」上方**；全部可见文案走 `data-i18n` slug 键——含 `<code>` 的段落必须用属性键，否则文本节点被拆开永远匹配不上；后台 `handleZenConfigUpdate` 接 `strategy`，env `POOL_STRATEGY` 设置时后端 400 拒绝 + 控件置只读并提示，与 PROXY_ISOLATION 同款；加载挂在设置页切换 `loadAccountStrategy()`，不靠代理池页顺带），并顺手补上隔离锁定提示缺失的中文词条 |

**甄别脚本判据（可复用）**：孤儿词条不能只信 `i18n_reverse_audit.py`——面板存在 `T(动态变量)` 形态（状态徽章、helper 消息、封禁原因由 Go 侧产生），必须再用"该字符串是否出现在 html.go（internal/panel）之外的任何 Go/vendor 源码"交叉验证；本次据此避免了误删 `Credentials saved to server`、`auto-banned: …`、`Ready`、`Unknown`、` already` 等在用词条。另注意键里的省略号可能是 U+2026（`wrk_… (optional)`），按 ASCII 三点匹配会漏。

## 4d. 2026-11-09 请求日志「TraeWork 两列为空」修复

用户报「trae 平台的请求日志不显示凭据」。定位到**两个独立根因**，均已修并实测：

| 根因 | 机制 | 修复 |
|---|---|---|
| 直连出口的账号完全不进观测 | 日志两列靠 `traeObserveTransport` 写入，而它在 `traePooledClient(url, uid)` 里构造；`url == ""`（绑定直连哨兵 / 走池关闭）时该函数返回 nil，vendored 回落到自带 client —— 于是**既不记录账号、也不记录出口** | 新增 vendored 注入点 `server.AfreeAccountObserver`（`server/afree_hooks.go`，PRESERVE_RELATIVE），在 `chat.go`/`anthropic.go` 每次 `ClientFor(acct)` 后回调 `afreeObserveAccount(r.Context(), acct.UID)`；afree 侧 `trae2apiObserveAccount` 填两列（直连场景补 `direct`）。与 WorkBuddy 的 `upstream.ObserveAccount` 同构 |
| 反代开关在选号兜底路径失效 | `pool.Pick` 对"软冷却/熔断但非硬冷却"的账号有一条再试一次的**兜底分支**，其 `usable` 只判 `disabled`/硬冷却/降权/模型级冷却，**不看 `RoutingAllowed`** —— 关掉反代开关的账号在没有 live 候选时照旧被选中（日志与面板都显示已关闭，实际仍在服务） | 兜底分支补 `(RoutingAllowed == nil \|\| RoutingAllowed(a.UID))`；反代开关是硬策略，不是健康信号 |

两处 vendor 改动都登记进 `scripts/vendor_trae2api.py`（`afree_hooks.go` 进 PRESERVE_RELATIVE，两处调用点 + 兜底判据各一条 REWRITES），re-vendor 不丢。

**实测证据**（本机 `DISABLE_DIRECT=true` 容器）：

- 仅直连绑定账号可路由 → `upstream=account #1  proxyType=direct`（改前两列都是 `-`）；请求 502 是 DISABLE_DIRECT 的 fail-closed 预期结果。
- 临时放开 DISABLE_DIRECT 复测 → **200**，两列同样填满（验证完已恢复 `DISABLE_DIRECT: "true"`）。
- 把代理绑定账号反代开关关掉后，该账号不再被选中（修复前 token 台账显示它仍在服务）。

**排障备忘**：面板「请求日志」里 trae 行若仍为空，先确认镜像是否包含本修复——生产（iStore）跑 GHCR `latest`，需用户手动 pull 才生效；本机测试容器同理（旧 tag 不含新代码）。用户 2026-11-09 12:44–12:47 贴出的日志在本机 `requests.jsonl` 里查不到对应 UTC 行（04:44–04:47Z），说明那份日志来自另一实例（生产）的旧镜像。

## 5. 本地定制不可丢

本 fork 独有、上游没有，合并时优先保留：`PROXY_ISOLATION` / `proxyIsolationEnvLocked`、`backupProxyEnabled`、`proxyExclusions`、`proxyBindCaps`、`pinProxyPerKey`、`zenEgressSnapshot()`、`zenShapeClientToolDescriptionsChat/Flat`（zen 出站客户端工具顶层描述 NBSP 整形，2026-11-21 自副线 #188 吸纳——免费层闸按描述字面子串匹配，实测命中即 429 且伪装日额度耗尽、一次请求烧 4 把 key；恒开不设开关）、zen 指纹闸自愈（`zenFingerprintSuspectTokens=100`：barely-used key 吃到伪额度 429 → 同 key 去客户端工具重试一次不 park，恒开）、`internal/toolrename`（出站工具改名，gwconfig toolRename 段，默认关；zen 在出站 body 处改写、其余平台入口改写、restoreWriter 字节级还原——zen toolfilter 真名匹配不受影响）、`ModelRateFilterCN` / `ModelRateFilterGlobal`（wb 分域倍率筛选，2026-11-07 由单值 `model_rate_filter` 拆分，旧键在 `ParseConfigInto` 入口 `migrateModelRateFilterSplit` 逐字段回落自动迁移；CN 过滤 wbcn、Global 过滤 wbgb）、`enforceToolChoiceNone`（`proxy.go`，Cline 侧）、Workbuddy / Trae 分区与 `POOL_STRATEGY`。

面板与运维侧新增的本地定制（2026-11-02/03 用户定，同步时同样优先保留）：健康表出口**手动冷却**（无到期时间，仅「解禁」恢复，`proxyManualCooled`）与绿色解禁/黄色冷却按钮；健康表**代理测试**（测速目标可配置、每出口最多 3 次 HTTPS 探测入在线率/握手统计，不触碰路由冷却）；**批量测试可路由过滤**（反代开关关闭的凭据跳过——Trae/WorkBuddy 只看反代开关不看账号总闸；网关封禁平台整平台跳过）；绑定名 eg-input **中间缩略**（`egShortLabel`）；wb 池状态/实测台账进配置备份（三层口径，见 `MERGE.md` 2026-11-03 节）。

wb vendored 树 server 包手工改动（2026-11-11，re-vendor 时按 ours 保留）：`internal/workbuddy/server/logging.go` 与 `handler.go`——`chatStat` 携带客户端请求 ctx，`done` 落行时客户端已取消且 outcome 为空写回 `OutcomeInterrupted`（客户端断开的 200 请求不再记 `out=success`，handler 构造点传 `r.Context()`）。上游无此机制，同步冲突时优先保本语义。

wb vendored 树手工改动（2026-11-12/13，re-vendor 时按 ours 保留，承上一条）：①`server/logging.go`——done 的改判条件从「outcome 为空」扩为「outcome 为空**或显式 success**」：continue 层在客户端先断开时按设计不补截断终态、以干净 EOF 交给 StreamHint（其补 length 终态返回 nil），handler 开关显式写 success，原条件拦不住（生产 trace 实测「流中客户端硬断记 out=success」）。②`server/continue.go` + `server/handler.go` + `reqlog/reqlog.go`——新增 `reqlog.OutcomeTruncated`（"truncated"）与 `Snapshot.Truncated` 单列：上游段无终态结束（断流）时 continue 层降级补截断终态（`synthTruncation` 置位），handler 的 outcome 开关按 ctx 取消→interrupted、补过终态→truncated、其余→success 分流；Failed 派生公式改为 `completed − succeeded − truncated`（截断既不算成功也不算失败）。③`scheduler/checkin_retry.go`——补签节奏变量 `checkinRetryDelays` 加 `retryDelaysMu` 互斥锁 + `retryDelaysSnapshot()` 快照读：后台补签 goroutine 与测试收尾恢复写曾无锁并发（CI -race DATA RACE，TestCheckinDeferredRetrySucceeds）。④`panel/logstore_test.go`（2026-11-16）——新增 `relDay`/`dayTSRel` 相对日期 helper，四处写死日历日期（2026-11-07/08/09）改为相对时钟：cleanup 按 now−7 保留期清文件，写死日期随真实时钟过期后被重新打开的构造函数当「过期日志」删除（时间炸弹，TestLogStoreBackfillNewestFirst 于 2026-11-16 起稳定复现，CI Vet job 三连红）。上游均无此机制，同步冲突时优先保本语义。2026-11-17 补：该文件已登记进 vendor_workbuddy.py 的 PRESERVE——④晚于 2026-11-15 的全量登记，首次双向 dry-run 抓出漏网。

wb vendored 树手工改动（2026-12-03，承上，同步冲突时优先保本语义）：①`panel/panel.go` 的 modelList 早退条件——本仓是「`len(out)==0` **且** catalogErrs/busyErrs 全空才 503 引导加号，有错继续走 stale 快照回放/502」，上游 #310 改为 `len(out)==0` 且有任何错就直接 502；冲突时保留本仓条件，上游的付费变体列表块（#310）照常并入。②`config/config.go` 的 `ParseConfigInto` 入口同时做两件事——上游新增 UTF-8 BOM 剥离，本仓保留 `migrateModelRateFilterSplit`（旧单值 `model_rate_filter` → CN/Global 双值），顺序为先剥 BOM 再迁移。

wb vendor 对 afree 全局开关的两处依赖（`pool/pick.go` 的 UNABLE_FORCE 判据、`server/admin_tasks.go` 的 ONLY_ROUTER 判据）2026-11-17 改为包级钩子注入：`pool.UnableForce` / `server.OnlyRouter`（nil=上游语义：拒绝兜底/允许补跑），app 装配点接线（`internal/app/workbuddy.go`，`startWorkBuddy` 内）。vendor 树自此零外部 import（独立 module 化前置）。相关测试改 `withUnableForce(t)`（pool 包）与钩子注入+Cleanup（server 包），不再依赖 env——`t.Setenv("UNABLE_FORCE")` 对钩子化的 pick.go 已是死操作，会让兜底测试静默失效（2026-11-17 实测 9 例）。

wb vendor 补丁登记（2026-11-15 完成，历史踩雷记录留档）：活树 vendor 相对基线（源树 HEAD `10d01b4`，2026-11-14 同步）存在大量 afree 历史补丁（config.go 的 Strategy/AccountOrder、livecfg 热字段、panel（app.js/index.go/login.go/mobile.css|js）、auth、usage、多个 `*_test.go` 等 86 文件），曾从未写入 vendor 脚本——**直接跑 `vendor_workbuddy.py` 会把它们全部冲成上游版本**（2026-11-15 踩雷一次，git 回滚救回）。**已全量登记**：86 个补丁文件（修改+新增）整文件进 `PRESERVE_RELATIVE`（dry-run 对基线 diff 全量盘点，逐锚点登记不现实——补丁密度高、漂移风险大，整文件保留与 textcall.go 既有模式一致）；`upstream/dns_test.go`（基线有、活树有意不纳入）进 `SKIP_UPSTREAM_FILES` 拷贝跳过；`config/config.go`+`config_test.go` 的特殊拷贝段加了 PRESERVE 尊重（此前 PRESERVE 写回会被该段的上游拷贝二次覆盖——验证 dry-run `differing: []` 时抓到）。**验证方法**：`main(target_root='.tmp/vendor-dry', preserve_from='modules/workbuddy2api/internal')` 三参齐备（PRESERVE 字节从 preserve_from 读，不传则为空；2026-11-18 module 化后活树路径）后与活树逐字节比对，判据 `differing: []`。上游更新这些文件仍走 `sync_workbuddy.py` 三方合并手工吸收。

已废弃、不要从上游恢复：后台 key rotator（`SessionRotateMinutes` 2026-11-08 随 a8fe356 吸收，见 MERGE 台账；**字段与透出点 2026-11-15 彻底删除**——GET `/opencode/config` 不再回显，旧 config 键经 JSON 未知字段忽略）、`ZEN_KEYS`（Go 源码从不读取）、上游 README 的 compose 配置段。

面板与代理规则域新增（2026-11-24 用户定）：①**全局代理排除** `proxyExclusionsAll`（proxy-config.json 隔离/绑定段）——显式字段取代「kinds 覆盖全部叶子=全局」的推断语义（推断式会被叶集增长瓦解：freepi 立项后旧全局规则静默降级，新增子平台一键代理漏排除）；存量 covered-all 条目由 `migrateProxyExclusionsAll`（initOther 装配点、一次性标记 `proxyExclusionsAllMigrated`）迁入全局集并打日志留痕；全局集只管自动分配（一键代理/延迟重排），手动绑定不受限，不含 `__direct__` 哨兵（直连排除仍是每条目单独设置）。**UI 形态（同日二次定稿）**：代理排除规则区的**顶部框即全局排除编辑器**（chips=全局集暂存、×移除、保存落盘；无追加按钮），规则区不设全局卡片——曾做过"规则区首位全局卡片"形态，因与顶部框数据重复展示被用户否决；每平台卡 ex 只含本平台 kinds（不得用 proxyExcludedFor 过滤，会把全局条目塞进每卡）。②**FreePI 路由白名单** `freepi-config.json` `routedModels`——模型目录每行勾选框即点即存（POST /freepi/config/update），非空白名单时 /v1/models 只列勾选项，strict 闸 `servedModelGate` 的 freepi 分支对"目录内但未勾选"返回 400（区别于编造模型 404）；空 = 全量路由（默认）。目录排序对齐 other 三组口径（已勾选置顶→过期项淡黄 `--amber`+`stale_model_hint`→未勾选垫底），上游下线不清勾选，全选=目录∪过期项；freepi 无手动添加模型。③封禁平台下拉 `PLATFORM_BAN_BASE` 重排为平台展示单一口径（此前 freepi/zen 顺序陈旧）。

WB vendored config 三节死配置删除（2026-11-15，探测结论见会话）：`alerting`（notifier 装配在上游 cmd/server/main.go，afree 无该入口）、`watchdog`（同 alerting）、`update`（原生自更新容器部署 CanInstall 恒 false，afree 从未装配 updater——panel.Config.Updater=nil，update 路由空转）。三节字段+normalizeAlerting/isClockTime/WB2A_ALERTING_* env 映射一并删除；旧 config 文件的对应键经 JSON 未知字段自然忽略，下次面板保存落盘后消失。上游更新这些节时**不走 PRESERVE 恢复**——除非 afree 补齐装配入口（接线 notifier/watchdog/update 前先恢复字段）。

上游功能但**必须由本仓 app 层装配**才生效（2026-10-28 起）：workbuddy 的网关思考档位策略（上游 `thinking` 配置节）。装配点三处，漏任一处都不会报错、只是功能静默失效——`internal/app/workbuddy.go`（启动）与 `internal/app/workbuddy_config.go`（热更新）里的 `up.SetEffortPolicy(effortPolicyOf(cfg))`、`livecfg.Snapshot` 的五个 `Thinking*` 镜像字段、面板四个控件（`thinking.enabled` / `default_effort` / `client_priority` / `override_scope`）。上游同类装配在 `cmd/server/main.go`，本仓没有那个入口。

`modules/workbuddy2api/config.example.json` 是上游仓库根 `config.example.json` 的 afree 快照（2026-11-17 起放 module 根：config 包测试按 `../../config.example.json` 相对路径读它）。它与 PRESERVE 的 `config_test.go` 配对——**不是**跟随上游 HEAD 的活文件：上游更新样例须走 sync 三方合并手工吸收，直接换新样例会让 `TestConfigExampleParses` 失配（2026-11-17 实测）。vendor 脚本把它登记在 `EXTRA_ROOT_PRESERVE`，re-vendor 不丢。

**已随旧引擎移除（2026-11-04 换线）**：Trae 991502 防护三件套（账号会话闸门/读取超时看门狗/断流 Work 回落，原 `internal/trae/`）——vendored trae2api 自带分级冷却/熔断/降权与流中空闲监控（`trae.idle_timeout_seconds`，引擎 `cooldown.*` 三档），防护语义由引擎承担。历史细节（accountGate 权益并发/看门狗 env/Work 回落）见 git 历史与 MERGE.md 归档；旧引擎专属 env（`TRAE_ACCOUNT_PARALLEL_LIMIT`/`TRAE_REMOTE_FIRST_EVENT_TIMEOUT`/`TRAE_STREAM_IDLE_TIMEOUT`/`TRAE_REMOTE_DEBUG`）与 `TRAE_STRATEGY` 一并作废。

## 5b. TraeWork（vendored trae2api）移植规则与全局策略清单（2026-11-04 定稿；**旧线已随 2026-11-30 平台换线退役，本节仅作历史模板与全局策略参照**——`modules/trae2api/`、`internal/trae/`、`scripts/vendor_trae2api.py`、`tacn:`/`tagb:` 前缀均已删除，现行 TraeWork（misakano 基线）见 §3 traework 线与 `scripts/vendor_misakano_panels.py`。§5c 起为现行口径）

**新增其他平台时按此清单逐项适配**——每一条都是换线过程中实测踩坑后的结论，缺一条就是静默缺口。（注意：本节 vendor 相关命令引用的文件已不存在，实操以 §5c misakano 清单为准。）

### 数据与装配
- vendor 树 `modules/trae2api/`（`scripts/vendor_trae2api.py` 生成，勿手改）；域 `internal/trae/`；helper 资产 `internal/trae/trae2api_helper*.go`。
- 配置 `data/trae2api/config.json`（2026-11-05 从顶层散文件迁入子系统目录，与 workbuddy/config.json 同构；config-manifest 显式登记监测；启动时自动迁移旧路径）；运行态同目录（accounts/*.json 快照、state.json 冷却/熔断/禁用+手动冷却、metrics.json）。使用痕迹不进配置监测口径。
- vendored 无热更新：面板保存配置 → 落盘 → `trae2apiRestart()`（先摘除再重启，旧实例先 `Pool().Save()` 防与 30s ticker 竞争写 state.json）。
- 鉴权分层：vendored `cfg.APIKey`/`WebPassword` 恒空（`traeApplyAfreeConstraints` 每次重启强制），真门禁在 afree 网关层；`trae.proxy`（全局）与 per-account proxy 恒清空（出口由 afree 接管，防死配置）。
- 网关 `chat_base` 面板不可改（沿用上游默认；`trae2apiValidateGateway` 保留给配置文件路径——OAuth-only 域拒收）。

### 网关路由与目录
- 网关路由与目录（2026-11-07 合并域化）：对外仅两前缀 `tacn:`（国内 = Trae CN + SOLO CN）/`tagb:`（国际 = Trae Intl + SOLO Intl，随 `intl.enabled`；关闭时 tagb strict-gate 404）。vendored 四 realm 原样运转，afree 层做「目录合并（bare 去重、**交集以 trae 为主**，solo 独有才落 solo）+ 请求翻译」（trae2apiTranslateMerged）。旧四前缀 `trae:`/`solo:`/`trae-intl:`/`solo-intl:` 废除（strict-gate 404）。跨域容灾恒关不变（CrossRealmFailover，tacn/tagb 域透传契约同款）。
- `/v1/models` **域级可路由过滤**：vendored 四域渠道恒全建，无启用凭据的域必须摘除（`routableRealms`）——"列出来的必须调得通"。
- 请求闸 `shouldServeTrae2api` + 可路由数 0 → 503；`platformHasRoutableCredential(platTrae)` 同闸（禁用平台/无凭据跳过路由的判定链共用）。
- Anthropic `/v1/messages` 与 `/v1/responses` 走 `trae2apiCaller`（进程内管道 client 进 vendored Handler，`traeInprocessRoundTripper` 桥接 http.ResponseWriter↔io.Pipe，含 panic recover）。
- combos 别名冲突校验用 `trae2apiModelExists`（静态判定用 `trae2apiPlatformModel`，不随 intl 开关变化——封禁/日志归类需要全前缀）。

### afree 特色注入（vendor 幂等改写，`scripts/vendor_trae2api.py` REWRITES）
- 出口接管 `traectl.StoreHTTPClient`：chat 走 `Client.client()`、续期/额度/签到走 `Store.httpClient()`——两个咽喉全收口。语义：隔离开启且有绑定 → 主→备 fail-closed（`pickBoundProxyFor`）；未绑定/隔离关 → 全局走池开关（`traeUseProxies`）+ `DISABLE_DIRECT` fail-closed（`kit.DisableDirect()` 时直连不放行，返回 `traeFailClosedTransport` 宁弃请求不暴露直连）。
- 反代开关 `pool.RoutingAllowed` 钩子 → `traeRoutingAllowed`（查 `trae-config.json` 的 `routing`，2026-11-17 配置重组迁入；查表缺失=启用兼容，新增身份经 `AccountAddedHook` 显式落 false）；账号总闸=vendored `disabled`（关总闸连带关反代，互锁 wb 同款）。
- 新增身份默认禁用 `accountstore.AccountAddedHook` → `traeAccountAdded`。
- 改名 `pool.Account.SetLabel`（快照文件是持久层，`Store.Load()`+池同步）。
- console 挂载 `/admin/trae2api/`（原版入口；app.js fetch 基址改写 `AFREE_API_BASE='/admin/trae2api/api'` + 契约测试候选路径）。
- 出口接管需要的服务器访问器：`Server.Metrics()`、`Store.Mu()`、`Status.CreditsTotal`（vendor 注入，同步上游时锚点漂移就修 REWRITES——计数失配会 RuntimeError 强校验）。
- `server/textcall.go`（文本工具调用兜底，afree 自有文件，走 PRESERVE_RELATIVE）：流式 `textCallFilter` 与非流式 `extractTextToolCalls` 均有单响应 30 上限 `defaultTextCallMax`（与网关 `internal/textcall.DefaultMaxPerResponse` 同值，超限按正文放行；两层互不重复计数——trae 内层先转，网关对已结构化响应无文本可转）。

### vendor 脚本自检(re-vendor / 改 REWRITES 前必跑)

`scripts/vendor_trae2api.py` 是"从上游克隆重建 vendor 树"的唯一入口,它一旦坏了,上游同步就卡住——而它**曾经同时坏在三处**(2026-11-09 修):

| 缺陷 | 后果 | 教训 |
| --- | --- | --- |
| `REWRITES = {` 缺闭合 `}` | 脚本无法被 Python 解析,整条 vendor 流程跑不起来(HEAD 上坏了很久没人发现,因为没人真跑) | 改完必须 `python -m py_compile scripts/vendor_trae2api.py` |
| `"pool/pool.go"`、`"traectl/refresh.go"` 各出现两次 | 字典字面量重复键**后者静默覆盖前者**,先出现的那组规则直接丢 | 一个文件只能有一个键;新增规则并进现有块,别另起一块 |
| 新规则的 `old` 取自**活树**而非上游 | 活树已含注入 → 上游匹配数 0 → 要么 RuntimeError,要么注入被跳过 | `old` 必须是**上游克隆的原文**,`new` = old + 注入 |
| 五处登记缺口（2026-11-17 双向 dry-run 抓出）：traectl/chat.go 的 SharedChatTransport 访问器与 [trae-chain] WARN+log import、traectl/chat_test.go 的降级 WARN 回归测试、server/chat.go 截断语义注释（补丁未同步）、panel/logstore_test.go（手改④晚于全量登记） | re-vendor 逐一丢失：直连守卫失效、降级排查无门、测试蒸发、注释回退、时间炸弹复活 | dry-run 必须双向：正向「生成 vs 活树」逐字节比对（differing:[]）+ 反向盘点活树多出的文件（extra_in_live 必须全在 PRESERVE）；活树 afree 改动必须落进 REWRITES/PRESERVE/补丁三者之一才算闭环，只写进 PROJECT.md 不算 |

另外,活 vendor 树曾缺 `traectl/refresh.go` 的 `StoreHTTPClient` 接管块(续期/额度/签到出站**没走 afree 出口解析**,`DISABLE_DIRECT` 下会静默直连)。已补齐。

**复核方法(可复用,跑完必须 100% 一致)**:把流程干跑到**仓库外的临时目录**(不要用 `.tmp/`——它虽在 .gitignore,AOCI 观察面仍会扫到其中的新文件,2026-11-17 实测 417 个假阳性 new),再与活 vendor 树逐字节比对;判据是**双向**的:`differing: []`(生成 vs 活树)+ `extra_in_live: []`(活树多出的文件必须全部在登记清单内)。出现差异就是"脚本与活树不一致"——要么规则没生效(功能会丢),要么活树被手改过(re-vendor 会回退),**两种都必须先弄清再同步**。脚本骨架(preserve_from 必须指到 internal 子目录,module 根层文件从其 parent 保留):

```python
import importlib.util, filecmp
from pathlib import Path
spec = importlib.util.spec_from_file_location("vt", "scripts/vendor_trae2api.py")
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
dry = "C:/Users/<user>/AppData/Local/Temp/vendor-dry"   # 仓库外
print("exit", m.main(target_root=dry, preserve_from="modules/trae2api/internal"))
live, gen = Path("modules/trae2api"), Path(dry + "/modules/trae2api")
print("differing:", [str(p.relative_to(gen)) for p in gen.rglob("*")
      if p.is_file() and not filecmp.cmp(p, live / p.relative_to(gen), shallow=False)])
print("extra_in_live:", [str(p.relative_to(live)) for p in live.rglob("*")
      if p.is_file() and not (gen / p.relative_to(live)).exists()
      and p.name not in ("go.mod", "go.sum")])   # go.mod/go.sum 由脚本生成非逐字节保留
```

行为自证:接管是否真的生效,看 `DISABLE_DIRECT=true` 下直连绑定账号的额度查询——日志应出现 `no usable egress (bound exits down or isolation denies direct)`(fail-closed),而不是静默成功。
### vendor 面板族四平台移植要点（WorkBuddy + traework/xhxwork/loomy）

**术语（2026-12-03 勘误）**：四个上游同属 `misakano7545`——
`workbuddy2api-panel`（最早接入）、`traework2api-panel`、`xiaohuanxiong2api-panel`、
`loomy2api-panel`。**不要**把 WorkBuddy 排除在“面板族”之外，也不要说
“workbuddy2api-panel vs misakano7545/*-panel”。真正的区分只有**接入线**：

| 接入线 | 平台 | 脚本 | 方式 |
|---|---|---|---|
| WB 线 | WorkBuddy | `scripts/sync_workbuddy.py` | 三方 vendor 合并（基线 `workbuddy-vendor-baseline.json`） |
| 克隆重建线 | traework/xhxwork/loomy | `scripts/vendor_misakano_panels.py` | 整树拷贝 + 幂等注入 |

**“新增身份默认不参与路由”是四平台共同不变量**。WB 侧由各新增路径显式调用
`SetPoolEnabled(false)`（`panel/login.go`、`panel/import.go`、`panel/apikey.go`，
以及 `pool.Reconcile` 的热重载新号分支）；后加三平台由 `AccountAddedHook`
（仅 routing 无记录才落 false）统一兜底。2026-12-03 审计发现 WB 的 `apikey.go`
与热重载路径漏了这条，已补并加回归测试。

- 后加三树统一走 `scripts/vendor_misakano_panels.py`（整树拷贝 + 幂等注入，EXTRA_ROOT_PRESERVE
  保留 `afree_bridge.go` 门面）；门面只导出桥接层需要的类型/函数/钩子。
- vendor 注入点（REWRITES，锚点计数强校验）：panel app.js fetch 基址
  （`/panel/api/`→`api/`）；pool 反代开关钩子 `RoutingAllowed`（pickLocked 候选过滤，
  含兜底路径）与新增身份钩子 `AccountAddedHook`（**仅 routing 表无既有记录时落 false**——
  池每次启动从 auths 目录重新 Add 会重放钩子，无条件写 false 会覆盖用户设置，2026-12-01 修）。
- 引擎侧 APIKey/api_keys 恒空（`Start()` 装配强制），真门禁在 afree 网关；出站由 app 层
  整体替换 upstream.HTTP/StreamHTTP（动态出口 RoundTripper，DISABLE_DIRECT fail-closed）。
- 面板挂载 `/admin/<x>/`：挂载层必须补 `r2.RemoteAddr = "127.0.0.1:0"`——vendor 面板
  「空密钥 = 仅本机」闸在容器网桥环境下判 RemoteAddr 非环回而 401。
- 模型目录翻译：traework 的 vendored `modelList()` 动态拉取失败时**先回放未超龄的
  上次成功目录**（`modelsServeStaleMax=1h`，stale-while-error，2026-12-04 生产 404
  修复），只有冷启动从未成功过才回落 staticModels（裸名）——静态表没有 `-max` 变体，
  瞬断回落会把在途客户端打成 404；引擎 `resolveModel` 口径裸名=cn 域，网关侧按同口径
  翻译；loomy 模型缓存冷时拉取失败回落兜底表（7 个 imodel/ 模型）。
- 源面板 API（`/admin/<x>/api/*`）不进主 mux，endpoint 审计按 panel_prefixes 豁免。

### 全局策略适配清单（每平台必查）
| 策略 | trae 适配点 |
|---|---|
| 禁用平台（platformBlacklist） | `platformOfModel` 认四域前缀（`trae2apiPlatformModel`）；`bannedPlatformOf` 同链 |
| 无启用凭据跳过路由 | `platform_routability.go` `trae2apiRoutableCount()>0`（总闸开+反代开） |
| 批量测试可路由过滤 | 前端只看反代开关（routing），不看总闸；封禁平台整平台跳过 |
| 代理排除规则 | UI 走 `REORDER_PLATFORMS`（trae 在列），自动分配过滤 kind=`trae`；手动绑定不受限 |
| 走池开关 | `trae-config.json` `useProxies`（nil=走池；2026-11-17 迁入） |
| 代理隔离（PROXY_ISOLATION） | `traeStoreHTTPClient` 隔离语义（绑定 fail-closed / 未绑定全局） |
| DISABLE_DIRECT | 直连哨兵与池空兜底直连均不放行 |
| ONLY_ROUTER | `runBackground` 里 `kit.OnlyRouter()` 禁 vendored `RunBackground`（签到/额度刷新）；metrics/池状态落盘是基础设施照常 |
| 配置导入导出 | 备份 trae 段 `{config, routing, accounts}`（`trae2apiBackupSnapshot`/`trae2apiRestoreBackup`，旧引擎形态报错（不再兼容旧格式））；KeepEnabled["trae"] 隔离护栏 |
| 数据清空（delete-all） | `clearTrae2apiAccountsForDataDelete`（删快照+清绑定/路由+重启） |
| 出口健康观测 | `traeObserveTransport` → `recordProxyOutcome(pkTrae,...)`；请求日志 `[req]` 账号/出口列经 `setUpstreamInfo/Exit` |
| 模型黑名单 | realm scope 封禁（`TraeModelBannedIn(ch.Realm, bare)`）；黑名单页探测 `trae2apiProbeBlacklistedModel`（进程内最小 chat） |
| 上游永久错误自动拉黑 | vendored 引擎自带模型级冷却（3003 等）；`/v1/models` 出口按 realm 过滤 |
| 请求日志 | `[req]` 行 acct 列=池序号（`trae2apiUpstreamLabel`） |

### 面板三区约定
- 凭据表 10 列（换线前列序恢复）：#/账号/状态(含 token 过期行+签到竖徽章)/额度(剩余/总)/今日累计token/最近使用/代理绑定/操作/反代/总闸；上方只放 刷新余额+全部签到，添加账号/批量组/复位保存 在表格下方。
- 配置区两列（wb-config-grid 同款）：左列=单账号并发/熔断/冷却/流空闲（引擎吞吐组），右列=CN/Intl 双域费率过滤（各 0/0.1/0.2/0.3/0.5/1，CN 过滤 tacn、Intl 过滤 tagb，旧单值仅回落）+自动签到+签到时点+拒绝未知模型+会话粘性+国际版域；右下角 放弃修改→保存配置。
- 模型目录：realm 徽章+倍率+Ban（scope 落地为合并域 `tacn`/`tagb`：面板上报 vendor 的内部 realm，`normalizeTraeScope` 折到所属合并域——直接透传会让 scope 落空变成跨域全域封禁；旧引擎词汇 remote/traecode/traework 仅为存量记录保留）。
- 加号三通道：helper 网页授权（铸 EC P-256 设备密钥补齐快照）/粘贴 `token----refreshToken`/原版面板导入 JSON/ZIP；裸 JWT 拒绝。
- i18n：新文案全走 I18N 词条（2026-11-08 起 key→{en,zh} 结构）（键尾无空格、撇号用 JS 双引号包 key——`account's` 未转义炸过整块脚本）；改完跑 `scripts/i18n_audit.py` + `i18n_reverse_audit.py` 双向清零。

### 已知边界（如实展示）
- 今日 token 计数重启后从引擎 recent 流水重建（近 100 条窗口），弱于旧引擎全量持久化；累计/最近使用不受影响。
- 签到徽章显示最近一次动作结果（引擎池 state.json 持久化）；从未执行过签到不显示徽章。
- `max_tokens=1` 上游稳定 3003（引擎边界，忠实透传）；`mt≥8` 正常。
- vendored 无手动重排序/探测模型下拉（引擎权重调度+额度连通性验证设计，用户拍板沿用）。

## 6. 部署:本机测试,iStore 生产

**两台机器各有一个叫 `afree` 的容器,职责不同**:本机是测试容器,iStore 是生产。判断生产看**流量**而不是容器名——只有 iStore 的 `docker logs afree` 里有实时请求行(`| #NNN | hh:mm:ss | ... | 200 | ... tok=...`),本机的只有启动初始化日志。

### 本机:测试容器(改完代码在这里验证)

compose project `tokenapp`,文件 `D:/DockerApp/tokenapp/docker-compose.yml`(同一文件还管 `newapi`、`mihomo`),数据卷 `D:/DockerApp/tokenapp/afree`,端口 3457。

```bash
docker build -t afree-proxy:test-$(date +%Y%m%d-%H%M) .    # 本地构建,约 20 秒
# 把 docker-compose.yml 里 afree 服务的 image: 换成新 tag
cd /d/DockerApp && docker compose up -d afree
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:3457/health    # 期望 200
docker logs afree --tail 10
```

本机构建几十秒就完事,**不要为了验证去等 GitHub Actions**(一次 10 分钟,纯浪费);CI 只服务生产镜像。

### iStore:生产

`root@istore`,compose 文件 `/docker/app/docker-compose.yml`(`AFREE_IMAGE=ghcr.io/xd88dx/afree-proxy:latest`),数据卷 `/docker/app/afree`,端口 3457。

**生产由用户手动同步**:本机测稳后推 `main`,CI 构建 GHCR,用户自己在 iStore 上 `cd /docker/app && docker compose pull afree && docker compose up -d afree`。agent 不要主动去 `pull` / `up -d` 生产容器。

**agent 可在用户显式授权后代为执行**(2026-11-06 先例):`docker pull ghcr.io/xd88dx/afree-proxy:latest` → `bash /docker/app/rebuild.sh afree`。注意 `/docker/app/rebuild.sh` 只做 compose stop/rm/up,**不含 pull**——只跑脚本等于还在跑旧镜像。判断生产是否落后:`git show -s --format='%h %ci' origin/main` 对照 `docker images --format '{{.CreatedAt}}' ghcr.io/xd88dx/afree-proxy:latest`,镜像构建时间晚于 HEAD 提交时间才包含该提交。更新后验证:`docker stats` CPU 回落正常、`docker logs afree --since 2m` 出现各状态恢复行(zen usage / cline trace / proxy health restored)、`/health` 200。

生产验证口径:`docker inspect afree --format '{{.Image}}'` 的 digest 变了、`docker ps` 为 `Up`、`GET /health` → 200、日志出现实时请求行。

iStore 的面板密码是 `233@.afree`(与本机 compose 里的值不同);登录走 `POST /admin/api/login`,未登录时 `/admin/` 只返回约 3KB 的登录页,登录后才是完整面板。

**不要用 `docker run` 重建**:会丢掉 compose 标签与 project 归属。`docker-compose.yml` 里凭据是明文,而终端输出会对凭据脱敏——不要拿脱敏后的占位符去改文件。

### 本机配置同步脚本

`D:/DockerApp/tokenapp/afree/` 下的 `*.json` 由 `C:/AppSelf/!Apps/AutoTool/rsync/task/sync-istore-docker.ps1` 从 iStore 拉(定时任务 `sync-istore-docker`,每 10 分钟):

- 默认(定时任务):先经 SSH 取 iStore 侧 `tk-relay-run.py --json` 三指纹作门禁,全未变直接退出;任一变化才 rsync 拉镜像并部署 afree/mihomo,随后跑 `newapi-dbsync.py` 与 `gen-socks.ps1`。
- 加 `-Deploy`(`C:\AppSelf\!Tools\同步立即生效.cmd` 手动入口)才跳过门禁强制部署;门禁不命中时手动 `.cmd` 仍会跑完 Part2(newapi 库)/Part3(socks 列表)。
- 同步语义(2026-12-15 复核):学习表(cline streamRequired / zen endpoints+modelAliases)不落盘、不进备份;`afree-config.json` 七字段白名单(adminLogEnabled/strategy/combos/modelBlacklist/platformBlacklist/exclusivePlatforms/toolRename)单向同步,`sessionSecret`/`clientKeys` 本机保留;WB `pool.account_share` 本地计算保留;auths 的 `*.bak` 不部署不剪除;deploy-state 对镜像已消失条目自动 GC。

**compose 不在同步范围内,端口映射要手工维护**:脚本只搬 `mihomo/config.yaml` 和 `afree/*.json`,不碰 compose。iStore 的 mihomo 走 `network_mode: host`,配置里写了的 listener 端口自动绑到宿主机;本机是 bridge + 端口白名单(`D:/DockerApp/docker-compose.yml` 的 mihomo `ports:`)。所以 **iStore 每新增或改动一个 listener 端口,本机都要手工同步那一行**。判据是容器内 `docker exec mihomo netstat -lnt`(能看到监听)与宿主机 `/dev/tcp/127.0.0.1/<port>`(连不上)不一致——看到这种组合就是漏了映射。踩过的例子:iStore 新增 `12308` 未映射,补上之后 iStore 又把它改成了 `10086`。

早先的 v2 默认就部署,导致本机容器每 10 分钟重启一次:因为 **iStore 上正在服务流量的实例会持续改写 `currentIdx`、`accounts` 状态、`egressBindings` 这类运行时字段**,「iStore 侧文件 sha256 变了」的防抖判据于是每次命中。该判据在 v3 已移除,不要再加回来。

本机自建镜像 tag（`afree-proxy:*`）只保留最近 7 个（2026-10-30 用户定，从 3 提到 7）。tag 口径：本机一律用 `test-YYYYMMDD-HHMM`——本机容器跑的镜像就是测试镜像，不再区分 `prod-*`/`test-*` 两套 tag（旧台账里的 `prod-*` 标签是历史产物，`prod-*` 只存在于 GHCR 的 CI 发布语境；本机构建新镜像时不要再打 `prod-` 前缀）。

**本机部署流程（2026-10-30 用户定，维持 test-* 命名 + 每次部署更新 compose）**：

1. 构建：`docker build -t afree-proxy:test-YYYYMMDD-HHMM .`（在仓库根，时间取当前时刻）；
2. 更新 `D:/DockerApp/tokenapp/docker-compose.yml`（tokenapp 项目）里 `afree` 服务的 `image:` 行为该 tag。**该行是多 agent 共写点**：改前先 `grep -n "image: afree-proxy" /d/DockerApp/tokenapp/docker-compose.yml` 看当前值——若与上次部署不同，说明有并行部署，先确认那个镜像的来历再覆盖；
3. `cd /d/DockerApp && docker compose up -d afree`（不要用 `docker run` 手工重建，会让容器脱离 compose 管理）；
4. 验证：`docker compose ps` + 容器 healthy + `/v1/models` 或面板探活。

## 6b. 独享平台（BACKUP_NODE，2026-12-07 用户定）

多实例部署时，某些平台只允许一个实例在线（多实例登录/保活会互踢）。用实例角色隔离接入：

- `BACKUP_NODE` 默认 **false** = 独享实例：所有平台正常接入；
- `BACKUP_NODE=true` = 备用实例：**「独享平台」列表内的平台完全不存在**——`/v1/models` 不列、请求 404（不是封禁 503）、面板无页签/仪表盘卡片、管理 API 404、目录刷新/freepi credits/各平台维护任务零上游调用；数据保留但完全不碰。
- 列表存 `afree-config.json` 的 `exclusivePlatforms` 段（键空间同封禁平台：`cline/zen/workbuddy/traework/xhxwork/loomy/freepi/other:<slug>`），面板「网关设置 → 封禁平台」下方「独享平台」维护，保存实时生效。
- 运行期把已在跑的平台加入列表：vendor 四平台（workbuddy/traework/xhxwork/loomy）子系统会被 `Stop` 掉（停止调度/发现/刷新）；重新启用需重启进程（面板文案已注明）。目录刷新器与 freepi credits 每轮实时判定，无需重启。
- 判定包 `internal/exclusive`（`IsHidden = BackupNode && 列表内`）；网关入口 `HiddenPlatformOf`、目录聚合逐段跳过、管理路由 `adminHiddenGuard`、维护启动条件与 catalog refresher 均消费同一判定。备份导出/导入含该列表。

## 7. 死配置判据（本仓）

不要把本仓没有路由入口的上游端点暴露成面板开关。判据：`grep -rn '"/v1' internal/app/*.go | grep -v _test` —— 主 mux 只注册 `/v1/chat/completions`、`/v1/messages`、`/v1/responses`、`/v1/models`、`/v1/health`（另有不带 `/v1` 前缀的同名别名路由与 `/health`；旧 trae 授权端点 `/api/web-auth`、`/trae/oauth/helper` 已随 2026-11-30 平台换线移除）；workbuddy 的 `/v1/embeddings`、`/v1/search`、`/v1/fetch`、`/v1/images/*` 从未挂到主 mux（生产一律 404）。

## 8. 面板文案与中文翻译（每次改面板 / 同步上游必查）

`internal/panel/html.go` 的界面是**英文原文 + `I18N` 对照词典**（2026-11-08 起 key→{en,zh} 结构，88f341e；词典自 e5b5add 起在 `internal/panel/i18n.go`，由 html.go 尾部拼回页面）+ `T()`/`data-i18n`（title/placeholder 走 `data-i18n-title`/`data-i18n-placeholder` 专属 key，伏笔 dbc476c/46d03e4）**双层结构。`LANG === 'zh'` 时由三条路径替换：

| 路径         | 实现                                                      | 覆盖对象                       |
| ------------ | --------------------------------------------------------- | ------------------------------ |
| 静态文本节点 | `i18nTextNode` + `i18nSubtree` 的 TreeWalker              | 标签、hint、按钮、表头、说明段 |
| 属性         | `i18nAttrs`（`attributeFilter: ['title','placeholder']`） | 悬浮提示、输入框占位符         |
| JS 字符串    | `T('...')`                                                | toast、动态拼接的行、状态标签  |

**未进词条的文案在中文界面下会原样显示英文**——这是本仓最常见的「功能做完但界面半中半英」缺陷。

### 8a. 硬性规则（2026-11-09 用户定）：新增文案必须走 i18n 机制，禁止裸英文

任何新增/修改的面板文案都必须走下表某一条路径，并在**同一个改动**里把词条补齐。不允许"先写英文、以后再说"——中文界面下露英文即视为未完成。

| 文案形态 | 必须这样写 |
| --- | --- |
| 纯文本节点（不含子元素） | 加 `data-i18n="<slug>"`，或让文本节点原文精确成为词典键 |
| **含内联标签的段落**（`<code>`/`<b>`/`<a>`/`<span>` 混排） | **必须**用 `data-i18n="<slug>"` 属性键。翻译机制按单个文本节点匹配，内联标签会把句子拆成几段、每段都凑不成完整键 → 这类段落用文本节点键**永远翻不出来** |
| 带超链接的段落 | 拆成「`<span data-i18n=前缀>` + 保留的 `<a>` + `<span data-i18n=后缀>`」，链接在两种语言下都保留（整段 `data-i18n` 会 textContent 覆盖、把链接吃掉） |
| `title` / `placeholder` | `data-i18n-title` / `data-i18n-placeholder` 专属 key（属性值原文含标点） |
| JS 动态拼接 / toast / 状态标签 | `T('...')` 且键在表内；禁止把中文写进 HTML/JS 模板（切英文界面会露中文） |
| `<option>` 选项文案 | 元素上加 `data-i18n`，不要只靠文本节点匹配 |

新词条一律用**语义 slug**（`account_rotation_strategy`、`proxy_isolation_hint`），不要拿整句英文当键——整句键在标点被改动后会静默失配。slug 词条与旧「原文当键」的词条可以共存（同一个词典对象）。

**审计脚本扫描范围（2026-12-01 修复盲区）**：`i18n_audit.py` / `i18n_reverse_audit.py` /
`endpoint_audit.py` 的平台片段扫描清单必须包含**全部**平台包的 `panel_tab.html` /
`panel_nav.html`。此前清单只含 cline/zen/workbuddy/other/freepi，新平台接入后若不补进
清单，其片段的静态文本（label/h3/option 文案）永远逃过叶子检查——静默漏检。新平台接入时
先补扫描清单，再跑正向审计，最后用浏览器切中文界面逐页核对一次（脚本只查词典键覆盖，
不查运行时实际翻译效果）。

**提交前必须跑**（退出码非 0 即视为未完成）：

```bash
python scripts/i18n_audit.py            # 五遍：T() 键、data-i18n 键、含内联标签的文本块、title/placeholder 裸英文、静态叶子文本裸英文
python scripts/i18n_reverse_audit.py    # 孤儿候选（仅参考，勿直接删）
python scripts/endpoint_audit.py        # 端点闭合性对账（CI 也跑）：handler 消费面 / 前端 api() 调用 / wbCall→vendor 三方向
```

`scripts/endpoint_audit.py`（2026-11-19 新增，已接入 CI Vet job）固化 handleWkbdShareOptimize 漏注册事故的对账判据：handler 定义必须被 mux 注册/非注释引用/单行 gateway 过渡别名三选一消费，前端静态调用与 wbCall 必须命中注册路由；动态拼接调用显式计入 skip 不静默漏过。新增端点后跑一遍即知是否漏挂路由——编译与 vet 都不查这一层。

`i18n_audit.py` 的第三遍就是这条规则的守门员：它枚举「自身有文案且子元素全是行内元素」的元素，整段不在词典里又没 `data-i18n` 就报缺口——2026-11-09 修掉的 9 处（代理列表提示、代理隔离提示、请求日志标题、WorkBuddy 配置标题、AMDCloud/TokenHarbor 取 key 提示、侧栏页脚两行）都是它检出来的。

### 8b. 逐项自查
——这是本仓最常见的「功能做完但界面半中半英」缺陷。每次开发新功能或同步上游后，逐项自查：

1. 新增/改动的 HTML 可见文本，在 `I18N` 里有**同名键**（或 `data-i18n` slug 键）（机制匹配的是文本节点 `trim()` 后的整段原文，不是关键词）。
2. 新增的 `title` / `placeholder` 说明性文案同样要有词条，键为属性值原文（含标点）。
3. JS 动态拼接的文案一律走 `T('...')` 且键在表内。不要把中文直接写进 HTML/JS 模板——切到英文界面会露出中文。
4. 允许不译的只有：model id、key 名前缀、纯示例值（`0.5`、`22`、`4096`）、单位、纯技术标识，以及**标识词与技术值**——域前缀名（TraeWork 的 `tacn:`/`tagb:`，WorkBuddy 的 `wbcn:`/`wbgb:`——是模型 ID 组成部分不是文案）、reasoning effort 档位（`xhigh`/`high`/`medium`/`low`/`minimal`）、产品名（`Token Factory`）。2026-10-29 用户定：这类词进词条反而制造假翻译。

排查遗漏：

```bash
# 面板里所有 tooltip 原文，逐个确认在 I18N 有同名键
grep -o 'title="[^"]\+"' internal/panel/html.go | sed 's/^title="//;s/"$//' | sort -u
# 面板里所有 placeholder 原文（示例值可跳过）
grep -o 'placeholder="[^"]\+"' internal/panel/html.go | sed 's/^placeholder="//;s/"$//' | sort -u
```

注意 `I18N` 是 JS 对象字面量：**同名键写两次不会报错，后者静默覆盖前者**，界面会显示成你以为错的那条。新增词条前后都 `grep -n "'<原文>'"` 确认只有一处。

## 9. 面板凭据表格对齐约定（2026-10-29 用户定）

8 个平台的账号/key 表（tbody id：`accountTableBody`（cline）/ `ocKeysBody`（zen）/ `wbAccountsBody`（workbuddy）/ `traeworkAccountsBody` / `xhxworkAccountsBody` / `loomyAccountsBody`（misakano 三平台）/ `otherKeysBody` / `freepiKeysBody`，以 `PLATFORM_SPECS`/`MK_PLATFORMS` 表驱动为准）：**所有列的表头与内容居中，唯独账号/Key 列（各表第 2 列）表头居中、内容左对齐**。实现集中在 `internal/panel/html.go` 的 CSS 追加段（`table:has(#xxxBody) th` + `#xxxBody td` + `td:nth-child(2)` 左对齐覆盖）；flex 容器（状态列的竖排栈、签到竖徽章）`text-align` 管不到，用 `justify-content:center` 单独处理。新增平台表格时把 tbody id 加进该规则，不要逐 td 写内联样式。

## 10. 审计遗留台账(2026-12-02 用户定:先记录,处理方案见各条)

来自 docs/AUDIT-2026-12-02-ccd974e-to-HEAD.md §5 与用户质询确认的遗留项。每项附已核实的代码事实与处理方案;**动手前按各项「判据」复核现场,不得凭本台账直接改**。

### L1 misakano 三平台 afree 增量配置迁顶层(用户已定性:布局选错层)——**已实施(2026-12-02)**:域包 XConfigPath() 指向顶层 trae/xhx/loomy-config.json(命名口径 cline/zen/freepi/wkbd/trae/xhx/loomy);kit.MigrateDataFile 搬旧子目录文件;旧线 trae-config.json 残留自动归档 .bak-traeline(归档条件=顶层残留+子目录现役并存,重跑不误归档现役文件);manifest 顶层 glob 自动纳管。

- **事实**:wb/旧 trae 的 afree 增量在顶层(`wkbd-config.json`/`trae-config.json`),manifest 顶层 glob(`*-config.json`)自动纳管;misakano 增量被 4eb0ae9 放进平台子目录(`traework/tw-config.json`/`xhxwork/xhx-config.json`/`loomy/loomy-config.json`,名字另起),glob 收不到→显式登记是唯一防线,漏登记即监测失明(2026-12-02 审计缺陷 D 的根因)。域包缓存路径:traework.go twConfigPath/xhxwork.go xhConfigPath/loomy.go lmConfigPath。
- **方案**:三域包 `<x>ConfigPath()` 改顶层 `kit.ResolveDataPath("<platform>-config.json")`;Start 装载前加一次旧路径搬迁(子目录文件存在且顶层不存在→rename,保留旧文件兜底);`internal/app/misakano_backup.go` 的 XConfigPath 包装与 admin_data 清理段自然跟随;manifest 保留显式登记(防御性,删不删皆可——顶层 glob 会收);README/PROJECT 数据目录表同步。
- **判据**:迁移后生产/测试 DATA_DIR 顶层出现三个新 config 文件、子目录旧文件不再被读写;manifest entries 含新路径;备份导出回放闭环。

### L2 misakano per-账号代理绑定补实现(用户已定性:移植遗漏,非不可实现)——**已实施(2026-12-02)**:vendor 三树出站钩子(traework/xhx client.ProxyFor 返回 RT、loomy server.EgressRTHook+upstream ctx 载体;chat/SSE 主路径钉定,维护流量平台级——与 wb 全出站钉定的差异记录在案);afree 三域包绑定层(顶层意志文件 bindings 段;traework/xhxwork 键=uid、loomy 键=账号名)+面板 accounts/proxy 端点+绑定列恢复(三平台 proxy=true)+failover 适配器真实现(Pairs/Entries/Rebind/RebindAll/RebindMain);vendor 锚点登记 vendor_misakano_panels.py(重放验证 traework 逐字节一致)。

- **事实**:wb 绑定能力来自 vendor 上游自带 `ProxyFor ProxyFunc` 钩子(modules/workbuddy2api/internal/upstream/client.go:964,per-request 按 *auth.Auth 解析);misakano 三树无此机制,但出站收敛点各仅 1-2 处(traework doJSON:312/doJSONBalance:1497、xhx httpClient:423/streamClient:686、loomy HTTP.Do:141),且出站方法均持 *auth.Auth(ChatStream/FetchModels/RefreshToken/Checkin*)。2026-12-02 审计按「禁止死配置」摘除了 UI(三 tab 绑定列+两按钮,report §C),注释误写「不可实现」已勘正。
- **方案**:①vendor 三树注入 ProxyFunc 式钩子(var 钩子 + 收敛点判定,锚点登记进 scripts/vendor_misakano_panels.py,EXTRA_ROOT_PRESERVE 不覆盖);②afree 绑定存储(意志文件 bindings 段,键=uid/账号名);③恢复面板绑定列+saveMisakanoEdits 提交+accounts/proxy 端点;④failover_bindings.go 三平台适配器换真实现(Pairs/Rebind/RebindAll);⑤ruleKindsFor 已放行无需再动;⑥测试(解析/主备 fail-closed/与走池开关交互/禁用账号跳过)。
- **判据**:面板选出口→保存→重载仍在;请求经绑定出口发出(recordProxyOutcome 可见);换订阅出口后绑定跟随 Reanchor。

### L3 misakano 账号级真探活(Test 按钮)——**已实施(2026-12-02)**:前端直调挂载源面板单账号 balance 端点(traework/xhxwork POST /panel/api/accounts/{uid}/balance、loomy POST /panel/api/accounts/{name}/balance,挂载层已补环回),成功展示真实余额、死凭据展示上游原话;批量走 balance/balance_all 与 wb 的 balance_all 同语义;mk_routable_local 死键清理。

- **事实**:testMisakanoAccount(html.go)现只读本地快照报「可路由(仅本地状态,未发上游探测)」;vendor 真探活端点已确认存在:traework2api 与 xhx2api 面板均有 `POST /panel/api/accounts/{uid}/balance`(panel.go:100/109,单账号余额探测);loomy 是 account 服务客户端(accClient,余额/配额接口)。模型级真探测已由 MisakanoProbeModel 覆盖(黑名单 Test 面,2026-12-02 修)。
- **方案**:afree 侧加 `POST /admin/api/<x>/accounts/test` 端点:traework/xhx 经 mkPanelApi 代理到 vendor 单账号 balance 端点(带 withAuth cookie,挂载层已补环回);loomy 经 accClient 余额接口(或引导源面板);前端 testMisakanoAccount 改调新端点,结果按 vendor 响应展示(真余额/真实错误)。批量 Test all 同理走 vendor `POST /panel/api/balance`。
- **判据**:Test 按钮返回真实上游数据;死凭据报上游原话而非「可路由」。

### L4 loomy accClient 出口盲区——**已实施(2026-12-02)**:Subsystem 暴露 Acc 字段,applyLoomyEgress 对 accClient.HTTP 挂动态出口 RoundTripper(Timeout 30s 保留 vendor 原值)。

- **事实**:loomy 账号服务客户端(account.NewClient,account.go:85-94)自建 `&http.Client{Timeout:30s}` 走 `cfg.Proxy`(引擎配置的静态代理),不经 afree 动态出口——走池开关/隔离/DISABLE_DIRECT 对该链路不生效(与 traework/xhx 的 s.Up 已接管不一致)。构造点 internal/loomy/loomy.go:324(Start)与热改路径。
- **方案**:与 L2 同沟——afree 注入 HTTP 客户端覆盖(门面导出 account 客户端的 HTTP 字段已公开,直接 `accClient.HTTP = &http.Client{Transport: egressRoundTripper{kind: exitpool.KindLoomy}}`,Timeout 30s 保留),Start 与 egressRebind 两处挂。
- **判据**:loomy 账号服务请求在 recordProxyOutcome 的 loomy kind 下可见;DISABLE_DIRECT=true 时该链路 fail-closed。

### L5 egress header_timeout 热改不生效

- **事实**:vendor SetTimeouts→setHeaderTimeout(traework client.go:1855-1867)对 Transport 走 `SetResponseHeaderTimeout` 接口断言;afree 的 egressRoundTripper 内层是 ClientForProfile 的**全局共享缓存 Transport**(pool_client.go,按 proxyURL+profile 键全平台复用)——热改会跨平台竞态,故 2026-12-02 审计决定不做,注释固化(traework_egress.go applyPlatformEgress 头注释)。后果:upstream.header_timeout_seconds 改后需重启生效;SSE 流内空闲由引擎 idle 看门狗兜底,影响面=首字节等待上限。
- **方案(候选,按需)**:A. 维持现状(重启生效,文档已写明)——零风险;B. egressRoundTripper 实现 SetResponseHeaderTimeout 接口,转发到「当前解析出的出口 client」——热改即时生效但仍落在共享 Transport(竞态未消,不推荐);C. 每平台克隆独立 Transport——内存与连接池开销换隔离,彻底解。
- **判据(若做 B/C)**:改 header_timeout 保存后,在途新请求立即按新值执行。

### S17 入站 IP 黑名单 XFF 信任面(厂商取舍,2026-12-06 审计注明)

- **事实**:vendor `requestClientIP` 在 TCP 对端为环回/私网时采信 X-Forwarded-For 首段(防黑名单被一行 header 绕过)。局域网客户端直连网关(对端在私网)可伪造 XFF 绕过黑名单或向日志塞任意 IP——iStore 部署(局域网直连)正落在此信任窗口内。
- **处置**(2026-12-06 用户定):仅文档注明(README「入站 IP 黑名单的信任边界」节),不改 vendor 行为;内网安全边界用网关层认证承担。

### L6 vendor NormalizeIPBlacklist CIDR 未 Unmap(厂商分歧)

- **事实**:modules/workbuddy2api/internal/livecfg/livecfg.go NormalizeIPBlacklist 的 CIDR 分支 `p.Masked()` 未 `p.Unmap()`(裸 IP 分支有 Unmap);Blocks 对客户端地址已 Unmap。后果:写成 v4-mapped IPv6 CIDR(::ffff:1.2.3.0/120)永不命中;常规 v4 写法(1.2.3.0/24)不受影响。属 vendored 上游行为,afree 未改写。
- **方案**:按「厂商分歧倾向只报告」维持不改;路径=向 workbuddy2api-panel 上游反馈,或合并线吸收上游修复后随线跟进。若生产实际用到 v4-mapped 写法(目前未观察到),再议本仓侧分歧补丁(须登记 vendor 分歧台账+vendor 脚本锚点)。
- **判据**:上游修复后 `::ffff:1.2.3.0/120` 形态条目可命中 v4 客户端。

### L7 存量 trae combo 别名清理

- **事实**:platformHasRoutableCredential(platform_routability.go:14)对未注册平台返回 true→存量 combos.json 里的 `platform:"trae"` 别名仍进 /v1/models(经 resolveCombo→请求时 400,因为 tacn/tagb 已不在目录);combos.go 的 ImportCombosBackup 在**导入时**剔除旧 trae combo,但本机已落盘存量不经导入路径,无清理。用户数据,代码侧不强清(2026-12-02 报告 R5 口径)。
- **方案**:运营手动清理——面板「自定义别名」页删除 platform=trae 的条目(判据:目标形如 tacn:/tagb: 前缀,2026-11-30 换线后必 400);或下次全量备份导入时被 ImportCombosBackup 自动剔除。不做代码强清。
- **判据**:/v1/models 不再出现指向 tacn:/tagb: 的别名条目。

### 优先级建议(2026-12-02)

L4(约 15 行,立即可做)→ L1(带迁移的布局统一)→ L3(真探活)→ L2(绑定补实现,最大)→ L5/L6/L7(维持/等上游/手动)。

## 11. 平台共通面归一化（2026-12-03 起，追加式）

目标是新增平台/改共通行为时只动一处，而不是逐平台复制。已完成与待办：

| 面 | 状态 | 落点 |
|---|---|---|
| 平台元数据单一来源（后端） | 已做 | `platform.Descriptor` + `platform.Default`：可路由/目录/走池开关/探测/出口规则 kind/别名与封禁键合法性全部由描述符声明，共享层（gateway/blacklist/exitpool）只查表；新增平台 = Kind 常量 + 一个描述符 |
| 平台元数据单一来源（前端） | 已做 | `PLATFORM_SPECS` 一张表派生 `EG_KIND_TO_PK`/`BIND_TBODY`/`REORDER_KINDS`/`REORDER_PLATFORMS`/`BLACKLIST_PLATFORM_LABEL`/`PLATFORM_BAN_BASE`/导入 KeepEnabled 行 |
| 平台注册完整性 | 已做 | 未注册平台可路由性改为 fail-closed；`platform_registry_test.go` 校验 8 键、Catalog、标签、前缀与 Other 保留表一致 |
| 平台键单一来源 | 已做 | `internal/blacklist` 的 `PlatXxx` 引用 `internal/platform.KindXxx` |
| 目录能力点 | 已做 | `platform.Catalog`（`ModelEntries`）；`platformModelIDs`/批量封禁走 registry |
| 目录刷新调度 | 已做 | `internal/catalog.Refresher` + `internal/app/catalog_refreshers.go`；7 条线统一 5min + 启动首刷，WB 保留 vendor 10min TTL |
| 新增身份默认禁用 | 已做 | 四平台共同不变量；WB 补齐 `apikey.go` 与热重载新号，后加三平台由 `AccountAddedHook` 兜底 |
| 删除/清空一致性 | 已做 | zen/other 清 `KeyNicknames`；loomy 清代理绑定；misakano 清空补 `state.json`/`usage.jsonl`/`bindings` |
| 备份运行态 | 已做 | misakano 三平台补 `state.json` + `usage.jsonl`；other state 事实合并改嵌套感知 |
| 账号/凭据管理（后端） | 已做 | `internal/keypool` 统一 routing/routing-all/proxy/proxy-clear/delete 五端点；update/reorder/get/test 保留平台差异 |
| 账号/凭据表（前端） | 已做 | `renderAccountTable` 统一行装配 + `opts.heads` 表头同源派生：表只声明列数组（含表头），空表 colspan 由列数派生。8 个 panel_tab.html 的静态 thead 已清空，增删列只改一处 |
| 备份接线 | 已做（v4） | 线格式：`platforms.<kind>` 段（`internal/backup/platforms.go` codec 表），具名字段 `json:"-"`，版本只接受 4。导入落盘：`internal/app/import_steps.go` 有序步骤表（顺序有语义，黄金顺序测试锁定）。新增平台 = 一条 codec + 一条导入步骤，两处都有覆盖测试 |
| 分发链 | 已做 | 前缀归属：`platform.PrefixTable` 单一来源（`RoutePlatformKeyOf` 查表、前缀互斥有测试）。执行器分发：`gateway/dispatch_table.go` 两张登记表（chat 处理器 / responses-messages 调用器）+ 覆盖测试；wb/zen/cline 因方言与判定结构不同显式登记为 special-cased。新增前缀平台 = 表里加一行 |
| 数据清空 | 已做（注册表驱动） | 各平台描述符挂 `ClearFn` + `ClearDataKey`，`handleAdminDeleteAllData` 遍历 registry；`TestDeleteAllDataDrivesNewPlatform` 用假平台证明不改 handler 也能被清理。顺序（停池→删盘→重启）留在各 `clear*` 内 |

归一化原则：只统一“问法”和共享编排，各平台“答法”（凭据启用语义、模型命名空间、
持久化形态、媒体可服务性等）保留在适配器内。

## 12. 2026-12-04 生产刷新故障修复台账（xhxwork + loomy）

**事故**：生产环境 xhxwork / loomy 的模型目录刷新与额度刷新都不工作，且失败完全
不可见。逐项根因与修复（均已本地容器冒烟验证）：

| 现象 | 根因 | 修复 |
|---|---|---|
| loomy 额度永远停在 2026-12-01 | `quota_refresh_minutes` 是**死配置**：全仓无代码读取，也没有周期额度刷新循环；只在人工点「刷新额度」时更新 | 新增 `internal/loomy/quota_refresh.go`：周期刷新器（间隔读配置支持热改，抖动错峰，`QuotaStop` 随子系统关闭）+ `RefreshQuotas()` 按账号经绑定出口拉 `points/records`，写回并落盘，跳过/失败分别计数留日志 |
| loomy 刷新后的额度重启后回退 | 刷新只改账号字段，不改 pool 脏标记，autosave 不触发，`state.json` 的 quotaAt 停在旧值；重启时 `ApplyState` 用旧快照覆盖 auths 新值 | 额度刷新成功后显式 `Pool.Flush()`（桥接新增 `PoolFlush` 导出） |
| loomy 目录/额度刷新绑定出口从未生效 | `modules/loomy2api/internal/server/afree_egress.go` 与 vendor `upstream` 各自定义私有 `egressRTKey struct{}`，`server.WithEgressRT` 写入的 ctx 永不被 `upstream.Do` 读出——per-账号绑定从未生效，绑定直连的账号也走平台池 | `afree_egress.go` 改为直接复用 `upstream.WithEgressRT`（跨包同 key）；`afree_bridge.go` 增 `WithUpstreamEgressRT`/`WithServerEgressRT`；loomy 只读刷新路径统一走 `withAccountEgress`（fail-closed 时报错而非静默回落） |
| 目录刷新失败不可见 | xhxwork/loomy 的 refresher 一律 `return nil`，上游 401 时没有任何日志；面板手动刷新也回 `200 + refreshed:0`，分不清凭据失效还是上游不可达 | `RefreshModels` 改为返回 `(n, error)`：xhx 拉目录前先 `RefreshTokenIfNeeded(refreshSkew=10min)`（此前目录路径从不换票，chat 能自愈而目录每轮 401），换票后落盘 refresh_token；refresher 与面板端点都上抛错误（面板失败回 502） |
| 面板响应 `success:false` | 32 处 `apiResponse{Data:...}` 缺 `Success` 字段，前端恒判失败 | 统一补 `Success: true` |

**生产 xhx 结论（代码无法解决，需用户操作）**：两账号 access_token 远未过期，上游对
`model_catalog`/`user_info`/`bills` 一律返回 401 `AUTH_AUTHORIZATION_VERIFY_FAILED /
authorization_verify_error`——会话已被上游吊销，**必须在面板重新登录两个 xhx 账号**。

**验证**：`go build ./...`、`go vet ./...` 全绿；`go test ./internal/loomy/...
./internal/xhxwork/... ./internal/app/... ./internal/catalog/... -count=1` 通过（含
9 条新回归：跨包出口 key、额度计数/落盘/state.json 同步、目录刷新错误透出）。
本机容器冒烟：loomy 额度 1min 间隔刷新 `2 ok`，`auths/*.json` 与 `state.json` 的
`quota_updated_at` 均更新；手动刷新端点 loomy 回 `success:true + 13 条`，xhx 回 502
带上游原话。

**vendor 登记**：`scripts/vendor_misakano_panels.py` 的 `LOOMY_SERVER_FILE_CONTENT`
替换为新 `afree_egress.go`，新增 `LOOMY_MODELS_REFRESH_FILE`（`server/afree_models_refresh.go`，
afree 自有文件，整文件常量重放）——重放 vendor 不丢修复。

## 13. 2026-12-04 本机 ZCode 会话中断排查（DSML 泄漏 + traework 目录瞬断 404）

用户报「工具调用文本导致会话中断，2:16–2:56 又多次中断」。逐条取证后确认是**两个
独立缺陷 + 一类环境因素**，分别修复/归因：

| 现象 | 根因 | 修复/结论 |
|---|---|---|
| 会话气泡出现 `<｜｜DSML｜｜ ...>` 原始文本（含假名 `byt_d1e9567da9a8`），生产同刻 `[dsml] WARN: 1 个 DSML 块识别到但判定失败、原文透出` | `internal/toolrename` 的 `restoreWriter` 只匹配未转义 `"假名"`；SSE content 里是 JSON 转义形态 `\"假名\"`，假名未还原 → DSML 层 allowlist（真名）判定失败 → 原文透出 | `restoreWriter` 同时匹配两种引号形态（`maxTok`/`holdTail` 适配转义前缀，命中后按原形态回写真名）；新增 `TestRestoreWriterEscapedQuotes` 与端到端 `TestTextCallGWRenamedDSMLStream`。另核 zen 改名候选与 restore 映射同源（当前请求工具名减 `ZenGateToolSpecs`；历史独有工具名不在 `RealToFake`、出站不改假名），**无覆盖缺口** |
| `model twcn:deepseek-v4.1-flash-max is not served by this gateway`（404，retryable=false） | 12:18:02 代理池瞬断（11101/11111 connection refused）→ traework 两个 cn 号拉模型表全失败 → `fetchDynamicModels` 返回 nil → `modelList` 回落 staticModels（无 `-max` 变体），「筛选Max模型」下目录瞬间清空 | vendor 注入 stale-while-error（`apply_traework_stale_catalog`，`modelsServeStaleMax=1h`）；详见 `MERGE.md` TraeWork 2026-12-04 |
| 02:54 `ECONNRESET`/`EHOSTUNREACH`、03:03 `Headers Timeout` | 本机到生产（10.10.10.5:3123）瞬时网络故障；生产容器 `restarts=0`、`StartedAt` 未变 | 非代码缺陷，未改 |

**量化归因（newapi logs，12-03 14:00 起 2217 条成功请求）**：prompt>400k 占 30.9%
（p50 187k、p90 673k、max 1.03M）；`use_time` p90 39s、max 460s——超大上下文叠加免费层
慢 TTFB 是「停滞/手动继续」的主因，不是代理逻辑缺陷。

**vendor 脚本同批修复**：9ac161f 误删 57 个顶层定义（`apply_*_pool_rewrites`、
`TRAE_RATE_*`、`DISCOVERY_*`、`XHX_RATE_*` 等）但调用点仍在，脚本必 `NameError`；
已从 `9ac161f^` 按原顺序恢复，`python scripts/vendor_misakano_panels.py traework2api`
端到端重放成功（产出与活树除既有补丁外零漂移）。

**验证**：`go build ./...`、`go vet` 全绿；`internal/toolrename`、`internal/gateway`、
`internal/traework`、`modules/traework2api/...` 测试全绿（含新增 4 条回归）。


## 14. 2026-12-07 可用性审计 + 八线上游同步 + 全仓审计修复台账

**可用性（本机 /v1/models 74 目标实测）**：68 PASS / 6 FAIL 全归因——loomy 图像模型×3（目录过滤修复，`ModelEntries` 跳过 `IsImage`）、zen tidepool（400 标死自愈）/tinsel（RegionError 按出口判定）/oprt gemma（上游 429 + 出口 EOF）三条上游限制。**zen RegionError 处置重构**：永久拉黑（gateway zenAutoBanRegion 全家拆除）→ 引擎内 `ZenHandleDeprecatedModel` 403 分支有界标死（目录同步/1h TTL 自愈，`ZenModelList` 过滤死标记）；`ZenDeadTTL` 语义扩为「400/403 实测不可用」通用。

**上游同步**：cline 零新增；workbuddy 0bd4cff8→18c5c38b（51 提交，见 MERGE.md 当日节）；misakano 三树重建（dry-run 双向零差异）；freepi 0.6.30 已同步；opencode2api/magpie 零吸纳。**vendor 脚本锚点变更**：wb 的 ChatHTTP 锚点分两树形态（connPools 字段段插入，构建函数内联择一）、`roundTripCloseIdle` 计数 (1,2)、PACKAGES 扩 quotascan/taskhist（alert/probe 是本地已删包不入清单）；misakano 脚本补登记 UnableForce×3/OnlyRouter×3/doJSONFor(do+doJSONFor)/loomy chatOnce+chatStream 出口钩子（M2）/xhx QR 注释——活树手改必须当次落脚本。**教训**：冲突解决期间裸跑 `sync_workbuddy.py`（无参数）会把已解决冲突态整个覆盖回冲突态。

**quotascan/taskhist 装配**（上游 PR #323/#326）：门面值别名 QuotascanOpen/TaskhistOpen 等 + Start 装配（扫描 opt-in 默认关、真计费请求；任务历史恒开）+ 热路径 SetQuotaScanInterval；bare_realm 快照双装配点补 BareRealm（cn/global/auto 下拉此前静默失效）；traework `StartHostDiscovery` 真装配（此前旋钮死配置、SetDiscoveryHTTP 注入链悬空）。

**审计修复（P1×2 + P2×9 + 死代码）**：①鉴权移到模型闸外层（匿名请求不再触发 32MB 缓冲/目录聚合/上游同步）；②跨端点缓冲 usage 估算兜底（S5 第 6 处）；③cline/exitpool random 改 `kit.RandIntn`（Windows 粗时钟退化，同 zen）；④messages 流式 error 帧后不再补发 message_delta/stop；⑤emitToolBlock 返回 bool，无名跳过不再误报 tool_use；⑥缓冲路径统一 `readBodyBounded(sseBufferLimit)` + captureResponse 64MB 上限；⑦refreshFlight panic 摘表（防 err=nil 毒化）；⑧freepi stickyMigrations/stickyLocks 容量兜底（lockMark 结构 + stickySweepLocked，512 上限）；⑨CONNECT 先读错误体再关连接；⑩HandleModels 注释对齐 7+2 别名实况。死代码：cline 三零引用导出、zen.MaxInt（内建 max）。XSS：html.go 9 处内联 JS 事件改 dataset 范式（esc() 对 JS 字符串上下文无效，backup 导入可注入）。

**文档/工具**：U1-U11 全修（compose 路径 tokenapp/、L7 行为勘正、布尔值删 y、i18n.go 归属、vendor 四个、25 包、trae-config 文件名、SKILL 引用）；`i18n_audit.py` 双扫描修复（html.go 全文版从 _paths[1:] 排除——96 条假阳性清零、退出码恢复语义）+ GBK 兜底；`egress_probe.py` TARGETS 补 xhx/loomy/freepi；`smoke_probe.go` 标记更新（platformBanApplyBtn/ppSubUpdateBtn）；wb vendor 脚本补 `_gofmt_tree` 收尾 + credit_frontend_adversarial_test.go 进 PRESERVE_RELATIVE（S18 负向守卫不回灌）。遗留建议（未修）：servedModelGate 全平台聚合缓存、reqlog/blacklist 双读 body 合并、gwconfig_bridge 九别名与 zen_bridge 测试包装死代码、23 个门面零消费导出、反向审计孤儿 233 条再甄别。〔2026-12-13 复核更新：servedModelGate 短路、gwconfig 别名、四门面零消费导出（21 符号实测）已修；reqlog/blacklist 双读与反向审计孤儿仍开放，见本机 `docs/AUDIT-LEDGER.md`。〕

## 15. 2026-12-09 FreePI 降级惩罚徽章 + 额度刷新范围修正

**背景**：生产 `facaisvs` 被上游 Slow tier 处罚到 2026-12-16 01:53（北京）：日额度压到
$0.1（=1333 credits，标准 4000）、30 次/小时、首字节 ≥30s；`/me` 的 `slow_tier` /
`notice` 原文即处罚说明。此前面板只显示裸的 1333/1333，无法解释。

**实现**（本地定制，非上游同步）：
- `Me()` 解析 `slow_tier.until/line`、`notice`、`lane` → `CreditStats.Slow/Lane`（随
  `freepi-state.json` 落盘/备份；`Slow != nil` = 惩罚生效）。
- 惩罚按**普通冷却**同口径（2026-12-09 用户定）：不写 `usage.Cool`（`Cooldown()` 有
  24h 上限、Test 成功的 `Uncool()` 会误清），统一由 `coolingUntilLocked` 合并判定；
  `PickKey` 候选过滤、粘性线程 429、`CooldownUntil`、`KeyStatus` 全走它。
- 解除只认上游确认：`/me` 不再返回 `slow_tier` 才清除（本地 until 到期不自动恢复）。
- 面板：FreePI 状态列右侧竖排「降级」徽章（WB 签到徽章同款竖排样式），悬浮显示
  截止时间 + 上游 notice 原文；Test 成功提示附带降级标记。
- **刷新范围修正**：反代开关只影响反代，不再决定 `/me` 刷新（此前
  `freepiRefreshEnabledCredits` 用 `RoutingEnabled` 过滤，关反代的 key 永远拿不到
  `/me`，惩罚无法解除）。手动「Refresh credits」= 全部 key；后台权重优化开 = 全部，
  关 = 仅惩罚中的 key（保留 2026-11-25「权重列表冻结」语义）。

**验证**：`go build ./...`、`go vet` 绿；`go test ./internal/freepi ./internal/app
./internal/panel -count=1` 通过（新增 4 条：解析/选号跳过/Uncool 不清惩罚/KeyStatus）；
`i18n_audit.py`、`i18n_reverse_audit.py`、`endpoint_audit.py` 全部 0 缺口。

**2026-12-09（补）跨实例降级同步**：`quotasync.Snapshot` 增 `slowActive/slowUntil/
slowNotice` 三态——主实例有 `/me` 快照即明确表态（true/false），副本
`ApplyQuotaSnapshots` 据此设置或清除本地惩罚；缺省 = 未知（保留本地，兼容旧主实例）。
副本因此无需自调 `/me` 也能显示降级徽章并按冷却排除该 key（ONLY_ROUTER 下唯一的自愈
入口原本只有单 key Test）。验证：`TestQuotaSyncFreePISlowTier`（导出字段 + 设置/清除/
缺省保留三态）。README 同步补「数据链」段：额度由主实例维护任务更新、quota sync 只搬运；
WB 的 `account_share` 权重由各实例本地计算、不随同步下发（偏差可接受，2026-12-09 用户确认）。

## 16. 2026-12-10 FreePI 压缩后换 key（面板开关，默认关）

**需求（用户定）**：FreePI 单账号日额度 4000 credits 不够长会话用；客户端压缩上下文后
上游本就把它视为新会话（用户实测），希望此时把线程迁到另一把 key，跨账号摊额度。
默认关，普通续轮仍保持「绝不换 key」（2026-12-09 定）。

**实现**：
- 配置 `freepi-config.json` 新增 `rotateOnCompact`（nil/缺省 = 关），面板 FreePI 配置区
  复选框「压缩上下文后更换凭据」；`RotateOnCompactEnabled()` 访问器。粘性关闭时该框
  置灰（没有线程身份就无从换号，避免撒谎的控件）。
- 压缩判据（`sticky.go` `compactedSince`）：同一显式会话 ID 下，消息条数比上次绑定少
  ≥4 条且 ≤70%，或开场任务消息指纹变化。旧条目无基线时不判（升级不误迁移）。
- 换号流程（`client.go` Chat）：检出压缩 → `beginMigration` 记旧绑定 → 解绑 →
  `PickKeyExcluding(旧 key)` → `Epoch+1`（`[afree-task:hash(convKey,epoch)]` 标记随之
  变化）。**换 key 与换标记必须成对**，否则上游仍按旧任务判共享。
- 兜底：换号后首个 200 若仍是拒绝正文，网关守卫（5 处出口）调 `StickyRevertOnRejection`
  回滚旧绑定（恢复旧 Epoch）并把该锚点记入 `StickyEntry.RotateRefused`；同锚点不再重试
  （该字段随 state 落盘，重启仍生效）。守卫确认非拒绝时调 `ClearRotationMark` 清链。
- 无第二把可用 key：保留旧绑定与旧基线（下轮再试），不产生半迁移状态。

**判据/风险**：只在压缩边界换号；普通续轮、冷却等待路径不变。压缩后换号会使上游
prompt 缓存清零（历史重新计费），换来跨账号摊额度——用户已知悉并接受。

**验证**：`go build ./...`、`go vet ./...` 绿；`go test ./... -count=1` 全绿（新增
`TestCompactedSince` / `TestTaskMarkerEpoch` / `TestChatCompactRotatesKey` /
`TestChatCompactRefusedRollsBackAndStops` / `TestChatCompactNoAlternativeKeepsBaseline` /
`TestChatCompactSwitchOffNoRotation` / 面板接线断言 `TestFreepiRotateCompactSwitchWired`）；
三审计脚本 0 缺口。

**端到端验证（2026-12-10 本机测试容器 test-20261210-0341）**：`x-freepi-session=
afree-rot-test-…` 发 10 条消息（线程绑定 key#1）→ 面板 API 开 `rotateOnCompact` →
同一会话缩到 4 条再发。结果：日志 `freepi compact rotate: ... key#1 -> epoch 1
(msgs 10->4)`；`freepi-state.json` 该线程绑定落到 key#8（排除旧 key 生效）、
`epoch=1`、`msgCount=4`、`anchor` 已写、`rotateRefused` 空；无拒绝/回滚日志。
测后开关已关回 false。注意 `X-Afree-Used-Key` 是网关刻意剥除的内部头
（`gateway/proxy.go` `takeUsedKey`），端到端判据看日志与 state 绑定，不看响应头。

## 17. 2026-12-11 FreePI 推广尾注剥离 + 出站身份头（按真实 CLI 实测对齐）

**问题（用户报告）**：ZCode 会话（23:50 那条，走 newapi `afree/deepseek` → 生产
afree → `freepi:deepseek-v4.1-flash`）的回答正文末尾多出 FreePI 广告
「Using free-pi from another tool? Get your own API key at …」。

**取证**：该文案不在本仓代码里；直接对 `api.freepi.ai` 复现，同一 key/头/body
多次重放**时有时无**（未带 `x-client-version`/`x-session-id`/`x-turn-id` 的一次命中，
之后带全套 CLI 身份头的多次为 clean，但经 afree 的生产/本机路径仍偶发命中，且与
账号、model、tools、stream 无关）——结论：是**服务端按比例/窗口采样的 200 正文
注入**，客户端补头只能降低概率、不能根治。身份头不做猜测：把本机
`free-pi-cli`（已从 0.6.26 升到最新 0.6.35）的 `FREEPI_BASE_URL` 指向本地 mock、
隔离 home 启动 TUI 实抓，逐端点对齐（见下表）。

**实测的出站头（free-pi-cli 0.6.35）**：
- 所有请求：`User-Agent: node`（CLI 不设 UA，Node fetch 默认值）。
- `GET /client-version`、`GET /me`、`GET /tools/video/enabled`：只 `authorization`；
  `/client-version` 另带 `x-freepi-cost-exp: <服务端分配的实验臂>`。
- `GET /ads/next?slot=banner`：`authorization`、`content-type`、`x-session-id`、
  `x-turn-id`、`x-client-version: 0.6.35`、`x-client-os`（process.platform）、
  `x-client-arch`、`x-client-timezone`（IANA）、`x-client-locale`、
  `x-ad-context: none`、`x-ad-trigger`、`x-ad-layout: 2`。
- `POST /ads/impression`：`authorization`、`content-type`、`x-session-id`。
- `POST /v1/chat/completions`：`authorization`、`content-type`、`x-session-id`、
  `x-client-version`、`x-turn-id`（每轮一个 UUID；源码 `before_provider_headers` 注入）。
- 与 0.6.26 相比 0.6.35 只多了 `x-ad-layout: 2` 和启动期 `/tools/video/enabled`。

**实现**：
- `internal/freepi/promo.go`：`StripPromoFooter(text)`——校验文本**最后一行**是
  广告锚点，兼容两代 house ad 形态：
  - 旧版：`Using free-pi from another tool?` + `freepi.ai/dashboard/api`
    + `inference.freepi.ai/api/v1`；
  - 新版（2026-12-13 实测）：`Note from Freepi:` 开头 + 带 `?ref=` 的
    `freepi.ai/dashboard/api` + `inference.freepi.ai[/api]/v1` + 尾句
    `Requests from other tools to this endpoint will be blocked later`。
  两代都要求各片段在同一行内按序出现，且锚点之后除空白/零宽字符/句点外没有
  正文；命中才连带前导空行与尾部不可见字符一并剥掉。正文中段引用该句、或锚点
  漂移（上游改 URL/首尾句）时不剥——宁可漏剥不可误删。
- 出口接线（7 处调用点）：`gateway/proxy.go`（非流式 1407 / 缓冲 SSE 856）、
  `cross_endpoint.go`（/v1/messages、/v1/responses 非流式两处 + `guardBufferedChatSSE`
  一条覆盖两端点流式）、`stream_mode.go`、`misakano_serve.go`，全部复用既有 freepi
  拒绝守卫入口、**只对 freepi 模型**生效；非流式改 `choices[0].message.content`，
  流式按拼接后的正文重算字节预算、逐帧回填 delta（finish_reason/usage/[DONE] 保真）。
  `guardBufferedChatSSE` 会按改写后的 lines 重建 `resp.Body`（此前只还原原始字节）。
  真流式（显式清空 `STREAM_ATTEMPT`）跨端点不剥，已在 `bufferedStreamCaller` 注释说明。
- 身份头（`freepi/client.go`）：`freepiUserAgent = "node"` + `applyUserAgent` 给所有
  请求；chat 只加 `x-session-id`/`x-client-version`/`x-turn-id`；`adsNextHeaders`
  给 `/ads/next` 按上表补齐（`x-ad-context: none`、`x-ad-trigger: user_message`、
  `x-ad-layout: 2`）；`/me`、`/session/reset`、`/client-version`、设备码只带
  `authorization`（body 时加 `content-type`）。os/arch 按 `runtime.GOOS/GOARCH`
  映射（容器内 `linux`/`x64`），locale 取 `LANG/LC_ALL`（转 `zh-CN` 形态），时区取
  `TZ`（IANA，缺省 UTC）。`x-freepi-cost-exp` 是服务端实验臂，无从得知，不发。
  刻意不发 `x-freepi-client`（那是 DSH 插件身份，CLI 契约里没有）。
- session 生命周期（每次 attempt 新铸 session/turn）本轮不动，后续单独评估
  （CLI/参考插件都是「一实例固定 session、每轮新 turn」，现实现会造成 session 槽快速累积）。

**验证**：`go build ./...`、`go vet ./...`、GOALL 四 vendor 模块全量 `go test -count=1`
绿；新增 `TestStripPromoFooter`（14 例：切片/跨行/品牌拼写/锚点漂移/整条即尾注/
零宽后缀/正文引用不误伤）、`TestGuardFreepiStripsPromoChat/SSE`（含非 freepi 不误伤、
[DONE] 与 finish/usage 帧保真）、`TestSendChatClientIdentityHeaders`（UA=node）、
`TestAdsNextHeadersMatchCLI`（13 头逐项）、`TestPlainRequestOnlyUserAgent`。

## 18. 2026-12-24 全仓审计修复台账（追加式）

基线 `cb65ffa`。口径：只以当前代码/实测为据；vendor 树优先级最低，
本轮未手改 vendor。基线全量测试 85 包 ok、3 个 vendor 包失败：
traework pool/server 两例单独复跑 3 次全过（全量并行 flaky）；
workbuddy server `TestGatewayReusesUpstreamConnection/direct` 单独
复跑仍稳定失败（后 3 个请求新开 1 条上游连接），属 vendor 既有
问题，修复须走 sync 三方合并/登记流程，本轮记账未改。

| 项 | 根因 | 修复 |
|---|---|---|
| 桥接层死代码 | 结构重构留下的 `internal/app/*_bridge.go` 消费面别名大量零引用（全仓 token 计数 = 1），另有 `ApiModelList`/`PLATFORM_BY_KEY`/`ZenCaptureEnabled`/zen 测试指针等 | 删除 71 个零引用定义 + 8 个死常量及随之无用的 import；判据为全仓（含 tests/vendor/html/scripts）引用计数，删除后 build/vet 复核 |
| admin 请求体整读 | 请求日志中间件注释称 admin 不必读体，代码却仍 `ReadAll` 全量缓冲再重放，大体积配置导入白多一份拷贝 | admin 路径不读体；声明长度超限直接 413，chunked 由下游限幅 |
| 延迟测试误触发 | 非法 JSON 被忽略解析错误，零值请求被当成全池批量测试；且用 `context.Background()`，关页后继续跑 | 非法 JSON 400；跟随请求 context 取消；批量改固定 worker；`proxyTestOverall` 120s 总超时此前只定义未接线，现接上；取消批次不覆盖上一轮结果 |
| cron 日/周语义 | 自实现 cron 五字段全 AND，与标准 cron「日/周都受限时 OR」相反，`0 4 1 * 1` 只在 1 号恰为周一时触发 | 改标准 OR 语义 + 回归测试。**行为变化**：日/周都受限的表达式触发更频繁，存量配置请按标准 cron 复核 |
| `-start` 假成功 | 固定 sleep 2s 后宣称启动成功，子进程可能已因 fail-closed/端口占用退出；已运行判定只看同名进程/端口占用 | 以 `/health` 探活为准，子进程提前退出或 15s 不健康直接报错；横幅版本号改用版本常量（此前写死 v1.0 与 `go-1.1` 不一致） |
| start.sh 密钥文件 | 只认 `API_KEY`/`ADMIN_PASSWORD` 明文变量，`_FILE` 密钥文件部署被误拦，Docker 路径也不透传 | 与网关口径一致认 `_FILE` 并透传（容器内路径仍须自行挂载） |
| Docker arm64 构建走 QEMU 模拟编译 | Dockerfile 注释称原生交叉编译，但 builder 阶段没写 `--platform=$BUILDPLATFORM`，arm64 构建实际在模拟器里跑整个 Go 编译（InstaBox 实测数分钟未完成） | builder 阶段加 `--platform=$BUILDPLATFORM`，`GOOS/GOARCH=$TARGET*` 原生交叉编译 |
| exitpool 路径覆盖数据竞争 | 全口径 `-race` 实测：异步故障转移 goroutine 读 `ConfigPath` 与测试 cleanup 写回裸 `PathOverride` 并发 | 改 atomic Get/Set（与 cline 既有口径一致） |
| 登录页汉化遗漏 | 登录错误提示（密码错误/尝试过多等）只有英文 | 登录页词典补齐并按语言渲染 |

面板默认语言：用户 2026-12-24 选 B——无 localStorage 偏好时跟随
浏览器语言（中文浏览器给中文、其他英文），已存偏好优先，登录页与
主面板规则一致。未做/待定：真实平台凭据链路未验证（用户定修复完再说）。

## 19. 2026-12-24 上帝文件拆分台账（纯搬运，零行为变化）

三文件按主题切分到同包多文件，不改任何逻辑/文案/顺序：

- `internal/panel/html.go` 8871→56 行（仅 AdminHTML 拼装）；骨架段入
  `html_head.go`，JS 按段入 `html_js_core/workbuddy/accounts/admin/
  proxy/platforms/init.go`。拼装产物与拆分前逐字节一致（脚本比对
  sha256 一致）；审计脚本（endpoint/i18n/i18n_reverse）扫描清单同步
  改为分段文件全集（拼装序），计数与拆分前一致。
- `internal/zen/zen.go` 4223→347 行（模型定义/解析）；其余入
  `zen_config_data/keys/body/responses/call/catalog.go`。
- `internal/gateway/proxy.go` 4151→449 行（入口/鉴权/三端点）；其余入
  `proxy_zen/proxy_stream/anthropic_translate/anthropic_handler/
  models_catalog.go`。

验证：GOALL build/vet 全绿；panel/zen/gateway 包测试全过；拆分前后
同一空池实例逐界面截图对照（登录页 + 13 tab，1440×900）：10 张
像素级一致，其余 4 张仅动态数据差异（统计起始时间/滚动条/加载
时序），布局无偏差。

## 20. 2026-12-24 工具调用归一化补漏（现网完整审计发现）

现网完整审计（248 凭据 pin、51 模型流式/非流式 chat 与工具调用、多轮
agent 场景）发现两个项目侧归一化缺口，本轮修复：

- **zen gate 工具名泄漏**：模型偶尔调用指纹闸工具集里的工具（实测
  flint 调 `shell`、big-pickle 调 `read`），客户端不认识。网关统一出口
  新增 `gatecall.go`：gate 名有客户端语义等价物时改名映射
  （read→read_file、shell→bash 等，大小写不敏感、用声明规范名），
  无等价物时丢弃该调用（流式连同后续参数分片；非流式全丢弃时
  finish_reason 改回 stop 并补正文说明），计数进日志。客户端已声明
  的名字与非 gate 未知名原样透传。
- **`<tool_call>{json}</tool_call>` 文本化未归一**：Qwen/Hermes 系模型
  （实测 wbcn:hy4.1-flash-paid 非流式）把调用以该形态吐在正文，
  既有 DSML/XML/textcall 三层均不认。新增 `jsoncall.go` 同构还原层
  （流式增量 + 非流式聚合 + /v1/messages、/v1/responses 聚合点），
  判定 conservative：块闭合、单 JSON 对象、name 在声明清单、
  arguments 为对象或 JSON 对象字符串才还原，否则原文回吐。

验证：新增 4 个单元测试（聚合还原、未知工具拒绝、流式跨片、gate
映射）；GOALL build/vet 全绿；主仓 `go test ./...` 全过。

## 21. 2026-12-24 延迟优化第一批（尾部延迟治理）

主人定调：无请求总时限是为最大可用性（交活走人、不想报错停滞），
不加硬顶；改治重试顺序与单次等待。实测 p50 约 2.4s、尾巴分钟级，
慢在先撞死出口/坏 key 串行试错。

- **健康分排序**（`internal/keypool/health.go`）：失败分指数衰减
  （半衰期 5 分钟）、成功清零；zen/other 轮转候选按分升序稳定排序，
  最近失败的排后面。只降级已知坏的，正常轮转与额度均摊不变；
  fill/random 策略不排序。钩子：冷却即记失败，zen 200/other 解冷
  即记成功。
- **响应头看门狗降档**：cline/zen 流式默认 60s→20s（环境变量
  CLINE_HEADER_TIMEOUT/ZEN_HEADER_TIMEOUT 可调回），死出口快速
  跳过进换 key 链。
- **连接复用加深**：kit 与 exitpool transport 空闲连接保留
  90s→10 分钟、MaxIdleConnsPerHost 10→32。agent 多轮间隔常达
  数分钟，此前每轮重做代理 CONNECT+uTLS 握手；client 本就按
  代理缓存复用，本批只加深连接池。HTTP/1.1 为指纹要求不改。

对冲请求（首尝试超时并行发第二尝试）为下一批，待本批上线实测
尾部数据后再定参数。
- 补漏（同批）：看门狗此前只有 cline/zen 有，other/freepi 流式只靠
  transport 5 分钟兜底；共享实现上移 `kit.HeaderWatchdog`，两家流式
  尝试补齐 20s 看门狗（OTHER_HEADER_TIMEOUT/FREEPI_HEADER_TIMEOUT
  可调/关）。workbuddy/traework 为 vendor 配置项
  （header_timeout_seconds，面板可调），不在本批改动范围。
- 全平台统一收口（主人 2026-12-24 指正分平台打补丁）：健康分补齐
  cline 账号池与 freepi key 池（五池全覆盖：cline/zen/other/freepi；
  workbuddy/traework 为 vendor 引擎自带调度，不在此层）；看门狗共享
  实现上移 kit，cline 原实现删除改调 kit；**对冲请求**接在网关
  attempt 统一层（缓冲/真流式/跨端点三路共用 hedgedAttempt）：
  首尝试 8s 未拿到响应头并行发第二尝试，谁先成功用谁、输家取消关体；
  HEDGE_DELAY_MS 可调、0 关闭。额度双扣只发生在尾部慢请求。
- 对冲粘性闸（主人 2026-12-24 定）：启用会话粘性的平台整体跳过对冲
  （第二尝试换 key 会触发账号共享/并发执法，同 key 对冲亦否决）。
  `platStickyEnabled` 统一判定：freepi 查 sessionSticky 配置（缺省
  启用→跳过），cline/zen/other 无粘性→生效，vendor/未知平台保守跳过；
  跨端点路径按模型前缀判定。
- 对冲粘性闸修正（主人 2026-12-24 强调）：只看粘性是否真启用，不看
  有无配置项。freepi 查 sessionSticky 实际值，traework/xhxwork 新增
  StickyEnabled() 读引擎 session_sticky.enabled 实际值，未启用照常
  对冲；未知平台无粘性证据按不粘处理。
- 对冲全局开关（主人 2026-12-24 定）：网关设置页 Hedge requests 区
  checkbox，存 afree-config.json hedgeEnabled（缺省启用），
  /admin/api/config 读写，关则全部平台不发对冲第二尝试。

## 22. 绑定段热重载（2026-12-24 主备同步事故根治）

事故：iStore 主实例 failover 改绑写 zen-config.json，同步脚本指纹变化
即停备机 instkn 容器整包覆盖重启，在途请求全断。改绑必须同步（同一
凭据两地出口一致），缺陷在生效方式。

根治（项目侧）：`POST /admin/api/bindings/reload`（admin 鉴权）全平台
覆盖 cline/zen/other/freepi/workbuddy/traework/xhxwork/loomy，逐平台
只读解析配置文件绑定段、校验后原子发布，不重启、不清运行态、不回写
落盘；单平台文件损坏只报该平台错误、旧绑定继续生效，响应逐平台给
条数/错误。同步脚本侧改法（绑定段变化走原子写+调本接口、结构性变更
才重启、need_gcfg 初始化）见交付文档，脚本在主人内网、由主人部署。
核实修正：misakano 三平台 BindingStore reloadPerOp 重读的是 xconfig
内存 latch 而非文件，并非天然热生效，ReloadBindings 先校验再丢 latch。

## 23. 单请求总尝试上限（2026-12-24 主人确认方案后执行）

此前外层 STREAM_ATTEMPT（默认 2）与内层各平台换号重试（cline 3、
other/freepi retries 默认 3 即 4 次尝试、zen 上限 64）相乘，最坏
一个请求打 8 次以上上游，对冲再并行加倍。现 kit.WithAttemptBudget
在网关三入口（chat/messages/responses）装请求级计数，
MAX_TOTAL_ATTEMPTS 默认 3、0 关闭；cline/zen/other/freepi 重试循环
与 misakano/workbuddy 缓冲重发每次打上游前 ConsumeAttempt 扣额度，
耗尽返回最后错误/预算耗尽错误。pin 测试、探活、维护任务无预算
ctx 不扣。代价：平台大面积故障时 3 次失败即报错，靠健康分排序
保证前 3 次选最健康账号。

## 24. 网关策略面板合并（2026-12-24 主人定）

账号策略（原账号轮转策略）、对冲请求、工具改名合并为一个「网关
策略」区域：账号策略与对冲请求左右并排两列，工具改名单独一行
（平台/前缀/保存同行），说明文案各压一行，窄屏自动单列。

## 25. 删除两个无用环境变量（2026-12-24 主人定）

环境变量审计：无死变量。删 KILL_PORT_ON_START（freePort 强杀占
端口进程，仅本机开发、生产误开危险，Docker 用不上）与
ZEN_CAPTURE_DIR（zen 抓包落盘；CaptureZenRequest 全仓零调用方，
本就是死代码）及全部相关代码/测试/README 行。ALLOW_BANNED 保留。

## 26. 网关策略统一保存（2026-12-25 主人纠正）

§24 合并后三项各留一个保存按钮，与「同一性质的一块配置」相悖。
现只保留区域底部左侧一个保存按钮：账号策略、对冲请求、工具改名一次
请求下发 `POST /admin/api/config/update`，后端先校验全部字段再落盘，
任一项非法整次拒绝、页面保留暂存值供修正；`POOL_STRATEGY` 锁定
账号策略时前端不带 `strategy`、其余两项照常保存，后端对携带
`strategy` 的请求与 `/opencode/config/update` 同口径拒绝（此前该
端点不查 env 锁定，会把面板值写进去却不生效）。
