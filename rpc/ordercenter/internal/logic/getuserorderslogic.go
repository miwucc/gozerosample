package logic

import (
	"context"

	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserOrdersLogic {
	return &GetUserOrdersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据用户ID获取订单列表
func (l *GetUserOrdersLogic) GetUserOrders(in *ordercenter.GetUserOrdersReq) (*ordercenter.GetUserOrdersResp, error) {
	orders, err := l.svcCtx.OrderModel.FindByUserId(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}

	var orderInfos []*ordercenter.OrderInfo
	for _, order := range orders {
		orderInfos = append(orderInfos, &ordercenter.OrderInfo{
			Id:        order.Id,
			UserId:    order.UserId,
			ProductId: order.ProductId,
			Quantity:  int32(order.Quantity),
			Status:    order.Status,
			CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &ordercenter.GetUserOrdersResp{Orders: orderInfos}, nil
}
