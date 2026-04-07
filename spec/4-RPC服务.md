# 4. RPC 服务开发

## 目标
掌握 gRPC 服务开发，包括RPC服务端、RPC客户端、拦截器。

## 验收标准
- [ ] 会编写 .proto 定义文件
- [ ] 能用 goctl rpc protoc 生成代码
- [ ] 实现 RPC 服务端
- [ ] 实现 RPC 客户端调用
- [ ] 编写 RPC 一元拦截器 流式拦截器
- [ ] 链式注册多个拦截器，认证拦截器，跨服务透传元数据，日志拦截器
- [ ] 完成必要单元测试用例，测试验证
- [ ] 实现思路步骤，代码要点，功能教学要点，写到docs/4-RPC服务开发.md

## 任务分解
1. 定义 Protobuf 服务（.proto 文件，生成rpc服务ordercenter和对应客户端
   - 定义 Request/Response 消息
   - 定义 Service 和 RPC 方法
     - 获取订单信息 GetOrder
     - 根据用户ID获取订单列表 GetUserOrders
     - 健康检查 Ping
   - 支持三种流式模式：
     - 客户端流式（Client Streaming) SendMessage
     - 服务端流式（Server Streaming) GetMessage
     - 双向流式（Bidirectional Streaming) PushMessage
     总结文档中要说明三种流式模式的含义，区别
2. 生成代码：`goctl rpc protoc xxx.proto --go_out=./pb --go-grpc_out=./pb --zrpc_out=.`
3. 实现 Logic 层业务逻辑
4. rpc客户端配置展示，yaml配置
   zrpc.Client 是 go-zero 的 gRPC 客户端封装，自动集成服务发现、P2C 负载均衡、熔断器和 OpenTelemetry 链路追踪
   - rpc客户端直连服务端示例
   - ETCD服务发现
   - 客户端负载均衡
   - 客户端熔断
   - 客户端拦截器，向每次请求注入自定义元数据（JWT Token、用户 ID）
   - 展示客户端一元拦截器和流式拦截器，有哪些内置拦截器
   - 客户端自定义拦截器，meta数据（JWT，userId）透传，log记录，并用拦截器链植入
5. rpc服务端相关配置展示
   go-zero 在标准 gRPC 服务端之上封装了弹性治理、服务注册和链路追踪能力
   - 服务端拦截器，一元拦截器和流式拦截器
   - 服务端拦截器链，auth认证拦截器，日志记录拦截器
   - 内置拦截器有哪些？分别的作用和配置：
     - RecoverInterceptor，
     - PrometheusInterceptor，
     - TracingInterceptor，
     - BreakerInterceptor，
     - SheddingInterceptor，
     - TimeoutInterceptor
6. 完成必要的测试验证。写相关功能的冒烟流程。全自动冒烟流程写到scripts/smoke_spec4.sh,手动冒烟流程写到tools/smoke/spec4下面

## 相关文件
- `rpc/ordercenter/ordercenter.proto` - Protobuf 定义示例
- `rpc/ordercenter/internal/logic/` - Logic 示例
- `rpc/ordercenter/internal/server/` - Server 示例

## goctl 命令
```bash
# 生成 RPC 服务代码
cd rpc/ordercenter
goctl rpc protoc ordercenter.proto --go_out=./pb --go-grpc_out=./pb --zrpc_out=.
```
