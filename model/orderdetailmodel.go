package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ OrderDetailModel = (*customOrderDetailModel)(nil)

type (
	// OrderDetailModel is an interface to be customized, add more methods here,
	// and implement the added methods in customOrderDetailModel.
	OrderDetailModel interface {
		orderDetailModel
		WithSession(session sqlx.Session) OrderDetailModel
		withSession(session sqlx.Session) OrderDetailModel
	}

	customOrderDetailModel struct {
		*defaultOrderDetailModel
	}
)

// NewOrderDetailModel returns a model for the database table.
func NewOrderDetailModel(conn sqlx.SqlConn) OrderDetailModel {
	return &customOrderDetailModel{
		defaultOrderDetailModel: newOrderDetailModel(conn),
	}
}

func (m *customOrderDetailModel) withSession(session sqlx.Session) OrderDetailModel {
	return m.WithSession(session)
}

func (m *customOrderDetailModel) WithSession(session sqlx.Session) OrderDetailModel {
	return NewOrderDetailModel(sqlx.NewSqlConnFromSession(session))
}
