# AFree Proxy

一个单二进制 Go 网关：把多个免费上游额度（Cline 账号、opencode zen 免费模型、FreePI 免费日额度、WorkBuddy 账号、TraeWork 账号、XhxWork 账号、Loomy 账号、任意小上游的自定义子平台）聚合为一个干净的 **OpenAI 兼容 `/v1` 网关**，供 Cursor、ZCode、Cline、Claude Code 等 IDE 使用——带账号池轮转、身份↔出口代理绑定、中文管理面板。

基于 [YuJunZhiXue/Cline-proxy](https://github.com/YuJunZhiXue/Cline-proxy) 深度改写，面向个人公开部署。与 Cline、opencode、WorkBuddy 等上游无隶属关系；请礼貌使用它们的免费额度。

## 架构总览

```
Cursor / ZCode / Cline / Claude Code ──►  afree-proxy  ──►  Cline 账号池（轮转）
   /v1/chat/completions                        │
   /v1/messages (Anthropic)                    ├─►  OpenCode zen 免费模型（多 key，opcd: 前缀）
   /v1/responses (OpenAI Responses)            ├─►  WorkBuddy 账号（OAuth，wbcn:/wbgb: 前缀）
   /v1/models                                  ├─►  TraeWork 账号（misakano 引擎，twcn:/twgb: 前缀）
                                               ├─►  XhxWork 账号（misakano 引擎，stxhx: 前缀）
                                               ├─►  Loomy 账号（misakano 引擎，loomy: 前缀）
                                               ├─►  Other 自定义子平台（自定前缀，多 key）
                                               ├─►  FreePI 免费日额度池（freepi: 前缀，JWT 多 key）
                                               └─►  出口 socks5/http 代理池（轮转或身份绑定）
```

## 核心特性

- **一个端点，全部上游。** 网关按请求的 `model` 前缀路由：`wbcn:`/`wbgb:` → WorkBuddy，`twcn:`/`twgb:` → TraeWork（misakano traework2api 引擎，twcn=CN 域、twgb=Intl 域），`stxhx:` → XhxWork（misakano xiaohuanxiong2api 引擎，CN 单域），`loomy:` → Loomy（misakano loomy2api 引擎），`opcd:` → opencode zen，`cline:` → Cline 账号池，Other 子平台自定前缀 → 对应子平台，`freepi:` → FreePI 免费日额度池，zen 付费模型明确 400，其余无前缀的裸名不在目录内（仅 combo 自定义别名可为裸名，按其声明平台路由）。**2026-11-28 前缀硬切**：目录只含 `cline:`/`opcd:` 等带前缀形态，请求侧按目录精确匹配，不在目录的裸名与旧前缀 `zen:`/`cline-free/` 一样按未知模型 404（无特判）；存量 combo target / summaryModel 经内部归一化继续解析。Combos 可自定义别名模型 ID。
- **三种客户端方言，一种上游语言。** `/v1/chat/completions` 近直通；`/v1/responses` 与 `/v1/messages`（Anthropic）双向翻译，含流式事件、工具调用与 usage。
- **代理隔离第一优先。** 每个账号/key 可绑定主/备出口代理，请求永远从绑定出口发出；两个出口都不可用时该身份整体跳过——**绝不回退其他出口或直连**。未绑定身份沿用面板的每平台走池开关。
- **凭据启用/禁用语义全平台一致。** 「启用」列 = 是否参与请求轮转。新增身份默认禁用（存量缺字段仍按启用，升级不停服）。**任何平台没有任何启用凭据（含反代开关全关）时整平台 503 拒路由**，与封禁平台同闸；模型目录只对可服务配置展示——无启用凭据时面板目录显示引导空态、`/v1/models` 摘除该平台模型。
- **函数调用真实可用。** 对真实上游全量实测：流式/非流式、并行工具调用、`/v1/responses` 与 Anthropic 流式，含上游工具参数怪癖修复。
- **中文管理面板** `/admin/`：仪表盘（内含实时统计分区）、Cline 账号池、FreePI、OpenCode、WorkBuddy（内嵌原面板）、Loomy、XhxWork、TraeWork（misakano 三平台内嵌源面板）、Other、代理池、网关设置（封禁平台/封禁模型）、自定义别名、请求日志。

## 平台速览

| 平台        | 前缀              | 凭据类型                                                                        | 模型目录                                                                        | 探测默认模型               |
| ----------- | ----------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | -------------------------- |
| Cline       | `cline:`          | OAuth refreshToken / 静态 `sk_` key                                             | 官方免费源 5min 自动同步                                                        | 排序最小                   |
| TraeWork    | `twcn:` / `twgb:`（twgb=Intl 域） | 网页授权 / refreshToken 粘贴（misakano 引擎自动轮换 JWT） | 引擎目录实时（动态拉取，失败回落静态表按 CN 域） | 黑名单「测试」= 进程内最小真实请求 |
| XhxWork     | `stxhx:`（CN 单域） | 网页授权 / refreshToken 粘贴（misakano 引擎自动轮换 JWT） | 官方目录实时（按倍率阈值过滤：高于阈值的模型不透出） | 黑名单「测试」= 进程内最小真实请求 |
| Loomy       | `loomy:`（模型名剥前缀原样透传） | 手机号+密码 / 短信验证码登录（14 天 session）/ JSON 导入 | 引擎目录实时（冷缓存回落内置兜底表） | 黑名单「测试」= 进程内最小真实请求 |
| WorkBuddy   | `wbcn:` / `wbgb:` | OAuth（内嵌面板登录）                                                           | CN/Global 双域实时探测                                                          | 官方稳定模型优先           |
| OpenCode    | `opcd:`           | zen key（本地铸造会话 ID）                                                      | 上游免费目录 5min 同步                                                          | `big-pickle` 优先          |
| Other       | 自定 `acme:`      | 各上游 key                                                                      | `{BaseURL}/models` 拉取 + 手动添加 + 多选暴露                                   | 设置页配置                 |
| FreePI      | `freepi:`         | free-pi CLI 铸造的 JWT（90 天有效，GitHub 设备授权或手动粘贴）                   | `GET /client-version` 拉取（带倍率名），失败回落内置静态表                       | Test=GET /me 免费验证 + 余额快照 |

各平台共用同一套池语义：轮转策略、429 按 `Retry-After` 冷却、Test 按钮发真实探测请求并在成功后立即解除冷却、主/备代理绑定、新增身份默认不参与路由。**key 池平台**（Other）401/403 冷却 1 小时；Cline 账号池 401（含刷新被 400/401/403 拒绝）直接标记账号过期（等刷新恢复），chat 直接 403 不改账号状态、原样返回。

**上游 429 原样透传**（2026-11-09 全平台收口）：上游限流时网关回 `429`（不再包装成 502），客户端可据此按 `Retry-After` 退避重试——包装成 502 会让 IDE 判定网关故障并标记该渠道不可用。上下文溢出仍统一改写为 `400 context_length_exceeded`，其余上游错误保持 502。

**批量测试只测网关对外提供的服务**（2026-11-02）：各平台页「批量测试」与代理池页「全量测试」逐凭据判可路由性——反代（路由）开关关闭的凭据请求到不了，跳过不测（WorkBuddy 与 traework/xhxwork/loomy 这类双开关平台只看反代开关，账号总闸不参与判定）；网关设置里封禁的平台整平台跳过。平台内一个可路由凭据都不剩时该平台自然跳过，完成提示列出跳过项。

### FreePI 会话粘性 v2（2026-12-02）

FreePI 上游按**线程**（会话标识, 模型）执法「账号共享/轮转」——同指纹换模型是独立所有权，实测同会话 glm 被拒而 deepseek 放行。因此粘性映射键 = 会话标识 + `\x00` + 裸模型 ID：

- 会话标识次序：`x-freepi-session` 头（经 newapi 透传已验证）> body `session_id` > `conversation_id` > `user` > **开场任务消息指纹**（最早 assistant 之前的最后一条 user；无 assistant 取最后一条 user）。**恒定 `user` 值会把所有会话熔成一条线程**，只在按会话变化时使用。
- 指纹取材的根因（2026-12-02 抓包实锤）：zcode 每轮请求是 157KB 跨任务逐字节相同的脚手架（system + 7 条 user），只有尾部一条任务文本不同。旧规则「首条 user」对全部 zcode 任务恒同，导致所有任务融合成一条会话、串行共用一把 key——这是「总是紧着一个凭据用」的真正根因。改为开场任务消息后：第 1 轮尾条任务文本出生即区分，第 2 轮起历史只追加、跨轮稳定；经典单 user 客户端新旧规则同值。zcode 不发会话头也自动获得任务级会话。
- **上游前缀扰动**（R2-C）：freepi 对共享脚手架仍按前缀式会话执法，仅 afree 分键会被判账号共享。sticky 开启时在出站 system 内容最前注入 `[afree-task:<8位哈希>]`（无 system 时注入首条 user），标记由会话键稳定派生、不泄露原始内容；同一线程跨轮不变，不同任务不同。这样上游看到的是不同会话，任务级分键才真正生效。代价是 system 前缀多一行标签，属于有意的出站内容指纹变更。
- 压缩改写历史时，afree 会话键与 freepi 归属判定都是内容派生，但**上游对「同一会话换 Bearer」仍按账号共享执法**——所以续轮不主动换 key；只有开启「压缩后换 key」时，才在压缩边界主动迁移（见下）。
- 分配级摊开：新线程/迁移线程选号时避让最近 10 分钟有活跃绑定的 key；线程内部紧着自己的 key 用到死。全忙时回退完整候选，不引入失败路径。会话键修复后 zcode 任务成为独立会话，本避让层对其生效——容量从「串行一把 key 的 4000/日」变为全池分摊。
- 续轮粘住的 key 冷却时**不换 key**（2026-12-09）：保持绑定并回可重试 429（Retry-After=剩余冷却），key 解冻后同一线程自动续上；首轮无所有权，任意冷却都可解绑重抽。面板另有独立开关 **Rotate key after context compaction**（默认关）：检测到客户端压缩/重写上下文（消息条数骤降 ≥4 条且 ≤70%，或开场任务消息变化）时，把线程迁到另一把 key 并递增 `[afree-task:…]` 标记代次，让上游按新任务归属执法；换号后仍被拒则回滚旧 key，并在该锚点上不再重试。一个账号日额度（4000 credits）不够长会话用时，压缩是唯一被上游认可的可换号边界。
- 换号后的首个 200 仍是拒绝文案时，回滚到旧 key 并上锁；旧 key 解冻（Uncool/Test 成功）后锁自动释放。守卫层（chat/messages/responses 共 5 处）对迟到拒绝执行同一回滚。
- 面板 FreePI 页新增「活跃会话」列与「清空会话绑定」按钮（`POST /admin/api/freepi/sticky/clear`），用于清掉 probe/指纹撞车污染条目；迁移链与线程锁是运行态，不落盘。
- **升级注意**：会话键语义换代，`loadUsage` 首次加载会清空全部旧粘性绑定（版本号 `stickyKeyVersion=2`）。生产升级后仍须在面板再清空一次——清除运行期重建的 `fp:77c2` 等超绑定；清空会使进行中会话换 key，建议低峰执行。
- **风险与校准**：zcode 若升级改请求结构，任务文本位置变化会让会话键漂移、任务重新融合；症状是面板「活跃会话」列重新出现多任务共享 key。校准手段：本机回显代理（监听 127.0.0.1、转发本服务、body 落盘 diff）抓一次请求即可重定位取材字段；极端情况可回退旧「首条 user」规则恢复串行行为。

## 快速开始（Docker）

```bash
docker run -d --name afree-proxy \
  -p 3457:3457 \
  -v cline-proxy-data:/app/data \
  -e PORT=3457 \
  -e API_KEY=change-me \
  -e ADMIN_PASSWORD=change-me-too \
  ghcr.io/xd88dx/afree-proxy:latest
```

打开 `http://127.0.0.1:3457/admin/`，用 `ADMIN_PASSWORD` 登录，添加账号或 key。镜像多架构（`linux/amd64` + `linux/arm64`，Dockerfile 用 `TARGETARCH` 做 Go 原生交叉编译，无需 QEMU）；发布规则（`.github/workflows/docker-publish.yml`）：push `main` → `:latest`，push `zen-harvest` 分支 → `:zencli`，tag `v0.9.0-harvest` → `:26.10.10`。

> 镜像名跟随 GitHub 仓库名；仓库名不同请替换。

所有状态都在 `/app/data` 卷里，备份 = 复制该卷。面板「网关设置 → 配置导入导出」是**全量备份**（2026-11-03 三层口径：导出 = 容器全部数据，目标「全新容器导入 → 一模一样」）：配置态 + 账号事实 + 本机统计都在内，含 WorkBuddy 的池状态（余额/冷却/限额/实测成本）、实测台账与模型限流映射策略（`workbuddy/model_limits.json`）。导入分层：配置态与账号事实**总是导入**；本机统计受「导入统计数据」勾选控制（默认勾选=随备份还原，取消=保留本机现值）。`config-manifest.json` 是程序自维护的配置指纹清单，供外部监测配置变更（盯它一个文件即可）。

## 关键环境变量

| 变量                                     | 默认          | 说明                                                                                                                                                                                                                                                                        |
| ---------------------------------------- | ------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `PORT`                                   | `3457`        | 监听端口（`-port` flag 优先）                                                                                                                                                                                                                                               |
| `DATA_DIR`                               | `/app/data`   | 容器内状态目录                                                                                                                                                                                                                                                              |
| `API_KEY` / `API_KEY_FILE`               | 空            | `/v1` 唯一有效 key（`Authorization: Bearer` 或 `x-api-key`）                                                                                                                                                                                                                |
| `ADMIN_PASSWORD` / `ADMIN_PASSWORD_FILE` | 空            | 管理面板密码；设置后所有 `/admin/*` 需登录                                                                                                                                                                                                                                  |
| `PROXY_ISOLATION`                        | 未设置        | 身份↔出口绑定：`true` 强制开启（面板只读）；`false` 默认改为关（面板可改）；未设置默认开启。只接受 true/false                                                                                                                                                               |
| `STRICT_MODEL_MATCH`                     | `true`        | 未知模型名显式拒绝而非静默兜底：Cline strict 闸命中回 `400 model … is not available`；目录外裸名/旧前缀由目录精确匹配闸回 `404`（2026-11-28 前缀硬切后无特判）                                                                                                                                                                                                                                                 |
| `ZEN_ORG_ID`                             | 空            | OAuth 账户组织 ID,写入 `x-opencode-org-id` 头;原始 API key 流量不需要(官方 CLI 也只对 OAuth 账户发该头)。面板可改,env 设置时以 env 为准                                                                                                                                     |
| `ZEN_PIN_KEY`                            | 空            | 排障:所有 zen 上游请求固定用第 n 个 key(1 起)而非轮转                                                                                                                                                                                                                       |
| `POOL_STRATEGY`                          | `round_robin` | Cline / OpenCode zen / Other / FreePI 共用的凭据调度策略：`round_robin` / `fill` / `random`。**设置即以 env 为准**——网关设置页「网关策略」区「账号策略」下拉随之置只读并给出提示；未设置时用面板保存值（落 `afree-config.json`）。WorkBuddy、TraeWork、XhxWork、Loomy 用各自引擎的调度策略，不走本变量 |
| `PUID` / `PGID`                          | `100` / `101` | 容器运行身份（entrypoint 自愈属主后降权；bind mount 时设为宿主机用户）                                                                                                                                                                                                      |
| `LOG_REQUESTS`                           | `true`        | 请求日志（仅元数据：IP/路径/模型/状态/耗时，绝无对话内容）                                                                                                                                                                                                                  |
| `MAX_BODY_MB`                            | `32`          | 请求体上限，超出 413                                                                                                                                                                                                                                                        |
| `STREAM_ATTEMPT`                         | 空            | 流式模式总开关：空/未设置 = 全平台全端点真流式（逐帧直写，不缓冲不重试）；非空 N = 全平台全端点先完整缓冲、过守卫后回放，断流整单重试至多 N 次（含首次，每次重试重耗上游额度）。注意这是"非空即开"的模式开关：`0`/非数字等非法值仍会开启缓冲模式，重试次数回落 2；要真流式必须留空。zen 原生 responses 模型的 `/v1/messages` 在真流式模式下逐帧增量转换（不再聚合），缓冲模式仍聚合后过守卫再重发 |
| `MAX_TOTAL_ATTEMPTS`                     | `3`           | 单请求总尝试上限：外层整单重发（STREAM_ATTEMPT）、内层各平台换号重试、对冲第二尝试共享同一计数，一个用户请求最多打 N 次上游，防平台故障时在池子里无限轮换。`0` 关闭封顶。pin 测试/探活/维护任务不扣额度 |
| `HEDGE_DELAY_MS`                         | `8000`        | 对冲请求：首尝试超过该毫秒数未拿到响应头时并行发第二尝试（换账号/key/出口），谁先成功用谁。`0` 关闭。启用会话粘性的平台自动跳过；网关设置页「网关策略」区有全局开关（缺省开） |
| `OTHER_HEADER_TIMEOUT` / `FREEPI_HEADER_TIMEOUT` | `20` | Other/FreePI 上游「等响应头」看门狗秒数（0 = 关闭），与 CLINE/ZEN 同口径 |
| `REQUIRE_ADMIN_AUTH`                     | `true`        | 设 `false` 仅当反代已处理认证——同时豁免 fail-closed 启动检查里的 ADMIN_PASSWORD 要求                                                                                                                                                                                        |
| `CLIENT_IP_HEADER`                       | 空            | 反代环境下信任该头作为客户端 IP（如 `X-Real-IP`），用于登录限流；默认只用 RemoteAddr                                                                                                                                                                                        |
| `LOG_FILE_MAX_MB`                        | `10`          | `requests.jsonl` 与 `afree-proxy.log` 大小上限（MB），超限清空/轮转                                                                                                                                                                                                         |
| `STREAM_LOG`                             | `false`       | `true` 把 Anthropic 路径原始 SSE 落盘（**完整对话内容**，仅排障用）                                                                                                                                                                                                         |
| `APPLY_SYSTEM_PROMPT_OVERRIDE`           | `false`       | `true` 启用工作目录下 `override.md` 作为系统提示词替换（容器内即 `/app/override.md`；默认保留客户端自己的提示词）                                                                                                                                                           |
| `CLINE_FORCE_STREAM`                     | `false`       | `true` 时 Cline 上游一律走流式：客户端要非流式也由网关把 SSE 聚合回普通 JSON；默认按同步层模型元数据判定。其余平台恒为上游流式（客户端要非流式时由网关聚合），不受此开关影响。 |
| `CLINE_HEADER_TIMEOUT`                   | `20`          | Cline 上游「等响应头」看门狗秒数（0 = 关闭），超时换号重试；不影响头到达之后的流式 body                                                                                                                                                                                     |
| `ZEN_HEADER_TIMEOUT`                     | `20`          | zen 上游「等响应头」看门狗秒数（0 = 关闭），超时按上游错误处理；同上不影响流式 body
| `ZEN_ALLOW_PRIVATE_BASE`                 | `false`       | 放行 zen 面板自定义 BaseURL 指向私网/回环（本地 mock 上游排障用）；默认拒绝并回错误，开启后仍有日志留痕 |
| `TEXTCALL_MAX_PER_RESPONSE`              | `30`          | 单响应文本工具调用转换上限（DSML/XML 还原器共用），超限按正文放行                                                                                                                                                                                                            |
| `PROXY_COOLDOWN_STRIKES`                 | `3`           | 同一出口在 60 秒窗口内连续失败多少次才触发冷却；默认 3，非法值（<1）回落默认。启动期读取一次。 |
| `UNABLE_FORCE`                           | `false`       | 全冷却兜底开关（全平台统一）。`false`（默认）：平台凭据**全部冷却**时一律拒绝（冷却凭据绝不参与路由），拒绝消息统一为 `no <platform> ... routable` 模板；`true`：全平台统一从冷却中的凭据里选**最早到期者**顶班，保持请求流动。禁用/暂停/session 失效/额度耗尽的凭据绝不参与兜底。 |
| `DISABLE_DIRECT`                         | `false`       | 直连禁用开关（全平台统一，含 Loomy 登录/短信等账号服务）。`true`：出口为直连的凭据全部失效——绑定直连哨兵的凭据在隔离过滤阶段剔除；未绑定凭据在面板直连模式或代理池空兜底下同样失效，请求报 `no ... exit ... DISABLE_DIRECT`。`false`（默认）与既有行为相同 |
| `ONLY_ROUTER`                            | `false`       | 仅会话路由开关（全平台统一）。`true`：所有平台只保留 chat 请求及其必要支撑（token 续期、模型目录同步、倍率预热）；WorkBuddy 签到/保活/余额巡检/补领清扫、TraeWork/XhxWork 签到/保活/余额刷新、Loomy 额度刷新、FreePI credits 刷新等维护任务一律不启动，源面板的手动触发同样拒绝——面板顶部显示常驻提示条。维护性写操作同样关闭：凭据→出口绑定只读（定时重排不启动、出口故障只冷却不改绑/不写排除表、面板绑定写接口 409），绑定以主实例的同步快照为准。`false`（默认）按各自配置照常运行 |
| `QUOTA_SYNC_TOKEN`                       | 空            | 跨实例额度快照同步令牌（2026-12-07）。非空时启用 `/admin/api/sync/quota`：主实例 `GET` 导出 FreePI / Loomy / WorkBuddy / TraeWork / XhxWork 额度快照；`ONLY_ROUTER=true` 副本 `POST` 导入并写回本地池状态。FreePI 快照另含 `slow_tier` 降级惩罚三态（有惩罚 / 已解除 / 未知），WB 快照含到期批次（`expiryBuckets`）。只同步额度与 FreePI 惩罚状态，不同步凭据/token/绑定/冷却/启用状态，也不同步 WB 的 `account_share` 权重（各实例本地计算），导入零上游请求；请求头 `X-Quota-Sync-Token` 常量时间比较。为空时端点 404。推送侧见 `scripts/quota_sync_push.py` |
| `BACKUP_NODE`                            | `false`       | 备用实例开关（多实例部署用）。`false`（默认）：本实例是独享实例，「独享平台」列表里的平台正常接入；`true`：备用实例——列表内平台完全不存在（`/v1/models` 不列、请求 404、面板无页签、目录/维护任务零上游调用），用于平台只允许单实例在线、避免多实例互踢。列表在面板「网关设置 → 独享平台」维护（`afree-config.json` 的 `exclusivePlatforms`），保存实时生效；运行期新隐藏的 vendor 平台后台会立即停止（含 WorkBuddy 余额采样/任务历史/额度扫描记录器），重新启用需重启进程。**备份导入是显式恢复**：仍会写入隐藏平台的本地数据（`Start` 按 hidden 跳过预热/调度，不产生上游调用）；若要求导入时完全不碰隐藏平台，请先编辑备份内容或临时移除独享项 |
| `ALLOW_BANNED`                           | `false`       | 封禁放行开关（调试/灰度用）。`true`：被封禁的平台/模型**仅从 `/v1/models` 目录摘除**（客户端看不到），但请求这些模型 ID 时仍照常路由——用于排查"封禁是否误伤"或灰度观察；日志/统计对这类请求照常记录。`false`（默认）：封禁同时拒绝请求（平台 503 / 模型 404），维持"封禁 = 不再对外服务"的语义。面板各平台页的模型目录不受本开关影响（管理员始终可见） |

以上四个风控开关（`UNABLE_FORCE` / `DISABLE_DIRECT` / `ONLY_ROUTER` / `BACKUP_NODE`）与 `ALLOW_BANNED` 都实时读取（改容器 env 重启即生效），但解析入口分两套：前四个走 `kit.envBool`，大小写不敏感，`1`/`true`/`yes`/`y`/`on` 为真、`0`/`false`/`no`/`off` 为假，无法识别的值打 WARNING 后按 false；`ALLOW_BANNED` 走 `kit.EnvBool`，集合相同但不接受 `y`。两套都不缓存。

**跨实例额度同步**：`ONLY_ROUTER=true` 的副本默认不跑额度刷新，额度会停在启动时的快照。配置同一个 `QUOTA_SYNC_TOKEN` 后，主实例可导出、副本可导入 FreePI / Loomy / WorkBuddy / TraeWork / XhxWork 的额度快照：`GET/POST /admin/api/sync/quota`，只写本地池状态，不触发任何上游请求，也不同步凭据/token/绑定/冷却。`scripts/quota_sync_push.py` 是 iStore 侧推送脚本，建议由 tksync 每 10 分钟调用一次。

数据链：**主实例的维护任务更新额度**（WB 余额巡检、FreePI/Loomy 额度刷新等）→ `Pool.SetCreditsSnapshot` 写本地池 → 导出为 `quotasync.Snapshot` → 副本导入写回本地池（WB 含 `expiryBuckets`，FreePI 含 `slow_tier` 三态）。以下两点需要区分：

- **副本的 WB 权重（`account_share`）是各实例本地计算的**：WB 权重优化 cron 用本地池的余额与到期批次跑 `ComputeShareSuggestions`，结果写本地 vendor 配置并热应用；share 表**不随 quota sync 下发**。副本的余额/批次来自同步、计算逻辑与主实例同源，因此分流偏差通常很小、属可接受范围；不要误以为 share 表被同步。
- **FreePI `slow_tier` 三态**：快照里 `slowActive` 缺省 = 未知（保留副本本地状态，兼容旧主实例）；`false` = 主实例 `/me` 已确认解除，副本清除本地惩罚；`true` = 仍在惩罚期，副本按 `slowUntil/slowNotice` 设置。副本因此无需自己调 `/me` 也能正确显示降级徽章并按冷却排除该 key。

Fail-closed 启动：绑定非环回地址时，未设 `API_KEY` **或**未设 `ADMIN_PASSWORD`（且未设 `REQUIRE_ADMIN_AUTH=false` 豁免）都拒绝启动。

### WorkBuddy（vendored 上游）环境变量

`WB2A_*` 前缀的 40+ 个变量属于 vendored 的 WorkBuddy 上游子系统（`modules/workbuddy2api/internal/config/config.go` 集中读取，个别在 `server/` 包读取），覆盖监听/超时/指纹/思考档位/调度抖动/预算等，详见该文件头部注释。常用：`WB2A_LISTEN`（独立监听地址，通常不需要）、`WB2A_SOFT_RATE`（软冷却时长）、`WB2A_SCHEDULE_JITTER_MINUTES`（调度抖动）、`WB2A_ADMIN_ENABLED`（上游管理端点，缺省关）；`WB2A_SHAPE_MAX_BYTES` / `WB2A_SHAPE_MAX_IMAGES` 控制大请求体图片整形（缺省关，见 `server/shape.go`）。其余 `ZEN_PIN_KEY`（zen 排障钉定）见上表与对应章节（旧引擎的 `TRAE_REMOTE_DEBUG` 随 2026-11-04 换线退役）；`INVOCATION_ID` / `NOTIFY_SOCKET` / `RC_SVCNAME` / `LAUNCH_JOBKEY_LABEL` 是 updater 的服务管理器探测（systemd/OpenRC/launchd），不是配置项。

### OpenCode zen 会话 ID

zen 会话 ID 在**本地铸造**——上游免费层格式门是无状态检查（`^ses_[0-9a-f]{12}[0-9A-Za-z]{14}$`），网关为每个 key 首次使用时铸造兼容 ID 并持久化到数据卷（`zen-state.json` 的 `sessions` 段，2026-11-15 自 zen-config 迁入），无内嵌 CLI、无收割机。请求级 ID（`x-opencode-request`）与注入的 gate 工具参数 schema 同样对齐官方 CLI 形态。FreeTier 403 会在**本请求内**换新会话重试一次，仍 403 则该 key 冷却 15 分钟；**会话每次 API 调用新铸**（2026-10-27 对齐 CLI v2.1.4 行为——旧版粘性会话的复用形态会被上游影子封禁到 UTC 午夜），同一调用的重试沿用同一会话。旧的 `ZEN_SESSION_ROTATE_MINUTES` 轮换机制随之作废，env 不再被读取。

### OpenCode zen 上游基地址与 429 行为

- **基地址**（2026-10-30 抓包更正）：上游基地址是 `https://opencode.ai/inference/openai/v1`。它不再靠人工观测写死：每次目录同步都读 `models.opencode.ai` 里 opencode provider 的 `api` 字段（官方 CLI 读的同一份数据）自动校正配置——只改「仍是项目默认值」的配置，面板手填过的一律不动；目录返回非 `https://opencode.ai/inference/…` 的值一律拒绝（防止被篡改的目录把带着 Authorization 的请求引去别处）。加载时恰等于两个历史默认值（`/zen/v1`、`/inference/v1`）的存量配置自动迁移并记日志 `zen baseURL migrated: …`。
- **429 透传**：上游 429 原样透传给客户端（`zenClientErrorStatus`），不包装成 502——502 会让 IDE 判定网关坏了，而 429 客户端会按 Retry-After 退避。聚合/解析类故障仍回 502。
- **冷却封顶**：429 冷却 key 的时长封顶 20 分钟。上游 `Retry-After` 是「距下一个 00:00 UTC」的倒计时而非真实恢复时间（实测 RA=20h46m 而 18 分钟后同 key 已恢复 200），按全值冷藏会让多 key 池白停一整天。短 Retry-After 原样生效，缺头回落 1 分钟。
- **fan-out 预算**：一次客户端请求最多冷却 `1 + max429KeySwitches(4)` 个 key（与 retries 取小）。换 key 不可逆而等待可逆，两者不共用计数——超预算即停止并记 `key-switch budget exhausted`，不让一个坏请求烧穿整池。
- **全冷却兜底**：整池冷却时是否继续轮转试探由 `UNABLE_FORCE` 开关门控（默认拒绝；`true` 保持请求流动，见上表）。
- **上下文压缩阈值**：压缩在 `context − max(output, buffer)` 处触发，`buffer` 缺省 80000（面板可调）。旧缺省 20000 对「客户端自身把输入封顶在 128k」的场景永不触发（200k 窗口/32k 输出模型阈值 168k），满载请求原样送上游撞 429；恰等于旧值 20000 的存量配置自动迁移，手调过的不动。

## 连接 IDE

**Cursor / ZCode / OpenAI 系** — `POST /v1/chat/completions`：

```
Base URL:  http://<host>:3457/v1
API Key:   <API_KEY>
Model:     cline:deepseek-v4.1-flash      （Cline 池）
           opcd:big-pickle                    （OpenCode zen）
           twcn:glm-5.2                      （TraeWork CN 域）
           stxhx:glm-5.2                     （XhxWork）
           loomy:spark-x                     （Loomy）
           wbcn:claude-sonnet-4.5            （WorkBuddy CN 域）
           acme:zai/glm                      （Other 自定子平台）
```

**Claude Code / Cline** — Anthropic 方言 `POST /v1/messages`，同 Base URL 同 key。
**OpenAI Responses 方言** — `POST /v1/responses`（工具调用、流式事件、usage 全翻译）。

`GET /v1/models` 列出全部可服务模型（含 Combos）。对外目录统一为基础 7 字段 id/object/created/status/cost/context/output（HandleModels 出口再补 `context_length`/`max_output_tokens` 一对兼容别名，与基础字段同值，零值不透出），缺失置 null 不给假信息（2026-11-28；`owned_by`/`source` 随归一化一并剥离，下游勿再依赖该字段分桶；平台富元数据只在管理端点输出）。免费目录自动同步（cline/zen/freepi/other/traework/xhxwork/loomy 统一由 `internal/catalog` 调度：启动即刷 + 每 5min 一轮，冷启动/失败重试按平台声明；traework 动态拉取失败先回放未超龄（1h）的上次成功目录、仅冷启动回落静态表，loomy 冷缓存回落兜底表；wb 按需 10min TTL 探测；同步走凭据绑定的出口，无可用出口时跳过本轮绝不直连）；线上列表是权威，内置种子只覆盖冷启动/离线启动，下架/新免费模型自动增删；上游返回模型级永久错误时自动穿透拉黑摘除（cline 404/计费、zen RegionError——2026-11-04 全平台审计补齐 zen 接线；openrouter 的同族接线已随 2026-11-16 平台删除移除）。**对外目录 = 各平台管理页可见的模型**（2026-11-03）：WorkBuddy 的出图模型在 app 层按**费率同源筛选**进出目录（与面板前端 `wbRate`/`wbModelMatchesFilter` 同构：promo 生效取 `promo_credits`，否则取 `credits`；缺失/不可解析一律不透出——缺失 ≠ 免费；≤ 对应域 `pool.model_rate_filter_cn`（过滤 `wbcn:`）/ `pool.model_rate_filter_global`（过滤 `wbgb:`）阈值才放行），目录与请求闸同源。当前出图模型上游目录不给 credits 牌价，全部挡住；将来上游给某个出图模型发了牌价且 ≤ 阈值时会自动进目录，无需改代码。注意 vendor 的 `/v1/images` 网关层未注册（生产实测 404）——目录放行只解决「可见」，专用出图调用入口仍不存在。

### Combos（别名模型）

面板创建自定义别名 ID（如 `my-flash` → `cline:deepseek-v4.1-flash`）。严格同平台指向；别名出现在 `/v1/models` 供 IDE 直接选择。

### Other（小上游子平台）

不值得独立页面的上游。Other 页可建任意多个子平台：名称、唯一模型前缀（不得与内置前缀冲突）、Base URL。有 key 后从 `{BaseURL}/models` 拉目录（也可手动添加，手动项跨刷新保留），多选下拉控制哪些模型对外暴露；未勾选的模型调用时明确 400。

## 加号（TraeWork / XhxWork / Loomy，2026-11-30 换线 misakano 基线）

- **TraeWork / XhxWork** 两通道：①「网页授权」弹窗——经 afree 代理拉起引擎授权流程，浏览器完成登录后凭据自动入库（JWT + refreshToken 由引擎自动轮换）；②手动粘贴 refreshToken（按 realm 选择 CN/Intl——XhxWork 为 CN 单域无 realm 选择）。新账号默认不参与路由（反代开关需手动打开，账号总闸同关）。
- **Loomy** 三通道：①手机号 + 密码登录；②短信验证码登录（弹窗内输入手机号获取验证码）；③「Import JSON」直接导入账号 JSON（含 loginid/password/session）。session 有效期约 14 天，到期重登。
- 右上角「原版入口」打开各引擎源面板（`/admin/traework/`、`/admin/xhxwork/`、`/admin/loomy/`），引擎级配置（签到计划/池参数/倍率阈值/上游身份）在源面板「配置」区维护，afree 侧配置表单与源面板读写同一份引擎 config.json。
- 出口语义：平台级「走代理池」开关（代理池页 ppTraework/ppXhxwork/ppLoomy）+ 每平台路由开关；引擎出站整体走 afree 动态出口 RoundTripper（代理绑定/走池/DISABLE_DIRECT fail-closed 在 afree 侧解析）。

## 数据目录（持久化结构）

`DATA_DIR`（容器内 `/app/data`）下的持久化按**配置态 / 状态态**二分（2026-11-01 命名铁律：`*-config.json` = 配置，`*-state.json` = 状态）：

| 配置态（`*-config.json`，仅面板操作/凭据轮转才变）                                                       | 内容                                                                                                                    |
| -------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `afree-config.json`                                                                                      | 全局：会话密钥、网关客户端 key、面板请求日志开关、账号选号策略、Combos、模型/平台封禁表、独享平台列表（`exclusivePlatforms`）、出站工具改名（`toolRename`） |
| `proxy-config.json`                                                                                      | 出口代理池 + 出口策略 + 订阅 + 代理隔离段（开关/排除表/绑定上限）——纯代理域，无平台键                                  |
| `cline-config.json`                                                                                      | Cline 全部：账号池（账号凭据、请求头）、走池开关、「仅展示插件免费」开关（「必须流式」结论只活进程内、当场重试，不落盘，2026-12 删除学习表）                            |
| `zen-config.json`                                                                                        | OpenCode zen 全部：key 池与配置、key 代理绑定（`keyBindings`）、走池开关、egress 钉定表（死模型别名/端点结论只活进程内，2026-12 删除落盘）      |
| `other-config.json`                                                                                      | 其余各子平台账号/key 池、启用状态、代理绑定、平台专属开关                                                               |
| `trae-config.json` / `xhx-config.json` / `loomy-config.json`（顶层，命名口径 cline/zen/freepi/wkbd/trae/xhx/loomy）                | misakano 三平台 afree 增量（平台意志文件）：走池开关、反代路由开关表（2026-12-02 L1 迁顶层，启动时自动搬旧子目录文件） |
| `wkbd-config.json`                                                                                       | WorkBuddy afree 增量：出口绑定、账号意志（反代开关/账号总开关/昵称锁）、权重优化定时任务、走池开关                      |
| `freepi-config.json`                                                                                    | FreePI key 池与配置：模型路由白名单 routedModels、权重优化开关/间隔、会话粘性、压缩后换 key、并发/重试（2026-11-20 接入） |
| `traework/config.json` + `auths/`、`xhxwork/config.json` + `auths/`、`loomy/config.json` + `auths/`（各平台子目录） / `workbuddy/config.json` + `workbuddy/auths/` + `workbuddy/model_limits.json` | vendor 子系统自管：misakano 三平台引擎配置与凭据（JWT 自动轮换）、WorkBuddy 部署配置与授权凭据（纯凭据）、模型限流映射策略（预算/命中动作/降级链）     |

| 状态态（`*-state.json`，随请求/后台任务高频变化——外部监测配置变更时忽略这批文件）                        | 内容                                                                                                                    |
| -------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `cline-state.json`                                                                                       | Cline 每账号使用痕迹（状态/最近使用/调用与 token 计数/冷却）+ 轮转游标（2s 合批）                                       |
| `zen-state.json`                                                                                         | zen key 冷却表 + 每 key token 记账 + 会话铸态表 + 每 key 组织 ID 缓存（keyOrg 段）                                      |
| `traework/data/state.json`、`xhxwork/data/state.json`、`loomy/state.json`（各平台子目录）                | misakano 引擎运行态：账号冷却/熔断/禁用、签到与额度（各引擎 vendor 目录结构）                                          |
| `other-state.json`                                                                | 各 key 池的 key 级 token 记账 + 冷却表（other 按子平台分键）                                                            |
| `proxy-state.json`                                                                                       | 代理出口在线率统计（60s 合批，编辑池清零）                                                                              |
| `wkbd-state.json`                                                                                        | WorkBuddy 实测台账（按模型扣费/charge_variants，2026-11-17 迁出 vendor 子目录 usage.json）                              |
| `freepi-state.json`                                                                                     | FreePI key 级 token 记账、冷却、credits 余额与上游 slow_tier 降级惩罚快照、线程粘性绑定（stickySessions；迁移链/锁不落盘） |
| `workbuddy/state.json`、`workbuddy/request-logs/`                                                        | WorkBuddy vendor 运行态/请求日志（vendor 目录结构）                                                                     |

**`config-manifest.json`（配置指纹清单）**：程序自动维护的全部配置态文件 sha256 清单（glob 收集顶层 `*-config.json`，子目录配置显式登记：wb 的 config/auths/model_limits 与 misakano 三平台的 `traework/`、`xhxwork/`、`loomy/` 下 config.json、auths/(子目录显式登记)与顶层意志文件 trae/xhx/loomy-config.json(glob 自动收,2026-12-02 L1 审计纳管)；entries 无变化时连 `updatedAt` 都不更新）。外部监测配置变更只需盯这一个文件——它变了才有配置真的变了。

设计要点：token 记账/冷却/状态等使用痕迹**不进** `*-config.json`——配置文件保持"仅面板操作才变"，外部按 manifest 监测配置零噪声。**平台配置内聚**（2026-11-17 配置重组）：每个平台的凭据、走池开关、出口绑定、平台专属开关都住在自己的一份 `*-config.json` 里（afree 对 vendor 子系统的增量配置用 `trae-config.json` / `wkbd-config.json` 与 vendor 目录分治）；`proxy-config.json` 只剩代理域本体。凭据的代理绑定表（`keyBindings`）跟着凭据池留在各自的平台文件里（键是凭据明文，不重复存放）。冷却是 2026-10-28 起的持久化决策：重启后冷却保留（落 `*-state.json`），避免刚被限流的凭据立即回池。

日志类保持独立：`afree-proxy.log`、`afree-proxy-stream.log`、`requests.jsonl`。

历史迁移（旧点文件合并、痕迹键拆出、`*-state.json` 统一命名）已全部完成并**移除迁移代码**（2026-11-01 死代码清理）：跨版本升级不再自动搬数据——升级前先在旧版「网关设置」导出全量备份，新版导入还原（默认勾选「导入统计数据」；旧版备份的统计段在新语义下同样按层分流）。

## 代理池与选号策略

两个互不相干的调度维度，容易混：

| 维度     | 决定什么                     | 策略入口                                                         | 存放                                        |
| -------- | ---------------------------- | ---------------------------------------------------------------- | ------------------------------------------- |
| 账号选号 | 这次请求用哪个账号 / key     | 面板「账号轮转策略」下拉，或 `POOL_STRATEGY`（env 优先，默认 `round_robin`）；TraeWork 用引擎权重调度 | `data/afree-config.json` 的 `strategy`      |
| 出口选路 | 这次请求从哪条线路 / IP 出去 | 面板「代理池」页的调度策略                                       | `data/proxy-config.json` 的 `proxyStrategy` |

代理池配置（代理列表、出口策略、订阅、各平台走池开关）存在 `data/proxy-config.json`，不寄居在任何平台配置里——代理池是全局能力（8 个平台共用：Cline / FreePI / TraeWork / XhxWork / Loomy / OpenCode / WorkBuddy / Other），不属于 OpenCode zen。出口策略：`round_robin`（默认）/ `random` / `fill`。

WorkBuddy 的账号调度用 vendor 自己的国内/国际分区策略，与 `POOL_STRATEGY` 无关。

## 代理隔离（身份 ↔ 出口绑定）

不开隔离时，每次上游尝试都在整个代理池轮转：同一账号出口 IP 漂移、同一出口轮流出现多个账号——两者都是典型风控红旗。隔离模式（默认开启）改为固定绑定：

- 每个身份（Cline 账号 / zen key / WorkBuddy 账号 / TraeWork 账号 / 各 key 池 key）绑定一主一备代理。请求永远走主，主不可用走备，两者都冷却/被删时该身份整体跳过——**绝不回退其他出口或直连，隔离优先于可用性**。
- 未绑定身份沿用面板每平台的走池开关（缺省 = 走池），空绑定配置行为与旧版完全一致。
- 面板支持单行绑定、一键按行序分配（第 1 行绑直连哨兵、其余按代理池顺序依次绑主槽，多余行保持原绑定）、一键清空；绑定代理被删时行标 ⚠ 并保持跳过直到修复。备用代理开关关闭时备用槽整体退出路由（保留旧值，重开即恢复）。
- **代理在线率**：代理池页显示每个代理的传输层成功率（累计 + 最近 50 次滚动窗口）与平均握手延迟。两个数据源：真实流量的**被动采样**（不产生探活流量）+ 健康表**手动延迟测试**（「代理测试」按钮：每出口对可配置的测速目标发最多 3 次 HTTPS 探测，默认 `www.gstatic.com/generate_204`，与真实请求同一拨号栈；单行「只测这一个出口」同理；样本计入在线率与握手统计，显示层不影响路由与冷却）。五档配色：≥80% 绿、60–80% 蓝、40–60% 粉、20–40% 黄、<20% 红，便于一眼挑出该换的节点。统计落盘在 `proxy-state.json`（60s 合批），编辑池清零。zen key 的出口自动钉定表在 `zen-config.json` 的 `egressBindings` 段（键为 sha256 哈希，不含明文 key；2026-11-27 勘误——随凭据所在平台文件走）。
- **出口手动冷却 / 解禁**（2026-11-02）：健康表行内「冷却」按钮把该出口摘出轮转——**手动冷却无到期时间**，只有点「解禁」才恢复（状态列显示「手动」而非编造的恢复时刻）；「解禁」一键清除该出口的全局 + 平台级冷却与失败计数，用于单次网络抖动误冷却唯一可用出口的场景。自动冷却口径不变：建连失败走全局 2 分钟（2-strike，单次失败不冷却），隧道后流错误走平台级 10 分钟。**手动摘除对所有路径生效**（2026-11-09 修复）：未绑定身份轮转、zen 的 egress 钉定出口与各平台目录同步一并跳过手动冷却出口；池内出口全部被手动冷却时按「无可用出口」拒绝该轮请求（fail-closed，绝不静默改用被摘除的出口、也不静默转直连）。限时冷却遇全池不可用仍保留历史 fail-open 轮转位。

socks5/socks5h 全支持；直连哨兵（主 = direct）可显式声明直连出口。zen 免费额度按出口 IP 计（约 200 请求/5h），把 key 绑到不同出口才是真正解锁多 key 容量的方式。

**未绑定 zen key 的自动钉定（egress，上游 3758eb7）**：zen 免费层按 key 记录出口 IP，一个 key 出现多个 IP 整池会被判可疑。因此未显式绑定的 zen key 在「代理池非空」时自动分配一个稳定出口（一代理一 key，绑定幂等、重启不变，随 zen-config.json 的 `egressBindings` 段落盘且不含明文 key——独立 `.egress-bindings.json` 文件已随 2026-10-27 死代码清理移除）；代理比 key 少时多出的 key 被过滤并报容量错误（加代理，或在 zen 配置关闭 `pinProxyPerKey`），绝不直连或借用别人的出口。**钉定出口同样参与冷却判定**（2026-11-09 修复）：被自动或手动冷却的钉定出口不再承载该 key，该 key 本轮跳过（而不是继续用坏出口）。cline 账号不接此层——账号级绑定走面板的主/备绑定与自动分配。

## 封禁与黑名单

- **封禁平台**（网关设置页）：整平台退出会话路由，三端点 503、`/v1/models` 同步摘除；签到等维护任务不受影响。确认（蓝）+ 复位（黄）双按钮，chip 红色警示。
- **封禁模型**：手动封禁 + 自动封禁（上游按账号类型拒绝的模型在出口命中判据后自动入表），均从 `/v1/models` 移除。
- **无启用凭据闸**：与封禁同闸——任何平台没有任何可路由凭据（含反代开关全关）时请求 503 明确报错，宁拒不路由。

### 入站 IP 黑名单的信任边界（2026-12-06 审计 S17 注明）

WorkBuddy 引擎的入站 IP 黑名单（`security.ip_blacklist`）取客户端 IP 的口径：**TCP 对端是环回/私网地址时采信 `X-Forwarded-For` 首段**，否则用 TCP 对端地址。这意味着：

- **公网直连**（对端是公网地址）：黑名单作用于真实 TCP 对端，不可伪造；
- **经本机/内网反代**：采信反代下发的 XFF，黑名单作用于真实客户端；
- **局域网客户端直连网关**（对端本身就在私网）：客户端可伪造 XFF 头绕过黑名单、或向日志塞入任意 IP。

这是上游 vendor 的既有取舍（防「黑名单被一行 header 绕过」与「反代后黑名单失效」不可兼得）。内网存在不可信设备时，请勿将黑名单当作安全边界——用网关层认证（API_KEY/ADMIN_PASSWORD）控制访问面。

## Troubleshooting（实测经验）

| 症状                                                                 | 实际含义                                                        | 处理                                                    |
| -------------------------------------------------------------------- | --------------------------------------------------------------- | ------------------------------------------------------- |
| `bound proxies unavailable … the credential itself was not verified` | **出口**挂了，不是凭据坏。隔离语义下绑定身份被跳过，绝不改道    | 修/换绑定出口；**别删 key**；到提示的冷却时刻后重测     |
| 单次 Test 失败，几分钟后无任何改动又通过                             | 出口冷却只有 2 分钟，并发探测会把正常出口打成短暂冷却           | 单次失败不下结论，≥2 分钟后重测                         |
| `502` 内嵌上游 4xx 文本                                              | 客户端参数错；上游错误映射 502（上游 429 原样透传，2026-11-09 全平台收口） | 读内嵌的上游 message；注意客户端重试 502 会重耗免费额度 |
| `400 model … is not available on this gateway`（刚还好好的）         | 目录是活的：上游 feed 会修剪下架模型                            | 重读 `/v1/models`；脚本/CI 别写死模型 ID                |
| zen 免费层 `403 FreeTierError` 突增                                  | 上游收紧了格式门（会话/请求 ID/gate 工具）                      | 看日志刷新频率趋势；网关会自动重铸重试                  |

## 开发

```bash
GOALL='./... github.com/misakano7545/workbuddy2api-panel/... github.com/misakano7545/xiaohuanxiong2api-panel/... github.com/misakano7545/loomy2api-panel/... traework2api/...'
go build $GOALL && go vet $GOALL   # workspace 模式 ./... 不穿透 modules/，必须显式列 4 个 vendor module
./afree-proxy -host 127.0.0.1 -port 3457   # 或: go run .
docker compose up -d --build               # 源码构建（PROXY_PORT 换端口；需先在同目录建 .env 提供 API_KEY/ADMIN_PASSWORD，compose 以 ${VAR:?} 强制）
```

CI：push 到 `main` / `zen-harvest` 先跑 `go build` + `go vet` + `go test`（另含 `gofmt` 检查、端点审计、门面审计、vendor 脚本语法检查与主仓 shuffled 测试；vendor 由 `-race` 步骤覆盖），再 Buildx 发布多架构镜像到 GHCR——`main` → `:latest`，`zen-harvest` → `:zencli`，tag `v0.9.0-harvest` → `:26.10.10`；Dockerfile 以 `TARGETARCH` 做 Go 原生交叉编译，无 QEMU、无内嵌 CLI 阶段。

代码结构：

```
├── main.go                  入口、CLI flags、运行检测
├── start.sh                 本机一键启动（默认只绑 127.0.0.1；HOST=0.0.0.0 暴露须设 API_KEY/ADMIN_PASSWORD）
├── internal/
│   ├── app/                 装配根：StartProxy 组装、admin/panel handler、桥接别名（*_bridge.go）
│   ├── gateway/             /v1 网关：三端点、分发登记表、流式模式总闸（真流式/缓冲守卫）、
│   │                        anthropic↔openai 翻译、responses↔chat、combos 别名、坏 tool_call 闸、
│   │                        DSML/XML/textcall 还原、溢出归一、/v1/models 聚合
│   ├── platform/            平台契约（Platform 接口 + Registry）
│   ├── cline/               Cline 平台域：账号池/WorkOS 认证/上游调用/免费模型目录/cline-config
│   ├── zen/                 OpenCode(zen) 平台域：key 池/会话铸造/端点学习/egress 钉定/zen-config
│   ├── traework/            TraeWork 域（misakano traework2api）：引擎装配、twcn:/twgb: 前缀翻译（意志文件 trae-config.json 在顶层）
│   ├── xhxwork/             XhxWork 域（misakano xiaohuanxiong2api）：引擎装配、stxhx: 前缀翻译、xhx-config
│   ├── loomy/               Loomy 域（misakano loomy2api）：引擎装配、loomy: 前缀剥壳、loomy-config
│   ├── workbuddy/           WorkBuddy 域：子系统装配、wbcn:/wbgb: 域、wkbd-config
│   ├── other/               Other 多子平台 key 池协议栈
│   ├── freepi/              FreePI（freepi.ai）免费日额度 key 池：三道闸门自愈（ads/session/concurrent）、credits 余额快照、上游 slow_tier 降级惩罚视同冷却
│   ├── exitpool/            代理域：出口池/隔离绑定/健康/探测（proxy-config/proxy-state）
│   ├── blacklist/           模型黑名单 + 平台封禁（存储与判定）
│   ├── panel/               管理面板：认证、html.go 拼装 + html_head/html_js_*.go 分段共享骨架（I18N 词典在 i18n.go）+ 各平台 panel_nav/panel_tab.html 片段（P5 拆分）、响应原语
│   ├── backup/              配置备份导出/导入
│   ├── reqlog/              请求日志与 per-route 统计
│   ├── gwconfig/            afree 全局配置、env 解析、config-manifest
│   ├── kit/                 跨模块纯工具（数据路径/env/合批落盘/zen ID 铸造/jsonwire/http 解码）
│   ├── catalog/             模型目录统一刷新调度器（7 条线 5min + 启动首刷）
│   ├── exclusive/           独享平台（BACKUP_NODE 备用实例隐藏平台判定）
│   ├── quotasync/           跨实例额度快照同步（QUOTA_SYNC_TOKEN）
│   ├── xconfig/             misakano 平台 afree 意志文件（trae/xhx/loomy-config）读写
│   ├── keypool/             key 池平台统一管理端点（routing/proxy/delete 等五端点归一）
│   ├── inprocpipe/          进程内 HTTP 管道（misakano 跨端点真流式）
│   ├── textcall/            文本工具调用解析共享件
│   └── toolrename/          出站工具改名（面板网关设置项，8 个平台键；zen 在域包出站 body 接线，其余经网关 dispatch 表统一接线）
├── modules/traework2api/    vendored traework2api 引擎（misakano7545/traework2api-panel；
│                            独立 Go module；afree_bridge.go 唯一消费门面；
│                            scripts/vendor_misakano_panels.py 生成，勿手改）
├── modules/xhx2api/         vendored xiaohuanxiong2api 引擎（misakano7545，同上）
├── modules/loomy2api/       vendored loomy2api 引擎（misakano7545，同上）
├── modules/workbuddy2api/   vendor 的 WorkBuddy2API 池/面板/调度器/上游（独立
│                            Go module；afree_bridge.go 是唯一消费门面）
├── .agents/skills/          仓库开发技能（新增平台配方、上游同步流程）
├── Dockerfile               多架构（amd64 原生 + arm64 交叉编译）
└── docker-compose.yml       源码构建，PROXY_PORT 参数化
```

## 致谢

基于 [YuJunZhiXue/Cline-proxy](https://github.com/YuJunZhiXue/Cline-proxy)。感谢 [LINUX DO](https://linux.do) 社区。
