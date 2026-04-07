package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ OrderModel = (*customOrderModel)(nil)

type (
	// OrderModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrderModel.
	OrderModel interface {
		orderModel
		WithSession(session sqlx.Session) OrderModel
		withSession(session sqlx.Session) OrderModel
		FindByUserId(ctx context.Context, userId int64) ([]*Order, error)
		FindOrderCountStat(ctx context.Context) ([]*OrderCountStat, error)
	}

	customOrderModel struct {
		*defaultOrderModel
	}

	OrderCountStat struct {
		UserId int64  `db:"user_id"`
		Status string `db:"status"`
		Total  int64  `db:"total"`
	}
)

// NewOrderModel returns a model for the database table.
// conn: sqlx 数据库连接
// c: go-zero 标准 cache.CacheConf，支持单节点/集群 Redis，由 config.Cache 注入
func NewOrderModel(conn sqlx.SqlConn, c cache.CacheConf) OrderModel {
	return &customOrderModel{
		defaultOrderModel: newOrderModel(conn, c),
	}
}

func (m *customOrderModel) withSession(session sqlx.Session) OrderModel {
	return m.WithSession(session)
}

func (m *customOrderModel) WithSession(session sqlx.Session) OrderModel {
	// 事务模型复用当前 CachedConn 的缓存实例，只切换到底层 session 连接。
	txDefault := &defaultOrderModel{
		CachedConn: m.defaultOrderModel.CachedConn.WithSession(session),
		table:      m.table,
	}
	return &customOrderModel{
		defaultOrderModel: txDefault,
	}
}

// FindByUserId 按用户ID查询订单列表
// ✅ 多行查询：使用 QueryRowsNoCacheCtx，框架规范不对列表结果做主键缓存
func (m *customOrderModel) FindByUserId(ctx context.Context, userId int64) ([]*Order, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE `user_id` = ? ORDER BY created_at DESC", orderRows, m.table)
	var resp []*Order
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, userId)
	return resp, err
}

// FindOrderCount 查询订单统计（按用户+状态分组汇总）
// ✅ 聚合查询：使用 QueryRowsNoCacheCtx，结果由业务层（Logic/Cache）自行决定是否缓存
// ⚠️ 模拟慢查询：time.Sleep(1s) 用于演示 collection.Cache 内存缓存的效果
func (m *customOrderModel) FindOrderCountStat(ctx context.Context) ([]*OrderCountStat, error) {
	// 注意：慢查询 sleep 移除，改在 Logic 层演示，Model 只负责数据访问
	query := "SELECT o.user_id, o.status, SUM(o.quantity) AS total FROM `order` o GROUP BY o.user_id, o.status ORDER BY o.user_id DESC"
	var res []*OrderCountStat
	err := m.QueryRowsNoCacheCtx(ctx, &res, query)
	return res, err
}
