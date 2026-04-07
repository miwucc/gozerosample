# 3. API 服务开发

## 目标
掌握 REST API 服务开发，包括 HTTP 服务端、客户端、JWT 认证、文件上传。

## 验收标准
- [ ] 会编写 .api 定义文件
- [ ] 能用 goctl api go 生成代码，生成服务基本工程骨架
- [ ] 实现 HTTP 服务端（Handler + Logic)
- [ ] 实现 HTTP 客户端集成使用
- [ ] JWT 认证中间件集成
- [ ] 文件上传功能
- [ ] 完成一个雪花ID生成工具的示例
- [ ] 完成必要单元测试用例，测试验证
- [ ] 实现思路，步骤，建表语句，代码实要点，写到docs/3-API服务开发.md

## 任务分解
1. 生成api服务 ordercenter
   定义 API 规格（.api 文件
   - 定义请求/响应类型
   - 定义路由和 @handler
   - 新增订单接口：CreateOrder
   - 查询订单接口：QueryOrder
   - 按订单code查询接口：QueryOrderByCode
   - 查询订单详情接口：QueryOrderDetail
   - 订单统计接口：OrderCountStat
2. 生成api服务 usercenter
   定义 API文件实现下面接口：
   用户注册接口 UserRegister
   查询用户接口 QueryUser
   查询用户订单 GetUserOrders
3. 生成代码：`goctl api go -api xxx.api -dir . --style gozero`
4. 实现 Logic 层业务逻辑(如果还没有model则返回mock数据，如果有model层了则查数据库)
5. 集成 JWT 认证
   - 配置 JWT Auth
   - 登录接口生成 Token
   - 受保护接口验证 Token
5. 文件上传功能
   - 配置文件大小限制
   - 保存文件到本地或 OSS
6. 集成HTTP客户端，实现访问https://ipinfo.io/ip作为示例
7. 介于ETCD分配的workID，雪花ID生成工具
8. 测试验证（curl / Postman
   - 测试登录接口
   - 测试JWT Auth认证
   - 测试其他查询接口

## 相关文件
- `api/ordercenter/ordercenter.api` - API 定义示例
- `api/ordercenter/internal/handler/` - Handler 示例
- `api/ordercenter/internal/logic/` - Logic 示例

## goctl 命令
```bash
# 生成 API 服务代码
cd api/ordercenter
goctl api go -api ordercenter.api -dir . --style gozero

# 验证 .api 文件语法
goctl api check -api ordercenter.api
```

# 代码格式化
所有代码必须通过 gofmt / goimports 格式化：