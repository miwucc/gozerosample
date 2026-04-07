#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/../../.." && pwd)"

NACOS_ENDPOINT="${NACOS_ENDPOINT:-http://127.0.0.1:8848}"
NACOS_USERNAME="${NACOS_USERNAME:-nacos}"
NACOS_PASSWORD="${NACOS_PASSWORD:-nacos}"
NACOS_NAMESPACE="${NACOS_NAMESPACE:-}"
NACOS_GROUP="${NACOS_GROUP:-DEFAULT_GROUP}"
NACOS_DATA_ID="${NACOS_DATA_ID:-gozerosample.gateway.maingateway.local.yaml}"
CONFIG_FILE="${CONFIG_FILE:-$ROOT_DIR/tools/smoke/spec10/gateway-config.yaml}"

if [[ ! -f "$CONFIG_FILE" ]]; then
  echo "[FAIL] config file not found: $CONFIG_FILE" >&2
  exit 1
fi

echo "[STEP] login nacos"
TOKEN="$(
  curl -fsS -X POST "$NACOS_ENDPOINT/nacos/v1/auth/users/login" \
    -d "username=$NACOS_USERNAME" \
    -d "password=$NACOS_PASSWORD" \
    | sed -n 's/.*"accessToken":"\([^"]*\)".*/\1/p'
)"

if [[ -z "$TOKEN" ]]; then
  echo "[FAIL] failed to get nacos access token" >&2
  exit 1
fi

echo "[STEP] publish gateway config to nacos"
curl -fsS -X POST "$NACOS_ENDPOINT/nacos/v1/cs/configs" \
  --data-urlencode "dataId=$NACOS_DATA_ID" \
  --data-urlencode "group=$NACOS_GROUP" \
  --data-urlencode "tenant=$NACOS_NAMESPACE" \
  --data-urlencode "content@${CONFIG_FILE}" \
  --data-urlencode "accessToken=$TOKEN" >/dev/null

echo "[PASS] nacos config published"
echo "       endpoint: $NACOS_ENDPOINT"
echo "       namespace: ${NACOS_NAMESPACE:-public}"
echo "       group: $NACOS_GROUP"
echo "       dataId: $NACOS_DATA_ID"
