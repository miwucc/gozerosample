#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"

# Spec4 自动化冒烟脚本（RPC）
# 覆盖链路：
# 1) usercenter 登录并验证 JWT 保护接口（GetUserOrders）
# 2) usercenter -> ordercenter RPC 一元调用（GetUserOrders）
# 3) 直接调用 RPC：Ping / SendMessage(client stream) / GetMessage(server stream) / PushMessage(bidi stream)
# 4) 验证客户端 metadata 注入 + 服务端 auth 拦截链可用

USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"
RPC_TARGET="${RPC_TARGET:-127.0.0.1:8080}"
RPC_JWT_TOKEN="${RPC_JWT_TOKEN:-}"
RPC_USER_ID="${RPC_USER_ID:-1001}"
TEST_USER_ID="${TEST_USER_ID:-1001}"

fail() {
  echo "[FAIL] $*" >&2
  exit 1
}

echo "[STEP] health check"
curl -fsS "$USER_API_BASE/tools/snowflake/next" >/dev/null || fail "usercenter 不可用: $USER_API_BASE"

echo "[STEP] login (usercenter)"
login_resp="$(curl -fsS -X POST "$USER_API_BASE/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"userId\":$TEST_USER_ID}")"
echo "  LOGIN => $login_resp"
access_token="$(echo "$login_resp" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
[[ -n "$access_token" ]] || fail "登录未返回 token"
if [[ -z "$RPC_JWT_TOKEN" ]]; then
  RPC_JWT_TOKEN="$access_token"
fi
if [[ "$RPC_USER_ID" == "1001" ]]; then
  RPC_USER_ID="$TEST_USER_ID"
fi

echo "[STEP] usercenter -> rpc get user orders"
orders_resp=""
for i in $(seq 1 20); do
  if orders_resp="$(curl -fsS \
    -H "Authorization: Bearer $access_token" \
    "$USER_API_BASE/user/$TEST_USER_ID/orders" 2>/dev/null)"; then
    break
  fi
  sleep 1
done
[[ -n "$orders_resp" ]] || fail "查询用户订单失败（可能是 rpc 服务未就绪或服务发现尚未收敛）"
echo "  ORDERS => $orders_resp"
echo "$orders_resp" | grep -q '"orders"' || fail "查询用户订单未返回 orders 字段"

echo "[STEP] direct rpc smoke (unary + streams)"
rpc_resp="$(RPC_TARGET="$RPC_TARGET" RPC_JWT_TOKEN="$RPC_JWT_TOKEN" RPC_USER_ID="$RPC_USER_ID" \
  GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache \
  go run "$REPO_ROOT/scripts/smoke/spec4/rpc_stream_smoke.go" 2>&1)" || {
  echo "$rpc_resp"
  fail "rpc stream smoke 失败"
}
echo "$rpc_resp"
echo "$rpc_resp" | grep -q '\[PASS\] spec4 rpc smoke passed' || fail "rpc smoke 未通过"

echo "[PASS] spec4 冒烟通过"
