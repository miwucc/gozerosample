#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/../../.." && pwd)"

KEY="${ETCD_CONFIG_KEY:-/gozerosample/config/gateway/maingateway/local}"
ENDPOINTS="${ETCD_ENDPOINTS:-127.0.0.1:2379}"
CONFIG_FILE="${CONFIG_FILE:-$ROOT_DIR/tools/smoke/spec10/gateway-config.yaml}"

if [[ ! -f "$CONFIG_FILE" ]]; then
  echo "[FAIL] config file not found: $CONFIG_FILE" >&2
  exit 1
fi

echo "[STEP] publish gateway config to etcd"
etcdctl --endpoints="$ENDPOINTS" put "$KEY" "$(cat "$CONFIG_FILE")" >/dev/null

echo "[PASS] etcd config published"
echo "       endpoints: $ENDPOINTS"
echo "       key: $KEY"
