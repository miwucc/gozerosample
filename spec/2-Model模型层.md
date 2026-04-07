# 2. Model 模型层与数据库

## 目标
掌握 Model 层代码生成、MySQL 基础 CRUD、读写分离。

## 验收标准
- [ ] 理解 model 层工程放置位置，以及如何被引用使用
- [ ] 能用 goctl model 从数据库生成 Model 代码
- [ ] 掌握生成的 CRUD 方法（Insert/FindOne/Update/Delete
- [ ] 会编写自定义方法
- [ ] 事务处理
- [ ] 配置读写分离
- [ ] 实现思路，步骤，建表语句，代码实要点，写到docs/2-model模型层.md

## 任务分解
1. 数据库表设计，目前需设计order，order_detail，user 三张表
2. 生成 Model 代码
   - 从 datasource 生成
   - 从 SQL 文件生成
3. 使用生成的 CRUD 方法
4. 添加自定义查询（在 ordermodel.go
   - 通过用户ID查询 FindByUserId
   - 查询订单统计 FindOrderStat
5. 配置读写分离
   - 主库（写
   - 从库（读
6. 事务处理（WithSession / WithTx
7. 测试用例，测试验证

## 相关文件
- `model/ordermodel.go` - 自定义方法示例
- `model/ordermodel_gen.go` - 生成的 CRUD（不要编辑
- `api/ordercenter/internal/svc/servicecontext.go` - 数据库连接配置

## goctl 命令示例
```bash
# 从 MySQL 数据源生成 Model
cd model
goctl model mysql datasource \
  -url="user:pwd@tcp(localhost:3306)/dbname" \
  -table="order" \
  -dir="./" \
  --style gozero \
  --cache=true  # 启用 Redis 缓存

# 从 SQL 文件生成
goctl model mysql ddl -src="schema.sql" -dir="./"
```

## 自定义查询示例
```go
// 在 ordermodel.go 接口添加
FindByUserId(ctx context.Context, userId int64) ([]*Order, error)

// 实现
func (m *customOrderModel) FindByUserId(ctx context.Context, userId int64) ([]*Order, error) {
    query := fmt.Sprintf("SELECT %s FROM %s WHERE user_id = ?", orderRows, m.table)
    var resp []*Order
    err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId)
    return resp, err
}
```
