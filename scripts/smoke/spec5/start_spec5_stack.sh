#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/../../.." && pwd)"
PID_DIR="${PID_DIR:-/tmp/spec5-smoke}"
mkdir -p "$PID_DIR"

start_one() {
  local name="$1"
  local cmd="$2"
  local log="$3"
  local pidfile="$4"
  echo "[START] $name"
  (
    cd "$REPO_ROOT"
    nohup /bin/zsh -lc "$cmd" >"$log" 2>&1 &
    echo $! >"$pidfile"
  )
}

wait_port() {
  local port="$1"
  local name="$2"
  for _ in $(seq 1 30); do
    if lsof -iTCP:"$port" -sTCP:LISTEN -n -P >/dev/null 2>&1; then
      echo "[READY] $name on :$port"
      return 0
    fi
    sleep 1
  done
  echo "[WARN] $name not ready on :$port"
  return 1
}

start_one "ordercenter-rpc-1" \
  "exec env GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache go run rpc/ordercenter/ordercenter.go -f rpc/ordercenter/etc/ordercenter-rpc.yaml" \
  "$PID_DIR/ordercenter-rpc-1.log" \
  "$PID_DIR/ordercenter-rpc-1.pid"
wait_port 8080 "ordercenter-rpc-1" || true

start_one "ordercenter-rpc-2" \
  "exec env GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache go run rpc/ordercenter/ordercenter.go -f rpc/ordercenter/etc/ordercenter-rpc-2.yaml" \
  "$PID_DIR/ordercenter-rpc-2.log" \
  "$PID_DIR/ordercenter-rpc-2.pid"
wait_port 8081 "ordercenter-rpc-2" || true

start_one "usercenter-api" \
  "exec env GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache go run api/usercenter/usercenter.go -f api/usercenter/etc/usercenter-api.yaml" \
  "$PID_DIR/usercenter-api.log" \
  "$PID_DIR/usercenter-api.pid"
wait_port 8889 "usercenter-api" || true

echo "[DONE] pids in $PID_DIR"
