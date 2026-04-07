#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
TMP_DIR="${TMP_DIR:-/tmp/spec10-smoke}"
mkdir -p "$TMP_DIR"

USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"
ORDER_API_BASE="${ORDER_API_BASE:-http://127.0.0.1:8888}"
RPC_ADDR="${RPC_ADDR:-127.0.0.1:8080}"
GATEWAY_BASE="${GATEWAY_BASE:-http://127.0.0.1:8890}"
GATEWAY_DEV="${GATEWAY_DEV:-http://127.0.0.1:9095}"
CONFIG_TEMPLATE="$ROOT_DIR/tools/smoke/spec10/gateway-config.yaml"
TMP_BAD_CONFIG="$TMP_DIR/gateway-config.bad-secret.yaml"
SECRET_ORIGIN="shared-access-secret-change-me"
SECRET_BAD="shared-access-secret-spec10-rotated"

ETCD_PID_FILE="$TMP_DIR/gateway-etcd.pid"
NACOS_PID_FILE="$TMP_DIR/gateway-nacos.pid"

ETCD_BOOTSTRAP="${ETCD_BOOTSTRAP:-gateway/maingateway/etc/main-gateway.bootstrap.etcd.yaml}"
NACOS_BOOTSTRAP="${NACOS_BOOTSTRAP:-gateway/maingateway/etc/main-gateway.bootstrap.nacos.yaml}"

ETCD_PUBLISH="$ROOT_DIR/tools/smoke/spec10/publish_etcd_config.sh"
NACOS_PUBLISH="$ROOT_DIR/tools/smoke/spec10/publish_nacos_config.sh"

fail() {
  echo "[FAIL] $*" >&2
  exit 1
}

cleanup_existing_gateway_ports() {
  local pids=()
  local pid

  while IFS= read -r pid; do
    [[ -n "$pid" ]] && pids+=("$pid")
  done < <(lsof -tiTCP:8890 -sTCP:LISTEN -n -P 2>/dev/null || true)

  while IFS= read -r pid; do
    [[ -n "$pid" ]] && pids+=("$pid")
  done < <(lsof -tiTCP:9095 -sTCP:LISTEN -n -P 2>/dev/null || true)

  if [[ ${#pids[@]} -eq 0 ]]; then
    return 0
  fi

  # unique (bash 3 compatible)
  pids_str="$(printf "%s\n" "${pids[@]}" | awk '!seen[$0]++' | tr '\n' ' ')"
  echo "[STEP] cleanup existing gateway processes on 8890/9095: $pids_str"
  # shellcheck disable=SC2086
  kill $pids_str 2>/dev/null || true
  sleep 1
}

wait_http_ok() {
  local url="$1"
  local retries="${2:-50}"
  local i=1
  while [[ $i -le $retries ]]; do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.2
    i=$((i + 1))
  done
  return 1
}

check_deps() {
  curl -fsS "$USER_API_BASE/auth/login" -X POST -H "Content-Type: application/json" -d '{"userId":1}' >/dev/null \
    || fail "usercenter-api not ready: $USER_API_BASE"
  curl -fsS "$ORDER_API_BASE/tools/public-ip" >/dev/null \
    || fail "ordercenter-api not ready: $ORDER_API_BASE"
  lsof -iTCP:8080 -sTCP:LISTEN -n -P >/dev/null \
    || fail "ordercenter-rpc not listening: $RPC_ADDR"
}

stop_gateway() {
  local pid_file="$1"
  if [[ -f "$pid_file" ]]; then
    local pid
    pid="$(cat "$pid_file" 2>/dev/null || true)"
    if [[ -n "$pid" ]]; then
      kill "$pid" 2>/dev/null || true
      sleep 1
    fi
  fi

  # go run 会启动中间进程，偶发出现父进程退出但监听进程仍在。
  # 这里按端口兜底清理，避免后续重启被 "port already in use" 卡住。
  local listen_pids
  listen_pids="$(lsof -tiTCP:8890 -sTCP:LISTEN -n -P 2>/dev/null || true)"
  if [[ -n "$listen_pids" ]]; then
    # shellcheck disable=SC2086
    kill $listen_pids 2>/dev/null || true
  fi

  listen_pids="$(lsof -tiTCP:9095 -sTCP:LISTEN -n -P 2>/dev/null || true)"
  if [[ -n "$listen_pids" ]]; then
    # shellcheck disable=SC2086
    kill $listen_pids 2>/dev/null || true
  fi
  sleep 1
}

cleanup_on_exit() {
  stop_gateway "$ETCD_PID_FILE"
  stop_gateway "$NACOS_PID_FILE"
}

trap cleanup_on_exit EXIT

start_gateway_with_bootstrap() {
  local bootstrap="$1"
  local log_file="$2"
  local pid_file="$3"

  lsof -iTCP:8890 -sTCP:LISTEN -n -P >/dev/null && fail "port 8890 already in use"
  lsof -iTCP:9095 -sTCP:LISTEN -n -P >/dev/null && fail "port 9095 already in use"

  (
    cd "$ROOT_DIR"
    env GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache \
      go run gateway/maingateway/gateway.go -bootstrap "$bootstrap" >"$log_file" 2>&1 &
    echo $! >"$pid_file"
  )

  wait_http_ok "$GATEWAY_DEV/healthz" 80 || {
    tail -n 80 "$log_file" || true
    fail "gateway failed to start with bootstrap: $bootstrap"
  }
}

check_gateway_core() {
  local login_resp
  local token
  login_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/usercenter/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"userId":1}')"
  echo "$login_resp" | grep -q '"token"' || fail "gateway login response missing token"
  token="$(echo "$login_resp" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
  [[ -n "$token" ]] || fail "failed to parse access token from login response"

  curl -fsS -X POST "$GATEWAY_BASE/api/rpc/ordercenter/ping" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $token" \
    -d '{"ping":"spec10"}' >/dev/null || fail "grpc gateway ping failed"
}

extract_token() {
  local login_resp
  login_resp="$(curl -fsS -X POST "$GATEWAY_BASE/api/usercenter/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"userId":1}')"
  echo "$login_resp" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p'
}

grpc_ping_http_code() {
  local token="$1"
  curl -sS -o /dev/null -w "%{http_code}" -X POST "$GATEWAY_BASE/api/rpc/ordercenter/ping" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $token" \
    -d '{"ping":"spec10-dynamic"}'
}

make_bad_secret_config() {
  if [[ ! -f "$CONFIG_TEMPLATE" ]]; then
    fail "config template missing: $CONFIG_TEMPLATE"
  fi

  sed "s/${SECRET_ORIGIN}/${SECRET_BAD}/g" "$CONFIG_TEMPLATE" > "$TMP_BAD_CONFIG"
}

verify_dynamic_secret_reload_etcd() {
  echo "[STEP] etcd config-change demo: apply bad secret + restart, request should fail"
  make_bad_secret_config
  (
    cd "$ROOT_DIR"
    CONFIG_FILE="$TMP_BAD_CONFIG" "$ETCD_PUBLISH"
  )
  stop_gateway "$ETCD_PID_FILE"
  start_gateway_with_bootstrap "$ETCD_BOOTSTRAP" "$ETCD_LOG_FILE" "$ETCD_PID_FILE"

  local token code
  token="$(extract_token)"
  [[ -n "$token" ]] || fail "cannot extract token for etcd dynamic test"
  code="$(grpc_ping_http_code "$token")"
  [[ "$code" != "200" ]] || fail "expected non-200 after bad secret (etcd), got 200"

  echo "[STEP] etcd config-change demo: restore secret + restart, request should recover"
  (
    cd "$ROOT_DIR"
    CONFIG_FILE="$CONFIG_TEMPLATE" "$ETCD_PUBLISH"
  )
  stop_gateway "$ETCD_PID_FILE"
  start_gateway_with_bootstrap "$ETCD_BOOTSTRAP" "$ETCD_LOG_FILE" "$ETCD_PID_FILE"
  token="$(extract_token)"
  [[ -n "$token" ]] || fail "cannot extract token after etcd secret restore"
  code="$(grpc_ping_http_code "$token")"
  [[ "$code" == "200" ]] || fail "expected 200 after secret restore (etcd), got $code"
}

verify_dynamic_secret_reload_nacos() {
  echo "[STEP] nacos config-change demo: apply bad secret + restart, request should fail"
  make_bad_secret_config
  (
    cd "$ROOT_DIR"
    CONFIG_FILE="$TMP_BAD_CONFIG" "$NACOS_PUBLISH"
  )
  stop_gateway "$NACOS_PID_FILE"
  start_gateway_with_bootstrap "$NACOS_BOOTSTRAP" "$NACOS_LOG_FILE" "$NACOS_PID_FILE"

  local token code
  token="$(extract_token)"
  [[ -n "$token" ]] || fail "cannot extract token for nacos dynamic test"
  code="$(grpc_ping_http_code "$token")"
  [[ "$code" != "200" ]] || fail "expected non-200 after bad secret (nacos), got 200"

  echo "[STEP] nacos config-change demo: restore secret + restart, request should recover"
  (
    cd "$ROOT_DIR"
    CONFIG_FILE="$CONFIG_TEMPLATE" "$NACOS_PUBLISH"
  )
  stop_gateway "$NACOS_PID_FILE"
  start_gateway_with_bootstrap "$NACOS_BOOTSTRAP" "$NACOS_LOG_FILE" "$NACOS_PID_FILE"
  token="$(extract_token)"
  [[ -n "$token" ]] || fail "cannot extract token after nacos secret restore"
  code="$(grpc_ping_http_code "$token")"
  [[ "$code" == "200" ]] || fail "expected 200 after secret restore (nacos), got $code"
}

echo "[STEP] make helper scripts executable"
chmod +x "$ETCD_PUBLISH" "$NACOS_PUBLISH"

echo "[STEP] ensure protoset exists"
"$ROOT_DIR/tools/smoke/spec9/generate_protoset.sh" >/dev/null

cleanup_existing_gateway_ports

echo "[STEP] check backend dependencies"
check_deps

echo "[STEP] publish config to etcd"
(
  cd "$ROOT_DIR"
  "$ETCD_PUBLISH"
)

ETCD_LOG_FILE="$TMP_DIR/gateway-etcd.log"
echo "[STEP] start gateway with etcd config center"
start_gateway_with_bootstrap "$ETCD_BOOTSTRAP" "$ETCD_LOG_FILE" "$ETCD_PID_FILE"
echo "[STEP] verify gateway request flow (etcd mode)"
check_gateway_core
verify_dynamic_secret_reload_etcd
stop_gateway "$ETCD_PID_FILE"

echo "[STEP] publish config to nacos"
(
  cd "$ROOT_DIR"
  "$NACOS_PUBLISH"
)

NACOS_LOG_FILE="$TMP_DIR/gateway-nacos.log"
echo "[STEP] start gateway with nacos config center"
start_gateway_with_bootstrap "$NACOS_BOOTSTRAP" "$NACOS_LOG_FILE" "$NACOS_PID_FILE"
echo "[STEP] verify gateway request flow (nacos mode)"
check_gateway_core
verify_dynamic_secret_reload_nacos
stop_gateway "$NACOS_PID_FILE"

echo "[PASS] spec10 smoke passed (etcd + nacos)"
