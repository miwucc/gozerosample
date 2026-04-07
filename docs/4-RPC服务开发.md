# 4-RPC服务开发

本文按 spec4 的验收项组织，覆盖：

1. `.proto` 设计与代码生成
2. RPC 服务端 / 客户端调用
3. 一元与流式拦截器（客户端 + 服务端）
4. 冒烟与手动验证

## 1. 目标与当前实现范围

本项目当前 RPC 服务为 `ordercenter`，对外提供：

1. 一元 RPC：`GetOrder`、`GetUserOrders`、`Ping`
2. 客户端流：`SendMessage`
3. 服务端流：`GetMessage`
4. 双向流：`PushMessage`

核心文件：

1. Proto：`rpc/ordercenter/ordercenter.proto`
2. 服务端入口：`rpc/ordercenter/ordercenter.go`
3. Server 适配层：`rpc/ordercenter/internal/server/ordercenterserver.go`
4. Logic：`rpc/ordercenter/internal/logic/*.go`
5. 客户端封装：`rpc/ordercenter/ordercenterclient/ordercenter.go`

## 2. .proto 定义与代码生成

### 2.1 proto 定义

文件：`rpc/ordercenter/ordercenter.proto`

已定义：

1. 请求/响应消息体
2. 一元方法：`GetOrder/GetUserOrders/Ping`
3. 三种流式：`SendMessage/GetMessage/PushMessage`

一元RPC：最基础的远程过程调用模式：客户端发送一次请求，服务端返回一次响应（1 对 1）
流式RPC：指客户端与服务端之间建立持久连接，进行多次连续消息收发的调用模式。
三种类型：
客户端流 (SendMessage)：客户端发多条，服务端最终回 1 条。
服务端流 (GetMessage)：客户端发 1 条，服务端回多条。
双向流 (PushMessage)：双方可持续互相发送多条消息。

### 2.2 goctl 生成命令

```bash
cd rpc/ordercenter
goctl rpc protoc ordercenter.proto --go_out=./pb --go-grpc_out=./pb --zrpc_out=.
```

生成后重点产物：

1. `internal/server/ordercenterserver.go`
2. `ordercenterclient/ordercenter.go`
3. `pb/ordercenter/*.pb.go`

## 3. 服务端实现

### 3.1 业务逻辑

1. `GetOrder`：查询模型并返回订单，不存在返回 `NotFound`
2. `GetUserOrders`：按用户查询订单列表
3. `Ping`：健康检查
4. 三种流式方法均已实现可运行版本

### 3.2 服务端拦截器链（自定义）

新增文件：

1. `rpc/ordercenter/internal/interceptor/authinterceptor.go`
2. `rpc/ordercenter/internal/interceptor/loginterceptor.go`

在 `rpc/ordercenter/ordercenter.go` 中链式注册：

1. Unary：`auth -> log`
2. Stream：`auth -> log`

认证规则（演示）：

1. metadata 必须包含 `authorization`
2. metadata 必须包含 `x-user-id`
3. 使用 `RpcAuth.AccessSecret` 验证 JWT（HS256）
4. `x-user-id` 必须与 JWT 中 `userId` claim 一致，否则返回 `codes.Unauthenticated`

配置文件：

`rpc/ordercenter/etc/ordercenter-rpc.yaml`

```yaml
RpcAuth:
  AccessSecret: "shared-access-secret-change-me"
```

## 4. 客户端实现（usercenter 调 ordercenter）

### 4.1 客户端调用

`api/usercenter/internal/logic/getuserorderslogic.go` 通过 `OrderCenterRpc.GetUserOrders` 发起调用。

### 4.2 客户端拦截器链（自定义）

新增文件：

1. `rpc/ordercenter/ordercenterclient/interceptor/metadata.go`（metadata 透传）
2. `rpc/ordercenter/ordercenterclient/interceptor/log.go`（客户端日志）
3. `rpc/ordercenter/ordercenterclient/interceptor/chain.go`（拦截器链组装）
4. `rpc/ordercenter/ordercenterclient/interceptor/context_meta.go`（请求级 metadata 上下文注入）
5. `rpc/ordercenter/ordercenterclient/client_builder.go`（默认构造器，自动挂载拦截器）

实现：

1. Unary interceptor：注入 metadata + 客户端日志
2. Stream interceptor：注入 metadata + 客户端日志
3. 链式顺序：`metadata -> log -> grpc 调用`

注入 metadata：

1. `authorization: Bearer <token>`
2. `x-user-id: <id>`

配置：

`api/usercenter/etc/usercenter-api.yaml`

```yaml
# 不再用 RpcMeta 写死 token/userId
# JWT 来自每次 HTTP 请求的 Authorization 头
# userId 来自 JWT claims
```

接入点：

`api/usercenter/internal/svc/servicecontext.go`

通过 `ordercenterclient.MustNew(...)` 自动挂载（调用方不再显式传拦截器）。

动态 metadata（按请求覆盖默认值）：

1. `api/usercenter/internal/handler/getuserordershandler.go` 使用 `ordercenterclient.WithCallMeta(ctx, meta)` 注入本次调用的 metadata。
2. `JwtToken` 动态取自请求头 `Authorization`，`UserId` 动态取自 JWT claims（`ctx.Value("userId")`）。
3. 拦截器内部采用“请求级 metadata 优先，默认配置兜底”的合并策略（当前默认配置为空）。

## 5. 官方内置拦截器说明（关键结论）

参考官方：

1. [gRPC 指南](https://go-zero.dev/zh-cn/guides/grpc/)
2. [gRPC 拦截器](https://go-zero.dev/zh-cn/guides/grpc/interceptor/)

按官方拦截器文档说明，go-zero 在 `zrpc.Server` 与 `zrpc.Client` 上都会自动注入内置拦截能力。常见 6 个：

1. `Recover`
2. `Prometheus`
3. `Tracing`
4. `Breaker`
5. `Shedding`
6. `Timeout`

客户端 / 服务端职责建议：

1. 服务端：负责最终认证与鉴权（安全边界必须在服务端）
2. 客户端：负责透传 metadata（如 token、user-id）和调用侧日志
3. 推荐链路（示例）：客户端链 `metadata 注入 -> 客户端日志`
4. 推荐链路（示例）：服务端链 `auth 校验 -> 服务端日志`

哪些是自定义：

1. `authInterceptor`、`loggingInterceptor`、`rateLimitInterceptor` 在官方示例里都属于“自定义拦截器”
2. `rateLimitInterceptor` 不是 go-zero 自动内置，需要你自己实现并挂到链上

### 5.0 Go 拦截器实现签名（给 Java 开发者）

在 Go/gRPC 里，拦截器不是“实现某个接口类”，而是“实现固定函数签名并注册”。

四类常用签名：

1. 服务端一元：`grpc.UnaryServerInterceptor`
2. 服务端流式：`grpc.StreamServerInterceptor`
3. 客户端一元：`grpc.UnaryClientInterceptor`
4. 客户端流式：`grpc.StreamClientInterceptor`

可直接理解为：

1. Java 常见方式：实现接口（或继承抽象类）
2. Go 常见方式：实现函数签名（函数本身就是一等公民）

服务端一元拦截器最关键签名（示意）：

```go
type UnaryServerInterceptor func(
    ctx context.Context,
    req any,
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (resp any, err error)
```

实现要点：

1. 你的拦截逻辑写在 `handler(ctx, req)` 前后。
2. 必须按条件调用 `handler` 才会继续执行业务方法。
3. 若提前返回错误（如鉴权失败），业务方法不会执行。

### 5.0.1 函数适配器模式（为什么不需要接口）

Go 中很多扩展点都用“函数类型 + 适配器”表达行为，这和 Java 的函数式接口作用类似。

示例：

```go
type Handler interface {
    Handle(x int) int
}

type HandlerFunc func(x int) int

// 让函数类型实现接口（函数适配器）
func (f HandlerFunc) Handle(x int) int {
    return f(x)
}
```

对应到 gRPC 拦截器：

1. 框架直接接受函数类型，所以你通常连这个适配器都不用写。
2. 只要你的函数签名匹配，就能注册进拦截器链。
3. 这就是“看起来没有接口，但仍然是强约束扩展点”的原因。

### 5.1 一元调用拦截器时序图（客户端 + 服务端）

```plantuml
@startuml
autonumber
participant "usercenter Logic" as C
participant "Client Unary Interceptor" as CU
participant "go-zero/zrpc Client Builtins" as ZC
participant "gRPC Transport" as GRPC
participant "go-zero/zrpc Server Builtins" as ZS
participant "Server Auth Interceptor" as SA
participant "Server Log Interceptor" as SL
participant "RPC Business Logic" as B

C -> CU : GetUserOrders(ctx, req)
note over CU
注入 metadata(authorization,x-user-id)
并记录客户端日志
end note
CU -> ZC : next(ctx, req)
ZC -> GRPC : 发起 RPC 请求
GRPC -> ZS : 请求到达服务端
ZS -> SA : 进入自定义服务端链
SA -> SL : 认证通过后继续
SL -> B : 调用业务方法
B --> SL : resp, err
SL --> SA : resp, err
SA --> ZS : resp, err
ZS --> GRPC : 返回响应
GRPC --> ZC : 回到客户端
ZC --> CU : resp, err
CU --> C : resp, err
@enduml
```

说明：

1. 服务端自定义链顺序由 `s.AddUnaryInterceptors(...)` 决定，本项目是 `auth -> log`。
2. 客户端与服务端两侧都还有 go-zero 内置拦截器先后参与。

### 5.2 流式调用拦截器时序图（客户端 + 服务端）

```plantuml
@startuml
autonumber
participant "usercenter/Smoke Client" as C
participant "Client Stream Interceptor" as CS
participant "go-zero/zrpc Client Builtins" as ZC
participant "gRPC Stream Transport" as GRPC
participant "go-zero/zrpc Server Builtins" as ZS
participant "Server Stream Auth" as SA
participant "Server Stream Log" as SL
participant "Stream Business Logic" as B

C -> CS : NewStream(ctx, desc, method)
note over CS
注入 metadata 并记录客户端日志
end note
CS -> ZC : streamer(ctx,...)
ZC -> GRPC : 建立流
GRPC -> ZS : 服务端接收流
ZS -> SA : 进入服务端流拦截器
SA -> SL : 认证通过
SL -> B : 进入流式业务处理
loop streaming
  C <--> B : Send/Recv message
end
B --> SL : stream end, err?
SL --> SA : err?
SA --> ZS : err?
ZS --> GRPC : 关闭流
GRPC --> ZC : 返回结果
ZC --> CS : err?
CS --> C : err?
@enduml
```

说明：

1. 流式拦截器通常在“建流”时做认证与上下文注入，消息收发在业务流处理中循环进行。
2. 本项目 `SendMessage/GetMessage/PushMessage` 都会经过同一套流式拦截器链。

## 6. 流式模式区别（教学重点）

1. 客户端流（Client Streaming）
   - 客户端发多条，服务端最终回 1 条
   - 本项目：`SendMessage`
2. 服务端流（Server Streaming）
   - 客户端发 1 条，服务端回多条
   - 本项目：`GetMessage`
3. 双向流（Bidirectional Streaming）
   - 双方都可持续读写
   - 本项目：`PushMessage`

## 7. 测试与冒烟

### 7.1 自动冒烟

脚本：`scripts/smoke_spec4.sh`

覆盖：

1. `usercenter -> ordercenter` 一元调用
2. 直接 gRPC 一元 + 三种流式
3. metadata 注入 + 服务端 auth 校验链

执行：

```bash
./scripts/smoke_spec4.sh
```

### 7.2 手动冒烟

目录：`tools/smoke/spec4`

1. `spec4-smoke.http`：单文件手工冒烟（HTTP + gRPC）
2. `README.md`：完整手动步骤

自动化文件：

1. `scripts/smoke_spec4.sh`：spec4 一键冒烟脚本
2. `scripts/smoke/spec4/rpc_stream_smoke.go`：终端程序验证一元 + 三种流式（含 client/bidi）

说明：

1. `spec4-smoke.http` 里已覆盖 HTTP + gRPC 的 unary / server-streaming。
2. `SendMessage`（client-streaming）和 `PushMessage`（bidi-streaming）用 `rpc_stream_smoke.go` 覆盖。
3. `rpc_stream_smoke.go` 支持 `RPC_SMOKE_CASE=send|get|push|all`，便于手工逐项验证。

## 8. 验证清单

1. `goctl rpc protoc` 可重新生成且编译通过
2. RPC 服务启动后成功注册 etcd（`ordercenter.rpc`）
3. `usercenter` 调用 `GetUserOrders` 成功
4. 缺失 metadata 时 RPC 返回 `Unauthenticated`
5. 三种流式 RPC 均可跑通
6. `./scripts/smoke_spec4.sh` 输出通过
