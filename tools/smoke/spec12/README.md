# spec12 Smoke（K8s CronJob + go-zero 独立 job）

## 1. 目录用途

本目录用于验证 spec12 的教学目标：

1. go-zero 独立 job 可以本地执行
2. K8s Job 可以执行一次
3. K8s CronJob 可以按模板触发执行
4. 4 分片 CronJob 配置可被正确部署

---

## 2. 从编译到发布（速查流程）

```text
源码(job/spec12)
   -> go build 生成 .dist/spec12-job
   -> docker build 生成 spec12-job:dev
   -> kubectl apply namespace/job/cronjob
   -> Job/CronJob 拉起 Pod
   -> 查看 Pod 日志验证结果
```

---

## 3. 镜像方案对比（速查）


| 方案          | 体积 | 调试便利性       | 安全面     | 适用场景               |
| ------------- | ---: | ---------------- | ---------- | ---------------------- |
| `scratch`     | 最小 | 最弱（无 shell） | 最小攻击面 | 本章默认方案、生产运行 |
| `alpine`      |   小 | 较好             | 较小攻击面 | 需要容器内简单诊断     |
| `debian-slim` |   中 | 好               | 中         | 依赖较多、需要系统工具 |

本章默认 `scratch`，所以要先执行：

```bash
mkdir -p .dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o .dist/spec12-job ./job/spec12
```

---

## 4. K8s yaml 是做什么的（小白版）

### 4.1 每个 yaml 的用途

1. [namespace.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/k8s/spec12/namespace.yaml)
   作用：创建 `spec12` 命名空间，隔离教学资源。
2. [job-once.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/k8s/spec12/job-once.yaml)
   作用：执行一次性 Job，先验证镜像、参数和日志是否正常。
3. [cronjob-dev.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/k8s/spec12/cronjob-dev.yaml)
   作用：开发调试用（每 2 分钟触发），方便快速观察定时效果。
4. [cronjob-prod-example.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/k8s/spec12/cronjob-prod-example.yaml)
   作用：生产配置模板（每 2 小时），默认 `suspend: true` 防误触发。
5. [cronjob-shard-0.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/k8s/spec12/cronjob-shard-0.yaml)
6. [cronjob-shard-1.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/k8s/spec12/cronjob-shard-1.yaml)
7. [cronjob-shard-2.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/k8s/spec12/cronjob-shard-2.yaml)
8. [cronjob-shard-3.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/k8s/spec12/cronjob-shard-3.yaml)
   作用：固定 4 分片示例，每份清单对应一个分片参数。

### 4.2 为什么 4 分片拆成 4 个 yaml

这是教学设计，主要为了清晰和易排障：

1. 每个分片参数一眼可见
2. 某一片出问题可单独停/改
3. 日志和资源名能直接对应分片

### 4.3 一个 yaml 能不能做 4 分片

可以，但不建议入门阶段使用。
入门阶段推荐先用“4 yaml = 4 分片”，先把 CronJob 和分片参数的关系看懂。

---

## 5. 前置条件

请先确认：

1. OrbStack Kubernetes 已启动
2. `kubectl` 可用
3. `docker` 可用

建议先跑：

```bash
kubectl cluster-info
kubectl get nodes
```

---

## 6. 自动冒烟

在仓库根目录执行：

```bash
chmod +x scripts/smoke_spec12.sh
./scripts/smoke_spec12.sh
```

默认覆盖：

1. 构建 Linux 静态二进制
2. 构建镜像 `spec12-job:dev`
3. 执行一次 `Job`
4. 触发一次 `CronJob` 模板执行
5. 部署 4 分片 CronJob 并检查数量

---

## 7. 手动冒烟步骤（含验收标准）

### 7.1 本地手动运行 job

先看命令帮助：

```bash
go run ./job/spec12 --help
```

执行示例：

```bash
go run ./job/spec12 -f job/spec12/etc/spec12-job.yaml print-demo --shard-total=4 --shard-index=1
```

验收标准：

1. 终端日志包含 `spec12 job start`
2. 终端日志包含 `spec12 processing shard task`
3. 终端日志包含 `spec12 job done`

### 7.2 构建镜像

在项目根目录执行：

```bash
mkdir -p .dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o .dist/spec12-job ./job/spec12
docker build -f job/spec12/Dockerfile -t spec12-job:dev .
docker images | grep spec12-job
```

验收标准：

1. `docker images` 中能看到 `spec12-job` 和 tag `dev`

### 7.3 执行一次性 Job 并验证

```bash
kubectl apply -f tools/k8s/spec12/namespace.yaml
kubectl apply -f tools/k8s/spec12/job-once.yaml
kubectl -n spec12 wait --for=condition=complete --timeout=180s job/spec12-print-once
kubectl -n spec12 get job spec12-print-once
kubectl -n spec12 get pod -l job-name=spec12-print-once
kubectl -n spec12 logs -l job-name=spec12-print-once --tail=200
```

验收标准：

1. `job/spec12-print-once` 状态为 `Complete`
2. 对应 Pod 状态为 `Completed`（1 个）
3. 日志包含 `spec12 job done`
4. 日志包含 `shard=0/4`

### 7.4 部署 CronJob 并手动触发一次模板执行

```bash
kubectl apply -f tools/k8s/spec12/cronjob-dev.yaml
kubectl -n spec12 get cronjob spec12-print-dev

MANUAL_JOB=spec12-print-dev-manual-$(date +%s)
kubectl -n spec12 create job --from=cronjob/spec12-print-dev "$MANUAL_JOB"
kubectl -n spec12 wait --for=condition=complete --timeout=180s job/"$MANUAL_JOB"
kubectl -n spec12 get job "$MANUAL_JOB"
kubectl -n spec12 get pod -l job-name="$MANUAL_JOB"
kubectl -n spec12 logs -l job-name="$MANUAL_JOB" --tail=200
```

验收标准：

1. `spec12-print-dev` CronJob 存在
2. 手动创建的 Job 状态为 `Complete`
3. 对应 Pod 状态为 `Completed`（1 个）
4. 日志包含 `spec12-cron-dev`

### 7.5 部署 4 分片 CronJob 并验证数量

```bash
kubectl apply -f tools/k8s/spec12/cronjob-shard-0.yaml
kubectl apply -f tools/k8s/spec12/cronjob-shard-1.yaml
kubectl apply -f tools/k8s/spec12/cronjob-shard-2.yaml
kubectl apply -f tools/k8s/spec12/cronjob-shard-3.yaml
kubectl -n spec12 get cronjob -l app=spec12-job
kubectl -n spec12 get cronjob -l app=spec12-job --no-headers | wc -l
```

验收标准：

1. `app=spec12-job` 的 CronJob 数量是 `5`  
   包含：`spec12-print-dev` + `spec12-print-shard-0/1/2/3`

---

## 8. 快速观察命令（看数量/状态）

```bash
kubectl -n spec12 get cronjob
kubectl -n spec12 get jobs
kubectl -n spec12 get pods -l app=spec12-job
kubectl -n spec12 get events --sort-by=.lastTimestamp | tail -n 20
```

说明：

1. `get jobs` 看任务是否 `Complete` / `Failed`
2. `get pods` 看 Pod 是否 `Completed` / `Error`
3. `get events` 看调度、拉镜像、启动失败等细节

---

## 9. 常用清理命令

```bash
kubectl -n spec12 delete job --all
kubectl -n spec12 delete cronjob --all
kubectl delete ns spec12
```
