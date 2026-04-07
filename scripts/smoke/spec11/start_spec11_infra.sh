#!/usr/bin/env bash
set -euo pipefail

# spec11 基础设施启动脚本（一次性执行）
# 作用：
# 1) 拉取 Kafka / Kafka UI / Beanstalkd 镜像
# 2) 启动对应容器
# 3) 打印当前容器状态

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/../../.." && pwd)"
KAFKA_COMPOSE_FILE="$REPO_ROOT/tools/smoke/spec11/docker-compose.kafka.yml"
BEANSTALK_COMPOSE_FILE="$REPO_ROOT/tools/smoke/spec11/docker-compose.beanstalkd.yml"

# Kafka 与 UI 镜像拉取（首次会比较慢）
echo "[STEP] pull kafka images (one-time)"
docker compose -f "$KAFKA_COMPOSE_FILE" pull

# Beanstalkd 镜像拉取
echo "[STEP] pull beanstalkd images (one-time)"
docker compose -f "$BEANSTALK_COMPOSE_FILE" pull

# 启动 Kafka/Kafka UI
echo "[STEP] start kafka containers"
docker compose -f "$KAFKA_COMPOSE_FILE" -p kafka up -d

# 启动 Beanstalkd
echo "[STEP] start beanstalkd container"
docker compose -f "$BEANSTALK_COMPOSE_FILE" -p beanstalkd up -d

# 打印状态，便于确认是否启动成功
echo "[STEP] kafka infra status"
docker compose -f "$KAFKA_COMPOSE_FILE" ps

echo "[STEP] beanstalkd infra status"
docker compose -f "$BEANSTALK_COMPOSE_FILE" ps
