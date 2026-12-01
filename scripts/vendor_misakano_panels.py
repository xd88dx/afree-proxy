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

# traework2api：discoveryCli 私有字段自行 new，改为宿主钩子注入（nil 回落上游默认）。
# 锚点取上游 domains.go discoveryHTTP() 的字段读取处；注入点在字段声明处加钩子变量、
# 在 discoveryHTTP() 的 nil 判定处优先走钩子。
DISCOVERY_HOOK_VAR = """
// DiscoveryHTTPClient 出站接管钩子（afree 本地补丁，上游原样 nil）：宿主注入
// 解析好的出口客户端；nil = 上游原样自建直连客户端（宿主未接管时）。
var DiscoveryHTTPClient func() *http.Client
"""

DISCOVERY_ANCHOR = "func (c *Client) discoveryHTTP() *http.Client {"
DISCOVERY_REWRITE = """func (c *Client) discoveryHTTP() *http.Client {
\tif DiscoveryHTTPClient != nil {
\t\tif hc := DiscoveryHTTPClient(); hc != nil {
\t\t\treturn hc
\t\t}
\t}"""



# traework2api：pool 选号过滤钩子 + 新增身份钩子（afree 本地化，幂等注入）。
#   - pool.RoutingAllowed：pickLocked 候选过滤（返回 false 的 uid 不参与选号，
#     含兜底路径——反代开关是硬策略不是健康信号，wb 同口径）。
#   - pool.AccountAddedHook：SyncToDir 新账号入库回调（新增身份默认禁用的
#     初始落点；Add 是面板单加路径也挂同一钩子）。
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
		if p.lim.MaxInFlight > 0 && e.inFlight >= p.lim.MaxInFlight {
			continue
		}"""
POOL_PICK_REWRITE = """		if !e.healthy(now) {
			continue
		}
		if RoutingAllowed != nil && !RoutingAllowed(uid) {
			continue
		}
		if p.lim.MaxInFlight > 0 && e.inFlight >= p.lim.MaxInFlight {
			continue
		}"""

POOL_ADD_ANCHOR = """func (p *Pool) Add(a *auth.Auth) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e, ok := p.byUID[a.UID]; ok {
		e.a = a // 保留 credits/cooling 状态
		return
	}
	p.byUID[a.UID] = &entry{a: a}
}"""
POOL_ADD_REWRITE = """func (p *Pool) Add(a *auth.Auth) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e, ok := p.byUID[a.UID]; ok {
		e.a = a // 保留 credits/cooling 状态
		return
	}
	p.byUID[a.UID] = &entry{a: a}
	if AccountAddedHook != nil {
		AccountAddedHook(a.UID)
	}
}"""

POOL_SYNC_ANCHOR = """		seen[a.UID] = true
		if e, ok := p.byUID[a.UID]; ok {
			e.a = a
		} else {
			p.byUID[a.UID] = &entry{a: a}
		}"""
POOL_SYNC_REWRITE = """		seen[a.UID] = true
		if e, ok := p.byUID[a.UID]; ok {
			e.a = a
		} else {
			p.byUID[a.UID] = &entry{a: a}
			if AccountAddedHook != nil {
				AccountAddedHook(a.UID)
			}
		}"""


def apply_traework_pool_rewrites(pkg: Path) -> None:
    path = pkg / "pool" / "pool.go"
    text = path.read_text(encoding="utf-8")
    if "var RoutingAllowed func(uid string) bool" in text:
        return  # 活树已注入（幂等）
    if text.count(POOL_PICK_ANCHOR) != 1 or text.count(POOL_ADD_ANCHOR) != 1 or text.count(POOL_SYNC_ANCHOR) != 1:
        raise RuntimeError(
            f"traework pool.go anchor counts: pick={text.count(POOL_PICK_ANCHOR)} "
            f"add={text.count(POOL_ADD_ANCHOR)} sync={text.count(POOL_SYNC_ANCHOR)} (each must be 1)")
    text = text.replace(POOL_PICK_ANCHOR, POOL_PICK_REWRITE, 1)
    text = text.replace(POOL_ADD_ANCHOR, POOL_ADD_REWRITE, 1)
    text = text.replace(POOL_SYNC_ANCHOR, POOL_SYNC_REWRITE, 1)
    # 钩子变量插在文件头部 import 之后：找第一个 top-level 声明前的位置——
    # 简化为插在 "type Limits struct" 之前（pool.go 稳定锚点）。
    anchor = "type Limits struct"
    if text.count(anchor) != 1:
        raise RuntimeError("traework pool.go Limits anchor not found")
    text = text.replace(anchor, POOL_ROUTING_VAR + chr(10) + anchor, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))



# ---- xhx2api pool 注入（pool.go 与 traework 同构，锚点文本一致，仅 Limits 锚点不同）----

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


def apply_xhx_pool_rewrites(pkg: Path) -> None:
    path = pkg / "pool" / "pool.go"
    text = path.read_text(encoding="utf-8")
    if "var RoutingAllowed func(uid string) bool" in text:
        return
    if text.count(XHX_PICK_ANCHOR) != 1:
        raise RuntimeError(f"xhx pool.go pick anchor count = {text.count(XHX_PICK_ANCHOR)} (must be 1)")
    text = text.replace(XHX_PICK_ANCHOR, XHX_PICK_REWRITE, 1)
    if text.count(XHX_LIMITS_ANCHOR) != 1:
        raise RuntimeError("xhx pool.go Limits anchor not found")
    text = text.replace(XHX_LIMITS_ANCHOR, XHX_ROUTING_VAR + chr(10) + XHX_LIMITS_ANCHOR, 1)
    path.write_text(text, encoding="utf-8", newline=chr(10))


# ---- loomy2api pool 注入：选号过滤（Acquire 主路径 + 兜底路径）+ 新增身份钩子 ----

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
LOOMY_HOOKS_REWRITE = None  # 变量插在 SetOptions 定义前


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
        except RuntimeError as exc:
            print(f"[{name}] {exc}", file=sys.stderr)
            return 1
    if name == "loomy2api":
        try:
            apply_loomy_pool_rewrites(pkg)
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
    if name == "xhx2api":
        # cmd/server/config.go 同款拷贝（xhx 无独立测试文件）。
        cfg_dir = pkg / "config"
        cfg_dir.mkdir(parents=True, exist_ok=True)
        cfg_src = source_root / "cmd" / "server" / "config.go"
        cfg_text = cfg_src.read_text(encoding="utf-8")
        cfg_text = cfg_text.replace("package main", "package config", 1)
        (cfg_dir / "config.go").write_text(cfg_text, encoding="utf-8", newline=chr(10))
        copied += 1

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
