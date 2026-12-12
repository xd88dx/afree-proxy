#!/usr/bin/env python3
"""门面零消费审计（2026-12-13）：四门面（wbbridge/twbridge/xhbridge/lmbridge）
导出符号 vs 主仓消费集。零消费即失败退出，防死导出回潮。
判据：导出解析取 afree_bridge.go 三形态（type 别名 / var 别名 / 导出 func）；
消费集取 internal/ + cmd/ + main.go 中 <bridge包名>.Symbol 出现（排除门面自身
文件与 modules/ 内 vendor 自用）。故意保留的导出须在 EXEMPT 白名单写明原因。
另查 vendor 脚本对 apply_* 的调用是否都有定义（历史错修：只加调用未定义）。
退出码：0 = 全覆盖（或豁免有据）；1 = 有零消费/未定义调用。
"""
import re, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BRIDGES = {
    "wbbridge": ROOT / "modules/workbuddy2api/afree_bridge.go",
    "twbridge": ROOT / "modules/traework2api/afree_bridge.go",
    "xhbridge": ROOT / "modules/xhx2api/afree_bridge.go",
    "lmbridge": ROOT / "modules/loomy2api/afree_bridge.go",
}
# 故意保留的零消费导出（写明原因；新增豁免须评审，不得静默放过当前缺口）
EXEMPT = {}

def exports(path):
    text = path.read_text(encoding="utf-8")
    syms = set()
    for m in re.finditer(r"^type\s*\(\n(.*?)^\)", text, re.M | re.S):
        for mm in re.finditer(r"(?m)^\s*([A-Z]\w*)\s*=", m.group(1)):
            syms.add(mm.group(1))
    for m in re.finditer(r"^var\s*\(\n(.*?)^\)", text, re.M | re.S):
        for mm in re.finditer(r"(?m)^\s*([A-Z]\w*)\s*=", m.group(1)):
            syms.add(mm.group(1))
    for m in re.finditer(r"(?m)^func\s+([A-Z]\w*)\s*\(", text):
        syms.add(m.group(1))
    return syms

def consumed(pkg):
    pat = re.compile(r"\b" + pkg + r"\.([A-Z]\w*)")
    hits = set()
    for base in [ROOT / "internal", ROOT / "cmd"]:
        if not base.is_dir():
            continue
        for f in base.rglob("*.go"):
            hits |= set(pat.findall(f.read_text(encoding="utf-8", errors="ignore")))
    m = ROOT / "main.go"
    if m.is_file():
        hits |= set(pat.findall(m.read_text(encoding="utf-8", errors="ignore")))
    return hits

def undefined_apply_calls():
    script = ROOT / "scripts/vendor_misakano_panels.py"
    text = script.read_text(encoding="utf-8")
    defined = set(re.findall(r"(?m)^def\s+(apply_\w+)\s*\(", text))
    called = set(re.findall(r"(?m)^\s+(apply_\w+)\s*\(", text))
    return sorted(called - defined)

def main():
    bad = []
    for pkg, path in BRIDGES.items():
        exp = exports(path); got = consumed(pkg)
        zero = sorted(exp - got)
        for s in zero:
            if (pkg, s) in EXEMPT:
                print(f"EXEMPT {pkg}.{s}: {EXEMPT[(pkg, s)]}")
            else:
                bad.append(f"{pkg}.{s}")
    undef = undefined_apply_calls()
    for u in undef:
        bad.append(f"vendor_misakano_panels.py: undefined call {u}")
    if bad:
        print("FACADE AUDIT FAIL (%d):" % len(bad))
        for b in bad:
            print("  " + b)
        return 1
    print("FACADE AUDIT OK: 四门面导出全消费, vendor apply_* 定义闭合")
    return 0

if __name__ == "__main__":
    sys.exit(main())
