# spec14 手动冒烟（本地 OrbStack K8s）

## 1. 目标

验证 API/RPC/Gateway 在 K8s 中已完成一次可用发布，而不是只看到资源创建成功。

本手动冒烟覆盖：

1. K8s 资源状态检查
2. 网关入口联通
3. 注册/登录/refresh
4. JWT 受保护接口
5. usercenter -> rpc(ordercenter) 链路

## 2. 前置条件

1. OrbStack 的 K8s 已启动
2. 本地已有镜像：
   - `gozerosample/ordercenter-rpc:dev`
   - `gozerosample/ordercenter-api:dev`
   - `gozerosample/usercenter-api:dev`
   - `gozerosample/main-gateway:dev`
3. 宿主机中间件可访问：
   - MySQL `127.0.0.1:3306`
   - Redis `127.0.0.1:6379`
   - Etcd `127.0.0.1:2379`

## 3. 发布步骤

### 3.1 检查集群

```bash
kubectl cluster-info
kubectl get nodes
```

### 3.2 发布资源

```bash
kubectl apply -k tools/k8s/spec14
```

说明：`-k` 表示按 `tools/k8s/spec14/kustomization.yaml` 组装并批量发布这一整套资源。

可选验证（确认 rpc 已注册到 etcd）：

```bash
etcdctl --endpoints=127.0.0.1:2379 get ordercenter.rpc --prefix --keys-only
```

### 3.3 等待就绪

```bash
kubectl -n spec14 rollout status deploy/ordercenter-rpc --timeout=180s
kubectl -n spec14 rollout status deploy/ordercenter-api --timeout=180s
kubectl -n spec14 rollout status deploy/usercenter-api --timeout=180s
kubectl -n spec14 rollout status deploy/main-gateway --timeout=180s
```

### 3.4 查看状态

```bash
kubectl -n spec14 get deploy
kubectl -n spec14 get pods -o wide
kubectl -n spec14 get svc
```

预期：

1. 4 个 Deployment 都 `AVAILABLE`
2. `ordercenter-rpc` 有 2 个 Pod（本章示例副本数）
3. 其余服务各 1 个 Pod

## 4. 端口转发

另开一个终端执行：

```bash
kubectl -n spec14 port-forward svc/main-gateway-svc 8890:8890
```

保持此终端运行。

## 5. 执行 HTTP 手动冒烟

打开：

[spec14-smoke.http](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec14/spec14-smoke.http)

按顺序执行 1 到 7。

验收点：

1. 注册成功并返回 `id`
2. 登录返回 `token + refreshToken`
3. refresh 返回新 access token
4. 查询用户返回 200
5. 创建订单返回 200
6. 查询订单返回 200
7. 查询用户订单返回 200（跨服务链路通过）

## 6. 出问题先看哪里

```bash
kubectl -n spec14 get events --sort-by=.lastTimestamp | tail -n 30
kubectl -n spec14 logs deploy/ordercenter-rpc --tail=200
kubectl -n spec14 logs deploy/ordercenter-api --tail=200
kubectl -n spec14 logs deploy/usercenter-api --tail=200
kubectl -n spec14 logs deploy/main-gateway --tail=200
```

## 7. 清理

```bash
kubectl delete -k tools/k8s/spec14
```

如果 namespace 还在：

```bash
kubectl delete ns spec14
```
