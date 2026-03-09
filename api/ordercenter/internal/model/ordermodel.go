package model

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ OrderModel = (*customOrderModel)(nil)

type (
	// OrderModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrderModel.
	OrderModel interface {
		orderModel
		withSession(session sqlx.Session) OrderModel

		//在这增加自定义方法接口
		FindOrderCount(ctx context.Context) ([]*OrderCountStat, error)
		FindByUserId(ctx context.Context, userId int64) ([]*Order, error)
	}

	customOrderModel struct {
		*defaultOrderModel
	}
)

// NewOrderModel returns a model for the database table.
func NewOrderModel(conn sqlx.SqlConn) OrderModel {
	return &customOrderModel{
		defaultOrderModel: newOrderModel(conn),
	}
}

func (m *customOrderModel) withSession(session sqlx.Session) OrderModel {
	return NewOrderModel(sqlx.NewSqlConnFromSession(session))
}

// ------------------------------------增加自定义方法和结构体实现上面自定义接口
func (m *customOrderModel) FindOrderCount(ctx context.Context) ([]*OrderCountStat, error) {
	// 模拟慢查询，睡1秒（用于测试缓存效果）
	// 第一次请求会触发这个慢查询，第二次请求从缓存读取不会执行到这里
	time.Sleep(1 * time.Second)

	query := fmt.Sprintf("SELECT o.user_id, o.status, SUM(o.quantity) AS total FROM `order` o GROUP BY o.user_id, o.status ORDER BY o.user_id DESC")

	var res []*OrderCountStat
	err := m.conn.QueryRowsPartial(&res, query)
	return res, err
}

func (m *customOrderModel) FindByUserId(ctx context.Context, userId int64) ([]*Order, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE `user_id` = ? ORDER BY created_at DESC", orderRows, m.table)
	var resp []*Order
	err := m.conn.QueryRowsPartial(&resp, query, userId)
	return resp, err
}

type OrderCountStat struct {
	UserId int64  `db:"user_id"`
	Status string `db:"status"`
	Total  int64  `db:"total"`
}
