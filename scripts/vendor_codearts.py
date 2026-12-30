#!/usr/bin/env python3
"""CodeArts vendor 重放脚本（2026-12-25 立线）。

主线 HITZY2002/codearts2api -> modules/codearts2api（module codearts2api）。
副线 iJetLi/dsh-providers-hub 的协议逻辑复刻在 afree 自有文件里
（internal/upstream/afree_secondary.go 等，LIVE_PRESERVE 整文件保留），
对上游活树的改动全部登记为下方锚点补丁，re-vendor 时逐条重放；
锚点缺失即报错退出，禁止静默回退。

用法：python3 scripts/vendor_codearts.py <上游克隆目录>
"""
import shutil
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DST = ROOT / "modules" / "codearts2api"

LIVE_PRESERVE = [
    "afree_bridge.go",
    "go.mod",
    "internal/upstream/afree_secondary.go",
    "internal/upstream/afree_secondary_test.go",
    "internal/pool/afree_hooks.go",
    "internal/server/afree_hooks.go",
    # magpie 逻辑集成（2026-12-27）：超长判定/过滤话术/流式扣留。
    # handler.go 的接线锚点（IsContextOverflowError 终局、cannedErr
    # 换号/终局、hold writer）不在 PATCHES 内，re-vendor 须人工核对
    # MERGE.md CodeArts 节后重放。
    "internal/upstream/afree_magpie_logic.go",
    "internal/upstream/afree_magpie_logic_test.go",
    "internal/server/afree_magpie_logic.go",
    "internal/server/afree_magpie_logic_test.go",
]

# (文件, 旧锚点, 新文本) —— 与 2026-12-25 接入时的活树改动一一对应。
PATCHES = [
    ("internal/upstream/client.go", '"is_confidential": "false",',
     '"is_confidential": "false",\n\t\t"User-Agent":      CodeArtsUserAgent,'),
    ("internal/upstream/models.go", "if err := c.ClaimBenefit(cred); err != nil {",
     "if err := c.ClaimBenefitShared(context.Background(), cred); err != nil {"),
    ("internal/pool/pool.go", "Client:            upstream.New(cfg.UpstreamTimeout),",
     "Client:            clientFor(uid, cfg.UpstreamTimeout),"),
    ("internal/pool/pool.go", "healthy := !a.disabled && now.After(a.coolUntil)",
     "healthy := !a.disabled && now.After(a.coolUntil) && routingOK(a.UID)"),
    # magpie 逻辑集成（2026-12-30）：rate exceeded 文案判 429 软限流，
    # 判定函数在 LIVE_PRESERVE 的 afree_magpie_logic.go，这里只重放接线。
    ("internal/upstream/client.go",
     '\tcase containsHTTPCode(low, "429") || strings.Contains(low, "tm.00001041") ||\n\t\tstrings.Contains(low, "tpm") || strings.Contains(low, "并发会话"):',
     '\tcase containsHTTPCode(low, "429") || strings.Contains(low, "tm.00001041") ||\n\t\tstrings.Contains(low, "tpm") || strings.Contains(low, "并发会话") ||\n\t\tisRateExceededMessage(low):'),
]


def main() -> int:
    if len(sys.argv) != 2:
        print(__doc__)
        return 2
    src = Path(sys.argv[1])
    if not (src / "internal").is_dir():
        print(f"upstream clone missing internal/: {src}")
        return 1
    preserved = {}
    for rel in LIVE_PRESERVE:
        p = DST / rel
        if p.exists():
            preserved[rel] = p.read_bytes()
    # 重建 internal/（上游活树），其余文件（bridge/go.mod/config.example）保留。
    if (DST / "internal").exists():
        shutil.rmtree(DST / "internal")
    shutil.copytree(src / "internal", DST / "internal")
    if (src / "config.example.json").exists():
        shutil.copy2(src / "config.example.json", DST / "config.example.json")
    for rel, data in preserved.items():
        p = DST / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_bytes(data)
    # 锚点补丁重放（其余大块改动见 MERGE.md CodeArts 节，须人工核对后补登记）。
    for rel, old, new in PATCHES:
        p = DST / rel
        text = p.read_text(encoding="utf-8")
        if new in text:
            continue
        if old not in text:
            print(f"ANCHOR MISSING {rel}: {old[:60]}")
            return 1
        p.write_text(text.replace(old, new), encoding="utf-8")
    print("codearts vendor replay done; run GOALL build/vet/test next")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
