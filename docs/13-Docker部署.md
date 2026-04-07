# 13. Docker 部署

## 1. 本章学习目标

这一章解决的问题是：把已经完成开发的 go-zero 服务，放到 Docker 里运行，并形成可迁移到公司测试环境的发布思路。

本章按三种环境来理解：

1. `dev`：你本机开发，使用 OrbStack 的 Docker 做容器联调
2. `docker`：本机完整容器化运行（本章重点实操）
3. `test`：公司内网服务器 + Jenkins（本章只讲理论链路，不做冒烟）

## 2. 本章实际落地了什么

### 2.1 新增 Dockerfile（4 个核心服务）

1. [api/usercenter/Dockerfile](/Users/miwucc/GolandProjects/gozerosample/api/usercenter/Dockerfile)
2. [api/ordercenter/Dockerfile](/Users/miwucc/GolandProjects/gozerosample/api/ordercenter/Dockerfile)
3. [rpc/ordercenter/Dockerfile](/Users/miwucc/GolandProjects/gozerosample/rpc/ordercenter/Dockerfile)
4. [gateway/maingateway/Dockerfile](/Users/miwucc/GolandProjects/gozerosample/gateway/maingateway/Dockerfile)

设计要点：

1. 都是多阶段构建：`golang builder` + `distroless runner`
2. 运行镜像只保留二进制和配置文件，体积更小、攻击面更低
3. 每个服务镜像都暴露业务端口和健康检查端口

### 2.2 新增 Docker 专用配置

1. [api/usercenter/etc/usercenter-api-docker.yaml](/Users/miwucc/GolandProjects/gozerosample/api/usercenter/etc/usercenter-api-docker.yaml)
2. [api/ordercenter/etc/ordercenter-api-docker.yaml](/Users/miwucc/GolandProjects/gozerosample/api/ordercenter/etc/ordercenter-api-docker.yaml)
3. [rpc/ordercenter/etc/ordercenter-rpc-docker.yaml](/Users/miwucc/GolandProjects/gozerosample/rpc/ordercenter/etc/ordercenter-rpc-docker.yaml)
4. [gateway/maingateway/etc/main-gateway.docker.yaml](/Users/miwucc/GolandProjects/gozerosample/gateway/maingateway/etc/main-gateway.docker.yaml)

和本地直跑配置的核心差异：

1. `localhost` 改为容器内服务名，例如 `mysql:3306`、`redis:6379`、`etcd:2379`
2. 日志目录改为容器内路径 `/app/logs/...`
3. 为 API/RPC/Gateway 打开 `DevServer` 健康检查端口
4. `ordercenter-api` 的 `Spec11.Enabled` 在 Docker 联调里默认设为 `false`，避免本章强依赖 Kafka/Beanstalkd

### 2.3 新增 Compose 编排文件

1. [deploy/docker/compose/docker-compose.dev.yml](/Users/miwucc/GolandProjects/gozerosample/deploy/docker/compose/docker-compose.dev.yml)
2. [deploy/docker/compose/docker-compose.test-example.yml](/Users/miwucc/GolandProjects/gozerosample/deploy/docker/compose/docker-compose.test-example.yml)
3. [deploy/docker/env/dev.env.example](/Users/miwucc/GolandProjects/gozerosample/deploy/docker/env/dev.env.example)
4. [deploy/docker/env/test.env.example](/Users/miwucc/GolandProjects/gozerosample/deploy/docker/env/test.env.example)

`docker-compose.dev.yml` 包含：

1. 业务服务：`usercenter-api`、`ordercenter-rpc`、`ordercenter-api`、`main-gateway`
2. 基础能力：`depends_on + volumes + restart`
3. 中间件不在本 compose 中启动，复用你外部已运行的 MySQL/Redis/Etcd

说明：由于本章运行镜像使用 distroless，容器内没有 shell/wget，compose 不做容器内 healthcheck。
服务健康判断统一走宿主机侧 `curl /healthz`。

## 3. 为什么这样组织目录

当前目录是按“服务就近 + 部署聚合”做的：

1. Dockerfile 就近放在服务目录，便于维护
2. Compose 放在 `deploy/docker/compose`，避免散在根目录
3. 环境变量模板放在 `deploy/docker/env`
4. 手动冒烟材料放在 `tools/smoke/spec13`

这样做的好处是：后续不管你接 Jenkins，还是切 K8s，都可以复用这套结构。

## 4. 镜像方案选择：为什么本章优先用 distroless

你提到的点非常关键，本章必须解释“为什么这么选”，而不是只给命令。

常见运行镜像方案：

| 方案 | 体积 | 调试便利性 | 安全面 | 适用阶段 |
| --- | --- | --- | --- | --- |
| `alpine` | 小 | 中（可进容器、可装工具） | 中高 | 本地联调、教学、测试环境 |
| `distroless` | 更小 | 低（几乎无 shell） | 高 | 生产环境优先 |
| `scratch` | 最小 | 很低（无 shell/证书需自己处理） | 高 | 极致精简场景 |
| `debian/ubuntu-slim` | 中等 | 高 | 中 | 依赖系统工具较多的服务 |

本章选择 `distroless` 的原因：

1. 你当前环境拉取 `alpine` 镜像不稳定，先保证可构建可部署
2. distroless 运行镜像更小、更偏生产安全基线
3. 本章业务服务不依赖容器内 shell，符合 distroless 使用前提
4. 如果后续需要在容器内临时排障，再切回 `alpine` 也很容易

## 5. 两种构建方式（都支持）

### 5.1 方式 A：容器内构建（默认）

特点：简单，一条命令就能构建并启动；缺点是依赖拉取 `golang` builder 镜像。

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml up -d --build
```

### 5.2 方式 B：先本地 go build，再打运行镜像（推荐你当前网络场景）

当你遇到 `golang:*` 镜像拉取慢、TLS timeout 时，推荐改用这条链路。

先本地编译：

```bash
mkdir -p .dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o .dist/usercenter-api ./api/usercenter
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o .dist/ordercenter-api ./api/ordercenter
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o .dist/ordercenter-rpc ./rpc/ordercenter
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o .dist/main-gateway ./gateway/maingateway
```

再用 `Dockerfile.local` 打运行镜像（只依赖 `distroless`）：

```bash
docker build -f api/usercenter/Dockerfile.local -t gozerosample/usercenter-api:dev .
docker build -f api/ordercenter/Dockerfile.local -t gozerosample/ordercenter-api:dev .
docker build -f rpc/ordercenter/Dockerfile.local -t gozerosample/ordercenter-rpc:dev .
docker build -f gateway/maingateway/Dockerfile.local -t gozerosample/main-gateway:dev .
```

最后启动（不再 build）：

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml up -d
```

新增的本地构建镜像文件：

1. [api/usercenter/Dockerfile.local](/Users/miwucc/GolandProjects/gozerosample/api/usercenter/Dockerfile.local)
2. [api/ordercenter/Dockerfile.local](/Users/miwucc/GolandProjects/gozerosample/api/ordercenter/Dockerfile.local)
3. [rpc/ordercenter/Dockerfile.local](/Users/miwucc/GolandProjects/gozerosample/rpc/ordercenter/Dockerfile.local)
4. [gateway/maingateway/Dockerfile.local](/Users/miwucc/GolandProjects/gozerosample/gateway/maingateway/Dockerfile.local)

## 6. dev 环境手动部署流程（本章实操）

### 6.1 先确认外部中间件

本章 dev 编排不会启动中间件。请先确认你外部已启动：

1. MySQL：`127.0.0.1:3306`
2. Redis：`127.0.0.1:6379`
3. Etcd：`127.0.0.1:2379`

容器内通过 `host.docker.internal` 访问上述端口。

### 6.2 启动业务服务容器

在仓库根目录执行：

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml up -d --build
```

查看服务状态：

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml ps
```

你应该能看到 4 个服务：

1. `ordercenter-rpc`
2. `ordercenter-api`
3. `usercenter-api`
4. `main-gateway`

### 6.3 查看健康检查

```bash
curl -i http://127.0.0.1:9092/healthz
curl -i http://127.0.0.1:9091/healthz
curl -i http://127.0.0.1:6470/healthz
curl -i http://127.0.0.1:9095/healthz
```

预期：返回 `200`，说明 API/RPC/Gateway 都活着。

### 6.4 关闭服务

```bash
docker compose -f deploy/docker/compose/docker-compose.dev.yml down
```

## 7. 手动冒烟测试入口

本章只做手动冒烟，不做自动冒烟脚本。

手动冒烟文件：

1. [tools/smoke/spec13/README.md](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec13/README.md)
2. [tools/smoke/spec13/spec13-smoke.http](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec13/spec13-smoke.http)

建议顺序：

1. 先跑 `README` 里的环境检查
2. 再按 `.http` 顺序执行：注册 -> 登录 -> 刷新 token -> 受保护接口 -> 下单查询

## 8. test 环境（Jenkins）理论链路

这一部分本章只讲思路，不要求你本地实操。

推荐链路：

1. Jenkins 拉取代码
2. 执行基础校验（例如 `go test` 或静态检查）
3. 构建 4 个服务镜像
4. 用 `git sha / build number` 打 tag（不要用 `latest`）
5. 推送到公司镜像仓库
6. 在 test 服务器执行 `docker compose pull`
7. 在 test 服务器执行 `docker compose up -d`
8. 人工执行手动冒烟（HTTP Client）

推荐镜像 tag：

1. `gozerosample/usercenter-api:build-20260406-001`
2. `gozerosample/ordercenter-api:build-20260406-001`
3. `gozerosample/ordercenter-rpc:build-20260406-001`
4. `gozerosample/main-gateway:build-20260406-001`

## 9. 常见问题排查

1. 容器启动了但接口 502：
   先看 `main-gateway` 日志，再看对应 upstream 服务是否健康。
2. API 报数据库连接失败：
   检查 docker 配置里是否还写着 `localhost:3306`。
3. RPC 调用失败：
   检查 `etcd` 是否 healthy，且 `ordercenter-rpc` 是否注册到 `ordercenter.rpc`。
4. 日志看不到：
   检查 volume 挂载路径是否存在，以及配置文件里的 `Log.Path` 是否对应容器内路径。

## 10. 本章验收标准

1. 你能在 OrbStack 中一键拉起 4 个业务容器
2. 你能通过健康检查确认 API/RPC/Gateway 可用
3. 你能按手动冒烟文件完成“注册、登录、刷新 token、受保护接口、下单查询”
4. 你能讲清 Jenkins 在 test 环境中的作用和部署链路
