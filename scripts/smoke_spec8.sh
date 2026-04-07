#!/usr/bin/env bash
set -euo pipefail

USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"
USER_DEV_BASE="${USER_DEV_BASE:-http://127.0.0.1:9092}"
RPC_DEV1_BASE="${RPC_DEV1_BASE:-http://127.0.0.1:6470}"
RPC_DEV2_BASE="${RPC_DEV2_BASE:-http://127.0.0.1:6471}"
PROM_BASE="${PROM_BASE:-http://127.0.0.1:9090}"
GRAFANA_BASE="${GRAFANA_BASE:-http://127.0.0.1:3000}"
JAEGER_BASE="${JAEGER_BASE:-http://127.0.0.1:16686}"
PYROSCOPE_BASE="${PYROSCOPE_BASE:-http://127.0.0.1:4040}"

fail() {
  echo "[FAIL] $*" >&2
  exit 1
}

extract_json_string() {
  echo "$1" | sed -n "s/.*\"$2\":\"\([^\"]*\)\".*/\1/p" | head -n1
}

extract_json_number() {
  echo "$1" | sed -n "s/.*\"$2\":\([0-9][0-9]*\).*/\1/p" | head -n1
}

echo "[STEP] check local observability endpoints"
curl -fsS "$PROM_BASE/-/ready" >/dev/null || fail "Prometheus 未就绪: $PROM_BASE"
curl -fsS "$GRAFANA_BASE/api/health" >/dev/null || fail "Grafana 未就绪: $GRAFANA_BASE"
curl -fsS "$JAEGER_BASE/" >/dev/null || fail "Jaeger 未就绪: $JAEGER_BASE"
curl -fsS "$PYROSCOPE_BASE/" >/dev/null || fail "Pyroscope 未就绪: $PYROSCOPE_BASE"

echo "[STEP] health checks"
curl -fsS "$USER_DEV_BASE/healthz" >/dev/null || fail "usercenter-api 健康检查失败"
curl -fsS "$RPC_DEV1_BASE/healthz" >/dev/null || fail "ordercenter-rpc(8080) 健康检查失败"
curl -fsS "$RPC_DEV2_BASE/healthz" >/dev/null || fail "ordercenter-rpc(8081) 健康检查失败"

echo "[STEP] metrics endpoints"
user_metrics="$(curl -fsS "$USER_DEV_BASE/metrics")"
rpc1_metrics="$(curl -fsS "$RPC_DEV1_BASE/metrics")"
rpc2_metrics="$(curl -fsS "$RPC_DEV2_BASE/metrics")"
printf '%s' "$user_metrics" | grep -q "process_cpu_seconds_total" || fail "usercenter-api metrics 不完整"
printf '%s' "$rpc1_metrics" | grep -q "go_gc_duration_seconds" || fail "ordercenter-rpc(8080) metrics 不完整"
printf '%s' "$rpc2_metrics" | grep -q "go_gc_duration_seconds" || fail "ordercenter-rpc(8081) metrics 不完整"

suffix="$(date +%s)"
username="spec8_${suffix}"
email="spec8_${suffix}@example.com"

echo "[STEP] register user"
register_resp="$(curl -fsS -X POST "$USER_API_BASE/users/register" \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"$username\",\"email\":\"$email\"}")"
echo "  REGISTER => $register_resp"
user_id="$(extract_json_number "$register_resp" "id")"
[[ -n "$user_id" ]] || fail "注册未返回 id"

echo "[STEP] login"
login_resp="$(curl -fsS -X POST "$USER_API_BASE/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$user_id}")"
echo "  LOGIN => $login_resp"
access_token="$(extract_json_string "$login_resp" "token")"
[[ -n "$access_token" ]] || fail "登录未返回 token"

echo "[STEP] generate distributed trace"
orders_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$USER_API_BASE/user/$user_id/orders")"
echo "  ORDERS => $orders_resp"
printf '%s' "$orders_resp" | grep -q "\"orders\"" || fail "跨服务调用未返回订单列表"

echo "[STEP] generate profiling workload"
busy_resp="$(curl -fsS "$USER_API_BASE/tools/spec8/observe/busy?cpuMs=1500&allocMb=32")"
echo "  BUSY => $busy_resp"
printf '%s' "$busy_resp" | grep -q "\"cpuMs\":1500" || fail "profiling 演示接口返回异常"

sleep 3

echo "[STEP] verify Jaeger service catalog"
jaeger_services="$(curl -fsS "$JAEGER_BASE/api/services")"
echo "  JAEGER_SERVICES => $jaeger_services"
printf '%s' "$jaeger_services" | grep -q "usercenter-api" || fail "Jaeger 未看到 usercenter-api 服务"
printf '%s' "$jaeger_services" | grep -q "ordercenter-rpc" || fail "Jaeger 未看到 ordercenter-rpc 服务"

echo "[STEP] verify Pyroscope page"
pyroscope_page="$(curl -fsS "$PYROSCOPE_BASE/")"
printf '%s' "$pyroscope_page" | grep -qi "pyroscope" || fail "Pyroscope 页面不可识别"

echo "[PASS] spec8 冒烟通过"
