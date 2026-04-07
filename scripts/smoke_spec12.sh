#!/usr/bin/env bash
set -euo pipefail

# spec12 自动冒烟脚本（K8s CronJob 教学版）
# 覆盖场景：
# 1) 构建 spec12 job 镜像
# 2) 执行一次 Job 并检查日志
# 3) 部署 CronJob 并用 "create job --from=cronjob" 触发一次模板执行
# 4) 部署 4 个分片 CronJob 示例并检查数量

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
NS="${NS:-spec12}"
IMAGE_TAG="${IMAGE_TAG:-spec12-job:dev}"

fail() {
  echo "[FAIL] $*" >&2
  exit 1
}

require_cmd() {
  local cmd="$1"
  command -v "$cmd" >/dev/null 2>&1 || fail "missing command: $cmd"
}

wait_job_complete() {
  local job_name="$1"
  local timeout="${2:-180s}"
  kubectl -n "$NS" wait --for=condition=complete --timeout="$timeout" "job/$job_name" >/dev/null
}

get_job_pod() {
  local job_name="$1"
  kubectl -n "$NS" get pod -l "job-name=$job_name" -o jsonpath='{.items[0].metadata.name}'
}

echo "[STEP] check dependencies"
require_cmd kubectl
require_cmd docker

kubectl cluster-info >/dev/null 2>&1 || fail "kubectl cluster not reachable, please start OrbStack k8s first"

echo "[STEP] build local linux binary for image packaging"
(
  cd "$ROOT_DIR"
  mkdir -p .dist
  env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache-spec12 \
    go build -o .dist/spec12-job ./job/spec12
)

echo "[STEP] build spec12 image: $IMAGE_TAG"
(
  cd "$ROOT_DIR"
  docker build -f job/spec12/Dockerfile -t "$IMAGE_TAG" .
)

echo "[STEP] apply namespace"
kubectl apply -f "$ROOT_DIR/tools/k8s/spec12/namespace.yaml" >/dev/null

echo "[STEP] run one-shot job"
kubectl -n "$NS" delete job spec12-print-once --ignore-not-found >/dev/null
kubectl apply -f "$ROOT_DIR/tools/k8s/spec12/job-once.yaml" >/dev/null
wait_job_complete "spec12-print-once" "180s" || fail "spec12-print-once did not complete in time"
one_pod="$(get_job_pod spec12-print-once)"
one_log="$(kubectl -n "$NS" logs "$one_pod")"
echo "$one_log" | grep -q "spec12 job done" || fail "one-shot job log missing completion marker"
echo "$one_log" | grep -q "shard=0/4" || fail "one-shot job log missing shard marker"
echo "[OK] one-shot job passed"

echo "[STEP] apply dev cronjob and trigger one run from template"
kubectl -n "$NS" delete cronjob spec12-print-dev --ignore-not-found >/dev/null
kubectl apply -f "$ROOT_DIR/tools/k8s/spec12/cronjob-dev.yaml" >/dev/null

manual_job="spec12-print-dev-manual-$(date +%s)"
kubectl -n "$NS" create job --from=cronjob/spec12-print-dev "$manual_job" >/dev/null
wait_job_complete "$manual_job" "180s" || fail "manual cronjob template run did not complete"
manual_pod="$(get_job_pod "$manual_job")"
manual_log="$(kubectl -n "$NS" logs "$manual_pod")"
echo "$manual_log" | grep -q "spec12 job done" || fail "cron template job log missing completion marker"
echo "$manual_log" | grep -q "spec12-cron-dev" || fail "cron template job log missing job name"
echo "[OK] cronjob template run passed"

echo "[STEP] apply shard cronjob examples"
kubectl apply -f "$ROOT_DIR/tools/k8s/spec12/cronjob-shard-0.yaml" >/dev/null
kubectl apply -f "$ROOT_DIR/tools/k8s/spec12/cronjob-shard-1.yaml" >/dev/null
kubectl apply -f "$ROOT_DIR/tools/k8s/spec12/cronjob-shard-2.yaml" >/dev/null
kubectl apply -f "$ROOT_DIR/tools/k8s/spec12/cronjob-shard-3.yaml" >/dev/null

cron_count="$(kubectl -n "$NS" get cronjob -l app=spec12-job --no-headers | wc -l | tr -d ' ')"
[[ "$cron_count" -ge 5 ]] || fail "expected at least 5 cronjobs with label app=spec12-job, got $cron_count"
echo "[OK] shard cronjobs applied, count=$cron_count"

echo "[PASS] spec12 smoke passed"
echo "[INFO] namespace: $NS"
echo "[INFO] one-shot pod: $one_pod"
echo "[INFO] manual cron pod: $manual_pod"
