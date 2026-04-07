#!/usr/bin/env bash
set -euo pipefail

PID_DIR="${PID_DIR:-/tmp/spec5-smoke}"

for f in \
  "$PID_DIR/ordercenter-rpc-1.pid" \
  "$PID_DIR/ordercenter-rpc-2.pid" \
  "$PID_DIR/usercenter-api.pid"; do
  if [[ -f "$f" ]]; then
    pid="$(cat "$f" || true)"
    if [[ -n "$pid" ]]; then
      echo "[STOP] pid=$pid"
      kill "$pid" 2>/dev/null || true
    fi
  fi
done

# go run 可能会派生子进程，补一层按端口兜底回收。
for p in 8080 8081 8889; do
  lsof -iTCP:"$p" -sTCP:LISTEN -n -P 2>/dev/null | awk 'NR>1 {print $2}' | xargs -r kill || true
done

sleep 1
for p in 8080 8081 8889; do
  echo "== PORT $p =="
  lsof -iTCP:"$p" -sTCP:LISTEN -n -P || true
done
