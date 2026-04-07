# 2-Model 模型层实现说明

## 1. 目标与结果

本次按 `spec/2-Model模型层.md` 落地了以下内容：

1. 明确 model 层位置与引用方式
2. 使用 goctl 生成并使用 CRUD（`order`、`order_detail`）
3. 增加自定义查询（`FindByUserId`、`FindOrderCountStat`）
4. 增加事务示例（订单主表 + 订单明细同事务写入）
5. 增加读写分离配置（写库/读库）
6. 补充 `user` 表 model 代码
7. 补充建表 SQL 和测试验证说明

## 2. 工程位置与引用

- Model 层目录：`/Users/miwucc/GolandProjects/gozerosample/model`
- API 注入位置：`/Users/miwucc/GolandProjects/gozerosample/api/ordercenter/internal/svc/servicecontext.go`
- RPC 注入位置：`/Users/miwucc/GolandProjects/gozerosample/rpc/ordercenter/internal/svc/servicecontext.go`

引用方式：

1. 在 `ServiceContext` 中初始化 model
2. 在 logic 层通过 `svcCtx.xxxModel` 调用

## 3. 建表语句

完整 SQL 见：

- `/Users/miwucc/GolandProjects/gozerosample/docs/sql/spec2_model_schema.sql`

说明：

1. 如果本地数据库已有对应表，可以直接沿用已有表结构
2. 缺失的表可执行上面的 SQL 创建

## 4. goctl 生成步骤

### 4.1 从数据源生成

```bash
cd model
goctl model mysql datasource \
  -url="user:pwd@tcp(localhost:3306)/gozerosample" \
  -table="order,order_detail,user" \
  -dir="./" \
  --style gozero \
  --cache=true
```

### 4.2 从 SQL 文件生成

```bash
cd model
goctl model mysql ddl -src="../docs/sql/spec2_model_schema.sql" -dir="./"
```

备注：

1. `*_gen.go` 为生成文件，通常不手改
2. `*.go` 为自定义扩展文件，写业务方法

## 5. CRUD 与自定义方法要点

### 5.1 CRUD

`order` 与 `order_detail` 的 CRUD 由 goctl 生成：

- Insert
- FindOne
- Update
- Delete

文件：

- `/Users/miwucc/GolandProjects/gozerosample/model/ordermodel_gen.go`
- `/Users/miwucc/GolandProjects/gozerosample/model/orderdetailmodel_gen.go`

### 5.2 自定义查询

在 `ordermodel.go` 增加：

1. `FindByUserId(ctx, userId)`：按用户查订单列表
2. `FindOrderCountStat(ctx)`：按用户+状态聚合统计

文件：

- `/Users/miwucc/GolandProjects/gozerosample/model/ordermodel.go`

## 6. 事务处理（WithSession / TransactCtx）

实现位置：

- `/Users/miwucc/GolandProjects/gozerosample/api/ordercenter/internal/logic/createorderlogic.go`

流程：

1. `ctx = sqlx.WithWrite(ctx)` 标记事务走主库
2. `DBConn.TransactCtx(ctx, ...)` 开启事务
3. `OrderModel.WithSession(session)` 写 `order`
4. `OrderDetailModel.WithSession(session)` 写 `order_detail`
5. 任一步失败自动回滚，全部成功才提交

## 7. 读写分离配置

配置字段（API）：

- `DB.DataSource`：主库
- `DB.Replicas`：从库列表
- `DB.Policy`：副本路由策略（`round-robin` / `random`）

文件：

- `/Users/miwucc/GolandProjects/gozerosample/api/ordercenter/internal/config/config.go`
- `/Users/miwucc/GolandProjects/gozerosample/api/ordercenter/etc/ordercenter-api.yaml`

注入方式：

1. `conn := sqlx.MustNewConn(c.DB)`（官方单连接模式）
2. 读请求：`sqlx.WithReadReplica(ctx)`
3. 强一致读：`sqlx.WithReadPrimary(ctx)`
4. 写请求/事务：`sqlx.WithWrite(ctx)`

## 8. user 表 model

新增文件：

- `/Users/miwucc/GolandProjects/gozerosample/model/usermodel_gen.go`
- `/Users/miwucc/GolandProjects/gozerosample/model/usermodel.go`

包含：

1. `User` 结构体
2. `Insert/FindOne/Update/Delete`
3. `WithSession`

## 9. 测试验证

本项目中 model 层以 goctl 生成代码为主，自定义逻辑较薄（SQL 拼接为主），
当前不单独保留 model 层单元测试。

建议执行：

```bash
go test ./api/ordercenter/internal/config -count=1
go test ./api/ordercenter/internal/cache -count=1
```

说明：

1. `-count=1` 表示本次强制真实执行，不使用 go test 缓存。
2. model 的正确性主要通过上层逻辑测试和真实 MySQL 集成测试验证。

若需要完整验证事务与读写分离，建议本地连上真实 MySQL 后补充：

1. 集成测试：创建订单后校验 `order` 与 `order_detail` 同时存在
2. 人为制造明细插入失败，验证事务回滚
3. 读写分离连不同库地址，检查读请求是否落从库
