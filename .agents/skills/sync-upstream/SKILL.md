---
name: sync-upstream
description: 同步 afree-proxy 各平台上游线的完整流程与陷阱清单——fork 上游 foxy1402/cline-proxy 的 git merge 线（含 Cline 与 OpenCode 两个平台）、misakano7545 面板族三条 vendor 克隆重建线（traework2api-panel、xiaohuanxiong2api-panel、loomy2api-panel，统一由 scripts/vendor_misakano_panels.py 管理；workbuddy2api-panel 是第四条 misakano 线但走 sync_workbuddy.py 三方合并，不归克隆脚本）、freepi-magpie-plugin 的 Go 移植参考线（internal/freepi）、yetone/magpie 全平台参考线（纯参考不合并）。旧 XCool-603/trae2api 与 Trae2api-cn 副线已于 2026-11-30 TraeWork 换基线时退役。凡是要"同步上游/sync upstream/合并上游更新/GitHub 提示 behind/上游有新提交/更新 vendor 树/跟进 freepi 插件"时使用，即使用户只说了"更新一下"。
---

# 上游同步配方

本仓的同步口径以**八条线**为准（2026-11-08 用户定，2026-11-21 增 freepi，2026-11-30 立 misakano 三线）——一个平台对应一条入口，cline/opencode 共用同一上游（cline-proxy），trae/workbuddy 各自独立，opencode 另有副线、trae 另有副线可供吸纳：

| | cline | workbuddy | opencode（主线） | opencode（副线） | traework（主线） | xhxwork（主线） | loomy（主线） | freepi（主线） | 全平台参考线（magpie） |
|---|---|---|---|---|---|---|---|---|
| 上游 | `foxy1402/cline-proxy`（主线） | `misakano7545/workbuddy2api-panel`（主线） | `foxy1402/cline-proxy`（主线，与 cline 同一上游） | `jasonxu114514/opencode2api`（副线，只看更新、吸纳有价值逻辑） | `misakano7545/traework2api-panel`（主线，2026-11-30 换线） | `misakano7545/xiaohuanxiong2api-panel`（主线，2026-11-30 立线） | `misakano7545/loomy2api-panel`（主线，2026-11-30 立线） | `pingmike2/freepi-magpie-plugin`（freepi.ai provider 插件，单文件 index.mjs，Go 移植参考线） | `yetone/magpie`（纯参考不合并） |
| 对应平台 | Cline | WorkBuddy | OpenCode | OpenCode | TraeWork | xhxwork | loomy | FreePI | 全平台 |
| 同步面 | 整个仓库网关/zen/cline 核心 | 仅 `modules/workbuddy2api/` vendor 独立 module | 同 cline | 无——读源码/提交评估，单点吸纳，MERGE.md 记基线 | 仅 `modules/traework2api/` vendor 独立 module（`scripts/vendor_misakano_panels.py` 整树拷贝 + 幂等注入） | 仅 `modules/xhx2api/` vendor 独立 module（同上） | 仅 `modules/loomy2api/` vendor 独立 module（同上） | 无——读提交/diff 评估，按本仓形态单点吸纳（`internal/freepi/` 是 Go 移植非 vendor）；CLIENT_VERSION 随参考插件推进（服务端有最低版本闸），MERGE.md FreePI 节记基线 | 无——按需单点吸纳 |

**用户口径记忆**（触发时按这个走）：
- cline → cline-proxy 主线
- workbuddy → workbuddy2api-panel 主线
- opencode → cline-proxy 主线 + opencode2api 副线（查看近期更新、吸纳有价值逻辑；2026-11-12 起主线停滞，副线为主观察面）
- traework → misakano7545/traework2api-panel 主线（2026-11-30 换线，vendor 克隆重建；旧 XCool-603/trae2api 与 Trae2api-cn 副线已随换线退役）
- xhxwork → misakano7545/xiaohuanxiong2api-panel 主线（2026-11-30 立线，vendor 克隆重建）
- loomy → misakano7545/loomy2api-panel 主线（2026-11-30 立线，vendor 克隆重建）
- freepi → pingmike2/freepi-magpie-plugin 移植参考线（版本 bump 吸收 + 闸门/头族变更评估）

判别口诀：提到 cline/Nimbus/win → cline-proxy 主线；提到 WorkBuddy 面板/wb → workbuddy2api-panel 主线；提到 opencode/zen → cline-proxy 主线 + opencode2api 副线两条；提到 traework 引擎/vendor/TraeWork 网关 → misakano7545/traework2api-panel 主线；提到 xhxwork → misakano7545/xiaohuanxiong2api-panel 主线；提到 loomy → misakano7545/loomy2api-panel 主线；提到 codearts/CodeArts/盘古/码道 → HITZY2002/codearts2api 主线（vendor，scripts/vendor_codearts.py）+ iJetLi/dsh-providers-hub 副线（协议复刻，不整树嵌入）；提到 freepi/freepi.ai/FreePI → pingmike2/freepi-magpie-plugin 移植参考线；提到 magpie/某平台的现成实现 → 参考线。

**多条线都要更新时**：先做 fork 主线（改动大冲突多），再做四条 vendor 主线（workbuddy + misakano 三平台），最后做 freepi 移植线与 opencode2api/magpie 副线评估（旧 Trae helper 比对线随 2026-11-30 换线退役，见 §2.5）。副线与移植参考线绝不 merge、不 vendor，只做「看近期更新、评估吸纳有价值逻辑」：读提交/源码，零吸纳写结论并记基线（MERGE.md 对应平台节），有价值的单点移植到本仓架构。

## 2.5 副线与参考线（opencode2api / Trae2api-cn / yetone/magpie）

**副线的用途（2026-11-08 用户定）**：opencode2api 与 Trae2api-cn 都是同一平台的**副线**——看近期更新、评估吸纳有价值逻辑，不 merge、不 vendor。它们存在意义是：主线没抄的逻辑，往往副线先有形态（或者在副线里是免费层/Probe 实验）。评估后：
- 零吸纳：把评估结论 + 副线基线（HEAD 哈希与评估日期）记在 MERGE.md 对应平台节，下次同步只看基线之后的新提交，避免重复读。
- 有吸纳：把逻辑读透、按本仓架构移植（副线的形态直接移植大概率要改 shape），移植点在台账记来源哈希。
- 若副线的语义与主线已经对齐（例如 opencode2api 的 per-key 绑定与本仓 KeyBindings 语义完全重叠），记「形态已对齐」即可，不要重复造轮子。

**magpie（2026-11-06 用户立项，全平台纯参考不合并）**：magpie 几乎拥有所有平台反代功能，是订阅聚合网关（Claude/ChatGPT/Copilot/Gemini/OpenCode/qoder…约 70 agent），不是任何平台的 fork/vendor。用途有二：

1. **上游行为取证**（比官方仓 issue 快）：它的 gateway 测试文件是上游行为的高质量旁证——2026-11-05 zen 免费层关停的调查即靠 `internal/gateway/opencode_go_free_test.go` 定案（免费层 `Bearer public`、付费 OpenCode Go=`opencode.ai/zen/go/v1`）。
2. **单点逻辑移植**：读它的提交/源码，匹配本仓架构后择优移植，MERGE.md magpie 节记基线（排查到哪条 commit、吸纳了什么、丢弃了什么）。首次基线 `498b6419`（2026-11-05），首轮吸纳 #4944 反向 mend（finish=tool_calls 无调用改判 stop，落在 `collectStreamResponse`）。

排查方法：`api.github.com/repos/yetone/magpie/commits`（匿名 API 配额易耗尽，失败就拉 raw 文件）；其提交信息极详尽（动机+复现+验证+自评遗留），多数情况读完 message 即可判断价值，无需逐文件读 diff。评估时按本仓平台逐条对照（cline/zen/trae/wb/other；openrouter 已随 2026-11-16 平台删除移除），架构不同的形态（free-tier 形身、路由组、webui）直接判不适用。

## 1. 公共铁律

1. **验证环境**（2026-10-15 更新）：本机已有 Go（`C:\AppSelf\Go`，go1.27.2，PATH 已含），宿主机可直接 `go build/vet/test` 作为快速验证；与部署形态对齐的容器验证（linux/amd64）按 PROJECT.md §6 本机构建测试镜像流程做。旧的 `afree-proxy:workbuddy-builder` 编译镜像已于 2026-10-27 清理删除，`docker run` 挂载它的旧命令作废。无论在哪跑：build/vet/test 全绿 + `-race ./internal/app/` 才算过。
2. **全量测试必须跑**：上游测试有状态渗漏（模型表/failover 状态不恢复），单跑 `-run` 会假通过；前缀类 zen 测试全量挂 = 渗漏复发，修法见 cline-proxy-merge.md §4。
3. **引用上游提交用显式哈希**，绝不依赖 `FETCH_HEAD`——后台 IDE fetch 会把 `.git/FETCH_HEAD` 覆写成自己 fork 的记录，导致把本地 HEAD 误当上游（真实踩坑）。
4. **会话回显不可信**：冲突解决结果以 `git diff`、容器构建、真实测试输出为准。
5. 提交信息用中文、说明上游哈希与本地适配点；fork 线结束必须 `git push origin main`（不推 GitHub 的 behind 提示不会消除，同步就没生效）。
6. **收尾必写 `MERGE.md` 台账**（用户 2026-10-27 要求）：仓库根 `MERGE.md` 按 Cline / TraeWork / WorkBuddy / OpenCode / FreePI 五条线记录同步历史（另有「副线评估与 magpie」一节）。每次同步在对应线追加一节 `### YYYY-MM-DD — <基线短哈希> → <目标短哈希>`，写明上游仓库与合并方式、基线与目标、吸收项（带原因）、丢弃项（带原因）、本地定制保留清单、验证结果；未涉及的线保留原文并写"本次未涉及上游同步"。历史记录只追加不删改。
   **分节前先判平台归属，写错节等于台账失效**：`foxy1402/cline-proxy` 是**一个上游承载两条平台线**——`zen*.go` / `admin_zen.go` / 面板 `oc*` 字段 / `ZEN_*` 配置 / `internal/kit/http.go`（`DecodeResponse` 只被 `zen.go` 调用）属于 **OpenCode**；Cline 账号池与 `/v1` 通用转发/方言转换属于 **Cline**。判据命令：`git diff --name-only <本地旧HEAD> <merge提交> | grep -iE 'zen|opencode'` 与 `| grep -i cline`，两者只应付出一条线；不要因为上游叫 cline-proxy 就把 zen 改动记在 Cline 下。
7. **根 `AGENTS.md` 是其他 agent 的唯一自动入口**:`MERGE.md` 和本 skill 都不会被其他 agent 自动加载。根目录按「通用 / 专属」拆两份——`AGENTS.md` 放**跨项目通用规则**(git 纪律、验证要求、删除判据、上游台账格式),`PROJECT.md` 放**本项目专属事实**(平台归属表、八条线入口、flaky 不修、本地定制清单、部署流程);`AGENTS.md` 顶部强指向 `PROJECT.md` 并要求动手前必读。改动这些规则时同步更新对应文件,否则下一个 agent 会重犯。
8. **本机 git 出网必须用 URL 级代理键**(2026-10-28 实测):只设 `http.proxy` / `https.proxy` / `ALL_PROXY` 环境变量时,Windows schannel 后端仍报 `schannel: failed to receive handshake, SSL/TLS connection failed`;`-c http.sslBackend=openssl` 也无效。唯一验证可用的形式是三条一起给:
   `git -c 'http.https://github.com.proxy=socks5h://127.0.0.1:10808' -c 'http.proxy=socks5h://127.0.0.1:10808' -c 'https.proxy=socks5h://127.0.0.1:10808' ls-remote|fetch ...`
   端口用哪个以 AGENTS.md §10 的五候选实测表为准（用前先探，通即用；示例里的 10808 只是当时实测值）。仓库无持久代理配置(`git config --list --show-origin | grep proxy` 为空),每条 git 网络命令都要带。连通性判据看 `ls-remote` 是否吐出哈希;shell 显示 `exit=0` 而工具 `exit_code=128` 时按失败处理。
   **push 不走 https,上面三个代理键对它无效**:本仓 `origin` 是 `git@github.com:xd88dx/afree-proxy.git`(SSH),`~/.ssh/config` 又把 `github.com` 映射到 `ssh.github.com:443`,直推会报 `Connection closed by <ip> port 443`(看着像权限问题,其实是没走代理)。**首选:`ssh.github.com:443` + PySocks 隧道**(2026-10-31 实测;旧 `connect -S` 方案已作废——`/mingw64/bin/connect` 随 Git 更新消失,`ProxyCommand connect` 报 `Connection closed by UNKNOWN port 65535`,别再引用)。完整步骤(隧道脚本编写两坑、认证测试、推送命令、密钥→账号映射)以 `AGENTS.md` §10 为唯一权威,此处不重复维护;要点:隧道脚本放纯 ASCII 的显式 Windows 路径(Git Bash 的 `$TEMP` 是 MSYS /tmp,ProxyCommand 找不到)、stdin 侧 `read1()`/socket 侧 `recv()`、脚本用完即删。

## 2. 三条线各自的入口

**fork 上游线**（merge 冲突多，是体力活）：

```bash
# 本机 git 出网要带 URL 级代理键(见 §1 铁律 8),否则 schannel 握手失败
git -c 'http.https://github.com.proxy=socks5h://127.0.0.1:10808' \
    -c 'http.proxy=socks5h://127.0.0.1:10808' \
    -c 'https.proxy=socks5h://127.0.0.1:10808' \
    fetch https://github.com/foxy1402/cline-proxy main
# 上次同步到哪:找最近的 "merge: sync upstream" 提交,其第二父即基线
git log --oneline --grep="sync upstream" --merges -1
git log --oneline <基线哈希>..FETCH_HEAD   # 只用于预览，合并时用显式哈希
git merge --no-ff --no-commit <上游HEAD哈希>   # 试合并，评估冲突
```

然后按 cline-proxy-merge.md 的冲突模式速查逐文件解决。

**vendor 线**（脚本自动化，冲突少）：

```bash
python scripts/sync_workbuddy.py --report   # 先看会改什么，不写文件
python scripts/sync_workbuddy.py            # 实际合并；冲突则解决后 --seal
python scripts/sync_workbuddy.py --seal     # 冲突清零后登记新基线
```

**核对更新只 fetch `misakano` 远端**（2026-10-29 踩坑）：源工作树 `workbuddy2api-panel-misakano` 有三个远端——`origin`=xd88dx 的 fork、`upstream`=linguo2625469（已停维护的平行血统，push 已 DISABLED）、`misakano`=同步源。裸 `git fetch origin main` 会拉回 linguo 线（其停维护提交 -5 万行，差点误判上游删码）。正确姿势：`git -c <代理键> fetch misakano main` 后对 `misakano/main` 比对基线。改写锚点随上游结构漂移时修 `scripts/vendor_workbuddy.py`：同一条规则要同时命中基线树与新上游树，计数可用元组（如 report.go 的 `(1, 2)`）。
**合并收尾纪律（2026-10-30 踩坑）**：解决冲突期间工作区有大量未提交改动时，**禁止无差别 `git stash -q`**（哪怕本意只是快速对照某个文件的旧版）——一次把 62 个 vendor 改动整体收进 stash 后 `git status` 全空，极易误判「改动丢了」。排查既有失败要用 `git worktree add --detach <scratch> <HEAD>` 旁路对照；确需 stash 时必须带 pathspec 并在收尾 `git stash list` 核对清零。

脚本前置条件与失败处理见 workbuddy-vendor.md。

**TraeWork / xhxwork / loomy vendor 线**（2026-11-30 起，misakano7545 面板族）：

三树统一由 `scripts/vendor_misakano_panels.py` 管理（整树拷贝 + 幂等注入，无三方合并——
首次立线直接克隆重建，基线待首次上游同步时随 sync 流程建立）：

```bash
# 源树 = D:/下载/Github/{traework2api,xiaohuanxiong2api,loomy2api}-panel-misakano
python scripts/vendor_misakano_panels.py            # 全量 vendor 重建（三树）
python scripts/vendor_misakano_panels.py traework2api # 只重建单树
```

- 机制：整树拷贝 `internal/` 到 `modules/<x>/internal/`（独立 module，module 路径与上游
  一致 import 零改写）+ 幂等注入（panel 前端 API 基址 `/panel/api/`→`api/`，覆盖
  fetch 与 api.js/app.js 的 `basePath` 两种形态——2026-12-11 上游把 fetch 收进
  api.js 后旧锚点静默失效，面板整页无数据；脚本现对改写过的前端断言无残留绝对
  `/panel/api/`、锚点漂移即 fail-closed、
  pool `RoutingAllowed`/`AccountAddedHook` 钩子、traework 的 upstream discovery 钩子）+
  根门面 `afree_bridge.go` 由 EXTRA_ROOT_PRESERVE 保留。cmd/server/config.go 按 wb 同款
  拷为 `internal/config` 库包（package main → package config）。
- 上游更新这些树时：重跑本脚本即从源树 HEAD 重建；桥接层需要的符号新增时先在门面补导出
  （上游重构漂移在编译期暴露），再改桥接层。

- **改写锚点随上游漂移时**：vendor 脚本对计数不匹配直接 RuntimeError 报锚点失效——misakano 线修 `scripts/vendor_misakano_panels.py` 的对应锚点常量（写法参照其 TRAE_RATE_* / TRAE_TEST_FIXTURE_* 系列），WorkBuddy 线修 `scripts/vendor_workbuddy.py` 的 REWRITES。
- 上游新增 `internal/<pkg>` 必须扩 `PACKAGES`（漏加即 build 报 does not contain package；2026-12-11 `egresslimit` 实证）。vendor 树不拷 `cmd/server`：上游测试若按相对路径读它（如 `config_effect_badge_test.go`），登记测试夹具补丁改读 `internal/config` 拷贝件（`apply_traework_panel_config_test_path`）。
- 源树 WIP 白名单：`internal/server/{chat,server}.go` 修改 + `textcall{,_test}.go` 新增是**合法**（与补丁同源）；`internal/` 下出现清单外未提交内容会被拒绝同步。
- 上游若自行合并了 textcall 修复：补丁 `git apply --check` 失败 → 从 vendor 脚本移除补丁引用并记录台账。
- 版本号：上游（workbuddy 线）`modules/workbuddy2api/internal/server/mcp.go` 的 `BuildVersion` var ↔ 本地 `internal/workbuddy/workbuddy.go` 的 `WorkbuddyVersion`，sync 尾部会提醒对齐；misakano 三线版本常量在各自域包 `internal/{traework,xhxwork,loomy}/*.go` 的 `Version`。

**Trae 比对线已随 2026-11-30 换线退役**：`check_trae_helper.py`、`internal/trae/trae2api_helper_script.go`、`scripts/trae-helper-baseline.json` 均已删除，本流程不再存在（misakano traework2api 线无内嵌 helper 比对面）。

Go 侧旧引擎（原 `internal/trae/`，Trae2api-cn 的 Go 重写）已于 2026-11-04 整体删除；其承接方 XCool-603/trae2api vendor 线也于 2026-11-30 随平台换线退役——现行 TraeWork 行为面由 misakano7545/traework2api-panel 线承接（见上表）。历史差异结论见 `MERGE.md` TraeWork 节（已随引擎退役归档）。

## 3. 验证命令（三条线通用）

```bash
# 本机 Go 直跑（首选；go1.27.2 已在 PATH）
GOALL='./... github.com/misakano7545/workbuddy2api-panel/... github.com/misakano7545/xiaohuanxiong2api-panel/... github.com/misakano7545/loomy2api-panel/... traework2api/... codearts2api/...' && go build $GOALL && go vet $GOALL && go test $GOALL -count=1 && go test -race $GOALL  # 2026-11-27 对齐 PROJECT.md §4：./... 不穿透 modules/ 四子 module，漏列即假绿
# race 本机直跑（2026-10-30 起）：gcc 已在全局 PATH（C:\AppSelf\Mingw\bin），CGO_ENABLED=1 即可，不再跳过
# 同步引入/触及并发代码（goroutine/共享 struct）时 race 必跑——上游「不 join 的 goroutine 直写共享 struct」普通模式测不出（webagent.go 教训）

# 需要与部署形态（linux/amd64）对齐的容器验证时，按 PROJECT.md §6 构建测试镜像：
docker build -t afree-proxy:test-$(date +%Y%m%d-%H%M) .
# gofmt -l 报一片 = CRLF 工作区形态（autocrlf），非本次编辑引入，忽略
```

注意：`-v "D:/..."` 路径在 Git Bash 下必须 `MSYS_NO_PATHCONV=1`，否则路径被改写挂载失败。

**已修复的历史 flaky（2026-11-05 起不再存在，记录留档）**：`TestChatStreamPassthrough` 曾在全量测试失败（`tokensPerSecond()` 在 `ttfb<=0` 时返回 `ok=false` → `LastTokensPerSecond` 置 nil 而断言要求非 nil），用户曾拍板不修；上游 d596fa7 的 66e5344「客户端断开只按请求 ctx 判定」顺带修复了该 flaky，测试随上游移除（MERGE.md WorkBuddy 节有记录）。见到同名失败即为异常回归，按正常回归排查。

## 4. 完成判据

- fork 线：merge commit 双父（本地 HEAD + 上游哈希）已推送 origin；GitHub 仓库页不再显示 behind；`MERGE.md` 的**对应平台节**（Cline 或 OpenCode，按改动文件归属判定）已追加本次记录。
- vendor 线：`workbuddy-vendor-baseline.json` 的 commit = 上游 HEAD；脚本手工步骤清单（装配/版本号）已完成；容器验证全绿；`MERGE.md` 的 WorkBuddy 节已追加本次记录。
- Trae 线：已随 2026-11-30 换线退役（helper 比对面与基线文件已删除）；Go 侧按上游 release notes 的核对结论（已具备 / 已知差异 / 未逐条核对）已写入 `MERGE.md` 的 TraeWork 节。
