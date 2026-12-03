#!/usr/bin/env python3
"""Vendor the three misakano7545 panel-line upstreams into this repository.

2026-11-30 平台基线变更：旧 TraeWork（XCool-603/trae2api vendor 线）随平台
下线移除，改为接入同作者（misakano7545）三条同族面板线：

  - traework2api-panel  → modules/traework2api   （平台键 trae，前缀 twcn:/twgb:）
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
    "httpauth",
    "panel",
    "pool",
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

# panel app.js fetch 基址改写（wb 同款）：上游面板挂在自身 /panel/ 前缀下，
# afree 挂到 /admin/<x>/ 经路径重写转发，前端改相对路径。
PANEL_FETCH_REWRITE = ("fetch('/panel/api/", "fetch('api/")

# xhx2api 扫码登录：服务端返回 /panel/api/login/qr.png 绝对路径，前端 fetch 时
# 会打到 afree 根路径 404（面板实际挂在 /admin/xhxwork/ 下）。改成相对页面的
# 「api/...」——独立部署与 afree 挂载都成立。
XHX_QR_FETCH_ANCHOR = "const kr = await fetch(d.png, {"
XHX_QR_FETCH_REWRITE = "const kr = await fetch(d.png.replace(/^\\/panel\\//, ''), {"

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
LOOMY_SERVER_FILE_CONTENT = "package server\n\n// afree_egress.go \u2014\u2014 per-\u8d26\u53f7\u51fa\u53e3\u7ed1\u5b9a\u94a9\u5b50(afree \u6ce8\u5165,2026-12-02 L2c;\u7531\n// scripts/vendor_misakano_panels.py \u751f\u6210,re-vendor \u540e\u7531 LOOMY_EGRESS \u6587\u4ef6\u6bb5\u91cd\u5efa)\u3002\n// \u5bbf\u4e3b\u5b9e\u73b0 LoomyEgressRTHook(name) \u2192 (RoundTripper, ok):\n//   ok=false           \u2192 fail-closed(\u7ed1\u5b9a\u51fa\u53e3\u5168\u4e0d\u53ef\u7528,\u8be5\u8d26\u53f7\u672c\u6b21\u8bf7\u6c42\u5931\u8d25);\n//   tr!=nil            \u2192 \u8d70\u5bbf\u4e3b RT(\u7ed1\u5b9a\u51fa\u53e3/\u76f4\u8fde\u54e8\u5175);\n//   tr==nil            \u2192 \u56de\u843d vendor \u5171\u4eab client(afree \u52a8\u6001\u51fa\u53e3,\u5e73\u53f0\u7ea7\u8d70\u6c60)\u3002\n// nil \u94a9\u5b50 = \u4e0a\u6e38\u539f\u6837\u884c\u4e3a\u3002\n\nimport (\n\t\"context\"\n\t\"net/http\"\n)\n\ntype egressRTKey struct{}\n\n// WithEgressRT \u628a\u672c\u6b21\u51fa\u7ad9\u4f7f\u7528\u7684 RoundTripper \u6302\u8fdb ctx(upstream.Do \u6d88\u8d39)\u3002\nfunc WithEgressRT(ctx context.Context, tr http.RoundTripper) context.Context {\n\treturn context.WithValue(ctx, egressRTKey{}, tr)\n}\n\n// egressRTFrom ctx \u53d6\u51fa\u7ad9 RT;\u65e0 \u2192 nil\u3002\nfunc egressRTFrom(ctx context.Context) http.RoundTripper {\n\tif ctx == nil {\n\t\treturn nil\n\t}\n\ttr, _ := ctx.Value(egressRTKey{}).(http.RoundTripper)\n\treturn tr\n}\n\n// EgressRTHook \u5bbf\u4e3b\u6ce8\u5165\u7684\u6309\u8d26\u53f7\u51fa\u53e3\u89e3\u6790\u94a9\u5b50(nil = \u4e0a\u6e38\u539f\u6837)\u3002\nvar EgressRTHook func(accountName string) (tr http.RoundTripper, ok bool)\n"
LOOMY_HANDLER_ANCHOR = "\t\ttried = append(tried, acc.Name)\n\t\tstarted := time.Now()\n\n\t\tresp, err := h.Upstream.Do(ctx, http.MethodPost, \"chat/completions\", acc.Session, upReq, extra)\n"
LOOMY_HANDLER_REWRITE = "\t\ttried = append(tried, acc.Name)\n\t\tstarted := time.Now()\n\n\t\t// per-\u8d26\u53f7\u51fa\u53e3\u7ed1\u5b9a(afree L2c):\u94a9\u5b50\u6309\u8d26\u53f7\u540d\u89e3\u6790 RT \u5e76\u6302\u8fdb ctx;\n\t\t// fail-closed \u65f6\u8be5\u8d26\u53f7\u672c\u6b21\u8bf7\u6c42\u5931\u8d25,\u4e0d\u56de\u9000\u5176\u4ed6\u51fa\u53e3/\u76f4\u8fde\u3002\n\t\tif EgressRTHook != nil {\n\t\t\ttr, ok := EgressRTHook(acc.Name)\n\t\t\tif !ok {\n\t\t\t\th.Pool.Release(acc)\n\t\t\t\th.Pool.ReportFailure(acc, 0, \"no usable egress proxy (fail-closed)\", skey, model)\n\t\t\t\tlastErr = fmt.Errorf(\"no usable egress proxy for account %s (fail-closed)\", acc.Name)\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tif tr != nil {\n\t\t\t\tctx = WithEgressRT(ctx, tr)\n\t\t\t}\n\t\t}\n\n\t\tresp, err := h.Upstream.Do(ctx, http.MethodPost, \"chat/completions\", acc.Session, upReq, extra)\n"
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
TRAE_PROXYFOR_CHAT_REWRITE = "\tc.timeoutMu.RLock()\n\thc := c.HTTP\n\tif c.StreamHTTP != nil {\n\t\thc = c.StreamHTTP\n\t}\n\tidle := c.idleTimeout\n\tc.timeoutMu.RUnlock()\n\tvar resp *http.Response\n\tif c.ProxyFor != nil {\n\t\t// \u8d26\u53f7\u9489\u5b9a\u51fa\u53e3(afree L2):tr=nil=\u672a\u7ed1\u5b9a/\u76f4\u8fde \u2192 \u56de\u843d\u5171\u4eab client(\u5e73\u53f0\u7ea7);\n\t\t// tr!=nil \u2192 \u7ed1\u5b9a\u51fa\u53e3 RT;ok=false \u2192 fail-closed\u3002\u9489\u5b9a client \u4e0d\u5403\n\t\t// timeoutMu \u7ba1\u7684\u8d85\u65f6(SSE Timeout=0,\u7a7a\u95f2\u7531\u8c03\u7528\u65b9 idleTimeoutReader \u515c\u5e95)\u3002\n\t\ttr, ok := c.ProxyFor(a)\n\t\tif !ok {\n\t\t\tlog.Printf(\"chat_stream uid=%s: %v\", a.UID, errNoUsableEgress)\n\t\t\treturn nil, 0, nil, errNoUsableEgress\n\t\t}\n\t\tif tr == nil {\n\t\t\tresp, err = hc.Do(req)\n\t\t} else {\n\t\t\tresp, err = (&http.Client{Transport: tr, Timeout: 0}).Do(req)\n\t\t}\n\t} else {\n\t\tc.timeoutMu.RLock()\n\t\tresp, err = hc.Do(req)\n\t\tc.timeoutMu.RUnlock()\n\t}\n\tif err != nil {\n\t\tlog.Printf(\"chat_stream uid=%s: transport error: %v\", a.UID, err)\n\t\treturn nil, 0, nil, err\n\t}\n"
TRAE_PROXYFOR_ERRVAR_ANCHOR = "func (c *Client) ChatStream(a *auth.Auth, body []byte) (rc io.ReadCloser, status int, respBody []byte, err error) {"
TRAE_PROXYFOR_ERRVAR_REWRITE = "// errNoUsableEgress \u8d26\u53f7\u7ed1\u5b9a\u51fa\u53e3\u5168\u4e0d\u53ef\u7528(fail-closed,\u4e0d\u56de\u9000\u76f4\u8fde/\u6c60)\u3002\nvar errNoUsableEgress = errors.New(\"traework upstream: no usable egress proxy for account (fail-closed)\")\n\nfunc (c *Client) ChatStream(a *auth.Auth, body []byte) (rc io.ReadCloser, status int, respBody []byte, err error) {"


def apply_traework_proxyfor(pkg: Path) -> None:
    """ProxyFor 绑定钩子注入(2026-12-02 L2)。幂等:活树已注入时不再含原锚点。"""
    cl = pkg / "upstream" / "client.go"
    text = cl.read_text(encoding="utf-8")
    if "ProxyFor" in text:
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
    if "ProxyFor" in text:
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



# ---- traework2api 目录自动刷新（2026-12-03）----
# 成功 TTL 1h→10min（对齐 WorkBuddy），并暴露强制刷新方法供 afree 5 分钟协程调用。
TRAE_MODELS_TTL_ANCHOR = "dynamicModelsTTL        = time.Hour"
TRAE_MODELS_TTL_REWRITE = "dynamicModelsTTL        = 10 * time.Minute"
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


def apply_traework_models_refresh(pkg: Path) -> None:
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "func (h *Handler) RefreshModels()" in text:
        return
    if text.count(TRAE_MODELS_TTL_ANCHOR) != 1 or text.count(TRAE_MODELS_METHOD_ANCHOR) != 1:
        raise RuntimeError("traework handler.go model refresh anchors not unique")
    text = text.replace(TRAE_MODELS_TTL_ANCHOR, TRAE_MODELS_TTL_REWRITE, 1)
    text = text.replace(TRAE_MODELS_METHOD_ANCHOR, TRAE_MODELS_METHOD_REWRITE, 1)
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

OBSERVE_LOOP_ANCHOR = (
    "\t\ttried[acct.UID] = true\n"
    "\t\tif tr := traceFrom(r); tr != nil && tr.Account == \"\" {\n"
    "\t\t\ttr.Account = accountLabel(acct.UID, acct.Nickname)\n"
    "\t\t}\n"
)
OBSERVE_LOOP_REWRITE = OBSERVE_LOOP_ANCHOR + (
    "\t\tif AfreeAccountObserver != nil {\n"
    "\t\t\tAfreeAccountObserver(r.Context(), acct)\n"
    "\t\t}\n"
)


def apply_traework_observe(pkg: Path) -> None:
    """traework 选号观测注入。幂等：活树已注入时 handler 已含 AfreeAccountObserver。"""
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "AfreeAccountObserver" in text:
        return
    (pkg / OBSERVE_TRAE_FILE).write_text(OBSERVE_TRAE_CONTENT, encoding="utf-8", newline=chr(10))
    if text.count(OBSERVE_LOOP_ANCHOR) != 1:
        raise RuntimeError("traework handler.go observe anchor not unique")
    text = text.replace(OBSERVE_LOOP_ANCHOR, OBSERVE_LOOP_REWRITE, 1)
    hnd.write_text(text, encoding="utf-8", newline=chr(10))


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


def apply_xhx_observe(pkg: Path) -> None:
    hnd = pkg / "server" / "handler.go"
    text = hnd.read_text(encoding="utf-8")
    if "AfreeAccountObserver" in text:
        return
    (pkg / OBSERVE_XHX_FILE).write_text(OBSERVE_XHX_CONTENT, encoding="utf-8", newline=chr(10))
    if text.count(OBSERVE_LOOP_ANCHOR) != 1:
        raise RuntimeError("xhx handler.go observe anchor not unique")
    text = text.replace(OBSERVE_LOOP_ANCHOR, OBSERVE_LOOP_REWRITE, 1)
    hnd.write_text(text, encoding="utf-8", newline=chr(10))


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


def apply_checkin_state(pkg: Path, state_anchor: str, state_rewrite: str) -> None:
    """签到结果持久化注入（2026-12-02）。幂等：活树已含 NoteCheckin 时跳过。"""
    pool = pkg / "pool" / "pool.go"
    text = pool.read_text(encoding="utf-8")
    if "NoteCheckin" in text:
        return
    for anchor, rewrite, label in (
        (CHECKIN_STATUS_ANCHOR, CHECKIN_STATUS_REWRITE, "status"),
        (state_anchor, state_rewrite, "state"),
        (CHECKIN_ENTRY_ANCHOR, CHECKIN_ENTRY_REWRITE, "entry"),
        (CHECKIN_STATUSOF_ANCHOR, CHECKIN_STATUSOF_REWRITE, "statusof"),
        (CHECKIN_LOAD_ANCHOR, CHECKIN_LOAD_REWRITE, "load"),
        (CHECKIN_SAVE_ANCHOR, CHECKIN_SAVE_REWRITE, "save"),
    ):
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
    sch = pkg / "scheduler" / "scheduler.go"
    stext = sch.read_text(encoding="utf-8")
    if stext.count(CHECKIN_SCHED_ANCHOR) != 1:
        raise RuntimeError(f"{pkg.name} scheduler.go checkin anchor not unique")
    stext = stext.replace(CHECKIN_SCHED_ANCHOR, CHECKIN_SCHED_REWRITE, 1)
    sch.write_text(stext, encoding="utf-8", newline=chr(10))


def vendor_one(name: str, source_root: Path, target_root: Path) -> int:
    pkg = target_root / "modules" / name / "internal"
    missing = [p for p in PACKAGES if not (source_root / "internal" / p).is_dir()]
    if len(missing) == len(PACKAGES):
        print(f"[{name}] missing source packages: " + ", ".join(missing), file=sys.stderr)
        return 1

    preserved: dict[Path, bytes] = {}
    root_preserved: dict[str, bytes] = {}
    if pkg.exists():
        # re-vendor：活树根层 afree 自有文件先读出来
        for rel_name in EXTRA_ROOT_PRESERVE:
            src = pkg.parent / rel_name
            if src.is_file():
                root_preserved[rel_name] = src.read_bytes()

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
            # 1) panel app.js fetch 基址
            if package == "panel" and source_file.name == "app.js":
                new_text = new_text.replace(*PANEL_FETCH_REWRITE)
                # xhx2api 扫码图相对化（幂等：已改写文本不再含锚点）
                if name == "xhx2api" and XHX_QR_FETCH_ANCHOR in new_text:
                    new_text = new_text.replace(XHX_QR_FETCH_ANCHOR, XHX_QR_FETCH_REWRITE, 1)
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
            apply_xhx_observe(pkg)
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
        try:
            apply_loomy_pool_rewrites(pkg)
            apply_loomy_rate_rewrites(pkg)
            # 单账号在途默认 3（2026-12-03，与 traework/xhx 对齐）。
            apply_loomy_maxinflight_default(pkg)
            apply_loomy_observe(pkg)
        except RuntimeError as exc:
            print(f"[{name}] {exc}", file=sys.stderr)
            return 1
    if name == "traework2api":
        try:
            apply_traework_pool_rewrites(pkg)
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
            cfg_text = cfg_text.replace("package main", "package config", 1)
            (cfg_dir / cfg_name).write_text(cfg_text, encoding="utf-8", newline=chr(10))
            copied += 1
        # 倍率筛选注入须在 config.go 拷贝完成后执行（锚点在拷贝件上）。
        apply_traework_rate_rewrites(pkg)
        # 目录自动刷新（2026-12-03）：TTL 对齐 WB + 强制刷新方法。
        apply_traework_models_refresh(pkg)
        # 测试夹具补丁（倍率筛选的测试面配套，见 TRAE_TEST_FIXTURE_ANCHOR 注释）。
        apply_traework_test_fixture(pkg)
        # per-账号出口绑定钩子(2026-12-02 L2)。
        apply_traework_proxyfor(pkg)
        # 统一请求日志观测钩子（2026-12-02）。
        apply_traework_observe(pkg)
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
        )
    if name == "xhx2api":
        # cmd/server/config.go 同款拷贝（xhx 无独立测试文件）。
        cfg_dir = pkg / "config"
        cfg_dir.mkdir(parents=True, exist_ok=True)
        cfg_src = source_root / "cmd" / "server" / "config.go"
        cfg_text = cfg_src.read_text(encoding="utf-8")
        cfg_text = cfg_text.replace("package main", "package config", 1)
        (cfg_dir / "config.go").write_text(cfg_text, encoding="utf-8", newline=chr(10))
        copied += 1
        # 倍率筛选注入须在 config.go 拷贝完成后执行（锚点在拷贝件上）。
        apply_xhx_rate_rewrites(pkg)
        # per-账号出口绑定钩子（2026-12-02 L2b）。
        apply_xhx_proxyfor(pkg)

    for rel_name, content in root_preserved.items():
        (pkg.parent / rel_name).write_bytes(content)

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

    print(f"[{name}] copied {copied} files into {pkg} ({rewritten} rewritten)")
    return 0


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
