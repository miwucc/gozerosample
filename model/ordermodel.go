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
		FindByUserId(ctx context.Context, userId int64) ([]*Order, error)
		FindOrderCount(ctx context.Context) ([]*OrderCountStat, error)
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
func NewOrderModel(conn sqlx.SqlConn) OrderModel {
	return &customOrderModel{
		defaultOrderModel: newOrderModel(conn),
	}
}

func (m *customOrderModel) withSession(session sqlx.Session) OrderModel {
	return NewOrderModel(sqlx.NewSqlConnFromSession(session))
}

func (m *customOrderModel) FindByUserId(ctx context.Context, userId int64) ([]*Order, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE `user_id` = ? ORDER BY created_at DESC", orderRows, m.table)
	var resp []*Order
	err := m.conn.QueryRowsPartial(&resp, query, userId)
	return resp, err
}

func (m *customOrderModel) FindOrderCount(ctx context.Context) ([]*OrderCountStat, error) {
	time.Sleep(1 * time.Second)
	query := fmt.Sprintf("SELECT o.user_id, o.status, SUM(o.quantity) AS total FROM `order` o GROUP BY o.user_id, o.status ORDER BY o.user_id DESC")
	var res []*OrderCountStat
	err := m.conn.QueryRowsPartial(&res, query)
	return res, err
}
