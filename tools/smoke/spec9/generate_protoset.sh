#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/../../.." && pwd)"
OUT_DIR="$ROOT_DIR/gateway/maingateway/protosets"
OUT_FILE="$OUT_DIR/ordercenter.pb"

mkdir -p "$OUT_DIR"

protoc \
  --proto_path="$ROOT_DIR/rpc/ordercenter" \
  --descriptor_set_out="$OUT_FILE" \
  --include_imports \
  "$ROOT_DIR/rpc/ordercenter/ordercenter.proto"

echo "[OK] generated protoset: $OUT_FILE"
