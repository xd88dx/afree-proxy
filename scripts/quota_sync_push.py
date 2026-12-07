#!/usr/bin/env python3
"""afree-proxy 跨实例额度快照推送（iStore -> 本机/公网 ONLY_ROUTER 副本）。

用法（在 iStore 上运行）：
  QUOTA_SYNC_TOKEN=... QUOTA_SYNC_TARGETS=http://127.0.0.1:3457,http://host:3457 \
    python3 scripts/quota_sync_push.py

  # 或显式参数
  python3 scripts/quota_sync_push.py \
    --source http://127.0.0.1:3457 \
    --target http://127.0.0.1:3457 \
    --target https://replica.example.com

安全口径：
  - 只传额度快照，不传 key/token/绑定；
  - token 走 X-Quota-Sync-Token 头，不放进 URL；
  - 公网目标必须 HTTPS；本机目标建议走 SSH/内网；
  - 目标必须是 ONLY_ROUTER=true 且配置了同一个 QUOTA_SYNC_TOKEN。

建议由 tksync 每 10 分钟调用一次；失败非 0 退出，下一轮重试。
"""

import argparse
import ipaddress
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request

ENDPOINT = "/admin/api/sync/quota"
TOKEN_HEADER = "X-Quota-Sync-Token"


def clean_base(url: str) -> str:
    url = url.strip().rstrip("/")
    parts = urllib.parse.urlparse(url)
    if parts.scheme not in ("http", "https") or not parts.netloc:
        raise ValueError(f"invalid URL: {url!r}")
    return url


def require_secure_target(url: str) -> None:
    parts = urllib.parse.urlparse(url)
    host = parts.hostname or ""
    if parts.scheme == "https":
        return
    try:
        ip = ipaddress.ip_address(host)
        if ip.is_loopback or ip.is_private:
            return
    except ValueError:
        if host.lower() == "localhost":
            return
    raise ValueError(f"public target must use HTTPS: {url!r}")


def request_json(method: str, url: str, token: str, payload: dict | None, timeout: float):
    data = None
    headers = {"Accept": "application/json", TOKEN_HEADER: token}
    if payload is not None:
        data = json.dumps(payload, separators=(",", ":")).encode("utf-8")
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            body = resp.read()
            status = resp.status
    except urllib.error.HTTPError as e:
        body = e.read()
        raise RuntimeError(f"HTTP {e.code}: {body[:300]!r}") from e
    except urllib.error.URLError as e:
        raise RuntimeError(f"request failed: {e.reason}") from e
    try:
        out = json.loads(body)
    except json.JSONDecodeError as e:
        raise RuntimeError(f"invalid JSON response (HTTP {status}): {body[:300]!r}") from e
    if not out.get("success"):
        raise RuntimeError(f"upstream error (HTTP {status}): {out.get('error') or body[:300]!r}")
    return out


def main() -> int:
    ap = argparse.ArgumentParser(description="Push afree-proxy quota snapshots to ONLY_ROUTER replicas")
    ap.add_argument("--source", default=os.environ.get("QUOTA_SYNC_SOURCE_URL", "http://127.0.0.1:3457"),
                    help="primary instance base URL (default: env QUOTA_SYNC_SOURCE_URL or 127.0.0.1:3457)")
    ap.add_argument("--target", action="append", default=[],
                    help="replica base URL; repeatable; env QUOTA_SYNC_TARGETS is comma-separated")
    ap.add_argument("--token", default=os.environ.get("QUOTA_SYNC_TOKEN", ""),
                    help="shared sync token (default: env QUOTA_SYNC_TOKEN)")
    ap.add_argument("--timeout", type=float, default=20.0, help="per-request timeout seconds (default 20)")
    ap.add_argument("--dry-run", action="store_true", help="fetch and validate, but do not push")
    args = ap.parse_args()

    token = args.token.strip()
    if not token:
        print("ERROR: QUOTA_SYNC_TOKEN is empty; set env or --token", file=sys.stderr)
        return 2

    targets = [t.strip() for t in args.target if t.strip()]
    if not targets:
        targets = [t.strip() for t in os.environ.get("QUOTA_SYNC_TARGETS", "").split(",") if t.strip()]
    if not targets:
        print("ERROR: no targets; use --target or QUOTA_SYNC_TARGETS", file=sys.stderr)
        return 2

    try:
        source = clean_base(args.source)
        targets = [clean_base(t) for t in targets]
        for target in targets:
            require_secure_target(target)
    except ValueError as e:
        print(f"ERROR: {e}", file=sys.stderr)
        return 2

    try:
        exported = request_json("GET", source + ENDPOINT, token, None, args.timeout)
    except RuntimeError as e:
        print(f"ERROR: export from {source}: {e}", file=sys.stderr)
        return 2

    payload = {
        "source": "istore",
        "observedAt": exported.get("data", {}).get("exportedAt", 0),
        "snapshots": exported.get("data", {}).get("snapshots", []),
    }
    count = len(payload["snapshots"])
    print(f"exported {count} snapshots from {source}")
    if args.dry_run:
        print(f"dry-run: would push to {len(targets)} target(s)")
        return 0
    if count == 0:
        print("no snapshots; nothing to push")
        return 0

    failed = 0
    for target in targets:
        try:
            result = request_json("POST", target + ENDPOINT, token, payload, args.timeout)
            data = result.get("data", {})
            print(f"ok {target}: applied={data.get('applied', 0)} skipped={data.get('skipped', 0)} "
                  f"failed={data.get('failed', 0)} stale={data.get('stale', 0)}")
        except RuntimeError as e:
            failed += 1
            print(f"FAIL {target}: {e}", file=sys.stderr)

    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
