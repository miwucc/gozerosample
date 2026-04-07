#!/usr/bin/env bash
set -euo pipefail

GATEWAY_BASE="${GATEWAY_BASE:-http://127.0.0.1:8890}"
GATEWAY_DEV="${GATEWAY_DEV:-http://127.0.0.1:9095}"
ORDER_API_BASE="${ORDER_API_BASE:-http://127.0.0.1:8888}"
USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"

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

echo "[STEP] check backend health"
curl -fsS "$USER_API_BASE/auth/login" -X POST -H 'Content-Type: application/json' -d '{"userId":1}' >/dev/null || fail "usercenter-api 未就绪: $USER_API_BASE"
curl -fsS "$ORDER_API_BASE/tools/public-ip" >/dev/null || fail "ordercenter-api 未就绪: $ORDER_API_BASE"

echo "[STEP] gateway health"
curl -fsS "$GATEWAY_DEV/healthz" >/dev/null || fail "main gateway 健康检查失败"

echo "[STEP] gateway metrics"
gateway_metrics="$(curl -fsS "$GATEWAY_DEV/metrics")"
printf '%s' "$gateway_metrics" | grep -q "go_gc_duration_seconds" || fail "main gateway metrics 不完整"

suffix="$(date +%s)"
username="spec9_${suffix}"
email="spec9_${suffix}@example.com"

echo "[STEP] register via HTTP gateway"
register_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/usercenter/users/register" \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"$username\",\"email\":\"$email\"}")"
echo "  REGISTER => $register_resp"
user_id="$(extract_json_number "$register_resp" "id")"
[[ -n "$user_id" ]] || fail "注册未返回 id"

echo "[STEP] login via HTTP gateway"
login_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/usercenter/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$user_id}")"
echo "  LOGIN => $login_resp"
access_token="$(extract_json_string "$login_resp" "token")"
refresh_token="$(extract_json_string "$login_resp" "refreshToken")"
[[ -n "$access_token" ]] || fail "登录未返回 token"
[[ -n "$refresh_token" ]] || fail "登录未返回 refreshToken"

echo "[STEP] query user via HTTP gateway"
query_user_resp="$(curl -fsS "$GATEWAY_BASE/api/usercenter/users/$user_id" \
  -H "Authorization: Bearer $access_token")"
echo "  QUERY_USER => $query_user_resp"
printf '%s' "$query_user_resp" | grep -q "\"id\":$user_id" || fail "查询用户返回异常"

echo "[STEP] refresh access token via HTTP gateway"
refresh_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/usercenter/auth/refresh" \
  -H 'Content-Type: application/json' \
  -d "{\"refreshToken\":\"$refresh_token\"}")"
echo "  REFRESH => $refresh_resp"
new_access_token="$(extract_json_string "$refresh_resp" "token")"
[[ -n "$new_access_token" ]] || fail "刷新接口未返回 token"

echo "[STEP] create order via HTTP gateway"
create_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/ordercenter/orders/create" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $access_token" \
  -d "{\"userId\":$user_id,\"productId\":1001,\"quantity\":2}")"
echo "  CREATE_ORDER => $create_resp"
order_id="$(extract_json_number "$create_resp" "id")"
[[ -n "$order_id" ]] || fail "创建订单未返回 id"

echo "[STEP] query order via HTTP gateway"
query_order_resp="$(curl -fsS "$GATEWAY_BASE/api/ordercenter/orders/$order_id" \
  -H "Authorization: Bearer $access_token")"
echo "  QUERY_ORDER => $query_order_resp"
printf '%s' "$query_order_resp" | grep -q "\"id\":$order_id" || fail "HTTP gateway 查询订单返回异常"

echo "[STEP] ping via gRPC gateway"
grpc_ping_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/rpc/ordercenter/ping" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $access_token" \
  -d '{"ping":"gateway"}')"
echo "  GRPC_PING => $grpc_ping_resp"
printf '%s' "$grpc_ping_resp" | grep -q '"pong":"pong"' || fail "gRPC gateway ping 返回异常"

echo "[STEP] get order via gRPC gateway"
grpc_order_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/rpc/ordercenter/get" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $access_token" \
  -d "{\"id\":$order_id}")"
echo "  GRPC_GET_ORDER => $grpc_order_resp"
printf '%s' "$grpc_order_resp" | grep -q "\"id\":\"$order_id\"\|\"id\":$order_id" || fail "gRPC gateway 查询订单返回异常"

echo "[STEP] get user orders via gRPC gateway"
grpc_orders_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/rpc/ordercenter/user-orders" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $access_token" \
  -d "{\"userId\":$user_id}")"
echo "  GRPC_USER_ORDERS => $grpc_orders_resp"
printf '%s' "$grpc_orders_resp" | grep -q '"orders"' || fail "gRPC gateway 用户订单返回异常"

echo "[STEP] get rpc instance via gRPC gateway"
grpc_instance_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/rpc/ordercenter/get-instance" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $access_token" \
  -d '{}')"
echo "  GRPC_INSTANCE => $grpc_instance_resp"
printf '%s' "$grpc_instance_resp" | grep -q '"instance"' || fail "gRPC gateway 实例信息返回异常"

echo "[STEP] ping via ProtoSets route"
protoset_ping_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/rpc-protoset/ordercenter/ping" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $access_token" \
  -d '{"ping":"gateway-protoset"}')"
echo "  PROTOSET_PING => $protoset_ping_resp"
printf '%s' "$protoset_ping_resp" | grep -q '"pong":"pong"' || fail "ProtoSets ping 返回异常"

echo "[STEP] get order via ProtoSets route"
protoset_order_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/rpc-protoset/ordercenter/get" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $access_token" \
  -d "{\"id\":$order_id}")"
echo "  PROTOSET_GET_ORDER => $protoset_order_resp"
printf '%s' "$protoset_order_resp" | grep -q "\"id\":\"$order_id\"\|\"id\":$order_id" || fail "ProtoSets 查询订单返回异常"

echo "[STEP] get user orders via ProtoSets route"
protoset_orders_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/rpc-protoset/ordercenter/user-orders" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $access_token" \
  -d "{\"userId\":$user_id}")"
echo "  PROTOSET_USER_ORDERS => $protoset_orders_resp"
printf '%s' "$protoset_orders_resp" | grep -q '"orders"' || fail "ProtoSets 用户订单返回异常"

echo "[PASS] spec9 冒烟通过"
