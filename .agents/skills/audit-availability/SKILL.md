---
name: audit-availability
description: 评估 afree-proxy 服务真实可用性的完整配方——从本机 newapi 容器的 sqlite 渠道映射提取测试清单，对各平台前缀目标模型发真实请求逐一实测，失败项按"官方限制 / 出口链路 / 项目缺陷"三分法归因，并与上游项目代码对比确认是否同样问题。凡是要"评估可用性/真实可用测试/按 newapi 渠道映射测试/可用性审计/测试凭据是否真的能用"时使用，即使用户只说了"测一下可用性"。
---

# 可用性审计配方

核心思想：**可用性以实测为准，不以目录/配置为准**。官方 feed 是推荐列表不是硬白名单（在 feed 里的模型可能已 404，不在 feed 里的可能照样出字）；面板"启用"不等于上游真的接受。每个结论都要有铁证（官方 API 原始响应、上游代码行、日志行）。

## 0. 信息源与前置状态

| 信息 | 位置 | 取用方式 |
|---|---|---|
| newapi 渠道映射 | `D:/DockerApp/newapi/data/one-api.db`（newapi 容器挂载） | **先复制到临时目录再读**（运行中容器的库不能直接 open）；`channels` 表：`id/type/name/base_url/status/test_model/models/model_mapping/key` |
| afree 凭据盘点 | `D:/DockerApp/tokenapp/afree/*.json` + `workbuddy/auths/` + `workbuddy/state.json` + `traework/auths/` + `xhxwork/auths/` + `loomy/auths/`（misakano 三平台引擎凭据） | 直接读；cline/zen/traework(acct)/xhxwork/loomy 是 accounts（trae 为已下线旧线，盘点以 traework 为现行），other 是 platforms[]（含 keys+keyBindings+keyNicknames），freepi 在 freepi-config.json 的 keys（freepi-state.json 是记账/冷却/credits），wb 看 state.json 的 disabled（amd/tkhb 已于 2026-11-15、oprt 已于 2026-11-16 删除） |
| afree 网关 | `http://127.0.0.1:3457` | `/health`、`/v1/models`、`/v1/chat/completions`；API key `<AFREE_API_KEY>`（compose）；面板 `POST /admin/api/login {password:<ADMIN_PASSWORD>}`，**token 在响应 `data.token` 层** |
| 容器日志 | `docker logs afree` | 失败根因的第一现场（EOF/冷却/blacklist/gate reject） |
| 上游代码 | 本地 git 对象（merge 历史里有上游哈希） | `git show <上游哈希>:<文件>` 对比 |

前置检查：`docker ps` 确认 afree/newapi 容器 Up；`curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:3457/health` = 200。临时产物放 `.tmp/audit-<date>/`（gitignore 内），**含凭据的临时文件（token 等）用完即删**。

## 1. 提取测试清单（newapi 渠道映射 → 唯一目标集）

newapi 的渠道全部指向 afree 网关（`host.docker.internal:3457`），用 `model_mapping` 把 `afree/*` 别名翻译成平台前缀模型。测试清单 = **7 个渠道 model_mapping 汇总后的唯一目标模型集**（33 个左右），不是 7×17 的笛卡尔积——相同目标去重，每目标至少实测一次。

```python
# 从 sqlite 读 channels.model_mapping，json 解析，汇总 values() 去重
# 目标形态即平台前缀：cline: freepi: opcd: wbcn: wbgb: twcn: twgb: stxhx: loomy:（+运营自定义的 Other 子平台前缀）
#（freepi 2026-11-20 接入；2026-11-28 前缀硬切改名：cline-free/→cline:、zen:→opcd:）
```

**前缀→渠道推导规则与例外表（2026-11-28 审计发现定稿）**：

- 推导规则：目标模型 ID 的平台前缀 = 冒号左侧；**无冒号的旧形态兜底取第一个斜杠左侧**（如 `cline-free/nemotron-3.5-super-vl` → `cline-free`、`cline-free/nvidia/nemotron-3.5-lightning-free` → `cline-free`）。改名后的对外目录全部冒号形态，兜底只用于存量 mapping/日志里的旧 ID。
- **历史例外映射表**（前缀族 → newapi 渠道名；默认规则是渠道名 `afree-<前缀>`，但存量渠道有不服从的，自动建渠道前必查此表，否则会建出重复渠道）：

| 前缀族 | newapi 渠道名 | 备注 |
| --- | --- | --- |
| `opcd:`（旧 `zen:`） | `afree-opcd` | **已知例外**：渠道沿用引擎名 opcd，不是 afree-zen |
| `cline:`（旧 `cline-free/`） | `afree-cline` | 以 newapi sqlite 实际为准 |
| 其余（`wbcn:`/`wbgb:`/`twcn:`/`twgb:`/`stxhx:`/`loomy:`/`freepi:`，及运营自定义的 Other 子平台前缀） | `afree-<前缀去冒号>` | 默认规则，首次核对后回填此表 |

- **旧→新对照（newapi `model_mapping` 批量改值用，2026-11-28 硬切后旧值 404）**：`zen:<id>` → `opcd:<id>`；`cline-free/<id>` → `cline:<id>`（id 部分去掉 `cline-free/` 前缀后原样保留，含多级斜杠如 `nvidia/nemotron-3.5-lightning-free`）。

同时盘点各平台凭据启用状态（见上表）。

## 2. 真实请求测试（probe）

对每个目标发一个真实小请求，串行（同平台凭据池共享，并发互相干扰）：

```python
POST http://127.0.0.1:3457/v1/chat/completions
Authorization: Bearer <AFREE_API_KEY>
{"model":"<目标>","messages":[{"role":"user","content":"Reply with exactly: OK"}],"max_tokens":32}
# 超时 150s（有的平台慢）；结果落 JSON；控制台逐行 PASS/FAIL
```

判定口径：
- **HTTP 200 = 通过**。空 reply 不是失败——reasoning 模型把 32 个 token 全花在思考上是正常形态。
- 4xx/5xx 记录响应体原文（根因证据）。
- 另抽 2~3 个 `afree/*` 别名经 newapi（`http://127.0.0.1:3123`）测全链路（newapi→afree）。

## 2b. 凭据维度测试（2026-11-06 起为一等阶段）

用户要求"全平台全凭据"时逐凭据走**管理面 Test 端点**（与面板按钮同语义，失败会按系统自身规则记冷却/停放）。130 凭据串行约 5 分钟，平台间也串行（共享出口，避免互相污染归因）。各平台端点契约、响应形状与坑（wb 扁平响应/trae 完整 uid/cline accountId 字段名）见 playbook §11a。凭据 FAIL 先做**出口池扫描**（playbook §11b）——一条死出口会同时拖累多个凭据，别逐个当账号问题归因。

## 3. 失败根因三分法（每个 FAIL 必须归因到三者之一，带铁证）

### 3a. 官方限制 vs 目录残留（最常见）

上游把模型移入付费档/下线后，本地目录可能还在展示。判定方法：**拿凭据 token 直打上游官方 API，看该模型现在在哪个档**。

```bash
# Cline 例：recommended-models 需要账号 token（Bearer），路径带 /api/v1
curl -s -m 25 --socks5-hostname 127.0.0.1:10086 \
  -H "Authorization: Bearer $(cat /tmp/ctok.txt)" -H "X-Cline-Client-Version: 1.0.0" \
  "https://api.cline.bot/api/v1/ai/cline/recommended-models"
# free 组少了谁 = 官方移走；响应 usage 里 "cost":0（免费）vs >0（计费）是铁证
```

要点：
- **cost 字段判免费**：同账号对官方 free 组模型请求 `cost` 恒为 0；若"能出字但 cost>0"= 在计费（免费账号烧额度），比 404 更隐蔽。
- 官方 feed 是推荐列表不是硬白名单：`z-ai/glm`、`poolside/laguna` 曾不在 feed 却实测可用；判断死活一律实测。
- Trae 例：1005（`data.plan` 权益不足）/4001 是模型级永久错误，换传输/换号无用——官方权益限制。
- 出口链路失败（日志 `EOF`/`exit-cooldown`/`not cooling`）会**掩盖真实错误**：等冷却过期（10 分钟）后复测，404 才是真相。日志先说 `not cooling the exit` 紧跟 `cooled 10m` 不是矛盾——单次宽容 + `recordProxyOutcome` 累计阈值两层设计。

### 3b. 项目缺陷（机制存在但没接全）

典型模式：网关有通用机制但只有部分平台接线。审计时对照检查：
- 模型黑名单（`model_blacklist.go`）：`platformOfModel` 认哪些前缀？`IsModelPermissionDenied` 判据覆盖哪些上游文案？`finish()` 各平台分支？——2026-10-31 审计发现只有 trae 接了自动拉黑，cline 的 404 永不触发，已补。
- 计费哨兵：cline 路径 `accountUsageFn` 挂 `usage.cost>0` 自动拉黑（其他平台无此信号）。
- 请求路径服务闸（`servedModelGate`）：请求模型与 `/v1/models` 精确同口径，已拉黑/目录外一律 404 不透传上游。
- 去 seed 兜底：cline 免费目录唯一来源 = 官方 feed free 组（过期快照曾把计费模型当免费提供）。

### 3c. 上游对比（确认上游是否同样问题）

`git log --oneline --grep="sync upstream" --merges -1` 找最近 merge 的第二父（上游基线），然后：

```bash
git show <上游哈希>:internal/app/models.go | grep -n "muse\|seed\|prune"
# 上游有同样的 seed/保护且无黑名单机制 → 同样问题，非移植缺陷
```

上游仓库哈希速查：fork 线上游对象在本地 git（merge 历史）；vendor 线基线：WorkBuddy 在 `scripts/workbuddy-vendor-baseline.json`，misakano 三平台（traework/xhxwork/loomy）**尚无三方合并基线**（`vendor_misakano_panels.py` 头部明文：整树拷贝重建，首次上游同步时随 sync 流程建立；2026-11-30 换线，旧 `trae2api-vendor-baseline.json` / `trae-helper-baseline.json` 已随旧线删除）。

## 4. 修复与验证

发现项目缺陷就修（用户默认授权），修完：
1. `GOALL='./... github.com/misakano7545/workbuddy2api-panel/... github.com/misakano7545/xiaohuanxiong2api-panel/... github.com/misakano7545/loomy2api-panel/... traework2api/... codearts2api/...' && go build $GOALL && go vet $GOALL && gofmt -w <改动文件>`（`./...` 不穿透四 vendor module，漏列 skill 旧口径已订正）；
2. 补回归测试（模板见 `model_blacklist_test.go` 的 `TestClineModelNotFoundAutoBan`/`TestServedModelGate`/`TestClineAutoBanPaidUsage`——httptest 假 handler 穿中间件断言拉黑）；
3. 全量 `go test $GOALL -count=1`（对照既有失败基线）+ `go test -race ./internal/app/`；
4. 按 PROJECT.md §6 构建测试镜像部署本机容器，**端到端复测**：触发请求 → 日志确认 → `/v1/models` 摘除 → 正常模型无误伤；
5. 面板改动浏览器实测（zh 模式截图）。

## 5. 报告结构（用户要的最终产物）

1. 测试口径（来源映射、凭据盘点数、判定标准）；
2. 结果矩阵（分平台 PASS/FAIL + 耗时）；
3. 失败根因表（每项：现象 → 铁证 → 三分法归属 → 处置）；
4. 已修复的项目缺陷（改动文件 + 验证方式）；
5. newapi 渠道映射修复建议（死链别名 → 已实测可用的替代；标注哪些是"官方下线无等价"只能删）；
6. 遗留与口径说明（凭据粒度、出口冷却事件、上游对比结论）。

## 6. 2026-11-04 审计经验追加（全平台轮）

- **目录透出门控逐平台核对**：vendored/聚合目录可能对"无凭据的域/段"照透条目（trae2api 四域渠道恒全建）。铁律：**列出来的必须调得通**——每平台段逐模型真打，503 no_account 类先修目录闸再谈凭据。
- **自动拉黑接线盘点表（"机制存在但没接全"高发区）**：cline（404+计费 cost>0 双哨兵）、OR（已随 2026-11-16 平台删除移除，历史口径存档：404 恒拉黑/403 仅 agentic-harnesses+RegionError 文案、400 仅 chat 端点不兼容；key 级 403/429/5xx 绝不拉黑）、zen（仅 RegionError 文案）、trae vendored（引擎模型冷却）。审计时 grep `BlacklistModel(` 调用点对照各平台错误路径，缺接线就按 cline 判据骨架补——回归测试模板见 `internal/app/model_blacklist_test.go`（TestClineModelNotFoundAutoBan/TestServedModelGate/TestClineAutoBanPaidUsage）。
- **key 冷却长尾会掩盖端到端验证**：撞墙请求根本没到上游（`no key routable` 502），自动拉黑不触发。验证前清平台 key 冷却（内存态重启即清；落盘态如 other 改 `other-state.json` 的 `cool` 段后重启）。
- **newapi 抽测口径**：渠道映射别名从 `one-api.db`（先复制再读）读 `channels.model_mapping`，抽 2~3 个别名全链路（newapi→afree→上游出字）。
- **上游瞬时 vs 永久的隔离判据**：串行扫描高压下的 4xx/timeout 一律复测 2 次再定性；trae `max_tokens=1`→上游 3003 是引擎边界忠实透传，不是缺陷。

## 7. 2026-11-06 审计经验追加（全凭据轮，两缺陷已修 89c8bd5）

- **凭据维度成为一等阶段**（§2b）：管理面 Test 端点逐凭据测试 + 出口池全量扫描。端点契约表、响应形状、坑全在 playbook §11a——**wb 面板端点是扁平响应不走 apiResponse、挂载重写多写一层 panel 就 404**，这两个坑让首轮脚本整平台假 FAIL。
- **一条死出口 ≠ 一个凭据问题**：扫描出死出口后必须做绑定关联分析（keyBindings + cline proxyMain + egressBindings 三处都查）——本轮 deplexo-DE(11107) 一条死出口挂了 5 个凭据、egress 钉定另挂 4 个 zen key。GFE 403 用"无 token 裸请求同拦"判出口 IP 拉黑（playbook §11c），别误杀账号。
- **热循环指纹**：容器 CPU≈100% + 同一 key 同一行日志每秒数百条 = 自旋（playbook §11d）。日志轮转会伪装成自愈。根因是 zen chat/responses 两路径平行修改漂移（chat 漏 `retryKey=""`），改 zen key 选择逻辑必须两路径一起 grep。
- **落盘竞态指纹**：`rename *.json.tmp ... no such file or directory`（playbook §11e）。atomicWriteFile 已修（按路径互斥+唯一 tmp）；同型固定 `.tmp` 写手仍在 other/workbuddy 各自的落盘副本，见到同指纹按同处方修。
- **生产更新实操**（playbook §11f）：用户授权后 `docker pull` + `rebuild.sh afree`，**rebuild.sh 不含 pull**；镜像构建时间 vs origin/main 提交时间判断生产是否落后；重启同时是自旋/挂死 goroutine 的止血手段（需授权）。

详细命令模板与陷阱清单见 [references/audit-playbook.md](references/audit-playbook.md)。
