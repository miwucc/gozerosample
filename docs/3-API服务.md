# 3-API 服务开发实战总结（Spec3）

本文是 Spec3 的可执行落地手册，按顺序执行即可完成：

1. `.api` 定义与代码生成
2. HTTP 服务端（Handler + Logic）
3. HTTP 客户端调用外部接口
4. JWT 认证（`usercenter` 签发，`ordercenter` 验签）
5. 文件上传
6. 冒烟测试（自动化脚本）

---

## 1. 本节目标与最终形态

Spec3 的目标是掌握 go-zero API 服务开发全链路。

本项目最终落地为两个 API 服务：

1. `usercenter`：用户注册/查询 + 登录签发 JWT + refresh 续期
2. `ordercenter`：订单相关接口 + 上传 + 外部 HTTP 客户端示例 + JWT 验签保护

JWT 采用共享密钥（HS256）：

1. `usercenter` 负责签发 access/refresh token
2. `ordercenter` 使用同一 `AccessSecret` 对 access token 验签

---

## 2. API 定义（.api）

### 2.1 usercenter（签发 JWT）

文件：`api/usercenter/usercenter.api`

关键接口：

1. `POST /auth/login`：签发 access/refresh token
2. `POST /auth/refresh`：用 refresh token 换新 access token（公开接口）
3. `POST /users/register`
4. `GET /users/:id`（JWT 保护）
5. `GET /user/:userId/orders`（JWT 保护，调 RPC）

### 2.2 ordercenter（验签 JWT）

文件：`api/ordercenter/ordercenter.api`

关键点：

1. 公开接口：`/files/upload`、`/tools/public-ip`
2. 受保护接口分组使用 go-zero JWT 配置：

```api
@server(
    jwt: Auth
)
service ordercenter-api {
    @handler CreateOrderHandler
    post /orders/create (CreateOrderReq) returns (CreateOrderResp)

    @handler QueryOrderHandler
    get /orders/:id (GetOrderReq) returns (GetOrderResp)
}
```

说明：`@server(jwt: Auth)` 会在路由层自动注入 `rest.WithJwt(serverCtx.Config.Auth.AccessSecret)`。

---

## 3. 代码生成

```bash
cd api/ordercenter
goctl api validate --api ordercenter.api
goctl api go -api ordercenter.api -dir . --style gozero

cd ../usercenter
goctl api validate --api usercenter.api
goctl api go -api usercenter.api -dir . --style gozero
```

---

## 4. 配置与密钥

### 4.1 usercenter 配置（签发 + refresh 校验）

文件：`api/usercenter/etc/usercenter-api.yaml`

```yaml
Auth:
  AccessSecret: "shared-access-secret-change-me"
  AccessExpire: 86400
  RefreshSecret: "shared-refresh-secret-change-me"
  RefreshExpire: 604800
```

### 4.2 ordercenter 配置（验签 access）

文件：`api/ordercenter/etc/ordercenter-api.yaml`

```yaml
Auth:
  AccessSecret: "shared-access-secret-change-me"
```

---

## 5. 核心实现说明

### 5.1 usercenter 登录与续期

1. `api/usercenter/internal/logic/loginlogic.go`
2. `api/usercenter/internal/logic/refreshtokenlogic.go`

实现要点：

1. `login` 使用 HS256 签发 access + refresh
2. claims 包含：`userId`、`iat`、`exp`、`tokenType`
3. `refresh` 先校验 refresh token（共享密钥 + `tokenType=refresh`），再签发新 access token
4. `query user/get user orders` 走 `rest.WithJwt(...)` 保护；`refresh` 作为公开续期接口

### 5.2 ordercenter 路由自动 JWT 校验

文件：`api/ordercenter/internal/handler/routes.go`

实现要点：

1. 受保护路由自动注入 `rest.WithJwt(...)`
2. 按 `Authorization: Bearer <token>` 做 HS256 验签
3. 验签不通过返回 `401`

### 5.3 JWT 拦截验证（小白版）

这一段回答一个核心问题：谁在“真正验 JWT”？

1. 你项目里：只负责“声明要保护哪些路由”与“注册中间件”。
2. go-zero 框架里：负责“从请求头取 token + 验签 + 写入 claims 到 context”。

#### 第一步：在 `.api` 声明受保护路由组

示例（`ordercenter.api`）：

```api
@server(
    jwt: Auth
)
service ordercenter-api {
    @handler CreateOrderHandler
    post /orders/create (CreateOrderReq) returns (CreateOrderResp)
}
```

含义：这组接口都需要 JWT。

#### 第二步：生成代码后在 routes 里注册 `rest.WithJwt(...)`

示例（生成后的 `routes.go`）：

```go
server.AddRoutes(
    []rest.Route{ ... },
    rest.WithJwt(serverCtx.Config.Auth.AccessSecret),
)
```

含义：请求进入这些路由前，先经过 JWT 验证中间件。

#### 第三步：框架执行验签（不是你手写）

go-zero 内置流程：

1. 从 `Authorization` 头提取 `Bearer <token>`。
2. 用 `AccessSecret` 进行 HS256 验签。
3. 验签失败：直接返回 `401 Unauthorized`，不会进入你的 Handler/Logic。
4. 验签成功：把 claims（如 `userId`）写入 `request context`，再进入业务代码。

对应框架源码位置（便于你深入阅读）：

1. `github.com/zeromicro/go-zero/rest/server.go`：`WithJwt(...)`
2. `github.com/zeromicro/go-zero/rest/handler/authhandler.go`：`Authorize(...)`
3. `github.com/zeromicro/go-zero/rest/token/tokenparser.go`：从请求头解析 token

#### 第四步：业务层做“二次授权”

仅“token 合法”还不够，很多场景还要校验“这个用户是否有权访问这个资源”。

本项目示例：

1. `usercenter` 的 `QueryUser/GetUserOrders` 从 context 读取 `userId` claim。
2. 再与路径参数对比（`/users/:id`、`/user/:userId/orders`）。
3. 不一致返回 `403 Forbidden`。

这一步是你项目自定义逻辑，不是 go-zero 自动完成。

#### 一个最小请求示例

有 token（会先验签，再进业务）：

```bash
curl -sS "http://127.0.0.1:8888/orders/1" \
  -H "Authorization: Bearer <access-token>"
```

没 token（直接 401）：

```bash
curl -i -sS "http://127.0.0.1:8888/orders/1"
```

---

## 6. HTTP 客户端与文件上传

### 6.1 文件上传

1. `api/ordercenter/internal/handler/uploadfilehandler.go`
2. `api/ordercenter/internal/logic/uploadfilelogic.go`

流程：`ParseMultipartForm` -> 读取 `file` -> 限制大小 -> 保存本地。

### 6.2 外部 HTTP 客户端示例

文件：`api/ordercenter/internal/logic/querypubliciplogic.go`

流程：`net/http` 调用外部地址（5 秒超时）-> 读取文本结果返回。

### 6.3 雪花算法（etcd 分配 workerId）设计与使用

本项目在 `usercenter` 增加了一个独立演示接口：`GET /tools/snowflake/next`，用于学习“分布式 ID 生成”的核心机制，不影响现有业务主流程。

实现文件清单：

1. 路由定义：`api/usercenter/usercenter.api`
2. 路由注册：`api/usercenter/internal/handler/routes.go`
3. Handler 入口：`api/usercenter/internal/handler/snowflakenexthandler.go`
4. Logic 入口：`api/usercenter/internal/logic/snowflakenextlogic.go`
5. 生成器实例创建：`api/usercenter/internal/svc/servicecontext.go`
6. 雪花核心实现：`api/usercenter/internal/idgen/etcd_snowflake.go`
7. 配置定义：`api/usercenter/internal/config/config.go`
8. 配置示例：`api/usercenter/etc/usercenter-api.yaml`

#### 6.3.1 设计思路

目标：在多实例场景下生成全局唯一、趋势递增的 `int64` ID。

核心拆分为两部分：

1. `workerId` 分配（通过 etcd）
2. 本地雪花 ID 生成（内存中高性能生成）

工作流程：

1. 实例启动后连接 etcd，申请一个带 TTL 的租约（Lease）。
2. 在配置前缀下尝试抢占空闲 `workerId`（事务 Compare-And-Put）。
3. 抢占成功后持续 KeepAlive，实例存活期间 `workerId` 一直归属该实例。
4. 该实例在内存中按雪花规则生成 ID，不需要每次请求都访问 etcd。
5. 实例宕机或退出后租约过期，`workerId` 自动释放供其他实例复用。

#### 6.3.2 位分配说明

当前默认配置：

1. `WorkerIDBits = 10`（最多 1024 个工作节点）
2. `SequenceBits = 12`（同毫秒最多 4096 个序号）
3. 剩余高位为时间戳差值（`nowMs - EpochMs`）

组合形式：

1. `id = (timestampDelta << (workerBits + seqBits)) | (workerId << seqBits) | sequence`

#### 6.3.3 配置项说明

文件：`api/usercenter/etc/usercenter-api.yaml`

```yaml
IdGen:
  Etcd:
    Enabled: true
    Endpoints: [127.0.0.1:2379]
    DialTimeoutMs: 3000
    LeaseTTL: 30
    Prefix: /gozerosample/idgen/snowflake/workers
    WorkerIDBits: 10
    SequenceBits: 12
    EpochMs: 1704067200000
```

关键项：

1. `Enabled`：是否启用演示生成器。
2. `Endpoints`：etcd 地址。
3. `LeaseTTL`：workerId 租约秒数（KeepAlive 续租）。
4. `Prefix`：workerId 注册前缀。
5. `WorkerIDBits/SequenceBits`：位宽配置，决定容量上限。
6. `EpochMs`：雪花自定义起始纪元（毫秒）。

#### 6.3.4 接口使用说明

接口：`GET /tools/snowflake/next`

可选参数：

1. `count`：一次返回的 ID 数量，默认 `1`，最大 `100`（超过自动截断）。

示例：

```bash
# 单个
curl -sS "http://127.0.0.1:8889/tools/snowflake/next"

# 批量 5 个（观察同毫秒 sequence 递增）
curl -sS "http://127.0.0.1:8889/tools/snowflake/next?count=5"
```

返回字段：

1. `id`：生成的雪花 ID
2. `workerId`：当前实例分配到的工作节点号
3. `timestamp`：生成时毫秒时间戳
4. `sequence`：当前毫秒内的序号

#### 6.3.5 注意事项

1. 这是“工具/演示”接口，生产接入时建议封装在业务层统一发号。
2. 雪花算法依赖机器时钟单调前进；若系统时间回拨，生成器会报错保护。
3. `workerId` 上限由 `2^WorkerIDBits` 决定，需按集群规模预留。
4. etcd 仅用于实例启动时分配与续租，不在每次发号时参与，性能瓶颈主要在本地锁竞争而非网络。

---

## 7. 冒烟测试（自动化）

脚本：`scripts/smoke_spec3.sh`

覆盖链路：

1. usercenter 登录 + refresh
2. usercenter JWT 受保护接口（查询用户、查询用户订单）
3. ordercenter JWT 受保护接口（创建订单、查订单）
4. 文件上传
5. 外部 HTTP 客户端接口
6. 用户注册/查询
7. 雪花 ID 接口（`/tools/snowflake/next`）

执行：

```bash
./scripts/smoke_spec3.sh
```

出现 `[PASS] spec3 冒烟通过` 代表主流程可用。

### 7.1 手动冒烟测试步骤

如果你希望不跑脚本、按步骤手工验证，可按下面顺序执行。

#### 1) 注册用户（usercenter）

```bash
ts=$(date +%s)
curl -sS -X POST "http://127.0.0.1:8889/users/register" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"spec3_${ts}\",\"email\":\"spec3_${ts}@example.com\"}"
```

记录响应中的 `id`（后续作为 `userId`）。

#### 2) 登录获取 token（usercenter）

```bash
curl -sS -X POST "http://127.0.0.1:8889/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"userId":<用户ID>}'
```

记录响应中的 `token` 与 `refreshToken`。

#### 3) 查询注册用户（usercenter，JWT 保护）

```bash
curl -sS "http://127.0.0.1:8889/users/<用户ID>" \
  -H "Authorization: Bearer <token>"
```

#### 4) 验证受保护接口拒绝无 token（ordercenter）

```bash
curl -i -sS "http://127.0.0.1:8888/orders/1"
```

预期状态码：`401`。

#### 5) 使用 token 创建订单（ordercenter）

```bash
curl -sS -X POST "http://127.0.0.1:8888/orders/create" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"userId":<用户ID>,"productId":2001,"quantity":2}'
```

记录返回中的 `id`（订单 ID）。

#### 6) 使用 token 查询订单（ordercenter）

```bash
curl -sS "http://127.0.0.1:8888/orders/<订单ID>" \
  -H "Authorization: Bearer <token>"
```

预期返回包含对应订单信息。

#### 7) 文件上传（ordercenter）

```bash
echo "spec3 smoke manual" > /tmp/spec3_upload.txt
curl -sS -X POST "http://127.0.0.1:8888/files/upload" \
  -F "file=@/tmp/spec3_upload.txt"
```

预期返回 `savePath`。

#### 8) 外部 HTTP 客户端接口（ordercenter）

```bash
curl -sS "http://127.0.0.1:8888/tools/public-ip"
```

预期返回 `ip` 字段。

#### 9) 验证 token 续期接口（usercenter）

```bash
curl -sS -X POST "http://127.0.0.1:8889/auth/refresh" \
  -H "Content-Type: application/json" \
  -d '{"refreshToken":"<登录返回的refreshToken>"}'
```

预期返回新的 `token` 与 `expireAt`。

#### 10) 最后验证雪花 ID 接口（usercenter）

```bash
curl -sS "http://127.0.0.1:8889/tools/snowflake/next?count=5"
```

预期返回数组，元素包含 `id`、`workerId`、`timestamp`、`sequence` 字段。

---

## 8. 最后验证清单

按下面顺序做，基本可以确认 Spec3 完成：

1. `goctl api validate` 在两个 API 都通过
2. 三个服务可启动（`ordercenter-api`、`usercenter-api`、`ordercenter-rpc`）
3. `POST /auth/login`、`POST /auth/refresh` 在 `usercenter` 正常
4. `usercenter` 的 `query user/get user orders` 不带 token 返回 `401`
5. `ordercenter` 受保护路由不带 token 返回 `401`
6. 带 `usercenter` 签发的 access token 可正常访问受保护接口
7. `GET /tools/snowflake/next?count=5` 能返回雪花 ID 数组
8. `./scripts/smoke_spec3.sh` 全链路通过
