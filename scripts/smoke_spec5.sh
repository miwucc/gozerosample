#!/usr/bin/env bash
set -euo pipefail

# Spec5 自动化冒烟脚本（阶段1~7）
# 覆盖：
# 1) 服务发现 + API -> RPC 主链路
# 2) 负载均衡观测（多实例）
# 3) RPC 客户端超时 + API 层降级
# 4) 熔断观测 + fallback
# 5) 限流（429）
# 6) 降载演示入口可调用（压测探针为可选）

USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"
ETCD_ENDPOINTS="${ETCD_ENDPOINTS:-127.0.0.1:2379}"
ETCD_KEY_PREFIX="${ETCD_KEY_PREFIX:-ordercenter.rpc}"
TEST_USER_ID="${TEST_USER_ID:-1001}"
REQUIRE_TWO_RPC="${REQUIRE_TWO_RPC:-1}"
RUN_SHEDDING_PROBE="${RUN_SHEDDING_PROBE:-0}"

WORK_DIR="${WORK_DIR:-/tmp/spec5-smoke}"
mkdir -p "$WORK_DIR"

fail() {
  echo "[FAIL] $*" >&2
  exit 1
}

extract_json_string() {
  # $1: json, $2: field
  echo "$1" | sed -n "s/.*\"$2\":\"\([^\"]*\)\".*/\1/p"
}

extract_json_number() {
  # $1: json, $2: field
  echo "$1" | sed -n "s/.*\"$2\":\([0-9][0-9]*\).*/\1/p" | head -n1
}

count_code_parallel() {
  # $1 path, $2 total, $3 concurrency, $4 output prefix, $5 target code
  local path="$1"
  local total="$2"
  local concurrency="$3"
  local prefix="$4"
  local target_code="$5"
  local codes_file="$WORK_DIR/${prefix}-codes.txt"
  : > "$codes_file"

  for i in $(seq "$total"); do
    (
      code="$(curl -s -o "$WORK_DIR/${prefix}-${i}.json" -w "%{http_code}" \
        -H "Authorization: Bearer $access_token" \
        "$USER_API_BASE$path")"
      echo "$code" >> "$codes_file"
    ) &

    while [[ "$(jobs -pr | wc -l | tr -d ' ')" -ge "$concurrency" ]]; do
      sleep 0.01
    done
  done
  wait

  awk -v code="$target_code" '$1==code{c++} END{print c+0}' "$codes_file"
}

echo "[STEP] check tools"
command -v curl >/dev/null 2>&1 || fail "curl 未安装"
command -v etcdctl >/dev/null 2>&1 || fail "etcdctl 未安装"

echo "[STEP] check etcd endpoint"
etcdctl --endpoints="$ETCD_ENDPOINTS" endpoint health >/dev/null || fail "etcd 不可用: $ETCD_ENDPOINTS"

echo "[STEP] verify rpc registration in etcd"
rpc_keys="$(etcdctl --endpoints="$ETCD_ENDPOINTS" get "$ETCD_KEY_PREFIX" --prefix --keys-only | sed '/^$/d')"
[[ -n "$rpc_keys" ]] || fail "etcd 中未发现 $ETCD_KEY_PREFIX 注册键，请先启动 ordercenter-rpc"
echo "$rpc_keys" | sed 's/^/  /'
rpc_count="$(echo "$rpc_keys" | wc -l | tr -d ' ')"
if [[ "$REQUIRE_TWO_RPC" == "1" ]] && [[ "$rpc_count" -lt 2 ]]; then
  fail "当前仅发现 $rpc_count 个 rpc 实例，阶段2需要至少2个实例"
fi

echo "[STEP] health check usercenter"
curl -fsS "$USER_API_BASE/tools/snowflake/next" >/dev/null || fail "usercenter 不可用: $USER_API_BASE"

echo "[STEP] login (usercenter)"
login_resp="$(curl -fsS -X POST "$USER_API_BASE/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$TEST_USER_ID}")"
echo "  LOGIN => $login_resp"
access_token="$(extract_json_string "$login_resp" "token")"
[[ -n "$access_token" ]] || fail "登录未返回 token"

echo "[STEP] stage1 main chain: api -> rpc get user orders"
orders_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$USER_API_BASE/user/$TEST_USER_ID/orders")"
echo "  ORDERS => $orders_resp"
echo "$orders_resp" | grep -q '"orders"' || fail "返回结果缺少 orders 字段"

echo "[STEP] stage2 load-balance observe"
lb_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$USER_API_BASE/tools/spec5/lb/instances?times=30")"
echo "  LB => $lb_resp"
lb_unique="$(extract_json_number "$lb_resp" "unique")"
[[ -n "$lb_unique" ]] || fail "lb 返回缺少 unique"
if [[ "$REQUIRE_TWO_RPC" == "1" ]] && [[ "$lb_unique" -lt 2 ]]; then
  fail "负载均衡观测未命中多个实例 (unique=${lb_unique})"
fi

echo "[STEP] stage3 rpc timeout + fallback"
timeout_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$USER_API_BASE/tools/spec5/timeout/rpc?sleepMs=1500&timeoutMs=300")"
echo "  TIMEOUT => $timeout_resp"
echo "$timeout_resp" | grep -q '"timedOut":true' || fail "未复现 timedOut=true"
echo "$timeout_resp" | grep -q '"fallbackUsed":true' || fail "未复现 fallbackUsed=true"

echo "[STEP] stage4 breaker raw"
breaker_raw_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$USER_API_BASE/tools/spec5/breaker/raw?repeat=25&reason=smoke")"
echo "  BREAKER_RAW => $breaker_raw_resp"
failed_count="$(extract_json_number "$breaker_raw_resp" "failed")"
[[ -n "$failed_count" ]] || fail "breaker raw 返回缺少 failed"
[[ "$failed_count" -gt 0 ]] || fail "breaker raw 未出现失败"

echo "[STEP] stage4 fallback"
breaker_fallback_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$USER_API_BASE/tools/spec5/breaker/fallback?reason=smoke")"
echo "  BREAKER_FALLBACK => $breaker_fallback_resp"
echo "$breaker_fallback_resp" | grep -q '"fallbackUsed":true' || fail "fallback 接口未返回 fallbackUsed=true"

echo "[STEP] stage5 token limiter (redis)"
token_limited="$(count_code_parallel "/tools/spec5/ratelimit/token" 30 20 "token-rate" "429")"
echo "  TOKEN_RATE_LIMITED_COUNT => $token_limited"
[[ "$token_limited" -ge 1 ]] || fail "token limiter 未触发（未出现 429）"

echo "[STEP] stage5 period limiter (redis)"
period_limited="$(count_code_parallel "/tools/spec5/ratelimit/period" 20 15 "period-rate" "429")"
period_unavailable="$(count_code_parallel "/tools/spec5/ratelimit/period" 20 15 "period-rate" "503")"
echo "  PERIOD_RATE_LIMITED_COUNT => $period_limited"
echo "  PERIOD_UNAVAILABLE_COUNT => $period_unavailable"
if [[ "$period_limited" -lt 1 && "$period_unavailable" -lt 1 ]]; then
  fail "period limiter 未触发（既无 429 也无 503）"
fi

echo "[STEP] stage6 load-shedding probe entry"
load_resp="$(curl -fsS \
  "$USER_API_BASE/tools/spec5/load/work?sleepMs=120")"
echo "  LOAD_WORK => $load_resp"
echo "$load_resp" | grep -q '"sleptMs"' || fail "load/work 未返回 sleptMs"

if [[ "$RUN_SHEDDING_PROBE" == "1" ]]; then
  if command -v bash >/dev/null 2>&1 && [[ -x "./tools/smoke/spec5/shedding_probe.sh" ]]; then
    echo "[STEP] optional shedding pressure probe"
    ACCESS_TOKEN="$access_token" USER_API_BASE="$USER_API_BASE" ./tools/smoke/spec5/shedding_probe.sh || true
  fi
fi

echo "[PASS] spec5 全阶段冒烟通过"
