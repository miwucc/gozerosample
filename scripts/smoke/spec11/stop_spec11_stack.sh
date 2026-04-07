#!/usr/bin/env bash
set -euo pipefail

# spec11 停止脚本
# 作用：
# 1) 先停 Go 进程（ordercenter-api / kafka-consumer / delay-consumer）
# 2) 不操作 Kafka / Redis / Beanstalkd 基础设施（由用户手动管理）

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PID_DIR="${PID_DIR:-/tmp/spec11-smoke}"

# 读取 PID 文件并停止进程。
for f in \
  "$PID_DIR/ordercenter-api.pid" \
  "$PID_DIR/spec11-kafka-consumer.pid" \
  "$PID_DIR/spec11-delay-consumer.pid"; do
  if [[ -f "$f" ]]; then
    pid="$(cat "$f" || true)"
    if [[ -n "$pid" ]]; then
      echo "[STOP] pid=$pid"
      kill "$pid" 2>/dev/null || true
    fi
  fi
done

# 兜底按端口回收 API 进程，避免残留。
for p in 8888; do
  lsof -iTCP:"$p" -sTCP:LISTEN -n -P 2>/dev/null | awk 'NR>1 {print $2}' | xargs -r kill || true
done

echo "[DONE] spec11 app processes stopped (infra remains running)"
