#!/usr/bin/env python3
"""Vendor the three misakano7545 panel-line upstreams into this repository.

2026-11-30 平台基线变更：旧 TraeWork（XCool-603/trae2api vendor 线）随平台
下线移除，改为接入同作者（misakano7545）三条同族面板线：

  - traework2api-panel  → modules/traework2api   （平台键 traework，前缀 twcn:/twgb:）
  - xiaohuanxiong2api-panel → modules/xhx2api    （平台键 xhxwork，前缀 stxhx:）
  - loomy2api-panel     → modules/loomy2api      （平台键 loomy，前缀 loomy:）

三树与 workbuddy2api 同模式：vendor 树是独立 Go module（module 路径与上游
一致，import 零改写），落点 modules/<name>/internal/；Go internal 可见性规则
禁止主 module 直接 import vendor 的 internal/*——唯一消费面是各树根门面
modules/<name>/afree_bridge.go（本脚本 EXTRA_ROOT_PRESERVE，afree 自有文件）。

afree 本地化注入（REWRITES，全部幂等、锚点计数强校验）：
  1. panel app.js fetch 基址改写（/panel/api/ → api/，wb 同款——面板挂在
     /admin/<x>/ 下经路径重写转发）。
  2. upstream 出站收口：HTTP/StreamHTTP/BalanceCli 等公开字段在装配时由宿主
     整体替换为 afree 解析的出口客户端（不需要逐调用点改写——三上游的出站
     已收敛在 Client 结构体的 http.Client 字段上，字段级接管即可）。只有
     traework2api 的 discoveryCli 是私有字段且自行 new，需要一行 REWRITE
     把它也交给宿主钩子。
  3. server auth：APIKey 字段装配时恒置空（门禁归 afree 网关），无 REWRITE。

历史口径：本脚本首版（2026-11-30）直接从上游克隆重建，尚无三方合并基线
（sync 流程待首次上游同步时随 sync 脚本一并建立）。
"""

from pathlib import Path
import re
import shutil
import sys

# 上游工作树（misakano 检出，git clone 到 D:\下载\Github\<repo>-misakano）。
SOURCES = {
    "traework2api": Path(r"D:\下载\Github\traework2api-panel-misakano"),
    "xhx2api": Path(r"D:\下载\Github\xiaohuanxiong2api-panel-misakano"),
    "loomy2api": Path(r"D:\下载\Github\loomy2api-panel-misakano"),
}
TARGET_ROOT = Path(r"D:\下载\Github\afree-proxy")

# 各树要 vendor 的 internal 子包（全量；这些上游包数量少、无 afree 不需要的包）。
PACKAGES = (
    "auth",
    "billing",
    "deviceproof",
    "egresslimit",
    "httpauth",
    "keyquota",
    "panel",
    "pool",
    "profile",
    "prompt",
    "reqlog",
    "safefile",
    "scheduler",
    "server",
    "session",
    "upstream",
    "usage",
    # loomy 独有（traework/xhx 无此包，拷贝时缺席自动跳过）：
    "account",
    "bridge",
    "config",
)

ASSET_SUFFIXES = (".go", ".md", ".json", ".html", ".js", ".css", ".txt", ".mjs")

# afree 自有文件（vendor 树根层，上游没有；re-vendor 从活树保留）。
EXTRA_ROOT_PRESERVE = ("afree_bridge.go",)

# 活树整文件保留（internal/ 下相对路径）：这些文件含上游尚未合并的本地修复或
# PR，重放脚本无法从上游原文重建，必须在整树重建后按活树字节写回。
#   - egresslimit/*：2026-12-12 审计的 FIFO 公平性/分桶/观测修复（上游未合并）。
#   - panel/login.go、ops.go、login_identity_test.go：上游 PR #33+#37 已于
#     cb6c628 正式合入上游（2026-12-16 同步），已从本表移除，改走正常 vendor
#     流程（整树拷贝上游正式版：login.go 仅注释不同、ops.go 上游正式版、
#     login_identity_test.go 上游版多 LegalSoloDeviceID 断言）。
LIVE_PRESERVE = {
    # xhx magpie 逻辑信号（2026-12-27）：afree 自有文件，整文件保留。
    "xhx2api": (
        "upstream/afree_magpie_logic.go",
        "upstream/afree_magpie_logic_test.go",
        # dsh 副线吸纳（2026-12-30）：200109 分类/IAM 确认/每日积分
        # 触发信号与 pool 冷却落点，afree 自有文件整文件保留；
        # qrlogin 上游版是已失效旧形态（承载页 404+僵尸轮询端点），
        # IAM 票据版整文件保留，re-vendor 不得覆盖回旧版。
        "upstream/afree_dsh_logic.go",
        "upstream/afree_dsh_logic_test.go",
        "upstream/qrlogin.go",
        "upstream/qrlogin_test.go",
        "pool/afree_dsh_logic.go",
    ),
    "traework2api": (
        "egresslimit/egress.go",
        "egresslimit/egress_test.go",
        # afree 自有文件：出口 wire 桥接与 billing 传输注入（2026-12-20 审计续修）。
        "upstream/afree_wire.go",
        "billing/afree_egress.go",
        "billing/afree_egress_test.go",
        # U002 规模门映射（2026-12-30）：afree 自有文件，整文件保留；
        # handler 接线锚点由 apply_traework_u002_context 重放。
        "server/afree_u002_context.go",
        "server/afree_u002_context_test.go",
    ),
}

# panel app.js fetch 基址改写（wb 同款）：上游面板挂在自身 /panel/ 前缀下，
# afree 挂到 /admin/<x>/ 经路径重写转发，前端改相对路径。
PANEL_FETCH_REWRITE = ("fetch('/panel/api/", "fetch('api/")

# 2026-12-11 上游把 fetch 收进 api.js、app.js 改为显式 basePath 选项后，上面的
# fetch 锚点不再出现 → 注入静默失效，/admin/traework/ 下所有请求打到根路径
# /panel/api/*（afree 无此路由）→ 原版入口整页无数据。补 basePath 改写，并在
# 改写后断言无残留的绝对 /panel/api/（锚点再次漂移时 fail-closed，不做静默坏产物）。
PANEL_BASE_PATH_ANCHOR = "basePath: '/panel/api/',"
PANEL_BASE_PATH_REWRITE = "basePath: 'api/',"
PANEL_DEFAULT_BASE_ANCHOR = "var DEFAULT_BASE_PATH = '/panel/api/';"
PANEL_DEFAULT_BASE_REWRITE = "var DEFAULT_BASE_PATH = 'api/';"
_PANEL_ABS_API_RE = re.compile(r"(?:basePath\s*:\s*|fetch\()\s*['\"]/panel/api/")


def _replace_anchor_at_most_once(text: str, old: str, new: str, where: str) -> tuple[str, int]:
    """按锚点替换至多一次，返回 (新文本, 命中数)。

    命中 >1 = 上游出现歧义形态（不敢猜哪一处），直接失败；命中 0 = 上游已无
    该形态（可能又换了写法），由调用方的形态后置断言判定，绝不静默跳过。
    """
    count = text.count(old)
    if count > 1:
        raise RuntimeError(f"{where}: anchor appears {count} times (want <=1): {old[:80]!r}")
    return text.replace(old, new, 1), count

# xhx2api 扫码登录：服务端返回 /panel/api/login/qr.png 绝对路径，前端 fetch 时
# 会打到 afree 根路径 404（面板实际挂在 /admin/xhxwork/ 下）。改成相对页面的
# 「api/...」——独立部署与 afree 挂载都成立。
XHX_QR_FETCH_ANCHOR = "const kr = await fetch(d.png, {"
XHX_QR_FETCH_REWRITE = ("// 服务端返回的是挂在 /panel 前缀下的绝对路径；afree 把本面板挂在\n    // /admin/xhxwork/ 下，绝对路径会 404。改成相对页面的「api/...」——\n    // 独立部署（页面在 /panel/）与 afree 挂载（页面在 /admin/xhxwork/）都成立。\n    const kr = await fetch(d.png.replace(/^\\/panel\\//, ''), {")

# xhx2api per-账号出口绑定钩子(2026-12-02 L2b):struct 字段 + ChatStream 分支 +
# errNoUsableEgress。锚点计数强校验,活树已注入时幂等跳过。
XHX_PROXYFOR_STRUCT_ANCHOR = "\tStreamHTTP *http.Client\n"
XHX_PROXYFOR_STRUCT_REWRITE = "\tStreamHTTP *http.Client\n\n\t// ProxyFor \u6309\u8d26\u53f7\u89e3\u6790\u51fa\u7ad9 RoundTripper(afree \u6ce8\u5165,2026-12-02 L2b \u7ed1\u5b9a):\n\t//   ok=false \u2192 fail-closed;tr!=nil \u2192 \u8d70\u5bbf\u4e3b RT(\u7ed1\u5b9a\u51fa\u53e3/\u76f4\u8fde\u54e8\u5175);\n\t//   tr==nil \u2192 \u56de\u843d\u5171\u4eab client(afree \u52a8\u6001\u51fa\u53e3,\u5e73\u53f0\u7ea7\u8d70\u6c60)\u3002nil=\u4e0a\u6e38\u539f\u6837\u3002\n\tProxyFor func(a *auth.Auth) (tr http.RoundTripper, ok bool)\n"
XHX_PROXYFOR_ERRVAR_ANCHOR = "func (c *Client) ChatStream(a *auth.Auth, body []byte, turnTitle string) (io.ReadCloser, int, []byte, error) {"
XHX_PROXYFOR_ERRVAR_REWRITE = "// errNoUsableEgress \u8d26\u53f7\u7ed1\u5b9a\u51fa\u53e3\u5168\u4e0d\u53ef\u7528(fail-closed,\u4e0d\u56de\u9000\u76f4\u8fde/\u6c60)\u3002\nvar errNoUsableEgress = errors.New(\"xhx upstream: no usable egress proxy for account (fail-closed)\")\n\nfunc (c *Client) ChatStream(a *auth.Auth, body []byte, turnTitle string) (io.ReadCloser, int, []byte, error) {"
XHX_PROXYFOR_CHAT_ANCHOR = "\tc.timeoutMu.RLock()\n\tresp, err := c.streamClient().Do(req)\n\tc.timeoutMu.RUnlock()\n\tif err != nil {\n\t\treturn nil, 502, nil, &Error{Kind: ErrServer, Status: 502, Msg: \"\u65e0\u6cd5\u8fde\u63a5\u5c0f\u6d63\u718a\uff0c\u8bf7\u68c0\u67e5\u7f51\u7edc\u6216\u4ee3\u7406\u8bbe\u7f6e\"}\n\t}\n"
XHX_PROXYFOR_CHAT_REWRITE = "\tc.timeoutMu.RLock()\n\tsc := c.streamClient()\n\tc.timeoutMu.RUnlock()\n\tvar resp *http.Response\n\tif c.ProxyFor != nil {\n\t\t// \u8d26\u53f7\u9489\u5b9a\u51fa\u53e3(afree L2b):tr=nil=\u672a\u7ed1\u5b9a/\u76f4\u8fde \u2192 \u56de\u843d\u5171\u4eab client(\u5e73\u53f0\u7ea7);\n\t\t// tr!=nil \u2192 \u7ed1\u5b9a\u51fa\u53e3 RT;ok=false \u2192 fail-closed\u3002\n\t\ttr, ok := c.ProxyFor(a)\n\t\tif !ok {\n\t\t\treturn nil, 502, nil, &Error{Kind: ErrServer, Status: 502, Msg: errNoUsableEgress.Error()}\n\t\t}\n\t\tif tr == nil {\n\t\t\tresp, err = sc.Do(req)\n\t\t} else {\n\t\t\tresp, err = (&http.Client{Transport: tr, Timeout: 0}).Do(req)\n\t\t}\n\t} else {\n\t\tresp, err = sc.Do(req)\n\t}\n\tif err != nil {\n\t\treturn nil, 502, nil, &Error{Kind: ErrServer, Status: 502, Msg: \"\u65e0\u6cd5\u8fde\u63a5\u5c0f\u6d63\u718a\uff0c\u8bf7\u68c0\u67e5\u7f51\u7edc\u6216\u4ee3\u7406\u8bbe\u7f6e\"}\n\t}\n"

# loomy2api per-账号出口绑定钩子(2026-12-02 L2c):server 新文件 + handler 分支 +
# upstream Do 分支(ctx 载体)。两个 afree_egress.go 由脚本整体写出(取活树文本)。
LOOMY_SERVER_FILE = "server/afree_egress.go"
LOOMY_SERVER_FILE_CONTENT = "package server\n\n// afree_egress.go \u2014\u2014 per-\u8d26\u53f7\u51fa\u53e3\u7ed1\u5b9a\u94a9\u5b50(afree \u6ce8\u5165,2026-12-02 L2c;\u7531\n// scripts/vendor_misakano_panels.py \u751f\u6210,re-vendor \u540e\u7531 LOOMY_EGRESS \u6587\u4ef6\u6bb5\u91cd\u5efa)\u3002\n// \u5bbf\u4e3b\u5b9e\u73b0 LoomyEgressRTHook(name) \u2192 (RoundTripper, ok):\n//   ok=false           \u2192 fail-closed(\u7ed1\u5b9a\u51fa\u53e3\u5168\u4e0d\u53ef\u7528,\u8be5\u8d26\u53f7\u672c\u6b21\u8bf7\u6c42\u5931\u8d25);\n//   tr!=nil            \u2192 \u8d70\u5bbf\u4e3b RT(\u7ed1\u5b9a\u51fa\u53e3/\u76f4\u8fde\u54e8\u5175);\n//   tr==nil            \u2192 \u56de\u843d vendor \u5171\u4eab client(afree \u52a8\u6001\u51fa\u53e3,\u5e73\u53f0\u7ea7\u8d70\u6c60)\u3002\n// nil \u94a9\u5b50 = \u4e0a\u6e38\u539f\u6837\u884c\u4e3a\u3002\n\nimport (\n\t\"context\"\n\t\"net/http\"\n\n\t\"github.com/misakano7545/loomy2api-panel/internal/upstream\"\n)\n\n// WithEgressRT \u628a\u672c\u6b21\u51fa\u7ad9\u4f7f\u7528\u7684 RoundTripper \u6302\u8fdb ctx(upstream.Do \u6d88\u8d39)\u3002\n//\n// \u5fc5\u987b\u590d\u7528 upstream \u5305\u7684 ctx key\uff1a\u4e24\u4e2a\u5305\u5404\u81ea\u5b9a\u4e49\u79c1\u6709 struct{} key \u65f6\u7c7b\u578b\u4e0d\u540c\uff0c\n// upstream.Do \u7684\u53d6\u503c\u6052 miss\uff0cper-\u8d26\u53f7\u51fa\u53e3\u7ed1\u5b9a\u4f1a\u9759\u9ed8\u5931\u6548\u3001\u5168\u90e8\u56de\u843d\u5e73\u53f0\u7ea7\u8d70\u6c60\n// \uff082026-12-04 \u751f\u4ea7\u5b9e\u6d4b\uff1a\u7ed1\u5b9a direct \u4e0e\u7ed1\u5b9a\u4ee3\u7406\u7684\u8d26\u53f7\u8868\u73b0\u5b8c\u5168\u4e00\u81f4\uff0c\u7ed1\u5b9a\u8868\u5f62\u540c\u865a\u8bbe\uff09\u3002\nfunc WithEgressRT(ctx context.Context, tr http.RoundTripper) context.Context {\n\treturn upstream.WithEgressRT(ctx, tr)\n}\n\n// EgressRTHook \u5bbf\u4e3b\u6ce8\u5165\u7684\u6309\u8d26\u53f7\u51fa\u53e3\u89e3\u6790\u94a9\u5b50(nil = \u4e0a\u6e38\u539f\u6837)\u3002\nvar EgressRTHook func(accountName string) (tr http.RoundTripper, ok bool)\n"
LOOMY_HANDLER_ANCHOR = "\t\ttried = append(tried, acc.Name)\n\t\tstarted := time.Now()\n\n\t\tresp, err := h.Upstream.Do(ctx, http.MethodPost, \"chat/completions\", acc.Session, upReq, extra)\n"
LOOMY_HANDLER_REWRITE = "\t\ttried = append(tried, acc.Name)\n\t\tstarted := time.Now()\n\n\t\t// per-\u8d26\u53f7\u51fa\u53e3\u7ed1\u5b9a(afree L2c):\u94a9\u5b50\u6309\u8d26\u53f7\u540d\u89e3\u6790 RT \u5e76\u6302\u8fdb ctx;\n\t\t// fail-closed \u65f6\u8be5\u8d26\u53f7\u672c\u6b21\u8bf7\u6c42\u5931\u8d25,\u4e0d\u56de\u9000\u5176\u4ed6\u51fa\u53e3/\u76f4\u8fde\u3002\n\t\tdoCtx := ctx\n\t\tif EgressRTHook != nil {\n\t\t\ttr, ok := EgressRTHook(acc.Name)\n\t\t\tif !ok {\n\t\t\t\th.Pool.Release(acc)\n\t\t\t\th.Pool.ReportFailure(acc, 0, \"no usable egress proxy (fail-closed)\", skey, model)\n\t\t\t\tlastErr = fmt.Errorf(\"no usable egress proxy for account %s (fail-closed)\", acc.Name)\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\t\t// attempt \u5185\u5c40\u90e8 ctx(2026-12-06 \u5ba1\u8ba1 M1):\u8de8\u8fed\u4ee3\u590d\u7528\u4f1a\u628a\u4e0a\u4e00\u8d26\u53f7\n\t\t\t\t// \u7684\u7ed1\u5b9a RT \u5e26\u7ed9\u672a\u7ed1\u5b9a\u7684\u4e0b\u4e00\u8d26\u53f7(\u51fa\u53e3\u8d8a\u6743\u590d\u7528)\u3002\n\t\t\tif tr != nil {\n\t\t\t\tdoCtx = WithEgressRT(doCtx, tr)\n\t\t\t}\n\t\t}\n\n\t\tresp, err := h.Upstream.Do(doCtx, http.MethodPost, \"chat/completions\", acc.Session, upReq, extra)\n"
LOOMY_UP_ANCHOR = "\treq.Header = c.Headers(session, extra)\n\n\tresp, err := c.HTTP.Do(req)\n"
LOOMY_UP_REWRITE = "\treq.Header = c.Headers(session, extra)\n\n\t// per-\u8d26\u53f7\u51fa\u53e3\u7ed1\u5b9a(afree L2c):ctx \u643a\u5e26\u5bbf\u4e3b RT(server \u5c42 EgressRTHook \u89e3\u6790)\n\t// \u65f6\u8d70\u9489\u5b9a client;\u5426\u5219\u56de\u843d\u5171\u4eab client(afree \u52a8\u6001\u51fa\u53e3,\u5e73\u53f0\u7ea7\u8d70\u6c60)\u3002\n\tif tr := egressRTFromContext(ctx); tr != nil {\n\t\tresp, err := (&http.Client{Transport: tr}).Do(req)\n\t\treturn wrapResponse(resp, err)\n\t}\n\n\tresp, err := c.HTTP.Do(req)\n"
LOOMY_UPSTREAM_HELPER = "package upstream\n\n// afree_egress.go \u2014\u2014 per-\u8d26\u53f7\u51fa\u53e3 RT \u7684 ctx \u8f7d\u4f53(afree \u6ce8\u5165,2026-12-02 L2c;\n// scripts/vendor_misakano_panels.py \u751f\u6210)\u3002server \u5c42\u7ecf WithEgressRT \u6302\u8f7d,\n// Do \u6536\u655b\u70b9\u6d88\u8d39;\u672a\u6302\u8f7d\u65f6\u56de\u843d\u5171\u4eab client(afree \u52a8\u6001\u51fa\u53e3,\u5e73\u53f0\u7ea7\u8d70\u6c60)\u3002\n\nimport (\n\t\"context\"\n\t\"net/http\"\n)\n\ntype egressRTKey struct{}\n\n// WithEgressRT \u628a\u672c\u6b21\u51fa\u7ad9\u4f7f\u7528\u7684 RoundTripper \u6302\u8fdb ctx\u3002\nfunc WithEgressRT(ctx context.Context, tr http.RoundTripper) context.Context {\n\treturn context.WithValue(ctx, egressRTKey{}, tr)\n}\n\nfunc egressRTFromContext(ctx context.Context) http.RoundTripper {\n\tif ctx == nil {\n\t\treturn nil\n\t}\n\ttr, _ := ctx.Value(egressRTKey{}).(http.RoundTripper)\n\treturn tr\n}\n\n// wrapResponse \u7edf\u4e00\u9519\u8bef\u900f\u4f20\u5f62\u6001(Do \u5206\u652f\u5171\u7528)\u3002\nfunc wrapResponse(resp *http.Response, err error) (*Response, error) {\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\treturn &Response{Status: resp.StatusCode, Header: resp.Header, Body: resp.Body}, nil\n}\n"


# traework2api per-账号出口绑定钩子(2026-12-02 L2):Client struct 注入 ProxyFor
# 字段 + ChatStream 出站分支 + errNoUsableEgress 变量。锚点计数强校验;活树已注入
# 时文本不含原锚点,幂等跳过。锚点文本为显式转义序列(反斜杠 t / 反斜杠 n)。
TRAE_PROXYFOR_STRUCT_ANCHOR = "\tStreamHTTP *http.Client\n"
TRAE_PROXYFOR_STRUCT_REWRITE = (
    "\tStreamHTTP *http.Client\n"
    "\n"
    "\t// ProxyFor \u6309\u8d26\u53f7\u89e3\u6790\u51fa\u7ad9 RoundTripper(afree \u6ce8\u5165,2026-12-02 L2 \u7ed1\u5b9a):\n"
    "\t//   ok=false           \u2192 fail-closed,\u8bf7\u6c42\u76f4\u63a5\u5931\u8d25(\u7ed1\u5b9a\u51fa\u53e3\u5168\u4e0d\u53ef\u7528);\n"
    "\t//   ok=true && tr!=nil \u2192 \u8d70\u5bbf\u4e3b\u8fd4\u56de\u7684 RT(\u7ed1\u5b9a\u51fa\u53e3/\u76f4\u8fde\u54e8\u5175);\n"
    "\t//   ok=true && tr==nil \u2192 \u76f4\u8fde/\u672a\u7ed1\u5b9a,\u56de\u843d HTTP/StreamHTTP \u5171\u4eab client\n"
    "\t//                        (afree \u6302\u7684\u52a8\u6001\u51fa\u53e3 RoundTripper,\u5e73\u53f0\u7ea7\u8d70\u6c60)\u3002\n"
    "\t// nil = \u4e0a\u6e38\u539f\u6837\u884c\u4e3a(\u5168\u90e8\u56de\u843d\u5171\u4eab client)\u3002\n"
    "\tProxyFor func(a *auth.Auth) (tr http.RoundTripper, ok bool)\n"
)
TRAE_PROXYFOR_CHAT_ANCHOR = (
    "\tc.timeoutMu.RLock()\n"
    "\thc := c.HTTP\n"
    "\tif c.StreamHTTP != nil {\n"
    "\t\thc = c.StreamHTTP\n"
    "\t}\n"
    "\tidle := c.idleTimeout\n"
    "\tresp, err := hc.Do(req)\n"
    "\tc.timeoutMu.RUnlock()\n"
)
TRAE_PROXYFOR_CHAT_REWRITE = "\tc.timeoutMu.RLock()\n\thc := c.HTTP\n\tif c.StreamHTTP != nil {\n\t\thc = c.StreamHTTP\n\t}\n\tidle := c.idleTimeout\n\tc.timeoutMu.RUnlock()\n\tvar resp *http.Response\n\tif c.ProxyFor != nil {\n\t\t// \u8d26\u53f7\u9489\u5b9a\u51fa\u53e3(afree L2):tr=nil=\u672a\u7ed1\u5b9a/\u76f4\u8fde \u2192 \u56de\u843d\u5171\u4eab client(\u5e73\u53f0\u7ea7);\n\t\t// tr!=nil \u2192 \u7ed1\u5b9a\u51fa\u53e3 RT;ok=false \u2192 fail-closed\u3002\u9489\u5b9a client \u4e0d\u5403\n\t\t// timeoutMu \u7ba1\u7684\u8d85\u65f6(SSE Timeout=0,\u7a7a\u95f2\u7531\u8c03\u7528\u65b9 idleTimeoutReader \u515c\u5e95)\u3002\n\t\ttr, ok := c.ProxyFor(a)\n\t\tif !ok {\n\t\t\tlog.Printf(\"chat_stream uid=%s: %v\", a.UID, errNoUsableEgress)\n\t\t\tcancel()\n\t\t\treturn nil, 0, nil, errNoUsableEgress\n\t\t}\n\t\tif tr == nil {\n\t\t\tresp, err = hc.Do(req)\n\t\t} else {\n\t\t\tresp, err = (&http.Client{Transport: tr, Timeout: 0}).Do(req)\n\t\t}\n\t} else {\n\t\tc.timeoutMu.RLock()\n\t\tresp, err = hc.Do(req)\n\t\tc.timeoutMu.RUnlock()\n\t}\n"
TRAE_PROXYFOR_ERRVAR_ANCHOR = "func (c *Client) ChatStream(a *auth.Auth, body []byte) (rc io.ReadCloser, status int, respBody []byte, err error) {"
TRAE_PROXYFOR_ERRVAR_REWRITE = "// errNoUsableEgress \u8d26\u53f7\u7ed1\u5b9a\u51fa\u53e3\u5168\u4e0d\u53ef\u7528(fail-closed,\u4e0d\u56de\u9000\u76f4\u8fde/\u6c60)\u3002\nvar errNoUsableEgress = errors.New(\"traework upstream: no usable egress proxy for account (fail-closed)\")\n\nfunc (c *Client) ChatStream(a *auth.Auth, body []byte) (rc io.ReadCloser, status int, respBody []byte, err error) {"


def apply_traework_proxyfor(pkg: Path) -> None:
    """ProxyFor 绑定钩子注入(2026-12-02 L2)。幂等:活树已注入时不再含原锚点。"""
    cl = pkg / "upstream" / "client.go"
    text = cl.read_text(encoding="utf-8")
    # 组不变式（2026-12-11 审计 V3）：标记在场不等于整组就位——三段改写形态
    # 任一缺失、或原锚点残留，即视为半补丁并失败，绝不单探针静默放行。
    if "ProxyFor func(a *auth.Auth)" in text:
        group = (TRAE_PROXYFOR_STRUCT_REWRITE, TRAE_PROXYFOR_CHAT_REWRITE,
                 TRAE_PROXYFOR_ERRVAR_REWRITE)
        anchors = (TRAE_PROXYFOR_STRUCT_ANCHOR, TRAE_PROXYFOR_CHAT_ANCHOR,
                   TRAE_PROXYFOR_ERRVAR_ANCHOR)
        if any(text.count(r) != 1 for r in group) or any(text.count(a) != 0 for a in anchors):
            raise RuntimeError("traework client.go ProxyFor half-patched (group invariant violated)")
        return
    if (text.count(TRAE_PROXYFOR_STRUCT_ANCHOR) != 1
            or text.count(TRAE_PROXYFOR_CHAT_ANCHOR) != 1
            or text.count(TRAE_PROXYFOR_ERRVAR_ANCHOR) != 1):
        raise RuntimeError("traework client.go ProxyFor anchors not unique")
    text = text.replace(TRAE_PROXYFOR_STRUCT_ANCHOR, TRAE_PROXYFOR_STRUCT_REWRITE, 1)
    text = text.replace(TRAE_PROXYFOR_CHAT_ANCHOR, TRAE_PROXYFOR_CHAT_REWRITE, 1)
    text = text.replace(TRAE_PROXYFOR_ERRVAR_ANCHOR, TRAE_PROXYFOR_ERRVAR_REWRITE, 1)
    cl.write_text(text, encoding="utf-8", newline=chr(10))

def apply_xhx_proxyfor(pkg: Path) -> None:
    """xhx ProxyFor 绑定钩子注入(2026-12-02 L2b)。幂等:活树已注入时跳过。"""
    cl = pkg / "upstream" / "client.go"
    text = cl.read_text(encoding="utf-8")
    if "ProxyFor func(a *auth.Auth)" in text:
        return
    if (text.count(XHX_PROXYFOR_STRUCT_ANCHOR) != 1
            or text.count(XHX_PROXYFOR_CHAT_ANCHOR) != 1
            or text.count(XHX_PROXYFOR_ERRVAR_ANCHOR) != 1):
        raise RuntimeError("xhx client.go ProxyFor anchors not unique")
    text = text.replace(XHX_PROXYFOR_STRUCT_ANCHOR, XHX_PROXYFOR_STRUCT_REWRITE, 1)
    text = text.replace(XHX_PROXYFOR_CHAT_ANCHOR, XHX_PROXYFOR_CHAT_REWRITE, 1)
    text = text.replace(XHX_PROXYFOR_ERRVAR_ANCHOR, XHX_PROXYFOR_ERRVAR_REWRITE, 1)
    cl.write_text(text, encoding="utf-8", newline=chr(10))


def apply_loomy_egress(pkg: Path) -> None:
    """loomy 出口绑定注入(2026-12-02 L2c):server 新文件 + handler/upstream 分支。
    幂等:活树已注入时跳过。"""
    srv = pkg / "server"
    handler = srv / "handler.go"
    htext = handler.read_text(encoding="utf-8")
    if "EgressRTHook" in htext:
        return
    (srv / Path(LOOMY_SERVER_FILE).name).write_text(LOOMY_SERVER_FILE_CONTENT, encoding="utf-8", newline=chr(10))
    if htext.count(LOOMY_HANDLER_ANCHOR) != 1:
        raise RuntimeError("loomy handler.go egress anchor not unique")
    htext = htext.replace(LOOMY_HANDLER_ANCHOR, LOOMY_HANDLER_REWRITE, 1)
    handler.write_text(htext, encoding="utf-8", newline=chr(10))
    up = pkg / "upstream" / "client.go"
    utext = up.read_text(encoding="utf-8")
    if utext.count(LOOMY_UP_ANCHOR) != 1:
        raise RuntimeError("loomy upstream client.go egress anchor not unique")
    utext = utext.replace(LOOMY_UP_ANCHOR, LOOMY_UP_REWRITE, 1)
    (pkg / "upstream" / "afree_egress.go").write_text(LOOMY_UPSTREAM_HELPER, encoding="utf-8", newline=chr(10))
    up.write_text(utext, encoding="utf-8", newline=chr(10))



# ---- loomy2api 目录强制刷新带错误返回（2026-12-04）----
# ModelCache.Get 只回兜底表、错误只写日志；afree 目录 refresher 需要
# 知道这一轮是否成功，故另开一个显式返回 error 的强制刷新文件（整文件写出，
# re-vendor 由本常量重建，与 LOOMY_SERVER_FILE 同机制）。
LOOMY_MODELS_REFRESH_FILE = "server/afree_models_refresh.go"
LOOMY_MODELS_REFRESH_FILE_CONTENT = 'package server\n\n// afree_models_refresh.go —— 带错误返回的目录强制刷新（afree 注入，2026-12-04；\n// 由 scripts/vendor_misakano_panels.py 生成，re-vendor 重建）。\n//\n// 为什么需要它：ModelCache.Get 的契约是「拿不到就回退兜底表」，错误只写进\n// 日志、不向调用方暴露。afree 的目录 refresher 需要知道这一轮到底成功与否\n// （否则上游 401/超时时 refresher 记不出任何失败），所以另开一个显式返回\n// error 的强制刷新入口，不改动 Get 的既有语义。\n\nimport (\n\t"context"\n\t"errors"\n\t"time"\n\n\t"github.com/misakano7545/loomy2api-panel/internal/config"\n)\n\n// RefreshNow 强制重拉上游目录并返回错误（空目录也算失败）。\n//\n// 与 Get 的区别：不吃 TTL、不回退兜底表、不静默吞错。成功时与 Get 一样\n// 写回缓存；失败时只置失败时间戳，保留上一次的缓存内容。\nfunc (m *ModelCache) RefreshNow(ctx context.Context, session string) ([]config.Model, error) {\n\tif session == "" {\n\t\treturn nil, errors.New("没有可用登录态，无法拉取模型目录")\n\t}\n\t// 与 Get 共用 fetchMu 单飞上游刷新，但网络期间仍不持有 mu（读路径不阻塞）。\n\tm.fetchMu.Lock()\n\tdefer m.fetchMu.Unlock()\n\tlist, err := m.up.Models(ctx, session)\n\tif err != nil {\n\t\tm.mu.Lock()\n\t\tm.failed = time.Now()\n\t\tm.mu.Unlock()\n\t\treturn nil, err\n\t}\n\tif len(list) == 0 {\n\t\tm.mu.Lock()\n\t\tm.failed = time.Now()\n\t\tm.mu.Unlock()\n\t\treturn nil, errors.New("上游返回空模型目录")\n\t}\n\tm.mu.Lock()\n\tm.models = list\n\tm.fetched = time.Now()\n\tm.failed = time.Time{}\n\tm.mu.Unlock()\n\treturn list, nil\n}\n'

# ---- traework2api 目录自动刷新（2026-12-03）----
# 成功 TTL 1h→10min（对齐 WorkBuddy），并暴露强制刷新方法供 afree 5 分钟协程调用。
TRAE_MODELS_TTL_ANCHOR = "dynamicModelsTTL        = time.Hour"
TRAE_MODELS_TTL_REWRITE = "dynamicModelsTTL        = 10 * time.Minute"
# 注释与常量同步改写：只改常量会让 re-vendor 后的注释仍写 1h，误导后来者。
TRAE_MODELS_TTL_COMMENT_ANCHOR = "// dynamicModelsCache 动态模型缓存（成功 1h / 失败负缓存 5min）。"
TRAE_MODELS_TTL_COMMENT_REWRITE = (
    "// dynamicModelsCache 动态模型缓存（成功 10min / 失败负缓存 5min）。\n"
    "// 10min 与 WorkBuddy 同口径：此前 1h 让面板与 /v1/models 最多滞后一小时。"
)
TRAE_MODELS_METHOD_ANCHOR = (
    "// Models 复用 /v1/models 的动态缓存与静态回退。\n"
    "func (h *Handler) Models() []map[string]any { return h.modelList() }\n"
)
TRAE_MODELS_METHOD_REWRITE = TRAE_MODELS_METHOD_ANCHOR + (
    "\n// RefreshModels 强制目录缓存过期并立即重拉（afree 后台刷新用）。\n"
    "func (h *Handler) RefreshModels() []map[string]any {\n"
    "\tdynamicModelsCache.Lock()\n"
    "\tdynamicModelsCache.fetched = time.Time{}\n"
    "\tdynamicModelsCache.lastFail = time.Time{}\n"
    "\tdynamicModelsCache.Unlock()\n"
    "\treturn h.modelList()\n"
    "}\n"
)

def apply_loomy_models_refresh(pkg: Path) -> None:
    """loomy 目录强制刷新文件写出（2026-12-04）。幂等：内容恒定，重复写同值。"""
    srv = pkg / "server"
    srv.mkdir(parents=True, exist_ok=True)
    (srv / Path(LOOMY_MODELS_REFRESH_FILE).name).write_text(
        LOOMY_MODELS_REFRESH_FILE_CONTENT, encoding="utf-8", newline=chr(10))


LOOMY_MODELS_CACHE_BLOCK = r'''// ModelCache 模型目录缓存（1h，失败 5min 负缓存）。
type ModelCache struct {
	up      *upstream.Client
	mu      sync.RWMutex
	fetchMu sync.Mutex // 串行化上游拉取，不阻塞缓存读取
	models  []config.Model
	fetched time.Time
	failed  time.Time
}

// NewModelCache 构造缓存。
func NewModelCache(up *upstream.Client) *ModelCache {
	return &ModelCache{up: up}
}

// Get 取模型目录（优先缓存，其次上游，最后兜底表）。
//
// 2026-12-20 审计续修：网络 I/O 不再持 mu（原实现持锁跨 m.up.Models，慢上游
// 会阻塞所有 /v1/models 读）；fetchMu 单飞上游刷新，mu 只保护短临界区快照。
func (m *ModelCache) Get(ctx context.Context, session string) []config.Model {
	models, fetched, failed := m.snapshot()
	if len(models) > 0 && time.Since(fetched) < time.Hour {
		return models
	}
	if !failed.IsZero() && time.Since(failed) < 5*time.Minute {
		return fallbackOr(models)
	}
	if session == "" {
		return fallbackOr(models)
	}

	m.fetchMu.Lock()
	defer m.fetchMu.Unlock()
	// 等锁期间可能已有别的请求刷新完成：再判一次，避免重复打上游。
	models, fetched, failed = m.snapshot()
	if len(models) > 0 && time.Since(fetched) < time.Hour {
		return models
	}
	if !failed.IsZero() && time.Since(failed) < 5*time.Minute {
		return fallbackOr(models)
	}
	list, err := m.up.Models(ctx, session)
	if err != nil || len(list) == 0 {
		m.mu.Lock()
		m.failed = time.Now()
		cached := m.models
		m.mu.Unlock()
		log.Printf("[models] 上游目录拉取失败：%v（回落到缓存/兜底表）", err)
		return fallbackOr(cached)
	}
	m.mu.Lock()
	m.models = list
	m.fetched = time.Now()
	m.failed = time.Time{}
	m.mu.Unlock()
	return list
}

func (m *ModelCache) snapshot() ([]config.Model, time.Time, time.Time) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.models, m.fetched, m.failed
}

// Cached 只返回**已从上游拉到的**目录（未拉过返回 nil，不回落到编译期兜底表）。
//
// 严格模型校验必须用这个口径：兜底表是编译期快照，拿它判"模型不存在"会把上游
// 新上的模型、以及测试里的假模型一起 404 掉。缓存为空时调用方应放行。
func (m *ModelCache) Cached() []config.Model {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.models) == 0 {
		return nil
	}
	return m.models
}

// Invalidate 强制下次重新拉取。
func (m *ModelCache) Invalidate() {
	m.mu.Lock()
	m.fetched = time.Time{}
	m.mu.Unlock()
}

'''


def apply_loomy_models_cache_lock(pkg: Path) -> None:
    """loomy ModelCache 锁粒度修正（2026-12-20 审计续修，幂等）。

    上游 Get 持 mu 跨 m.up.Models 网络调用，慢上游会阻塞所有读；改成
    fetchMu 单飞刷新 + mu 只保护短临界区。已有 fetchMu 标记则跳过。
    """
    path = pkg / "server" / "handler.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    if "fetchMu sync.Mutex" in text:
        return
    start = text.find("// ModelCache 模型目录缓存")
    end = text.find("func fallbackOr", start)
    if start < 0 or end < 0:
        raise RuntimeError("loomy ModelCache 锁粒度补丁锚点缺失（handler.go）")
    path.write_text(text[:start] + LOOMY_MODELS_CACHE_BLOCK + text[end:],
                    encoding="utf-8", newline=chr(10))


# ---- traework2api 测试夹具补丁（2026-12-02 审计 F2；9ac161f 误删定义后恢复）----
# 倍率筛选上线后 installCatalog 的假夹具 Rate 全为 nil，会被过滤成空目录——
# re-vendor 全量重拷会把夹具打回上游原版、测试复红，故做成锚点补丁。
TRAE_TEST_FIXTURE_ANCHOR = (
    '\tt.Helper()\n'
    '\trealmByModel := map[string]string{}\n'
)
TRAE_TEST_FIXTURE_REWRITE = (
    '\tt.Helper()\n'
    '\t// 倍率筛选（2026-12-01 afree 集成）对 Rate==nil 一律隐藏——假夹具不关心倍率，\n'
    '\t// 统一补 0（免费）让测试模型对该过滤不可见；显式设了 Rate 的夹具保留原值。\n'
    '\tfor i := range models {\n'
    '\t\tif models[i].Rate == nil {\n'
    '\t\t\tzero := 0.0\n'
    '\t\t\tmodels[i].Rate = &zero\n'
    '\t\t}\n'
    '\t}\n'
    '\trealmByModel := map[string]string{}\n'
)


def apply_traework_test_fixture(pkg: Path) -> None:
    fx = pkg / "server" / "max_context_test.go"
    if not fx.is_file():
        return  # 上游重构删了夹具文件时静默跳过，不阻塞 vendor
    text = fx.read_text(encoding="utf-8")
    if "Rate == nil" in text:
        return  # 幂等：活树已注入
    if text.count(TRAE_TEST_FIXTURE_ANCHOR) != 1:
        raise RuntimeError("traework max_context_test.go fixture anchor not unique")
    text = text.replace(TRAE_TEST_FIXTURE_ANCHOR, TRAE_TEST_FIXTURE_REWRITE, 1)
    fx.write_text(text, encoding="utf-8", newline=chr(10))


def apply_traework_models_refresh(pkg: Path) -> None:
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "func (h *Handler) RefreshModels()" in text:
        # 组不变式（V3）：方法在场须同时验 TTL 已改写，否则为半补丁。
        if text.count(TRAE_MODELS_TTL_REWRITE) != 1 or text.count(TRAE_MODELS_TTL_ANCHOR) != 0:
            raise RuntimeError("traework handler.go model refresh half-patched (TTL rewrite missing)")
        return
    if text.count(TRAE_MODELS_TTL_ANCHOR) != 1 or text.count(TRAE_MODELS_METHOD_ANCHOR) != 1:
        raise RuntimeError("traework handler.go model refresh anchors not unique")
    text = text.replace(TRAE_MODELS_TTL_ANCHOR, TRAE_MODELS_TTL_REWRITE, 1)
    if text.count(TRAE_MODELS_TTL_COMMENT_ANCHOR) == 1:
        text = text.replace(TRAE_MODELS_TTL_COMMENT_ANCHOR, TRAE_MODELS_TTL_COMMENT_REWRITE, 1)
    text = text.replace(TRAE_MODELS_METHOD_ANCHOR, TRAE_MODELS_METHOD_REWRITE, 1)
    hnd.write_text(text, encoding="utf-8", newline=chr(10))


# ---- traework2api 目录拉取单飞（2026-12-13 S12）：冷缓存并发拉取合并 ----
# dynFetchMu 进程内互斥：锁内复查 fresh/cooling，后到者回放先到者结果，
# 不再 N 路并发拉取。锚点取两段现行形态（var 声明 / 函数头）。
# 锚点连注释行一起取（三行）：单飞块要插在注释**之前**。旧锚点不含首行注释、
# 改写又自带一份，重放会在单飞块前后各留一行 dynamicModelsCache 注释——与活树
# 字节不一致（2026-12-13 重放干跑抓出）。首行在 TTL 注释替换后恒为 10min 形态。
TRAE_SF_LOCK_ANCHOR = (
    '// dynamicModelsCache 动态模型缓存（成功 10min / 失败负缓存 5min）。\n'
    '// 10min 与 WorkBuddy 同口径：此前 1h 让面板与 /v1/models 最多滞后一小时。\n'
    'var dynamicModelsCache struct {\n'
)
TRAE_SF_LOCK_REWRITE = (
    '// dynFetchMu 目录拉取单飞（2026-12-13，收尾 12-06 S12）：冷缓存/过期时刻的\n'
    '// 并发 /v1/models 与请求校验此前各自全量拉一遍上游（每地区多账号）。这里用\n'
    '// 一把进程内互斥把同时在途的拉取合并成一次：锁内先复查 fresh/cooling，\n'
    '// 命中则直接回放，不重复打上游。单独一把锁（不复用 dynamicModelsCache 的\n'
    '// RWMutex）是为了不让拉取期间的网络 IO 占住缓存读锁。\n'
    'var dynFetchMu sync.Mutex\n'
    '\n'
    + TRAE_SF_LOCK_ANCHOR
)
TRAE_SF_HEAD_ANCHOR = 'func (h *Handler) fetchDynamicModels() []upstream.ModelInfo {\n'
TRAE_SF_HEAD_REWRITE = (
    TRAE_SF_HEAD_ANCHOR
    + '\t// 单飞（2026-12-13 S12）：锁内复查一遍 fresh/cooling，后到者直接回放\n'
    + '\t// 先到者刚拉好的结果，不再并发打上游。等待者不持缓存锁。\n'
    + '\tdynFetchMu.Lock()\n'
    + '\tdefer dynFetchMu.Unlock()\n'
    + '\treturn h.fetchDynamicModelsLocked()\n'
    + '}\n'
    + '\n'
    + '// fetchDynamicModelsLocked 拉取本体；调用方必须持 dynFetchMu。\n'
    + 'func (h *Handler) fetchDynamicModelsLocked() []upstream.ModelInfo {\n'
)

# ---- traework2api 目录拉取失败回放上次快照（2026-12-04 生产事故）----
# 现场：10.10.10.5 代理池瞬断（11101/11111 connection refused）→ 两个 cn 号
# 拉模型表全失败 → fetchDynamicModels 返回 nil → modelList 回落静态表（无 -max
# 变体）→ 客户端在途的 twcn:deepseek-v4.1-flash-max 被网关 modelIsServed 判
# 404（retryable=false），ZCode 会话中断。修复对齐 WorkBuddy 的 stale-while-error：
# 失败/负缓存期内回放未超龄的上次成功目录，只有从未成功过或快照超龄才回落静态表。
TRAE_STALE_COOLDOWN_ANCHOR = '\tmodelsFetchFailCooldown = 5 * time.Minute\n'
TRAE_STALE_COOLDOWN_REWRITE = TRAE_STALE_COOLDOWN_ANCHOR + (
    '\t// modelsServeStaleMax 失败时允许回放陈旧快照的上限（同 WorkBuddy）：\n'
    '\t// 上游/代理瞬断不该把已服务的模型（尤其 -max 档）从目录里抹掉。\n'
    '\tmodelsServeStaleMax = time.Hour\n'
)
TRAE_STALE_HEAD_ANCHOR = (
    '\tdynamicModelsCache.RLock()\n'
    '\tif len(dynamicModelsCache.ids) > 0 && time.Since(dynamicModelsCache.fetched) < dynamicModelsTTL {\n'
    '\t\tout := dynamicModelsCache.ids\n'
    '\t\tdynamicModelsCache.RUnlock()\n'
    '\t\treturn out\n'
    '\t}\n'
    '\tif !dynamicModelsCache.lastFail.IsZero() && time.Since(dynamicModelsCache.lastFail) < modelsFetchFailCooldown {\n'
    '\t\tdynamicModelsCache.RUnlock()\n'
    '\t\treturn nil\n'
    '\t}\n'
    '\tdynamicModelsCache.RUnlock()\n'
)
TRAE_STALE_HEAD_REWRITE = (
    '\tdynamicModelsCache.RLock()\n'
    '\tfresh := len(dynamicModelsCache.ids) > 0 && time.Since(dynamicModelsCache.fetched) < dynamicModelsTTL\n'
    '\tstaleOK := len(dynamicModelsCache.ids) > 0 && time.Since(dynamicModelsCache.fetched) < modelsServeStaleMax\n'
    '\tstale := dynamicModelsCache.ids\n'
    '\tcooling := !dynamicModelsCache.lastFail.IsZero() && time.Since(dynamicModelsCache.lastFail) < modelsFetchFailCooldown\n'
    '\tdynamicModelsCache.RUnlock()\n'
    '\tif fresh {\n'
    '\t\treturn stale\n'
    '\t}\n'
    '\t// 负缓存期内不再打上游；缓存里还有未超龄快照就回放而不是打空\n'
    '\t// （2026-12-04 生产事故：一次代理瞬断让目录回落静态表，-max 档全部消失）。\n'
    '\tif cooling {\n'
    '\t\tif staleOK {\n'
    '\t\t\treturn stale\n'
    '\t\t}\n'
    '\t\treturn nil\n'
    '\t}\n'
)
TRAE_STALE_FAIL_ANCHOR = (
    '\tif len(merged) == 0 {\n'
    '\t\tdynamicModelsCache.Lock()\n'
    '\t\tdynamicModelsCache.lastFail = time.Now()\n'
    '\t\tdynamicModelsCache.Unlock()\n'
    '\t\treturn nil\n'
    '\t}\n'
)
TRAE_STALE_FAIL_REWRITE = (
    '\tif len(merged) == 0 {\n'
    '\t\tdynamicModelsCache.Lock()\n'
    '\t\tdynamicModelsCache.lastFail = time.Now()\n'
    '\t\tdynamicModelsCache.Unlock()\n'
    '\t\t// 本次全地区失败：回放上次成功目录（stale-while-error），不回落静态表。\n'
    '\t\t// 冷启动从未成功过时 stale 为空，仍按原语义由 modelList 回落静态表。\n'
    '\t\tif staleOK {\n'
    '\t\t\treturn stale\n'
    '\t\t}\n'
    '\t\treturn nil\n'
    '\t}\n'
)


TRAE_STALE_TEST_CONTENT = '''package server

// afree_catalog_stale_test.go —— 目录拉取失败回放上次成功快照（afree 集成，2026-12-04；
// 由 scripts/vendor_misakano_panels.py 生成，re-vendor 重建）。
//
// 生产事故：10.10.10.5 代理池瞬断（11101/11111 connection refused），两个 cn 号
// 拉模型表全失败 → modelList 回落静态表 → 静态表没有 -max 变体 → 客户端在途的
// twcn:deepseek-v4.1-flash-max 被网关 modelIsServed 判 404（retryable=false），
// ZCode 会话中断。修复后失败时回放未超龄的上次成功目录。

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"traework2api/internal/auth"
	"traework2api/internal/upstream"
)

// seedStaleCatalog 预置一份超过 TTL、但未超 stale 上限的上次成功快照。
func seedStaleCatalog(t *testing.T) {
	t.Helper()
	resetModelCache(t)
	zero := 0.0
	dynamicModelsCache.Lock()
	dynamicModelsCache.ids = []upstream.ModelInfo{{
		ID:            "deepseek-v4.1-flash",
		Realm:         auth.RealmCN,
		ContextWindow: 200000,
		ContextMax:    1000000,
		MaxModelName:  "deepseek-v4.1-flash__max",
		Rate:          &zero,
	}}
	dynamicModelsCache.fetched = time.Now().Add(-dynamicModelsTTL - time.Minute)
	dynamicModelsCache.Unlock()
}

func staleTestHandler(t *testing.T) *Handler {
	t.Helper()
	p := testPoolWith(&auth.Auth{UID: "c1-bad", AccessToken: "at-bad", ExpiresAt: 9999999999})
	return NewHandler(Config{Pool: p, Upstream: modelsUpstream(t)})
}

// TestFetchDynamicModelsServesStaleOnFailure 拉表全失败时必须回放上次成功快照。
func TestFetchDynamicModelsServesStaleOnFailure(t *testing.T) {
	seedStaleCatalog(t)
	got := staleTestHandler(t).fetchDynamicModels()
	if len(got) != 1 || got[0].ID != "deepseek-v4.1-flash" {
		t.Fatalf("拉表失败时未回放上次成功快照: %+v", got)
	}
}

// TestModelListKeepsMaxTwinOnFetchFailure 失败回放时 -max 变体不得从目录消失
// （2026-12-04 生产 404 的回归点）。
func TestModelListKeepsMaxTwinOnFetchFailure(t *testing.T) {
	seedStaleCatalog(t)
	ids := map[string]bool{}
	for _, m := range staleTestHandler(t).modelList() {
		if id, _ := m["id"].(string); id != "" {
			ids[id] = true
		}
	}
	if !ids["cn:deepseek-v4.1-flash-max"] {
		t.Fatalf("-max 变体从目录消失（生产 404 回归）: %v", ids)
	}
}

// TestFetchDynamicModelsSingleFlight 并发拉取只打上游一次（2026-12-13 S12）：
// 冷缓存下 N 个并发调用，EpModels 端点计数应为「每地区一份」的量级，
// 而不是 N 倍。计数在 RoundTripper 里，首拉用闸门卡住制造重叠窗口。
func TestFetchDynamicModelsSingleFlight(t *testing.T) {
	resetModelCache(t)
	var calls int32
	release := make(chan struct{})
	var once sync.Once
	up := &upstream.Client{
		HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if strings.HasSuffix(r.URL.Path, upstream.EpModelsBatch) {
				return &http.Response{
					StatusCode: 500,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"code":500}`)),
				}, nil
			}
			atomic.AddInt32(&calls, 1)
			// 首拉卡住等其余调用方排队进单飞锁；后续请求不卡。
			once.Do(func() {
				time.Sleep(80 * time.Millisecond)
				close(release)
			})
			<-release
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(modelProbeBody("glm-5.2", "GLM-5.2"))),
			}, nil
		})},
		AgentHost: "https://fake.example",
		UgHost:    "https://fake.example",
		OAuthHost: "https://fake.example",
		ClientID:  upstream.ClientID,
	}
	p := testPoolWith(&auth.Auth{UID: "c1", AccessToken: "at-good", ExpiresAt: 9999999999})
	h := NewHandler(Config{Pool: p, Upstream: up})

	const N = 8
	var wg sync.WaitGroup
	results := make([][]upstream.ModelInfo, N)
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = h.fetchDynamicModels()
		}(i)
	}
	wg.Wait()

	for i, got := range results {
		if len(got) == 0 {
			t.Fatalf("调用 %d 结果为空", i)
		}
	}
	// 无单飞时 8 路并发会打到 8 份（每路至少 1 次 EpModels）；单飞后只有首拉
	// 真打上游（FetchModels 内含双 function 通道，两次），其余锁内复查命中新鲜快照。
	if n := atomic.LoadInt32(&calls); n > 4 {
		t.Fatalf("并发拉取打了上游 %d 次，单飞未生效（期望 ≤4）", n)
	}
}
'''


def apply_traework_discovery_atomic(pkg: Path) -> None:
    """upstream/domains.go：discovery 钩子原子化补 sync/atomic 导入（2026-12-13）。
    DISCOVERY_HOOK_VAR 已改用 atomic.Value 直读，须补 import 否则重建编译失败。
    锚点是 import 块里的 "sync" 行；幂等 guard 为已含 sync/atomic 字面量。"""
    path = pkg / "upstream" / "domains.go"
    text = path.read_text(encoding="utf-8")
    if '"sync/atomic"' in text:
        return
    old = '\t"sync"\n'
    new = '\t"sync"\n\t"sync/atomic"\n'
    if text.count(old) != 1:
        raise RuntimeError("traework domains.go sync import anchor != 1")
    text = text.replace(old, new, 1)
    path.write_text(text, encoding="utf-8", newline="\n")


def apply_traework_stale_catalog(pkg: Path) -> None:
    # 回归测试随补丁一起写出：re-vendor 重建目录后测试仍覆盖 stale 回放语义。
    fx = pkg / "server" / "afree_catalog_stale_test.go"
    fx.write_text(TRAE_STALE_TEST_CONTENT, encoding="utf-8", newline=chr(10))
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "modelsServeStaleMax" in text:
        # 组不变式（V3）：标记在场须同时验三段改写形态齐全且原锚点零残留。
        # 单飞段（2026-12-13 S12）并入同一组不变式：半成品（只合了一边）必须失败。
        group = (TRAE_STALE_COOLDOWN_REWRITE, TRAE_STALE_HEAD_REWRITE,
                 TRAE_STALE_FAIL_REWRITE, TRAE_SF_LOCK_REWRITE, TRAE_SF_HEAD_REWRITE)
        anchors = (TRAE_STALE_COOLDOWN_ANCHOR, TRAE_STALE_HEAD_ANCHOR,
                   TRAE_STALE_FAIL_ANCHOR, TRAE_SF_LOCK_ANCHOR, TRAE_SF_HEAD_ANCHOR)
        # 单飞两段锚点与改写共享尾/首行，改写后锚点仍恰出现 1 次，故只对前三段
        # stale 锚点要求零残留；五段改写须全恰 1，任一缺失/重复即半成品。
        if any(text.count(r) != 1 for r in group) or any(text.count(a) != 0 for a in anchors[:3]):
            raise RuntimeError("traework handler.go stale-catalog half-patched (group invariant violated)")
        return
    for anchor in (TRAE_STALE_COOLDOWN_ANCHOR, TRAE_STALE_HEAD_ANCHOR, TRAE_STALE_FAIL_ANCHOR):
        if text.count(anchor) != 1:
            raise RuntimeError("traework handler.go stale-catalog anchor not unique")
    if text.count(TRAE_SF_LOCK_ANCHOR) != 1 or text.count(TRAE_SF_HEAD_ANCHOR) != 1:
        raise RuntimeError("traework handler.go singleflight anchor not unique")
    text = text.replace(TRAE_STALE_COOLDOWN_ANCHOR, TRAE_STALE_COOLDOWN_REWRITE, 1)
    text = text.replace(TRAE_STALE_HEAD_ANCHOR, TRAE_STALE_HEAD_REWRITE, 1)
    text = text.replace(TRAE_STALE_FAIL_ANCHOR, TRAE_STALE_FAIL_REWRITE, 1)
    text = text.replace(TRAE_SF_LOCK_ANCHOR, TRAE_SF_LOCK_REWRITE, 1)
    text = text.replace(TRAE_SF_HEAD_ANCHOR, TRAE_SF_HEAD_REWRITE, 1)
    hnd.write_text(text, encoding="utf-8", newline=chr(10))


def apply_traework_rate_rewrites(pkg: Path) -> None:
    # 1) config.go（cmd/server/config.go 拷贝件，拷贝动作在调用点之后完成）
    cfg = pkg / "config" / "config.go"
    text = cfg.read_text(encoding="utf-8")
    if "ModelRateFilterCN" not in text:
        if text.count(TRAE_RATE_STRUCT_ANCHOR) != 1 or text.count(TRAE_RATE_DEFAULT_ANCHOR) != 1:
            raise RuntimeError("traework config.go rate anchors not unique")
        text = text.replace(TRAE_RATE_STRUCT_ANCHOR, TRAE_RATE_STRUCT_REWRITE, 1)
        text = text.replace(TRAE_RATE_DEFAULT_ANCHOR, TRAE_RATE_DEFAULT_REWRITE, 1)
        cfg.write_text(text, encoding="utf-8", newline=chr(10))
    # 2) server/handler.go：modelList 动态分支过滤（静态回落表无倍率信息不筛）
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "ModelRateFilterCN" not in text:
        if text.count(TRAE_RATE_HANDLER_ANCHOR) != 1:
            raise RuntimeError("traework handler.go rate anchor not unique")
        text = text.replace(TRAE_RATE_HANDLER_ANCHOR, TRAE_RATE_HANDLER_REWRITE, 1)
        hnd.write_text(text, encoding="utf-8", newline=chr(10))
    # 3) pool/pool.go：Limits 字段 + 默认值（整段重对齐） + ApplyLimits 热改
    pool = pkg / "pool" / "pool.go"
    text = pool.read_text(encoding="utf-8")
    if "ModelRateFilterCN" not in text:
        if (text.count(TRAE_RATE_POOL_LIMITS_ANCHOR) != 1
                or text.count(TRAE_RATE_POOL_DEFAULT_ANCHOR) != 1
                or text.count(TRAE_RATE_POOL_APPLY_ANCHOR) != 1):
            raise RuntimeError("traework pool.go rate anchors not unique")
        text = text.replace(TRAE_RATE_POOL_LIMITS_ANCHOR, TRAE_RATE_POOL_LIMITS_REWRITE, 1)
        text = text.replace(TRAE_RATE_POOL_DEFAULT_ANCHOR, TRAE_RATE_POOL_DEFAULT_REWRITE, 1)
        text = text.replace(TRAE_RATE_POOL_APPLY_ANCHOR, TRAE_RATE_POOL_APPLY_REWRITE, 1)
        pool.write_text(text, encoding="utf-8", newline=chr(10))


# ---- loomy2api 倍率筛选注入（单域；config 扁平结构，handler 直读共享指针）----

LOOMY_RATE_STRUCT_ANCHOR = (
    '\tBalanceFloor        int    `json:"balance_floor"` // 可用积分低于此值停止接单（0=关闭）'
)
LOOMY_RATE_STRUCT_REWRITE = (
    '\tBalanceFloor        int    `json:"balance_floor"` // 可用积分低于此值停止接单（0=关闭）\n'
    '\t// ModelRateFilter 模型倍率筛选阈值（2026-12-01 afree 集成新增，wb 同语义）：\n'
    '\t// 0 = 只列免费；倍率高于阈值的模型从 /v1/models 隐藏。上游无 "(xN)" 标注\n'
    '\t// 的模型倍率为 0，与免费同语义（数据源无缺失态）。\n'
    '\tModelRateFilter float64 `json:"model_rate_filter"`\n'
    '\t// ModelRateFilterEnabled 倍率筛选总开关（2026-12-02 用户定）：默认关闭——\n'
    '\t// Loomy 面板不展示倍率，也不按倍率隐藏模型；字段/过滤链路全部保留，上游\n'
    '\t// 将来提供真实倍率时置 true 即恢复，无需改代码。\n'
    '\tModelRateFilterEnabled bool `json:"model_rate_filter_enabled"`'
)
LOOMY_RATE_DEFAULT_ANCHOR = '\t\tBalanceFloor:        0,'
LOOMY_RATE_DEFAULT_REWRITE = '\t\tBalanceFloor:        0,\n\t\tModelRateFilter:     0.2,'
LOOMY_RATE_HANDLER_ANCHOR = (
    '\t\tif h.Pool != nil && h.Pool.ModelDead(m.ID) {\n'
    '\t\t\tcontinue\n'
    '\t\t}\n'
    '\t\titem := map[string]any{'
)
LOOMY_RATE_HANDLER_REWRITE = (
    '\t\tif h.Pool != nil && h.Pool.ModelDead(m.ID) {\n'
    '\t\t\tcontinue\n'
    '\t\t}\n'
    '\t\t// 倍率筛选（2026-12-01 afree 集成，wb matchesModelRateFilter 同语义）：\n'
    '\t\t// 倍率 > 阈值不播报；无标注 = 倍率 0 = 免费语义，恒放行。\n'
    '\t\t// 2026-12-02 用户定：Loomy 无倍率概念，总开关默认关；字段与逻辑保留，\n'
    '\t\t// 上游将来提供倍率时置 model_rate_filter_enabled=true 即恢复。\n'
    '\t\tif h.Cfg.ModelRateFilterEnabled && m.Multiplier > h.Cfg.ModelRateFilter+1e-9 {\n'
    '\t\t\tcontinue\n'
    '\t\t}\n'
    '\t\titem := map[string]any{'
)


# ---- loomy 单账号在途上限默认值（2026-12-03）：上游零值 0 = 不限并发，
# 与 traework/xhx 的 3 不一致；新装默认 3（存量显式 0 仍是不限）。
LOOMY_MAXINFLIGHT_ANCHOR = "\t\tPickTopN:            5,"
LOOMY_MAXINFLIGHT_REWRITE = LOOMY_MAXINFLIGHT_ANCHOR + "\n\t\tMaxInFlight:         3,"


def apply_loomy_maxinflight_default(pkg: Path) -> None:
    cfg = pkg / "config" / "config.go"
    text = cfg.read_text(encoding="utf-8")
    if "MaxInFlight:" in text:
        return
    if text.count(LOOMY_MAXINFLIGHT_ANCHOR) != 1:
        raise RuntimeError("loomy config.go max_in_flight anchor not unique")
    text = text.replace(LOOMY_MAXINFLIGHT_ANCHOR, LOOMY_MAXINFLIGHT_REWRITE, 1)
    cfg.write_text(text, encoding="utf-8", newline=chr(10))


def apply_loomy_rate_rewrites(pkg: Path) -> None:
    # 1) config/config.go（internal/config 直接拷贝）：扁平字段 + 默认值
    cfg = pkg / "config" / "config.go"
    text = cfg.read_text(encoding="utf-8")
    if "ModelRateFilterEnabled" not in text:
        if "ModelRateFilter" not in text:
            if text.count(LOOMY_RATE_STRUCT_ANCHOR) != 1 or text.count(LOOMY_RATE_DEFAULT_ANCHOR) != 1:
                raise RuntimeError("loomy config.go rate anchors not unique")
            text = text.replace(LOOMY_RATE_STRUCT_ANCHOR, LOOMY_RATE_STRUCT_REWRITE, 1)
            text = text.replace(LOOMY_RATE_DEFAULT_ANCHOR, LOOMY_RATE_DEFAULT_REWRITE, 1)
        else:
            # 旧补丁（有 ModelRateFilter、无开关）升级：只追加开关字段。
            old = '\tModelRateFilter float64 `json:"model_rate_filter"`'
            if text.count(old) != 1:
                raise RuntimeError("loomy config.go rate upgrade anchor not unique")
            text = text.replace(old, (
                old + '\n'
                '\t// ModelRateFilterEnabled 倍率筛选总开关（2026-12-02 用户定）：默认关闭——\n'
                '\t// Loomy 面板不展示倍率，也不按倍率隐藏模型；字段/过滤链路全部保留，上游\n'
                '\t// 将来提供真实倍率时置 true 即恢复，无需改代码。\n'
                '\tModelRateFilterEnabled bool `json:"model_rate_filter_enabled"`'
            ), 1)
        cfg.write_text(text, encoding="utf-8", newline=chr(10))
    # 2) server/handler.go：listModels 单点过滤（/v1/models 与面板页共用）
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "ModelRateFilterEnabled" not in text:
        if "ModelRateFilter" not in text:
            if text.count(LOOMY_RATE_HANDLER_ANCHOR) != 1:
                raise RuntimeError("loomy handler.go rate anchor not unique")
            text = text.replace(LOOMY_RATE_HANDLER_ANCHOR, LOOMY_RATE_HANDLER_REWRITE, 1)
        else:
            # 旧补丁升级：给已有过滤条件加总开关。
            old = '\t\tif m.Multiplier > h.Cfg.ModelRateFilter+1e-9 {'
            if text.count(old) != 1:
                raise RuntimeError("loomy handler.go rate upgrade anchor not unique")
            text = text.replace(old, '\t\tif h.Cfg.ModelRateFilterEnabled && m.Multiplier > h.Cfg.ModelRateFilter+1e-9 {', 1)
        hnd.write_text(text, encoding="utf-8", newline=chr(10))


# ---- 统一请求日志观测钩子（2026-12-02）：选号后回调宿主，回填账号/出口两列 ----
#
# 三平台的 vendored server 选号发生在引擎内部，afree 网关拿不到账号身份；
# 与 wb 的 upstream.ObserveAccount 同构：server 包暴露包级钩子，选号后以
# 入站 r.Context() 回调（该 ctx 携带 afree reqlog 槽位）。hook 文件由本脚本
# 生成，调用点按锚点注入，re-vendor 重建。

OBSERVE_TRAE_FILE = "server/afree_observe.go"
OBSERVE_TRAE_CONTENT = '''package server

// afree_observe.go —— 宿主观测钩子(afree 注入,2026-12-02;由
// scripts/vendor_misakano_panels.py 生成,re-vendor 重建)。
// 每次选中账号、出站之前回调;宿主据此填统一请求日志的「账号/出口」两列。
// nil = 上游原样行为。

import (
	"context"

	"traework2api/internal/auth"
)

// AfreeAccountObserver 选号后回调(宿主实现,ctx 携带请求日志槽位)。
var AfreeAccountObserver func(ctx context.Context, a *auth.Auth)

// SetAfreeAccountObserver 宿主装配点注入。
func SetAfreeAccountObserver(f func(ctx context.Context, a *auth.Auth)) {
	AfreeAccountObserver = f
}
'''

# 选号循环观测注入锚点：tried[acct.UID]=true 与其后 traceFrom 改名块。用正则
# 捕获缩进——上游 2026-12-08 重构把 xhx 该循环少了一层缩进，写死 \t\t\t 的锚点
# 在 xhx 树上 count=0 → 注入抛错、re-vendor 中途中止并留下半成品树（2026-12-09
# 审计实测：config.go 被删、倍率/绑定/观测注入全丢）。按捕获到的缩进回写，
# 2/3 层缩进都能注入；计数 != 1 仍强校验（上游再改结构就必须显式修锚点）。
OBSERVE_LOOP_RE = re.compile(
    r"(?m)^(?P<i>\t+)tried\[acct\.UID\] = true\n"
    r"(?P=i)if tr := traceFrom\(r\); tr != nil && tr\.Account == \"\" \{\n"
    r"(?P=i)\ttr\.Account = accountLabel\(acct\.UID, acct\.Nickname\)\n"
    r"(?P=i)\}\n"
)


def _inject_observe(pkg: Path, label: str, file_rel: str, content: str) -> None:
    """选号观测钩子注入（traework / xhx 共用）。幂等：活树已注入即跳过。"""
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "AfreeAccountObserver" in text:
        return
    matches = list(OBSERVE_LOOP_RE.finditer(text))
    if len(matches) != 1:
        raise RuntimeError(f"{label} handler.go observe anchor count = {len(matches)} (want 1)")
    (pkg / file_rel).write_text(content, encoding="utf-8", newline=chr(10))
    m = matches[0]
    indent = m.group("i")
    inject = (
        f"{indent}if AfreeAccountObserver != nil {{\n"
        f"{indent}\tAfreeAccountObserver(r.Context(), acct)\n"
        f"{indent}}}\n"
    )
    hnd.write_text(text[: m.end()] + inject + text[m.end():], encoding="utf-8", newline=chr(10))


def apply_traework_observe(pkg: Path) -> None:
    """traework 选号观测注入。"""
    _inject_observe(pkg, "traework", OBSERVE_TRAE_FILE, OBSERVE_TRAE_CONTENT)


def apply_traework_errseq_race_fix(pkg: Path) -> None:
    """async_save_errseq_test 的 marker 跨 goroutine 裸读写（上游 12-08 引入）在
    -race 下报数据竞争；改成 atomic.Pointer。纯测试夹具，语义不变（CI 跑 -race）。"""
    path = pkg / "pool" / "async_save_errseq_test.go"
    text = path.read_text(encoding="utf-8")
    if "atomic.Pointer[[]byte]" in text:
        return
    pairs = (
        ("\tmarker []byte\n", "\tmarker atomic.Pointer[[]byte]\n"),
        ("\tif len(h.marker) > 0 && !bytes.Contains(raw, h.marker) {\n",
         "\tif m := h.marker.Load(); m != nil && len(*m) > 0 && !bytes.Contains(raw, *m) {\n"),
        ("\th.marker = []byte(`\"u1\"`)\n",
         "\tmarker := []byte(`\"u1\"`)\n\th.marker.Store(&marker)\n"),
        ("\th.marker = nil\n", "\th.marker.Store(nil)\n"),
    )
    for old, new in pairs:
        if text.count(old) != 1:
            raise RuntimeError("traework errseq race fix anchor not unique: " + old.strip())
        text = text.replace(old, new, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))


def apply_traework_lane_cap_test_fix(pkg: Path) -> None:
    """queue_lane_cap_test.go 的「调小后仍拒绝」断言与租约泵竞态：释放 a 后泵
    可能立刻把 b 晋升为活跃租约，此时车道队列为空、按语义允许入队，-race 下
    偶发 5s 超时（2026-12-09 CI 失败 + 本地 11/40 复现）。断言前移到释放 a
    之前（a 占着车道、b 在队，状态确定）。纯测试夹具，语义不变；上游未修。"""
    path = pkg / "pool" / "queue_lane_cap_test.go"
    text = path.read_text(encoding="utf-8")
    if "aLease := awaitLease(t, a)" in text:
        return
    old = (
        "\tp.ReleaseLease(held)\n"
        "\tp.ReleaseLease(awaitLease(t, a))\n"
        "\t// a 出队后车道上限仍是 1：b 在队（1 个等待者 = 上限），新请求依旧被拒。\n"
    )
    new = (
        "\tp.ReleaseLease(held)\n"
        "\taLease := awaitLease(t, a)\n"
        "\t// a 晋升后仍占着车道、b 在队（1 个等待者 = 上限）：新请求依旧被拒。\n"
        "\t// 断言必须在释放 a 之前——释放后泵可能立刻把 b 晋升为活跃租约，那时\n"
        "\t// 车道队列为空、按语义允许入队（旧断言与泵竞态，-race 下偶发 5s 超时）。\n"
    )
    if text.count(old) != 1:
        raise RuntimeError("traework lane-cap test fix anchor not unique")
    text = text.replace(old, new, 1)
    old2 = "\tp.ReleaseLease(awaitLease(t, b))\n"
    new2 = "\tp.ReleaseLease(aLease)\n\tp.ReleaseLease(awaitLease(t, b))\n"
    if text.count(old2) != 1:
        raise RuntimeError("traework lane-cap test fix release anchor not unique")
    text = text.replace(old2, new2, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))


def apply_traework_panel_config_test_path(pkg: Path) -> None:
    """config_effect_badge_test.go 从 `../../cmd/server/config.go` 读
    RestartFields；vendor 树不拷 cmd/server，该文件已被拷为 internal/config/
    config.go。把测试的读取路径指向拷贝件（纯测试夹具，断言不变）。"""
    path = pkg / "panel" / "config_effect_badge_test.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    new = 'filepath.Join("..", "config", "config.go")'
    if new in text:
        return
    old = 'filepath.Join("..", "..", "cmd", "server", "config.go")'
    if text.count(old) != 1:
        raise RuntimeError("traework config badge test path anchor not unique")
    text = text.replace(old, new, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))


def apply_traework_billing_restart_field(pkg: Path) -> None:
    """RestartFields 补 billing 段（2026-12-11 审计）：Billing 回查的 Client
    在启动装配时创建并注入限流，ApplyRuntime 不接管，改开关/超时/并发须重启。
    上游未修，re-vendor 会丢；这里幂等补回。"""
    path = pkg / "config" / "config.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    if "next.Billing != bound.Billing" in text:
        return
    old = (
        "\tif next.Upstream.HostDiscoveryHours != bound.Upstream.HostDiscoveryHours {\n"
        "\t\tout = append(out, \"upstream.host_discovery_hours\")\n"
        "\t}\n"
        "\treturn out\n"
        "}\n"
    )
    new = (
        "\tif next.Upstream.HostDiscoveryHours != bound.Upstream.HostDiscoveryHours {\n"
        "\t\tout = append(out, \"upstream.host_discovery_hours\")\n"
        "\t}\n"
        "\t// Billing 回查在启动装配时建 Client 并注入限流（ApplyRuntime 不收它），\n"
        "\t// 改开关/超时/并发须重启才生效——如实上报，不谎报已生效。\n"
        "\tif next.Billing != bound.Billing {\n"
        "\t\tout = append(out, \"billing\")\n"
        "\t}\n"
        "\treturn out\n"
        "}\n"
    )
    if text.count(old) != 1:
        raise RuntimeError("traework config.go RestartFields anchor != 1")
    path.write_text(text.replace(old, new, 1), encoding="utf-8", newline="\n")


def apply_traework_billing_transport_lock(pkg: Path) -> None:
    """billing Transport 热替换读写锁（2026-12-20 审计续修，幂等）。

    afree 装配层会替换 billing HTTP Transport；与在途回查并发时必须经
    httpMu 互斥。billing.go 是上游文件，走锚点补丁；afree_egress.go 的
    SetTransport/httpDo 由 LIVE_PRESERVE 保留。
    """
    path = pkg / "billing" / "billing.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    if "httpMu sync.RWMutex" in text:
        return
    old = "\thttp    *http.Client\n\ttimeout time.Duration"
    new = "\thttp    *http.Client\n\thttpMu  sync.RWMutex\n\ttimeout time.Duration"
    if text.count(old) != 1:
        raise RuntimeError("traework billing Client http field anchor != 1")
    text = text.replace(old, new, 1)
    old = (
        "func (c *Client) SetEgressLimiter(l *egresslimit.Limiter) {\n"
        "\tif c == nil || l == nil {\n"
        "\t\treturn\n"
        "\t}\n"
        "\tif c.http == nil {"
    )
    new = (
        "func (c *Client) SetEgressLimiter(l *egresslimit.Limiter) {\n"
        "\tif c == nil || l == nil {\n"
        "\t\treturn\n"
        "\t}\n"
        "\tc.httpMu.Lock()\n"
        "\tdefer c.httpMu.Unlock()\n"
        "\tif c.http == nil {"
    )
    if text.count(old) != 1:
        raise RuntimeError("traework billing SetEgressLimiter anchor != 1")
    text = text.replace(old, new, 1)
    if "c.http.Do(req)" in text:
        text = text.replace("c.http.Do(req)", "c.httpDo(req)")
    path.write_text(text, encoding="utf-8", newline=chr(10))
    tc = pkg / "billing" / "turn_credits.go"
    if tc.is_file():
        t = tc.read_text(encoding="utf-8")
        if "c.http.Do(req)" in t:
            tc.write_text(t.replace("c.http.Do(req)", "c.httpDo(req)"), encoding="utf-8", newline=chr(10))


def apply_traework_egress_note_comments(pkg: Path) -> None:
    """2026-12-12 出口分桶修复的注记（纯注释，上游未修）：说明 vendor 独立运行
    路径的无 Key 构造落 DirectKey 单桶属有意保守，afree 运行时由装配层替换。
    re-vendor 会丢，幂等补回。"""
    for rel, anchor, note in (
        (
            "billing/billing.go",
            "\tc.http.Transport = &egresslimit.Transport{Base: base, Limiter: l}\n",
            "\t// 无 Key 落 DirectKey 单桶：billing 无出口维度可分，有意保守多算\n"
            "\t// （2026-12-12 出口分桶修复注记）。\n",
        ),
        (
            "upstream/client.go",
            "\tlim := egresslimit.New(0, 1)\n",
            "\t// afree 运行时整体替换 HTTP/StreamHTTP/BalanceCli 为出口分桶接线\n"
            "\t// （2026-12-12）：这里的无 Key 构造仅保留给 vendor 独立运行路径，\n"
            "\t// 落 DirectKey 单桶属有意保守多算，不代表 afree 运行时行为。\n",
        ),
        (
            "upstream/domains.go",
            "\t\thc.Transport = &egresslimit.Transport{Base: http.DefaultTransport, Limiter: c.EgressLimiter}\n",
            "\t\t// 无 Key 落 DirectKey 单桶：发现流量 afree 运行时经注入钩子走\n"
            "\t\t// 出分桶路径（2026-12-12），此处仅 vendor 独立运行兜底。\n",
        ),
    ):
        path = pkg / rel
        if not path.is_file():
            continue
        text = path.read_text(encoding="utf-8")
        if note in text:
            continue
        if text.count(anchor) != 1:
            raise RuntimeError(f"traework egress note anchor != 1: {rel}")
        path.write_text(text.replace(anchor, note + anchor, 1), encoding="utf-8", newline="\n")


def apply_traework_fixed_clock_race_fix(pkg: Path) -> None:
    """limit_policy_test.go 的 fixedClock 无锁：后台取号 goroutine 读 now()
    与主 goroutine advance() 写同一字段，-race 报 DATA RACE（2026-12-11
    CI Test (race) 实证）。加 mutex 串行（纯测试夹具，语义不变；上游未修）。"""
    path = pkg / "pool" / "limit_policy_test.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    if "c.mu.Lock()" in text:
        return
    old_imports = 'import (\n\t"context"\n\t"testing"\n\t"time"\n)'
    new_imports = 'import (\n\t"context"\n\t"sync"\n\t"testing"\n\t"time"\n)'
    old_clock = (
        "type fixedClock struct{ t time.Time }\n"
        "\n"
        "func (c *fixedClock) now() time.Time          { return c.t }\n"
        "func (c *fixedClock) advance(d time.Duration) { c.t = c.t.Add(d) }\n"
    )
    new_clock = (
        "// fixedClock 让 now() 可控；mu 串行 advance 与后台取号 goroutine 的\n"
        "// now()，否则 -race 报 DATA RACE（advance 写、AcquireLease 读）。\n"
        "type fixedClock struct {\n"
        "\tmu sync.Mutex\n"
        "\tt  time.Time\n"
        "}\n"
        "\n"
        "func (c *fixedClock) now() time.Time {\n"
        "\tc.mu.Lock()\n"
        "\tdefer c.mu.Unlock()\n"
        "\treturn c.t\n"
        "}\n"
        "\n"
        "func (c *fixedClock) advance(d time.Duration) {\n"
        "\tc.mu.Lock()\n"
        "\tdefer c.mu.Unlock()\n"
        "\tc.t = c.t.Add(d)\n"
        "}\n"
    )
    if text.count(old_imports) != 1 or text.count(old_clock) != 1:
        raise RuntimeError("traework fixedClock race fix anchors not unique")
    text = text.replace(old_imports, new_imports, 1)
    text = text.replace(old_clock, new_clock, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))


def apply_traework_sticky_dropped_waiters_fix(pkg: Path) -> None:
    """sticky_dropped_test.go 的 TestStickyDroppedOnCtxCancelWhileQueued 第二段
    期望等待者数为 1，但队列里已有一个 10s QueueWait 的阻塞者：新协程入队后
    总数变 2，waitFor(==1) 永远不成立（本地 -count=30 -race 复现 ~7%，CI
    Test (race) 红灯）。按实际总数改为 2（纯测试夹具，断言语义不变；上游未修）。"""
    path = pkg / "pool" / "sticky_dropped_test.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    old = (
        "\t// 不该丢的别丢：带 Sticky 但本轮已试过该号（Tried），不算丢弃。\n"
        "\tstop2 := queuedBlocker(t, p, 1)\n"
    )
    new = (
        "\t// 不该丢的别丢：带 Sticky 但本轮已试过该号（Tried），不算丢弃。\n"
        "\t// 队列里已有一个 10s QueueWait 的阻塞者：等总数到 2（写 1 会在新协程\n"
        "\t// 入队后永远不成立——新协程先入队则 Waiters 恒 2，测试自身 flaky）。\n"
        "\tstop2 := queuedBlocker(t, p, 2)\n"
    )
    if new in text:
        return
    if text.count(old) != 1:
        raise RuntimeError("traework sticky-dropped waiters fix anchor not unique")
    text = text.replace(old, new, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))


TRAE_TLS_SPEC_ANCHOR = (
    "\tif fp.Spec != nil {\n"
    "\t\tfor i, e := range spec.Extensions {\n"
    "\t\t\tswitch v := e.(type) {\n"
    "\t\t\tcase *utls.UtlsGREASEExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.UtlsGREASEExtension{}\n"
    "\t\t\tcase *utls.UtlsPaddingExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.UtlsPaddingExtension{GetPaddingLen: v.GetPaddingLen}\n"
    "\t\t\tcase *utls.KeyShareExtension:\n"
    "\t\t\t\tshares := make([]utls.KeyShare, len(v.KeyShares))\n"
    "\t\t\t\tfor j, ks := range v.KeyShares {\n"
    "\t\t\t\t\tshares[j] = utls.KeyShare{Group: ks.Group}\n"
    "\t\t\t\t}\n"
    "\t\t\t\tspec.Extensions[i] = &utls.KeyShareExtension{KeyShares: shares}\n"
    "\t\t\t}\n"
    "\t\t}\n"
    "\t}\n"
    "\treturn spec, nil\n"
)
TRAE_TLS_SPEC_REWRITE = (
    "\tif fp.Spec != nil {\n"
    "\t\tfor i, e := range spec.Extensions {\n"
    "\t\t\tswitch v := e.(type) {\n"
    "\t\t\tcase *utls.UtlsGREASEExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.UtlsGREASEExtension{}\n"
    "\t\t\tcase *utls.UtlsPaddingExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.UtlsPaddingExtension{GetPaddingLen: v.GetPaddingLen}\n"
    "\t\t\tcase *utls.KeyShareExtension:\n"
    "\t\t\t\tshares := make([]utls.KeyShare, len(v.KeyShares))\n"
    "\t\t\t\tfor j, ks := range v.KeyShares {\n"
    "\t\t\t\t\tshares[j] = utls.KeyShare{Group: ks.Group}\n"
    "\t\t\t\t}\n"
    "\t\t\t\tspec.Extensions[i] = &utls.KeyShareExtension{KeyShares: shares}\n"
    "\t\t\t}\n"
    "\t\t}\n"
    "\t}\n"
    "\t// afree 补丁（2026-12-14）：ApplyPreset 还会回写 SNIExtension.ServerName 与\n"
    "\t// UtlsGREASEExtension.Value/Body（ID 档位每次新建故无碍，自定义 ahaSpec 的\n"
    "\t// 扩展对象是全局共享指针——并发拨号（completeLogin 的探针 goroutine 与主\n"
    "\t// 请求同时握手）即 DATA RACE。逐个按值深拷贝数组切片字段后每连接独立。\n"
    "\tif fp.Spec != nil {\n"
    "\t\tfor i, e := range spec.Extensions {\n"
    "\t\t\tswitch v := e.(type) {\n"
    "\t\t\tcase *utls.SNIExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.SNIExtension{ServerName: v.ServerName}\n"
    "\t\t\tcase *utls.SupportedCurvesExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.SupportedCurvesExtension{Curves: append([]utls.CurveID(nil), v.Curves...)}\n"
    "\t\t\tcase *utls.SignatureAlgorithmsExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.SignatureAlgorithmsExtension{SupportedSignatureAlgorithms: append([]utls.SignatureScheme(nil), v.SupportedSignatureAlgorithms...)}\n"
    "\t\t\tcase *utls.SupportedVersionsExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.SupportedVersionsExtension{Versions: append([]uint16(nil), v.Versions...)}\n"
    "\t\t\tcase *utls.ApplicationSettingsExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.ApplicationSettingsExtension{SupportedProtocols: append([]string(nil), v.SupportedProtocols...)}\n"
    "\t\t\tcase *utls.ApplicationSettingsExtensionNew:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.ApplicationSettingsExtensionNew{SupportedProtocols: append([]string(nil), v.SupportedProtocols...)}\n"
    "\t\t\tcase *utls.GenericExtension:\n"
    "\t\t\t\tspec.Extensions[i] = &utls.GenericExtension{Id: v.Id, Data: append([]byte(nil), v.Data...)}\n"
    "\t\t\t}\n"
    "\t\t}\n"
    "\t}\n"
    "\treturn spec, nil\n"
)


TRAE_TLS_DEFAULT_ANCHOR = (
    "\tif name == \"\" {\n"
    "\t\ttlsFP = chromeFingerprint(utls.HelloChrome_133)\n"
    "\t\treturn nil\n"
    "\t}\n"
)
TRAE_TLS_DEFAULT_REWRITE = (
    "\tif name == \"\" {\n"
    "\t\t// afree 补丁（2026-12-14）：空名回落包初值 aha——上游此处回落\n"
    "\t\t// chrome_133，与包级 tlsFP 初值（aha）矛盾，面板保存空值会静默换档。\n"
    "\t\ttlsFP = ahaFingerprint()\n"
    "\t\treturn nil\n"
    "\t}\n"
)
TRAE_TLS_ERR_ANCHOR = '未知的 TLS 指纹 %q（可选：chrome_133 / chrome_131 / chrome_120 / go）'
TRAE_TLS_ERR_REWRITE = '未知的 TLS 指纹 %q（可选：aha / chrome_133 / chrome_131 / chrome_120 / go）'


TRAE_TLS_TEST_DEFAULT_ANCHOR = (
    '// 配置层：名字进配置，未知名字要明确报错而不是静默退回默认。\n'
    'func TestSetTLSFingerprint(t *testing.T) {\n'
    '\tdefer SetTLSFingerprint("")\n'
    '\n'
    '\tif got := TLSFingerprintName(); got != "chrome_133" {\n'
    '\t\tt.Errorf("默认档位=%q want chrome_133", got)\n'
)
TRAE_TLS_TEST_DEFAULT_REWRITE = (
    '// 配置层：名字进配置，未知名字要明确报错而不是静默退回默认。\n'
    '// 默认口径 = 包初值 aha（2026-12-14 修复：SetTLSFingerprint("") 此前回落\n'
    '// chrome_133 与初值矛盾，测试同步新口径）。\n'
    'func TestSetTLSFingerprint(t *testing.T) {\n'
    '\tdefer SetTLSFingerprint("")\n'
    '\n'
    '\tif got := TLSFingerprintName(); got != "aha" {\n'
    '\t\tt.Errorf("默认档位=%q want aha", got)\n'
)
TRAE_TLS_TEST_EMPTY_ANCHOR = '\tif got := TLSFingerprintName(); got != "chrome_133" {\n\t\tt.Errorf("空值应恢复默认，得到 %q", got)\n\t}'
TRAE_TLS_TEST_EMPTY_REWRITE = '\tif got := TLSFingerprintName(); got != "aha" {\n\t\tt.Errorf("空值应恢复默认，得到 %q", got)\n\t}'


def apply_traework_tls_default(pkg: Path) -> None:
    """SetTLSFingerprint 空名默认与包初值统一为 aha（2026-12-14 审计，上游未修）。

    生产代码（tls.go）与测试期望（tls_test.go）同批改：上游测试期望
    chrome_133 是改口径前的旧值，与 afree 补丁后的行为矛盾，必须一起改，
    否则 vendor 测试在 CI 必红（TestSetTLSFingerprint）。"""
    path = pkg / "upstream" / "tls.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    if "空名回落包初值 aha" in text:
        pass  # tls.go 已改过（幂等重放），仍需处理 tls_test.go
    else:
        if text.count(TRAE_TLS_DEFAULT_ANCHOR) != 1:
            raise RuntimeError("traework tls default anchor not unique")
        text = text.replace(TRAE_TLS_DEFAULT_ANCHOR, TRAE_TLS_DEFAULT_REWRITE, 1)
        if text.count(TRAE_TLS_ERR_ANCHOR) != 1:
            raise RuntimeError("traework tls err anchor not unique")
        text = text.replace(TRAE_TLS_ERR_ANCHOR, TRAE_TLS_ERR_REWRITE, 1)
        path.write_text(text, encoding="utf-8", newline=chr(10))

    test_path = pkg / "upstream" / "tls_test.go"
    if not test_path.is_file():
        return
    ttext = test_path.read_text(encoding="utf-8")
    if "默认口径 = 包初值 aha" in ttext:
        return
    if ttext.count(TRAE_TLS_TEST_DEFAULT_ANCHOR) != 1:
        raise RuntimeError("traework tls_test default anchor not unique")
    ttext = ttext.replace(TRAE_TLS_TEST_DEFAULT_ANCHOR, TRAE_TLS_TEST_DEFAULT_REWRITE, 1)
    if ttext.count(TRAE_TLS_TEST_EMPTY_ANCHOR) != 1:
        raise RuntimeError("traework tls_test empty anchor not unique")
    ttext = ttext.replace(TRAE_TLS_TEST_EMPTY_ANCHOR, TRAE_TLS_TEST_EMPTY_REWRITE, 1)
    test_path.write_text(ttext, encoding="utf-8", newline=chr(10))


TRAE_EGRESS_PROXIES_LABEL_ANCHOR = '<label class="fld" style="grid-column:1/-1"><span class="lb">出口代理池（一行一个）</span>'
TRAE_EGRESS_PROXIES_LABEL_REWRITE = '<label class="fld" style="grid-column:1/-1"><span class="lb">出口代理池（afree 运行时不接线，见下）</span>'
TRAE_EGRESS_PROXIES_HINT_ANCHOR = '<span class="hint">按账号粘性分片：同一个号永远走同一出口，不同号摊到不同 IP；空 = 全部直连。支持 http / socks5 / socks5h（https 代理暂未实现），凭据在日志与面板里脱敏显示</span></label>'
TRAE_EGRESS_PROXIES_HINT_REWRITE = '<span class="hint">【afree 运行时不生效】本部署出站统一走 afree 出口域（代理池/绑定/DISABLE_DIRECT），不会读取此处填写的代理；填写的值保存时会被清空。保留此框仅为上游配置兼容（vendor 独立运行时有效）。</span></label>'
TRAE_EGRESS_PROXIES_JS_ANCHOR = "  egress_proxies: ['egress', 'proxies'],\n"
TRAE_EGRESS_PROXIES_JS_REWRITE = "  // egress_proxies: afree stripEgressProxies 保存时置空（见 T1 裁决），字段映射保留防上游 JS 报错。\n"




def apply_traework_egress_proxies_note(pkg: Path) -> None:
    """trae 出口代理池面板注记（2026-12-16 审计 T1/D1）：afree 运行时已整体
    替换三公开客户端字段，上游 SetEgress 出口池恒不被走到。原面板 textarea
    承诺「按账号粘性分片」与运行时行为不一致 = 死配置误导；此处只改文案
    （不删控件，删控件会与上游面板结构漂移且存量配置回填无处落），明确标
    「不生效」并说明出站走 afree 出口域。保存清洗在 internal/traework
    stripEgressProxies（启动+保存双点）。测试锚点（panel config_wiring 等）
    只断言 name 存在，不受文案改动影响。"""
    html = pkg / "panel" / "index.html"
    if html.is_file():
        text = html.read_text(encoding="utf-8")
        if "afree 运行时不生效" in text:
            pass
        else:
            if text.count(TRAE_EGRESS_PROXIES_LABEL_ANCHOR) != 1:
                raise RuntimeError("traework egress proxies label anchor not unique")
            if text.count(TRAE_EGRESS_PROXIES_HINT_ANCHOR) != 1:
                raise RuntimeError("traework egress proxies hint anchor not unique")
            text = text.replace(TRAE_EGRESS_PROXIES_LABEL_ANCHOR, TRAE_EGRESS_PROXIES_LABEL_REWRITE, 1)
            text = text.replace(TRAE_EGRESS_PROXIES_HINT_ANCHOR, TRAE_EGRESS_PROXIES_HINT_REWRITE, 1)
            html.write_text(text, encoding="utf-8", newline=chr(10))
    js = pkg / "panel" / "app.js"
    if js.is_file():
        text = js.read_text(encoding="utf-8")
        if TRAE_EGRESS_PROXIES_JS_REWRITE.strip() in text:
            pass
        else:
            if text.count(TRAE_EGRESS_PROXIES_JS_ANCHOR) != 1:
                raise RuntimeError("traework egress proxies js anchor not unique")
            text = text.replace(TRAE_EGRESS_PROXIES_JS_ANCHOR, TRAE_EGRESS_PROXIES_JS_REWRITE, 1)
            js.write_text(text, encoding="utf-8", newline=chr(10))
    # badge 计数面同步（总数-1）：CFG_MAP 摘 egress_proxies 行的连带断言，
    # 独立 guard 幂等，与上方三面同批。egress_proxies 是热字段（不在
    # RestartFields），故冷数不变、热数-1。上游总数随字段增删漂移
    # （52 于 2026-12-16、56 于 2026-12-26 billing 四字段入面板），
    # 锚点按 (总数, 热数) 双计数兼容，命中哪组改哪组。
    badge = pkg / "panel" / "config_effect_badge_test.go"
    if badge.is_file():
        btext = badge.read_text(encoding="utf-8")
        if "afree 运行时不接线，CFG_MAP 摘该行" not in btext:
            for total, hot in ((52, 39), (56, 39)):
                anchors = (
                    f"\tif len(cfgMap) != {total} {{\n",
                    f't.Fatalf("CFG_MAP 应有 {total} 个字段，实际 %d（表单/映射改动后请同步本测试）", len(cfgMap))',
                    f"\tif {total}-cold != {hot} {{\n",
                    f't.Errorf("立即生效字段应为 {hot} 个，实际 %d", {total}-cold)',
                )
                if all(btext.count(a) == 1 for a in anchors):
                    break
            else:
                raise RuntimeError("traework egress badge anchor not unique")
            btext = btext.replace(anchors[0],
                f"\t// {total - 1} = {total} - egress_proxies（2026-12-16 审计 T1：afree 运行时不接线，CFG_MAP 摘该行、\n"
                f"\t// 控件保留、保存清洗置空；见 apply_traework_egress_proxies_note）。\n"
                f"\tif len(cfgMap) != {total - 1} {{\n", 1)
            btext = btext.replace(anchors[1],
                f't.Fatalf("CFG_MAP 应有 {total - 1} 个字段，实际 %d（表单/映射改动后请同步本测试）", len(cfgMap))', 1)
            btext = btext.replace(anchors[2], f"\tif {total - 1}-cold != {hot - 1} {{\n", 1)
            btext = btext.replace(anchors[3],
                f't.Errorf("立即生效字段应为 {hot - 1} 个，实际 %d", {total - 1}-cold)', 1)
            badge.write_text(btext, encoding="utf-8", newline=chr(10))


TRAE_EGRESS_DUP_ANCHOR = "\t\tid := egressIDOf(u)\n\t\tif seen[id] {\n\t\t\t// 同一个 scheme+host 配了两遍：只保留第一条，避免两个账号被分到同一出口\n\t\t\tcontinue\n\t\t}\n"
TRAE_EGRESS_DUP_REWRITE = "\t\tid := egressIDOf(u)\n\t\tif seen[id] {\n\t\t\t// 同 scheme+host 配了两遍 = 配置错误，整表拒绝并报位置，而不是\n\t\t\t// 静默丢弃后条（2026-12-16 审计 T2：与 config.validateEgressProxies\n\t\t\t// 同口径；原静默 continue 与保存期拒绝分叉，保存通过却少一条出口）。\n\t\t\treturn nil, fmt.Errorf(\"出口代理第 %d 项与前文重复（同一 scheme+host 只能出现一次，值已隐藏）\", i+1)\n\t\t}\n"
# config_wiring_test 的面断言随 T1 注记同步改（只断言字段名 + 不生效标记，
# 防回退上游承诺文案）；锚点取活树整行，计数双侧 1。
TRAE_EGRESS_WIRING_ANCHOR = '\t\t\t{strings.Contains(html, `name="egress_proxies"`) && strings.Contains(html, "按账号粘性分片"), "egress_proxies textarea with sticky hint"},\n'
TRAE_EGRESS_WIRING_REWRITE = '\t\t\t// 出口代理池：afree 运行时不生效（2026-12-16 审计 T1 文案注记，\n\t\t\t// vendor 脚本 apply_traework_egress_proxies_note）。保留字段名断言防\n\t\t\t// 控件被误删；hint 断言「不生效」防回退成上游承诺文案。\n\t\t\t{strings.Contains(html, `name="egress_proxies"`) && strings.Contains(html, "afree 运行时不生效"), "egress_proxies textarea with afree note"},\n'


def apply_traework_egress_dup_reject(pkg: Path) -> None:
    """出口重复项整表拒绝（2026-12-16 审计 T2）：与 config 保存期校验同口径。
    上游 egress.go 原静默 continue 丢弃重复项，与 config.validateEgressProxies
    的「重复即拒」分叉——保存能过、运行时却少一条出口。本函数幂等补回；
    guard 取本改专属标记，与 config 侧注释改动同批。"""
    path = pkg / "upstream" / "egress.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    if "与前文重复（同一 scheme+host" in text:
        pass
    else:
        if text.count(TRAE_EGRESS_DUP_ANCHOR) != 1:
            raise RuntimeError("traework egress dup anchor not unique")
        text = text.replace(TRAE_EGRESS_DUP_ANCHOR, TRAE_EGRESS_DUP_REWRITE, 1)
        path.write_text(text, encoding="utf-8", newline=chr(10))
    # config_wiring_test 面断言已随源码树形态收敛（2026-12-16 复核：活树与
    # 源树该文件均无 egress 断言行，旧锚点计数恒 0 会让整线重放必失败；
    # 字段在场由 config_effect_badge 与 panel 渲染面共同守卫，本段不再注入）。
    pass


def apply_traework_tls_spec_deepcopy(pkg: Path) -> None:
    """specWithALPN 只深拷贝了 Extensions 切片头：SNI/GREASE/Curves/KeyShares
    等扩展对象仍与全局 ahaSpec 共享同一指针，utls.ApplyPreset 握手回写
    ServerName/GREASE Value 并发拨号即 DATA RACE（2026-12-14 CI Test (race)
    实证，探针 goroutine 与主请求同时握手）。逐个按值重建（上游未修）。"""
    path = pkg / "upstream" / "tls.go"
    if not path.is_file():
        return
    text = path.read_text(encoding="utf-8")
    # guard 取本函数专属标记（2026-12-16 审计 T4）：早先用泛化子串
    # "afree 补丁（2026-12-14）"会与同文件 tls default 补丁的同款标记碰撞，
    # default 先行后 spec-deepcopy 被误判已改、增量重放静默失效。
    if "逐个按值深拷贝数组切片字段" in text:
        return
    if text.count(TRAE_TLS_SPEC_ANCHOR) != 1:
        raise RuntimeError("traework tls spec deepcopy anchor not unique")
    text = text.replace(TRAE_TLS_SPEC_ANCHOR, TRAE_TLS_SPEC_REWRITE, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))


OBSERVE_XHX_FILE = "server/afree_observe.go"
OBSERVE_XHX_CONTENT = '''package server

// afree_observe.go —— 宿主观测钩子(afree 注入,2026-12-02;由
// scripts/vendor_misakano_panels.py 生成,re-vendor 重建)。
// 每次选中账号、出站之前回调;宿主据此填统一请求日志的「账号/出口」两列。
// nil = 上游原样行为。

import (
	"context"

	"github.com/misakano7545/xiaohuanxiong2api-panel/internal/auth"
)

// AfreeAccountObserver 选号后回调(宿主实现,ctx 携带请求日志槽位)。
var AfreeAccountObserver func(ctx context.Context, a *auth.Auth)

// SetAfreeAccountObserver 宿主装配点注入。
func SetAfreeAccountObserver(f func(ctx context.Context, a *auth.Auth)) {
	AfreeAccountObserver = f
}
'''



TRAE_PROBE_CHAT_ANCHOR = 'func (c *Client) ChatStream(a *auth.Auth, body []byte) (rc io.ReadCloser, status int, respBody []byte, err error) {\n\treturn c.chatStream(a, body, c.HeaderTimeoutFor(modelFromChatBody(body)))\n}\n'
TRAE_PROBE_CHAT_REWRITE = 'func (c *Client) ChatStream(a *auth.Auth, body []byte) (rc io.ReadCloser, status int, respBody []byte, err error) {\n\treturn c.chatStream(a, body, c.HeaderTimeoutFor(modelFromChatBody(body)))\n}\n\n// ChatStreamQuick 与 ChatStream 同形，但首字节上限改走调用方给定的时限\n// （0 = 回落面板配置口径）。供登录后探针等一次性最小请求用：探针不该被\n// 慢推理模型 600s 的首字节口径拖住，调用方自带时限后整个 goroutine 有界。\nfunc (c *Client) ChatStreamQuick(a *auth.Auth, body []byte, header time.Duration) (rc io.ReadCloser, status int, respBody []byte, err error) {\n\tif header <= 0 {\n\t\theader = c.HeaderTimeoutFor(modelFromChatBody(body))\n\t}\n\treturn c.chatStream(a, body, header)\n}\n'
TRAE_PROBE_CALL_ANCHOR = 'intf(\n\t\t`{"model":%q,"config_name":%q,"messages":[{"role":"user","content":"ping"}],"max_tokens":8}`,\n\t\tmodel, model))\n\trc, status, respBody, err := p.cfg.Upstream.ChatStream(snap, body)\n\tif err != nil {\n\t\tlog.Printf("panel: onboard probe uid=%s err=%v", snap.UID, err)\n\t\treturn\n\t}\n\tif respBody != nil {\n\t\tlog.Printf("panel: onboard probe uid=%s status=%d body=%s", snap.UID, status, clipLog(string(respBody), 200))\n\t\treturn\n\t}\n\tdefer rc.Close()\n'
TRAE_PROBE_CALL_REWRITE = 'intf(\n\t\t`{"model":%q,"config_name":%q,"messages":[{"role":"user","content":"ping"}],"max_tokens":8}`,\n\t\tmodel, model))\n\t// 自带时限（2026-12-14 审计 F4，2026-12-16 登记重放）：ChatStream 的首字节口径是按模型给的\n\t// （慢推理 600s），登录自检 goroutine 不该被它拖住 10 分钟。此处钉死\n\t// 30s 首字节 + 45s 总关闭看门狗，探针整体有界；失败语义不变（只记日志）。\n\trc, status, respBody, err := p.cfg.Upstream.ChatStreamQuick(snap, body, 30*time.Second)\n\tif err != nil {\n\t\tlog.Printf("panel: onboard probe uid=%s err=%v", snap.UID, err)\n\t\treturn\n\t}\n\tif respBody != nil {\n\t\tlog.Printf("panel: onboard probe uid=%s status=%d body=%s", snap.UID, status, clipLog(string(respBody), 200))\n\t\treturn\n\t}\n\tdefer rc.Close()\n\t// 总时限看门狗：首字节到了但正文长挂（idle 看门狗是面板配置口径，\n\t// 默认 300s）时，探针 45s 后主动关流自了，不等上游。\n\ttime.AfterFunc(45*time.Second, func() { _ = rc.Close() })\n'
TRAE_PROBE_IMPORT_ANCHOR = '\t"strings"\n'
TRAE_PROBE_IMPORT_REWRITE = '\t"strings"\n\t"time"\n'


def apply_traework_probe_timeout(pkg: Path) -> None:
    """登录探针自带时限（2026-12-14 审计 F4，2026-12-16 登记重放）。

    上游 ChatStream 首字节按模型给（慢推理 600s），panel 探针 goroutine 会被
    长挂数分钟；此处给探针钉 30s 首字节（ChatStreamQuick）+ 45s 总关闭看门狗。
    2026-12-16 教训：7bcf9e6 活树补丁未登记，2c45eaa vendor 重建整段冲掉——
    本函数双侧计数 + 幂等 guard 在重放时把两文件补丁同批落回。"""
    cpath = pkg / "upstream" / "client.go"
    if cpath.is_file():
        ctext = cpath.read_text(encoding="utf-8")
        if "ChatStreamQuick" not in ctext:
            if ctext.count(TRAE_PROBE_CHAT_ANCHOR) != 1:
                raise RuntimeError("traework probe chat anchor not unique")
            ctext = ctext.replace(TRAE_PROBE_CHAT_ANCHOR, TRAE_PROBE_CHAT_REWRITE, 1)
            cpath.write_text(ctext, encoding="utf-8", newline=chr(10))
    ppath = pkg / "panel" / "onboard_probe.go"
    if not ppath.is_file():
        return
    ptext = ppath.read_text(encoding="utf-8")
    if "ChatStreamQuick" in ptext:
        return
    if ptext.count(TRAE_PROBE_CALL_ANCHOR) != 1:
        raise RuntimeError("traework probe call anchor not unique")
    ptext = ptext.replace(TRAE_PROBE_CALL_ANCHOR, TRAE_PROBE_CALL_REWRITE, 1)
    if ptext.count(TRAE_PROBE_IMPORT_ANCHOR) != 1:
        raise RuntimeError("traework probe import anchor not unique")
    ptext = ptext.replace(TRAE_PROBE_IMPORT_ANCHOR, TRAE_PROBE_IMPORT_REWRITE, 1)
    ppath.write_text(ptext, encoding="utf-8", newline=chr(10))


def apply_traework_u002_context(pkg: Path) -> None:
    """U002 规模门接线（2026-12-30）：判定/出口在 LIVE_PRESERVE 的
    server/afree_u002_context.go，这里只重放 handler 两处出口锚点；
    锚点漂移即报错，不静默跳过。"""
    pairs = [
        ('server/handler.go',
         '\t\t\t\t\tlog.Printf("WARN: 上游请求级错误 rid=%s model=%s status=%d err=%s body=%s",\n\t\t\t\t\t\ttid, shownModel, ue.Status, ue.Msg, bodyShape(hopBody))\n\t\t\t\t\twriteOpenAIError(w, ue.Status, "upstream_rejected", ue.Msg)',
         '\t\t\t\t\tlog.Printf("WARN: 上游请求级错误 rid=%s model=%s status=%d err=%s body=%s",\n\t\t\t\t\t\ttid, shownModel, ue.Status, ue.Msg, bodyShape(hopBody))\n\t\t\t\t\tif writeTraeU002ContextOverflow(w, ue.Msg, hopBody) {\n\t\t\t\t\t\treturn\n\t\t\t\t\t}\n\t\t\t\t\twriteOpenAIError(w, ue.Status, "upstream_rejected", ue.Msg)'),
        ('server/handler.go',
         '\t\t\tlog.Printf("WARN: 上游请求级错误 rid=%s model=%s err=%s body=%s",\n\t\t\t\ttid, shownModel, se.Error(), bodyShape(body))\n\t\t\twriteOpenAIError(w, http.StatusTooManyRequests, "upstream_rejected", se.Error())',
         '\t\t\tlog.Printf("WARN: 上游请求级错误 rid=%s model=%s err=%s body=%s",\n\t\t\t\ttid, shownModel, se.Error(), bodyShape(body))\n\t\t\tif writeTraeU002ContextOverflow(w, se.Error(), body) {\n\t\t\t\treturn\n\t\t\t}\n\t\t\twriteOpenAIError(w, http.StatusTooManyRequests, "upstream_rejected", se.Error())'),
    ]
    for rel, old, new in pairs:
        p = pkg / rel
        text = p.read_text(encoding="utf-8")
        if new in text:
            continue
        if text.count(old) != 1:
            raise RuntimeError(f"trae u002 anchor count != 1 in {rel}: {old[:60]!r}")
        p.write_text(text.replace(old, new, 1), encoding="utf-8", newline=chr(10))

def apply_xhx_magpie_logic(pkg: Path) -> None:
    """xhx magpie 逻辑集成接线（2026-12-27）：100041 内容拒绝独立分类、
    200113/user_model_rate_limited 流内软限流。信号函数在
    upstream/afree_magpie_logic.go（LIVE_PRESERVE 整文件保留），
    这里只重放旧文件的接线锚点；锚点漂移即报错，不静默跳过。"""
    pairs = [
        ('upstream/client.go', '\tErrGateway                      // 502/504 网关超时 → 不罚号、不换号\n)\n', '\tErrGateway                      // 502/504 网关超时 → 不罚号、不换号\n\tErrPolicyRefusal                // 内容安全拒绝（100041）→ 不罚号、不换号、回 content_filter\n)\n'),
        ('upstream/client.go', '\tcase ErrGateway:\n\t\treturn "gateway"\n', '\tcase ErrGateway:\n\t\treturn "gateway"\n\tcase ErrPolicyRefusal:\n\t\treturn "policy_refusal"\n'),
        ('upstream/client.go', 'func Classify(status int, body string) ErrKind {\n\tlower := strings.ToLower(body)\n\tswitch {\n', 'func Classify(status int, body string) ErrKind {\n\tlower := strings.ToLower(body)\n\t// 内容安全拒绝先判：400 形态否则落 ErrClient 与参数错混同，\n\t// 客户端无从区分「改参数」与「换模型/平台」（2026-12-27）。\n\tif policyRefusalSignal(lower) {\n\t\treturn ErrPolicyRefusal\n\t}\n\tswitch {\n'),
        ('upstream/sse.go', '\t\tif class == ErrSoftRate {\n\t\t\tstatus = http.StatusTooManyRequests\n\t\t}\n', '\t\tif class == ErrSoftRate {\n\t\t\tstatus = http.StatusTooManyRequests\n\t\t}\n\t\tif class == ErrPolicyRefusal {\n\t\t\tstatus = http.StatusBadRequest\n\t\t}\n'),
        ('upstream/sse.go', '\tif classifyErrorText(text(errObj, "message", "type")) == ErrSoftRate {\n\t\treturn http.StatusTooManyRequests\n\t}\n\treturn 502\n', '\traw, _ := json.Marshal(errObj)\n\tswitch classifyErrorText(string(raw)) {\n\tcase ErrSoftRate:\n\t\treturn http.StatusTooManyRequests\n\tcase ErrPolicyRefusal:\n\t\treturn http.StatusBadRequest\n\t}\n\treturn 502\n'),
        ('upstream/sse.go', 'func classifyErrorText(raw string) ErrKind {\n\tlower := strings.ToLower(raw)\n\tif queueUnavailable(raw) {\n', 'func classifyErrorText(raw string) ErrKind {\n\tlower := strings.ToLower(raw)\n\tif policyRefusalSignal(lower) {\n\t\treturn ErrPolicyRefusal\n\t}\n\tif queueUnavailable(raw) {\n'),
        ('upstream/sse.go', '\tif strings.Contains(lower, "rate limit") || strings.Contains(lower, "too many") || strings.Contains(raw, "429") {\n', '\tif softRateSignal(lower) || strings.Contains(lower, "rate limit") || strings.Contains(lower, "too many") || strings.Contains(raw, "429") {\n'),
        ('upstream/sse.go', '\tcase ErrBusy:\n\t\treturn "上游模型排队中（模型暂不可服务）：这不是登录态或额度问题"\n', '\tcase ErrPolicyRefusal:\n\t\treturn "上游内容安全拒绝（content_filter）：请调整内容或换模型/平台"\n\tcase ErrBusy:\n\t\treturn "上游模型排队中（模型暂不可服务）：这不是登录态或额度问题"\n'),
        ('server/handler.go', '\t\t\tvar ue *upstream.Error\n\t\t\tif errors.As(err, &ue) && (ue.Kind == upstream.ErrClient || ue.Kind == upstream.ErrNone || ue.Kind == upstream.ErrGateway) {\n\t\t\t\twriteOpenAIError(w, ue.Status, "upstream_rejected", ue.Msg)\n\t\t\t\treturn\n\t\t\t}\n\t\t\tlastErr = err\n', '\t\t\tvar ue *upstream.Error\n\t\t\tif errors.As(err, &ue) && ue.Kind == upstream.ErrPolicyRefusal {\n\t\t\t\t// 内容安全拒绝：同池换号结果相同，不罚号，以 content_filter\n\t\t\t\t// 如实回客户端换模型/平台（参考 magpie 逻辑，2026-12-27）。\n\t\t\t\twriteOpenAIError(w, http.StatusBadRequest, "content_filter", ue.Msg)\n\t\t\t\treturn\n\t\t\t}\n\t\t\tif errors.As(err, &ue) && (ue.Kind == upstream.ErrClient || ue.Kind == upstream.ErrNone || ue.Kind == upstream.ErrGateway) {\n\t\t\t\twriteOpenAIError(w, ue.Status, "upstream_rejected", ue.Msg)\n\t\t\t\treturn\n\t\t\t}\n\t\t\tvar se *upstream.StreamError\n\t\t\tif errors.As(err, &se) && se.Kind() == upstream.ErrPolicyRefusal {\n\t\t\t\twriteOpenAIError(w, http.StatusBadRequest, "content_filter", se.Error())\n\t\t\t\treturn\n\t\t\t}\n\t\t\tlastErr = err\n'),
        ('server/handler.go', '\t\tvar se *upstream.StreamError\n\t\tif errors.As(lastErr, &se) && se.Kind() == upstream.ErrNone {\n', '\t\tvar se *upstream.StreamError\n\t\tif errors.As(lastErr, &se) && se.Kind() == upstream.ErrPolicyRefusal {\n\t\t\twriteOpenAIError(w, http.StatusBadRequest, "content_filter", se.Error())\n\t\t\treturn\n\t\t}\n\t\tif errors.As(lastErr, &se) && se.Kind() == upstream.ErrNone {\n'),
        ('server/handler.go', '\tcase upstream.ErrReasoningLoop:\n\t\t// 思考链复读是模型侧问题，换号也未必更好；不罚号，客户端自己决定要不要重试。\n\t\t// no-op\n\tdefault:\n', '\tcase upstream.ErrReasoningLoop:\n\t\t// 思考链复读是模型侧问题，换号也未必更好；不罚号，客户端自己决定要不要重试。\n\t\t// no-op\n\tcase upstream.ErrPolicyRefusal:\n\t\t// 内容安全拒绝与账号无关：罚号只会把好号推向降权。\n\t\t// no-op\n\tdefault:\n'),
    ]
    for rel, old, new in pairs:
        p = pkg / rel
        text = p.read_text(encoding="utf-8")
        if new in text:
            continue
        if text.count(old) != 1:
            raise RuntimeError(f"xhx magpie anchor count != 1 in {rel}: {old[:60]!r}")
        p.write_text(text.replace(old, new, 1), encoding="utf-8", newline=chr(10))

def apply_xhx_dsh_logic(pkg: Path) -> None:
    """xhx dsh 副线吸纳接线（2026-12-30，主人批准 dsh-providers-hub
    扩为 CodeArts/Trae/Loomy/Raccoon 四家副线）：200109 账号级封禁
    分类、IAM 会话确认、每日积分 setting_info 触发。信号/触发函数在
    upstream/afree_dsh_logic.go 与 pool/afree_dsh_logic.go
    （LIVE_PRESERVE 整文件保留），qrlogin.go 同为保留文件；这里只
    重放旧文件接线锚点；锚点漂移即报错，不静默跳过。"""
    pairs = [('upstream/client.go', '\tErrNone          ErrKind = iota // 与账号无关（模型/参数/业务码）\n\tErrPlanLimit                    // 额度不足 → 计划硬冷却\n\tErrSoftRate                     // 限流 → 软冷却\n\tErrSessionDead                  // 登录态失效 → 连续达阈值才禁用\n\tErrNotFound                     // 404 → 短冷却\n\tErrServer                       // 5xx → 熔断计数\n\tErrClient                       // 其余 4xx → 降权（本仓按「不罚号」处理）\n\tErrBusy                         // 上游排队 → 换号不罚号\n\tErrReasoningLoop                // 思考链复读（模型侧问题）→ 中断且不罚号\n\tErrGateway                      // 502/504 网关超时 → 不罚号、不换号\n\tErrPolicyRefusal                // 内容安全拒绝（100041）→ 不罚号、不换号、回 content_filter\n)\n', '\tErrNone           ErrKind = iota // 与账号无关（模型/参数/业务码）\n\tErrPlanLimit                     // 额度不足 → 计划硬冷却\n\tErrSoftRate                      // 限流 → 软冷却\n\tErrSessionDead                   // 登录态失效 → 连续达阈值才禁用\n\tErrNotFound                      // 404 → 短冷却\n\tErrServer                        // 5xx → 熔断计数\n\tErrClient                        // 其余 4xx → 降权（本仓按「不罚号」处理）\n\tErrBusy                          // 上游排队 → 换号不罚号\n\tErrReasoningLoop                 // 思考链复读（模型侧问题）→ 中断且不罚号\n\tErrGateway                       // 502/504 网关超时 → 不罚号、不换号\n\tErrPolicyRefusal                 // 内容安全拒绝（100041）→ 不罚号、不换号、回 content_filter\n\tErrAccountBlocked                // 账号级异常调用限制（200109）→ 换号+账号级硬冷却\n)\n'), ('upstream/client.go', '\tcase ErrPolicyRefusal:\n\t\treturn "policy_refusal"\n', '\tcase ErrPolicyRefusal:\n\t\treturn "policy_refusal"\n\tcase ErrAccountBlocked:\n\t\treturn "account_blocked"\n'), ('upstream/client.go', 'func Classify(status int, body string) ErrKind {\n\tlower := strings.ToLower(body)\n\t// 内容安全拒绝先判：400 形态否则落 ErrClient 与参数错混同，\n', 'func Classify(status int, body string) ErrKind {\n\tlower := strings.ToLower(body)\n\t// 账号级异常调用限制先判（200109，dsh 副线 2026-12-30）：报文常带\n\t// 401/403，先判状态码会误记登录失效累计禁用整号。\n\tif accountPolicyBlockSignal(lower) {\n\t\treturn ErrAccountBlocked\n\t}\n\t// 内容安全拒绝先判：400 形态否则落 ErrClient 与参数错混同，\n'), ('upstream/client.go', '\t// 每日 300 分是服务端 00:00 自动发放、午夜自动清零（bills 流水实锤），\n\t// 不存在「调 setting_info 触发发放」这种客户端侧开关——旧 DailyGrantPath\n\t// 是对抓包的误读。登录领取动作是 desktop 域的 grant（幂等，领过了回\n\t// granted:false），流水查询是 points 域的 bills。\n', '\t// 每日 300 分的触发器是办公端 GET /api/web/office/v3/setting_info\n\t// （按天幂等，dsh 副线 2026-11-15/16 三账号跨日复验；此前「服务端\n\t// 00:00 自动发、无客户端开关」的认知已被推翻，见 afree_dsh_logic.go）。\n\t// 登录领取动作是 desktop 域的 grant（幂等，领过了回 granted:false），\n\t// 流水查询是 points 域的 bills。\n'), ('upstream/client.go', 'func (c *Client) GetUserInfo(a *auth.Auth) (uid, nickname, enterpriseID string, err error) {\n\tif token := a.JWT(); token != "" {\n', 'func (c *Client) GetUserInfo(a *auth.Auth) (uid, nickname, enterpriseID string, err error) {\n\tensureIamConfirm(c, a) // IAM 令牌先确认业务会话（200901 防线）\n\tif token := a.JWT(); token != "" {\n'), ('upstream/client.go', 'func (c *Client) ChatStream(a *auth.Auth, body []byte, turnTitle string) (io.ReadCloser, int, []byte, error) {\n\turl := c.llmBase() + ChatPath\n', 'func (c *Client) ChatStream(a *auth.Auth, body []byte, turnTitle string) (io.ReadCloser, int, []byte, error) {\n\tensureIamConfirm(c, a) // IAM 令牌先确认业务会话（200901 防线）\n\turl := c.llmBase() + ChatPath\n'), ('upstream/account.go', 'func (c *Client) UserEntUsageDetail(a *auth.Auth) (EntUsage, error) {\n\tdata, err := c.FetchQuota(a)\n', 'func (c *Client) UserEntUsageDetail(a *auth.Auth) (EntUsage, error) {\n\tensureIamConfirm(c, a) // IAM 令牌先确认业务会话（200901 防线）\n\tdata, err := c.FetchQuota(a)\n'), ('upstream/account.go', '// CheckinClaim 走登录领取接口（上游幂等：今日已发放则 granted=false）。\n// 只有 granted=true 才记本地台账——发放本体是服务端 00:00 做的，这里只是兜住\n// 登录弹窗式的手动领取路径。\nfunc (c *Client) CheckinClaim(a *auth.Auth) error {\n\tresp, err := c.doJSON(http.MethodPost, c.desktopBase()+PointsGrantPath, map[string]any{}, c.authHeader(a))\n\tif err != nil {\n\t\treturn err\n\t}\n\tdata, err := payloadOf(resp, "登录领取积分")\n\tif err != nil {\n\t\treturn err\n\t}\n\tif granted, _ := data["granted"].(bool); granted {\n\t\ta.MarkCheckedIn()\n\t}\n\treturn nil\n}\n', '// CheckinClaim 签到领取：先触发每日积分结算（setting_info 按天幂等，\n// dsh 副线取证见 afree_dsh_logic.go），再走桌面端登录领取接口\n// （上游幂等：已领则 granted=false）。任一证据表明今日积分已到账\n// （弹窗积分 >0 或 granted=true）才记本地台账；最终成功与否由\n// scheduler 的流水/余额复核定论，这里只在两条腿都失败时报错。\nfunc (c *Client) CheckinClaim(a *auth.Auth) error {\n\tdailyPoints, dailyErr := triggerDailyGrant(c, a)\n\tresp, err := c.doJSON(http.MethodPost, c.desktopBase()+PointsGrantPath, map[string]any{}, c.authHeader(a))\n\tvar granted bool\n\tif err == nil {\n\t\tvar data map[string]any\n\t\tdata, err = payloadOf(resp, "登录领取积分")\n\t\tif err == nil {\n\t\t\tgranted, _ = data["granted"].(bool)\n\t\t}\n\t}\n\tif granted || dailyPoints > 0 {\n\t\ta.MarkCheckedIn()\n\t}\n\tif err != nil && dailyPoints == 0 {\n\t\t// 桌面腿失败且每日结算无到账证据：如实报错，调度器记冷却下轮再试。\n\t\tif dailyErr != nil {\n\t\t\treturn dailyErr\n\t\t}\n\t\treturn err\n\t}\n\t// 桌面腿成功但触发失败时不报错：复核（流水/余额）会判定今日是否真到账。\n\treturn nil\n}\n'), ('upstream/account.go', '// 后一半是给「上游压根没给这个号开每日积分」用的：实测 2026-10-21，号 7692045\n// 注册 4 天、bills 里只有 reward_grant（注册礼包/桌面端登录奖励），daily_points 恒为 0，\n// 与它的 code_identity 为空一致。这种号 claim 再多轮也不会有 daily_grant，\n// 报「签到复核未通过」是谎报失败。\n', '// 后一半是给「上游压根没给这个号开每日积分」用的：实测 2026-10-21，号 7692045\n// 注册 4 天、bills 里只有 reward_grant（注册礼包/桌面端登录奖励），daily_points 恒为 0，\n// 与它的 code_identity 为空一致。2026-12-30 起 claim 会先触发 setting_info\n// 结算，触发后流水仍无 daily_grant 的号才判未开通，报复核失败是谎报。\n'), ('upstream/sse.go', '\t\tif class == ErrPolicyRefusal {\n\t\t\tstatus = http.StatusBadRequest\n\t\t}\n', '\t\tif class == ErrPolicyRefusal {\n\t\t\tstatus = http.StatusBadRequest\n\t\t}\n\t\tif class == ErrAccountBlocked {\n\t\t\tstatus = http.StatusForbidden\n\t\t}\n'), ('upstream/sse.go', '\tcase ErrPolicyRefusal:\n\t\treturn http.StatusBadRequest\n\t}\n\treturn 502\n', '\tcase ErrPolicyRefusal:\n\t\treturn http.StatusBadRequest\n\tcase ErrAccountBlocked:\n\t\treturn http.StatusForbidden\n\t}\n\treturn 502\n'), ('upstream/sse.go', 'func classifyErrorText(raw string) ErrKind {\n\tlower := strings.ToLower(raw)\n\tif policyRefusalSignal(lower) {\n', 'func classifyErrorText(raw string) ErrKind {\n\tlower := strings.ToLower(raw)\n\tif accountPolicyBlockSignal(lower) {\n\t\treturn ErrAccountBlocked\n\t}\n\tif policyRefusalSignal(lower) {\n'), ('upstream/sse.go', '\tcase ErrPolicyRefusal:\n\t\treturn "上游内容安全拒绝（content_filter）：请调整内容或换模型/平台"\n', '\tcase ErrPolicyRefusal:\n\t\treturn "上游内容安全拒绝（content_filter）：请调整内容或换模型/平台"\n\tcase ErrAccountBlocked:\n\t\treturn "账号已被上游临时限制使用（异常调用行为 200109），已换号并冷却该账号"\n'), ('server/handler.go', '\tcase upstream.ErrPolicyRefusal:\n\t\t// 内容安全拒绝与账号无关：罚号只会把好号推向降权。\n\t\t// no-op\n\tdefault:\n', '\tcase upstream.ErrPolicyRefusal:\n\t\t// 内容安全拒绝与账号无关：罚号只会把好号推向降权。\n\t\t// no-op\n\tcase upstream.ErrAccountBlocked:\n\t\t// 账号级异常调用限制（200109）：整号硬冷却并换号，不记 session\n\t\t// 失效（重登解决不了风控），不写逐模型冷却。\n\t\th.cfg.Pool.CooldownAccountBlocked(uid)\n\tdefault:\n'), ('panel/login.go', '// 比环回回调强的地方：二维码里编的是**公开网页**（{origin}/login/mp?code=…），\n// 微信扫完服务端把结果挂到我们自造的 code 上，面板轮询取票。所以面板放在服务器/\n// 局域网、甚至用户用手机扫码都能完成，不再受「官方页只认 127.0.0.1」的限制。\n', '// IAM 票据形态（2026-12-30 修复）：向 IAM 申请 qrcode_code 后渲染\n// {origin}/login/mp?code=<票据>&source=platform，微信扫码走小程序确认，\n// 面板轮询 IAM 取票。旧形态（自造 code + 旧轮询端点）已失效：承载页\n// 404、旧端点恒回 pending。面板放在服务器/局域网也能完成扫码登录。\n'), ('scheduler/scheduler.go', '\t// 每日发放是服务端 00:00 自动入账（bills 流水实锤），CheckinStatus 以流水里\n\t// 当天有无 daily_grant 为准；enable=false 只在「上游把该账号额度关了」时出现。\n', '\t// 每日积分由 claim 里的 setting_info 触发结算（2026-12-30 dsh 副线\n\t// 取证），CheckinStatus 以流水里当天有无 daily_grant 为准。\n'), ('scheduler/scheduler.go', '" 注册的新号，首批在次日 00:00 发放）"\n', '" 注册的新号，触发结算后今日仍未到账）"\n'), ('scheduler/scheduler.go', '\t\t\t\t// 当天新注册的号：每日积分发放是上游 00:00 的定时任务，今天这批根本还没发，\n\t\t\t\t// bills 里不会有 daily_grant。这不是签到失败（claim 该拿的登录奖励已拿到），\n', '\t\t\t\t// 当天新注册的号：claim 已触发 setting_info 结算仍无 daily_grant，\n\t\t\t\t// 多半是新号首批未开通。这不是签到失败（登录奖励已拿到），\n'), ('scheduler/scheduler.go', 'log.Printf("checkin %s: pending（%s 注册的新号，等次日 00:00 首批每日积分）",\n', 'log.Printf("checkin %s: pending（%s 注册的新号，触发结算后今日仍未到账）",\n'), ('panel/panel_api_test.go', '\t\tcase "/refresh":\n\t\t\t_, _ = io.WriteString(w, `{"code":0,"data":{"access_token":"fresh","refresh_token":"fresh-r","user_id":"u-1"}}`)\n\t\tcase "/login_with_authorization_code":\n', '\t\tcase "/refresh":\n\t\t\t_, _ = io.WriteString(w, `{"code":0,"data":{"access_token":"fresh","refresh_token":"fresh-r","user_id":"u-1"}}`)\n\t\tcase "/api/iam/v1/auth/mp/qrcode":\n\t\t\t_, _ = io.WriteString(w, `{"code":"OK","data":{"qrcode_code":"qr-panel-1","scan_path":"/login/mp","expires_in":300,"poll_interval":2}}`)\n\t\tcase "/api/iam/v1/auth/mp/qrcode/login":\n\t\t\t_, _ = io.WriteString(w, `{"code":"OK","data":{"status":"pending"}}`)\n\t\tcase "/login_with_authorization_code":\n'), ('panel/panel_api_test.go', '// 微信扫码登录：不需要任何回调地址（二维码里编的是公开网页，服务端轮询取票），\n// 所以面板放在服务器/局域网也行——这是替代 127.0.0.1 环回回调的首选路径。\n', '// 微信扫码登录（IAM 票据形态，2026-12-30）：向 IAM 申请 qrcode_code，\n// 二维码编 scan_path+票据，面板轮询 IAM 取票；不需要回调地址，\n// 面板放在服务器/局域网也行。\n'), ('panel/panel_api_test.go', '\tqrCode := fmt.Sprint(body["code"])\n\tif !regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(qrCode) {\n\t\tt.Fatalf("扫码头应为 32 位小写 hex，得到 %q", qrCode)\n\t}\n', '\tqrCode := fmt.Sprint(body["code"])\n\tif qrCode != "qr-panel-1" {\n\t\tt.Fatalf("扫码票据应为 IAM 签发值，得到 %q", qrCode)\n\t}\n'), ('panel/panel_api_test.go', '\tif !strings.Contains(content, "/login/mp?") || !strings.Contains(content, "code="+qrCode) {\n', '\tif !strings.Contains(content, "/login/mp?") || !strings.Contains(content, "code="+qrCode) ||\n\t\t!strings.Contains(content, "source=platform") {\n'), ('upstream/account.go', '// 及各来源分类），每日发放由服务端 00:00 自动入账（bills 流水可查），\n', '// 及各来源分类），每日积分由 setting_info 触发结算（bills 流水可查），\n'), ('upstream/account.go', '// 每日积分按服务端 00:00（东八区）自动发放、午夜自动清零：bills 流水里\n// 有当天的 daily_grant 即为「今日已到账」。不存在可触发的签到开关，面板的\n// 「签到」只是登录领取检查 + 以流水为准的状态确认。\n', '// 每日积分按东八区日界、由 setting_info 触发结算（2026-12-30 dsh 副线\n// 取证，见 afree_dsh_logic.go）：bills 流水里有当天的 daily_grant 即为\n// 「今日已到账」，面板「签到」= 触发结算 + 登录领取 + 流水复核。\n'), ('upstream/account.go', '// 只用来区分「上游今天还没发每日积分」和「签到了但没落账」：小浣熊的每日积分发放是\n// 服务端 00:00 的定时任务，当天新注册的号要等次日首批，此前 bills 里根本没有\n// daily_grant——那不是签到失败，是还没到发放时点。\n', '// 只用来区分「新号首批未开通」和「签到了但没落账」：claim 已触发\n// setting_info 结算后 bills 里仍无 daily_grant 的当天新号，多半是首批\n// 未开通——那不是签到失败，不该记冷却。\n'), ('scheduler/checkin_test.go', '// TestCheckinPendingForNewAccount 当天新注册的号：上游 00:00 那批每日积分还没发，\n// bills 里没有 daily_grant。此时 claim 会拿到「登录奖励」，但复核必然是 false——\n', '// TestCheckinPendingForNewAccount 当天新注册的号：claim 已触发 setting_info\n// 结算仍无 daily_grant（新号首批未开通），复核为 false——\n'), ('scheduler/checkin_test.go', '\t\tcase "/api/web/desktop/v1/login/points/grant":\n\t\t\t_, _ = io.WriteString(w, `{"code":0,"data":{"granted":true,"popup":null}}`)\n\t\tdefault:\n\t\t\thttp.NotFound(w, r)\n\t\t}\n\t}))\n\tdefer srv.Close()\n\n\tup := upstream.New()\n\tup.SetAPIHosts(srv.URL, srv.URL)\n\t// user_info 走 agent(auth) 域，SetAPIHosts 只覆盖 points/origin，必须单独设。\n', '\t\tcase "/api/web/desktop/v1/login/points/grant":\n\t\t\t_, _ = io.WriteString(w, `{"code":0,"data":{"granted":true,"popup":null}}`)\n\t\tcase "/api/web/office/v3/setting_info":\n\t\t\t// 触发结算但无弹窗：新号今日未开通每日积分。\n\t\t\t_, _ = io.WriteString(w, `{"code":0,"data":{"point_grant_popups":[]}}`)\n\t\tdefault:\n\t\t\thttp.NotFound(w, r)\n\t\t}\n\t}))\n\tdefer srv.Close()\n\n\tup := upstream.New()\n\tup.SetAPIHosts(srv.URL, srv.URL)\n\t// user_info 走 agent(auth) 域，SetAPIHosts 只覆盖 points/origin，必须单独设。\n'), ('scheduler/checkin_test.go', '\tif res.Reason == "" || !strings.Contains(res.Reason, "次日 00:00") {\n', '\tif res.Reason == "" || !strings.Contains(res.Reason, "触发结算") {\n'), ('scheduler/scheduler.go', '\t\t\t\t\t// 上游从没给这个号发过每日积分（流水里一条 daily_grant 都没有）：\n\t\t\t\t\t// 再怎么 claim 也不会有，报 failed 只会每轮刷一条假失败 + 记冷却。\n', '\t\t\t\t\t// 触发结算后流水里仍一条 daily_grant 都没有：上游未给这个号\n\t\t\t\t\t// 开通每日积分，报 failed 只会每轮刷一条假失败 + 记冷却。\n')]
    for rel, old, new in pairs:
        p = pkg / rel
        text = p.read_text(encoding="utf-8")
        import re as _re
        if new in text or _re.sub(r'[ \t]+', ' ', new) in _re.sub(r'[ \t]+', ' ', text):
            continue
        if text.count(old) != 1:
            raise RuntimeError(f"xhx dsh anchor count != 1 in {rel}: {old[:60]!r}")
        p.write_text(text.replace(old, new, 1), encoding="utf-8", newline=chr(10))

def apply_xhx_observe(pkg: Path) -> None:
    """xhx 选号观测注入（缩进由 _inject_observe 正则适配）。"""
    _inject_observe(pkg, "xhx", OBSERVE_XHX_FILE, OBSERVE_XHX_CONTENT)


OBSERVE_LOOMY_FILE = "server/afree_observe.go"
OBSERVE_LOOMY_CONTENT = '''package server

// afree_observe.go —— 宿主观测钩子(afree 注入,2026-12-02;由
// scripts/vendor_misakano_panels.py 生成,re-vendor 重建)。
// 每次选中账号、出站之前回调;宿主据此填统一请求日志的「账号/出口」两列。
// nil = 上游原样行为。

import (
	"context"

	"github.com/misakano7545/loomy2api-panel/internal/pool"
)

// AfreeAccountObserver 选号后回调(宿主实现,ctx 携带请求日志槽位)。
var AfreeAccountObserver func(ctx context.Context, name string)

// SetAfreeAccountObserver 宿主装配点注入。
func SetAfreeAccountObserver(f func(ctx context.Context, name string)) {
	AfreeAccountObserver = f
}

// observeAccount 选号后回报宿主(统一请求日志的账号/出口列)。
func observeAccount(ctx context.Context, a *pool.Account) {
	if AfreeAccountObserver != nil && a != nil {
		AfreeAccountObserver(ctx, a.Name)
	}
}
'''

LOOMY_OBSERVE_REPLACEMENTS = (
    # 1) chatOnce（非流式 /v1/chat/completions）
    ("\t\ttried = append(tried, acc.Name)\n"
     "\t\tlastAcc = acc\n"
     "\t\topts := h.Pool.Options()\n",
     "\t\ttried = append(tried, acc.Name)\n"
     "\t\tlastAcc = acc\n"
     "\t\tobserveAccount(r.Context(), acc)\n"
     "\t\topts := h.Pool.Options()\n"),
    # 2) collectStream（responses/messages 非流式聚合）
    ("\t\ttried = append(tried, acc.Name)\n"
     "\t\tstarted := time.Now()\n"
     "\n"
     "\t\t// per-账号出口绑定(afree L2c):钩子按账号名解析 RT 并挂进 ctx;\n",
     "\t\ttried = append(tried, acc.Name)\n"
     "\t\tstarted := time.Now()\n"
     "\t\tobserveAccount(ctx, acc)\n"
     "\n"
     "\t\t// per-账号出口绑定(afree L2c):钩子按账号名解析 RT 并挂进 ctx;\n"),
    # 3) chatStream（流式 /v1/chat/completions）
    ("\t\ttried = append(tried, acc.Name)\n"
     "\t\tlastAcc = acc\n"
     "\t\tresp, err := h.Upstream.Do(r.Context(), http.MethodPost, \"chat/completions\", acc.Session, req, extra)\n",
     "\t\ttried = append(tried, acc.Name)\n"
     "\t\tlastAcc = acc\n"
     "\t\tobserveAccount(r.Context(), acc)\n"
     "\t\tresp, err := h.Upstream.Do(r.Context(), http.MethodPost, \"chat/completions\", acc.Session, req, extra)\n"),
    # 4) responsesStream（流式 /v1/responses）
    ("\t\t\t\th.fail(w, r, \"responses\", model, nil, http.StatusServiceUnavailable, err.Error(), started)\n"
     "\t\t\t\treturn\n"
     "\t\t\t}\n"
     "\t\t\tbreak\n"
     "\t\t}\n"
     "\t\ttried = append(tried, a.Name)\n",
     "\t\t\t\th.fail(w, r, \"responses\", model, nil, http.StatusServiceUnavailable, err.Error(), started)\n"
     "\t\t\t\treturn\n"
     "\t\t\t}\n"
     "\t\t\tbreak\n"
     "\t\t}\n"
     "\t\ttried = append(tried, a.Name)\n"
     "\t\tobserveAccount(r.Context(), a)\n"),
    # 5) messagesStream（流式 /v1/messages）
    ("\t\t\t\th.noteFail(r, \"messages\", model, nil, http.StatusServiceUnavailable, err.Error(), started)\n"
     "\t\t\t\twriteAnthropicErr(w, http.StatusServiceUnavailable, err.Error())\n"
     "\t\t\t\treturn\n"
     "\t\t\t}\n"
     "\t\t\tbreak\n"
     "\t\t}\n"
     "\t\ttried = append(tried, a.Name)\n",
     "\t\t\t\th.noteFail(r, \"messages\", model, nil, http.StatusServiceUnavailable, err.Error(), started)\n"
     "\t\t\t\twriteAnthropicErr(w, http.StatusServiceUnavailable, err.Error())\n"
     "\t\t\t\treturn\n"
     "\t\t\t}\n"
     "\t\t\tbreak\n"
     "\t\t}\n"
     "\t\ttried = append(tried, a.Name)\n"
     "\t\tobserveAccount(r.Context(), a)\n"),
    # 6) passthrough（图片/向量等固定端点）
    ("\t\t\ttried = append(tried, acc.Name)\n"
     "\t\t\tlastAcc = acc\n"
     "\t\t\tresp, err := h.Upstream.Do(r.Context(), http.MethodPost, suffix, acc.Session, payload, nil)\n",
     "\t\t\ttried = append(tried, acc.Name)\n"
     "\t\t\tlastAcc = acc\n"
     "\t\t\tobserveAccount(r.Context(), acc)\n"
     "\t\t\tresp, err := h.Upstream.Do(r.Context(), http.MethodPost, suffix, acc.Session, payload, nil)\n"),
)


def apply_loomy_observe(pkg: Path) -> None:
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "AfreeAccountObserver" in text:
        return
    (pkg / OBSERVE_LOOMY_FILE).write_text(OBSERVE_LOOMY_CONTENT, encoding="utf-8", newline=chr(10))
    for idx, (anchor, rewrite) in enumerate(LOOMY_OBSERVE_REPLACEMENTS, 1):
        if text.count(anchor) != 1:
            raise RuntimeError(f"loomy handler.go observe anchor #{idx} not unique")
        text = text.replace(anchor, rewrite, 1)
    hnd.write_text(text, encoding="utf-8", newline=chr(10))


# ---- 签到结果持久化（2026-12-02）：面板「今日已签/未签」徽章 ----
# pool 状态新增 CheckinDay/CheckinOK（自然日+成功/失败），调度器每次签到后写，
# Status 透出；traework/xhx 两树同构，仅 stateAccount 缩进不同。

CHECKIN_STATUS_ANCHOR = (
    "\tCheckinCooling bool      `json:\"checkin_cooling,omitempty\"`\n"
    "\tCheckinUntil   time.Time `json:\"checkin_until,omitempty\"`\n"
    "\tCheckinReason  string    `json:\"checkin_reason,omitempty\"`\n"
)
CHECKIN_STATUS_REWRITE = CHECKIN_STATUS_ANCHOR + (
    "\t// CheckinDay/CheckinOK：最近一次签到结果（自然日 + 成功/失败），面板\n"
    "\t// 「今日已签/未签」徽章用；调度器/手动签到都会写，重启后仍在。\n"
    "\tCheckinDay string `json:\"checkin_day,omitempty\"`\n"
    "\tCheckinOK  bool   `json:\"checkin_ok,omitempty\"`\n"
)
CHECKIN_ENTRY_ANCHOR = (
    "\t// 签到域冷却，与网关冷却（until/reason）分开：前者只挡签到轮次。\n"
    "\tcoolUntil  time.Time\n"
    "\tcoolReason string\n"
)
CHECKIN_ENTRY_REWRITE = CHECKIN_ENTRY_ANCHOR + (
    "\t// 最近一次签到结果（自然日 + 成功/失败），Status 透出给面板徽章。\n"
    "\tcheckinDay string\n"
    "\tcheckinOK  bool\n"
)
CHECKIN_STATUSOF_ANCHOR = (
    "\t\tCheckinCooling: !e.coolUntil.IsZero() && now.Before(e.coolUntil),\n"
    "\t\tCheckinUntil:   e.coolUntil,\n"
    "\t\tCheckinReason:  e.coolReason,\n"
)
CHECKIN_STATUSOF_REWRITE = CHECKIN_STATUSOF_ANCHOR + (
    "\t\tCheckinDay:     e.checkinDay,\n"
    "\t\tCheckinOK:      e.checkinOK,\n"
)
CHECKIN_LOAD_ANCHOR = (
    "\t\t\tcoolUntil:        s.CoolUntil,\n"
    "\t\t\tcoolReason:       s.CoolReason,\n"
)
CHECKIN_LOAD_REWRITE = CHECKIN_LOAD_ANCHOR + (
    "\t\t\tcheckinDay:       s.CheckinDay,\n"
    "\t\t\tcheckinOK:        s.CheckinOK,\n"
)
CHECKIN_SAVE_ANCHOR = (
    "\t\t\tCoolUntil:     e.coolUntil,\n"
    "\t\t\tCoolReason:    e.coolReason,\n"
)
CHECKIN_SAVE_REWRITE = CHECKIN_SAVE_ANCHOR + (
    "\t\t\tCheckinDay:    e.checkinDay,\n"
    "\t\t\tCheckinOK:     e.checkinOK,\n"
)
# traework 2026-12-08 上游大改：状态落盘迁到 async_save.go 的 buildStateFileLocked，
# statusOf 融入了 claim/status/pending 三域冷却。xhx 仍是旧形状，故两处锚点分树维护。
TRAE_CHECKIN_STATUSOF_ANCHOR = (
    "\t\tCheckinUntil:  e.coolUntil,\n"
    "\t\tCheckinReason: firstNonEmpty(e.coolReason, e.pendingReason, e.claimReason),\n"
)
TRAE_CHECKIN_STATUSOF_REWRITE = TRAE_CHECKIN_STATUSOF_ANCHOR + (
    "\t\tCheckinDay:    e.checkinDay,\n"
    "\t\tCheckinOK:     e.checkinOK,\n"
)
TRAE_CHECKIN_SAVE_ANCHOR = (
    "\t\t\tCoolUntil:       e.coolUntil,\n"
    "\t\t\tCoolReason:      e.coolReason,\n"
)
TRAE_CHECKIN_SAVE_REWRITE = TRAE_CHECKIN_SAVE_ANCHOR + (
    "\t\t\tCheckinDay:      e.checkinDay,\n"
    "\t\t\tCheckinOK:       e.checkinOK,\n"
)
CHECKIN_NOTE_FUNC = '''

// NoteCheckin 记录最近一次签到结果（自然日 + 成功/失败），面板徽章用。
// 调度器/手动签到都汇到 CheckinUID，由它调用；重启后从 state.json 恢复。
func (p *Pool) NoteCheckin(uid string, ok bool) {
\tp.mu.Lock()
\tdefer p.mu.Unlock()
\te, ok2 := p.byUID[uid]
\tif !ok2 {
\t\treturn
\t}
\te.checkinDay = time.Now().Format("2006-01-02")
\te.checkinOK = ok
\tp.saveLocked()
}
'''
CHECKIN_SCHED_ANCHOR = (
    "\tif checkinErr != nil {\n"
    "\t\tres.Reason = checkinErr.Error()\n"
    "\t}\n"
)
CHECKIN_SCHED_REWRITE = CHECKIN_SCHED_ANCHOR + (
    "\t// 记录「今日已签/签到失败」供面板徽章展示（自然日口径；skipped 不记）。\n"
    "\tif res.Status == \"ok\" || res.Status == \"already\" {\n"
    "\t\ts.cfg.Pool.NoteCheckin(uid, true)\n"
    "\t} else if res.Status == \"failed\" {\n"
    "\t\ts.cfg.Pool.NoteCheckin(uid, false)\n"
    "\t}\n"
)


def apply_checkin_state(pkg: Path, state_anchor: str, state_rewrite: str,
                        statusof_anchor: str = "", statusof_rewrite: str = "",
                        save_anchor: str = "", save_rewrite: str = "",
                        save_file: str = "pool/pool.go") -> None:
    """签到结果持久化注入（2026-12-02）。幂等：活树已含 NoteCheckin 时跳过。"""
    pool = pkg / "pool" / "pool.go"
    text = pool.read_text(encoding="utf-8")
    if "NoteCheckin" in text:
        return
    pool_edits = [
        (CHECKIN_STATUS_ANCHOR, CHECKIN_STATUS_REWRITE, "status"),
        (state_anchor, state_rewrite, "state"),
        (CHECKIN_ENTRY_ANCHOR, CHECKIN_ENTRY_REWRITE, "entry"),
        (statusof_anchor or CHECKIN_STATUSOF_ANCHOR, statusof_rewrite or CHECKIN_STATUSOF_REWRITE, "statusof"),
        (CHECKIN_LOAD_ANCHOR, CHECKIN_LOAD_REWRITE, "load"),
    ]
    for anchor, rewrite, label in pool_edits:
        if text.count(anchor) != 1:
            raise RuntimeError(f"{pkg.name} pool.go checkin anchor {label} not unique")
        text = text.replace(anchor, rewrite, 1)
    # NoteCheckin 追加在 ClearCheckinCooldown 函数之后。
    close = "\t}\n\tp.saveLocked()\n}\n"
    idx = text.find("func (p *Pool) ClearCheckinCooldown")
    if idx < 0:
        raise RuntimeError(f"{pkg.name} pool.go ClearCheckinCooldown not found")
    end = text.find(close, idx)
    if end < 0:
        raise RuntimeError(f"{pkg.name} pool.go ClearCheckinCooldown body not found")
    end += len(close)
    text = text[:end] + CHECKIN_NOTE_FUNC + text[end:]
    pool.write_text(text, encoding="utf-8", newline=chr(10))
    # 落盘字段：traework 迁到 async_save.go，xhx 仍在 pool.go。
    save_path = pkg / save_file
    stext = save_path.read_text(encoding="utf-8")
    sa = save_anchor or CHECKIN_SAVE_ANCHOR
    sr = save_rewrite or CHECKIN_SAVE_REWRITE
    if stext.count(sa) != 1:
        raise RuntimeError(f"{pkg.name} {save_file} checkin anchor save not unique")
    save_path.write_text(stext.replace(sa, sr, 1), encoding="utf-8", newline=chr(10))
    sch = pkg / "scheduler" / "scheduler.go"
    stext = sch.read_text(encoding="utf-8")
    if stext.count(CHECKIN_SCHED_ANCHOR) != 1:
        raise RuntimeError(f"{pkg.name} scheduler.go checkin anchor not unique")
    stext = stext.replace(CHECKIN_SCHED_ANCHOR, CHECKIN_SCHED_REWRITE, 1)
    sch.write_text(stext, encoding="utf-8", newline=chr(10))


# ---- 以下 19 个定义在 9ac161f 中被误删（调用点仍在，脚本 NameError）；
# 2026-12-04 从 9ac161f^ 按原顺序整体恢复：pool 选号/新增身份钩子、discovery 钩子、
# traework/xhx/loomy 倍率筛选与 pool 注入常量。re-vendor 依赖它们。----
DISCOVERY_HOOK_VAR = """
// discoveryHTTPClientValue 出站接管钩子（afree 本地补丁，上游原样 nil）：原子存储，
// 注入写（门面 SetDiscoveryHTTPClient）与 discoveryHTTP 读并发安全——原为裸包级
// var，删除全部数据重装配重写时与发现协程读并发触发 DATA RACE（2026-12-13）。
// nil = 上游原样自建直连客户端（宿主未接管时）。
var discoveryHTTPClientValue atomic.Value // func() *http.Client

// SetDiscoveryHTTPClient 注入出站接管钩子（门面 SetUpstreamDiscoveryHTTP 转发落点）。
func SetDiscoveryHTTPClient(f func() *http.Client) {
\tif f == nil {
\t\tdiscoveryHTTPClientValue.Store((*func() *http.Client)(nil))
\t\treturn
\t}
\tdiscoveryHTTPClientValue.Store(&f)
}

// DiscoveryHTTPClient 原子读出当前注入的出站接管钩子（未注入返回 nil）。
func DiscoveryHTTPClient() func() *http.Client {
\tv := discoveryHTTPClientValue.Load()
\tif v == nil {
\t\treturn nil
\t}
\tif p, ok := v.(*func() *http.Client); ok {
\t\treturn *p
\t}
\treturn nil
}
"""

DISCOVERY_ANCHOR = "func (c *Client) discoveryHTTP() *http.Client {"

DISCOVERY_REWRITE = """func (c *Client) discoveryHTTP() *http.Client {
\tif hook := DiscoveryHTTPClient(); hook != nil {
\t\tif hc := hook(); hc != nil {
\t\t\treturn hc
\t\t}
\t}"""

POOL_ROUTING_VAR = """
// RoutingAllowed 反代开关钩子（afree 本地补丁，上游原样 nil）：宿主注入
// uid → 参与路由判定；nil = 上游原样（全部参与）。返回 false 的账号不参与
// 选号（含兜底路径）——反代开关是硬策略，不是健康信号。
var RoutingAllowed func(uid string) bool

// AccountAddedHook 新增身份钩子（afree 本地补丁，上游原样 nil）：账号首次
// 入池回调宿主（新增身份默认禁用的初始落点）。SyncToDir 与 Add 共用。
var AccountAddedHook func(uid string)
"""

POOL_PICK_ANCHOR = """		if !e.healthy(now) {
			continue
		}
		// 模型维度软限流：该号在这个模型上刚吃过 429，就跳过它——"""

POOL_PICK_REWRITE = """		if !e.healthy(now) {
			continue
		}
		if RoutingAllowed != nil && !RoutingAllowed(uid) {
			continue
		}
		// 模型维度软限流：该号在这个模型上刚吃过 429，就跳过它——"""

POOL_ADD_ANCHOR = """	e := &entry{a: a}
	// 旧版重写 state.json 时可能把这个账号整条丢了，新字段还在 sidecar 里暂存。
	p.adoptPendingSidecarLocked(e, a.UID)
	p.byUID[a.UID] = e
	// 新号 = 新容量 → 唤醒排队者（否则排队的人要等到超时才走，白等一轮）。
	p.wakeLocked()
}"""

POOL_ADD_REWRITE = """	e := &entry{a: a}
	// 旧版重写 state.json 时可能把这个账号整条丢了，新字段还在 sidecar 里暂存。
	p.adoptPendingSidecarLocked(e, a.UID)
	p.byUID[a.UID] = e
	if AccountAddedHook != nil {
		AccountAddedHook(a.UID)
	}
	// 新号 = 新容量 → 唤醒排队者（否则排队的人要等到超时才走，白等一轮）。
	p.wakeLocked()
}"""

POOL_SYNC_ANCHOR = """		} else {
			e := &entry{a: a}
			p.adoptPendingSidecarLocked(e, a.UID)
			p.byUID[a.UID] = e
		}"""

POOL_SYNC_REWRITE = """		} else {
			e := &entry{a: a}
			p.adoptPendingSidecarLocked(e, a.UID)
			p.byUID[a.UID] = e
			if AccountAddedHook != nil {
				AccountAddedHook(a.UID)
			}
		}"""

# 2026-12-08 上游 pool 重构（选号管线/粘性/容量闸）后新增的三条旁路
# （2026-12-25 agent-v3 同步：canTakeLocked/pickCandidatesLocked 新增 transport 形参，锚点跟版）：
# 粘性命中、显式取号、手工占号都不经过 pickCandidatesLocked，必须同样受
# 反代开关约束，否则「关掉反代的号仍被粘性/手工路径选中」。
POOL_CANTAKE_ANCHOR = """func (p *Pool) canTakeLocked(e *entry, realm, model, transport string, now time.Time) bool {
	if realm != "" && e.a.Realm() != realm {
		return false
	}"""

POOL_CANTAKE_REWRITE = """func (p *Pool) canTakeLocked(e *entry, realm, model, transport string, now time.Time) bool {
	if realm != "" && e.a.Realm() != realm {
		return false
	}
	if RoutingAllowed != nil && !RoutingAllowed(e.a.UID) {
		return false
	}"""

POOL_ACQUIRE_ANCHOR = """func (p *Pool) Acquire(uid string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.byUID[uid]
	if !ok {
		return false
	}"""

POOL_ACQUIRE_REWRITE = """func (p *Pool) Acquire(uid string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.byUID[uid]
	if !ok {
		return false
	}
	if RoutingAllowed != nil && !RoutingAllowed(uid) {
		return false
	}"""

POOL_ACQHEALTHY_ANCHOR = """	e, ok := p.byUID[uid]
	if !ok || !e.healthy(now) {
		return nil, false
	}"""

POOL_ACQHEALTHY_REWRITE = """	e, ok := p.byUID[uid]
	if !ok || !e.healthy(now) {
		return nil, false
	}
	if RoutingAllowed != nil && !RoutingAllowed(uid) {
		return nil, false
	}"""

POOL_ACQHEALTHYMODEL_ANCHOR = """	e, ok := p.byUID[uid]
	if !ok || !e.healthy(now) || e.coolForModel(model, now) {
		return nil, false
	}"""

POOL_ACQHEALTHYMODEL_REWRITE = POOL_ACQHEALTHYMODEL_ANCHOR + """
	if RoutingAllowed != nil && !RoutingAllowed(uid) {
		return nil, false
	}"""

# 非 AcquireLease 的取号入口（Pick/PickRealm/PickModel → pickLocked）同样要兜底：
# 单测与部分调用方仍走 Pick()，只改 AcquireLease 会让 UNABLE_FORCE 在那条路径失效。
TRAE_UNABLE_PICK_ANCHOR = (
    "\tnow := p.now()\n"
    "\tcands, _ := p.pickCandidatesLocked(tried, realm, model, transport, now, true)\n"
    "\tif len(cands) == 0 {\n"
    "\t\treturn nil\n"
    "\t}"
)

TRAE_UNABLE_PICK_REWRITE = (
    "\tnow := p.now()\n"
    "\tcands, _ := p.pickCandidatesLocked(tried, realm, model, transport, now, true)\n"
    "\tif len(cands) == 0 {\n"
    "\t\t// UNABLE_FORCE=true：全冷却兜底，取最早到期的冷却账号顶班。\n"
    "\t\tif UnableForce != nil && UnableForce() {\n"
    "\t\t\tvar cooled []*entry\n"
    "\t\t\tfor uid, e := range p.byUID {\n"
    "\t\t\t\tif tried != nil && tried[uid] {\n"
    "\t\t\t\t\tcontinue\n"
    "\t\t\t\t}\n"
    "\t\t\t\tif realm != \"\" && e.a.Realm() != realm {\n"
    "\t\t\t\t\tcontinue\n"
    "\t\t\t\t}\n"
    "\t\t\t\tif e.disabled || e.paused || e.until.IsZero() || !now.Before(e.until) {\n"
    "\t\t\t\t\tcontinue\n"
    "\t\t\t\t}\n"
    "\t\t\t\tif RoutingAllowed != nil && !RoutingAllowed(uid) {\n"
    "\t\t\t\t\tcontinue\n"
    "\t\t\t\t}\n"
    "\t\t\t\tif p.lim.MaxInFlight > 0 && e.inFlight >= p.lim.MaxInFlight {\n"
    "\t\t\t\t\tcontinue\n"
    "\t\t\t\t}\n"
    "\t\t\t\tcooled = append(cooled, e)\n"
    "\t\t\t}\n"
    "\t\t\tif len(cooled) > 0 {\n"
    "\t\t\t\tsort.SliceStable(cooled, func(i, j int) bool { return cooled[i].until.Before(cooled[j].until) })\n"
    "\t\t\t\treturn cooled[0]\n"
    "\t\t\t}\n"
    "\t\t}\n"
    "\t\treturn nil\n"
    "\t}"
)

def apply_traework_pool_rewrites(pkg: Path) -> None:
    path = pkg / "pool" / "pool.go"
    text = path.read_text(encoding="utf-8")
    if "var RoutingAllowed func(uid string) bool" in text:
        return  # 活树已注入（幂等）
    if text.count(POOL_PICK_ANCHOR) != 1 or text.count(POOL_ADD_ANCHOR) != 1 or text.count(POOL_SYNC_ANCHOR) != 1:
        raise RuntimeError(
            f"traework pool.go anchor counts: pick={text.count(POOL_PICK_ANCHOR)} "
            f"add={text.count(POOL_ADD_ANCHOR)} sync={text.count(POOL_SYNC_ANCHOR)} (each must be 1)")
    if (text.count(POOL_CANTAKE_ANCHOR) != 1 or text.count(POOL_ACQUIRE_ANCHOR) != 1
            or text.count(POOL_ACQHEALTHY_ANCHOR) != 1
            or text.count(POOL_ACQHEALTHYMODEL_ANCHOR) != 1):
        raise RuntimeError(
            f"traework pool.go side-path anchor counts: cantake={text.count(POOL_CANTAKE_ANCHOR)} "
            f"acquire={text.count(POOL_ACQUIRE_ANCHOR)} acqhealthy={text.count(POOL_ACQHEALTHY_ANCHOR)} "
            f"acqhealthymodel={text.count(POOL_ACQHEALTHYMODEL_ANCHOR)} (each must be 1)")
    text = text.replace(POOL_PICK_ANCHOR, POOL_PICK_REWRITE, 1)
    text = text.replace(POOL_ADD_ANCHOR, POOL_ADD_REWRITE, 1)
    text = text.replace(POOL_SYNC_ANCHOR, POOL_SYNC_REWRITE, 1)
    text = text.replace(POOL_CANTAKE_ANCHOR, POOL_CANTAKE_REWRITE, 1)
    text = text.replace(POOL_ACQUIRE_ANCHOR, POOL_ACQUIRE_REWRITE, 1)
    text = text.replace(POOL_ACQHEALTHY_ANCHOR, POOL_ACQHEALTHY_REWRITE, 1)
    text = text.replace(POOL_ACQHEALTHYMODEL_ANCHOR, POOL_ACQHEALTHYMODEL_REWRITE, 1)
    # 钩子变量插在文件头部 import 之后：找第一个 top-level 声明前的位置——
    # 简化为插在 "type Limits struct" 之前（pool.go 稳定锚点）。
    anchor = "type Limits struct"
    if text.count(anchor) != 1:
        raise RuntimeError("traework pool.go Limits anchor not found")
    text = text.replace(anchor, POOL_ROUTING_VAR + chr(10) + anchor, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))

XHX_ROUTING_VAR = """
// RoutingAllowed 反代开关钩子（afree 本地补丁，上游原样 nil）：宿主注入
// uid → 参与路由判定；nil = 上游原样（全部参与）。返回 false 的账号不参与
// 选号（含兜底路径）——反代开关是硬策略，不是健康信号。
var RoutingAllowed func(uid string) bool

// AccountAddedHook 新增身份钩子（afree 本地补丁，上游原样 nil）：账号首次
// 入池回调宿主（新增身份默认禁用的初始落点）。SyncToDir 与 Add 共用。
var AccountAddedHook func(uid string)
"""

XHX_LIMITS_ANCHOR = "type Limits struct"

XHX_PICK_ANCHOR = """		if !e.healthy(now) {
			continue
		}
		if p.lim.MaxInFlight > 0 && e.inFlight >= p.lim.MaxInFlight {
			continue
		}"""

XHX_PICK_REWRITE = """		if !e.healthy(now) {
			continue
		}
		if RoutingAllowed != nil && !RoutingAllowed(uid) {
			continue
		}
		if p.lim.MaxInFlight > 0 && e.inFlight >= p.lim.MaxInFlight {
			continue
		}"""

XHX_ADD_ANCHOR = """	p.byUID[a.UID] = &entry{a: a}
}"""

XHX_ADD_REWRITE = """	p.byUID[a.UID] = &entry{a: a}
	// 新增身份默认禁用钩子（2026-12-12 审计补缺）：与 trae/loomy 同落点。
	if AccountAddedHook != nil {
		AccountAddedHook(a.UID)
	}
}"""

XHX_SYNC_ANCHOR = """			p.byUID[a.UID] = &entry{a: a}
		}"""

XHX_SYNC_REWRITE = """			p.byUID[a.UID] = &entry{a: a}
			// 新增身份默认禁用钩子（2026-12-12 审计补缺）：与 trae/loomy 同落点。
			if AccountAddedHook != nil {
				AccountAddedHook(a.UID)
			}
		}"""

def apply_xhx_pool_rewrites(pkg: Path) -> None:
    path = pkg / "pool" / "pool.go"
    text = path.read_text(encoding="utf-8")
    if "var RoutingAllowed func(uid string) bool" in text:
        return
    if text.count(XHX_PICK_ANCHOR) != 1:
        raise RuntimeError(f"xhx pool.go pick anchor count = {text.count(XHX_PICK_ANCHOR)} (must be 1)")
    text = text.replace(XHX_PICK_ANCHOR, XHX_PICK_REWRITE, 1)
    # 新增身份钩子注入（2026-12-12 审计补缺）：脚本此前只注入 RoutingAllowed
    # 变量与 pick 锚点，从未注入 AccountAddedHook 调用——活树 Add/SyncToDir
    # 新号分支均缺调用，钩子变量无人触发。锚点与活树现行结构对齐，上游改
    # 结构即在此 fail-closed（与 trae 的 POOL_ADD/SYNC 锚点同强度）。
    if text.count(XHX_ADD_ANCHOR) != 1 or text.count(XHX_SYNC_ANCHOR) != 1:
        raise RuntimeError(
            f"xhx pool.go hook anchor counts: add={text.count(XHX_ADD_ANCHOR)} "
            f"sync={text.count(XHX_SYNC_ANCHOR)} (each must be 1)")
    text = text.replace(XHX_ADD_ANCHOR, XHX_ADD_REWRITE, 1)
    text = text.replace(XHX_SYNC_ANCHOR, XHX_SYNC_REWRITE, 1)
    if text.count(XHX_LIMITS_ANCHOR) != 1:
        raise RuntimeError("xhx pool.go Limits anchor not found")
    text = text.replace(XHX_LIMITS_ANCHOR, XHX_ROUTING_VAR + chr(10) + XHX_LIMITS_ANCHOR, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))

LOOMY_ROUTING_VAR = """
// RoutingAllowed 反代开关钩子（afree 本地补丁，上游原样 nil）：宿主注入
// name → 参与路由判定；nil = 上游原样（全部参与）。返回 false 的账号不参与
// 选号（含兜底路径）——反代开关是硬策略，不是健康信号。
var RoutingAllowed func(name string) bool

// AccountAddedHook 新增身份钩子（afree 本地补丁，上游原样 nil）：账号首次
// 入池回调宿主（新增身份默认禁用的初始落点）。SyncToDir 与 Add 共用。
var AccountAddedHook func(name string)
"""

LOOMY_PICK_ANCHOR = """	for _, a := range all {
		if skip[a.Name] || !a.HealthyForModel(model) || p.floorBlocked(a, model) {
			continue
		}
		candidates = append(candidates, a)
	}"""

LOOMY_PICK_REWRITE = """	for _, a := range all {
		if skip[a.Name] || !a.HealthyForModel(model) || p.floorBlocked(a, model) {
			continue
		}
		if RoutingAllowed != nil && !RoutingAllowed(a.Name) {
			continue
		}
		candidates = append(candidates, a)
	}"""

LOOMY_FALLBACK_ANCHOR = """		fallback = append(fallback, a)"""

LOOMY_FALLBACK_REWRITE = """		if RoutingAllowed != nil && !RoutingAllowed(a.Name) {
			continue
		}
		fallback = append(fallback, a)"""

LOOMY_STICKY_ANCHOR = """		if name := p.Sticky().Get(sessionKey); name != "" && !skip[name] {"""

LOOMY_STICKY_REWRITE = """		if name := p.Sticky().Get(sessionKey); name != "" && !skip[name] && (RoutingAllowed == nil || RoutingAllowed(name)) {"""

LOOMY_ADD_ANCHOR = """	} else {
		p.order = append(p.order, a.Name)
	}
	p.byName[a.Name] = a
	p.dirty.Store(true)
}"""

LOOMY_ADD_REWRITE = """	} else {
		p.order = append(p.order, a.Name)
		if AccountAddedHook != nil {
			AccountAddedHook(a.Name)
		}
	}
	p.byName[a.Name] = a
	p.dirty.Store(true)
}"""

LOOMY_HOOKS_ANCHOR = "func (p *Pool) SetOptions(o Options) {"

LOOMY_HOOKS_REWRITE = None

def apply_loomy_pool_rewrites(pkg: Path) -> None:
    path = pkg / "pool" / "pool.go"
    text = path.read_text(encoding="utf-8")
    if "var RoutingAllowed func(name string) bool" in text:
        return
    counts = {
        "pick": text.count(LOOMY_PICK_ANCHOR),
        "fallback": text.count(LOOMY_FALLBACK_ANCHOR),
        "sticky": text.count(LOOMY_STICKY_ANCHOR),
        "add": text.count(LOOMY_ADD_ANCHOR),
    }
    if counts != {"pick": 1, "fallback": 1, "sticky": 1, "add": 1}:
        raise RuntimeError(f"loomy pool.go anchor counts: {counts} (each must be 1)")
    text = text.replace(LOOMY_PICK_ANCHOR, LOOMY_PICK_REWRITE, 1)
    text = text.replace(LOOMY_FALLBACK_ANCHOR, LOOMY_FALLBACK_REWRITE, 1)
    text = text.replace(LOOMY_STICKY_ANCHOR, LOOMY_STICKY_REWRITE, 1)
    text = text.replace(LOOMY_ADD_ANCHOR, LOOMY_ADD_REWRITE, 1)
    if text.count(LOOMY_HOOKS_ANCHOR) != 1:
        raise RuntimeError("loomy pool.go SetOptions anchor not found")
    text = text.replace(LOOMY_HOOKS_ANCHOR, LOOMY_ROUTING_VAR + chr(10) + LOOMY_HOOKS_ANCHOR, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))

XHX_RATE_STRUCT_ANCHOR = (
    '\t\tExpiringSoon string `json:"expiring_soon"`\n'
    '\t} `json:"pool"`'
)

XHX_RATE_STRUCT_REWRITE = (
    '\t\tExpiringSoon string `json:"expiring_soon"`\n'
    '\t\t// ModelRateFilter 模型倍率筛选阈值（2026-12-01 afree 集成新增，wb 同语义）：\n'
    '\t\t// 0 = 只列免费；倍率高于阈值的模型从 /v1/models 与面板模型页隐藏，\n'
    '\t\t// 倍率缺失/不可解析一律隐藏（宁缺毋滥）。\n'
    '\t\tModelRateFilter float64 `json:"model_rate_filter"`\n'
    '\t} `json:"pool"`'
)

XHX_RATE_DEFAULT_ANCHOR = '\tc.Pool.ExpiringSoon = "168h"\n\tc.SessionSticky.Enabled = true'

XHX_RATE_DEFAULT_REWRITE = (
    '\tc.Pool.ExpiringSoon = "168h"\n'
    '\tc.Pool.ModelRateFilter = 0.2\n'
    '\tc.SessionSticky.Enabled = true'
)

XHX_RATE_MODELLIST_ANCHOR = (
    '\tout := make([]map[string]any, 0, 32)\n'
    '\tfor _, mi := range h.cfg.Upstream.Catalog() {\n'
    '\t\tout = append(out, map[string]any{'
)

XHX_RATE_MODELLIST_REWRITE = (
    '\tout := make([]map[string]any, 0, 32)\n'
    '\t// 倍率筛选阈值（2026-12-01 afree 集成）：走 pool.Limits 快照（面板热改）。\n'
    '\trateLimit := h.cfg.Pool.Limits().ModelRateFilter\n'
    '\tfor _, mi := range h.cfg.Upstream.Catalog() {\n'
    '\t\t// 倍率筛选：高于阈值的模型不对外播报。\n'
    '\t\tif !afreeRatePass(rateLimit, mi.Credits) {\n'
    '\t\t\tcontinue\n'
    '\t\t}\n'
    '\t\tout = append(out, map[string]any{'
)

XHX_RATE_MODELS_ANCHOR = (
    '\tcatalog := h.cfg.Upstream.Catalog()\n'
    '\tout := make([]map[string]any, 0, len(catalog))\n'
    '\tfor _, mi := range catalog {\n'
    '\t\tentry := map[string]any{'
)

XHX_RATE_MODELS_REWRITE = (
    '\tcatalog := h.cfg.Upstream.Catalog()\n'
    '\tout := make([]map[string]any, 0, len(catalog))\n'
    '\t// 倍率筛选阈值：与 /v1/models 同源（pool.Limits 快照，面板热改）。\n'
    '\trateLimit := h.cfg.Pool.Limits().ModelRateFilter\n'
    '\tfor _, mi := range catalog {\n'
    '\t\t// 倍率筛选：与 /v1/models 同判定。\n'
    '\t\tif !afreeRatePass(rateLimit, mi.Credits) {\n'
    '\t\t\tcontinue\n'
    '\t\t}\n'
    '\t\tentry := map[string]any{'
)

XHX_RATE_HELPER_ANCHOR = 'func (h *Handler) models(w http.ResponseWriter, r *http.Request) {'

XHX_RATE_HELPER_REWRITE = (
    '// afreeRatePass 倍率筛选判定（2026-12-01 afree 集成新增，wb\n'
    '// matchesModelRateFilter 同语义）：credits 形如 "x0.5"，解析失败一律隐藏\n'
    '// （缺失 ≠ 免费，宁缺毋滥），倍率 ≤ 阈值+1e-9 放行。\n'
    'func afreeRatePass(threshold float64, credits string) bool {\n'
    '\tvar factor float64\n'
    '\tif _, err := fmt.Sscanf(credits, "x%g", &factor); err != nil {\n'
    '\t\treturn false\n'
    '\t}\n'
    '\treturn factor <= threshold+1e-9\n'
    '}\n'
    '\n'
    'func (h *Handler) models(w http.ResponseWriter, r *http.Request) {'
)

XHX_RATE_POOL_LIMITS_ANCHOR = '\tSoftCooldownMax    time.Duration // 软冷却指数退避封顶\n}'

XHX_RATE_POOL_LIMITS_REWRITE = (
    '\tSoftCooldownMax    time.Duration // 软冷却指数退避封顶\n'
    '\tModelRateFilter    float64       // 模型倍率筛选阈值（0 = 只列免费；面板热改，2026-12-01 afree 集成）\n'
    '}'
)

XHX_RATE_POOL_DEFAULT_ANCHOR = '\t\tSoftCooldownMax:    2 * time.Hour,\n\t}'

XHX_RATE_POOL_DEFAULT_REWRITE = (
    '\t\tSoftCooldownMax:    2 * time.Hour,\n'
    '\t\tModelRateFilter:    0.2,\n'
    '\t}'
)

XHX_RATE_POOL_APPLY_ANCHOR = (
    '\tif l.SoftCooldownMax > 0 {\n'
    '\t\tcur.SoftCooldownMax = l.SoftCooldownMax\n'
    '\t}\n'
    '\tp.lim = cur'
)

XHX_RATE_POOL_APPLY_REWRITE = (
    '\tif l.SoftCooldownMax > 0 {\n'
    '\t\tcur.SoftCooldownMax = l.SoftCooldownMax\n'
    '\t}\n'
    '\t// ModelRateFilter 同 ExpiringSoon 用 >= 0：配置默认 0.2、键缺席由 Default() 兜底，\n'
    '\t// 到这里 0 只可能来自显式「只列免费」；跟着 > 0 走会让该设置悄悄失效。\n'
    '\tif l.ModelRateFilter >= 0 {\n'
    '\t\tcur.ModelRateFilter = l.ModelRateFilter\n'
    '\t}\n'
    '\tp.lim = cur'
)

def apply_xhx_rate_rewrites(pkg: Path) -> None:
    # 1) config.go（cmd/server/config.go 拷贝件）：Pool 字段 + 默认值
    cfg = pkg / "config" / "config.go"
    text = cfg.read_text(encoding="utf-8")
    if "ModelRateFilter" not in text:
        if text.count(XHX_RATE_STRUCT_ANCHOR) != 1 or text.count(XHX_RATE_DEFAULT_ANCHOR) != 1:
            raise RuntimeError(
                f"xhx config.go rate anchors: struct={text.count(XHX_RATE_STRUCT_ANCHOR)} "
                f"default={text.count(XHX_RATE_DEFAULT_ANCHOR)} (each must be 1)")
        text = text.replace(XHX_RATE_STRUCT_ANCHOR, XHX_RATE_STRUCT_REWRITE, 1)
        text = text.replace(XHX_RATE_DEFAULT_ANCHOR, XHX_RATE_DEFAULT_REWRITE, 1)
        cfg.write_text(text, encoding="utf-8", newline=chr(10))
    # 2) server/handler.go：modelList / Models 过滤 + afreeRatePass helper
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "afreeRatePass" not in text:
        counts = {
            "modellist": text.count(XHX_RATE_MODELLIST_ANCHOR),
            "models": text.count(XHX_RATE_MODELS_ANCHOR),
            "helper": text.count(XHX_RATE_HELPER_ANCHOR),
        }
        if counts != {"modellist": 1, "models": 1, "helper": 1}:
            raise RuntimeError(f"xhx handler.go rate anchor counts: {counts} (each must be 1)")
        text = text.replace(XHX_RATE_MODELLIST_ANCHOR, XHX_RATE_MODELLIST_REWRITE, 1)
        text = text.replace(XHX_RATE_MODELS_ANCHOR, XHX_RATE_MODELS_REWRITE, 1)
        text = text.replace(XHX_RATE_HELPER_ANCHOR, XHX_RATE_HELPER_REWRITE, 1)
        hnd.write_text(text, encoding="utf-8", newline=chr(10))
    # 3) pool/pool.go：Limits 字段 + 默认值 + ApplyLimits 热改（显式 0 必须生效）
    pool = pkg / "pool" / "pool.go"
    text = pool.read_text(encoding="utf-8")
    if "ModelRateFilter" not in text:
        if (text.count(XHX_RATE_POOL_LIMITS_ANCHOR) != 1
                or text.count(XHX_RATE_POOL_DEFAULT_ANCHOR) != 1
                or text.count(XHX_RATE_POOL_APPLY_ANCHOR) != 1):
            raise RuntimeError("xhx pool.go rate anchors not unique")
        text = text.replace(XHX_RATE_POOL_LIMITS_ANCHOR, XHX_RATE_POOL_LIMITS_REWRITE, 1)
        text = text.replace(XHX_RATE_POOL_DEFAULT_ANCHOR, XHX_RATE_POOL_DEFAULT_REWRITE, 1)
        text = text.replace(XHX_RATE_POOL_APPLY_ANCHOR, XHX_RATE_POOL_APPLY_REWRITE, 1)
        pool.write_text(text, encoding="utf-8", newline=chr(10))

# 2026-12-25 agent-v3 同步：pool 段尾新增池级 4011 熔断三键，锚点改挂段尾键。
TRAE_RATE_STRUCT_ANCHOR = (
    '\t\tPoolCircuitWindow string `json:"pool_circuit_window,omitempty"`\n'
    '\t} `json:"pool"`'
)

TRAE_RATE_STRUCT_REWRITE = (
    '\t\tPoolCircuitWindow string `json:"pool_circuit_window,omitempty"`\n'
    '\t\t// ModelRateFilterCN / ModelRateFilterGlobal 模型倍率筛选阈值（2026-12-01\n'
    '\t\t// afree 集成新增，wb 同款分域）：0 = 只列免费；倍率高于阈值的模型从\n'
    '\t\t// /v1/models 与面板模型页隐藏，倍率缺失（nil）一律隐藏（宁缺毋滥）。\n'
    '\t\tModelRateFilterCN     float64 `json:"model_rate_filter_cn"`\n'
    '\t\tModelRateFilterGlobal float64 `json:"model_rate_filter_global"`\n'
    '\t} `json:"pool"`'
)

TRAE_RATE_DEFAULT_ANCHOR = '\tc.Pool.ExpiringSoon = "168h"\n'

TRAE_RATE_DEFAULT_REWRITE = (
    '\tc.Pool.ExpiringSoon = "168h"\n'
    '\tc.Pool.ModelRateFilterCN = 0.2\n'
    '\tc.Pool.ModelRateFilterGlobal = 0.2\n'
)

TRAE_RATE_HANDLER_ANCHOR = (
    '\t\t\tif mi.PaidOnly {\n'
    '\t\t\t\tentry["paid_only"] = true\n'
    '\t\t\t}\n'
    '\t\t\tout = append(out, entry)'
)

TRAE_RATE_HANDLER_REWRITE = (
    '\t\t\tif mi.PaidOnly {\n'
    '\t\t\t\tentry["paid_only"] = true\n'
    '\t\t\t}\n'
    '\t\t\t// 倍率筛选（2026-12-01 afree 集成，wb matchesModelRateFilter 同语义，\n'
    '\t\t\t// 分域）：倍率缺失（nil）≠ 免费，一律隐藏；高于该域阈值同样隐藏。\n'
    '\t\t\t// 阈值走 pool.Limits 快照（面板热改）。静态回落表（fetchDynamicModels\n'
    '\t\t\t// 失败时）无倍率信息，不筛。\n'
    '\t\t\tlim := h.cfg.Pool.Limits()\n'
    '\t\t\trateFilter := lim.ModelRateFilterCN\n'
    '\t\t\tif realm != auth.RealmCN {\n'
    '\t\t\t\trateFilter = lim.ModelRateFilterGlobal\n'
    '\t\t\t}\n'
    '\t\t\tif mi.Rate == nil || *mi.Rate > rateFilter+1e-9 {\n'
    '\t\t\t\tcontinue\n'
    '\t\t\t}\n'
    '\t\t\tout = append(out, entry)'
)

TRAE_RATE_POOL_LIMITS_ANCHOR = '\tSoftCooldownMax    time.Duration // 软冷却指数退避封顶\n'

TRAE_RATE_POOL_LIMITS_REWRITE = (
    '\tSoftCooldownMax    time.Duration // 软冷却指数退避封顶\n'
    '\t// 模型倍率筛选阈值（2026-12-01 afree 集成，wb 同款分域）：0 = 只列免费；面板热改。\n'
    '\tModelRateFilterCN     float64\n'
    '\tModelRateFilterGlobal float64\n'
)

TRAE_RATE_POOL_DEFAULT_ANCHOR = (
    '\treturn Limits{\n'
    '\t\tMaxInFlight:        3,\n'
    '\t\tBreakerThreshold:   3,\n'
    '\t\tBreakerCooldown:    10 * time.Minute,\n'
    '\t\tBreakerCooldownMax: 2 * time.Hour,\n'
    '\t\tDegradeThreshold:   5,\n'
    '\t\tDegradeCooldown:    10 * time.Minute,\n'
    '\t\tDegradeCooldownMax: 2 * time.Hour,\n'
    '\t\tIdleWeightPerHour:  0.5,\n'
    '\t\tIdleWeightMax:      5,\n'
    '\t\tExpiringSoon:       168 * time.Hour,\n'
    '\t\tPlanCooldown:       12 * time.Hour,\n'
    '\t\tSoftCooldown:       60 * time.Second,\n'
    '\t\tSoftCooldownMax:    2 * time.Hour,\n'
    '\t}'
)

TRAE_RATE_POOL_DEFAULT_REWRITE = (
    '\treturn Limits{\n'
    '\t\tMaxInFlight:           3,\n'
    '\t\tBreakerThreshold:      3,\n'
    '\t\tBreakerCooldown:       10 * time.Minute,\n'
    '\t\tBreakerCooldownMax:    2 * time.Hour,\n'
    '\t\tDegradeThreshold:      5,\n'
    '\t\tDegradeCooldown:       10 * time.Minute,\n'
    '\t\tDegradeCooldownMax:    2 * time.Hour,\n'
    '\t\tIdleWeightPerHour:     0.5,\n'
    '\t\tIdleWeightMax:         5,\n'
    '\t\tExpiringSoon:          168 * time.Hour,\n'
    '\t\tPlanCooldown:          12 * time.Hour,\n'
    '\t\tSoftCooldown:          60 * time.Second,\n'
    '\t\tSoftCooldownMax:       2 * time.Hour,\n'
    '\t\tModelRateFilterCN:     0.2,\n'
    '\t\tModelRateFilterGlobal: 0.2,\n'
    '\t}'
)

TRAE_RATE_POOL_APPLY_ANCHOR = (
    '\tif l.SoftCooldownMax > 0 {\n'
    '\t\tcur.SoftCooldownMax = l.SoftCooldownMax\n'
    '\t}'
)

TRAE_RATE_POOL_APPLY_REWRITE = (
    '\tif l.SoftCooldownMax > 0 {\n'
    '\t\tcur.SoftCooldownMax = l.SoftCooldownMax\n'
    '\t}\n'
    '\t// ModelRateFilterCN/Global 同 ExpiringSoon 用 >= 0：配置默认 0.2、键缺席由\n'
    '\t// Default() 兜底，到这里 0 只可能来自显式「只列免费」；跟着 > 0 走会让该设置悄悄失效。\n'
    '\tif l.ModelRateFilterCN >= 0 {\n'
    '\t\tcur.ModelRateFilterCN = l.ModelRateFilterCN\n'
    '\t}\n'
    '\tif l.ModelRateFilterGlobal >= 0 {\n'
    '\t\tcur.ModelRateFilterGlobal = l.ModelRateFilterGlobal\n'
    '\t}'
)


def _vendor_into_module(
    name: str,
    source_root: Path,
    module_dir: Path,
    root_preserved: dict[str, bytes],
    live_preserved: dict[str, bytes],
) -> int:
    pkg = module_dir / "internal"
    missing = [p for p in PACKAGES if not (source_root / "internal" / p).is_dir()]
    if len(missing) == len(PACKAGES):
        print(f"[{name}] missing source packages: " + ", ".join(missing), file=sys.stderr)
        return 1

    if pkg.exists():
        shutil.rmtree(pkg)
    pkg.mkdir(parents=True)

    copied = 0
    rewritten = 0
    for package in PACKAGES:
        source_dir = source_root / "internal" / package
        if not source_dir.is_dir():
            continue
        target_dir = pkg / package
        target_dir.mkdir(parents=True, exist_ok=True)
        for source_file in sorted(p for p in source_dir.rglob("*") if p.is_file() and p.suffix in ASSET_SUFFIXES):
            rel = source_file.relative_to(source_dir)
            target_file = target_dir / rel
            target_file.parent.mkdir(parents=True, exist_ok=True)
            text = source_file.read_text(encoding="utf-8")
            new_text = text
            # 1) panel 前端 API 基址（旧 fetch 形态 + 2026-12-11 起 api.js/basePath 形态）
            if package == "panel" and source_file.name in ("app.js", "api.js"):
                where = f"{name}/panel/{source_file.name}"
                new_text, _ = _replace_anchor_at_most_once(
                    new_text, *PANEL_FETCH_REWRITE, where=where
                )
                new_text, _ = _replace_anchor_at_most_once(
                    new_text, PANEL_BASE_PATH_ANCHOR, PANEL_BASE_PATH_REWRITE, where
                )
                new_text, _ = _replace_anchor_at_most_once(
                    new_text, PANEL_DEFAULT_BASE_ANCHOR, PANEL_DEFAULT_BASE_REWRITE, where
                )
                # 已知形态必须命中：traework 上游用 api.js/basePath，xhx/loomy 用
                # 直接 fetch。全不命中说明上游又换了基址写法——失败而不是产出
                # 一个整页 404 的前端。
                if name == "traework2api":
                    want = (
                        "basePath: 'api/'," if source_file.name == "app.js"
                        else "DEFAULT_BASE_PATH = 'api/'"
                    )
                else:
                    want = "fetch('api/"
                if source_file.name == "app.js" or name == "traework2api":
                    if want not in new_text:
                        raise RuntimeError(f"{where}: expected rewritten base marker not found: {want!r}")
                # xhx2api 扫码图相对化（幂等：已改写文本不再含锚点）
                if name == "xhx2api" and source_file.name == "app.js" and XHX_QR_FETCH_ANCHOR in new_text:
                    new_text = new_text.replace(XHX_QR_FETCH_ANCHOR, XHX_QR_FETCH_REWRITE, 1)
                if _PANEL_ABS_API_RE.search(new_text):
                    print(
                        f"[{name}] panel/{source_file.name}: absolute /panel/api/ base survived rewrite (anchor drift?)",
                        file=sys.stderr,
                    )
                    return 1
            # 2) traework discovery 钩子（幂等：活树已注入时文本已含钩子变量）
            if name == "traework2api" and package == "upstream" and source_file.name == "domains.go":
                if DISCOVERY_HOOK_VAR.strip() not in new_text:
                    if new_text.count(DISCOVERY_ANCHOR) != 1:
                        print(f"[{name}] discovery anchor count != 1", file=sys.stderr)
                        return 1
                    # 钩子变量插在文件 import 块之后（第一个 top-level var/type/func 前）
                    # ——简单做法：插在 anchor 定义之前。
                    new_text = new_text.replace(DISCOVERY_ANCHOR, DISCOVERY_HOOK_VAR + "\n" + DISCOVERY_REWRITE, 1)
            if new_text != text:
                rewritten += 1
            target_file.write_text(new_text, encoding="utf-8", newline="\n")
            copied += 1

    if name == "xhx2api":
        try:
            apply_xhx_pool_rewrites(pkg)
            apply_xhx_unable_force(pkg)
            apply_xhx_only_router(pkg)
            apply_misakano_unable_force_tests(pkg, "xhx")
            apply_xhx_observe(pkg)
            apply_xhx_magpie_logic(pkg)
            apply_xhx_dsh_logic(pkg)
            apply_checkin_state(
                pkg,
                '\tCoolUntil     time.Time `json:"checkin_until,omitempty"`\n'
                '\tCoolReason    string    `json:"checkin_reason,omitempty"`\n',
                '\tCoolUntil     time.Time `json:"checkin_until,omitempty"`\n'
                '\tCoolReason    string    `json:"checkin_reason,omitempty"`\n'
                '\t// 最近一次签到结果（自然日 + 成功/失败），面板徽章用。\n'
                '\tCheckinDay string `json:"checkin_day,omitempty"`\n'
                '\tCheckinOK  bool   `json:"checkin_ok,omitempty"`\n',
            )
        except RuntimeError as exc:
            print(f"[{name}] {exc}", file=sys.stderr)
            return 1
    if name == "loomy2api":
        # per-账号出口绑定钩子（2026-12-02 L2c）。
        apply_loomy_egress(pkg)
        # 目录强制刷新带错误返回（2026-12-04）。
        apply_loomy_models_refresh(pkg)
        # ModelCache 锁粒度修正（2026-12-20 审计续修）。
        apply_loomy_models_cache_lock(pkg)
        try:
            apply_loomy_pool_rewrites(pkg)
            apply_loomy_unable_force(pkg)
            apply_loomy_only_router(pkg)
            apply_misakano_unable_force_tests(pkg, "loomy")
            apply_loomy_rate_rewrites(pkg)
            # 单账号在途默认 3（2026-12-03，与 traework/xhx 对齐）。
            apply_loomy_maxinflight_default(pkg)
            apply_loomy_observe(pkg)
            # chatOnce/chatStream 出口钩子（M2）：依赖 observe 注入后的锚点形态。
            apply_loomy_chatonce_egress(pkg)
        except RuntimeError as exc:
            print(f"[{name}] {exc}", file=sys.stderr)
            return 1
    if name == "traework2api":
        try:
            apply_traework_pool_rewrites(pkg)
            apply_traework_unable_force(pkg)
            apply_traework_only_router(pkg)
            apply_misakano_unable_force_tests(pkg, "traework")
        except RuntimeError as exc:
            print(f"[{name}] {exc}", file=sys.stderr)
            return 1
        # cmd/server/config.go 是 package main 的独立配置装载器；因 panel 需要
        # 与上游完全相同的配置 schema，拷为 library 包 internal/config
        # （package main → package config，vendor_workbuddy 同款）。含测试文件。
        cfg_dir = pkg / "config"
        cfg_dir.mkdir(parents=True, exist_ok=True)
        for cfg_name in ("config.go", "config_test.go", "audit_config_test.go"):
            cfg_src = source_root / "cmd" / "server" / cfg_name
            if not cfg_src.is_file():
                continue
            cfg_text = cfg_src.read_text(encoding="utf-8")
            if cfg_text.count("package main") != 1:
                print(f"[{name}] {cfg_name}: package main anchor count != 1", file=sys.stderr)
                return 1
            cfg_text = cfg_text.replace("package main", "package config", 1)
            (cfg_dir / cfg_name).write_text(cfg_text, encoding="utf-8", newline=chr(10))
            copied += 1
        # 倍率筛选注入须在 config.go 拷贝完成后执行（锚点在拷贝件上）。
        apply_traework_rate_rewrites(pkg)
        # discovery 钩子原子化（2026-12-13 race）：补 sync/atomic 导入
        #（DISCOVERY_HOOK_VAR 已含 atomic.Value 与读写函数；上游 domains.go
        # import 块无 sync/atomic，须在此注入，否则重建必编译失败）。
        apply_traework_discovery_atomic(pkg)
        # 目录自动刷新（2026-12-03）：TTL 对齐 WB + 强制刷新方法。
        apply_traework_models_refresh(pkg)
        # 拉表失败回放上次成功目录 + 回归测试（2026-12-04 生产 404）。
        apply_traework_stale_catalog(pkg)
        # 测试夹具补丁（倍率筛选的测试面配套，见 TRAE_TEST_FIXTURE_ANCHOR 注释）。
        apply_traework_test_fixture(pkg)
        # per-账号出口绑定钩子(2026-12-02 L2)。
        apply_traework_proxyfor(pkg)
        # doJSONFor（S8）：依赖 ProxyFor 字段就位，必须在其后执行。
        apply_traework_dojsonfor(pkg)
        # 统一请求日志观测钩子（2026-12-02）。
        apply_traework_observe(pkg)
        # 异步落盘测试夹具的 -race 竞争修复（上游 12-08 引入）。
        apply_traework_errseq_race_fix(pkg)
        # 车道上限测试的泵竞态修复（2026-12-09 CI flake，上游未修）。
        apply_traework_lane_cap_test_fix(pkg)
        # 配置徽标测试读 cmd/server（vendor 树未拷）→ 改读 internal/config 拷贝件。
        apply_traework_panel_config_test_path(pkg)
        # RestartFields 补 billing 段（2026-12-11 审计，上游未修）。
        apply_traework_billing_restart_field(pkg)
        # billing Transport 热替换读写锁（2026-12-20 审计续修）。
        apply_traework_billing_transport_lock(pkg)
        # 出口分桶修复的注释注记（2026-12-12 审计，纯注释）。
        apply_traework_egress_note_comments(pkg)
        # 限流测试 fixture 的无锁 fixedClock（-race DATA RACE，上游未修）。
        apply_traework_fixed_clock_race_fix(pkg)
        # 粘性丢弃测试第二段的等待者计数（队列已有阻塞者，期望 1 永假）。
        apply_traework_sticky_dropped_waiters_fix(pkg)
        # utls 扩展深拷贝（ApplyPreset 回写共享扩展对象，并发拨号 DATA RACE）。
        apply_traework_tls_spec_deepcopy(pkg)
        # SetTLSFingerprint 空名默认统一为 aha（与包初值一致，避免静默换档）。
        apply_traework_tls_default(pkg)
        # 登录探针自带时限（2026-12-14 F4，上游未修；2026-12-16 登记重放）。
        apply_traework_probe_timeout(pkg)
        # U002 规模门映射 context_length_exceeded（2026-12-30）。
        apply_traework_u002_context(pkg)
        # 出口代理池面板注记（2026-12-16 T1/D1：afree 运行时不接线，文案如实标注）。
        apply_traework_egress_proxies_note(pkg)
        # 出口重复项整表拒绝（2026-12-16 T2，与 config 校验同口径）。
        apply_traework_egress_dup_reject(pkg)
        # 签到结果持久化（2026-12-02）。
        apply_checkin_state(
            pkg,
            '\tCoolUntil  time.Time `json:"checkin_until,omitempty"`\n'
            '\tCoolReason string    `json:"checkin_reason,omitempty"`\n',
            '\tCoolUntil  time.Time `json:"checkin_until,omitempty"`\n'
            '\tCoolReason string    `json:"checkin_reason,omitempty"`\n'
            '\t// 最近一次签到结果（自然日 + 成功/失败），面板徽章用。\n'
            '\tCheckinDay string `json:"checkin_day,omitempty"`\n'
            '\tCheckinOK  bool   `json:"checkin_ok,omitempty"`\n',
            statusof_anchor=TRAE_CHECKIN_STATUSOF_ANCHOR,
            statusof_rewrite=TRAE_CHECKIN_STATUSOF_REWRITE,
            save_anchor=TRAE_CHECKIN_SAVE_ANCHOR,
            save_rewrite=TRAE_CHECKIN_SAVE_REWRITE,
            save_file="pool/async_save.go",
        )
    if name == "xhx2api":
        # cmd/server/config.go 同款拷贝（xhx 无独立测试文件）。
        cfg_dir = pkg / "config"
        cfg_dir.mkdir(parents=True, exist_ok=True)
        cfg_src = source_root / "cmd" / "server" / "config.go"
        cfg_text = cfg_src.read_text(encoding="utf-8")
        if cfg_text.count("package main") != 1:
            print(f"[{name}] config.go: package main anchor count != 1", file=sys.stderr)
            return 1
        cfg_text = cfg_text.replace("package main", "package config", 1)
        (cfg_dir / "config.go").write_text(cfg_text, encoding="utf-8", newline=chr(10))
        copied += 1
        # 倍率筛选注入须在 config.go 拷贝完成后执行（锚点在拷贝件上）。
        apply_xhx_rate_rewrites(pkg)
        # per-账号出口绑定钩子（2026-12-02 L2b）。
        apply_xhx_proxyfor(pkg)
        # do/doJSONFor（S8）：依赖 ProxyFor 字段就位。
        apply_xhx_dojsonfor(pkg)
        apply_xhx_catalog_negative_cache(pkg)
        apply_xhx_poll_code_retain(pkg)
        apply_xhx_poll_code_retain_test(pkg)

    # 本地未合并修复/PR：整文件写回（放在 gofmt 之前，仍走统一格式化）。
    preserved = 0
    for rel_name, content in live_preserved.items():
        target_file = pkg / rel_name
        target_file.parent.mkdir(parents=True, exist_ok=True)
        target_file.write_bytes(content)
        preserved += 1

    for rel_name, content in root_preserved.items():
        (pkg.parent / rel_name).write_bytes(content)
    _gofmt_tree(pkg)

    # go.mod/go.sum 取上游原文，go 指令钉到主 module 口径（go 1.26.0）：
    # golang:1.26-alpine 镜像 GOTOOLCHAIN=local（vendor_workbuddy 同款理由）。
    for fname in ("go.mod", "go.sum"):
        src = source_root / fname
        if not src.is_file():
            continue
        text = src.read_text(encoding="utf-8")
        lines = text.splitlines(keepends=True)
        for i, ln in enumerate(lines):
            if ln.startswith("go ") and i <= 5:
                lines[i] = "go 1.26.0\n"
                break
        (pkg.parent / fname).write_text("".join(lines), encoding="utf-8", newline="\n")

    print(
        f"[{name}] copied {copied} files into modules/{name} "
        f"({rewritten} rewritten, {preserved} live-preserved)"
    )
    return 0


def vendor_one(name: str, source_root: Path, target_root: Path) -> int:
    """整树重建。先写 staging 目录，成功后才与活树原子换位——注入锚点
    失配等任何失败都不再破坏活树（旧实现 rmtree 后中途 return 1 会留下
    半成品，2026-12-09 审计实测 xhx 树被删掉 config.go）。"""
    modules = target_root / "modules"
    live = modules / name
    staging = modules / (name + ".staging")
    backup = modules / (name + ".old")
    root_preserved: dict[str, bytes] = {}
    for rel_name in EXTRA_ROOT_PRESERVE:
        src = live / rel_name
        if src.is_file():
            root_preserved[rel_name] = src.read_bytes()
    live_preserved: dict[str, bytes] = {}
    for rel_name in LIVE_PRESERVE.get(name, ()):
        src = live / "internal" / rel_name
        if src.is_file():
            live_preserved[rel_name] = src.read_bytes()
    if staging.exists():
        shutil.rmtree(staging)
    try:
        rc = _vendor_into_module(name, source_root, staging, root_preserved, live_preserved)
        if rc != 0:
            return rc
        if backup.exists():
            shutil.rmtree(backup)
        if live.exists():
            live.rename(backup)
        try:
            staging.rename(live)
        except Exception:
            if not live.exists() and backup.exists():
                backup.rename(live)  # 换位失败：把活树搬回去
            raise
        shutil.rmtree(backup, ignore_errors=True)
        return 0
    finally:
        shutil.rmtree(staging, ignore_errors=True)



# ── 2026-12-07 审计补登记 ──────────────────────────────────────────────
# a4558b22（2026-12-05 全平台统一顶班）与 2026-12-06 审计（S8 doFor/doJSONFor、
# M2 chatOnce/chatStream 出口接线）当时直接手改活树、未登记进本脚本——违反
# 「活树 afree 改动必须落进注入清单」纪律，re-vendor 会静默冲掉。本节全部锚点
# 化补登记；补登记后 dry-run 必须与活树双向一致。

UNABLE_FORCE_VAR_UID = """
// UnableForce 全冷却兜底开关钩子（afree 本地补丁，上游原样 nil）：宿主注入
// kit.UnableForce；true 时 pickLocked 在无健康账号时改取最早到期的冷却账号。
// nil/false = 拒绝（冷却账号不参与路由）。
var UnableForce func() bool
"""

UNABLE_FORCE_VAR_NAME = """
// UnableForce 全冷却兜底开关钩子（afree 本地补丁，上游原样 nil）：宿主注入
// kit.UnableForce；true 时全冷却选号回落到最早到期的软冷却/熔断账号。
// nil/false = 拒绝（冷却账号不参与路由）。
var UnableForce func() bool
"""

ONLYROUTER_TW_XHX = """
// OnlyRouter 维护任务开关钩子（afree 本地补丁，上游原样 nil）：true 时签到/
// 保活/余额刷新等维护端点统一拒绝，与宿主 ONLY_ROUTER 语义一致（2026-12-05）。
var OnlyRouter func() bool

func maintenanceBlocked(w http.ResponseWriter) bool {
	if OnlyRouter != nil && OnlyRouter() {
		writeErr(w, http.StatusServiceUnavailable, "maintenance tasks are disabled by ONLY_ROUTER (session routing only)")
		return true
	}
	return false
}
"""

ONLYROUTER_LOOMY = """
// OnlyRouter 维护任务开关钩子（afree 本地补丁，上游原样 nil）：true 时签到/
// 额度刷新/领权益等维护端点统一拒绝，与宿主 ONLY_ROUTER 语义一致（2026-12-05）。
var OnlyRouter func() bool

func maintenanceDisabled() bool { return OnlyRouter != nil && OnlyRouter() }

func maintenanceBlocked(w http.ResponseWriter) bool {
	if maintenanceDisabled() {
		writeErr(w, http.StatusServiceUnavailable, "maintenance tasks are disabled by ONLY_ROUTER (session routing only)")
		return true
	}
	return false
}
"""


def _insert_unable_force(pkg, kind):
    """pool.go 追加 UnableForce 钩子变量 + 全冷却兜底闸（2026-12-05 a4558b22）。"""
    path = pkg / "pool" / "pool.go"
    text = path.read_text(encoding="utf-8")
    if "var UnableForce func() bool" in text:
        return
    if kind == "traework":
        anchor = "var AccountAddedHook func(uid string)\n"
        var = UNABLE_FORCE_VAR_UID
        # 2026-12-08 上游改用 AcquireLease：对话路径的取号点在 tryAcquireLocked
        # 的空候选分支，不再是 pickLocked。
        old = (
            "\tcands, blocked := p.pickCandidatesLocked(req.Tried, req.Realm, req.Model, req.Transport, now, true)\n"
            "\tif len(cands) == 0 {\n"
            "\t\tres := AcquireResult{StickyDropped: dropped}\n"
            "\t\tif blocked && p.newGatesOnLocked() {\n"
            "\t\t\treturn res, ErrCapacity\n"
            "\t\t}\n"
            "\t\treturn res, ErrNoHealthy\n"
            "\t}"
        )
    elif kind == "xhx":
        anchor = "var AccountAddedHook func(uid string)\n"
        var = UNABLE_FORCE_VAR_UID
        old = "\tif len(cands) == 0 {\n\t\treturn nil\n\t}"
    else:
        anchor = "var AccountAddedHook func(name string)\n"
        var = UNABLE_FORCE_VAR_NAME
        old = (
            "\tif len(candidates) == 0 {\n"
            "\t\t// 全冷却时从「非禁用、非暂停、非额度耗尽」的软冷却/熔断账号里选最早到期者顶班。\n"
            "\t\tfallback := make([]*Account, 0)\n"
            "\t\tfor _, a := range all {\n"
            "\t\t\tif skip[a.Name] || !a.Enabled || a.Paused || !a.SessionValid() {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tif p.floorBlocked(a, model) {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tif RoutingAllowed != nil && !RoutingAllowed(a.Name) {\n"
            "\t\t\tcontinue\n"
            "\t\t}\n"
            "\t\tfallback = append(fallback, a)\n"
            "\t\t}\n"
        )
    if text.count(anchor) != 1:
        raise RuntimeError(f"{kind} pool.go AccountAddedHook anchor != 1")
    text = text.replace(anchor, anchor + var, 1)
    if kind == "traework":
        if text.count(old) != 1:
            raise RuntimeError("traework pool.go fallback anchor != 1")
        new = (
            "\tcands, blocked := p.pickCandidatesLocked(req.Tried, req.Realm, req.Model, req.Transport, now, true)\n"
            "\tif len(cands) == 0 {\n"
            "\t\t// UNABLE_FORCE=true：全冷却兜底，取最早到期的冷却账号顶班。禁用/暂停\n"
            "\t\t// 账号绝不参与，realm/反代开关/在途上限照旧生效（2026-12-05 全平台统一）。\n"
            "\t\tif UnableForce != nil && UnableForce() {\n"
            "\t\t\tvar cooled []*entry\n"
            "\t\t\tfor uid, e := range p.byUID {\n"
            "\t\t\t\tif req.Tried != nil && req.Tried[uid] {\n"
            "\t\t\t\t\tcontinue\n"
            "\t\t\t\t}\n"
            "\t\t\t\tif req.Realm != \"\" && e.a.Realm() != req.Realm {\n"
            "\t\t\t\t\tcontinue\n"
            "\t\t\t\t}\n"
            "\t\t\t\tif e.disabled || e.paused || e.until.IsZero() || !now.Before(e.until) {\n"
            "\t\t\t\t\tcontinue\n"
            "\t\t\t\t}\n"
            "\t\t\t\tif RoutingAllowed != nil && !RoutingAllowed(uid) {\n"
            "\t\t\t\t\tcontinue\n"
            "\t\t\t\t}\n"
            "\t\t\t\tif p.lim.MaxInFlight > 0 && e.inFlight >= p.lim.MaxInFlight {\n"
            "\t\t\t\t\tcontinue\n"
            "\t\t\t\t}\n"
            "\t\t\t\tcooled = append(cooled, e)\n"
            "\t\t\t}\n"
            "\t\t\tif len(cooled) > 0 {\n"
            "\t\t\t\tsort.SliceStable(cooled, func(i, j int) bool { return cooled[i].until.Before(cooled[j].until) })\n"
            "\t\t\t\te := cooled[0]\n"
            "\t\t\t\tl := p.takeLocked(e, req.Model)\n"
            "\t\t\t\treturn AcquireResult{Auth: e.a, Lease: l, StickyDropped: dropped}, nil\n"
            "\t\t\t}\n"
            "\t\t}\n"
            "\t\tres := AcquireResult{StickyDropped: dropped}\n"
            "\t\tif blocked && p.newGatesOnLocked() {\n"
            "\t\t\treturn res, ErrCapacity\n"
            "\t\t}\n"
            "\t\treturn res, ErrNoHealthy\n"
            "\t}"
        )
    elif kind == "xhx":
        if text.count(old) != 1:
            raise RuntimeError("xhx pool.go fallback anchor != 1")
        new = (
            "\tif len(cands) == 0 {\n"
            "\t\t// UNABLE_FORCE=true：全冷却兜底，取最早到期的冷却账号顶班。禁用/暂停\n"
            "\t\t// 账号绝不参与，realm/反代开关/在途上限照旧生效（2026-12-05 全平台统一）。\n"
            "\t\tif UnableForce == nil || !UnableForce() {\n"
            "\t\t\treturn nil\n"
            "\t\t}\n"
            "\t\tvar cooled []*entry\n"
            "\t\tfor uid, e := range p.byUID {\n"
            "\t\t\tif tried != nil && tried[uid] {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tif realm != \"\" && e.a.Realm() != realm {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tif e.disabled || e.until.IsZero() || !now.Before(e.until) {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tif RoutingAllowed != nil && !RoutingAllowed(uid) {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tif p.lim.MaxInFlight > 0 && e.inFlight >= p.lim.MaxInFlight {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tcooled = append(cooled, e)\n"
            "\t\t}\n"
            "\t\tif len(cooled) == 0 {\n"
            "\t\t\treturn nil\n"
            "\t\t}\n"
            "\t\tsort.SliceStable(cooled, func(i, j int) bool { return cooled[i].until.Before(cooled[j].until) })\n"
            "\t\treturn cooled[0]\n"
            "\t}"
        )
    else:
        if text.count(old) != 1:
            raise RuntimeError("loomy pool.go fallback anchor != 1")
        new = (
            "\tif len(candidates) == 0 {\n"
            "\t\t// UNABLE_FORCE=true 才允许全冷却兜底：从「非禁用、非暂停、非额度耗尽」\n"
            "\t\t// 的软冷却/熔断账号里选最早到期者顶班（2026-12-05 全平台统一）。\n"
            "\t\tif UnableForce == nil || !UnableForce() {\n"
            "\t\t\treturn nil, ErrNoAccount\n"
            "\t\t}\n"
            "\t\tfallback := make([]*Account, 0)\n"
            "\t\tfor _, a := range all {\n"
            "\t\t\tif skip[a.Name] || !a.Enabled || a.Paused || !a.SessionValid() {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tif p.floorBlocked(a, model) {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tif RoutingAllowed != nil && !RoutingAllowed(a.Name) {\n"
            "\t\t\t\tcontinue\n"
            "\t\t\t}\n"
            "\t\t\tfallback = append(fallback, a)\n"
            "\t\t}\n"
        )
    text = text.replace(old, new, 1)
    if kind == "traework":
        if text.count(TRAE_UNABLE_PICK_ANCHOR) != 1:
            raise RuntimeError("traework pool.go pick fallback anchor != 1")
        text = text.replace(TRAE_UNABLE_PICK_ANCHOR, TRAE_UNABLE_PICK_REWRITE, 1)
    path.write_text(text, encoding="utf-8", newline="\n")


def _insert_only_router(pkg, kind, handlers):
    """panel.go 追加 OnlyRouter 维护闸 + 逐维护端点守卫（2026-12-05）。"""
    import re
    path = pkg / "panel" / "panel.go"
    text = path.read_text(encoding="utf-8")
    if "var OnlyRouter func() bool" in text:
        return
    if kind == "loomy":
        anchor = ")\n\n// Panel 管理面板。"
        var = ONLYROUTER_LOOMY
    else:
        anchor = ")\n\n// Config 面板依赖。"
        var = ONLYROUTER_TW_XHX
    if text.count(anchor) != 1:
        raise RuntimeError(f"{kind} panel.go import-close anchor != 1")
    text = text.replace(anchor, ")\n" + var + "\n" + anchor[2:], 1)
    for h in handlers:
        pat = re.compile(r"(?m)^(func \(p \*Panel\) " + h + r"\([^\n]*\) \{)$")
        m = pat.findall(text)
        if len(m) != 1:
            raise RuntimeError(f"{kind} panel.go guard anchor {h}: {len(m)} matches")
        text = pat.sub(r"\1\n\tif maintenanceBlocked(w) {\n\t\treturn\n\t}", text, count=1)
    if kind == "loomy":
        # checkinAndRefresh 是内部助手（无 w），守卫形态不同。
        anchor2 = "func (p *Panel) checkinAndRefresh(acc *pool.Account) {\n"
        if text.count(anchor2) != 1:
            raise RuntimeError("loomy panel.go checkinAndRefresh anchor != 1")
        text = text.replace(anchor2, anchor2 + "\tif maintenanceDisabled() {\n\t\treturn\n\t}\n", 1)
    path.write_text(text, encoding="utf-8", newline="\n")


def apply_traework_unable_force(pkg):
    _insert_unable_force(pkg, "traework")


def apply_xhx_unable_force(pkg):
    _insert_unable_force(pkg, "xhx")


def apply_loomy_unable_force(pkg):
    _insert_unable_force(pkg, "loomy")


def apply_traework_only_router(pkg):
    _insert_only_router(pkg, "traework",
                        ["checkinAll", "keepaliveAll", "balanceAll", "accountCheckin", "accountBalance"])


def apply_xhx_only_router(pkg):
    _insert_only_router(pkg, "xhx",
                        ["checkinAll", "keepaliveAll", "balanceAll", "accountCheckin", "accountBalance"])


def apply_loomy_only_router(pkg):
    _insert_only_router(pkg, "loomy",
                        ["checkinAccount", "checkinAll", "onboardingAccount", "onboardingAll",
                         "refreshAccount", "refreshAll"])


def apply_traework_dojsonfor(pkg):
    """upstream/client.go：doJSON 拆出 doJSONFor，绑定账号目录/换票同出口（S8）。"""
    path = pkg / "upstream" / "client.go"
    text = path.read_text(encoding="utf-8")
    if "func (c *Client) doJSONFor(" in text:
        return
    old = (
        "// doJSON 发请求并解 JSON；HTTP 非 2xx 时返回带 body 片段的 *Error。\n"
        "func (c *Client) doJSON(req *http.Request) (json.RawMessage, error) {\n"
        "\tc.timeoutMu.RLock()\n"
        "\tresp, err := c.HTTP.Do(req)\n"
        "\tc.timeoutMu.RUnlock()\n"
        "\tif err != nil {\n"
        "\t\t// 出口闸的 ErrLimited 必须在**唯一的短请求出口**这里统一翻译成哨兵。\n"
        "\t\t// 只在 ChatStream 翻译是不够的：refresh/模型目录/签到/积分全走 doJSON，\n"
        "\t\t// 它们的调用方（handler 的 token 刷新分支、调度器）分不出「自己限速」\n"
        "\t\t// 与「账号坏了」，会把健康号记进 NoteError（三轮复审指出的正是这条）。\n"
        "\t\tif errors.Is(err, egresslimit.ErrLimited) {\n"
        "\t\t\treturn nil, ErrEgressLimited\n"
        "\t\t}\n"
        "\t\treturn nil, err\n"
        "\t}\n"
    )
    new = (
        "// doJSON 发请求并解 JSON；HTTP 非 2xx 时返回带 body 片段的 *Error。\n"
        "// 无账号语境的调用走平台级出口。\n"
        "func (c *Client) doJSON(req *http.Request) (json.RawMessage, error) {\n"
        "\treturn c.doJSONFor(nil, req)\n"
        "}\n"
        "\n"
        "// doJSONFor 与 doJSON 同形，但 a 非 nil 时经账号钉定出口（afree L2 绑定；\n"
        "// 2026-12-06 审计 S8：目录刷新/换票此前一律平台级出口，绑定账号的目录\n"
        "// 请求与 chat 从不同 IP 出站）。tr=nil=未绑定/隔离关 → 回落共享 client\n"
        "// （平台级走池）；ok=false → fail-closed（与 ChatStream 同语义）。\n"
        "func (c *Client) doJSONFor(a *auth.Auth, req *http.Request) (json.RawMessage, error) {\n"
        "\tc.timeoutMu.RLock()\n"
        "\thc := c.HTTP\n"
        "\ttimeout := hc.Timeout\n"
        "\tc.timeoutMu.RUnlock()\n"
        "\tif a != nil && c.ProxyFor != nil {\n"
        "\t\ttr, ok := c.ProxyFor(a)\n"
        "\t\tif !ok {\n"
        "\t\t\treturn nil, fmt.Errorf(\"uid=%s: %w\", a.UID, errNoUsableEgress)\n"
        "\t\t}\n"
        "\t\tif tr != nil {\n"
        "\t\t\thc = &http.Client{Transport: tr, Timeout: timeout}\n"
        "\t\t}\n"
        "\t}\n"
        "\tresp, err := hc.Do(req)\n"
        "\tif err != nil {\n"
        "\t\tif errors.Is(err, egresslimit.ErrLimited) {\n"
        "\t\t\treturn nil, ErrEgressLimited\n"
        "\t\t}\n"
        "\t\treturn nil, err\n"
        "\t}\n"
    )
    if text.count(old) != 1:
        raise RuntimeError("traework client.go doJSON anchor != 1")
    text = text.replace(old, new, 1)
    for tag, o2, n2 in (
        ("refreshLocked", "OAuthHeaders(req)\n\tdata, err := c.doJSON(req)",
         "OAuthHeaders(req)\n\tdata, err := c.doJSONFor(a, req)"),
        ("fetchModels", "SOLOHeaders(req, a, false)\n\tdata, err := c.doJSON(req)",
         "SOLOHeaders(req, a, false)\n\tdata, err := c.doJSONFor(a, req)"),
        ("fetchBatchCatalog", "SOLOHeaders(req, a, false)\n\t\tdata, err := c.doJSON(req)",
         "SOLOHeaders(req, a, false)\n\t\tdata, err := c.doJSONFor(a, req)"),
    ):
        if text.count(o2) != 1:
            raise RuntimeError(f"traework client.go call-site {tag} != 1")
        text = text.replace(o2, n2, 1)
    path.write_text(text, encoding="utf-8", newline="\n")


def apply_xhx_dojsonfor(pkg):
    """upstream/client.go do/doJSON 拆出 For 变体 + models.go 目录刷新同出口
    （afree S8，2026-12-06）。依赖 ProxyFor 字段就位。"""
    path = pkg / "upstream" / "client.go"
    text = path.read_text(encoding="utf-8")
    if "func (c *Client) doFor(" in text:
        return
    old_do = (
        "// do 发一次请求并读回响应体（上限 4MiB）。\n"
        "func (c *Client) do(req *http.Request) (*apiResponse, error) {\n"
        "\tif req.Header.Get(\"User-Agent\") == \"\" {\n"
        "\t\treq.Header.Set(\"User-Agent\", c.currentUA())\n"
        "\t}\n"
        "\tc.timeoutMu.RLock()\n"
        "\tresp, err := c.httpClient().Do(req)\n"
        "\tc.timeoutMu.RUnlock()\n"
        "\tif err != nil {\n"
    )
    new_do = (
        "// do 发一次请求并读回响应体（上限 4MiB）。平台级出口（无账号语境）。\n"
        "func (c *Client) do(req *http.Request) (*apiResponse, error) {\n"
        "\treturn c.doFor(nil, req)\n"
        "}\n"
        "\n"
        "// doFor 与 do 同形，但 a 非 nil 时经账号钉定出口（afree L2 绑定；2026-12-06\n"
        "// 审计 S8：目录刷新/换票此前一律平台级出口，绑定账号的目录请求与 chat 从\n"
        "// 不同 IP 出站）。tr=nil=未绑定/隔离关 → 回落共享 client（平台级走池）；\n"
        "// ok=false → fail-closed（与 ChatStream 同语义）。\n"
        "func (c *Client) doFor(a *auth.Auth, req *http.Request) (*apiResponse, error) {\n"
        "\tif req.Header.Get(\"User-Agent\") == \"\" {\n"
        "\t\treq.Header.Set(\"User-Agent\", c.currentUA())\n"
        "\t}\n"
        "\tc.timeoutMu.RLock()\n"
        "\thc := c.HTTP\n"
        "\tvar baseTimeout time.Duration\n"
        "\tif hc != nil {\n"
        "\t\tbaseTimeout = hc.Timeout\n"
        "\t}\n"
        "\tc.timeoutMu.RUnlock()\n"
        "\tif a != nil && c.ProxyFor != nil {\n"
        "\t\ttr, ok := c.ProxyFor(a)\n"
        "\t\tif !ok {\n"
        "\t\t\treturn nil, &Error{Kind: ErrServer, Status: 502, Msg: errNoUsableEgress.Error()}\n"
        "\t\t}\n"
        "\t\tif tr != nil {\n"
        "\t\t\thc = &http.Client{Transport: tr, Timeout: baseTimeout}\n"
        "\t\t}\n"
        "\t}\n"
        "\tif hc == nil {\n"
        "\t\thc = http.DefaultClient\n"
        "\t}\n"
        "\tresp, err := hc.Do(req)\n"
        "\tif err != nil {\n"
    )
    if text.count(old_do) != 1:
        raise RuntimeError("xhx client.go do anchor != 1")
    text = text.replace(old_do, new_do, 1)
    old_dj = (
        "// doJSON 发请求：body 非 nil 时按 JSON 序列化，headers 原样写入。\n"
        "func (c *Client) doJSON(method, url string, body any, headers map[string]string) (*apiResponse, error) {\n"
        "\tvar reader io.Reader\n"
    )
    new_dj = (
        "// doJSON 发请求：body 非 nil 时按 JSON 序列化，headers 原样写入。\n"
        "// 无账号语境的调用走平台级出口。\n"
        "func (c *Client) doJSON(method, url string, body any, headers map[string]string) (*apiResponse, error) {\n"
        "\treturn c.doJSONFor(nil, method, url, body, headers)\n"
        "}\n"
        "\n"
        "// doJSONFor 与 doJSON 同形，但 a 非 nil 时经账号钉定出口（afree L2 绑定；\n"
        "// 2026-12-06 审计 S8：换票此前与 chat 从不同 IP 出站）。\n"
        "func (c *Client) doJSONFor(a *auth.Auth, method, url string, body any, headers map[string]string) (*apiResponse, error) {\n"
        "\tvar reader io.Reader\n"
    )
    if text.count(old_dj) != 1:
        raise RuntimeError("xhx client.go doJSON anchor != 1")
    text = text.replace(old_dj, new_dj, 1)
    old_end = "\treturn c.do(req)\n}"
    if text.count(old_end) != 1:
        raise RuntimeError("xhx client.go doJSON tail != 1")
    text = text.replace(old_end, "\treturn c.doFor(a, req)\n}", 1)
    for tag, o2, n2 in (
        ("refresh", "c.doJSON(http.MethodPost, c.authBase()+RefreshPath,",
         "c.doJSONFor(a, http.MethodPost, c.authBase()+RefreshPath,"),
        ("userinfo", "c.doJSON(http.MethodGet, c.authBase()+UserInfoPath, nil,",
         "c.doJSONFor(a, http.MethodGet, c.authBase()+UserInfoPath, nil,"),
    ):
        if text.count(o2) != 1:
            raise RuntimeError(f"xhx client.go call-site {tag} != 1")
        text = text.replace(o2, n2, 1)
    path.write_text(text, encoding="utf-8", newline="\n")
    mpath = pkg / "upstream" / "models.go"
    mtext = mpath.read_text(encoding="utf-8")
    old_m = "resp, err := c.do(req)"
    if mtext.count(old_m) != 1:
        raise RuntimeError("xhx models.go do call != 1")
    mtext = mtext.replace(old_m, "resp, err := c.doFor(a, req)", 1)
    mpath.write_text(mtext, encoding="utf-8", newline="\n")


XHX_POLL_RETAIN_TEST = (
    '// TestLoginPollRetainsCodeOnExchangeFailure 换票瞬时失败不得把授权码永久丢掉\n'
    '// （2026-12-12 修复）：Poll 首次失败后保留 code，下一轮 poll 仍能换票成功。\n'
    '// 此前先清码再换票，一次抖动就让前端永远收不到号（「提交回调后无反应」）。\n'
    'func TestLoginPollRetainsCodeOnExchangeFailure(t *testing.T) {\n'
    '\tvar failNext atomic.Bool\n'
    '\tfailNext.Store(true)\n'
    '\tsrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n'
    '\t\tswitch r.URL.Path {\n'
    '\t\tcase "/login_with_authorization_code":\n'
    '\t\t\tif failNext.CompareAndSwap(true, false) {\n'
    '\t\t\t\thttp.Error(w, "connection reset", http.StatusBadGateway)\n'
    '\t\t\t\treturn\n'
    '\t\t\t}\n'
    '\t\t\t_, _ = io.WriteString(w, `{"code":0,"data":{"access_token":"code-access","user_id":"u-9",\n'
    '\t\t\t\t"refresh_token":"code-refresh","office_org_name":"测试企业"}}`)\n'
    '\t\tcase "/user_info":\n'
    '\t\t\t_, _ = io.WriteString(w, `{"code":0,"data":{"id":"u-9","name":"授权号"}}`)\n'
    '\t\tdefault:\n'
    '\t\t\thttp.NotFound(w, r)\n'
    '\t\t}\n'
    '\t}))\n'
    '\tdefer srv.Close()\n'
    '\tup := upstream.New()\n'
    '\tup.SetAgentHosts(srv.URL, srv.URL)\n'
    '\tup.SetAPIHosts(srv.URL, srv.URL)\n'
    '\tp := pool.New("")\n'
    '\tp.Add(&auth.Auth{Data: auth.Data{\n'
    '\t\tAccessToken: "dt-1", RefreshToken: "drt-1",\n'
    '\t\tExpiresAt: time.Now().Add(48 * time.Hour).UnixMilli(),\n'
    '\t\tMachineID: "m-1", UID: "u-1", Nickname: "测试号",\n'
    '\t}})\n'
    '\tpn := New(Config{\n'
    '\t\tPool: p, Upstream: up, AuthDir: t.TempDir(), Version: "test",\n'
    '\t\tCallbackBase: "http://127.0.0.1:17867",\n'
    '\t})\n'
    '\n'
    '\t_, body := call(t, pn, http.MethodPost, "/panel/api/login/start", `{"realm":"cn"}`)\n'
    '\tstate := fmt.Sprint(body["id"])\n'
    '\tif code, _ := call(t, pn, http.MethodGet, "/auth/callback?state="+state+"&code=ac_retry", ""); code != http.StatusOK {\n'
    '\t\tt.Fatalf("回调页 status = %d", code)\n'
    '\t}\n'
    '\tif code, _ := call(t, pn, http.MethodGet, "/panel/api/login/poll?id="+state, ""); code != http.StatusBadGateway {\n'
    '\t\tt.Fatalf("首次 poll 应 502，得到 %d", code)\n'
    '\t}\n'
    '\tcode, res := call(t, pn, http.MethodGet, "/panel/api/login/poll?id="+state, "")\n'
    '\tif code != http.StatusOK || res["done"] != true {\n'
    '\t\tt.Fatalf("重试 poll = %d %v（授权码被首次失败丢掉时永远收不到号）", code, res)\n'
    '\t}\n'
    '\tif _, ok := p.Status("u-9"); !ok {\n'
    '\t\tt.Errorf("重试成功后账号应进池")\n'
    '\t}\n'
    '}\n'
    '\n'
)


def apply_xhx_poll_code_retain_test(pkg):
    """panel/panel_api_test.go 回归测试：换票瞬时失败不得把授权码永久丢掉。

    与 apply_xhx_poll_code_retain 成对——修复注入 upstream/account.go，测试落在
    本文件。只登记修复不登记测试，re-vendor 会把回归测试静默冲掉（2026-12-13
    重放干跑抓出：活树有本测试而重放产物没有）。"""
    path = pkg / "panel" / "panel_api_test.go"
    text = path.read_text(encoding="utf-8")
    if "TestLoginPollRetainsCodeOnExchangeFailure" in text:
        return
    old_import = (
        '\t"strings"\n'
        '\t"testing"\n'
    )
    new_import = (
        '\t"strings"\n'
        '\t"sync/atomic"\n'
        '\t"testing"\n'
    )
    if text.count(old_import) != 1:
        raise RuntimeError("xhx panel_api_test.go import anchor != 1")
    text = text.replace(old_import, new_import, 1)
    anchor = ')\n\n// newTestPanel '
    if text.count(anchor) != 1:
        raise RuntimeError("xhx panel_api_test.go test anchor != 1")
    text = text.replace(anchor, ')\n\n' + XHX_POLL_RETAIN_TEST + '// newTestPanel ', 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))


def apply_xhx_poll_code_retain(pkg):
    """upstream/account.go DeviceLogin.Poll：授权码在换票成功后才清除（2026-12-12）。
    先清码再换票时，一次网络抖动就永久丢码；保留到成功为止，瞬时失败由下一轮
    poll 重试。已失效码（CodeExpired）由调用方置会话终态，不靠清码止损。"""
    path = pkg / "upstream" / "account.go"
    text = path.read_text(encoding="utf-8")
    if "授权码只在换票成功后才清除" in text:
        return
    old = (
        "// Poll 还没收到回调 → (nil,false,nil)；收到了 → 换票并返回凭证（授权码一次性，取走即清）。\n"
        "func (d *DeviceLogin) Poll(context.Context) (*auth.Auth, bool, error) {\n"
        "\td.mu.Lock()\n"
        "\tcode := d.code\n"
        "\td.code = \"\"\n"
        "\td.mu.Unlock()\n"
    )
    new = (
        "// Poll 还没收到回调 → (nil,false,nil)；收到了 → 换票并返回凭证。\n"
        "// 授权码只在换票成功后才清除（2026-12-12 修复）：先清码再换票时，网络抖动\n"
        "// 一次就会把码永久丢掉，前端再轮询也永远收不到号；保留到成功为止，瞬时\n"
        "// 失败可由下一轮 poll 重试（与 loginPoll「5xx 继续重试」契约一致）。\n"
        "// 已失效的码（CodeExpired）由调用方把会话置终态，不靠清码止损。\n"
        "func (d *DeviceLogin) Poll(context.Context) (*auth.Auth, bool, error) {\n"
        "\td.mu.Lock()\n"
        "\tcode := d.code\n"
        "\td.mu.Unlock()\n"
    )
    if text.count(old) != 1:
        raise RuntimeError("xhx account.go Poll head anchor != 1")
    text = text.replace(old, new, 1)
    old_tail = (
        "\tif creds != nil && d.machine != \"\" {\n"
        "\t\tif err := creds.CompleteIdentity(d.machine); err != nil {\n"
        "\t\t\treturn nil, false, err\n"
        "\t\t}\n"
        "\t}\n"
        "\treturn creds, true, nil\n"
        "}\n"
    )
    new_tail = (
        "\tif creds != nil && d.machine != \"\" {\n"
        "\t\tif err := creds.CompleteIdentity(d.machine); err != nil {\n"
        "\t\t\treturn nil, false, err\n"
        "\t\t}\n"
        "\t}\n"
        "\td.mu.Lock()\n"
        "\tif d.code == code {\n"
        "\t\td.code = \"\"\n"
        "\t}\n"
        "\td.mu.Unlock()\n"
        "\treturn creds, true, nil\n"
        "}\n"
    )
    if text.count(old_tail) != 1:
        raise RuntimeError("xhx account.go Poll tail anchor != 1")
    text = text.replace(old_tail, new_tail, 1)
    path.write_text(text, encoding="utf-8", newline="\n")


def apply_loomy_chatonce_egress(pkg):
    """server/handler.go：chatOnce/chatStream 消费 EgressRTHook（M2/M1）。
    必须在 apply_loomy_observe 之后执行（锚点依赖 observe 注入后的形态）。"""
    path = pkg / "server" / "handler.go"
    text = path.read_text(encoding="utf-8")
    if "doCtx := r.Context()" in text:
        return
    old = (
        "\t\topts := h.Pool.Options()\n"
        "\t\tresp, err := h.Upstream.Do(r.Context(), http.MethodPost, \"chat/completions\", acc.Session, req, extra)\n"
    )
    new = (
        "\t\topts := h.Pool.Options()\n"
        "\t\t// per-账号出口绑定(afree L2c,2026-12-06 审计 M2 补接):chatOnce 此前\n"
        "\t\t// 不消费 EgressRTHook,绑定账号走平台级出口。attempt 内局部 ctx——\n"
        "\t\t// 跨迭代复用会把上一账号的绑定 RT 带给下一账号(审计 M1)。\n"
        "\t\tdoCtx := r.Context()\n"
        "\t\tif EgressRTHook != nil {\n"
        "\t\t\ttr, ok := EgressRTHook(acc.Name)\n"
        "\t\t\tif !ok {\n"
        "\t\t\t\th.Pool.Release(acc)\n"
        "\t\t\t\th.Pool.ReportFailure(acc, 0, \"no usable egress proxy (fail-closed)\", skey, model)\n"
        "\t\t\t\tlastStatus, lastBody = http.StatusServiceUnavailable, \"no usable egress proxy (fail-closed)\"\n"
        "\t\t\t\tcontinue\n"
        "\t\t\t}\n"
        "\t\t\tif tr != nil {\n"
        "\t\t\t\tdoCtx = WithEgressRT(doCtx, tr)\n"
        "\t\t\t}\n"
        "\t\t}\n"
        "\t\tresp, err := h.Upstream.Do(doCtx, http.MethodPost, \"chat/completions\", acc.Session, req, extra)\n"
    )
    if text.count(old) != 1:
        raise RuntimeError("loomy handler.go chatOnce anchor != 1")
    text = text.replace(old, new, 1)
    old2 = (
        "\t\tobserveAccount(r.Context(), acc)\n"
        "\t\tresp, err := h.Upstream.Do(r.Context(), http.MethodPost, \"chat/completions\", acc.Session, req, extra)\n"
    )
    new2 = (
        "\t\tobserveAccount(r.Context(), acc)\n"
        "\t\t// per-账号出口绑定(afree L2c,2026-12-06 审计 M2 补接):chatStream(SSE\n"
        "\t\t// 主路径)此前不消费 EgressRTHook,绑定账号走平台级出口。attempt 内\n"
        "\t\t// 局部 ctx,防跨迭代携带上一账号的绑定 RT(审计 M1)。\n"
        "\t\tdoCtx := r.Context()\n"
        "\t\tif EgressRTHook != nil {\n"
        "\t\t\ttr, ok := EgressRTHook(acc.Name)\n"
        "\t\t\tif !ok {\n"
        "\t\t\t\th.Pool.Release(acc)\n"
        "\t\t\t\th.Pool.ReportFailure(acc, 0, \"no usable egress proxy (fail-closed)\", skey, model)\n"
        "\t\t\t\tlastStatus, lastBody = http.StatusServiceUnavailable, \"no usable egress proxy (fail-closed)\"\n"
        "\t\t\t\tcontinue\n"
        "\t\t\t}\n"
        "\t\t\tif tr != nil {\n"
        "\t\t\t\tdoCtx = WithEgressRT(doCtx, tr)\n"
        "\t\t\t}\n"
        "\t\t}\n"
        "\t\tresp, err := h.Upstream.Do(doCtx, http.MethodPost, \"chat/completions\", acc.Session, req, extra)\n"
    )
    if text.count(old2) != 1:
        raise RuntimeError("loomy handler.go chatStream anchor != 1")
    text = text.replace(old2, new2, 1)
    path.write_text(text, encoding="utf-8", newline="\n")


# ---- xhx2api 目录拉取失败负缓存（2026-12-13）：与 traework stale 同口径 ----
XHX_CAT_FIELD_ANCHOR = '\tcatMu   sync.RWMutex\n\tcatalog []ModelInfo\n\tcatAt   time.Time\n'
XHX_CAT_FIELD_REWRITE = '\tcatMu   sync.RWMutex\n\tcatalog []ModelInfo\n\tcatAt   time.Time\n\t// catFail 上次拉目录失败时刻（2026-12-13）：5 分钟负缓存期内不再打\n\t// 上游，与 traework modelsFetchFailCooldown 同口径。失败时仍回放旧\n\t// catalog（Catalog() 既有语义），只是不再每轮 handler 请求都重试。\n\tcatFail time.Time\n'

XHX_REFRESH_HEAD_ANCHOR = '// RefreshModels 拉一次上游目录；force=false 时 10 分钟内复用缓存。\nfunc (c *Client) RefreshModels(a *auth.Auth, force bool) ([]ModelInfo, error) {\n\tc.catMu.RLock()\n\tfresh := len(c.catalog) > 0 && time.Since(c.catAt) < 10*time.Minute\n\tc.catMu.RUnlock()\n\tif fresh && !force {\n\t\treturn c.Catalog(), nil\n\t}\n'
XHX_REFRESH_HEAD_REWRITE = '// catalogTTL 目录新鲜窗口（与 traework dynamicModelsTTL 同为 10 分钟）。\nconst catalogTTL = 10 * time.Minute\n\n// catalogFailCooldown 拉取失败负缓存（与 traework modelsFetchFailCooldown 同口径）。\nconst catalogFailCooldown = 5 * time.Minute\n\n// catalogStaleMax 失败时允许回放陈旧快照的上限（与 traework\n// modelsServeStaleMax 同口径）：上游/代理瞬断不该把已服务的模型从目录抹掉。\nconst catalogStaleMax = time.Hour\n\n// RefreshModels 拉一次上游目录；force=false 时 10 分钟内复用缓存。\n// 失败负缓存 5 分钟内直接回放（不打上游）；快照超过 catalogStaleMax 后\n// 失败仍回错但目录回落静态兜底表（Catalog() 既有语义，此处只加负缓存与上限）。\nfunc (c *Client) RefreshModels(a *auth.Auth, force bool) ([]ModelInfo, error) {\n\tc.catMu.RLock()\n\tfresh := len(c.catalog) > 0 && time.Since(c.catAt) < catalogTTL\n\tfailed := !c.catFail.IsZero() && time.Since(c.catFail) < catalogFailCooldown\n\tstaleOK := len(c.catalog) > 0 && time.Since(c.catAt) < catalogStaleMax\n\tc.catMu.RUnlock()\n\tif fresh && !force {\n\t\treturn c.Catalog(), nil\n\t}\n\tif failed && !force {\n\t\tif staleOK {\n\t\t\treturn c.Catalog(), nil\n\t\t}\n\t\t// 快照已超龄：负缓存期内仍回错，不再打上游（与 traework 超龄语义一致：\n\t\t// 超龄后回落静态表并保持失败上报，供刷新器记日志）。\n\t\treturn c.Catalog(), &Error{Kind: ErrClient, Status: 502, Msg: "模型目录拉取失败（负缓存期内）"}\n\t}\n'

XHX_REFRESH_ERR1_ANCHOR = '\tresp, err := c.doFor(a, req)\n\tif err != nil {\n\t\treturn c.Catalog(), err\n\t}\n'
XHX_REFRESH_ERR1_REWRITE = '\tresp, err := c.doFor(a, req)\n\tif err != nil {\n\t\tc.markCatalogFail()\n\t\treturn c.Catalog(), err\n\t}\n'

XHX_REFRESH_ERR2_ANCHOR = '\tif resp.Status < 200 || resp.Status >= 300 {\n\t\treturn c.Catalog(), &Error{Kind: Classify(resp.Status, string(resp.Body)), Status: resp.Status,\n'
XHX_REFRESH_ERR2_REWRITE = '\tif resp.Status < 200 || resp.Status >= 300 {\n\t\tc.markCatalogFail()\n\t\treturn c.Catalog(), &Error{Kind: Classify(resp.Status, string(resp.Body)), Status: resp.Status,\n'

XHX_REFRESH_ERR3_ANCHOR = '\tmodels, err := parseCatalog(resp.Body)\n\tif err != nil {\n\t\treturn c.Catalog(), err\n\t}\n'
XHX_REFRESH_ERR3_REWRITE = '\tmodels, err := parseCatalog(resp.Body)\n\tif err != nil {\n\t\tc.markCatalogFail()\n\t\treturn c.Catalog(), err\n\t}\n'

XHX_REFRESH_TAIL_ANCHOR = '\tc.catMu.Lock()\n\tc.catalog, c.catAt = models, time.Now()\n\tc.catMu.Unlock()\n\treturn models, nil\n}\n'
XHX_REFRESH_TAIL_REWRITE = '\tc.catMu.Lock()\n\tc.catalog, c.catAt = models, time.Now()\n\tc.catFail = time.Time{}\n\tc.catMu.Unlock()\n\treturn models, nil\n}\n\n// markCatalogFail 记录一次拉目录失败，供 RefreshModels 负缓存判定。\nfunc (c *Client) markCatalogFail() {\n\tc.catMu.Lock()\n\tc.catFail = time.Now()\n\tc.catMu.Unlock()\n}\n\n'

XHX_CAT_TEST_IMPORT_ANCHOR = 'import "testing"'
XHX_CAT_TEST_IMPORT_REWRITE = 'import (\n\t"io"\n\t"net/http"\n\t"strings"\n\t"sync/atomic"\n\t"testing"\n\t"time"\n\n\t"github.com/misakano7545/xiaohuanxiong2api-panel/internal/auth"\n)\n'

XHX_CAT_TEST_CONTENT = '\n// TestRefreshModelsNegativeCache 失败后 5 分钟内不重复打上游（2026-12-13，\n// 收尾 12-07 §九建议3：此前每次刷新都直打上游，瞬断时目录请求放大）。\n// 计数用 RoundTripper 拦截，httptest 不起真实端口。\nfunc TestRefreshModelsNegativeCache(t *testing.T) {\n\tvar calls int32\n\trt := roundTripFunc(func(r *http.Request) (*http.Response, error) {\n\t\tatomic.AddInt32(&calls, 1)\n\t\treturn &http.Response{\n\t\t\tStatusCode: 200,\n\t\t\tHeader:     http.Header{"Content-Type": {"application/json"}},\n\t\t\tBody:       io.NopCloser(strings.NewReader(`{"code":0,"data":{"categories":[{"models":[{"name":"glm-5-3"}]}]}}`)),\n\t\t}, nil\n\t})\n\tcl := New()\n\tcl.HTTP = &http.Client{Transport: rt}\n\tcl.SetAgentHosts("https://fake.example", "https://fake.example")\n\ta := &auth.Auth{Data: auth.Data{UID: "u1", AccessToken: "at-1"}}\n\n\t// 先成功拉一次，种下新鲜快照。\n\tif _, err := cl.RefreshModels(a, true); err != nil {\n\t\tt.Fatalf("首拉应成功: %v", err)\n\t}\n\tif got := atomic.LoadInt32(&calls); got != 1 {\n\t\tt.Fatalf("首拉后上游计数 = %d, want 1", got)\n\t}\n\n\t// 标记失败：直接置 catFail 为现在，catalog 仍为上次快照且未超龄。\n\tcl.catMu.Lock()\n\tcl.catFail = time.Now()\n\tcl.catMu.Unlock()\n\n\t// 强刷在负缓存期内应直接回放，不打上游。\n\tgot, err := cl.RefreshModels(a, false)\n\tif err != nil {\n\t\tt.Fatalf("负缓存回放不应报错: %v", err)\n\t}\n\tif len(got) == 0 || got[0].ID != "glm-5-3" {\n\t\tt.Fatalf("负缓存应回放上次快照, got %+v", got)\n\t}\n\tif n := atomic.LoadInt32(&calls); n != 1 {\n\t\tt.Fatalf("负缓存期内多打了上游: calls=%d, want 1", n)\n\t}\n\n\t// 非强刷且新鲜仍走原 TTL。\n\tif _, err := cl.RefreshModels(a, false); err != nil {\n\t\tt.Fatalf("新鲜快照应直接返回: %v", err)\n\t}\n\tif n := atomic.LoadInt32(&calls); n != 1 {\n\t\tt.Fatalf("新鲜快照不应打上游: calls=%d, want 1", n)\n\t}\n}\n\ntype roundTripFunc func(*http.Request) (*http.Response, error)\n\nfunc (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }\n'

def apply_xhx_catalog_negative_cache(pkg):
    """upstream/client.go + models.go：目录拉取失败负缓存（2026-12-13）。
    新鲜 TTL 10 分钟复用、失败 5 分钟负缓存回放、快照 1 小时内可回放，
    超龄后回落静态兜底表并保持失败上报（与 traework 同口径）。"""
    p = pkg / "upstream" / "client.go"
    t = p.read_text(encoding="utf-8")
    if "catFail time.Time" not in t:
        if t.count(XHX_CAT_FIELD_ANCHOR) != 1:
            raise RuntimeError("xhx client.go catFail anchor != 1")
        t = t.replace(XHX_CAT_FIELD_ANCHOR, XHX_CAT_FIELD_REWRITE, 1)
        p.write_text(t, encoding="utf-8", newline="\n")
    p = pkg / "upstream" / "models.go"
    t = p.read_text(encoding="utf-8")
    if "markCatalogFail" not in t:
        for anchor, rewrite, tag in (
            (XHX_REFRESH_HEAD_ANCHOR, XHX_REFRESH_HEAD_REWRITE, "head"),
            (XHX_REFRESH_ERR1_ANCHOR, XHX_REFRESH_ERR1_REWRITE, "err1"),
            (XHX_REFRESH_ERR2_ANCHOR, XHX_REFRESH_ERR2_REWRITE, "err2"),
            (XHX_REFRESH_ERR3_ANCHOR, XHX_REFRESH_ERR3_REWRITE, "err3"),
            (XHX_REFRESH_TAIL_ANCHOR, XHX_REFRESH_TAIL_REWRITE, "tail"),
        ):
            if t.count(anchor) != 1:
                raise RuntimeError("xhx models.go refresh anchor " + tag + " != 1")
            t = t.replace(anchor, rewrite, 1)
        p.write_text(t, encoding="utf-8", newline="\n")
    p = pkg / "upstream" / "models_test.go"
    if p.is_file():
        t = p.read_text(encoding="utf-8")
        if "TestRefreshModelsNegativeCache" not in t:
            if t.count(XHX_CAT_TEST_IMPORT_ANCHOR) != 1:
                raise RuntimeError("xhx models_test.go import anchor != 1")
            t = t.replace(XHX_CAT_TEST_IMPORT_ANCHOR, XHX_CAT_TEST_IMPORT_REWRITE, 1)
            t += XHX_CAT_TEST_CONTENT
            p.write_text(t, encoding="utf-8", newline="\n")


def apply_misakano_unable_force_tests(pkg, kind):
    """pool/server 测试随 UnableForce 语义对齐（a4558b22/C2）。"""
    if kind in ("traework", "xhx"):
        path = pkg / "pool" / "pool_test.go"
        if not path.is_file():
            return  # xhx 上游无 pool_test.go
        text = path.read_text(encoding="utf-8")
        if "TestPickAllCoolingUnableForce" in text:
            return
        anchor = "func TestPickExcluding(t *testing.T) {"
        if text.count(anchor) != 1:
            raise RuntimeError(f"{kind} pool_test.go anchor != 1")
        test = (
            "func TestPickAllCoolingUnableForce(t *testing.T) {\n"
            "\tp := New(\"\")\n"
            "\tp.Add(&auth.Auth{UID: \"u1\"})\n"
            "\tp.Add(&auth.Auth{UID: \"u2\"})\n"
            "\tp.Cooldown(\"u1\", CoolPlan, 2*time.Hour, \"a\")\n"
            "\tp.Cooldown(\"u2\", CoolSoft, time.Hour, \"b\")\n"
            "\tif got := p.Pick(); got != nil {\n"
            "\t\tt.Fatalf(\"UNABLE_FORCE=false 时全冷却应返回 nil，got %+v\", got)\n"
            "\t}\n"
            "\tUnableForce = func() bool { return true }\n"
            "\tt.Cleanup(func() { UnableForce = nil })\n"
            "\tgot := p.Pick()\n"
            "\tif got == nil || got.UID != \"u2\" {\n"
            "\t\tt.Fatalf(\"顶班应选最早解冻的 u2，got %+v\", got)\n"
            "\t}\n"
            "}\n"
            "\n"
        )
        text = text.replace(anchor, test + anchor, 1)
        path.write_text(text, encoding="utf-8", newline="\n")
        return
    # loomy
    path = pkg / "pool" / "pool_test.go"
    text = path.read_text(encoding="utf-8")
    if "UNABLE_FORCE=false 时全冷却应拒绝" not in text:
        old = (
            "// TestAcquireAllCoolingFallsBack 全部冷却时仍挑一个顶班（不死锁 503）。\n"
            "func TestAcquireAllCoolingFallsBack(t *testing.T) {\n"
            "\tp := New(\"\")\n"
            "\tp.Add(newTestAccount(\"a\", 100, true))\n"
            "\tp.Get(\"a\").Cool(300, CoolSoft, \"test\")\n"
        )
        new = (
            "// TestAcquireAllCoolingFallsBack 全冷却默认拒绝；UNABLE_FORCE=true 时才挑一个顶班。\n"
            "func TestAcquireAllCoolingFallsBack(t *testing.T) {\n"
            "\tp := New(\"\")\n"
            "\tp.Add(newTestAccount(\"a\", 100, true))\n"
            "\tp.Get(\"a\").Cool(300, CoolSoft, \"test\")\n"
            "\tif _, err := p.Acquire(nil, \"m\", \"\"); err == nil {\n"
            "\t\tt.Fatal(\"UNABLE_FORCE=false 时全冷却应拒绝\")\n"
            "\t}\n"
            "\tUnableForce = func() bool { return true }\n"
            "\tt.Cleanup(func() { UnableForce = nil })\n"
        )
        if text.count(old) != 1:
            raise RuntimeError("loomy pool_test.go anchor != 1")
        text = text.replace(old, new, 1)
        path.write_text(text, encoding="utf-8", newline="\n")
    hpath = pkg / "server" / "handler_test.go"
    htext = hpath.read_text(encoding="utf-8")
    if "a4558b22 起兜底需 UNABLE_FORCE=true" in htext:
        return
    stub = (
        "\t// case 1 的上游 429 会把唯一账号打进冷却，case 2/3 靠全冷却兜底继续选号\n"
        "\t//（a4558b22 起兜底需 UNABLE_FORCE=true，2026-12-06 审计 C2 同步）。\n"
        "\tpool.UnableForce = func() bool { return true }\n"
        "\tt.Cleanup(func() { pool.UnableForce = nil })\n"
    )
    old2 = (
        "\tfs := newFakeUpstream(t, jsonHandler(429, `{\"error\":{\"message\":\"模型服务当前繁忙\",\"type\":\"rate_limit_error\"}}`))\n"
        "\th, _, _ := newTestHandler(t, fs.srv.URL, nil)\n"
    )
    if htext.count(old2) != 1:
        raise RuntimeError("loomy handler_test.go anchor != 1")
    htext = htext.replace(old2, stub + old2, 1)
    hpath.write_text(htext, encoding="utf-8", newline="\n")


def _gofmt_tree(pkg):
    """vendor 树收尾 gofmt：上游源树偶发未 gofmt（活树惯例是格式化落库），
    dry-run 与活树的纯格式漂移由此消掉。"""
    import subprocess
    r = subprocess.run(["gofmt", "-w", str(pkg)], capture_output=True, text=True)
    if r.returncode != 0:
        raise RuntimeError(f"gofmt failed: {r.stderr[:300]}")


def main() -> int:

    only = sys.argv[1] if len(sys.argv) > 1 else None
    rc = 0
    for name, src in SOURCES.items():
        if only and name != only:
            continue
        if not src.is_dir():
            print(f"[{name}] source tree missing: {src}", file=sys.stderr)
            rc = 1
            continue
        rc = vendor_one(name, src, TARGET_ROOT) or rc
    return rc


if __name__ == "__main__":
    raise SystemExit(main())
