#!/usr/bin/env bash
set -euo pipefail

# spec11 自动冒烟脚本
# 覆盖场景：
# 1) Kafka 成功消费
# 2) Kafka 失败重试并进入 DLQ
# 3) Beanstalkd 延时任务成功执行
# 4) Beanstalkd 延时任务重试后成功
# 注意：
# - 该脚本不负责启动/停止 Kafka、Redis、Beanstalkd 等基础设施
# - 仅做依赖检查 + 接口验证

# ordercenter-api 地址，可通过环境变量覆盖。
ORDER_API_BASE="${ORDER_API_BASE:-http://127.0.0.1:8888}"

# 统一失败出口。
fail() {
  echo "[FAIL] $*" >&2
  exit 1
}

require_port() {
  local port="$1"
  local name="$2"
  if lsof -iTCP:"$port" -sTCP:LISTEN -n -P >/dev/null 2>&1; then
    echo "[READY] $name on :$port"
    return 0
  fi

  fail "$name 未就绪（端口 :$port 未监听），请先手动启动基础设施后再执行冒烟"
}

# 从 JSON 字符串中提取某字段（适用于简单响应结构）。
extract_json_string() {
  echo "$1" | sed -n "s/.*\"$2\":\"\([^\"]*\)\".*/\1/p" | head -n1
}

# 轮询等待目标状态出现：
# - url: 查询接口
# - expected: 期望 status 值
# - label: 日志标识
wait_status() {
  local url="$1"
  local expected="$2"
  local label="$3"
  local body=""

  for _ in $(seq 1 30); do
    body="$(curl -fsS "$url")" || true
    if echo "$body" | grep -q "\"status\":\"$expected\""; then
      echo "  $label => $body"
      return 0
    fi
    sleep 1
  done

  echo "  $label => $body"
  return 1
}

# 依赖检查：仅检查，不启动。
echo "[STEP] check required ports"
require_port 29092 "kafka"
require_port 6379 "redis"
require_port 11300 "beanstalkd"
require_port 8888 "ordercenter-api"

# 健康检查：确认 API 可访问。
echo "[STEP] health check ordercenter"
curl -fsS "$ORDER_API_BASE/tools/public-ip" >/dev/null || fail "ordercenter-api 不可用: $ORDER_API_BASE"

# Kafka 成功链路。
echo "[STEP] kafka success path"
kafka_ok_resp="$(curl -fsS -X POST "$ORDER_API_BASE/tools/spec11/kafka/publish" \
  -H 'Content-Type: application/json' \
  -d '{"userId":1001,"orderCode":"SPEC11-KAFKA-OK","failTimes":0}')"
echo "  KAFKA_OK_PUBLISH => $kafka_ok_resp"
kafka_ok_event_id="$(extract_json_string "$kafka_ok_resp" "eventId")"
[[ -n "$kafka_ok_event_id" ]] || fail "Kafka 成功消息未返回 eventId"
wait_status "$ORDER_API_BASE/tools/spec11/kafka/events/$kafka_ok_event_id" "consumed" "KAFKA_OK_STATUS" || fail "Kafka 成功消息未消费成功"

# Kafka DLQ 链路（通过 failTimes=9 强制进入 DLQ）。
echo "[STEP] kafka dlq path"
kafka_dlq_resp="$(curl -fsS -X POST "$ORDER_API_BASE/tools/spec11/kafka/publish" \
  -H 'Content-Type: application/json' \
  -d '{"userId":1002,"orderCode":"SPEC11-KAFKA-DLQ","failTimes":9}')"
echo "  KAFKA_DLQ_PUBLISH => $kafka_dlq_resp"
kafka_dlq_event_id="$(extract_json_string "$kafka_dlq_resp" "eventId")"
[[ -n "$kafka_dlq_event_id" ]] || fail "Kafka DLQ 消息未返回 eventId"
wait_status "$ORDER_API_BASE/tools/spec11/kafka/events/$kafka_dlq_event_id" "dlq_consumed" "KAFKA_DLQ_STATUS" || fail "Kafka DLQ 链路未完成"

# Beanstalkd 延时任务成功链路。
echo "[STEP] beanstalkd delay success path"
delay_resp="$(curl -fsS -X POST "$ORDER_API_BASE/tools/spec11/tasks/delay" \
  -H 'Content-Type: application/json' \
  -d '{"taskName":"check-order-timeout","payload":"delay-demo","delaySeconds":3,"failTimes":0}')"
echo "  DQ_DELAY_PUBLISH => $delay_resp"
delay_task_id="$(extract_json_string "$delay_resp" "taskId")"
[[ -n "$delay_task_id" ]] || fail "Beanstalkd 延时任务未返回 taskId"
wait_status "$ORDER_API_BASE/tools/spec11/tasks/$delay_task_id" "consumed" "DQ_DELAY_STATUS" || fail "Beanstalkd 延时任务未按预期执行"

# Beanstalkd 延时任务重试链路（failTimes=2）。
echo "[STEP] beanstalkd delay retry path"
delay_retry_resp="$(curl -fsS -X POST "$ORDER_API_BASE/tools/spec11/tasks/delay" \
  -H 'Content-Type: application/json' \
  -d '{"taskName":"check-order-timeout-retry","payload":"delay-retry","delaySeconds":1,"failTimes":2}')"
echo "  DQ_DELAY_RETRY_PUBLISH => $delay_retry_resp"
delay_retry_task_id="$(extract_json_string "$delay_retry_resp" "taskId")"
[[ -n "$delay_retry_task_id" ]] || fail "Beanstalkd 延时重试任务未返回 taskId"
wait_status "$ORDER_API_BASE/tools/spec11/tasks/$delay_retry_task_id" "consumed" "DQ_DELAY_RETRY_STATUS" || fail "Beanstalkd 延时重试任务未最终成功"

# Beanstalkd At 调度任务链路。
echo "[STEP] beanstalkd at schedule path"
run_at_unix="$(( $(date +%s) + 5 ))"
delay_at_resp="$(curl -fsS -X POST "$ORDER_API_BASE/tools/spec11/tasks/delay" \
  -H 'Content-Type: application/json' \
  -d "{\"taskName\":\"check-order-timeout-at\",\"payload\":\"delay-at-demo\",\"executeAtUnix\":$run_at_unix,\"failTimes\":0}")"
echo "  DQ_DELAY_AT_PUBLISH => $delay_at_resp"
delay_at_task_id="$(extract_json_string "$delay_at_resp" "taskId")"
[[ -n "$delay_at_task_id" ]] || fail "Beanstalkd At 调度任务未返回 taskId"
wait_status "$ORDER_API_BASE/tools/spec11/tasks/$delay_at_task_id" "consumed" "DQ_DELAY_AT_STATUS" || fail "Beanstalkd At 调度任务未按预期执行"

# 全部通过。
echo "[PASS] spec11 冒烟通过"
