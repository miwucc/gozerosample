#!/usr/bin/env bash
set -euo pipefail

# 查看本项目 etcd 里的关键注册信息：
# 1) 微服务注册（默认前缀：ordercenter.rpc）
# 2) 雪花 workerId 抢占（默认前缀：/gozerosample/idgen/snowflake/workers）
#
# 用法：
#   ./tools/smoke/spec3/inspect_etcd.sh
#   ETCD_ENDPOINTS=127.0.0.1:2379 ./tools/smoke/spec3/inspect_etcd.sh
#   SERVICE_PREFIX=ordercenter.rpc SNOWFLAKE_PREFIX=/gozerosample/idgen/snowflake/workers ./tools/smoke/spec3/inspect_etcd.sh

ETCD_ENDPOINTS="${ETCD_ENDPOINTS:-127.0.0.1:2379}"
SERVICE_PREFIX="${SERVICE_PREFIX:-ordercenter.rpc}"
SNOWFLAKE_PREFIX="${SNOWFLAKE_PREFIX:-/gozerosample/idgen/snowflake/workers}"

if ! command -v etcdctl >/dev/null 2>&1; then
  echo "[FAIL] 未找到 etcdctl，请先安装 etcdctl" >&2
  exit 1
fi

echo "== ETCDCTL VERSION =="
etcdctl version || true
echo

echo "== ETCD ENDPOINT HEALTH =="
etcdctl --endpoints="${ETCD_ENDPOINTS}" endpoint health || {
  echo "[FAIL] etcd 不可达：${ETCD_ENDPOINTS}" >&2
  exit 1
}
echo

print_prefix() {
  local prefix="$1"
  echo "== PREFIX: ${prefix} (keys only) =="
  etcdctl --endpoints="${ETCD_ENDPOINTS}" get "${prefix}" --prefix --keys-only || true
  echo

  echo "== PREFIX: ${prefix} (key/value) =="
  etcdctl --endpoints="${ETCD_ENDPOINTS}" get "${prefix}" --prefix || true
  echo

  local keys
  keys="$(etcdctl --endpoints="${ETCD_ENDPOINTS}" get "${prefix}" --prefix --keys-only 2>/dev/null | sed '/^$/d' || true)"
  if [[ -z "${keys}" ]]; then
    echo "== PREFIX: ${prefix} (lease ttl) =="
    echo "(no keys)"
    echo
    return
  fi

  echo "== PREFIX: ${prefix} (lease ttl by key) =="
  while IFS= read -r key; do
    [[ -z "${key}" ]] && continue
    lease_fields="$(etcdctl --endpoints="${ETCD_ENDPOINTS}" get "${key}" -w fields 2>/dev/null || true)"
    lease_id="$(printf '%s\n' "${lease_fields}" | awk -F': *' 'BEGIN{IGNORECASE=1} $1 ~ /lease/ {gsub(/[[:space:]]/, "", $2); print $2; exit}' || true)"

    # 某些 etcdctl 版本 fields 输出不稳定，回退到 json 解析 lease 字段。
    if [[ -z "${lease_id}" ]]; then
      lease_json="$(etcdctl --endpoints="${ETCD_ENDPOINTS}" get "${key}" -w json 2>/dev/null || true)"
      lease_id="$(printf '%s' "${lease_json}" | sed -nE 's/.*"lease"[[:space:]]*:[[:space:]]*([0-9]+).*/\1/p' | head -n1 || true)"
    fi

    if [[ -z "${lease_id}" || "${lease_id}" == "0" ]]; then
      echo "-- key: ${key}"
      echo "   lease: none"
      continue
    fi

    # etcdctl lease timetolive 期望十六进制 lease id（例如 694d9f5f5db6f8fd，不带 0x）。
    # get 输出常见是十进制，这里统一转换。
    lease_hex="${lease_id}"
    if [[ "${lease_hex}" =~ ^0x[0-9a-fA-F]+$ ]]; then
      lease_hex="${lease_hex#0x}"
    elif [[ "${lease_hex}" =~ ^[0-9]+$ ]]; then
      # 使用 bash 算术转 64 位十进制 -> 十六进制。
      lease_hex="$(printf '%x' "${lease_hex}")"
    elif [[ ! "${lease_hex}" =~ ^[0-9a-fA-F]+$ ]]; then
      echo "-- key: ${key}"
      echo "   lease: ${lease_id} (unrecognized format)"
      continue
    fi

    echo "-- key: ${key}"
    echo "   lease: ${lease_id} (hex: ${lease_hex})"
    etcdctl --endpoints="${ETCD_ENDPOINTS}" lease timetolive "${lease_hex}" --keys || true
  done <<< "${keys}"
  echo
}

print_prefix "${SERVICE_PREFIX}"
print_prefix "${SNOWFLAKE_PREFIX}"

#打印当前活跃租约
echo "== ACTIVE LEASES =="
etcdctl --endpoints="${ETCD_ENDPOINTS}" lease list || true
echo

echo "[DONE] etcd 查看完成"
