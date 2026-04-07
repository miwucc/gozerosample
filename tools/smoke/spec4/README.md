# spec4 手动冒烟说明

## 1. 前置

确保以下服务已启动：

1. `rpc/ordercenter`（默认 `127.0.0.1:8080`）
2. `api/usercenter`（默认 `127.0.0.1:8889`）

## 2. 手动冒烟（单文件：GoLand HTTP Client）

打开并按顺序执行：

`tools/smoke/spec4/spec4-smoke.http`

覆盖：

1. 登录获取 access token
2. 访问 JWT 保护接口 `/user/:userId/orders`
3. 校验 userId 与 token 不一致时返回 403
4. gRPC Unary：`Ping`、`GetUserOrders`
5. gRPC Server Stream：`GetMessage`
6. gRPC 认证失败示例：`wrong-token`（期望 `Unauthenticated`）
7. 终端手动：`SendMessage`（client-streaming）
8. 终端手动：`PushMessage`（bidi-streaming）

说明：

1. gRPC 请求也在同一个 `.http` 文件里，用 `GRPC ...` 语法执行。
2. 该文件里的 `authorization` 头直接复用第 1 步登录得到的 `{{accessToken}}`。
3. `x-user-id` 需与 token 中 `userId` 一致（例如 `1001`）。
4. `GetMessage` 的请求体必须是 `{"id":1}`，不是 `message` 字段。
5. GoLand HTTP Client 当前主要适合 unary + server-streaming。
6. `SendMessage/PushMessage` 请用终端命令单独执行：

```bash
# client-streaming
RPC_SMOKE_CASE=send RPC_TARGET=127.0.0.1:8080 \
RPC_JWT_TOKEN=<access-token> RPC_USER_ID=<token-userId> \
go run ./scripts/smoke/spec4/rpc_stream_smoke.go

# bidi-streaming
RPC_SMOKE_CASE=push RPC_TARGET=127.0.0.1:8080 \
RPC_JWT_TOKEN=<access-token> RPC_USER_ID=<token-userId> \
go run ./scripts/smoke/spec4/rpc_stream_smoke.go
```

## 3. 直接验证 RPC 一元 + 三种流式（终端程序）

```bash
RPC_TARGET=127.0.0.1:8080 \
RPC_JWT_TOKEN=<access-token> \
RPC_USER_ID=<token-userId> \
go run ./scripts/smoke/spec4/rpc_stream_smoke.go
```

说明：

1. `scripts/smoke/spec4/rpc_stream_smoke.go` 会完整覆盖 `SendMessage/GetMessage/PushMessage` 三种流式。
2. 若你只做 IDE 手工联调，先跑 `spec4-smoke.http`；回归时建议再跑本程序。
3. 可用 `RPC_SMOKE_CASE=send|get|push|all` 单独验证某一种流式或全部流式。

期望输出包含：

1. `[OK] unary ping`
2. `[OK] unary get user orders`
3. `[OK] client stream sendMessage`
4. `[OK] server stream getMessage`
5. `[OK] bidi stream pushMessage`
6. `[PASS] spec4 rpc smoke passed`
