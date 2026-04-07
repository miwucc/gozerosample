# spec9 smoke

## 启动顺序

1. 启动 `usercenter-api`
2. 启动 `ordercenter-api`
3. 启动 `ordercenter-rpc`
4. 启动 `gateway/maingateway`

## 自动冒烟

```bash
./tools/smoke/spec9/generate_protoset.sh
./scripts/smoke_spec9.sh
```

## 网关配置切换（多环境 YAML）

根据运行环境选择对应配置文件：

```bash
# 本地
go run gateway/maingateway/gateway.go -f gateway/maingateway/etc/main-gateway.local.yaml

# Docker
go run gateway/maingateway/gateway.go -f gateway/maingateway/etc/main-gateway.docker.yaml

# Kubernetes
go run gateway/maingateway/gateway.go -f gateway/maingateway/etc/main-gateway.k8s.yaml

# 生产
go run gateway/maingateway/gateway.go -f gateway/maingateway/etc/main-gateway.prod.yaml
```

## 手动冒烟

使用 GoLand 打开：

- `tools/smoke/spec9/spec9-smoke.http`

## 统一入口约定

当前所有请求都走同一个 gateway：

1. HTTP API：`/api/usercenter/...`
2. HTTP API：`/api/ordercenter/...`
3. gRPC 代理：`/api/rpc/ordercenter/...`
4. gRPC ProtoSets 示例：`/api/rpc-protoset/ordercenter/...`
