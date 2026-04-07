#!/usr/bin/env bash
set -euo pipefail

# Spec3 自动化冒烟脚本（可用于本地和 CI）
# 覆盖最小关键链路：
# 1) usercenter 登录签发 JWT
# 2) JWT 保护接口（创建订单、查询订单）
# 3) 文件上传
# 4) 外部 HTTP 客户端示例（public-ip）
# 5) 用户注册与查询
# 6) 雪花 ID 接口（etcd workerId 分配 + 批量生成）

ORDER_API_BASE="${ORDER_API_BASE:-http://127.0.0.1:8888}"
USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"
TEST_USER_ID="${TEST_USER_ID:-1001}"
TEST_PRODUCT_ID="${TEST_PRODUCT_ID:-2001}"
TEST_QUANTITY="${TEST_QUANTITY:-2}"

WORK_DIR="${WORK_DIR:-/tmp/spec3-smoke}"
mkdir -p "$WORK_DIR"
TEST_FILE="$WORK_DIR/smoke_upload.txt"
printf 'spec3 smoke file %s\n' "$(date '+%F %T')" > "$TEST_FILE"

fail() {
  echo "[FAIL] $*" >&2
  exit 1
}

extract_json_string() {
  # 简单 JSON 字符串提取（适用于本项目固定响应结构）
  # $1: json, $2: field
  echo "$1" | sed -n "s/.*\"$2\":\"\\([^\"]*\\)\".*/\\1/p"
}

extract_json_number() {
  # 简单 JSON 数字提取
  # $1: json, $2: field
  echo "$1" | sed -n "s/.*\"$2\":\\([0-9][0-9]*\\).*/\\1/p" | head -n1
}

echo "[STEP] health check"
curl -fsS "$ORDER_API_BASE/tools/public-ip" >/dev/null || fail "ordercenter 不可用: $ORDER_API_BASE"
curl -fsS "$USER_API_BASE/tools/snowflake/next" >/dev/null || fail "usercenter 不可用: $USER_API_BASE"

echo "[STEP] login (usercenter)"
login_resp="$(curl -fsS -X POST "$USER_API_BASE/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$TEST_USER_ID}")"
echo "  LOGIN => $login_resp"
token="$(extract_json_string "$login_resp" "token")"
refresh_token="$(extract_json_string "$login_resp" "refreshToken")"
[[ -n "$token" ]] || fail "登录未返回 token"
[[ -n "$refresh_token" ]] || fail "登录未返回 refreshToken"

echo "[STEP] refresh token"
refresh_resp="$(curl -fsS -X POST "$USER_API_BASE/auth/refresh" \
  -H 'Content-Type: application/json' \
  -d "{\"refreshToken\":\"$refresh_token\"}")"
echo "  REFRESH => $refresh_resp"
new_token="$(extract_json_string "$refresh_resp" "token")"
[[ -n "$new_token" ]] || fail "刷新 token 未返回新 token"
# 后续使用新 token
token="$new_token"

echo "[STEP] create order (jwt)"
create_resp="$(curl -fsS -X POST "$ORDER_API_BASE/orders/create" \
  -H "Authorization: Bearer $token" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$TEST_USER_ID,\"productId\":$TEST_PRODUCT_ID,\"quantity\":$TEST_QUANTITY}")"
echo "  CREATE_ORDER => $create_resp"
order_id="$(extract_json_number "$create_resp" "id")"
[[ -n "$order_id" ]] || fail "创建订单未返回 id"

echo "[STEP] query order (jwt)"
query_order_resp="$(curl -fsS \
  -H "Authorization: Bearer $token" \
  "$ORDER_API_BASE/orders/$order_id")"
echo "  QUERY_ORDER => $query_order_resp"
queried_order_id="$(extract_json_number "$query_order_resp" "id")"
[[ "$queried_order_id" == "$order_id" ]] || fail "查询订单返回 id 不匹配"

echo "[STEP] upload file"
upload_resp="$(curl -fsS -X POST "$ORDER_API_BASE/files/upload" -F "file=@$TEST_FILE")"
echo "  UPLOAD => $upload_resp"
save_path="$(extract_json_string "$upload_resp" "savePath")"
[[ -n "$save_path" ]] || fail "上传未返回 savePath"

echo "[STEP] public ip client call"
public_ip_resp="$(curl -fsS "$ORDER_API_BASE/tools/public-ip")"
echo "  PUBLIC_IP => $public_ip_resp"
ip="$(extract_json_string "$public_ip_resp" "ip")"
[[ -n "$ip" ]] || fail "public-ip 返回为空"

echo "[STEP] user register"
suffix="$(date +%s)"
email="spec3_${suffix}@example.com"
register_resp="$(curl -fsS -X POST "$USER_API_BASE/users/register" \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"spec3_${suffix}\",\"email\":\"$email\"}")"
echo "  USER_REGISTER => $register_resp"
user_id="$(extract_json_number "$register_resp" "id")"
[[ -n "$user_id" ]] || fail "用户注册未返回 id"

echo "[STEP] login (new registered user)"
new_login_resp="$(curl -fsS -X POST "$USER_API_BASE/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$user_id}")"
echo "  NEW_LOGIN => $new_login_resp"
new_user_token="$(extract_json_string "$new_login_resp" "token")"
[[ -n "$new_user_token" ]] || fail "新注册用户登录未返回 token"

echo "[STEP] query user"
query_user_resp="$(curl -fsS \
  -H "Authorization: Bearer $new_user_token" \
  "$USER_API_BASE/users/$user_id")"
echo "  QUERY_USER => $query_user_resp"
query_user_id="$(extract_json_number "$query_user_resp" "id")"
[[ "$query_user_id" == "$user_id" ]] || fail "查询用户返回 id 不匹配"

echo "[STEP] snowflake next (count=5)"
snowflake_resp="$(curl -fsS "$USER_API_BASE/tools/snowflake/next?count=5")"
echo "  SNOWFLAKE => $snowflake_resp"
echo "$snowflake_resp" | grep -q '"id"' || fail "snowflake 未返回 id 字段"
echo "$snowflake_resp" | grep -q '"workerId"' || fail "snowflake 未返回 workerId 字段"

echo "[PASS] spec3 冒烟通过"
