# spec5 手动冒烟说明（阶段1~7）

## 1. 前置启动

确保以下进程已启动：

1. `etcd`（`127.0.0.1:2379`）
2. `rpc/ordercenter` 实例1（`8080`，配置：`rpc/ordercenter/etc/ordercenter-rpc.yaml`）
3. `rpc/ordercenter` 实例2（`8081`，配置：`rpc/ordercenter/etc/ordercenter-rpc-2.yaml`）
4. `api/usercenter`（`8889`，配置：`api/usercenter/etc/usercenter-api.yaml`）

## 2. 一键自动冒烟

```bash
./scripts/smoke_spec5.sh
```

如果你本次只启动了一个 RPC 实例，可临时关闭双实例强校验：

```bash
REQUIRE_TWO_RPC=0 ./scripts/smoke_spec5.sh
```

## 3. GoLand HTTP Client 手动冒烟

打开并按顺序执行：

`tools/smoke/spec5/spec5-smoke.http`

覆盖：

1. 阶段1：服务发现 + API -> RPC 主链路
2. 阶段2：负载均衡观测（`lb/instances`）
3. 阶段3：RPC 超时与 HTTP 超时演示
4. 阶段4：熔断观测与 API fallback
5. 阶段5：Redis 限流触发（Token + Period）
6. 阶段6：降载演示入口 + gRPC 直连验证

## 4. 可选：降载压测探针

```bash
USER_API_BASE=http://127.0.0.1:8889 \
CONCURRENCY=100 \
TOTAL=1000 \
SLEEP_MS=2000 \
./shedding_probe.sh
```

如果后续你把 `/tools/spec5/load/work` 改成 JWT 保护接口，再传：

```bash
ACCESS_TOKEN=<你的token> USER_API_BASE=http://127.0.0.1:8889 \
./tools/smoke/spec5/shedding_probe.sh
```

说明：

1. 本地机器资源较高时，未必每次都能稳定触发 shedding。
2. 建议把并发调高（脚本变量 `CONCURRENCY`）或在容器里限制 CPU 后再测。
