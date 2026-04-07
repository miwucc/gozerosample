# spec8 手动冒烟说明

## 1. 先启动观测平台

```bash
docker compose -f tools/smoke/spec8/docker-compose.observability.yml up -d
```

## 2. 再启动业务服务

```bash
env GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache \
go run api/usercenter/usercenter.go -f api/usercenter/etc/usercenter-api-observe.yaml
```

```bash
env GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache \
go run rpc/ordercenter/ordercenter.go -f rpc/ordercenter/etc/ordercenter-rpc-observe.yaml
```

```bash
env GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache \
go run rpc/ordercenter/ordercenter.go -f rpc/ordercenter/etc/ordercenter-rpc-2-observe.yaml
```

## 3. GoLand HTTP Client 手动冒烟

打开：

`tools/smoke/spec8/spec8-smoke.http`

按顺序执行后，建议配合下面几个页面一起观察：

1. Prometheus: `http://127.0.0.1:9090`
2. Grafana: `http://127.0.0.1:3000`
3. Jaeger: `http://127.0.0.1:16686`
4. Pyroscope: `http://127.0.0.1:4040`

## 4. 自动化冒烟

```bash
./scripts/smoke_spec8.sh
```

## 5. 这次演示覆盖了什么

1. 健康检查
2. metrics 暴露
3. Prometheus / Grafana 基础可用性
4. usercenter-api -> ordercenter-rpc 链路 tracing
5. profiling 负载触发接口
