#!/usr/bin/env bash
#该脚本是一个过载保护（Shedding）探测工具，用于对指定的 API 接口进行压力测试，以验证系统的限流或过载保护机制是否生效。
#主要功能如下：
#发起压测：向 USER_API_BASE 指定的接口发送请求，支持自定义总请求数 (TOTAL)、并发数 (CONCURRENCY) 和服务端休眠时间 (SLEEP_MS)。
#自动选择工具：优先使用 hey 进行专业压测；若未安装，则退化使用 xargs + curl 进行简易并发请求。
#结果分析：统计并输出 HTTP 状态码分布。特别指出若出现 503 或 429 状态码，通常意味着成功触发了系统的过载保护或限流策略。
set -euo pipefail

USER_API_BASE="${USER_API_BASE:-http://127.0.0.1:8889}"
ACCESS_TOKEN="${ACCESS_TOKEN:-}"
TOTAL="${TOTAL:-200}"
CONCURRENCY="${CONCURRENCY:-40}"
SLEEP_MS="${SLEEP_MS:-400}"

url="$USER_API_BASE/tools/spec5/load/work?sleepMs=$SLEEP_MS"
tmpdir="$(mktemp -d /tmp/spec5-shedding.XXXXXX)"
trap 'rm -rf "$tmpdir"' EXIT

echo "[INFO] target: $url"
echo "[INFO] total=$TOTAL concurrency=$CONCURRENCY"

if command -v hey >/dev/null 2>&1; then
  if [[ -n "$ACCESS_TOKEN" ]]; then
    hey -n "$TOTAL" -c "$CONCURRENCY" \
      -H "Authorization: Bearer $ACCESS_TOKEN" \
      "$url"
  else
    hey -n "$TOTAL" -c "$CONCURRENCY" "$url"
  fi
  exit 0
fi

echo "[WARN] hey 未安装，使用 shell 并发 + curl 退化压测"
: > "$tmpdir/codes.txt"
: > "$tmpdir/done.txt"

run_one() {
  local idx="$1"
  local out="$tmpdir/$idx.json"
  local code
  if [[ -n "$ACCESS_TOKEN" ]]; then
    code="$(curl -s -o "$out" -w "%{http_code}" \
      -H "Authorization: Bearer $ACCESS_TOKEN" \
      "$url" || true)"
  else
    code="$(curl -s -o "$out" -w "%{http_code}" "$url" || true)"
  fi
  if [[ -z "$code" ]]; then
    code="000"
  fi
  echo "$code" >> "$tmpdir/codes.txt"
  echo 1 >> "$tmpdir/done.txt"
}

show_progress() {
  local total="$1"
  while true; do
    local done
    done="$(wc -l < "$tmpdir/done.txt" | tr -d ' ')"
    if [[ -z "$done" ]]; then
      done=0
    fi
    if [[ "$done" -gt "$total" ]]; then
      done="$total"
    fi
    local percent=$((done * 100 / total))
    printf "\r[PROGRESS] %d/%d (%d%%)" "$done" "$total" "$percent"
    if [[ "$done" -ge "$total" ]]; then
      echo ""
      break
    fi
    sleep 0.1
  done
}

show_progress "$TOTAL" &
progress_pid=$!

for i in $(seq "$TOTAL"); do
  run_one "$i" &
  while [[ "$(jobs -pr | wc -l | tr -d ' ')" -ge "$CONCURRENCY" ]]; do
    sleep 0.01
  done
done
wait
wait "$progress_pid" 2>/dev/null || true

echo "[INFO] status summary"
sort "$tmpdir/codes.txt" | uniq -c | sort -nr

count_code() {
  local code="$1"
  awk -v c="$code" '$1==c{n++} END{print n+0}' "$tmpdir/codes.txt"
}

count_429="$(count_code 429)"
count_503="$(count_code 503)"

if [[ "$count_429" -gt 0 || "$count_503" -gt 0 ]]; then
  echo "[RESULT] 已触发保护：429=$count_429, 503=$count_503"
  echo "[RESULT] 说明：出现 429/503 代表限流或过载保护已经生效。"
else
  echo "[RESULT] 未观测到 429/503，当前压测未触发明显保护。"
  echo "[HINT] 可尝试调大并发或负载：CONCURRENCY=100 TOTAL=1000 SLEEP_MS=800"
fi
