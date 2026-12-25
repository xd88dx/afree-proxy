---
name: dev-guardrails
description: 在 afree-proxy 中开发/修改代码时防弯路的硬规则清单——vendor 活改同登记、装配核消费点、同源改全、终局/竞态/保存语义、目录闸同口径、审计先去重。凡是要"写代码/改代码/加配置/接钩子/改 vendor/新增平台板块/修复审计项"时使用，即使用户只提了一个小改动。目标是在开发期避免重犯历史上重复出现的装配未接线、重建回退、同源漏改、半截流当成功四类错误，而不是事后两天复核一次。
---

# 开发防弯路（dev-guardrails）

本技能不是复核流程，是**动手前 30 秒检查清单**。每条规则对应历史上至少发生过两次的同类问题（R1–R8），规则只给判据与命令，不给长叙事。详细分类法见 `references/`，与 `sync-upstream`（上游同步）、`add-platform`（新增平台）、`audit-availability`（可用性实测）、`audit-review`（事后复核入口）分工：本技能管“写的时候别走弯路”，其余管专项流程。

## 动手前（改任何文件前）

1. 先读 `PROJECT.md` 对应平台/章节（AGENTS.md 顶部强指向，动手前必读）；再 `git status --short` 确认工作区干净，本地副本与目标版本一致，避免覆盖用户刚提交的改动。
2. 判断改动归属子系统/平台（cline、zen、workbuddy、traework、xhx、loomy、freepi、other）：一个上游仓库承载多个子系统是常态，归错节比不记更糟（台账与代码同理）。
3. 若涉及 vendor 树（`modules/*2api/`），先判三问：
   - 这是活树手改还是上游形态？活树手改**必须同次登记**到重放脚本（misakano 三线→`scripts/vendor_misakano_panels.py` 的 `apply_*` 函数；WorkBuddy→`scripts/vendor_workbuddy.py` 的保留清单或 `sync_workbuddy.py` 三方合并），否则重建静默回退（R1，历史 P0-1 型）。
   - 新 `apply_*` 函数须在调用段固定顺序调用，并有幂等 guard（标记字符串）与锚点双侧计数（HEAD anchor 各 1、rewrite HEAD 0、活树各 1；追加型锚点 LIVEanchor=1 属预期，须在台账注明）。
   - 锚点字面量一律用 `repr()` 从 HEAD/活树切片生成，**禁止手抄、禁止经 shell 引号传递**含 `\n/\t` 的字符串（历史上转义事故把单行字面量压成真实换行，`py_compile` 才暴露）。

## 写代码时（四条最贵弯路，逐条核消费点）

4. **装配核消费点（R2）**：新配置键、setter、钩子、参数写完后，必须用 grep 核到真实消费点（字段读取、热改路径、路由入口），只写参数不接线 = 死配置（历史：`BeforeDispatch`、Shape、billing、成长队列）。判据：`grep -rn '<新符号>' --include=*.go .` 必须出现定义处之外的消费处；面板旋钮必须有可达端点。
   - 门面 setter 尤其危险：vendor 门面包级 var 的赋值须在进程启动早期且进程内单次，运行期重挂有竞态；转发型 setter（域包变量从未被读）改转发到真消费点（门面变量），并用进程级单次启动（`atomic.Bool` + `CompareAndSwap`）避免启动竞态。
5. **同源改全（R3）**：三平台同构面（保存协议、排序、日志序号、目录口径、守卫）改一处必须全平台核：`grep -rn '<同构符号/字段>' --include=*.go modules/ internal/` 逐平台列出。保存语义分整表替换（自定义请求头、misakano 配置）与指针 patch（zen/freepi/other），显式 0 不得被 `<=0→默认` 误杀（zen `retries`、baseURL 空串回默认）。
6. **终局校验（R4）**：半截流不得当成功——SSE 须见终局事件/`[DONE]`，Responses 须完整归档；错误帧后不再补发成功终局（`message_delta/stop`）。异步 goroutine 不得读活全局（头快照前移到请求协程），包级可变状态用原子/CAS/单飞/快照（R5）。
7. **闸与目录同口径**：`/v1/models` 与请求闸共用 `servedModelEntries`（注册表聚合→`filterServedEntries`→`normalizeModelEntry` 七字段）；闸的短路只许按平台段切分且须证明与全量扫描等价（段内 id 已是对外形态、归一化不改 id），未知前缀回落全量兜底。目录失败语义统一：新鲜 TTL 10min、失败负缓存 5min、陈旧可回放上限 1h、超龄回落静态兜底并仍上报错误；并发冷缓存用单飞锁合并（`dynFetchMu` + 锁内复查）。
8. **CIDR/IP 归一**：4-in-6 映射地址须先 `Masked()` 再 `Unmap()` 并按位宽减 96（`::ffff:1.2.3.0/120`→`1.2.3.0/24`）：裸 `netip.Prefix.Contains` 对映射地址会误判（全仓审计已证）。

## 收尾前（宣布完成前）

9. **删代码给判据**（AGENTS §5）：引用面（grep 只剩定义处）、触发条件（真实数据/部署态下不可能成立）、反向确认（运行时仍在用且值非空的字段属活代码）。删后构建验证（`go vet` 对应模块），并把判据写进台账，避免后来者反复评估同一批代码。
10. **审计先去重（R8）**：`docs/` 是本机文件、被 `.gitignore` 忽略（除 3 份 `git add -f` 入仓的历史例外），重复审计是用户有意交给不同模型测试的结果，**不要以“入库防重复”为目标**。新审计报告文件名用显式短哈希范围（如 `AUDIT-2026-12-12-af34559-beefa7f.md`），不得用 `HEAD`；修复声明必须带提交哈希 + 验证命令（finding 级台账），否则下轮必重复审计。模板与台账见 `docs/AUDIT-TEMPLATE.md`、`docs/AUDIT-LEDGER.md`（本机不入仓）。
11. **验证口径**：`GOALL` 显式清单（`./...` 不穿透 `modules/`）：`GOALL='./... github.com/misakano7545/workbuddy2api-panel/... github.com/misakano7545/xiaohuanxiong2api-panel/... github.com/misakano7545/loomy2api-panel/... traework2api/... codearts2api/...'`，须 `go build/vet/test $GOALL`；CI 另有主仓 `-shuffle=1`（seed 写 `-shuffle=<n>`，无 `-shuffle.seed` flag）+ 全 GOALL `-race`（vendor 不 shuffle，盲区有注释台账）。本机只跑 `go build ./...` 或 `-run` 定向测试，避免全量 `go test`（AGENTS 本机约束）；提交前必须 `build/vet/test` 全绿、无新增失败，不新增的既有失败要证明因果（是否 import 本次改动）。
12. **换行以 `.gitattributes`+`.editorconfig` 为权威 LF**（例外 `.ps1/.cmd/.bat` CRLF、`entrypoint.sh` LF）；判据 `git ls-files --eol` 应全 `i/lf w/lf`，`w/mixed` 最危险。发现不一致先确认无并行未提交改动再 `git add --renormalize .` 复核是纯行尾变化。临时脚本放 `.tmp/`，不要散落项目根；单次工具参数尽量 ≤1000 字符，大改分多次小步串行。

## 与既有技能的分工

- `sync-upstream`：上游同步流程（fork merge、vendor 克隆重建、WorkBuddy 三方合并、台账格式）。本技能第 3 条的登记纪律是其前置条件，冲突时以 `sync-upstream` 为准。
- `add-platform`：新增平台七大板块配方。本技能第 4–7 条是其每一步的验收判据。
- `audit-availability`：本机 newapi 渠道映射真请求实测。本技能产出代码后，涉及可用性变更时转它验证。
- `audit-review`：事后复核入口（对照提交分类：正确/错修/漏修/回归/重复/已废弃/有意边界）。开发期用本技能防弯路，复核时才走 `audit-review`，不要把开发流程做成“两天一复核”的重流程。
