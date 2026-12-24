#!/usr/bin/env bash
# AFree Proxy 一键启动脚本
# 用法: ./start.sh [端口号]   (默认 3457)
# 前台运行，Ctrl+C 停止；日志同时输出到终端和 data/start.log
# 默认只绑 127.0.0.1（本机一键启动）：网关 fail-closed，绑非环回地址
# 必须先设 API_KEY 与 ADMIN_PASSWORD，否则拒绝启动。局域网/公网暴露：
#   HOST=0.0.0.0 API_KEY=... ADMIN_PASSWORD=... ./start.sh

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

DEFAULT_PORT=3457
PORT=""

# ---- 参数解析：仅接受一个可选的数字端口 ----
case "${1:-}" in
  "") PORT="$DEFAULT_PORT" ;;
  -h|--help)
    echo "用法: ./start.sh [端口号] (默认 $DEFAULT_PORT)"
    exit 0
    ;;
  *)
    if [[ "$1" =~ ^[0-9]+$ ]] && [ "$1" -ge 1 ] && [ "$1" -le 65535 ]; then
      PORT="$1"
    else
      echo "错误: 无效端口 '$1'（应为 1..65535 的数字）" >&2
      exit 1
    fi
    ;;
esac
# 超过一个参数时拒绝
if [ $# -gt 1 ]; then
  echo "错误: 参数过多，只接受一个可选端口号" >&2
  exit 1
fi

HOST="${HOST:-127.0.0.1}"
case "$HOST" in
  127.*|localhost|::1) ;;
  *)
    # 与网关口径一致：API_KEY_FILE/ADMIN_PASSWORD_FILE（docker secrets）
    # 同样算已设置，不能只认明文变量把密钥文件部署误拦在门外。
    if { [ -z "${API_KEY:-}" ] && [ -z "${API_KEY_FILE:-}" ]; } || { [ -z "${ADMIN_PASSWORD:-}" ] && [ -z "${ADMIN_PASSWORD_FILE:-}" ] && [ "${REQUIRE_ADMIN_AUTH:-true}" != "false" ]; }; then
      echo "错误: HOST=$HOST 为非环回地址，必须同时设置 API_KEY 与 ADMIN_PASSWORD（或对应的 _FILE 密钥文件，网关 fail-closed），或改回默认本机启动。" >&2
      exit 1
    fi
    ;;
esac

# ---- 端口占用检查（不关闭占用者；无 lsof 时跳过，交给网关 bind 报错）----
if command -v lsof >/dev/null 2>&1 && lsof -nP -iTCP:"$PORT" -sTCP:LISTEN >/dev/null 2>&1; then
  echo "错误: 端口 $PORT 已被占用，占用进程如下（本脚本不会关闭它）："
  lsof -nP -iTCP:"$PORT" -sTCP:LISTEN
  echo "可换一个端口: ./start.sh $((PORT + 1))"
  exit 1
fi

# ---- 运行方式：本机有 Go 则直接编译运行，否则回退到 Docker ----
mkdir -p data
LOG_FILE="data/start.log"

if command -v go >/dev/null 2>&1; then
  echo "==> 使用本机 Go 构建..."
  go build -o afree-proxy . || { echo "错误: go build 失败" >&2; exit 1; }
  echo "==> 启动 afree-proxy (host $HOST, port $PORT)"
  echo "==> 管理后台: http://127.0.0.1:$PORT/admin/"
  echo "==> 停止方式: Ctrl+C；日志文件: $LOG_FILE"
  exec ./afree-proxy -host "$HOST" -port "$PORT" 2>&1 | tee "$LOG_FILE"
else
  if ! command -v docker >/dev/null 2>&1; then
    echo "错误: 未找到 Go，也未找到 Docker，无法启动。" >&2
    echo "修复方式（二选一）：" >&2
    echo "  1) brew install go" >&2
    echo "  2) 安装 Docker Desktop: https://www.docker.com/products/docker-desktop/" >&2
    exit 1
  fi
  if ! docker info >/dev/null 2>&1; then
    echo "错误: Docker 已安装但守护进程未运行，请先启动 Docker Desktop。" >&2
    exit 1
  fi
  echo "==> 本机无 Go，使用 Docker 构建..."
  docker build -t afree-proxy-local . >/dev/null || { echo "错误: docker build 失败" >&2; exit 1; }
  echo "==> 启动容器 (host 端口 $PORT -> 容器 3457)"
  echo "==> 管理后台: http://127.0.0.1:$PORT/admin/"
  echo "==> 停止方式: Ctrl+C；日志文件: $LOG_FILE"
  # 容器内恒绑 0.0.0.0（网关默认），宿主侧发布地址由 HOST 决定；
  # API_KEY/ADMIN_PASSWORD 必须透传进容器，否则 fail-closed 拒绝启动。
  DOCKER_ARGS=(
    --rm -i --name afree-proxy-local
    -p "$HOST:$PORT:3457"
    -v "$ROOT_DIR/data:/app/data"
    -e API_KEY -e API_KEY_FILE -e ADMIN_PASSWORD -e ADMIN_PASSWORD_FILE -e REQUIRE_ADMIN_AUTH
  )
  # override.md 存在才挂载，避免 Docker 把它创建成目录
  if [ -f override.md ]; then
    DOCKER_ARGS+=(-v "$ROOT_DIR/override.md:/app/override.md:ro")
  fi
  # 前台跟随容器，sig-proxy 默认转发信号，Ctrl+C 即停止容器，不留后台进程
  exec docker run "${DOCKER_ARGS[@]}" afree-proxy-local -port 3457 2>&1 | tee "$LOG_FILE"
fi
