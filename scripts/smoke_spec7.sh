#!/usr/bin/env bash
set -euo pipefail

USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"
ORDER_API_BASE="${ORDER_API_BASE:-http://127.0.0.1:8888}"
REDIS_HOST="${REDIS_HOST:-127.0.0.1}"
REDIS_PORT="${REDIS_PORT:-6379}"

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

count_orders() {
  printf '%s' "$1" | { grep -o '"orderCode"' || true; } | wc -l | tr -d ' '
}

redis_key_exists() {
  local key="$1"
  redis-cli -h "$REDIS_HOST" -p "$REDIS_PORT" EXISTS "$key" 2>/dev/null | tail -n1
}

echo "[STEP] check tools"
command -v curl >/dev/null 2>&1 || fail "curl 未安装"

suffix="$(date +%s)"
username="spec7_${suffix}"
email="spec7_${suffix}@example.com"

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

echo "[STEP] initial list"
initial_list_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$ORDER_API_BASE/orders/user/$user_id")"
echo "  LIST0 => $initial_list_resp"
initial_count="$(count_orders "$initial_list_resp")"

echo "[STEP] create first order"
create1_resp="$(curl -fsS -X POST "$ORDER_API_BASE/orders/create" \
  -H "Authorization: Bearer $access_token" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$user_id,\"productId\":1001,\"quantity\":2}")"
echo "  CREATE1 => $create1_resp"
order_id="$(extract_json_number "$create1_resp" "id")"
detail_id="$(extract_json_number "$create1_resp" "detailId")"
order_code="$(extract_json_string "$create1_resp" "orderCode")"
[[ -n "$order_id" ]] || fail "创建订单未返回 order id"
[[ -n "$detail_id" ]] || fail "创建订单未返回 detailId"
[[ -n "$order_code" ]] || fail "创建订单未返回 orderCode"

echo "[STEP] get order by id"
order_by_id_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$ORDER_API_BASE/orders/$order_id")"
echo "  ORDER_BY_ID => $order_by_id_resp"
[[ "$(extract_json_number "$order_by_id_resp" "id")" == "$order_id" ]] || fail "按 id 查询返回不匹配"

echo "[STEP] get order by code"
order_by_code_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$ORDER_API_BASE/orders/code/$order_code")"
echo "  ORDER_BY_CODE => $order_by_code_resp"
[[ "$(extract_json_string "$order_by_code_resp" "orderCode")" == "$order_code" ]] || fail "按 orderCode 查询返回不匹配"

echo "[STEP] list by user"
list1_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$ORDER_API_BASE/orders/user/$user_id")"
echo "  LIST1 => $list1_resp"
list1_count="$(count_orders "$list1_resp")"
[[ "$list1_count" == "$((initial_count + 1))" ]] || fail "第一次创建后订单数不符合预期"

echo "[STEP] count stat"
count_stat_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$ORDER_API_BASE/orders/count-stat")"
echo "  COUNT_STAT => $count_stat_resp"
printf '%s' "$count_stat_resp" | grep -q "\"userId\":$user_id" || fail "统计结果未包含当前用户"

echo "[STEP] order detail"
detail_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$ORDER_API_BASE/order-details/$detail_id")"
echo "  DETAIL => $detail_resp"
[[ "$(extract_json_number "$detail_resp" "id")" == "$detail_id" ]] || fail "订单详情返回不匹配"

echo "[STEP] create second order to trigger cache-aside invalidation"
create2_resp="$(curl -fsS -X POST "$ORDER_API_BASE/orders/create" \
  -H "Authorization: Bearer $access_token" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$user_id,\"productId\":1002,\"quantity\":1}")"
echo "  CREATE2 => $create2_resp"

echo "[STEP] list by user after invalidation"
list2_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$ORDER_API_BASE/orders/user/$user_id")"
echo "  LIST2 => $list2_resp"
list2_count="$(count_orders "$list2_resp")"
[[ "$list2_count" == "$((list1_count + 1))" ]] || fail "第二次创建后订单数不符合预期"

echo "[STEP] count stat after invalidation"
count_stat_resp2="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$ORDER_API_BASE/orders/count-stat")"
echo "  COUNT_STAT2 => $count_stat_resp2"
printf '%s' "$count_stat_resp2" | grep -q "\"userId\":$user_id" || fail "第二次统计结果未包含当前用户"

if command -v redis-cli >/dev/null 2>&1; then
  echo "[STEP] verify redis keys"
  [[ "$(redis_key_exists "cache:gozerosample:order:id:$order_id")" == "1" ]] || fail "未找到主键缓存 key"
  [[ "$(redis_key_exists "cache:gozerosample:order:orderCode:$order_code")" == "1" ]] || fail "未找到索引缓存 key"
  [[ "$(redis_key_exists "biz:order:list:user:$user_id")" == "1" ]] || fail "未找到订单列表缓存 key"
  [[ "$(redis_key_exists "biz:order:count:stat")" == "1" ]] || fail "未找到订单统计缓存 key"
  [[ "$(redis_key_exists "order-svc:order-detail:id:$detail_id")" == "1" ]] || fail "未找到订单详情缓存 key"
else
  echo "[WARN] redis-cli 未安装，跳过 Redis key 校验"
fi

echo "[PASS] spec7 冒烟通过"
