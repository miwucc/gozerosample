#!/usr/bin/env bash
set -euo pipefail

# Spec6 自动化冒烟脚本
# 覆盖：
# 1) JWT 保护接口可正常签发/访问
# 2) logx / logc / 结构化字段 / 脱敏 / slow / less logger
# 3) 文件日志落地（access/error/slow）

USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"
WORK_DIR="${WORK_DIR:-/tmp/spec6-smoke}"

mkdir -p "$WORK_DIR"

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

find_log_dir() {
  for dir in \
    "logs/usercenter-api" \
    "api/usercenter/logs/usercenter-api"
  do
    if [[ -d "$dir" ]]; then
      echo "$dir"
      return 0
    fi
  done

  return 1
}

echo "[STEP] check tools"
command -v curl >/dev/null 2>&1 || fail "curl 未安装"

echo "[STEP] health check usercenter"
curl -fsS "$USER_API_BASE/tools/snowflake/next" >/dev/null || fail "usercenter 不可用: $USER_API_BASE"

suffix="$(date +%s)"
username="spec6_${suffix}"
email="spec6_${suffix}@example.com"
phone="13800138000"
secret="refresh-token-demo"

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

echo "[STEP] spec6 log demo"
demo_resp="$(curl -fsS \
  -H "Authorization: Bearer $access_token" \
  "$USER_API_BASE/tools/spec6/log/demo?name=$username&phone=$phone&email=$email&secret=$secret&repeat=5&sleepMs=120&emitError=true")"
echo "  DEMO => $demo_resp"

demo_user_id="$(extract_json_number "$demo_resp" "userId")"
masked_phone="$(extract_json_string "$demo_resp" "maskedPhone")"
masked_email="$(extract_json_string "$demo_resp" "maskedEmail")"
[[ "$demo_user_id" == "$user_id" ]] || fail "返回 userId 不匹配"
[[ "$masked_phone" == "138****8000" ]] || fail "手机号未按预期脱敏"
[[ "$masked_email" == "s***@example.com" ]] || fail "邮箱未按预期脱敏"

log_dir="$(find_log_dir)" || fail "未找到 usercenter 日志目录，请先启动服务并至少调用一次日志接口"
access_log="$log_dir/access.log"
error_log="$log_dir/error.log"
slow_log="$log_dir/slow.log"

[[ -f "$access_log" ]] || fail "access.log 不存在: $access_log"
[[ -f "$error_log" ]] || fail "error.log 不存在: $error_log"
[[ -f "$slow_log" ]] || fail "slow.log 不存在: $slow_log"

echo "[STEP] verify access log"
grep -q "spec6 logx plain message" "$access_log" || fail "access.log 未找到 logx plain message"
grep -q "spec6 logc structured payload" "$access_log" || fail "access.log 未找到 logc structured payload"
grep -q '"service":"usercenter-api"' "$access_log" || fail "access.log 未找到全局字段 service=usercenter-api"

echo "[STEP] verify error log"
grep -q "spec6 logx error sample" "$error_log" || fail "error.log 未找到 logx error sample"
grep -q "spec6 logc error sample" "$error_log" || fail "error.log 未找到 logc error sample"
less_count="$(grep -c "spec6 less logger sample name=$username" "$error_log" || true)"
[[ "$less_count" == "1" ]] || fail "LessLogger 预期只打印 1 次，当前为 $less_count 次"

echo "[STEP] verify slow log"
slow_count="$(grep -c "spec6 logx slow path" "$slow_log" || true)"
slow_count2="$(grep -c "spec6 logc slow path" "$slow_log" || true)"
[[ "$slow_count" -ge 1 ]] || fail "slow.log 未找到 logx slow path"
[[ "$slow_count2" -ge 1 ]] || fail "slow.log 未找到 logc slow path"

echo "[PASS] spec6 冒烟通过"
