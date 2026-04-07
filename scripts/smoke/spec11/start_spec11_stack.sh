#!/usr/bin/env bash
set -euo pipefail

# spec11 业务进程启动脚本
# 作用：
# 1) 检查基础设施端口（Kafka/Kafka UI/Redis/Beanstalkd）
# 2) 启动 ordercenter-api 与两个 consumer 进程
# 3) 记录 PID 与日志到 /tmp/spec11-smoke

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/../../.." && pwd)"
PID_DIR="${PID_DIR:-/tmp/spec11-smoke}"
mkdir -p "$PID_DIR"

# 通用进程启动器：
# - name: 展示名称
# - cmd: 真实启动命令
# - log: 日志输出路径
# - pidfile: PID 文件路径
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

# 等待端口可用，用于判断依赖是否就绪。
wait_port() {
  local port="$1"
  local name="$2"
  for _ in $(seq 1 40); do
    if lsof -iTCP:"$port" -sTCP:LISTEN -n -P >/dev/null 2>&1; then
      echo "[READY] $name on :$port"
      return 0
    fi
    sleep 1
  done
  echo "[WARN] $name not ready on :$port"
  return 1
}

# 依赖检查：
# - Kafka: 29092
# - Kafka UI: 8086
# - Redis: 6379（复用本机已有）
# - Beanstalkd: 11300
echo "[STEP] check infra ports"
wait_port 29092 "kafka" || { echo "[FAIL] kafka not ready, please run scripts/smoke/spec11/start_spec11_infra.sh"; exit 1; }
wait_port 8086 "kafka-ui" || { echo "[FAIL] kafka-ui not ready, please run scripts/smoke/spec11/start_spec11_infra.sh"; exit 1; }
wait_port 6379 "redis" || { echo "[FAIL] redis not ready, please run scripts/smoke/spec11/start_spec11_infra.sh"; exit 1; }
wait_port 11300 "beanstalkd" || { echo "[FAIL] beanstalkd not ready, please run scripts/smoke/spec11/start_spec11_infra.sh"; exit 1; }

# 启动 API 服务。
start_one "ordercenter-api" \
  "exec env GOCACHE=/tmp/go-build go run api/ordercenter/ordercenter.go -f api/ordercenter/etc/ordercenter-api.yaml" \
  "$PID_DIR/ordercenter-api.log" \
  "$PID_DIR/ordercenter-api.pid"
wait_port 8888 "ordercenter-api" || true

# 启动 Kafka Consumer（含重试/DLQ 逻辑）。
start_one "spec11-kafka-consumer" \
  "exec env GOCACHE=/tmp/go-build go run ./mq/kafka/spec11consumer -f mq/kafka/spec11consumer/etc/spec11-kafka-consumer.yaml" \
  "$PID_DIR/spec11-kafka-consumer.log" \
  "$PID_DIR/spec11-kafka-consumer.pid"

# 启动 Beanstalkd Delay Consumer。
start_one "spec11-delay-consumer" \
  "exec env GOCACHE=/tmp/go-build go run ./mq/delay/spec11consumer -f mq/delay/spec11consumer/etc/spec11-delay-consumer.yaml" \
  "$PID_DIR/spec11-delay-consumer.log" \
  "$PID_DIR/spec11-delay-consumer.pid"

sleep 3
# 所有进程日志目录提示。
echo "[DONE] spec11 stack started, logs in $PID_DIR"
