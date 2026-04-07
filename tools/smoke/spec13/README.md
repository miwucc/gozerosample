# spec13 手动冒烟（dev / Docker）

## 1. 目标

验证在 OrbStack Docker 环境下，核心 go-zero 服务能完成以下链路：

1. gateway 可用
2. usercenter 注册/登录/refresh token
3. JWT 保护接口可访问
4. ordercenter 下单与查询可访问
5. usercenter -> rpc(ordercenter) 跨服务链路可访问

## 2. 前置条件

1. OrbStack Docker 已启动
2. 端口未冲突：`3306`、`6379`、`2379`、`8080`、`8888`、`8889`、`8890`
3. 你已在仓库根目录：`/Users/miwucc/GolandProjects/gozerosample`
4. 外部中间件已单独启动：
   `mysql(3306)`、`redis(6379)`、`etcd(2379)`

## 3. 启动部署

如果你网络拉取 `golang:*` 镜像不稳定，建议先走“本地编译 + local Dockerfile”：

```bash
mkdir -p .dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o .dist/usercenter-api ./api/usercenter
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o .dist/ordercenter-api ./api/ordercenter
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o .dist/ordercenter-rpc ./rpc/ordercenter
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o .dist/main-gateway ./gateway/maingateway

docker build -f api/usercenter/Dockerfile.local -t gozerosample/usercenter-api:dev .
docker build -f api/ordercenter/Dockerfile.local -t gozerosample/ordercenter-api:dev .
docker build -f rpc/ordercenter/Dockerfile.local -t gozerosample/ordercenter-rpc:dev .
docker build -f gateway/maingateway/Dockerfile.local -t gozerosample/main-gateway:dev .
```

然后再执行 compose 启动（不带 `--build`）：

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml up -d
```

如果你的网络正常，也可以直接：

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml up -d --build
```

查看服务状态：

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml ps
```

预期：能看到 4 个业务服务处于 `Up` 状态。
说明：当前运行镜像使用 distroless，不在容器内执行 healthcheck 命令，健康状态以第 4 节 `curl /healthz` 为准。

## 4. 健康检查确认

```bash
curl -i http://127.0.0.1:9092/healthz
curl -i http://127.0.0.1:9091/healthz
curl -i http://127.0.0.1:6470/healthz
curl -i http://127.0.0.1:9095/healthz
```

预期：4 个请求都返回 `HTTP/1.1 200`。

## 5. 执行 HTTP 手动冒烟

打开文件：

[spec13-smoke.http](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec13/spec13-smoke.http)

按顺序执行 `1 -> 8`。

重点看这几个断言：

1. 注册成功（返回 `id`）
2. 登录成功（返回 `token` 和 `refreshToken`）
3. refresh 成功（返回新的 access token）
4. 查询用户成功（JWT 生效）
5. 创建订单成功（返回 `order.id`）
6. 查询用户订单成功（跨服务调用正常）

## 6. 如何观察是否达到预期

### 6.1 看容器数量与状态

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml ps
```

你应看到：

1. `ordercenter-rpc-dev`
2. `ordercenter-api-dev`
3. `usercenter-api-dev`
4. `main-gateway-dev`

### 6.2 看关键服务日志

```bash
docker logs -f main-gateway-dev
docker logs -f usercenter-api-dev
docker logs -f ordercenter-api-dev
docker logs -f ordercenter-rpc-dev
```

预期：

1. 不应持续出现连接拒绝/认证失败
2. 在你执行 HTTP 请求时能看到对应访问日志

### 6.3 看 etcd 注册

```bash
etcdctl --endpoints=127.0.0.1:2379 get ordercenter.rpc --prefix --keys-only
```

预期：能看到 `ordercenter.rpc/...` 的 key，说明 RPC 已注册。

## 7. 结束与清理

停止容器：

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml down
```

## 8. 注意事项

1. 本章只提供 `dev` 手动冒烟，不提供自动冒烟脚本。
2. `test` 环境只在 docs 里讲 Jenkins 理论链路，不做本地实操。
3. `spec13` 的 compose 不负责中间件生命周期，中间件请独立维护。
